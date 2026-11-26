package api

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/saugat1070/social_network/internal/platform/postgres"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("Social Network stopped...", "errors", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	addr := cmp.Compare(os.Getenv("ADDR"), ":8081")

	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		fmt.Errorf("connect with postgres: %w", err)
	}
	defer pool.Close()

	if err := postgres.Migrate(url); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// pool connection

	// routes
	mux := http.NewServeMux()

	server := &http.Server{
		Addr:         ":8081",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	errc := make(chan error, 1)
	go func() { errc <- server.ListenAndServe() }()
	slog.Info("Listing", "addr", addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		stop()
	}

	slog.Info("Shutting down")
	shutdownCtx, cancelCtx := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelCtx()

	return server.Shutdown(shutdownCtx)
}
