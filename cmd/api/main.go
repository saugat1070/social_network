package main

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

	"github.com/saugat1070/social_network/internal/auth"
	"github.com/saugat1070/social_network/internal/config"
	"github.com/saugat1070/social_network/internal/feed"
	"github.com/saugat1070/social_network/internal/platform/postgres"
	"github.com/saugat1070/social_network/internal/posts"
	"github.com/saugat1070/social_network/internal/user"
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

	cfg := config.NewEnvConfig()
	url := cfg.DbConfig.DatabaseUrl
	if url == "" {
		return errors.New("DATABASE_URL is not set")
	}
	addr := cmp.Or(config.GetEnv("ADDR", ":8081"), ":8081")

	ttl, err := time.ParseDuration(cmp.Or(config.GetEnv("JWT_TTL", "24h"), "24h"))
	if err != nil {
		return fmt.Errorf("parse JWT_TTL: %w", err)
	}
	jwtManager, err := auth.NewJWT(config.GetEnv("JWT_SECRET", ""), ttl)
	if err != nil {
		return err
	}

	pool, err := postgres.Connect(ctx, url)
	if err != nil {
		return fmt.Errorf("connect with postgres: %w", err)
	}
	defer pool.Close()

	// if err := postgres.Migrate(url); err != nil {
	// 	return fmt.Errorf("migrate: %w", err)
	// }

	// routes
	mux := http.NewServeMux()
	// pool connection
	u := user.New(pool, jwtManager)
	mux.HandleFunc("POST /create", u.CreateUser)
	mux.HandleFunc("POST /login", u.Login)

	mux.HandleFunc("POST /users/{id}/follow", u.Auth(u.Follow))
	mux.HandleFunc("DELETE /users/{id}/follow", u.Auth(u.Follow))

	p := posts.New(pool)
	mux.HandleFunc("POST /post", u.Auth(p.CreatePost))
	mux.HandleFunc("GET /users/{id}/posts", p.List)

	// routes for feed
	f := feed.New(pool)
	mux.HandleFunc("GET /feed", u.Auth(f.List))

	server := &http.Server{
		Addr:         string(addr),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	errc := make(chan error, 1)
	go func() { errc <- server.ListenAndServe() }()
	slog.Info("Server is Running", "port: ", addr)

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
