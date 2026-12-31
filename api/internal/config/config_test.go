package config

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"test mode, no database", Config{AppEnv: "development", TestMode: true}, false},
		{"database, no test mode", Config{AppEnv: "production", DatabaseURL: "postgres://x"}, false},
		{"no database in development", Config{AppEnv: "development"}, false},
		{"no database in production", Config{AppEnv: "production"}, true},
		{"Drive credentials without a folder", Config{TestMode: true, GoogleDriveCredentialsJSON: "{}"}, true},
		{"Drive credentials with a folder", Config{TestMode: true, GoogleDriveCredentialsJSON: "{}", GoogleDriveReceiptsFolderID: "x"}, false},
		{"Slack token without a channel", Config{TestMode: true, SlackBotToken: "x"}, true},
		{"Slack token with a channel", Config{TestMode: true, SlackBotToken: "x", SlackFinanceChannelID: "x"}, false},
		{"test mode in production", Config{AppEnv: "production", TestMode: true, DatabaseURL: "postgres://x"}, true},
	}
	for _, c := range cases {
		c.cfg.SupabaseURL = "https://supabase.test"
		c.cfg.SupabasePublishableKey = "key"
		c.cfg.PortalAPIURL = "https://portal-api.test"
		c.cfg.PortalURL = "https://portal.test"
		if err := c.cfg.validate(); (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}
	if !(Config{}).UseLocalDB() || (Config{DatabaseURL: "x"}).UseLocalDB() || (Config{AppEnv: "production"}).UseLocalDB() {
		t.Error("UseLocalDB should be true only outside production without DATABASE_URL")
	}
}

func TestPortalVariablesAreRequiredOnlyForRealSignIn(t *testing.T) {
	if err := (Config{TestMode: true}).validate(); err != nil {
		t.Errorf("test mode without portal variables: %v", err)
	}
	err := Config{SupabaseURL: "https://supabase.test"}.validate()
	if err == nil {
		t.Fatal("expected an error")
	}
	want := "SUPABASE_PUBLISHABLE_KEY, PORTAL_API_URL, PORTAL_URL"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("err = %q, want %q", err, want)
	}
}

func TestParseEmails(t *testing.T) {
	got := parseEmails(" A@b.c, ,d@e.f ")
	if len(got) != 2 || got[0] != "a@b.c" || got[1] != "d@e.f" {
		t.Errorf("parseEmails = %q", got)
	}
	if parseEmails("") != nil {
		t.Error("empty input should give no emails")
	}
}
