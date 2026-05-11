# strong-app-api

Go backend scaffold for the multi-user web version of Strong App.

## Status

- Database schema and validation test baseline are in place.
- Auth, repository, and HTTP server wiring are scaffolded but not fully connected yet.

## Local dev

1. Start Postgres from the repo root with `docker compose up -d`.
2. Set `DATABASE_URL` and `JWT_SECRET` if you don't want defaults.
3. Run `go test ./...`.
4. Run `go run ./cmd/server`.
