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
}

func (c Config) IsProduction() bool { return c.AppEnv == "production" }

func (c Config) UseLocalDB() bool { return c.TestMode && c.DatabaseURL == "" }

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
		AppEnv:      get("APP_ENV", "development"),
		Port:        get("PORT", "8080"),
		TestMode:    parseBool(os.Getenv("TEST_MODE")),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		LocalDBDir:  get("LOCAL_DB_DIR", ".devdata/postgres"),
		LocalDBPort: uint32(port),
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.TestMode && c.IsProduction() {
		return errors.New("TEST_MODE must not be enabled when APP_ENV=production")
	}
	if c.DatabaseURL == "" && !c.TestMode {
		return errors.New("DATABASE_URL is required (or set TEST_MODE=true to run a local Postgres)")
	}
	return nil
}

func get(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseBool(s string) bool {
	b, _ := strconv.ParseBool(strings.TrimSpace(s))
	return b
}
