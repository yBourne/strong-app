# Strong App Test Spec

## 1. Summary
- The backend must be validated primarily through Go tests against real Postgres behavior.

## 2. Test Matrix
- Auth:
  - register success
  - register duplicate email rejected
  - login success
  - login wrong password rejected
  - `/api/me` requires token
- Backend Phase 1:
  - `GET /healthz` returns 200 without auth
  - startup migration creates `users` table
  - auth endpoints return `{ "error": "message" }` on failures
  - malformed or missing bearer token returns 401
- Exercises:
  - create trims name
  - create dedupes case-insensitively per user
  - archive blocked if referenced by template
  - archive blocked if referenced by workout history
  - user A cannot archive user B exercise
- Templates:
  - create/list/detail/update/delete
  - empty name rejected
  - no exercises rejected
  - no sets rejected
  - duplicate name rejected per user
- Workouts:
  - start returns existing active session when one exists
  - partial unique index blocks duplicate active sessions
  - update workout set toggles `completed_at` deterministically
  - complete workout idempotent
  - history and detail only expose current user data

## 3. Validation Commands
- Backend:
  - `go test ./...`
- Infra:
  - `docker compose up -d`

## 4. Acceptance Criteria
- All backend tests pass against local environment.
- Main API flows can be exercised by frontend without contract mismatch.
