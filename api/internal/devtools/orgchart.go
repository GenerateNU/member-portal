package devtools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

// Sample teams and people to fill the org chart. Nobody can sign in as them.

type sampleTeam struct{ id, name, branch string }

const (
	compass = "0c000000-0000-4000-8000-000000000001"
	atlas   = "0c000000-0000-4000-8000-000000000002"
	beacon  = "0c000000-0000-4000-8000-000000000003"
	rover   = "0c000000-0000-4000-8000-000000000004"
	sensors = "0c000000-0000-4000-8000-000000000005"
	insight = "0c000000-0000-4000-8000-000000000006"
)

var sampleTeams = []sampleTeam{
	{compass, "Compass", "software"},
	{atlas, "Atlas", "software"},
	{beacon, "Beacon", "software"},
	{rover, "Rover", "hardware"},
	{sensors, "Sensor Array", "hardware"}, // Has no lead.
	{insight, "Insight", "data"},
}

type sampleGroup struct {
	role         role.Role
	branch, team string // Empty: none.
	expired      bool
	names        []string
}

// Supabase ids follow the order of the names, so add new people at the end.
var sampleGroups = []sampleGroup{
	{role: role.ExecutiveDirector, names: []string{"Priya Raman"}},

	{role: role.Director, branch: "software", names: []string{"Marcus Bell", "Sofia Alvarez"}},
	{role: role.Chief, branch: "software", names: []string{"Daniel Okafor"}},
	{role: role.Lead, branch: "software", team: compass, names: []string{"Hana Sato"}},
	{role: role.Member, branch: "software", team: compass, names: []string{
		"Liam Carter", "Noor Haddad", "Ethan Brooks", "Mei Lin", "Jonah Weiss", "Aisha Bello", "Lucas Moreau",
		"Isabella Konstantinopoulou-Vanderbilt Featherstonehaugh", "Owen Gallagher", "Tara Nair",
		"Felix Brandt", "Camila Duarte", "Ravi Menon", "Zoe Whitaker",
	}},
	{role: role.Lead, branch: "software", team: atlas, names: []string{"Andre Silva"}},
	{role: role.Member, branch: "software", team: atlas, names: []string{"Chloe Martin", "Samir Patel", "Nina Volkov", "Caleb Reed"}},
	{role: role.Lead, branch: "software", team: beacon, names: []string{"Leila Farsi"}},
	{role: role.Member, branch: "software", team: beacon, names: []string{"Mateo Rossi", "Grace Kim", "Tyler Nguyen", "Amara Eze"}},
	{role: role.Lead, branch: "software", names: []string{"Julian Frost"}},
	{role: role.Member, branch: "software", names: []string{"Elena Petrova", "Devon Clarke"}},
	{role: role.Member, branch: "software", expired: true, names: []string{"Expired Person"}},

	{role: role.Director, branch: "hardware", names: []string{"Victor Huang"}},
	{role: role.Lead, branch: "hardware", team: rover, names: []string{"Ingrid Larsen"}},
	{role: role.Member, branch: "hardware", team: rover, names: []string{"Omar Aziz", "Bianca Romano", "Kofi Mensah"}},
	{role: role.Member, branch: "hardware", team: sensors, names: []string{"Ruby Coleman", "Arjun Shah", "Wren Holloway", "Diego Ramos"}},

	{role: role.Chief, branch: "data", names: []string{"Yara Mansour"}},
	{role: role.Lead, branch: "data", team: insight, names: []string{"Peter Novak"}},
	{role: role.Member, branch: "data", team: insight, names: []string{"Simone Laurent", "Kenji Mori", "Fatima Zahra", "Cole Jensen"}},

	{role: role.Director, branch: "org_strat", names: []string{"Naomi Feld"}},
	{role: role.Member, branch: "org_strat", names: []string{"Ben Adler", "Sana Iqbal"}},
}

// seedOrgChart adds the missing sample teams and people and leaves existing ones as they are.
func seedOrgChart(ctx context.Context, pool *pgxpool.Pool) error {
	for _, t := range sampleTeams {
		if _, err := pool.Exec(ctx,
			`INSERT INTO teams (id, name, branch, semester, year) VALUES ($1, $2, $3, 'fall', 2026)
			 ON CONFLICT DO NOTHING`, t.id, t.name, t.branch,
		); err != nil {
			return err
		}
	}

	st := store.New(pool)
	n := 0
	for _, g := range sampleGroups {
		var expiresAt *time.Time
		if g.expired {
			yesterday := time.Now().AddDate(0, 0, -1)
			expiresAt = &yesterday
		}
		for _, name := range g.names {
			n++
			words := strings.Fields(strings.ToLower(name))
			email := words[0] + "." + words[len(words)-1] + "@generatenu.test"
			var id string
			// The team is looked up, so one that was moved or never added leaves the person without a team.
			err := pool.QueryRow(ctx,
				`INSERT INTO users (supabase_id, email, full_name, role, expires_at, branch, team_id)
				 VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''),
				         (SELECT id FROM teams WHERE id = NULLIF($7, '')::uuid AND branch = $6))
				 ON CONFLICT DO NOTHING RETURNING id`,
				fmt.Sprintf("00000000-0000-0000-0001-%012d", n), email, name, g.role, expiresAt, g.branch, g.team,
			).Scan(&id)
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return err
			}
			for _, p := range capability.GrantedWithRole(g.role) {
				if _, err := st.AddGrant(ctx, id, p.Capability, p.Modifier, store.ChangedBySystem); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
