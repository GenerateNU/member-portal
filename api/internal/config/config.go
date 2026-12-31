package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string
	Port   string

	TestMode bool

	DatabaseURL string
	LocalDBDir  string
	LocalDBPort uint32

	SupabaseURL            string
	SupabasePublishableKey string
	PortalAPIURL           string
	PortalURL              string

	AlwaysAdminEmails []string

	MemberPortalURL       string
	SlackBotToken         string
	SlackFinanceChannelID string

	GoogleDriveCredentialsJSON  string
	GoogleDriveReceiptsFolderID string
	LocalReceiptsDir            string
}

func (c Config) IsProduction() bool { return c.AppEnv == "production" }

func (c Config) UseGoogleDrive() bool { return c.GoogleDriveCredentialsJSON != "" }

func (c Config) UseLocalDB() bool { return !c.IsProduction() && c.DatabaseURL == "" }

func Load() (Config, error) {
	for _, f := range []string{".env", "../.env"} {
		if _, err := os.Stat(f); err == nil {
			if err := godotenv.Load(f); err != nil {
				return Config{}, fmt.Errorf("reading %s: %w", f, err)
			}
		}
	}

	port, err := strconv.ParseUint(get("LOCAL_DB_PORT", "54329"), 10, 32)
	if err != nil {
		return Config{}, fmt.Errorf("LOCAL_DB_PORT: %w", err)
	}

	cfg := Config{
		AppEnv:                 get("APP_ENV", "development"),
		Port:                   get("PORT", "8080"),
		TestMode:               parseBool(os.Getenv("TEST_MODE")),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		LocalDBDir:             get("LOCAL_DB_DIR", ".devdata/postgres"),
		LocalDBPort:            uint32(port),
		SupabaseURL:            strings.TrimRight(get("SUPABASE_URL", ""), "/"),
		SupabasePublishableKey: get("SUPABASE_PUBLISHABLE_KEY", ""),
		PortalAPIURL:           strings.TrimRight(get("PORTAL_API_URL", ""), "/"),
		PortalURL:              strings.TrimRight(get("PORTAL_URL", ""), "/"),
		AlwaysAdminEmails:      parseEmails(os.Getenv("ALWAYS_ADMIN_EMAILS")),
		MemberPortalURL:        strings.TrimRight(get("MEMBER_PORTAL_URL", ""), "/"),
		SlackBotToken:          get("SLACK_BOT_TOKEN", ""),
		SlackFinanceChannelID:  get("SLACK_FINANCE_CHANNEL_ID", ""),

		GoogleDriveCredentialsJSON:  get("GOOGLE_DRIVE_CREDENTIALS_JSON", ""),
		GoogleDriveReceiptsFolderID: get("GOOGLE_DRIVE_RECEIPTS_FOLDER_ID", ""),
		LocalReceiptsDir:            get("LOCAL_RECEIPTS_DIR", ".devdata/receipts"),
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.TestMode && c.IsProduction() {
		return errors.New("TEST_MODE must not be enabled when APP_ENV=production")
	}
	if c.DatabaseURL == "" && c.IsProduction() {
		return errors.New("DATABASE_URL is required when APP_ENV=production")
	}
	if c.UseGoogleDrive() && c.GoogleDriveReceiptsFolderID == "" {
		return errors.New("GOOGLE_DRIVE_RECEIPTS_FOLDER_ID is required with GOOGLE_DRIVE_CREDENTIALS_JSON")
	}
	if c.SlackBotToken != "" && c.SlackFinanceChannelID == "" {
		return errors.New("SLACK_FINANCE_CHANNEL_ID is required with SLACK_BOT_TOKEN")
	}
	if c.TestMode {
		return nil
	}
	var missing []string
	for _, required := range []struct{ name, value string }{
		{"SUPABASE_URL", c.SupabaseURL},
		{"SUPABASE_PUBLISHABLE_KEY", c.SupabasePublishableKey},
		{"PORTAL_API_URL", c.PortalAPIURL},
		{"PORTAL_URL", c.PortalURL},
	} {
		if required.value == "" {
			missing = append(missing, required.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing environment variables for portal sign-in (or set TEST_MODE=true to skip it): %s", strings.Join(missing, ", "))
	}
	return nil
}

func get(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseEmails(s string) []string {
	var out []string
	for _, e := range strings.Split(s, ",") {
		if e = strings.ToLower(strings.TrimSpace(e)); e != "" {
			out = append(out, e)
		}
	}
	return out
}

func parseBool(s string) bool {
	b, _ := strconv.ParseBool(strings.TrimSpace(s))
	return b
}
