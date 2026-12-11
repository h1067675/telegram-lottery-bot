package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"lottery-bot/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
)

func New(cfg config.DBConfig, log *slog.Logger) (*pgxpool.Pool, error) {
	dsn := cfg.DSN()
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres pool: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("postgres ping: %w", err)
	}

	log.Info("connected to postgres")
	return pool, nil
}

func RunMigrations(pool *pgxpool.Pool, path string) error {
	// Используем стандартный драйвер migrate для применения миграций
	m, err := migrate.New("file://"+path, "postgres://"+pool.Config().ConnConfig.User+":"+pool.Config().ConnConfig.Password+"@"+pool.Config().ConnConfig.Host+":"+fmt.Sprint(pool.Config().ConnConfig.Port)+"/"+pool.Config().ConnConfig.Database+"?sslmode=disable")
	if err != nil {
		return fmt.Errorf("migrate new: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}

	return nil
}
