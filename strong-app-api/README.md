# strong-app-api

Go backend for the multi-user web version of Strong App.

## Implemented

- Postgres migrations
- JWT auth with register/login/me
- exercise library list/create/archive
- template list/create/detail/update/delete
- active workout start/load/update/complete
- workout history list/detail

## Environment

- `PORT`
  - default: `8080`
- `DATABASE_URL`
  - default: `postgres://postgres:postgres@localhost:5433/strong_app?sslmode=disable`
- `JWT_SECRET`
  - default: `dev-secret`
- `FRONTEND_ORIGIN`
  - retained for local config, but current dev CORS behavior reflects the request origin

## Local Dev

1. Start Postgres from repo root:

   ```bash
   docker compose up -d
   ```

2. Run the API:

   ```bash
   DATABASE_URL=postgres://postgres:postgres@localhost:5433/strong_app?sslmode=disable \
   JWT_SECRET=dev-secret \
   go run ./cmd/server
   ```

3. Verify:

   ```bash
   go test ./...
   ```

4. Optional DB-backed repository tests:

   ```bash
   TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5433/strong_app?sslmode=disable go test ./...
   ```
