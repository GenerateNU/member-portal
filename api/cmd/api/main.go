package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

	"github.com/josh-torre/member-portal/api/internal/config"
	"github.com/josh-torre/member-portal/api/internal/db"
	"github.com/josh-torre/member-portal/api/internal/server"
	"github.com/josh-torre/member-portal/api/internal/store"
)

func main() {
	var err error
	subcommand := ""
	if len(os.Args) > 1 {
		subcommand = os.Args[1]
	}
	switch subcommand {
	case "openapi":
		err = writeOpenAPI(os.Args[2:])
	case "migrate":
		err = applyPendingMigrations()
	case "":
		err = serve()
	default:
		err = fmt.Errorf("unknown subcommand %q", subcommand)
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

	database, err := db.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer database.Close()

	if !cfg.IsProduction() {
		if err := database.ApplyPendingMigrations(ctx); err != nil {
			return err
		}
	}

	app, _ := server.New(server.Deps{
		Config: cfg,
		Store:  store.New(database.Pool),
	})

	errc := make(chan error, 1)
	go func() {
		if cfg.IsProduction() {
			slog.Info("API listening", "port", cfg.Port)
		} else {
			slog.Info("API listening", "addr", "http://localhost:"+cfg.Port, "docs", "http://localhost:"+cfg.Port+"/api/docs")
		}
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

func applyPendingMigrations() error {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := db.Connect(ctx, url)
	if err != nil {
		return err
	}
	defer database.Close()
	return database.ApplyPendingMigrations(ctx)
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
