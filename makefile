.PHONY: build run clean # Declare targets that are not actual files, but rather commands



build:
	@go build -o bin/api ./cmd/api/main.go

run:build
	@go run cmd/api/main.go

migrate-build:
	@go build -o bin/migrate ./cmd/migrate/main.go

migrate-up:migrate-build
	@go run cmd/migrate/main.go up