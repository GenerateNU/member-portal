package store

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/GenerateNU/member-portal/api/internal/branch"
	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
)

var ErrNUIDTaken = errors.New("NUID belongs to another user")

func (s *Store) EnsureUser(ctx context.Context, supabaseID, email string) (int64, error) {
	var (
		id     int64
		stored *string
	)
	err := s.pool.QueryRow(ctx, `SELECT id, email FROM users WHERE supabase_id = $1`, supabaseID).Scan(&id, &stored)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// Insert only when missing: ON CONFLICT on every request would burn an identity value each time.
		// One statement, so no other request can see the account without its default capabilities.
		err = s.pool.QueryRow(ctx,
			`WITH ensured AS (
				INSERT INTO users (supabase_id, email) VALUES ($1, NULLIF($2, ''))
				ON CONFLICT (supabase_id) DO UPDATE SET email = EXCLUDED.email
				RETURNING id
			), added AS (
				INSERT INTO capability_grants (user_id, capability, modifier, granted_by_kind)
				SELECT ensured.id, d, '', $4 FROM ensured, unnest($3::text[]) AS d
				ON CONFLICT DO NOTHING
				RETURNING user_id, capability, modifier, granted_by_kind, granted_by
			), logged AS (
				`+logGranted+`
			)
			SELECT id FROM ensured`, supabaseID, email, defaultCapabilityNames(), ActorKindSystem,
		).Scan(&id)
		return id, err
	case err != nil:
		return 0, err
	case email != "" && (stored == nil || *stored != email):
		_, err = s.pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, id, email)
	}
	return id, err
}

func defaultCapabilityNames() []string {
	var names []string
	for _, p := range capability.Defaults() {
		names = append(names, string(p.Capability))
	}
	return names
}

func (s *Store) SavePortalProfile(ctx context.Context, id int64, nuid, fullName string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE users SET nuid = NULLIF($2, ''), full_name = NULLIF($3, '')
		 WHERE id = $1 AND (nuid IS DISTINCT FROM NULLIF($2, '') OR full_name IS DISTINCT FROM NULLIF($3, ''))`,
		id, nuid, fullName)
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
		return ErrNUIDTaken
	}
	return err
}

func (s *Store) SetPreferredName(ctx context.Context, id int64, name string) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET preferred_name = NULLIF($2, '') WHERE id = $1`, id, name)
	return err
}

func (s *Store) SetExpiry(ctx context.Context, id int64, expiresAt *time.Time) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE users SET expires_at = $2 WHERE id = $1`, id, expiresAt)
	return tag.RowsAffected() == 1, err
}

// SetRole also grants what the new role brings and the old one didn't, and removes what only the old one brought. It leaves
// alone what both bring, so a revoked grant stays revoked, and anything a member granted by hand.
func (s *Store) SetRole(ctx context.Context, id int64, r role.Role) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var old role.Role
	err = tx.QueryRow(ctx, `SELECT role FROM users WHERE id = $1 FOR UPDATE`, id).Scan(&old)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET role = $2 WHERE id = $1`, id, r); err != nil {
		return false, err
	}

	before, after := capability.GrantedWithRole(old), capability.GrantedWithRole(r)
	kind, memberID := ChangedBySystem.kind(), ChangedBySystem.memberIDOrNil()
	if _, err := tx.Exec(ctx,
		`WITH added AS (
			INSERT INTO capability_grants (user_id, capability, modifier, granted_by_kind, granted_by)
			SELECT $1, c, '', $3, $4 FROM unnest($2::text[]) AS c
			ON CONFLICT DO NOTHING
			RETURNING user_id, capability, modifier, granted_by_kind, granted_by
		)
		`+logGranted,
		id, capabilityNamesMissingFrom(before, after), kind, memberID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx,
		`WITH removed AS (
			DELETE FROM capability_grants
			WHERE user_id = $1 AND capability = ANY($2) AND granted_by_kind = $3
			RETURNING user_id, capability, modifier
		)
		`+logRevoked,
		id, capabilityNamesMissingFrom(after, before), ActorKindSystem, kind, memberID); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// capabilityNamesMissingFrom names the capabilities in ps that others lacks.
