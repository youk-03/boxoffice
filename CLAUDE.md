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

## How we work
- Follow the learning path in the overview: one step at a time, finish a step before starting the next.
- Keep changes small, one concern per commit.
- Prefer the Go standard library; ask before adding a dependency.

## Commands
<!-- add build/test/run commands here as they appear -->
