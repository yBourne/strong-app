# Strong App Backend Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the production-ready Go backend for `strong-app` so the web client can authenticate users and complete the full template -> workout -> history flow.

**Architecture:** Use a layered Go backend with explicit domain models, repository SQL over `pgx`, service-level business rules, and `chi` handlers behind JWT middleware. Persist all business data in Postgres with per-user isolation and enforce critical invariants in both service logic and database constraints.

**Tech Stack:** Go 1.22, `chi`, `pgx`, Postgres 16, `bcrypt`, `jwt/v5`, Go `testing`

---

### Task 1: Database Bootstrap And Test Harness

**Files:**
- Create: `strong-app-api/internal/db/postgres.go`
- Create: `strong-app-api/internal/db/migrate.go`
- Create: `strong-app-api/internal/testutil/postgres_test.go`
- Modify: `strong-app-api/cmd/server/main.go`
- Test: `strong-app-api/internal/testutil/postgres_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestOpenPoolAndRunMigrations(t *testing.T) {
	cfg := testConfig(t)
	pool := db.OpenTestPool(t, cfg.DatabaseURL)
	db.ResetSchema(t, pool)
	if err := db.RunMigrations(context.Background(), pool); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}
	assertTableExists(t, pool, "users")
	assertTableExists(t, pool, "workout_sets")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/testutil -run TestOpenPoolAndRunMigrations`
Expected: FAIL because db bootstrap helpers do not exist yet

- [ ] **Step 3: Write minimal implementation**

```go
func OpenPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error)
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error
func ResetSchema(t *testing.T, pool *pgxpool.Pool)
```

Implementation notes:
- `postgres.go` opens `pgxpool.Pool` and pings the DB.
- `migrate.go` reads SQL files from `strong-app-api/migrations`.
- `main.go` loads config, opens pool, runs migrations, injects dependencies before `http.ListenAndServe`.

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/testutil -run TestOpenPoolAndRunMigrations`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/db strong-app-api/internal/testutil strong-app-api/cmd/server/main.go
git commit -m "feat: add postgres bootstrap and migration harness"
```

### Task 2: Auth Repository, Service, And API

**Files:**
- Create: `strong-app-api/internal/repository/users.go`
- Create: `strong-app-api/internal/service/auth.go`
- Create: `strong-app-api/internal/api/auth_handlers.go`
- Create: `strong-app-api/internal/api/auth_middleware.go`
- Modify: `strong-app-api/internal/auth/auth.go`
- Test: `strong-app-api/internal/api/auth_handlers_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestRegisterLoginAndMe(t *testing.T) {
	server := newTestServer(t)

	register := postJSON(t, server.URL+"/api/auth/register", map[string]string{
		"email": "user@example.com",
		"password": "secret123",
	})
	assertStatus(t, register, http.StatusCreated)

	login := postJSON(t, server.URL+"/api/auth/login", map[string]string{
		"email": "user@example.com",
		"password": "secret123",
	})
	assertStatus(t, login, http.StatusOK)

	token := decodeAuthResponse(t, login).Token
	me := authedGet(t, server.URL+"/api/me", token)
	assertStatus(t, me, http.StatusOK)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestRegisterLoginAndMe`
Expected: FAIL because handlers and auth middleware do not exist yet

- [ ] **Step 3: Write minimal implementation**

```go
type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	FindUserByEmail(ctx context.Context, email string) (*domain.User, error)
	FindUserByID(ctx context.Context, userID string) (*domain.User, error)
}
```

Implementation notes:
- normalize email in service layer
- duplicate email maps to 409
- invalid credentials maps to 401
- register returns `201`
- login and me return user payload plus token where applicable

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api -run TestRegisterLoginAndMe`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/repository/users.go strong-app-api/internal/service/auth.go strong-app-api/internal/api/auth_*.go
git commit -m "feat: add auth endpoints and middleware"
```

