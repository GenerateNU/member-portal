package db

import (
	"context"
	"embed"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/GenerateNU/member-portal/api/internal/config"
)

//go:embed migrations/*.sql
var migrations embed.FS

type DB struct {
	Pool  *pgxpool.Pool
	Gorm  *gorm.DB
	local *localPostgres
}

func Open(ctx context.Context, cfg config.Config) (*DB, error) {
	if !cfg.UseLocalDB() {
		return Connect(ctx, cfg.DatabaseURL)
	}
	lp, err := startLocalPostgres(cfg.LocalDBDir, cfg.LocalDBPort)
	if err != nil {
		return nil, fmt.Errorf("starting local Postgres: %w", err)
	}
	slog.Info("local Postgres running", "url", lp.url, "data", lp.dataDir)
	d, err := Connect(ctx, lp.url)
	if err != nil {
		if stopErr := lp.stop(); stopErr != nil {
			slog.Error("stopping local Postgres", "err", stopErr)
		}
		return nil, err
	}
	d.local = lp
	return d, nil
}

func Connect(ctx context.Context, url string) (*DB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connecting to Postgres: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging Postgres: %w", err)
	}
	// SQL and its values hold member details, so GORM must not log them.
	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: stdlib.OpenDBFromPool(pool)}), &gorm.Config{
		SkipDefaultTransaction: true,
		Logger:                 logger.Discard,
	})
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("opening GORM: %w", err)
	}
	return &DB{Pool: pool, Gorm: gormDB}, nil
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

func (d *DB) ApplyPendingMigrations(ctx context.Context) error {
	sqlDB := stdlib.OpenDBFromPool(d.Pool)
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
