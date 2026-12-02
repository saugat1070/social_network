package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"net/url"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/saugat1070/social_network/db"
)

// connect opens a pool and checks that the database answers
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		slog.Error("Fail connect Database")
		return nil, err
	}
	slog.Info("Database connected...")
	return pool, nil
}

// Migrate applies the migrations that haven't run yet
func Migrate(dsn string) error {
	slog.Info("Running migrations...")
	src, err := iofs.New(db.Migrations, "migrations")
	if err != nil {
		return err
	}

	parsedUrl, err := url.Parse(dsn)
	if err != nil {
		return err
	}
	parsedUrl.Scheme = "pgx5"
	m, err := migrate.NewWithSourceInstance("iofs", src, parsedUrl.String())
	if err != nil {
		return err
	}

	defer m.Close()
	errUp := m.Up()
	switch {
	case errors.Is(errUp, migrate.ErrNoChange):
		slog.Info("No migrations to apply")
	case errUp != nil:
		return fmt.Errorf("migrate up: %w", errUp)
	default:
		return fmt.Errorf("migrate up: %w", errUp)
	}
	version, dirty, errVersion := m.Version()
	if errVersion != nil {
		return fmt.Errorf("migrate version: %w", errVersion)
	}
	fmt.Printf(
		"Migrations applied successfully. Current version: %d, dirty: %v]\n", version, dirty)
	return nil

}
