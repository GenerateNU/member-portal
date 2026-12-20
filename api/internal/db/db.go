package db

import (
	"context"
	"embed"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/josh-torre/member-portal/api/internal/config"
)

//go:embed migrations/*.sql
var migrations embed.FS

type DB struct {
	Pool  *pgxpool.Pool
	local *localPostgres
}

func Open(ctx context.Context, cfg config.Config) (*DB, error) {
	d := &DB{}
	url := cfg.DatabaseURL

	if cfg.UseLocalDB() {
		lp, err := startLocalPostgres(cfg.LocalDBDir, cfg.LocalDBPort)
		if err != nil {
			return nil, fmt.Errorf("starting local Postgres: %w", err)
		}
		d.local = lp
		url = lp.url
		slog.Info("local Postgres running", "url", url, "data", lp.dataDir)
	}

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		d.Close()
		return nil, fmt.Errorf("connecting to Postgres: %w", err)
	}
	d.Pool = pool
	if err := pool.Ping(ctx); err != nil {
		d.Close()
		return nil, fmt.Errorf("pinging Postgres: %w", err)
	}

	if err := migrate(ctx, pool); err != nil {
		d.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() {
	if d.Pool != nil {
		d.Pool.Close()
	}
	if d.local != nil {
		if err := d.local.stop(); err != nil {
			slog.Error("stopping local Postgres", "err", err)
		}
	}
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, mustSub(migrations, "migrations"))
	if err != nil {
		return fmt.Errorf("loading migrations: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("running migrations: %w", err)
	}
	for _, r := range results {
		slog.Info("applied migration", "source", r.Source.Path, "duration", r.Duration)
	}
	return nil
}
