package devtools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/semester"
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
func seedOrgChart(ctx context.Context, db *gorm.DB) error {
	insertMissing := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Session(&gorm.Session{})
	for _, t := range sampleTeams {
		team := store.Team{ID: t.id, Name: t.name, Branch: t.branch, Semester: semester.Fall, Year: 2026}
		if err := insertMissing.Create(&team).Error; err != nil {
			return err
		}
	}

	st := store.New(db)
	n := 0
	for _, g := range sampleGroups {
		var expiresAt *time.Time
		if g.expired {
			yesterday := time.Now().AddDate(0, 0, -1)
			expiresAt = &yesterday
		}
		var branch, teamID *string
		if g.branch != "" {
			branch = &g.branch
		}
		if g.team != "" {
			// The team is looked up, so one that was moved or never added leaves the person without a team.
			var team store.Team
			err := db.WithContext(ctx).Take(&team, "id = ? AND branch = ?", g.team, g.branch).Error
			if err == nil {
				teamID = &team.ID
			} else if !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
		for _, name := range g.names {
			n++
			words := strings.Fields(strings.ToLower(name))
			email := words[0] + "." + words[len(words)-1] + "@generatenu.test"
			user := store.User{
				SupabaseID: fmt.Sprintf("00000000-0000-0000-0001-%012d", n), Email: &email, FullName: &name,
				Role: g.role, ExpiresAt: expiresAt, Branch: branch, TeamID: teamID,
			}
			created := insertMissing.Create(&user)
			if created.Error != nil {
				return created.Error
			}
			if created.RowsAffected == 0 {
				continue
			}
			for _, p := range capability.GrantedWithRole(g.role) {
				if _, err := st.AddGrant(ctx, user.ID, p.Capability, p.Modifier, store.ChangedBySystem); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
