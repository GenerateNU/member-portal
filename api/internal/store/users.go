package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var ErrNUIDTaken = errors.New("NUID belongs to another user")

func (s *Store) EnsureUser(ctx context.Context, supabaseID, email string) (string, error) {
	var user User
	err := s.db.WithContext(ctx).Select("id", "email").Take(&user, "supabase_id = ?", supabaseID).Error
	switch {
	case errors.Is(err, ErrNotFound):
		// Insert only when missing, so that most requests write nothing.
		user = User{SupabaseID: supabaseID, Email: nilIfEmpty(email), Role: role.Member}
		err = s.db.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "supabase_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"email"}),
		}).Create(&user).Error
		// A simultaneous first sign-in can break the email's unique constraint, which ON CONFLICT (supabase_id) doesn't cover.
		if isUniqueViolation(err) {
			var existing User
			if s.db.WithContext(ctx).Select("id").Take(&existing, "supabase_id = ?", supabaseID).Error == nil {
				return existing.ID, nil
			}
		}
		if err != nil {
			return "", err
		}
	case err != nil:
		return "", err
	case email != "" && (user.Email == nil || *user.Email != email):
		err = s.userByID(ctx, user.ID).Update("email", email).Error
	}
	return user.ID, err
}

func (s *Store) userByID(ctx context.Context, id string) *gorm.DB {
	return s.db.WithContext(ctx).Model(&User{}).Where("id = ?", id)
}

func nilIfEmpty(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func (s *Store) SavePortalProfile(ctx context.Context, id, nuid, fullName string) error {
	storedNUID, storedFullName := nilIfEmpty(nuid), nilIfEmpty(fullName)
	err := s.userByID(ctx, id).
		Where("(nuid IS DISTINCT FROM ? OR full_name IS DISTINCT FROM ?)", storedNUID, storedFullName).
		Updates(map[string]any{"nuid": storedNUID, "full_name": storedFullName}).Error
	if isUniqueViolation(err) {
		return ErrNUIDTaken
	}
	return err
}

func (s *Store) SetPreferredName(ctx context.Context, id, name string) error {
	return s.userByID(ctx, id).Update("preferred_name", nilIfEmpty(name)).Error
}

func (s *Store) SetExpiry(ctx context.Context, id string, expiresAt *time.Time) (bool, error) {
	return changedOneRow(s.userByID(ctx, id).Update("expires_at", expiresAt))
}

// SetRole also grants what the new role brings and the old one didn't, and removes what only the old one brought. It leaves
// alone what both bring, so a revoked grant stays revoked, and anything a member granted by hand.
func (s *Store) SetRole(ctx context.Context, id string, r role.Role) (bool, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock the user while reading their old role, so two role changes can't overlap.
		var user User
		if err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Select("role").Take(&user, "id = ?", id).Error; err != nil {
			return err
		}
		// Save the new role.
		if err := tx.Model(&User{}).Where("id = ?", id).Update("role", r).Error; err != nil {
			return err
		}
		before, after := capability.GrantedWithRole(user.Role), capability.GrantedWithRole(r)
		// Grant what only the new role brings, and log it.
		for _, name := range capabilityNamesMissingFrom(before, after) {
			if _, err := insertGrant(tx, newGrant(id, name, "", ChangedBySystem)); err != nil {
				return err
			}
		}
		// Remove what only the old role brought, except grants made by hand, and log it.
		_, err := revokeGrants(tx, tx.Where("user_id = ? AND capability IN ? AND granted_by_kind = ?",
			id, capabilityNamesMissingFrom(after, before), ActorKindSystem), ChangedBySystem)
		return err
	})
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// capabilityNamesMissingFrom names the capabilities in ps that others lacks.
func capabilityNamesMissingFrom(others, ps []capability.Permission) []capability.Capability {
	var names []capability.Capability
	for _, p := range ps {
		if !slices.Contains(others, p) {
			names = append(names, p.Capability)
		}
	}
	return names
}

func (s *Store) Grants(ctx context.Context, userID string) (grants []capability.Permission, r role.Role, expired bool, err error) {
	var rows []struct {
		Expired    bool
		Role       role.Role
		Capability *capability.Capability
		Modifier   capability.Modifier
	}
	err = s.db.WithContext(ctx).Table("users").
		Select(accountExpired+" AS expired, users.role, g.capability, g.modifier").
		Joins("LEFT JOIN capability_grants g ON g.user_id = users.id").
		Where("users.id = ?", userID).Find(&rows).Error
	if err != nil {
		return nil, "", false, err
	}
	for _, row := range rows {
		r, expired = row.Role, row.Expired
		if row.Capability != nil {
			grants = append(grants, capability.Permission{Capability: *row.Capability, Modifier: row.Modifier})
		}
	}
	return grants, r, expired, nil
}

