//go:build integration

package integration

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/GenerateNU/member-portal/api/internal/auth"
	"github.com/GenerateNU/member-portal/api/internal/config"
	"github.com/GenerateNU/member-portal/api/internal/db"
	"github.com/GenerateNU/member-portal/api/internal/localfiles"
	"github.com/GenerateNU/member-portal/api/internal/server"
	"github.com/GenerateNU/member-portal/api/internal/store"
)

const adminEmail = "admin@generatenu.test"
const memberPortalURL = "https://members.generatenu.test"

var (
	app         *fiber.App
	database    *db.DB
	receiptsDir string
)

type emailAsTokenAuthenticator struct{}

func (emailAsTokenAuthenticator) Authenticate(_ context.Context, authorization string) (*auth.User, error) {
	email, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok {
		return nil, auth.ErrInvalidToken
	}
	return &auth.User{SupabaseID: supabaseIDForEmail(email), Email: email}, nil
}

func supabaseIDForEmail(email string) string {
	return fmt.Sprintf("%x", md5.Sum([]byte(email)))
}

func TestMain(m *testing.M) {
	code, err := runWithDatabase(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runWithDatabase(m *testing.M) (int, error) {
	dir, err := os.MkdirTemp("", "member-portal-integration-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(dir)

	receiptsDir = filepath.Join(dir, "receipts")
	port, err := freePort()
	if err != nil {
		return 0, err
	}
	ctx := context.Background()
	database, err = db.Open(ctx, config.Config{TestMode: true, LocalDBDir: dir, LocalDBPort: port})
	if err != nil {
		return 0, err
	}
	defer database.Close()
	if err := database.ApplyPendingMigrations(ctx); err != nil {
		return 0, err
	}

	app, _ = server.New(server.Deps{
		Config:       config.Config{AlwaysAdminEmails: []string{adminEmail}, MemberPortalURL: memberPortalURL},
		Store:        store.New(database.Pool),
		Auth:         emailAsTokenAuthenticator{},
		ReceiptFiles: localfiles.NewDirectory(receiptsDir),
	})
	return m.Run(), nil
}

func freePort() (uint32, error) {
	listener, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	addr, ok := listener.Addr().(*net.TCPAddr)
	if !ok {
		return 0, errors.New("listener has no TCP address")
	}
	return uint32(addr.Port), nil
}

func request(t *testing.T, email, method, path, body string, wantStatus int, out any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if email != "" {
		req.Header.Set("Authorization", "Bearer "+email)
	}
	res, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != wantStatus {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, res.StatusCode, wantStatus, data)
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			t.Fatalf("%s %s returned invalid JSON: %v", method, path, err)
		}
	}
}

type member struct {
	ID            string      `json:"id" format:"uuid"`
	PreferredName string      `json:"preferredName"`
	Role          string      `json:"role"`
	Branch        string      `json:"branch"`
	Team          *store.Team `json:"team"`
	ExpiresAt     *time.Time  `json:"expiresAt"`
	Expired       bool        `json:"expired"`
	Capabilities  []struct {
		Capability string   `json:"capability"`
		Modifiers  []string `json:"modifiers"`
	} `json:"capabilities"`
}

func signIn(t *testing.T, email string) member {
	t.Helper()
	var m member
	request(t, email, http.MethodGet, "/api/me", "", http.StatusOK, &m)
	return m
}

func userPath(id string, suffix string) string {
	return fmt.Sprintf("/api/users/%s%s", id, suffix)
}

func TestHealthReportsDatabase(t *testing.T) {
	var health struct{ Status, Database string }
	request(t, "", http.MethodGet, "/api/health", "", http.StatusOK, &health)
	if health.Status != "ok" || health.Database != "ok" {
		t.Errorf("health = %+v, want ok/ok", health)
	}
}

func TestMigrationsAreIdempotent(t *testing.T) {
	if err := database.ApplyPendingMigrations(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestSignInIsRequired(t *testing.T) {
	request(t, "", http.MethodGet, "/api/me", "", http.StatusUnauthorized, nil)
	request(t, "", http.MethodGet, "/api/users", "", http.StatusUnauthorized, nil)
}

func TestSignInKeepsOneUserAndPreferredName(t *testing.T) {
	const email = "preferred-name@generatenu.test"
	first := signIn(t, email)
	request(t, email, http.MethodPut, "/api/me/preferred-name", `{"preferredName":" Ada "}`, http.StatusNoContent, nil)
	second := signIn(t, email)
	if second.ID != first.ID {
		t.Errorf("second sign-in got user %s, want %s", second.ID, first.ID)
	}
	if second.PreferredName != "Ada" {
		t.Errorf("preferredName = %q, want Ada", second.PreferredName)
	}
}

func TestMemberWithoutCapabilitiesCannotEdit(t *testing.T) {
	const email = "no-capabilities@generatenu.test"
	me := signIn(t, email)
	request(t, email, http.MethodPut, userPath(me.ID, "/grants"), `{"capability":"access_admin"}`, http.StatusForbidden, nil)
	request(t, email, http.MethodPut, userPath(me.ID, "/role"), `{"role":"director"}`, http.StatusForbidden, nil)
}

func TestAnyActiveMemberCanReadMembers(t *testing.T) {
	const reader = "reader@generatenu.test"
	const target = "read-target@generatenu.test"
	readerID := signIn(t, reader).ID
	targetID := signIn(t, target).ID
	request(t, target, http.MethodPut, "/api/me/preferred-name", `{"preferredName":"Zebulon"}`, http.StatusNoContent, nil)
	request(t, adminEmail, http.MethodPut, userPath(targetID, "/grants"), `{"capability":"finance_dashboard"}`, http.StatusOK, nil)
	if _, err := database.Pool.Exec(t.Context(), `UPDATE users SET nuid = '001234567' WHERE id = $1`, targetID); err != nil {
		t.Fatal(err)
	}

	type readUser struct {
		ID           string
		NUID         string
		SupabaseID   string
		Grants       []struct{ Capability string }
		Capabilities []struct{ Capability string }
	}
	for _, c := range []struct {
		caller, wantNUID string
		wantSupabaseID   bool
		wantGrants       int
	}{{reader, "", false, 0}, {adminEmail, "001234567", true, 1}} {
		var page struct{ Users []readUser }
		request(t, c.caller, http.MethodGet, "/api/users?q=zebulon", "", http.StatusOK, &page)
		if len(page.Users) != 1 {
			t.Fatalf("%s listed %+v, want only user %s", c.caller, page.Users, targetID)
		}
		var profile readUser
		request(t, c.caller, http.MethodGet, userPath(targetID, ""), "", http.StatusOK, &profile)
		for _, u := range []readUser{page.Users[0], profile} {
			if u.ID != targetID || u.NUID != c.wantNUID || (u.SupabaseID != "") != c.wantSupabaseID || len(u.Grants) != c.wantGrants {
				t.Errorf("%s read %+v, want user %s with NUID %q, a Supabase ID = %t and %d grants",
					c.caller, u, targetID, c.wantNUID, c.wantSupabaseID, c.wantGrants)
			}
		}
		if len(profile.Capabilities) != 2 || profile.Capabilities[0].Capability != "request_funds" || profile.Capabilities[1].Capability != "finance_dashboard" {
			t.Errorf("%s read capabilities %+v, want request_funds and finance_dashboard", c.caller, profile.Capabilities)
		}
	}

	request(t, adminEmail, http.MethodPut, userPath(readerID, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	request(t, reader, http.MethodGet, "/api/users", "", http.StatusForbidden, nil)
	request(t, reader, http.MethodGet, userPath(targetID, ""), "", http.StatusForbidden, nil)
	request(t, reader, http.MethodGet, "/api/teams", "", http.StatusForbidden, nil)
}

func TestExpiredAccountsStayVisible(t *testing.T) {
	const reader = "expired-reader@generatenu.test"
	const expired = "expired-target@generatenu.test"
	signIn(t, reader)
	expiredID := signIn(t, expired).ID
	request(t, expired, http.MethodPut, "/api/me/preferred-name", `{"preferredName":"Quillon"}`, http.StatusNoContent, nil)
	request(t, adminEmail, http.MethodPut, userPath(expiredID, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)

	for query, want := range map[string]int{"?q=quillon": 1, "?q=quillon&activeOnly=true": 0} {
		var page struct{ Users []member }
		request(t, reader, http.MethodGet, "/api/users"+query, "", http.StatusOK, &page)
		if len(page.Users) != want {
			t.Errorf("list with %q = %+v, want %d users", query, page.Users, want)
		}
	}
	request(t, reader, http.MethodGet, userPath(expiredID, ""), "", http.StatusOK, nil)
}

func TestAlwaysAdminsAreListedAsActive(t *testing.T) {
	id := signIn(t, adminEmail).ID
	if _, err := database.Pool.Exec(t.Context(), `UPDATE users SET expires_at = '2020-01-01' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := database.Pool.Exec(context.Background(), `UPDATE users SET expires_at = NULL WHERE id = $1`, id); err != nil {
			t.Error(err)
		}
	})
	var page struct{ Users []member }
	request(t, adminEmail, http.MethodGet, "/api/users?limit=100&activeOnly=true", "", http.StatusOK, &page)
	for _, u := range page.Users {
		if u.ID == id {
			return
		}
	}
	t.Error("an always-admin with a stray expiry is missing from the active list")
}

func TestGrantAndRevokeCapability(t *testing.T) {
	const email = "grants@generatenu.test"
	id := signIn(t, email).ID
	grants := userPath(id, "/grants")

	request(t, adminEmail, http.MethodPut, grants, `{"capability":"finance_dashboard","modifier":"manage_claims"}`, http.StatusUnprocessableEntity, nil)
	request(t, adminEmail, http.MethodPut, grants, `{"capability":"finance_dashboard"}`, http.StatusOK, nil)
	request(t, adminEmail, http.MethodPut, grants, `{"capability":"finance_dashboard","modifier":"manage_claims"}`, http.StatusOK, nil)

	held := signIn(t, email).Capabilities
	if len(held) != 2 || held[0].Capability != "request_funds" || held[1].Capability != "finance_dashboard" || len(held[1].Modifiers) != 1 || held[1].Modifiers[0] != "manage_claims" {
		t.Fatalf("capabilities = %+v, want request_funds, and finance_dashboard with manage_claims", held)
	}

	request(t, adminEmail, http.MethodDelete, grants+"?capability=finance_dashboard", "", http.StatusNoContent, nil)
	request(t, adminEmail, http.MethodDelete, grants+"?capability=finance_dashboard", "", http.StatusNotFound, nil)
	if held := signIn(t, email).Capabilities; len(held) != 1 || held[0].Capability != "request_funds" {
		t.Errorf("capabilities after revoke = %+v, want only request_funds", held)
	}

	var history struct {
		Events []struct{ Action string }
	}
	request(t, adminEmail, http.MethodGet, userPath(id, "/capability-history"), "", http.StatusOK, &history)
	var actions []string
	for _, event := range history.Events {
		actions = append(actions, event.Action)
	}
	if got := strings.Join(actions, ","); got != "revoked,revoked,granted,granted" {
		t.Errorf("history = %s, want revoked,revoked,granted,granted", got)
	}
}

func TestPermissionErrorsListTheCapabilitiesNeeded(t *testing.T) {
	const email = "permission-errors@generatenu.test"
	id := signIn(t, email).ID
	var forbidden struct{ Errors []struct{ Message string } }
	request(t, email, http.MethodPut, userPath(id, "/role"), `{"role":"director"}`, http.StatusForbidden, &forbidden)
	if fmt.Sprint(forbidden.Errors) != "[{Access admin} {Edit roles}]" {
		t.Errorf("errors = %+v, want each capability that would do, by its label", forbidden.Errors)
	}
}

func TestSetCapabilityReplacesModifiers(t *testing.T) {
	const email = "set-capability@generatenu.test"
	id := signIn(t, email).ID
	path := userPath(id, "/capabilities/finance_dashboard")

	for _, modifier := range []string{"manage_budgets", "manage_claims"} {
		request(t, adminEmail, http.MethodPut, path, fmt.Sprintf(`{"modifiers":[%q]}`, modifier), http.StatusOK, nil)
		held := signIn(t, email).Capabilities
		if len(held) != 2 || held[0].Capability != "request_funds" || held[1].Capability != "finance_dashboard" || len(held[1].Modifiers) != 1 || held[1].Modifiers[0] != modifier {
			t.Fatalf("capabilities = %+v, want request_funds, and finance_dashboard with only %s", held, modifier)
		}
	}

	var history struct {
		Events []struct {
			Action, Modifier string
			Actor            struct{ Kind string }
		}
	}
	request(t, adminEmail, http.MethodGet, userPath(id, "/capability-history"), "", http.StatusOK, &history)
	var events []string
	for _, event := range history.Events {
		events = append(events, event.Actor.Kind+" "+event.Action+" "+event.Modifier)
	}
	want := "member granted manage_claims,member revoked manage_budgets,member granted manage_budgets,member granted "
	if got := strings.Join(events, ","); got != want {
		t.Errorf("history = %q, want %q", got, want)
	}
}

func TestExpiredAccountHoldsNoCapabilities(t *testing.T) {
	const email = "expired@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/grants"), `{"capability":"edit_roles"}`, http.StatusOK, nil)
	request(t, email, http.MethodGet, "/api/users", "", http.StatusOK, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	if me := signIn(t, email); !me.Expired || len(me.Capabilities) != 0 {
		t.Errorf("expired = %t with capabilities %+v, want expired with none", me.Expired, me.Capabilities)
	}
	request(t, email, http.MethodGet, "/api/users", "", http.StatusForbidden, nil)
}

func TestOnlyAlwaysAdminsAreExemptFromExpiry(t *testing.T) {
	const email = "new-admin@generatenu.test"
	alwaysAdminID := signIn(t, adminEmail).ID
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/grants"), `{"capability":"access_admin"}`, http.StatusOK, nil)

	request(t, email, http.MethodPut, userPath(alwaysAdminID, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusUnprocessableEntity, nil)
	if me := signIn(t, adminEmail); me.Expired || me.ExpiresAt != nil {
		t.Errorf("always-admin expired = %t, expiresAt = %v, want no expiry", me.Expired, me.ExpiresAt)
	}

	request(t, adminEmail, http.MethodPut, userPath(id, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	if me := signIn(t, email); !me.Expired || len(me.Capabilities) != 0 {
		t.Errorf("granted admin expired = %t with capabilities %+v, want expired with none", me.Expired, me.Capabilities)
	}
}

func TestSetRole(t *testing.T) {
	const email = "role@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), `{"role":"director"}`, http.StatusOK, nil)
	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), `{"role":"emperor"}`, http.StatusUnprocessableEntity, nil)
	if role := signIn(t, email).Role; role != "director" {
		t.Errorf("role = %q, want director", role)
	}
	request(t, adminEmail, http.MethodPut, userPath("00000000-0000-0000-0000-000000999999", "/role"), `{"role":"director"}`, http.StatusNotFound, nil)
}

func TestSetBranch(t *testing.T) {
	const email = "branch@generatenu.test"
	id := signIn(t, email).ID
	path := userPath(id, "/branch")
	request(t, adminEmail, http.MethodPut, path, `{"branch":"software"}`, http.StatusOK, nil)
	request(t, adminEmail, http.MethodPut, path, `{"branch":"catering"}`, http.StatusUnprocessableEntity, nil)
	if branch := signIn(t, email).Branch; branch != "software" {
		t.Errorf("branch = %q, want software", branch)
	}
	request(t, adminEmail, http.MethodPut, path, `{}`, http.StatusOK, nil)
	if branch := signIn(t, email).Branch; branch != "" {
		t.Errorf("branch after clearing = %q, want none", branch)
	}
	request(t, adminEmail, http.MethodPut, userPath("00000000-0000-0000-0000-000000999999", "/branch"), `{"branch":"software"}`, http.StatusNotFound, nil)
}

func TestAnyoneSignedInCanListBranches(t *testing.T) {
	var branches []store.Branch
	request(t, "branch-reader@generatenu.test", http.MethodGet, "/api/branches", "", http.StatusOK, &branches)
	if want := (store.Branch{ID: "org_strat", Name: "Org. Strat", Color: "#ad46ff"}); !slices.Contains(branches, want) {
		t.Errorf("branches = %+v, want %+v among them", branches, want)
	}
}

func createTeam(t *testing.T, name string) store.Team {
	t.Helper()
	var team store.Team
	request(t, adminEmail, http.MethodPost, "/api/teams", fmt.Sprintf(`{"name":%q,"branch":"data","semester":"fall","year":2026}`, name), http.StatusCreated, &team)
	return team
}

func setTeamBody(team store.Team) string { return fmt.Sprintf(`{"teamId":%q}`, team.ID) }

func TestCreateTeam(t *testing.T) {
	team := createTeam(t, " Create Team ")
	if team.Name != "Create Team" || team.Branch != "data" || team.Semester != "fall" || team.Year != 2026 {
		t.Errorf("team = %+v, want Create Team, data, fall 2026", team)
	}
	for _, c := range []struct {
		body string
		want int
	}{
		{`{"name":"create team","branch":"data","semester":"fall","year":2026}`, http.StatusConflict},
		{`{"name":"create team","branch":"data","semester":"spring","year":2026}`, http.StatusCreated},
		{`{"name":"create team","branch":"data","semester":"fall","year":2027}`, http.StatusCreated},
		{`{"name":"  ","branch":"data","semester":"fall","year":2026}`, http.StatusUnprocessableEntity},
		{`{"name":"Bad semester","branch":"data","semester":"summer","year":2026}`, http.StatusUnprocessableEntity},
		{`{"name":"Bad year","branch":"data","semester":"fall","year":26}`, http.StatusUnprocessableEntity},
		{`{"name":"No semester","branch":"data","year":2026}`, http.StatusUnprocessableEntity},
		{`{"name":"Bad branch","branch":"sales","semester":"fall","year":2026}`, http.StatusUnprocessableEntity},
		{`{"name":"No branch","semester":"fall","year":2026}`, http.StatusUnprocessableEntity},
		{`{"name":"No year","branch":"data","semester":"fall"}`, http.StatusUnprocessableEntity},
	} {
		request(t, adminEmail, http.MethodPost, "/api/teams", c.body, c.want, nil)
	}

	var teams []store.Team
	request(t, adminEmail, http.MethodGet, "/api/teams", "", http.StatusOK, &teams)
	if !slices.Contains(teams, team) {
		t.Errorf("teams = %+v, want %+v among them", teams, team)
	}
	var order []string
	for _, listed := range teams {
		if strings.EqualFold(listed.Name, "create team") {
			order = append(order, fmt.Sprintf("%s %d", listed.Semester, listed.Year))
		}
	}
	if got := strings.Join(order, ","); got != "fall 2027,fall 2026,spring 2026" {
		t.Errorf("order = %s, want the newest semester first", got)
	}
}

func TestSetTeam(t *testing.T) {
	const email = "team@generatenu.test"
	id := signIn(t, email).ID
	path := userPath(id, "/team")
	team := createTeam(t, "Set Team")
	setBranch := func(body string) {
		t.Helper()
		request(t, adminEmail, http.MethodPut, userPath(id, "/branch"), body, http.StatusOK, nil)
	}
	request(t, adminEmail, http.MethodPut, path, setTeamBody(team), http.StatusUnprocessableEntity, nil) // They have no branch.
	setBranch(`{"branch":"games"}`)
	request(t, adminEmail, http.MethodPut, path, setTeamBody(team), http.StatusUnprocessableEntity, nil)
	setBranch(`{"branch":"data"}`)
	request(t, adminEmail, http.MethodPut, path, setTeamBody(team), http.StatusOK, nil)
	setBranch(`{"branch":"data"}`)
	request(t, adminEmail, http.MethodPut, path, `{"teamId":"00000000-0000-0000-0000-000000000000"}`, http.StatusUnprocessableEntity, nil)
	if got := signIn(t, email).Team; got == nil || *got != team {
		t.Errorf("team = %+v, want %+v", got, team)
	}
	request(t, adminEmail, http.MethodPut, path, `{}`, http.StatusOK, nil)
	if got := signIn(t, email).Team; got != nil {
		t.Errorf("team after clearing = %+v, want none", got)
	}
	for _, body := range []string{`{"branch":"games"}`, `{}`} {
		setBranch(`{"branch":"data"}`)
		request(t, adminEmail, http.MethodPut, path, setTeamBody(team), http.StatusOK, nil)
		setBranch(body)
		if got := signIn(t, email).Team; got != nil {
			t.Errorf("team after changing branch to %s = %+v, want none", body, got)
		}
	}
	request(t, adminEmail, http.MethodPut, userPath("00000000-0000-0000-0000-000000999999", "/team"), setTeamBody(team), http.StatusNotFound, nil)
}

func setRoleAndBranch(t *testing.T, id string, role, branch string) {
	t.Helper()
	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), fmt.Sprintf(`{"role":%q}`, role), http.StatusOK, nil)
	body := "{}"
	if branch != "" {
		body = fmt.Sprintf(`{"branch":%q}`, branch)
	}
	request(t, adminEmail, http.MethodPut, userPath(id, "/branch"), body, http.StatusOK, nil)
}

func TestOnlyChiefsAndAboveManageBranchesAndTeams(t *testing.T) {
	id := signIn(t, "assigned@generatenu.test").ID
	setRoleAndBranch(t, id, "member", "data")
	team := createTeam(t, "Who Can Assign")
	const ok, created, forbidden = http.StatusOK, http.StatusCreated, http.StatusForbidden
	for _, role := range []string{"member", "lead", "chief", "director", "executive_director"} {
		email := "manager-" + role + "@generatenu.test"
		managerID := signIn(t, email).ID
		setRoleAndBranch(t, managerID, role, "data")
		wantOK, wantCreated, wantAdmin := ok, created, forbidden
		switch role {
		case "member", "lead":
			wantOK, wantCreated = forbidden, forbidden
		case "executive_director":
			wantAdmin = ok
		}
		request(t, email, http.MethodPut, userPath(id, "/branch"), `{"branch":"data"}`, wantOK, nil)
		request(t, email, http.MethodPut, userPath(id, "/team"), setTeamBody(team), wantOK, nil)
		request(t, email, http.MethodPut, userPath(managerID, "/team"), setTeamBody(team), wantOK, nil)
		request(t, email, http.MethodPut, userPath(managerID, "/branch"), `{"branch":"games"}`, wantAdmin, nil)
		request(t, email, http.MethodPost, "/api/teams", fmt.Sprintf(`{"name":"Created by %s","branch":"data","semester":"fall","year":2026}`, role), wantCreated, nil)
		request(t, email, http.MethodGet, "/api/teams", "", ok, nil)
		request(t, email, http.MethodGet, "/api/users", "", ok, nil)
		request(t, email, http.MethodGet, userPath(id, ""), "", ok, nil)
		request(t, email, http.MethodPut, userPath(id, "/role"), `{"role":"member"}`, wantAdmin, nil)
	}
}

func TestOnlyExecutiveDirectorsEditOutsideTheirBranch(t *testing.T) {
	const ok, forbidden = http.StatusOK, http.StatusForbidden
	targetID := signIn(t, "scope-target@generatenu.test").ID
	for _, role := range []string{"lead", "chief", "director", "executive_director"} {
		email := "scoped-" + role + "@generatenu.test"
		editorID := signIn(t, email).ID
		for _, c := range []string{"edit_roles", "edit_account_expiry", "grant_any_capability"} {
			request(t, adminEmail, http.MethodPut, userPath(editorID, "/grants"), fmt.Sprintf(`{"capability":%q}`, c), ok, nil)
		}
		for _, c := range []struct {
			editorBranch, targetBranch string
			inScope                    bool
		}{
			{"data", "data", true}, {"data", "games", false}, {"data", "", false}, {"", "data", false}, {"", "", false},
		} {
			setRoleAndBranch(t, editorID, role, c.editorBranch)
			setRoleAndBranch(t, targetID, "member", c.targetBranch)
			want := forbidden
			if c.inScope || role == "executive_director" {
				want = ok
			}
			request(t, email, http.MethodPut, userPath(targetID, "/role"), `{"role":"member"}`, want, nil)
			request(t, email, http.MethodPut, userPath(targetID, "/expiry"), `{"expiresAt":null}`, want, nil)
			request(t, email, http.MethodPut, userPath(targetID, "/grants"), `{"capability":"finance_dashboard"}`, want, nil)
			if role != "lead" {
				request(t, email, http.MethodPut, userPath(targetID, "/team"), `{}`, want, nil)
			}
		}
	}
}

func TestEditAllBranchesOnlyLiftsTheBranchLimit(t *testing.T) {
	const email = "all-branches@generatenu.test"
	id := signIn(t, email).ID
	targetID := signIn(t, "all-branches-target@generatenu.test").ID
	setRoleAndBranch(t, id, "chief", "data")
	setRoleAndBranch(t, targetID, "member", "games")
	create := func(name string, want int) {
		t.Helper()
		body := fmt.Sprintf(`{"name":%q,"branch":"games","semester":"fall","year":2026}`, name)
		request(t, email, http.MethodPost, "/api/teams", body, want, nil)
	}
	edit := func(want int) {
		t.Helper()
		request(t, email, http.MethodPut, userPath(targetID, "/team"), `{}`, want, nil)
		request(t, email, http.MethodPut, userPath(targetID, "/branch"), `{"branch":"software"}`, want, nil)
	}
	edit(http.StatusForbidden)
	create("Outside", http.StatusForbidden)
	request(t, adminEmail, http.MethodPut, userPath(id, "/grants"), `{"capability":"edit_all_branches"}`, http.StatusOK, nil)
	edit(http.StatusOK)
	create("Outside", http.StatusCreated)
	request(t, email, http.MethodPut, userPath(targetID, "/role"), `{"role":"lead"}`, http.StatusForbidden, nil) // Needs edit_roles too.

	setRoleAndBranch(t, targetID, "director", "games")
	edit(http.StatusForbidden)
}

func TestChiefsAndDirectorsOnlyAssignTheirOwnBranch(t *testing.T) {
	const ok, forbidden = http.StatusOK, http.StatusForbidden
	targetID := signIn(t, "branch-target@generatenu.test").ID
	for _, role := range []string{"chief", "director"} {
		email := "branch-assigner-" + role + "@generatenu.test"
		assignerID := signIn(t, email).ID
		for _, c := range []struct {
			assigner, from, to string
			want               int
		}{
			{"data", "", "data", ok},
			{"data", "", "games", forbidden},
			{"data", "data", "", ok},
			{"data", "data", "games", forbidden},
			{"data", "games", "data", forbidden},
			{"data", "games", "", forbidden},
			{"", "", "data", forbidden},
			{"", "data", "", forbidden},
		} {
			setRoleAndBranch(t, assignerID, role, c.assigner)
			setRoleAndBranch(t, targetID, "member", c.from)
			body := "{}"
			if c.to != "" {
				body = fmt.Sprintf(`{"branch":%q}`, c.to)
			}
			request(t, email, http.MethodPut, userPath(targetID, "/branch"), body, c.want, nil)
		}
	}
}

func TestExecutiveDirectorsAreAccessAdmins(t *testing.T) {
	const email = "executive@generatenu.test"
	id := signIn(t, email).ID
	otherID := signIn(t, "other-executive@generatenu.test").ID
	setRoleAndBranch(t, otherID, "executive_director", "games")
	setRoleAndBranch(t, id, "executive_director", "")
	if held := signIn(t, email).Capabilities; fmt.Sprint(held) != "[{access_admin []} {manage_branches []} {manage_teams []} {request_funds []}]" {
		t.Fatalf("capabilities = %+v, want access_admin, manage_branches, manage_teams and request_funds", held)
	}
	request(t, email, http.MethodPut, userPath(otherID, "/role"), `{"role":"executive_director"}`, http.StatusOK, nil)
	request(t, email, http.MethodPut, userPath(otherID, "/expiry"), `{"expiresAt":null}`, http.StatusOK, nil)
	request(t, email, http.MethodPut, userPath(otherID, "/grants"), `{"capability":"access_admin"}`, http.StatusOK, nil)

	setRoleAndBranch(t, id, "director", "")
	request(t, email, http.MethodPut, userPath(otherID, "/expiry"), `{"expiresAt":null}`, http.StatusForbidden, nil)
}

func TestManageTeamsFollowsTheRoleButCanBeChanged(t *testing.T) {
	const email = "team-manager@generatenu.test"
	id := signIn(t, email).ID
	setRoleAndBranch(t, id, "member", "data")
	grants := userPath(id, "/grants")
	setRole := func(role string) {
		t.Helper()
		request(t, adminEmail, http.MethodPut, userPath(id, "/role"), fmt.Sprintf(`{"role":%q}`, role), http.StatusOK, nil)
	}
	created := 0
	expect := func(when string, canManage bool) {
		t.Helper()
		held := false
		for _, c := range signIn(t, email).Capabilities {
			held = held || c.Capability == "manage_teams"
		}
		if held != canManage {
			t.Errorf("%s: holds manage_teams = %t, want %t", when, held, canManage)
		}
		wantCreate, wantSet := http.StatusForbidden, http.StatusForbidden
		if canManage {
			wantCreate, wantSet = http.StatusCreated, http.StatusOK
		}
		created++
		request(t, email, http.MethodPost, "/api/teams", fmt.Sprintf(`{"name":"Managed %d","branch":"data","semester":"fall","year":2026}`, created), wantCreate, nil)
		request(t, email, http.MethodPut, userPath(id, "/team"), `{}`, wantSet, nil)
	}

	expect("as a member", false)
	setRole("chief")
	expect("as a chief", true)
	request(t, adminEmail, http.MethodDelete, grants+"?capability=manage_teams", "", http.StatusNoContent, nil)
	expect("once revoked", false)
	setRole("director")
	expect("revoked, then promoted again", false)
	setRole("lead")
	setRole("chief")
	expect("back to chief", true)
	setRole("lead")
	expect("dropped below chief", false)

	request(t, adminEmail, http.MethodPut, grants, `{"capability":"manage_teams"}`, http.StatusOK, nil)
	expect("as a lead granted it", true)
	setRole("chief")
	setRole("member")
	expect("granted by hand, then dropped below chief", true)

	var history struct {
		Events []struct {
			Capability, Action string
			Actor              struct{ Kind string }
		}
	}
	request(t, adminEmail, http.MethodGet, userPath(id, "/capability-history"), "", http.StatusOK, &history)
	var events []string
	for _, event := range history.Events {
		if event.Capability == "manage_teams" {
			events = append(events, event.Actor.Kind+" "+event.Action)
		}
	}
	want := "member granted,system revoked,system granted,member revoked,system granted"
	if got := strings.Join(events, ","); got != want {
		t.Errorf("history = %q, want %q", got, want)
	}
}

func TestManageBranchesCanBeGrantedAndRevoked(t *testing.T) {
	const email = "branch-manager@generatenu.test"
	id := signIn(t, email).ID
	otherID := signIn(t, "branch-managed@generatenu.test").ID
	grants := userPath(id, "/grants")
	setRoleAndBranch(t, id, "member", "data")
	request(t, adminEmail, http.MethodPut, grants, `{"capability":"manage_branches"}`, http.StatusOK, nil)
	request(t, email, http.MethodPut, userPath(otherID, "/branch"), `{"branch":"data"}`, http.StatusOK, nil)

	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), `{"role":"chief"}`, http.StatusOK, nil)
	request(t, adminEmail, http.MethodDelete, grants+"?capability=manage_branches", "", http.StatusNoContent, nil)
	request(t, email, http.MethodPut, userPath(otherID, "/branch"), `{"branch":"data"}`, http.StatusForbidden, nil)
}

func TestEditRolesDoesNotCoverBranchesAndTeams(t *testing.T) {
	const email = "only-edit-roles@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/grants"), `{"capability":"edit_roles"}`, http.StatusOK, nil)
	request(t, email, http.MethodPut, userPath(id, "/branch"), `{"branch":"data"}`, http.StatusForbidden, nil)
	request(t, email, http.MethodPut, userPath(id, "/team"), `{}`, http.StatusForbidden, nil)
}

func TestOrgChartShowsActiveMembersWithTheirTeam(t *testing.T) {
	const lead, expired = "org-chart-lead@generatenu.test", "org-chart-expired@generatenu.test"
	leadID, expiredID := signIn(t, lead).ID, signIn(t, expired).ID
	team := createTeam(t, "Org chart team")
	setRoleAndBranch(t, leadID, "lead", "data")
	request(t, adminEmail, http.MethodPut, userPath(leadID, "/team"), setTeamBody(team), http.StatusOK, nil)
	request(t, adminEmail, http.MethodPut, userPath(expiredID, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)

	var members []member
	request(t, lead, http.MethodGet, "/api/org-chart", "", http.StatusOK, &members)
	byID := map[string]member{}
	for _, m := range members {
		byID[m.ID] = m
	}
	if m := byID[leadID]; m.Role != "lead" || m.Branch != "data" || m.Team == nil || *m.Team != team {
		t.Errorf("lead = %+v, want a data lead on %+v", m, team)
	}
	if _, listed := byID[expiredID]; listed {
		t.Error("the org chart lists an expired account")
	}
	request(t, expired, http.MethodGet, "/api/org-chart", "", http.StatusForbidden, nil)
}

func TestExpiredChiefLosesTheirAuthority(t *testing.T) {
	const email = "expired-chief@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/role"), `{"role":"chief"}`, http.StatusOK, nil)
	request(t, email, http.MethodGet, "/api/users", "", http.StatusOK, nil)
	request(t, adminEmail, http.MethodPut, userPath(id, "/expiry"), `{"expiresAt":"2020-01-01T00:00:00Z"}`, http.StatusOK, nil)
	request(t, email, http.MethodGet, "/api/users", "", http.StatusForbidden, nil)
	request(t, email, http.MethodPut, userPath(id, "/branch"), `{"branch":"data"}`, http.StatusForbidden, nil)
}

func TestCannotEditSomeoneRankedAbove(t *testing.T) {
	const editor = "rank-editor@generatenu.test"
	editorID := signIn(t, editor).ID
	for _, c := range []string{"edit_roles", "edit_account_expiry", "grant_any_capability"} {
		request(t, adminEmail, http.MethodPut, userPath(editorID, "/grants"), fmt.Sprintf(`{"capability":%q}`, c), http.StatusOK, nil)
	}
	setRoleAndBranch(t, editorID, "chief", "data")

	edits := []struct{ method, path, body string }{
		{http.MethodPut, "/role", `{"role":"lead"}`},
		{http.MethodPut, "/branch", `{"branch":"data"}`},
		{http.MethodPut, "/team", `{}`},
		{http.MethodPut, "/expiry", `{"expiresAt":null}`},
		{http.MethodPut, "/grants", `{"capability":"finance_dashboard"}`},
		{http.MethodPut, "/capabilities/finance_dashboard", `{"modifiers":[]}`},
		{http.MethodDelete, "/grants?capability=finance_dashboard", ""},
	}
	for _, c := range []struct {
		role    string
		allowed bool
	}{
		{"executive_director", false}, {"director", false}, {"chief", true}, {"lead", true}, {"member", true},
	} {
		id := signIn(t, "ranked-"+c.role+"@generatenu.test").ID
		for _, edit := range edits {
			// Each edit starts from the role under test, since one of them changes it.
			setRoleAndBranch(t, id, c.role, "data")
			want := http.StatusForbidden
			if c.allowed {
				want = http.StatusOK
				if edit.method == http.MethodDelete {
					want = http.StatusNoContent
				}
			}
			request(t, editor, edit.method, userPath(id, edit.path), edit.body, want, nil)
		}
	}
}

func TestCannotGiveARoleAboveYourOwn(t *testing.T) {
	const editor = "role-giver@generatenu.test"
	editorID := signIn(t, editor).ID
	targetID := signIn(t, "role-receiver@generatenu.test").ID
	request(t, adminEmail, http.MethodPut, userPath(editorID, "/grants"), `{"capability":"edit_roles"}`, http.StatusOK, nil)
	setRoleAndBranch(t, editorID, "lead", "data")
	setRoleAndBranch(t, targetID, "member", "data")

	request(t, editor, http.MethodPut, userPath(targetID, "/role"), `{"role":"chief"}`, http.StatusForbidden, nil)
	request(t, editor, http.MethodPut, userPath(editorID, "/role"), `{"role":"chief"}`, http.StatusForbidden, nil)
	request(t, editor, http.MethodPut, userPath(targetID, "/role"), `{"role":"lead"}`, http.StatusOK, nil)
}

func TestMemberSearchToleratesTypos(t *testing.T) {
	const email = "search@generatenu.test"
	id := signIn(t, email).ID
	request(t, email, http.MethodPut, "/api/me/preferred-name", `{"preferredName":"Katherine"}`, http.StatusNoContent, nil)
	for _, query := range []string{"kather", "kathrine"} {
		var page struct{ Users []member }
		request(t, adminEmail, http.MethodGet, "/api/users?q="+query, "", http.StatusOK, &page)
		if len(page.Users) != 1 || page.Users[0].ID != id {
			t.Errorf("search %q = %+v, want only user %s", query, page.Users, id)
		}
	}
}

func TestCapabilityHistoryIsPagedNewestFirst(t *testing.T) {
	id := signIn(t, "history-paging@generatenu.test").ID
	for range 2 {
		request(t, adminEmail, http.MethodPut, userPath(id, "/capabilities/finance_dashboard"), `{"modifiers":[]}`, http.StatusOK, nil)
		request(t, adminEmail, http.MethodPut, userPath(id, "/capabilities/finance_dashboard"), `{"modifiers":["manage_claims"]}`, http.StatusOK, nil)
	}
	var modifiersAndActions []string
	for before := ""; ; {
		var page struct {
			Events     []struct{ Modifier, Action string }
			NextBefore *int64
		}
		request(t, adminEmail, http.MethodGet, userPath(id, "/capability-history?limit=1"+before), "", http.StatusOK, &page)
		for _, e := range page.Events {
			modifiersAndActions = append(modifiersAndActions, e.Modifier+" "+e.Action)
		}
		if page.NextBefore == nil {
			break
		}
		before = fmt.Sprintf("&before=%d", *page.NextBefore)
	}
	want := []string{"manage_claims granted", "manage_claims revoked", "manage_claims granted", " granted"}
	if !slices.Equal(modifiersAndActions, want) {
		t.Errorf("history = %q, want %q", modifiersAndActions, want)
	}
}

func TestNobodyCanChangeTheirOwnExpiry(t *testing.T) {
	email := "own-expiry@generatenu.test"
	id := signIn(t, email).ID
	request(t, adminEmail, http.MethodPut, userPath(id, "/capabilities/edit_account_expiry"), `{"modifiers":[]}`, http.StatusOK, nil)
	for _, ownID := range []string{id, strings.ToUpper(id), strings.ReplaceAll(id, "-", "")} {
		request(t, email, http.MethodPut, userPath(ownID, "/expiry"), `{"expiresAt":"2099-01-01T00:00:00Z"}`, http.StatusForbidden, nil)
	}
}

func TestMalformedIDsAreRefused(t *testing.T) {
	finance := signInFinanceReviewer(t)
	id := signIn(t, "malformed-ids@generatenu.test").ID
	b := createBudget(t, "TEST-MALFORMED-IDS")
	var order financeRequest
	request(t, adminEmail, http.MethodPost, "/api/finance/orders", orderBody(b.ID, "https://example.com"), http.StatusCreated, &order)
	for _, malformedID := range []string{"12", "not-a-uuid", "urn:uuid:" + id} {
		setTeam := fmt.Sprintf(`{"teamId":%q}`, malformedID)
		reviewOrder := fmt.Sprintf(`{"status":"approved","finalCents":null,"lastSeenEventId":%q}`, malformedID)
		for _, c := range []struct{ caller, method, path, body string }{
			{adminEmail, http.MethodGet, userPath(malformedID, ""), ""},
			{adminEmail, http.MethodPut, userPath(id, "/team"), setTeam},
			{finance, http.MethodPut, "/api/finance/budgets/" + malformedID, `{"code":"TEST-MALFORMED-IDS","branchId":null,"teamName":null,"minimumRole":"member","lineItem":"Materials","indexCode":"390255","active":true,"allocatedCents":null}`},
			{finance, http.MethodGet, requestPath(malformedID, ""), ""},
			{finance, http.MethodPut, requestPath(malformedID, "/archived"), `{"archived":true}`},
			{finance, http.MethodPut, requestPath(order.ID, "/status"), reviewOrder},
			{finance, http.MethodGet, requestPath(malformedID, "/receipts/"+id), ""},
			{finance, http.MethodGet, requestPath(order.ID, "/receipts/"+malformedID), ""},
			{finance, http.MethodPost, "/api/finance/orders", orderBody(malformedID, "https://example.com")},
			{finance, http.MethodPut, "/api/finance/orders/" + malformedID, orderBody(b.ID, "https://example.com")},
			{finance, http.MethodPost, "/api/finance/reimbursements", reimbursementBody(malformedID, "2026-01-02")},
			{finance, http.MethodPut, "/api/finance/reimbursements/" + malformedID, reimbursementBody(b.ID, "2026-01-02")},
		} {
			request(t, c.caller, c.method, c.path, c.body, http.StatusUnprocessableEntity, nil)
		}
	}
}
