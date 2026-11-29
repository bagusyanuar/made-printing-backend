.PHONY: help dev run build test test-cover vet lint tidy seed swag swag-bump \
	migrate-create migrate-up migrate-down migrate-fresh migrate-version migrate-force \
	graph-update

# Database connection URL for golang-migrate (loaded via shell in migrate targets so GNU Make
# does not mangle '#' characters or quotes in .env and pollute Go processes)
DB_HOST ?= localhost
DB_PORT ?= 5432
DB_USER ?= postgres
DB_PASSWORD ?=
DB_NAME ?= made_printing_db
DB_SSLMODE ?= disable
DB_URL ?=

define RESOLVE_DB_URL
if [ -n "$(DB_URL)" ]; then \
	TARGET_DB_URL="$(DB_URL)"; \
else \
	set -a; [ -f .env ] && . ./.env; set +a; \
	H="$${DB_HOST:-$(DB_HOST)}"; P="$${DB_PORT:-$(DB_PORT)}"; \
	U="$${DB_USER:-$(DB_USER)}"; N="$${DB_NAME:-$(DB_NAME)}"; \
	S="$${DB_SSLMODE:-$(DB_SSLMODE)}"; A="$${DB_PASSWORD:+:$${DB_PASSWORD}}"; \
	TARGET_DB_URL="postgres://$${U}$${A}@$${H}:$${P}/$${N}?sslmode=$${S}"; \
fi
endef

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

MOD ?= $(mod)
TYPE ?= $(type)

swag: ## Generate per-domain OpenAPI specs and auto-bump patch version on spec changes
	@go run ./scripts/swag_sync.go

swag-bump: ## Manually bump module OpenAPI version (usage: make swag-bump MOD=auth [TYPE=patch|minor|major])
	@if [ -z "$(MOD)" ]; then echo "Please specify MOD. Example: make swag-bump MOD=auth TYPE=minor"; exit 1; fi
	@go run ./scripts/swag_sync.go -bump "$(MOD)" -type "$(or $(TYPE),patch)"

migrate-create: ## Create SQL up/down migration (usage: make migrate-create NAME=create_orders_table)
	@if [ -z "$(NAME)" ]; then echo "Please specify NAME. Example: make migrate-create NAME=create_orders_table"; exit 1; fi
	@mkdir -p migrations
	@migrate create -ext sql -dir migrations -seq $(NAME)

migrate-up: ## Run pending up migrations (usage: make migrate-up [N=1])
	@$(RESOLVE_DB_URL); \
	if [ -z "$(N)" ]; then \
		migrate -path migrations -database "$$TARGET_DB_URL" up; \
	else \
		migrate -path migrations -database "$$TARGET_DB_URL" up $(N); \
	fi

migrate-down: ## Rollback down migrations (usage: make migrate-down [N=1])
	@$(RESOLVE_DB_URL); \
	if [ -z "$(N)" ]; then \
		migrate -path migrations -database "$$TARGET_DB_URL" down 1; \
	else \
		migrate -path migrations -database "$$TARGET_DB_URL" down $(N); \
	fi

migrate-fresh: ## Drop everything and re-run all migrations from scratch
	@$(RESOLVE_DB_URL); \
	migrate -path migrations -database "$$TARGET_DB_URL" drop -f && \
	migrate -path migrations -database "$$TARGET_DB_URL" up

migrate-version: ## Print current database migration version
	@$(RESOLVE_DB_URL); \
	migrate -path migrations -database "$$TARGET_DB_URL" version

migrate-force: ## Force set migration version (usage: make migrate-force VERSION=1)
	@if [ -z "$(VERSION)" ]; then echo "Please specify VERSION. Example: make migrate-force VERSION=1"; exit 1; fi
	@$(RESOLVE_DB_URL); \
	migrate -path migrations -database "$$TARGET_DB_URL" force $(VERSION)

graph-update: ## Update graphify code knowledge graph (AST-only)
	@graphify update .
