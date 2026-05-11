# Strong App Technical Spec

## 1. Summary
- Backend workspace: `strong-app-api`
- Frontend workspace: `strong-app-web`
- Local infra: repo root `docker-compose.yml` with Postgres

## 2. Requirements
- Backend runtime:
  - Go 1.22
  - `chi` for routing
  - `pgx` for Postgres access
  - `bcrypt` + `jwt/v5` for auth
- Code structure:
  - `cmd/server`: bootstrap
  - `internal/config`: env config
  - `internal/db`: pool, migrations bootstrap, test helpers
  - `internal/repository`: persistence logic
  - `internal/service`: validation and business orchestration
  - `internal/api`: middleware and handlers
  - `internal/domain`: transport-neutral models

## 3. Contracts
- Response format:
  - success returns JSON domain object or list
  - failure returns `{ "error": "message" }`
- Auth contract:
  - bearer token required for all routes except register/login
- DB schema:
  - use current migration baseline in `strong-app-api/migrations/000001_init.up.sql`
  - maintain partial unique index for one active workout per user

## 4. Implementation Plan
- Add database connection/bootstrap utilities before repositories.
- Repositories own SQL and row mapping.
- Services own validation and idempotent behavior.
- Handlers own request parsing, auth context extraction, status code mapping.

## 5. Test Plan
- Unit tests:
  - auth helpers
  - validation helpers
- Integration tests:
  - repository/service behavior against Postgres
  - HTTP API behavior through in-memory server + test database

## 6. Risks and Assumptions
- Assumption:
  - direct SQL with `pgx` is sufficient for current complexity.
- Risk:
  - if handlers call repositories directly, rule enforcement will scatter.
- Mitigation:
  - keep service layer explicit for template/workout/auth workflows.
