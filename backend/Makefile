# ==============================================================================
# Go Echo Template - Backend Makefile
# ==============================================================================

APP_ENV ?= development
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?= postgres
DB_NAME ?= app_db
DB_SSLMODE ?= disable
DB_URL ?= postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

.PHONY: run dev build test test-unit test-integration fmt vet tidy clean migrate-up migrate-down migrate-create mock

## run: Starts the Golang development server
run:
	go run ./cmd/api --env=$(APP_ENV)

## dev: Starts live reload server using Air
dev:
	air

## build: Compiles the application into a binary executable
build:
	go build -o bin/server ./cmd/api

## fmt: Formats all Go source files
fmt:
	gofmt -w .

## vet: Runs go vet across all packages
vet:
	go vet ./...

## mock: Generates mock files for all Repository interfaces using vektra/mockery
mock:
	@echo "==> Generating mocks..."
	rm -rf ./mocks
	mockery --all --dir ./internal/modules --output ./mocks --keeptree

## test: Runs all Unit and Integration tests
test: test-unit test-integration

## test-unit: Runs fast Unit Tests with race detector (No DB required)
test-unit:
	go test -race -v ./internal/... ./pkg/...

## test-integration: Runs Integration Tests with race detector (Requires running server + PostgreSQL)
test-integration:
	go test -race -v ./tests/...

## clean: Removes compiled binaries and Air tmp directory
clean:
	rm -rf bin/ tmp/

## tidy: Cleans up Go modules
tidy:
	go mod tidy
	go mod verify

# ==============================================================================
# Database Migrations (using golang-migrate)
# ==============================================================================

## migrate-up: Applies all pending migrations to the database
migrate-up:
	migrate -path db/migrations -database "$(DB_URL)" -verbose up

## migrate-down: Reverts the last applied migration
migrate-down:
	migrate -path db/migrations -database "$(DB_URL)" -verbose down 1

## migrate-create name=xyz: Creates a new pair of UP and DOWN migration files
migrate-create:
	@if [ -z "$(name)" ]; then echo "Error: Please provide a name (e.g. make migrate-create name=init_schema)"; exit 1; fi
	migrate create -ext sql -dir db/migrations -seq $(name)
