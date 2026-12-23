package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/josh-torre/member-portal/api/internal/capability"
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
		err = s.pool.QueryRow(ctx,
			`INSERT INTO users (supabase_id, email) VALUES ($1, NULLIF($2, ''))
			 ON CONFLICT (supabase_id) DO UPDATE SET email = EXCLUDED.email
			 RETURNING id`, supabaseID, email,
		).Scan(&id)
		return id, err
	case err != nil:
		return 0, err
	case email != "" && (stored == nil || *stored != email):
		_, err = s.pool.Exec(ctx, `UPDATE users SET email = $2 WHERE id = $1`, id, email)
	}
	return id, err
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

func (s *Store) Grants(ctx context.Context, userID int64) (grants []capability.Permission, expired bool, err error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+accountExpired+`, g.capability, g.modifier
		 FROM users LEFT JOIN capability_grants g ON g.user_id = users.id
		 WHERE users.id = $1`, userID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var c, m *string
		if err := rows.Scan(&expired, &c, &m); err != nil {
			return nil, false, err
		}
		if c != nil {
			grants = append(grants, capability.Permission{Capability: capability.Capability(*c), Modifier: capability.Modifier(*m)})
		}
	}
	return grants, expired, rows.Err()
}

type Grant struct {
	Capability capability.Capability `json:"capability"`
	Modifier   capability.Modifier   `json:"modifier,omitempty" doc:"Absent for the capability itself."`
	GrantedBy  *int64                `json:"grantedBy,omitempty" doc:"users.id of who granted it."`
	GrantedAt  time.Time             `json:"grantedAt"`
}

type User struct {
	ID            int64      `json:"id"`
	SupabaseID    string     `json:"supabaseId"`
	Email         *string    `json:"email,omitempty"`
	NUID          *string    `json:"nuid,omitempty" doc:"From the portal profile. Absent until the user has one and has loaded the app."`
	FullName      *string    `json:"fullName,omitempty" doc:"From the portal profile."`
	PreferredName *string    `json:"preferredName,omitempty" doc:"Set by the user in this app."`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty" doc:"When the account stops holding capabilities. Absent if it never expires."`
	Expired       bool       `json:"expired"`
	CreatedAt     time.Time  `json:"createdAt"`
	Grants        []Grant    `json:"grants" nullable:"false" doc:"Capabilities no longer in the catalog are left out."`
}

var accountExpired = `(users.expires_at IS NOT NULL AND users.expires_at <= now() AND NOT EXISTS (
	SELECT 1 FROM capability_grants admin_grant
	WHERE admin_grant.user_id = users.id AND admin_grant.modifier = ''
	  AND admin_grant.capability = ANY('{` + adminCapabilityNames() + `}')))`

func adminCapabilityNames() string {
	names := make([]string, len(capability.AdminCapabilities))
	for i, c := range capability.AdminCapabilities {
		names[i] = string(c)
	}
	return strings.Join(names, ",")
}

var userColumns = `id, supabase_id::text, email, nuid, full_name, preferred_name, expires_at,
	` + accountExpired + `, created_at`

func scanUser(r pgx.CollectableRow) (User, error) {
	u := User{Grants: []Grant{}}
	return u, r.Scan(&u.ID, &u.SupabaseID, &u.Email, &u.NUID, &u.FullName, &u.PreferredName,
		&u.ExpiresAt, &u.Expired, &u.CreatedAt)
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

const grantColumns = `capability, modifier, granted_by, granted_at`
