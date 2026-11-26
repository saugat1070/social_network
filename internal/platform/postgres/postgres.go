package postgres

import (
	"context"
	"errors"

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
		return nil, err
	}
	return pool, nil
}

// Migrate applies the migrations that haven't run yet
func Migrate(dsn string) error {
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
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil

}