func capabilityNamesMissingFrom(others, ps []capability.Permission) []string {
	names := []string{}
	for _, p := range ps {
		if !slices.Contains(others, p) {
			names = append(names, string(p.Capability))
		}
	}
	return names
}

// SetBranch also takes the user off their team if they change branch, since a team belongs to one.
func (s *Store) SetBranch(ctx context.Context, id int64, b *branch.Branch) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE users SET branch = $2, team_id = CASE WHEN branch = $2 THEN team_id END WHERE id = $1`, id, b)
	return tag.RowsAffected() == 1, err
}

func (s *Store) Grants(ctx context.Context, userID int64) (grants []capability.Permission, r role.Role, expired bool, err error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+accountExpired+`, users.role, g.capability, g.modifier
		 FROM users LEFT JOIN capability_grants g ON g.user_id = users.id
		 WHERE users.id = $1`, userID)
	if err != nil {
		return nil, "", false, err
	}
	var c, m *string
	_, err = pgx.ForEachRow(rows, []any{&expired, &r, &c, &m}, func() error {
		if c != nil {
			grants = append(grants, capability.Permission{Capability: capability.Capability(*c), Modifier: capability.Modifier(*m)})
		}
		return nil
	})
	if err != nil {
		return nil, "", false, err
	}
	return grants, r, expired, nil
}

type Grant struct {
	Capability    capability.Capability `json:"capability"`
	Modifier      capability.Modifier   `json:"modifier,omitempty" doc:"Absent for the capability itself."`
	GrantedByKind ActorKind             `json:"grantedByKind" doc:"system: granted by the app itself rather than by a member."`
	GrantedBy     *int64                `json:"grantedBy,omitempty" doc:"users.id of the member who granted it. Absent when grantedByKind is system, or once that member is deleted."`
	GrantedAt     time.Time             `json:"grantedAt"`
}

type User struct {
	ID            int64          `json:"id"`
	SupabaseID    string         `json:"supabaseId,omitempty"`
	Email         *string        `json:"email,omitempty"`
	NUID          *string        `json:"nuid,omitempty" doc:"From the portal profile. Absent until the user has one and has loaded the app."`
	FullName      *string        `json:"fullName,omitempty" doc:"From the portal profile."`
	PreferredName *string        `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	Role          role.Role      `json:"role"`
	Branch        *branch.Branch `json:"branch,omitempty" doc:"Absent until someone sets it."`
	Team          *Team          `json:"team,omitempty" doc:"Absent when the user is not on a team."`
	ExpiresAt     *time.Time     `json:"expiresAt,omitempty" doc:"When the account stops holding capabilities. Absent if it never expires."`
	Expired       bool           `json:"expired"`
	AlwaysAdmin   bool           `json:"alwaysAdmin" doc:"Listed in ALWAYS_ADMIN_EMAILS: always holds access_admin and never expires."`
	CreatedAt     time.Time      `json:"createdAt"`
	Grants        []Grant        `json:"grants" nullable:"false" doc:"Capabilities no longer in the catalog are left out."`
}

const accountExpired = `(users.expires_at IS NOT NULL AND users.expires_at <= now())`

const userColumns = `id, supabase_id::text, email, nuid, full_name, preferred_name, role, branch,
	(SELECT json_build_object('id', id, 'name', name, 'branch', branch, 'semester', semester, 'year', year) FROM teams WHERE teams.id = users.team_id),
	expires_at,
	` + accountExpired + `, created_at`

func scanUser(r pgx.CollectableRow) (User, error) {
	u := User{Grants: []Grant{}}
	return u, r.Scan(&u.ID, &u.SupabaseID, &u.Email, &u.NUID, &u.FullName, &u.PreferredName, &u.Role,
		&u.Branch, &u.Team, &u.ExpiresAt, &u.Expired, &u.CreatedAt)
}

func (s *Store) GetUser(ctx context.Context, id int64) (User, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id)
	if err != nil {
		return User{}, err
	}
	u, err := pgx.CollectExactlyOneRow(rows, scanUser)
	if err != nil {
		return User{}, err
	}
	rows, err = s.pool.Query(ctx,
		`SELECT `+grantColumns+` FROM capability_grants WHERE user_id = $1 ORDER BY capability, modifier`, id)
	if err != nil {
		return User{}, err
	}
	grants, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Grant])
	if err != nil {
		return User{}, err
	}
	for _, g := range grants {
		if capability.InList(g.Capability, g.Modifier) {
			u.Grants = append(u.Grants, g)
		}
	}
	return u, nil
}

