# Tooling & Execution Environment Guidelines

## 1. Docker & Server Lifecycle Policy

*   **Prohibition**: Agents must **NEVER** autonomously execute Docker or Docker Compose commands (`docker ps`, `docker-compose up`, `docker-compose down`, `docker exec`, etc.) or leave long-running dev servers (`go run`, `air`) running unless explicitly instructed.
*   **User Control**: The user manages Docker containers (PostgreSQL, PowerSync, OpenObserve) and application processes independently.
*   **Database & Services**: Rely on standard Go tooling or provide the `Makefile` / CLI command for the user to execute when container startup is required.

## 2. Safe Verification Commands

Prefer running pure Go and static analysis commands:
*   `go test -race ./...`
*   `go build ./...`
*   `go vet ./...`
*   `golangci-lint run` (if installed)
*   `git status`

## 3. Migrations

*   To apply migrations, provide `make migrate-up` / `migrate` commands to the user, or run only when explicitly requested and local DB connectivity is confirmed without starting Docker.