### Task 3: Exercises Repository, Service, And API

**Files:**
- Create: `strong-app-api/internal/repository/exercises.go`
- Create: `strong-app-api/internal/service/exercises.go`
- Create: `strong-app-api/internal/api/exercise_handlers.go`
- Test: `strong-app-api/internal/api/exercise_handlers_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestCreateListAndArchiveExercises(t *testing.T) {
	server, token := newAuthedServer(t)

	create := postJSONAuth(t, server.URL+"/api/exercises", token, map[string]any{
		"name": " Bench Press ",
		"muscleGroup": "Chest",
	})
	assertStatus(t, create, http.StatusCreated)

	list := getAuth(t, server.URL+"/api/exercises", token)
	assertStatus(t, list, http.StatusOK)
	assertExerciseName(t, list, "Bench Press")
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestCreateListAndArchiveExercises`
Expected: FAIL because exercises flow is not implemented yet

- [ ] **Step 3: Write minimal implementation**

```go
type ExerciseRepository interface {
	ListExercises(ctx context.Context, userID string, includeArchived bool) ([]domain.Exercise, error)
	CreateExercise(ctx context.Context, userID, name string, muscleGroup *string) (domain.Exercise, error)
	ArchiveExercise(ctx context.Context, userID, exerciseID string) error
}
```

Implementation notes:
- trim names before persist
- case-insensitive duplicate name per user returns 409
- archive must fail if exercise appears in template or workout history
- non-owner access must behave as not found or unauthorized based on route context

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api -run TestCreateListAndArchiveExercises`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/repository/exercises.go strong-app-api/internal/service/exercises.go strong-app-api/internal/api/exercise_handlers.go
git commit -m "feat: add exercise management endpoints"
```

### Task 4: Templates Repository, Service, And API

**Files:**
- Create: `strong-app-api/internal/repository/templates.go`
- Modify: `strong-app-api/internal/service/validation.go`
- Create: `strong-app-api/internal/service/templates.go`
- Create: `strong-app-api/internal/api/template_handlers.go`
- Test: `strong-app-api/internal/api/template_handlers_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestTemplateCRUD(t *testing.T) {
	server, token := newAuthedServer(t)

	create := postJSONAuth(t, server.URL+"/api/templates", token, validTemplatePayload())
	assertStatus(t, create, http.StatusCreated)
	templateID := decodeTemplate(t, create).ID

	detail := getAuth(t, server.URL+"/api/templates/"+templateID, token)
	assertStatus(t, detail, http.StatusOK)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestTemplateCRUD`
Expected: FAIL because template persistence and handlers are missing

- [ ] **Step 3: Write minimal implementation**

```go
type TemplateRepository interface {
	ListTemplates(ctx context.Context, userID string) ([]domain.TemplateSummary, error)
	CreateTemplate(ctx context.Context, userID string, input domain.CreateTemplateInput) (domain.TemplateDetail, error)
	GetTemplate(ctx context.Context, userID, templateID string) (*domain.TemplateDetail, error)
	UpdateTemplate(ctx context.Context, userID, templateID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error)
	DeleteTemplate(ctx context.Context, userID, templateID string) error
}
```

Implementation notes:
- enforce template validation before repository call
- persist order fields deterministically
- duplicate template name returns 409
- delete should be scoped by `user_id`

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api -run TestTemplateCRUD`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/repository/templates.go strong-app-api/internal/service/templates.go strong-app-api/internal/api/template_handlers.go strong-app-api/internal/service/validation.go
git commit -m "feat: add template CRUD endpoints"
```

### Task 5: Workouts Repository, Service, And API

