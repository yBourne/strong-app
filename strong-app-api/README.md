# strong-app-api

Go backend for the multi-user web version of Strong App.

## Backend Phase 1

Implemented:
- Postgres migration bootstrap
- `GET /healthz`
- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET /api/me`

Validation:
- `go test ./...`
- Optional DB-backed tests: `TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/strong_app?sslmode=disable go test ./...`

## Local dev

1. Start Postgres from the repo root with `docker compose up -d`.
2. Set `DATABASE_URL` and `JWT_SECRET` if you don't want defaults.
3. Run `go test ./...`.
4. Run `go run ./cmd/server`.
