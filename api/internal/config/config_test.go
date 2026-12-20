package config

import "testing"

func TestValidate(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"test mode, no database", Config{AppEnv: "development", TestMode: true}, false},
		{"database, no test mode", Config{AppEnv: "production", DatabaseURL: "postgres://x"}, false},
		{"no database, no test mode", Config{AppEnv: "development"}, true},
		{"test mode in production", Config{AppEnv: "production", TestMode: true, DatabaseURL: "postgres://x"}, true},
	}
	for _, c := range cases {
		if err := c.cfg.validate(); (err != nil) != c.wantErr {
			t.Errorf("%s: err = %v, wantErr %v", c.name, err, c.wantErr)
		}
	}
	if !(Config{TestMode: true}).UseLocalDB() || (Config{TestMode: true, DatabaseURL: "x"}).UseLocalDB() {
		t.Error("UseLocalDB should be true only in test mode without DATABASE_URL")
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
