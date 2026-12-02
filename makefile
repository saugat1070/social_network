
APP_NAME := social_network
MAIN_FILE := ./cmd/api/main.go
BIN_MAIN_FILE := ./bin/api
BIN_MIGRATE_FILE := ./bin/migrate

# AIR related variables
GOBIN := $(shell go env GOPATH)/bin
AIR := $(GOBIN)/air

.PHONY: build run clean # Declare targets that are not actual files, but rather commands

dev:$(AIR)
	$(AIR)
build:
	@go build -o $(BIN_MAIN_FILE) $(MAIN_FILE)

run:build
	@go run $(MAIN_FILE)

migrate-build:
	@go build -o bin/migrate ./cmd/migrate/main.go

migrate-up:migrate-build
	@go run cmd/migrate/main.go up

install-dev-tools:
	@go install github.com/air-verse/air@latest