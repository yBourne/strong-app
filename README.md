# strong-app

Web-first, multi-user version of Strong App split into:

- `strong-app-api`: Go + Postgres backend
- `strong-app-web`: Vite + React + TypeScript frontend

## Current Status

Core flows are implemented and verified:

- email/password auth
- exercise library create + archive constraints
- template list/detail/create/edit/delete
- active workout start + set completion + rest timer
- workout completion + history list/detail

## Local Startup

1. Start Postgres:

   ```bash
   docker compose up -d
   ```

2. Start the API:

   ```bash
   cd strong-app-api
   DATABASE_URL=postgres://postgres:postgres@localhost:5433/strong_app?sslmode=disable \
   JWT_SECRET=dev-secret \
   go run ./cmd/server
   ```

3. Start the web app in another terminal:

   ```bash
   cd strong-app-web
   npm install
   npm run dev -- --host 127.0.0.1
   ```

4. Open the app:

   - `http://127.0.0.1:5173`

## Verification

- Backend:

  ```bash
  cd strong-app-api
  go test ./...
  ```

- Frontend:

  ```bash
  cd strong-app-web
  npm test
  npm run build
  ```

- Optional DB-backed repository tests:

  ```bash
  cd strong-app-api
  TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5433/strong_app?sslmode=disable go test ./...
  ```

## Notes

- The frontend defaults to `http://localhost:8080/api` for API calls. If you want to keep everything on `127.0.0.1`, set `VITE_API_BASE_URL=http://127.0.0.1:8080/api`.
- The backend CORS middleware accepts the browser origin used by the current request in local development, so both `localhost` and `127.0.0.1` flows work.
- Docker Postgres is published on `localhost:5433` so it does not collide with an existing local Postgres on `5432`.