const grantColumns = `capability, modifier, granted_by_kind, granted_by, granted_at`

// grantFields are the scan destinations for grantColumns.
func grantFields(g *Grant) []any {
	return []any{&g.Capability, &g.Modifier, &g.GrantedByKind, &g.GrantedBy, &g.GrantedAt}
}

type ListUsersParams struct {
	Query  string
	Offset int
	Limit  int

	IncludeExpired    bool
	NeverExpireEmails []string // Lowercase. These accounts count as active whatever their expires_at.
}

// Postgres default (0.6) misses one-letter typos in short words: "grce" scores 0.4 against "grace".
const searchThreshold = "0.4"

func (s *Store) ListUsers(ctx context.Context, p ListUsersParams) (users []User, more bool, err error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	const listed = `($3::boolean OR NOT ` + accountExpired + ` OR lower(email) = ANY($4::text[]))`
	const byName = `coalesce(preferred_name, full_name, email), id`
	var rows pgx.Rows
	if q := strings.ToLower(strings.TrimSpace(p.Query)); q == "" {
		rows, err = tx.Query(ctx,
			`SELECT `+userColumns+` FROM users WHERE `+listed+` ORDER BY `+byName+` LIMIT $1 OFFSET $2`,
			p.Limit+1, p.Offset, p.IncludeExpired, p.NeverExpireEmails)
	} else {
		// Transaction-scoped so `<%` (unlike word_similarity(), it can use the trigram index) gets our threshold.
		if _, err = tx.Exec(ctx, `SELECT set_config('pg_trgm.word_similarity_threshold', $1, true)`, searchThreshold); err != nil {
			return nil, false, err
		}
		rows, err = tx.Query(ctx,
			`SELECT `+userColumns+` FROM users
			 WHERE (search_text LIKE $6 OR $5 <% search_text) AND `+listed+`
			 ORDER BY search_text LIKE $6 DESC, word_similarity($5, search_text) DESC, `+byName+`
			 LIMIT $1 OFFSET $2`,
			p.Limit+1, p.Offset, p.IncludeExpired, p.NeverExpireEmails, q, "%"+escapeLike(q)+"%")
	}
	if err != nil {
		return nil, false, err
	}
	users, err = pgx.CollectRows(rows, scanUser)
	if err != nil {
		return nil, false, err
	}
	users, more = splitPage(users, p.Limit)
	if len(users) == 0 {
		return users, false, nil
	}

	ids := make([]int64, len(users))
	index := make(map[int64]int, len(users))
	for i, u := range users {
		ids[i] = u.ID
		index[u.ID] = i
	}
	rows, err = tx.Query(ctx,
		`SELECT user_id, `+grantColumns+` FROM capability_grants WHERE user_id = ANY($1) ORDER BY user_id, capability, modifier`,
		ids)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			userID int64
			g      Grant
		)
		if err := rows.Scan(append([]any{&userID}, grantFields(&g)...)...); err != nil {
			return nil, false, err
		}
		if i, ok := index[userID]; ok && capability.InList(g.Capability, g.Modifier) {
			users[i].Grants = append(users[i].Grants, g)
		}
	}
	return users, more, rows.Err()
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (s *Store) UserExists(ctx context.Context, id int64) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

const insertGrantEvents = `INSERT INTO capability_grant_events (user_id, capability, modifier, action, actor_kind, actor_id) `

// logGranted records the rows of a CTE named added.
const logGranted = insertGrantEvents + `SELECT user_id, capability, modifier, 'granted', granted_by_kind, granted_by FROM added`

// logRevoked records the rows of a CTE named removed. The query's $4 and $5 must be the actor's kind and id.
const logRevoked = insertGrantEvents + `SELECT user_id, capability, modifier, 'revoked', $4::text, $5::bigint FROM removed`