**Files:**
- Create: `strong-app-api/internal/repository/workouts.go`
- Create: `strong-app-api/internal/service/workouts.go`
- Create: `strong-app-api/internal/api/workout_handlers.go`
- Test: `strong-app-api/internal/api/workout_handlers_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestWorkoutLifecycle(t *testing.T) {
	server, token := newAuthedServerWithTemplate(t)

	start := postJSONAuth(t, server.URL+"/api/workouts/start", token, map[string]string{
		"templateId": seededTemplateID(t),
	})
	assertStatus(t, start, http.StatusCreated)

	session := decodeWorkout(t, start)
	patch := patchJSONAuth(t, server.URL+"/api/workout-sets/"+session.Exercises[0].Sets[0].ID, token, map[string]any{
		"actualReps": 5,
		"actualWeight": 82.5,
		"isCompleted": true,
	})
	assertStatus(t, patch, http.StatusOK)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestWorkoutLifecycle`
Expected: FAIL because workout workflow is not implemented yet

- [ ] **Step 3: Write minimal implementation**

```go
type WorkoutRepository interface {
	GetActiveWorkout(ctx context.Context, userID string) (*domain.WorkoutSessionDetail, error)
	StartWorkoutFromTemplate(ctx context.Context, userID, templateID string) (*domain.WorkoutSessionDetail, error)
	UpdateWorkoutSet(ctx context.Context, userID, setID string, input domain.UpdateWorkoutSetInput) error
	CompleteWorkout(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error)
	ListWorkoutHistory(ctx context.Context, userID string) ([]domain.HistorySessionSummary, error)
	GetWorkoutDetail(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error)
}
```

Implementation notes:
- `start` returns existing active session if present
- rely on DB unique index plus service idempotency for active workout
- `complete` preserves first `ended_at`
- `completed_at` should only be set on first completion and cleared on uncheck

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api -run TestWorkoutLifecycle`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/repository/workouts.go strong-app-api/internal/service/workouts.go strong-app-api/internal/api/workout_handlers.go
git commit -m "feat: add workout lifecycle endpoints"
```

### Task 6: Router Assembly, Error Mapping, And Cross-User Coverage

**Files:**
- Create: `strong-app-api/internal/api/router.go`
- Modify: `strong-app-api/internal/api/errors.go`
- Modify: `strong-app-api/cmd/server/main.go`
- Test: `strong-app-api/internal/api/router_test.go`

- [ ] **Step 1: Write the failing test**

```go
func TestUserIsolationAcrossRoutes(t *testing.T) {
	server, userA, userB := newDualUserServer(t)
	templateID := createTemplateForUser(t, server, userA.Token)

	resp := getAuth(t, server.URL+"/api/templates/"+templateID, userB.Token)
	assertStatus(t, resp, http.StatusNotFound)
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestUserIsolationAcrossRoutes`
Expected: FAIL because final router and route protection are incomplete

- [ ] **Step 3: Write minimal implementation**

```go
func NewRouter(deps Dependencies) http.Handler
```

Implementation notes:
- mount public auth routes without middleware
- mount all protected routes under auth middleware
- centralize status mapping for validation/duplicate/not-found/unauthorized
- ensure all repository lookups include `user_id` filters

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/api -run TestUserIsolationAcrossRoutes`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/api/router.go strong-app-api/internal/api/errors.go strong-app-api/cmd/server/main.go
git commit -m "feat: assemble backend router and isolation coverage"
```

### Task 7: Full Backend Verification

**Files:**
- Modify: `strong-app-api/README.md`
- Test: `strong-app-api/internal/api/...`
- Test: `strong-app-api/internal/service/...`
- Test: `strong-app-api/internal/testutil/...`

- [ ] **Step 1: Run focused package tests**

Run: `go test ./internal/service ./internal/testutil ./internal/api`
Expected: PASS

- [ ] **Step 2: Run full backend test suite**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 3: Verify local infra instructions**

Run: `docker compose up -d`
Expected: Postgres starts successfully for local verification

- [ ] **Step 4: Update backend README**

```md
- required environment variables
- migration behavior on startup
- test commands
- API summary
```

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/README.md
git commit -m "docs: finalize backend verification notes"
```
