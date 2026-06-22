# Backend Phase 1 Auth Spec

## 1. Summary
- Problem statement:
  The backend currently has schema, domain models, validation helpers, and auth primitives, but `cmd/server/main.go` still serves `http.NotFoundHandler()`.
- Goal:
  Make `strong-app-api` a runnable HTTP API with Postgres migration bootstrap, health check, email/password auth, JWT middleware, and `/api/me`.
- Success criteria:
  - `go test ./...` passes.
  - `go run ./cmd/server` starts a server wired to real routes.
  - Auth failures use the existing JSON error contract.

## 2. Scope
- In scope:
  - Postgres pool creation and startup migrations.
  - User repository using `pgx`.
  - Auth service for register/login/current user.
  - HTTP router using `chi`.
  - Public routes: `GET /healthz`, `POST /api/auth/register`, `POST /api/auth/login`.
  - Protected route: `GET /api/me`.
- Out of scope:
  - exercises, templates, workouts, and history API implementation.
  - refresh tokens, password reset, email verification, OAuth.
  - production migration tooling beyond running checked-in SQL files.

## 3. Contracts
- `GET /healthz`
  - response: `200 {"status":"ok"}`
- `POST /api/auth/register`
  - request: `{ "email": "user@example.com", "password": "secret123" }`
  - success: `201 { "token": "...", "user": { "id": "...", "email": "user@example.com", "createdAt": "..." } }`
  - duplicate email: `409 { "error": "email already exists" }`
  - invalid payload: `400 { "error": "email and password are required" }`
- `POST /api/auth/login`
  - request: `{ "email": "user@example.com", "password": "secret123" }`
  - success: `200 { "token": "...", "user": { "id": "...", "email": "user@example.com", "createdAt": "..." } }`
  - invalid credentials: `401 { "error": "invalid email or password" }`
- `GET /api/me`
  - request header: `Authorization: Bearer <token>`
  - success: `200 { "id": "...", "email": "user@example.com", "createdAt": "..." }`
  - missing/invalid token: `401 { "error": "unauthorized" }`

## 4. Data Rules
- Email is trimmed and lowercased before storage and lookup.
- Passwords are stored only as bcrypt hashes.
- JWT subject is the user ID.
- `users.email` remains globally unique in this phase.

## 5. File Responsibilities
- `strong-app-api/internal/db/postgres.go`
  Owns `pgxpool` creation and ping.
- `strong-app-api/internal/db/migrate.go`
  Owns executing checked-in SQL migration files.
- `strong-app-api/internal/repository/users.go`
  Owns user SQL queries and row mapping.
- `strong-app-api/internal/service/auth.go`
  Owns register/login/me orchestration and auth-specific validation.
- `strong-app-api/internal/api/router.go`
  Owns route assembly and dependency injection.
- `strong-app-api/internal/api/auth_handlers.go`
  Owns auth request/response JSON.
- `strong-app-api/internal/api/auth_middleware.go`
  Owns bearer token parsing and user context.
- `strong-app-api/cmd/server/main.go`
  Loads config, opens DB, runs migrations, starts HTTP server.

## 6. Test Plan
- Unit-level:
  - existing `internal/auth` token/password helpers remain covered indirectly by API tests.
- Integration-level:
  - migration creates `users`.
  - register/login/me happy path.
  - duplicate register returns 409.
  - bad login returns 401.
  - missing token on `/api/me` returns 401.

## 7. Validation
- Required command:
  - `go test ./...`
- Optional manual command:
  - `docker compose up -d`
  - `go run ./cmd/server`
  - `curl http://localhost:8080/healthz`

## 8. Status
- Implemented on May 12, 2026.
- Verified with:
  - `go test ./internal/db -run TestRunMigrationsCreatesUsersTable`
  - `go test ./internal/repository -run TestUserRepositoryCreateAndFindByEmail`
  - `go test ./internal/service -run TestAuthServiceRegisterNormalizesEmail`
  - `go test ./internal/api -run TestRegisterLoginAndMe`