func (s *Store) AddGrant(ctx context.Context, userID int64, c capability.Capability, m capability.Modifier, grantedBy ChangedBy) (Grant, error) {
	var g Grant
	err := s.pool.QueryRow(ctx,
		`WITH added AS (
			INSERT INTO capability_grants (user_id, capability, modifier, granted_by_kind, granted_by)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, capability, modifier) DO NOTHING
			RETURNING user_id, `+grantColumns+`
		), logged AS (
			`+logGranted+`
		)
		SELECT `+grantColumns+` FROM added`,
		userID, c, m, grantedBy.kind(), grantedBy.memberIDOrNil(),
	).Scan(grantFields(&g)...)
	if errors.Is(err, pgx.ErrNoRows) {
		err = s.pool.QueryRow(ctx,
			`SELECT `+grantColumns+` FROM capability_grants WHERE user_id = $1 AND capability = $2 AND modifier = $3`,
			userID, c, m,
		).Scan(grantFields(&g)...)
	}
	return g, err
}

func (s *Store) DeleteGrant(ctx context.Context, userID int64, c capability.Capability, m capability.Modifier, revokedBy ChangedBy) (bool, error) {
	var revoked int
	err := s.pool.QueryRow(ctx,
		`WITH removed AS (
			DELETE FROM capability_grants
			WHERE user_id = $1 AND capability = $2 AND ($3 = '' OR modifier = $3)
			RETURNING user_id, capability, modifier
		), logged AS (
			`+logRevoked+`
		)
		SELECT count(*) FROM removed`,
		userID, c, m, revokedBy.kind(), revokedBy.memberIDOrNil(),
	).Scan(&revoked)
	return revoked > 0, err
}

// SetCapabilityModifiers grants c and sets its modifiers to exactly modifiers.
func (s *Store) SetCapabilityModifiers(ctx context.Context, userID int64, c capability.Capability, modifiers []capability.Modifier, changedBy ChangedBy) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	kind, memberID := changedBy.kind(), changedBy.memberIDOrNil()
	if _, err := tx.Exec(ctx,
		`WITH added AS (
			INSERT INTO capability_grants (user_id, capability, modifier, granted_by_kind, granted_by)
			VALUES ($1, $2, '', $3, $4) ON CONFLICT DO NOTHING
			RETURNING user_id, capability, modifier, granted_by_kind, granted_by
		)
		`+logGranted,
		userID, c, kind, memberID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`WITH removed AS (
			DELETE FROM capability_grants
			WHERE user_id = $1 AND capability = $2 AND modifier <> '' AND NOT modifier = ANY($3)
			RETURNING user_id, capability, modifier
		)
		`+logRevoked,
		userID, c, modifierNames(modifiers), kind, memberID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`WITH added AS (
			INSERT INTO capability_grants (user_id, capability, modifier, granted_by_kind, granted_by)
			SELECT $1, $2, m, $3, $4 FROM unnest($5::text[]) AS m
			ON CONFLICT DO NOTHING
			RETURNING user_id, capability, modifier, granted_by_kind, granted_by
		)
		`+logGranted,
		userID, c, kind, memberID, modifierNames(modifiers)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func modifierNames(mods []capability.Modifier) []string {
	out := make([]string, len(mods))
	for i, m := range mods {
		out[i] = string(m)
	}
	return out
}

var testUsers = []struct {
	supabaseID, email, nuid, fullName string
	role                              role.Role
	grants                            []capability.Permission
}{
	{"00000000-0000-0000-0000-000000000002", "ada@generatenu.test", "000000002", "Ada Lovelace", role.Lead, nil},
	{"00000000-0000-0000-0000-000000000003", "grace@generatenu.test", "000000003", "Grace Hopper", role.Director, []capability.Permission{
		{Capability: capability.GrantAnyCapability},
		{Capability: capability.FinanceDashboard},
		{Capability: capability.FinanceDashboard, Modifier: capability.CreateClaims},
	}},
}

func (s *Store) SeedTestUsers(ctx context.Context) error {
	for _, u := range testUsers {
		var id int64
		err := s.pool.QueryRow(ctx,
			`INSERT INTO users (supabase_id, email, nuid, full_name, role) VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT DO NOTHING RETURNING id`, u.supabaseID, u.email, u.nuid, u.fullName, u.role,
		).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		for _, g := range slices.Concat(capability.Defaults(), capability.GrantedWithRole(u.role), u.grants) {
			if _, err := s.AddGrant(ctx, id, g.Capability, g.Modifier, ChangedBySystem); err != nil {
				return err
			}
		}
	}
	return nil
}