type Grant struct {
	UserID        string                `json:"-" gorm:"primaryKey"`
	Capability    capability.Capability `json:"capability" gorm:"primaryKey"`
	Modifier      capability.Modifier   `json:"modifier,omitempty" gorm:"primaryKey" doc:"Absent for the capability itself."`
	GrantedByKind ActorKind             `json:"grantedByKind" doc:"system: granted by the app itself rather than by a member."`
	GrantedBy     *string               `json:"grantedBy,omitempty" format:"uuid" doc:"users.id of the member who granted it. Absent when grantedByKind is system, or once that member is deleted."`
	GrantedAt     time.Time             `json:"grantedAt" gorm:"default:now()"`
}

func (Grant) TableName() string { return "capability_grants" }

type User struct {
	ID            string     `json:"id" format:"uuid" gorm:"default:gen_random_uuid()"`
	SupabaseID    string     `json:"supabaseId,omitempty"`
	Email         *string    `json:"email,omitempty"`
	NUID          *string    `json:"nuid,omitempty" gorm:"column:nuid" doc:"From the portal profile. Absent until the user has one and has loaded the app."`
	FullName      *string    `json:"fullName,omitempty" doc:"From the portal profile."`
	PreferredName *string    `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	Role          role.Role  `json:"role"`
	Branch        *string    `json:"branch,omitempty" doc:"A branch's id. Absent until someone sets it."`
	TeamID        *string    `json:"-"`
	Team          *Team      `json:"team,omitempty" doc:"Absent when the user is not on a team."`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty" doc:"When the account stops holding capabilities. Absent if it never expires."`
	Expired       bool       `json:"expired" gorm:"->"`
	AlwaysAdmin   bool       `json:"alwaysAdmin" gorm:"-" doc:"Listed in ALWAYS_ADMIN_EMAILS: always holds access_admin and never expires."`
	CreatedAt     time.Time  `json:"createdAt" gorm:"autoCreateTime:false;default:now()"`
	Grants        []Grant    `json:"grants" gorm:"foreignKey:UserID" nullable:"false" doc:"Capabilities no longer in the catalog are left out."`
}

const accountExpired = `(users.expires_at IS NOT NULL AND users.expires_at <= now())`

func usersWithTeamAndGrants(tx *gorm.DB) *gorm.DB {
	return tx.Model(&User{}).Select("users.*, "+accountExpired+" AS expired").Preload("Team").
		Preload("Grants", func(grants *gorm.DB) *gorm.DB { return grants.Order("capability, modifier") })
}

func hideGrantsOutsideCatalog(user *User) {
	user.Grants = slices.DeleteFunc(user.Grants, func(g Grant) bool { return !capability.InList(g.Capability, g.Modifier) })
}

func (s *Store) GetUser(ctx context.Context, id string) (User, error) {
	var user User
	if err := usersWithTeamAndGrants(s.db.WithContext(ctx)).Take(&user, "id = ?", id).Error; err != nil {
		return User{}, err
	}
	hideGrantsOutsideCatalog(&user)
	return user, nil
}

type ListUsersParams struct {
	Query  string
	Offset int
	Limit  int

	ActiveOnly        bool
	NeverExpireEmails []string // Lowercase. These accounts count as active whatever their expires_at.
}

// Postgres default (0.6) misses one-letter typos in short words: "grce" scores 0.4 against "grace".
const searchThreshold = "0.4"

func (s *Store) ListUsers(ctx context.Context, p ListUsersParams) (users []User, more bool, err error) {
	const byName = "coalesce(preferred_name, full_name, email), id"
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := usersWithTeamAndGrants(tx).Limit(p.Limit + 1).Offset(p.Offset)
		if p.ActiveOnly {
			query = query.Where("(NOT "+accountExpired+" OR lower(email) IN ?)", p.NeverExpireEmails)
		}
		if text := strings.ToLower(strings.TrimSpace(p.Query)); text == "" {
			query = query.Order(byName)
		} else {
			// Transaction-scoped so `<%` (unlike word_similarity(), it can use the trigram index) gets our threshold.
			if err := tx.Exec("SELECT set_config('pg_trgm.word_similarity_threshold', ?, true)", searchThreshold).Error; err != nil {
				return err
			}
			containsText := "%" + escapeLike(text) + "%"
			query = query.Where("(search_text LIKE ? OR ? <% search_text)", containsText, text).
				Clauses(clause.OrderBy{Expression: gorm.Expr(
					"search_text LIKE ? DESC, word_similarity(?, search_text) DESC, "+byName, containsText, text)})
		}
		return query.Find(&users).Error
	}, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, false, err
	}
	users, more = splitPage(users, p.Limit)
	for i := range users {
		hideGrantsOutsideCatalog(&users[i])
	}
	return users, more, nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *Store) UserExists(ctx context.Context, id string) (bool, error) {
	var count int64
	err := s.userByID(ctx, id).Count(&count).Error
	return count > 0, err
}

func newGrant(userID string, c capability.Capability, m capability.Modifier, grantedBy ChangedBy) *Grant {
	return &Grant{UserID: userID, Capability: c, Modifier: m, GrantedByKind: grantedBy.kind(), GrantedBy: grantedBy.memberIDOrNil()}
}

