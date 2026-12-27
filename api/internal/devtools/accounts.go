package devtools

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

type account struct {
	email, name, description string

	supabaseID string
	nuid       string // Empty: the account has no portal profile.
	role       role.Role
	expired    bool
	grants     []capability.Permission
}

var accounts = []account{
	// store.SeedTestUsers adds these two first, so they need no role or grants here.
	{
		email: "ada@generatenu.test", name: "Ada Lovelace", description: "Lead, no capabilities",
		supabaseID: "00000000-0000-0000-0000-000000000002", nuid: "000000002",
	},
	{
		email: "grace@generatenu.test", name: "Grace Hopper", description: "Director, can grant any capability and create claims",
		supabaseID: "00000000-0000-0000-0000-000000000003", nuid: "000000003",
	},
	{
		email: "alan@generatenu.test", name: "Alan Turing", description: "Member, no capabilities",
		supabaseID: "00000000-0000-0000-0000-000000000004", nuid: "000000004", role: role.Member,
	},
	{
		email: "margaret@generatenu.test", name: "Margaret Hamilton", description: "Executive director, access admin",
		supabaseID: "00000000-0000-0000-0000-000000000005", nuid: "000000005", role: role.ExecutiveDirector,
		grants: []capability.Permission{capability.AccessAdmin.Permission()},
	},
	{
		email: "katherine@generatenu.test", name: "Katherine Johnson", description: "Chief, can edit roles",
		supabaseID: "00000000-0000-0000-0000-000000000006", nuid: "000000006", role: role.Chief,
		grants: []capability.Permission{capability.EditRoles.Permission()},
	},
	{
		email: "dorothy@generatenu.test", name: "Dorothy Vaughan", description: "Lead, can edit account expiry",
		supabaseID: "00000000-0000-0000-0000-000000000007", nuid: "000000007", role: role.Lead,
		grants: []capability.Permission{capability.EditAccountExpiry.Permission()},
	},
	{
		email: "annie@generatenu.test", name: "Annie Easley", description: "Member, can manage claims",
		supabaseID: "00000000-0000-0000-0000-000000000008", nuid: "000000008", role: role.Member,
		grants: []capability.Permission{
			capability.FinanceDashboard.Permission(),
			capability.FinanceDashboard.WithModifier(capability.ManageClaims),
		},
	},
	{
		email: "edsger@generatenu.test", name: "Edsger Dijkstra", description: "Expired access admin, holds nothing",
		supabaseID: "00000000-0000-0000-0000-000000000009", nuid: "000000009", role: role.Director, expired: true,
		grants: []capability.Permission{capability.AccessAdmin.Permission()},
	},
	{
		email: "new@generatenu.test", name: "New account", description: "Member, no portal profile",
		supabaseID: "00000000-0000-0000-0000-000000000010", role: role.Member,
	},
}

func findAccount(email string) (account, bool) {
	for _, a := range accounts {
		if a.email == email {
			return a, true
		}
	}
	return account{}, false
}

// seedAccounts adds the missing accounts and leaves existing ones as they are.
func seedAccounts(ctx context.Context, pool *pgxpool.Pool) error {
	st := store.New(pool)
	for _, a := range accounts {
		if a.role == "" {
			continue
		}
		var fullName string
		if a.nuid != "" {
			fullName = a.name
		}
		var expiresAt *time.Time
		if a.expired {
			yesterday := time.Now().AddDate(0, 0, -1)
			expiresAt = &yesterday
		}
		var id int64
		err := pool.QueryRow(ctx,
			`INSERT INTO users (supabase_id, email, nuid, full_name, role, expires_at)
			 VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''), $5, $6)
			 ON CONFLICT DO NOTHING RETURNING id`, a.supabaseID, a.email, a.nuid, fullName, a.role, expiresAt,
		).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		for _, g := range slices.Concat(capability.Defaults(), capability.GrantedWithRole(a.role), a.grants) {
			if _, err := st.AddGrant(ctx, id, g.Capability, g.Modifier, store.ChangedBySystem); err != nil {
				return err
			}
		}
	}
	return nil
}
