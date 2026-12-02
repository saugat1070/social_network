package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/saugat1070/social_network/internal/config"
	"github.com/saugat1070/social_network/internal/platform/postgres"
)

func main() {
	cfg := config.NewEnvConfig()
	if cfg.DbConfig.DatabaseUrl == "" {
		fmt.Println("Database connection string must be present.")
		os.Exit(1)
	}
	err := postgres.Migrate(cfg.DbConfig.DatabaseUrl)
	if err != nil {
		// fmt.Printf("Migration failed: %", err)
		slog.Error("Migration failed...", "errors", err)
		os.Exit(1)
	}
	fmt.Println("Migration completed successfully.")
}
