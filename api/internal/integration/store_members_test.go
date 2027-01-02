//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/GenerateNU/member-portal/api/internal/capability"
	"github.com/GenerateNU/member-portal/api/internal/role"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

const unknownID = "00000000-0000-0000-0000-000000999999"

func addMember(t *testing.T, email string) (id string) {
	t.Helper()
	id, err := dataStore.EnsureUser(t.Context(), supabaseIDForEmail(email), email)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func getUser(t *testing.T, id string) store.User {
	t.Helper()
	user, err := dataStore.GetUser(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func executeSQL(t *testing.T, statement string, args ...any) {
	t.Helper()
	if _, err := database.Pool.Exec(t.Context(), statement, args...); err != nil {
		t.Fatal(err)
	}
}

func countRows(t *testing.T, tableAndCondition string, args ...any) (count int) {
	t.Helper()
	if err := database.Pool.QueryRow(t.Context(), `SELECT count(*) FROM `+tableAndCondition, args...).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func describeGrants(grants []store.Grant) string {
	var descriptions []string
	for _, grant := range grants {
		descriptions = append(descriptions, fmt.Sprintf("%s/%s by %s", grant.Capability, grant.Modifier, grant.GrantedByKind))
	}
	return strings.Join(descriptions, ", ")
}

func capabilityEvents(t *testing.T, userID string) []store.CapabilityGrantEvent {
	t.Helper()
	events, more, err := dataStore.CapabilityHistory(t.Context(), userID, nil, 100)
	if err != nil || more {
		t.Fatalf("history more = %t, err = %v", more, err)
	}
	return events
}

func textOrNone(text *string) string {
	if text == nil {
		return "none"
	}
	return *text
}

func TestNewUserGetsDatabaseDefaults(t *testing.T) {
	id := addMember(t, "defaults@generatenu.test")
	user := getUser(t, id)
	if user.ID != id || user.SupabaseID == "" || textOrNone(user.Email) != "defaults@generatenu.test" || user.Role != role.Member {
		t.Errorf("user = %+v, want a member with the ID, Supabase ID and email given", user)
	}
	if user.NUID != nil || user.FullName != nil || user.PreferredName != nil || user.Branch != nil || user.Team != nil || user.ExpiresAt != nil || user.Expired {
		t.Errorf("user = %+v, want every optional field absent", user)
	}
	if age := time.Since(user.CreatedAt); age < -time.Minute || age > time.Minute {
		t.Errorf("createdAt = %s, want now", user.CreatedAt)
	}
}

func TestEnsureUserKeepsEmailCurrent(t *testing.T) {
	supabaseID := supabaseIDForEmail("ensure-user")
	ensure := func(email, wantStored string) {
		t.Helper()
		id, err := dataStore.EnsureUser(t.Context(), supabaseID, email)
		if err != nil {
			t.Fatal(err)
		}
		if stored := textOrNone(getUser(t, id).Email); stored != wantStored {
			t.Errorf("email after signing in with %q = %s, want %s", email, stored, wantStored)
		}
	}
	ensure("", "none")
	ensure("before@generatenu.test", "before@generatenu.test")
	ensure("after@generatenu.test", "after@generatenu.test")
	ensure("", "after@generatenu.test")
	if _, err := dataStore.EnsureUser(t.Context(), supabaseIDForEmail("another-without-email"), ""); err != nil {
		t.Errorf("second user without an email: %v", err)
	}
	if count := countRows(t, `users WHERE supabase_id = $1`, supabaseID); count != 1 {
		t.Errorf("%d users share a Supabase ID, want 1", count)
	}
}

func TestSimultaneousFirstSignInsAllGetTheSameUser(t *testing.T) {
	for attempt := range 20 {
		email := fmt.Sprintf("simultaneous-%d@generatenu.test", attempt)
		ids := make([]string, 12)
		var signIns sync.WaitGroup
		for i := range ids {
			signIns.Go(func() {
				id, err := dataStore.EnsureUser(context.Background(), supabaseIDForEmail(email), email)
				if err != nil {
					t.Error(err)
				}
				ids[i] = id
			})
		}
		signIns.Wait()
		if distinct := slices.Compact(ids); len(distinct) != 1 || distinct[0] == "" {
			t.Errorf("sign-ins returned IDs %q, want one", distinct)
		}
	}
}

func TestAnotherUsersEmailIsStillRefused(t *testing.T) {
	const email = "email-owner@generatenu.test"
	addMember(t, email)
	supabaseID := supabaseIDForEmail("not-the-email-owner")
	if id, err := dataStore.EnsureUser(t.Context(), supabaseID, email); err == nil || id != "" {
		t.Errorf("EnsureUser with another user's email = %q, %v, want an error", id, err)
	}
	if count := countRows(t, `users WHERE supabase_id = $1`, supabaseID); count != 0 {
		t.Errorf("%d users created, want none", count)
	}
}

func TestProfileFieldsCanBeCleared(t *testing.T) {
	id := addMember(t, "profile-fields@generatenu.test")
	otherID := addMember(t, "profile-fields-other@generatenu.test")
	save := func(nuid, fullName, preferredName string) store.User {
		t.Helper()
		if err := dataStore.SavePortalProfile(t.Context(), id, nuid, fullName); err != nil {
			t.Fatal(err)
		}
		if err := dataStore.SetPreferredName(t.Context(), id, preferredName); err != nil {
			t.Fatal(err)
		}
		return getUser(t, id)
	}
	if user := save("007700770", "Full Name", "Preferred"); textOrNone(user.NUID) != "007700770" || textOrNone(user.FullName) != "Full Name" || textOrNone(user.PreferredName) != "Preferred" {
		t.Errorf("user = %+v, want all three saved", user)
	}
	if err := dataStore.SavePortalProfile(t.Context(), otherID, "007700770", "Other"); !errors.Is(err, store.ErrNUIDTaken) {
		t.Errorf("saving a taken NUID = %v, want ErrNUIDTaken", err)
	}
	if user := getUser(t, otherID); user.NUID != nil || user.FullName != nil {
		t.Errorf("user after a refused profile = %+v, want it unchanged", user)
	}
	if user := save("007700770", "", ""); textOrNone(user.NUID) != "007700770" || user.FullName != nil || user.PreferredName != nil {
		t.Errorf("user = %+v, want only the NUID left", user)
	}
	if user := save("", "", ""); user.NUID != nil {
		t.Errorf("NUID = %s, want none", *user.NUID)
	}
}

func TestExpiryCanBeSetAndCleared(t *testing.T) {
	id := addMember(t, "expiry-fields@generatenu.test")
	past, future := time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	for _, c := range []struct {
		expiresAt *time.Time
		expired   bool
	}{{&past, true}, {&future, false}, {nil, false}} {
		if found, err := dataStore.SetExpiry(t.Context(), id, c.expiresAt); err != nil || !found {
			t.Fatalf("SetExpiry = %t, %v", found, err)
		}
		user := getUser(t, id)
		_, _, expired, err := dataStore.Grants(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if user.Expired != c.expired || expired != c.expired || (user.ExpiresAt == nil) != (c.expiresAt == nil) {
			t.Errorf("expiry %v gave user %v, %t and grants %t, want expired = %t", c.expiresAt, user.ExpiresAt, user.Expired, expired, c.expired)
		}
		if c.expiresAt != nil && user.ExpiresAt.Sub(*c.expiresAt).Abs() > time.Millisecond {
			t.Errorf("expiresAt = %s, want %s", user.ExpiresAt, c.expiresAt)
		}
	}
}

func TestEditsToUnknownUsersReportNoUser(t *testing.T) {
	branch := "data"
	for name, edit := range map[string]func() (bool, error){
		"SetExpiry":  func() (bool, error) { return dataStore.SetExpiry(t.Context(), unknownID, nil) },
		"SetRole":    func() (bool, error) { return dataStore.SetRole(t.Context(), unknownID, role.Chief) },
		"SetBranch":  func() (bool, error) { return dataStore.SetBranch(t.Context(), unknownID, &branch) },
		"SetTeam":    func() (bool, error) { return dataStore.SetTeam(t.Context(), unknownID, nil) },
		"UserExists": func() (bool, error) { return dataStore.UserExists(t.Context(), unknownID) },
		"DeleteGrant": func() (bool, error) {
			return dataStore.DeleteGrant(t.Context(), unknownID, capability.EditRoles, "", store.ChangedBySystem)
		},
	} {
		if found, err := edit(); found || err != nil {
			t.Errorf("%s = %t, %v, want false without an error", name, found, err)
		}
	}
	if _, err := dataStore.GetUser(t.Context(), unknownID); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("GetUser = %v, want ErrNotFound", err)
	}
	if grants, userRole, expired, err := dataStore.Grants(t.Context(), unknownID); len(grants) != 0 || userRole != "" || expired || err != nil {
		t.Errorf("Grants = %v, %q, %t, %v, want nothing without an error", grants, userRole, expired, err)
	}
	if exists, err := dataStore.UserExists(t.Context(), addMember(t, "exists@generatenu.test")); !exists || err != nil {
		t.Errorf("UserExists for a user = %t, %v", exists, err)
	}
}

func TestEmptyMemberListsAreNotNull(t *testing.T) {
	id := addMember(t, "empty-lists@generatenu.test")
	users, more, err := dataStore.ListUsers(t.Context(), store.ListUsersParams{Query: "zzzzqqqqxxxx", Limit: 5})
	if err != nil || more {
		t.Fatalf("ListUsers more = %t, err = %v", more, err)
	}
	events := capabilityEvents(t, id)
	listed, _, err := dataStore.ListUsers(t.Context(), store.ListUsersParams{Limit: 1})
	if err != nil || len(listed) != 1 {
		t.Fatalf("ListUsers = %v, %v, want one user", listed, err)
	}
	for name, list := range map[string]any{"users": users, "events": events, "a user's grants": getUser(t, id).Grants, "a listed user's grants": listed[0].Grants} {
		if encoded, err := json.Marshal(list); err != nil || string(encoded) == "null" {
			t.Errorf("%s = %s, %v, want a list", name, encoded, err)
		}
	}
}

func TestGrantingTwiceKeepsTheFirstGrant(t *testing.T) {
	id := addMember(t, "grant-twice@generatenu.test")
	granterID := addMember(t, "grant-twice-granter@generatenu.test")
	grant := func(changedBy store.ChangedBy) store.Grant {
		t.Helper()
		grant, err := dataStore.AddGrant(t.Context(), id, capability.EditRoles, "", changedBy)
		if err != nil {
			t.Fatal(err)
		}
		return grant
	}
	first, second := grant(store.ChangedByMember(granterID)), grant(store.ChangedBySystem)
	if first.Capability != capability.EditRoles || first.GrantedByKind != store.ActorKindMember || textOrNone(first.GrantedBy) != granterID || first.GrantedAt.IsZero() {
		t.Errorf("first grant = %+v, want it from the member", first)
	}
	if second.GrantedByKind != first.GrantedByKind || textOrNone(second.GrantedBy) != granterID || !second.GrantedAt.Equal(first.GrantedAt) {
		t.Errorf("second grant = %+v, want the first, %+v", second, first)
	}
	events := capabilityEvents(t, id)
	if len(events) != 1 {
		t.Fatalf("events = %+v, want one", events)
	}
	event := events[0]
	if event.ID == "" || event.Action != "granted" || event.Actor.Kind != store.ActorKindMember || textOrNone(event.Actor.ID) != granterID ||
		textOrNone(event.Actor.Name) != "grant-twice-granter@generatenu.test" || !event.OccurredAt.Equal(first.GrantedAt) {
		t.Errorf("event = %+v, want the first grant's granter and time", event)
	}
}

func TestSystemGrantsHaveNoGranter(t *testing.T) {
	id := addMember(t, "system-grant@generatenu.test")
	grant, err := dataStore.AddGrant(t.Context(), id, capability.EditRoles, "", store.ChangedBySystem)
	if err != nil || grant.GrantedByKind != store.ActorKindSystem || grant.GrantedBy != nil {
		t.Errorf("grant = %+v, %v, want it from the system", grant, err)
	}
	if event := capabilityEvents(t, id)[0]; event.Actor.Kind != store.ActorKindSystem || event.Actor.ID != nil || event.Actor.Name != nil {
		t.Errorf("actor = %+v, want only the system kind", event.Actor)
	}
}

func TestRevokingAModifierKeepsTheCapability(t *testing.T) {
	id := addMember(t, "revoke-modifier@generatenu.test")
	setModifiers(t, id, capability.ManageBudgets, capability.ManageClaims)
	revoke := func(modifier capability.Modifier, wantFound bool, wantGrants string) {
		t.Helper()
		found, err := dataStore.DeleteGrant(t.Context(), id, capability.FinanceDashboard, modifier, store.ChangedBySystem)
		if err != nil || found != wantFound {
			t.Fatalf("DeleteGrant(%q) = %t, %v, want %t", modifier, found, err, wantFound)
		}
		if grants := describeGrants(getUser(t, id).Grants); grants != wantGrants {
			t.Errorf("grants after revoking %q = %s, want %s", modifier, grants, wantGrants)
		}
	}
	revoke(capability.ManageBudgets, true, "finance_dashboard/ by system, finance_dashboard/manage_claims by system")
	revoke(capability.ManageBudgets, false, "finance_dashboard/ by system, finance_dashboard/manage_claims by system")
	revoke("", true, "")
}

func setModifiers(t *testing.T, userID string, modifiers ...capability.Modifier) {
	t.Helper()
	if err := dataStore.SetCapabilityModifiers(t.Context(), userID, capability.FinanceDashboard, modifiers, store.ChangedBySystem); err != nil {
		t.Fatal(err)
	}
}

func TestClearingModifiersKeepsOtherGrants(t *testing.T) {
	id := addMember(t, "clear-modifiers@generatenu.test")
	otherID := addMember(t, "clear-modifiers-other@generatenu.test")
	if _, err := dataStore.AddGrant(t.Context(), id, capability.EditRoles, "", store.ChangedBySystem); err != nil {
		t.Fatal(err)
	}
	setModifiers(t, id, capability.ManageBudgets, capability.ManageClaims)
	setModifiers(t, otherID, capability.ManageBudgets)
	before := len(capabilityEvents(t, id))
	setModifiers(t, id, capability.ManageBudgets, capability.ManageClaims)
	if after := len(capabilityEvents(t, id)); after != before {
		t.Errorf("setting the same modifiers again added %d events, want none", after-before)
	}

	setModifiers(t, id)
	if grants := describeGrants(getUser(t, id).Grants); grants != "edit_roles/ by system, finance_dashboard/ by system" {
		t.Errorf("grants after clearing = %s, want both capabilities without modifiers", grants)
	}
	if grants := describeGrants(getUser(t, otherID).Grants); !strings.Contains(grants, "manage_budgets") {
		t.Errorf("another user's grants = %s, want them unchanged", grants)
	}
	if after := len(capabilityEvents(t, id)); after != before+2 {
		t.Errorf("clearing two modifiers added %d events, want 2", after-before)
	}
}

func TestFailedCapabilityChangeSavesNothing(t *testing.T) {
	id := addMember(t, "failed-change@generatenu.test")
	setModifiers(t, id, capability.ManageBudgets)
	grantsBefore, eventsBefore := describeGrants(getUser(t, id).Grants), len(capabilityEvents(t, id))
	unknownMember := store.ChangedByMember(unknownID)
	if err := dataStore.SetCapabilityModifiers(t.Context(), id, capability.FinanceDashboard, []capability.Modifier{capability.ManageClaims}, unknownMember); err == nil {
		t.Error("SetCapabilityModifiers by an unknown member succeeded")
	}
	if _, err := dataStore.AddGrant(t.Context(), id, capability.EditRoles, "", unknownMember); err == nil {
		t.Error("AddGrant by an unknown member succeeded")
	}
	if _, err := dataStore.DeleteGrant(t.Context(), id, capability.FinanceDashboard, "", unknownMember); err == nil {
		t.Error("DeleteGrant by an unknown member succeeded")
	}
	if grants, events := describeGrants(getUser(t, id).Grants), len(capabilityEvents(t, id)); grants != grantsBefore || events != eventsBefore {
		t.Errorf("after failed changes: %s with %d events, want %s with %d", grants, events, grantsBefore, eventsBefore)
	}
}

func TestGrantsOutsideTheCatalogAreHidden(t *testing.T) {
	id := addMember(t, "retired-grant@generatenu.test")
	executeSQL(t, `UPDATE users SET preferred_name = 'Wolfgang' WHERE id = $1`, id)
	executeSQL(t, `INSERT INTO capability_grants (user_id, capability, granted_by_kind) VALUES ($1, 'retired', 'system'), ($1, 'edit_roles', 'system')`, id)
	users, _, err := dataStore.ListUsers(t.Context(), store.ListUsersParams{Query: "wolfgang", Limit: 5})
	if err != nil || len(users) != 1 {
		t.Fatalf("users = %+v, %v, want one", users, err)
	}
	for _, user := range []store.User{getUser(t, id), users[0]} {
		if grants := describeGrants(user.Grants); grants != "edit_roles/ by system" {
			t.Errorf("grants = %s, want only edit_roles", grants)
		}
	}
}

func TestRoleChangeWaitsForOneInProgress(t *testing.T) {
	id := addMember(t, "role-race@generatenu.test")
	inProgress, err := database.Pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer inProgress.Rollback(context.Background()) //nolint:errcheck
	if _, err := inProgress.Exec(t.Context(), `UPDATE users SET role = 'chief' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := inProgress.Exec(t.Context(),
		`INSERT INTO capability_grants (user_id, capability, granted_by_kind) VALUES ($1, 'manage_teams', 'system')`, id); err != nil {
		t.Fatal(err)
	}

	changed := make(chan error, 1)
	go func() {
		_, err := dataStore.SetRole(context.Background(), id, role.Member)
		changed <- err
	}()
	for deadline := time.Now().Add(10 * time.Second); countRows(t, `pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`) == 0; {
		if time.Now().After(deadline) {
			t.Fatal("the second role change never waited for the first")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if err := inProgress.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := <-changed; err != nil {
		t.Fatal(err)
	}
	if user := getUser(t, id); user.Role != role.Member || len(user.Grants) != 0 {
		t.Errorf("%s with grants %s, want a member without the chief's grants", user.Role, describeGrants(user.Grants))
	}
}

func TestMemberPagesHoldEveryMemberOnceWithTheirOwnDetails(t *testing.T) {
	team, err := dataStore.CreateTeam(t.Context(), "Paged Team", "data", "fall", 2031)
	if err != nil {
		t.Fatal(err)
	}
	const memberCount = 7
	for i := range memberCount {
		id := addMember(t, fmt.Sprintf("paged-%d@generatenu.test", i))
		executeSQL(t, `UPDATE users SET preferred_name = $2 WHERE id = $1`, id, fmt.Sprintf("Xiomara %d", i))
		if i%2 == 0 {
			executeSQL(t, `UPDATE users SET branch = 'data', team_id = $2 WHERE id = $1`, id, team.ID)
			setModifiers(t, id, capability.ManageClaims)
		}
	}
	var listed []string
	for offset := 0; ; offset += 3 {
		users, more, err := dataStore.ListUsers(t.Context(), store.ListUsersParams{Query: "xiomara", Offset: offset, Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		for _, user := range users {
			index := len(listed)
			listed = append(listed, textOrNone(user.PreferredName))
			onTeam := user.Team != nil && *user.Team == team
			if onTeam != (index%2 == 0) || len(user.Grants) != 2*((index+1)%2) {
				t.Errorf("%s has team %+v and grants %s", *user.PreferredName, user.Team, describeGrants(user.Grants))
			}
		}
		if !more {
			break
		}
	}
	if want := "Xiomara 0,Xiomara 1,Xiomara 2,Xiomara 3,Xiomara 4,Xiomara 5,Xiomara 6"; strings.Join(listed, ",") != want {
		t.Errorf("listed %q, want %s", listed, want)
	}
}

func TestMemberSearchTreatsWildcardsAsText(t *testing.T) {
	for i, name := range []string{"Vex_One", "VexAOne", `Vex\One`, "Vex%One", "Vex?One", "Vex@One"} {
		executeSQL(t, `UPDATE users SET preferred_name = $2 WHERE id = $1`, addMember(t, fmt.Sprintf("wildcard-%d@generatenu.test", i)), name)
	}
	for _, query := range []string{"Vex_One", `Vex\One`, "Vex%One", "Vex?One", "Vex@One"} {
		users, _, err := dataStore.ListUsers(t.Context(), store.ListUsersParams{Query: query, Limit: 10})
		if err != nil || len(users) == 0 {
			t.Fatalf("search %q = %v, %v", query, users, err)
		}
		if first := textOrNone(users[0].PreferredName); first != query {
			t.Errorf("search %q found %q first", query, first)
		}
	}
}

func TestActiveOnlyListKeepsExemptEmails(t *testing.T) {
	const email = "exempt@generatenu.test"
	id := addMember(t, email)
	executeSQL(t, `UPDATE users SET preferred_name = 'Ulyssa', expires_at = now() - interval '1 day' WHERE id = $1`, id)
	for _, c := range []struct {
		name   string
		params store.ListUsersParams
		want   int
	}{
		{"everyone", store.ListUsersParams{}, 1},
		{"active without exemptions", store.ListUsersParams{ActiveOnly: true}, 0},
		{"active with others exempt", store.ListUsersParams{ActiveOnly: true, NeverExpireEmails: []string{"someone@else.test"}}, 0},
		{"active with them exempt", store.ListUsersParams{ActiveOnly: true, NeverExpireEmails: []string{"someone@else.test", email}}, 1},
	} {
		c.params.Query, c.params.Limit = "ulyssa", 5
		users, _, err := dataStore.ListUsers(t.Context(), c.params)
		if err != nil || len(users) != c.want {
			t.Errorf("%s = %d users, %v, want %d", c.name, len(users), err, c.want)
		}
	}
}

func TestDeletedMembersStayInHistoryWithoutAName(t *testing.T) {
	id := addMember(t, "history-target@generatenu.test")
	granterID := addMember(t, "history-granter@generatenu.test")
	if _, err := dataStore.AddGrant(t.Context(), id, capability.EditRoles, "", store.ChangedByMember(granterID)); err != nil {
		t.Fatal(err)
	}
	executeSQL(t, `DELETE FROM users WHERE id = $1`, granterID)
	if actor := capabilityEvents(t, id)[0].Actor; actor.Kind != store.ActorKindMember || actor.ID != nil || actor.Name != nil {
		t.Errorf("actor = %+v, want a member without an ID or name", actor)
	}
	if grant := getUser(t, id).Grants[0]; grant.GrantedByKind != store.ActorKindMember || grant.GrantedBy != nil {
		t.Errorf("grant = %+v, want a member without an ID", grant)
	}
}
