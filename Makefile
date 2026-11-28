.PHONY: help dev run build test test-cover vet lint tidy seed swag \
	migrate-create migrate-up migrate-down migrate-fresh migrate-version migrate-force \
	graph-update

# Load .env file if present (must NOT use leading TAB in GNU Make 3.81)
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Database connection URL for golang-migrate
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?=
DB_NAME ?= made_printing_db
DB_SSLMODE ?= disable
DB_URL ?= postgres://$(DB_USER)$(if $(DB_PASSWORD),:$(DB_PASSWORD),)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSLMODE)

# Support both uppercase and lowercase parameters (e.g. NAME=... or name=...)
NAME ?= $(name)
N ?= $(n)
VERSION ?= $(version)

help: ## Display available make commands
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(firstword $(MAKEFILE_LIST)) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

dev: ## Run application with live reloading (Air)
	@air

run: ## Run API server locally
	@go run ./cmd/api

build: ## Build API server binary to bin/server
	@mkdir -p bin
	@go build -o bin/server ./cmd/api

test: ## Run unit tests with race detector
	@go test -race ./...

test-cover: ## Run tests and show coverage summary
	@go test -race -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

vet: ## Run go vet static analysis
	@go vet ./...

lint: ## Run golangci-lint
	@golangci-lint run

tidy: ## Clean up and download Go dependencies
	@go mod tidy

seed: ## Run database seeder
	@go run ./cmd/seed

swag: ## Generate OpenAPI / Swagger docs into docs/api
	@swag init -g cmd/api/main.go -o docs/api --parseDependency --parseInternal

migrate-create: ## Create SQL up/down migration (usage: make migrate-create NAME=create_orders_table)
	@if [ -z "$(NAME)" ]; then echo "Please specify NAME. Example: make migrate-create NAME=create_orders_table"; exit 1; fi
	@mkdir -p migrations
	@migrate create -ext sql -dir migrations -seq $(NAME)

migrate-up: ## Run pending up migrations (usage: make migrate-up [N=1])
	@if [ -z "$(N)" ]; then \
		migrate -path migrations -database "$(DB_URL)" up; \
	else \
		migrate -path migrations -database "$(DB_URL)" up $(N); \
	fi

migrate-down: ## Rollback down migrations (usage: make migrate-down [N=1])
	@if [ -z "$(N)" ]; then \
		migrate -path migrations -database "$(DB_URL)" down 1; \
	else \
		migrate -path migrations -database "$(DB_URL)" down $(N); \
	fi

migrate-fresh: ## Drop everything and re-run all migrations from scratch
	@migrate -path migrations -database "$(DB_URL)" drop -f
	@migrate -path migrations -database "$(DB_URL)" up

migrate-version: ## Print current database migration version
	@migrate -path migrations -database "$(DB_URL)" version

migrate-force: ## Force set migration version (usage: make migrate-force VERSION=1)
	@if [ -z "$(VERSION)" ]; then echo "Please specify VERSION. Example: make migrate-force VERSION=1"; exit 1; fi
	@migrate -path migrations -database "$(DB_URL)" force $(VERSION)

graph-update: ## Update graphify code knowledge graph (AST-only)
	@graphify update .
