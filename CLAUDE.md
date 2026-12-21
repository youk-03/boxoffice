# Boxoffice

Backend for a concert ticketing app: list shows, reserve seats (5-minute hold), simulated payment, confirmation email, stats.
Full overview and learning path: @boxoffice-overview.md
Design (scope, data model, hard problems, API, roadmap with "done when" per step): `docs/design.md`. Read it before starting or planning a step; follow its decisions.

## Stack
- Go (services: api, payment-sim, notifier, stats)
- REST + JSON for the public API (`/v1/...`)
- PostgreSQL (later via CloudNativePG)
- NATS JetStream for events between services
- Docker, kind, Helm for running locally

## Architecture
Clean architecture is a main goal of this project: follow it in every service, from the first version of each feature.
- Layers, inside one folder per service (`internal/api/`, ...):
  - `model/`: data types and domain errors. Imports no other layer.
  - `usecase/`: business logic. Declares the small interfaces it needs (e.g. `ShowFinder`). Never imports `handler`, `repository`, `net/http` or `database/sql`.
  - `repository/`: data access. Satisfies the use case interfaces and returns domain errors (e.g. `model.ErrShowNotFound`).
  - `handler/`: HTTP only. Decodes the request, calls a use case, turns the result or error into a response. Never calls a repository.
- `cmd/<service>/main.go` is the only place that connects the layers: repository → use case → handler.
- If a shortcut would break these rules, say so before writing it.

## How we work
- Follow the learning path in the overview: one step at a time, finish a step before starting the next.
- Keep changes small, one concern per commit.
- Prefer the Go standard library; ask before adding a dependency.

## Commands
<!-- add build/test/run commands here as they appear -->
- Start the database: `docker compose up -d` (reset it and reload `db/init/`: `docker compose down -v` first)
- Run the api: `go run ./cmd/api` (listens on `:8080`, needs `DATABASE_URL`, see `README.md`)
- Run all tests: `go test ./...` (database tests are skipped unless `BOXOFFICE_TEST_DATABASE_URL` is set)
- Check the code: `go vet ./...` and `gofmt -l .` (should print nothing)
