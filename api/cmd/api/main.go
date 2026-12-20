package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/josh-torre/member-portal/api/internal/auth"
	"github.com/josh-torre/member-portal/api/internal/config"
	"github.com/josh-torre/member-portal/api/internal/db"
	"github.com/josh-torre/member-portal/api/internal/portal"
	"github.com/josh-torre/member-portal/api/internal/server"
	"github.com/josh-torre/member-portal/api/internal/store"
)

func main() {
	var err error
	if len(os.Args) > 1 && os.Args[1] == "openapi" {
		err = writeOpenAPI(os.Args[2:])
	} else {
		err = serve()
	}
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func serve() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.TestMode {
		slog.Warn("TEST_MODE is on: authentication is skipped and every request is the dev user")
	}

	database, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer database.Close()

	var authn auth.Authenticator = auth.TestModeAuthenticator{}
	if !cfg.TestMode {
		if authn, err = auth.NewSupabaseAuthenticator(ctx, cfg.SupabaseURL); err != nil {
			return err
		}
	}

	st := store.New(database.Pool)
	if cfg.TestMode {
		if err := st.SeedTestUsers(ctx); err != nil {
			return fmt.Errorf("seeding test users: %w", err)
		}
	}

	app, _ := server.New(server.Deps{
		Config: cfg,
		Store:  st,
		Auth:   authn,
		Portal: portal.NewClient(cfg.PortalAPIURL),
	})

	errc := make(chan error, 1)
	go func() {
		slog.Info("API listening", "addr", "http://localhost:"+cfg.Port, "docs", "http://localhost:"+cfg.Port+"/api/docs")
		errc <- app.Listen(":"+cfg.Port, fiber.ListenConfig{DisableStartupMessage: true})
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return app.ShutdownWithContext(shutdownCtx)
}

func writeOpenAPI(args []string) error {
	fs := flag.NewFlagSet("openapi", flag.ExitOnError)
	out := fs.String("o", "", "write to this file instead of stdout (.yaml/.yml for YAML)")
	_ = fs.Parse(args)

	_, api := server.New(server.Deps{})
	var (
		data []byte
		err  error
	)
	if ext := strings.ToLower(filepath.Ext(*out)); ext == ".yaml" || ext == ".yml" {
		data, err = api.OpenAPI().YAML()
	} else {
		var raw []byte
		if raw, err = json.Marshal(api.OpenAPI()); err == nil {
			var buf bytes.Buffer
			err = json.Indent(&buf, raw, "", "  ")
			buf.WriteByte('\n')
			data = buf.Bytes()
		}
	}
	if err != nil {
		return fmt.Errorf("building OpenAPI document: %w", err)
	}
	if *out == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}
