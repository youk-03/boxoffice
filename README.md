# boxoffice

Backend for a concert ticketing app. Overview: `boxoffice-overview.md`. Design: `docs/design.md`.

## Run it locally

```sh
docker compose up -d
export DATABASE_URL='postgres://boxoffice:boxoffice@localhost:5432/boxoffice?sslmode=disable'
go run ./cmd/api
curl localhost:8080/v1/shows
```

## Tests

```sh
go test ./...   # database tests are skipped
BOXOFFICE_TEST_DATABASE_URL="$DATABASE_URL" go test ./...
```

The database tests expect the sample data from `db/init/`. To reset it:
`docker compose down -v && docker compose up -d`.
