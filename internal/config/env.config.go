package config

import (
	"os"

	"github.com/joho/godotenv"
)

type EnvConfig struct {
	DbConfig DbEnvConfig
}

type DbEnvConfig struct {
	DatabaseUrl string
}

func GetEnv(key string, defaultValue string) string {
	if err := godotenv.Load(); err != nil {
		return defaultValue
	}
	value := os.Getenv(key)
	return value
}

func NewEnvConfig() *EnvConfig {
	return &EnvConfig{
		DbConfig: DbEnvConfig{
			DatabaseUrl: GetEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/social_network?sslmode=disable"),
		},
	}
}