// insertGrant also logs the grant. It does neither when the user already has it.
func insertGrant(tx *gorm.DB, grant *Grant) (inserted bool, err error) {
	created := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(grant)
	if created.Error != nil || created.RowsAffected == 0 {
		return false, created.Error
	}
	return true, tx.Create(&CapabilityGrantEvent{
		UserID: grant.UserID, Capability: string(grant.Capability), Modifier: string(grant.Modifier), Action: capabilityGranted,
		Actor: Actor{Kind: grant.GrantedByKind, ID: grant.GrantedBy},
	}).Error
}

// revokeGrants also logs each grant it removes.
func revokeGrants(tx, matchingGrants *gorm.DB, revokedBy ChangedBy) (revoked int, err error) {
	var grants []Grant
	if err := matchingGrants.Clauses(clause.Returning{}).Delete(&grants).Error; err != nil || len(grants) == 0 {
		return 0, err
	}
	events := make([]CapabilityGrantEvent, len(grants))
	for i, grant := range grants {
		events[i] = CapabilityGrantEvent{
			UserID: grant.UserID, Capability: string(grant.Capability), Modifier: string(grant.Modifier), Action: capabilityRevoked,
			Actor: Actor{Kind: revokedBy.kind(), ID: revokedBy.memberIDOrNil()},
		}
	}
	return len(grants), tx.Create(&events).Error
}

func (s *Store) AddGrant(ctx context.Context, userID string, c capability.Capability, m capability.Modifier, grantedBy ChangedBy) (Grant, error) {
	grant := newGrant(userID, c, m, grantedBy)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		inserted, err := insertGrant(tx, grant)
		if err != nil || inserted {
			return err
		}
		*grant = Grant{}
		return tx.Take(grant, "user_id = ? AND capability = ? AND modifier = ?", userID, c, m).Error
	})
	return *grant, err
}

func (s *Store) DeleteGrant(ctx context.Context, userID string, c capability.Capability, m capability.Modifier, revokedBy ChangedBy) (bool, error) {
	var revoked int
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) (err error) {
		matchingGrants := tx.Where("user_id = ? AND capability = ?", userID, c)
		if m != "" {
			matchingGrants = matchingGrants.Where("modifier = ?", m)
		}
		revoked, err = revokeGrants(tx, matchingGrants, revokedBy)
		return err
	})
	return revoked > 0, err
}

// SetCapabilityModifiers grants c and sets its modifiers to exactly modifiers.
func (s *Store) SetCapabilityModifiers(ctx context.Context, userID string, c capability.Capability, modifiers []capability.Modifier, changedBy ChangedBy) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := insertGrant(tx, newGrant(userID, c, "", changedBy)); err != nil {
			return err
		}
		unwantedGrants := tx.Where("user_id = ? AND capability = ? AND modifier <> ''", userID, c)
		// GORM writes an empty list as NOT IN (NULL), which matches nothing.
		if len(modifiers) > 0 {
			unwantedGrants = unwantedGrants.Where("modifier NOT IN ?", modifiers)
		}
		if _, err := revokeGrants(tx, unwantedGrants, changedBy); err != nil {
			return err
		}
		for _, modifier := range modifiers {
			if _, err := insertGrant(tx, newGrant(userID, c, modifier, changedBy)); err != nil {
				return err
			}
		}
		return nil
	})
}

var testUsers = []struct {
	supabaseID, email, nuid, fullName string
	role                              role.Role
	grants                            []capability.Permission
}{
	{auth.TestModeUser.SupabaseID, auth.TestModeUser.Email, "000000000", "Dev User", role.Member, []capability.Permission{
		{Capability: capability.FinanceDashboard},
		{Capability: capability.FinanceDashboard, Modifier: capability.ManageBudgets},
		{Capability: capability.FinanceDashboard, Modifier: capability.ManageClaims},
	}},
	{"00000000-0000-0000-0000-000000000002", "ada@generatenu.test", "000000002", "Ada Lovelace", role.Lead, nil},
	{"00000000-0000-0000-0000-000000000003", "grace@generatenu.test", "000000003", "Grace Hopper", role.Director, []capability.Permission{
		{Capability: capability.GrantAnyCapability},
		{Capability: capability.FinanceDashboard},
		{Capability: capability.FinanceDashboard, Modifier: capability.ManageClaims},
	}},
}

func (s *Store) SeedTestUsers(ctx context.Context) error {
	for _, u := range testUsers {
		user := User{SupabaseID: u.supabaseID, Email: &u.email, NUID: &u.nuid, FullName: &u.fullName, Role: u.role}
		created := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&user)
		if created.Error != nil {
			return created.Error
		}
		if created.RowsAffected == 0 {
			continue
		}
		for _, g := range slices.Concat(capability.GrantedWithRole(u.role), u.grants) {
			if _, err := s.AddGrant(ctx, user.ID, g.Capability, g.Modifier, ChangedBySystem); err != nil {
				return err
			}
		}
	}
	return s.seedTestFinanceRequests(ctx)
}
