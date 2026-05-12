# Backend Phase 1 Auth Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make `strong-app-api` a runnable Go HTTP API with Postgres migration bootstrap, health check, register, login, JWT auth middleware, and `/api/me`.

**Architecture:** Add a small `internal/db` package for `pgxpool` and SQL migration execution, a user repository for persistence, an auth service for business rules, and `chi` handlers for transport. Keep exercises, templates, workouts, and frontend integration out of this phase.

**Tech Stack:** Go 1.22, `chi`, `pgxpool`, Postgres 16, `bcrypt`, `jwt/v5`, Go `testing`, `httptest`

---

### Task 1: Database Pool And Migration Runner

**Files:**
- Create: `strong-app-api/internal/db/postgres.go`
- Create: `strong-app-api/internal/db/migrate.go`
- Create: `strong-app-api/internal/db/migrate_test.go`
- Modify: `strong-app-api/go.mod`

- [ ] **Step 1: Write the failing migration test**

Create `strong-app-api/internal/db/migrate_test.go`:

```go
package db_test

import (
	"context"
	"os"
	"testing"

	"strong-app-api/internal/db"
)

func TestRunMigrationsCreatesUsersTable(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is required for Postgres migration tests")
	}

	ctx := context.Background()
	pool, err := db.OpenPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	defer pool.Close()

	if err := db.ResetPublicSchema(ctx, pool); err != nil {
		t.Fatalf("ResetPublicSchema() error = %v", err)
	}
	if err := db.RunMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}

	var exists bool
	err = pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = 'users'
		)
	`).Scan(&exists)
	if err != nil {
		t.Fatalf("table existence query error = %v", err)
	}
	if !exists {
		t.Fatal("expected users table to exist")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/db -run TestRunMigrationsCreatesUsersTable`
Expected: FAIL at compile time because `internal/db` does not exist.

- [ ] **Step 3: Implement database helpers**

Create `strong-app-api/internal/db/postgres.go`:

```go
package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OpenPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
```

Create `strong-app-api/internal/db/migrate.go`:

```go
package db

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func RunMigrations(ctx context.Context, pool *pgxpool.Pool, migrationsDir string) error {
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return err
	}
	var files []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".up.sql") {
			continue
		}
		files = append(files, filepath.Join(migrationsDir, entry.Name()))
	}
	sort.Strings(files)
	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			return err
		}
	}
	return nil
}

func ResetPublicSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;`)
	return err
}
```

- [ ] **Step 4: Run test to verify it passes or skips cleanly**

Run: `go test ./internal/db -run TestRunMigrationsCreatesUsersTable`
Expected: PASS when `TEST_DATABASE_URL` is set, otherwise SKIP with the documented message.

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/db strong-app-api/go.mod strong-app-api/go.sum
git commit -m "feat: add postgres migration runner"
```

### Task 2: User Repository

**Files:**
- Create: `strong-app-api/internal/repository/errors.go`
- Create: `strong-app-api/internal/repository/users.go`
- Create: `strong-app-api/internal/repository/users_test.go`

- [ ] **Step 1: Write the failing repository test**

Create `strong-app-api/internal/repository/users_test.go`:

```go
package repository_test

import (
	"context"
	"os"
	"testing"

	"strong-app-api/internal/db"
	"strong-app-api/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestUserRepositoryCreateAndFindByEmail(t *testing.T) {
	pool := testPool(t)
	repo := repository.NewUserRepository(pool)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, "user@example.com", "hash")
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	if user.ID == "" || user.Email != "user@example.com" || user.PasswordHash != "hash" {
		t.Fatalf("unexpected user: %#v", user)
	}

	found, err := repo.FindUserByEmail(ctx, "user@example.com")
	if err != nil {
		t.Fatalf("FindUserByEmail() error = %v", err)
	}
	if found == nil || found.ID != user.ID {
		t.Fatalf("expected created user, got %#v", found)
	}
}

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is required for repository tests")
	}
	ctx := context.Background()
	pool, err := db.OpenPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("OpenPool() error = %v", err)
	}
	t.Cleanup(pool.Close)
	if err := db.ResetPublicSchema(ctx, pool); err != nil {
		t.Fatalf("ResetPublicSchema() error = %v", err)
	}
	if err := db.RunMigrations(ctx, pool, "../../migrations"); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}
	return pool
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/repository -run TestUserRepositoryCreateAndFindByEmail`
Expected: FAIL because repository package does not exist.

- [ ] **Step 3: Implement repository**

Create `strong-app-api/internal/repository/errors.go`:

```go
package repository

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrConflict  = errors.New("conflict")
)
```

Create `strong-app-api/internal/repository/users.go`:

```go
package repository

import (
	"context"
	"errors"

	"strong-app-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	id := uuid.NewString()
	var user domain.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id::text, email, password_hash, created_at::text
	`, id, email, passwordHash).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, ErrConflict
		}
		return domain.User{}, err
	}
	return user, nil
}

func (r *UserRepository) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.findOne(ctx, "WHERE email = $1", email)
}

func (r *UserRepository) FindUserByID(ctx context.Context, id string) (*domain.User, error) {
	return r.findOne(ctx, "WHERE id = $1", id)
}

func (r *UserRepository) findOne(ctx context.Context, clause string, value string) (*domain.User, error) {
	var user domain.User
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, email, password_hash, created_at::text
		FROM users `+clause+`
	`, value).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
```

- [ ] **Step 4: Run test to verify it passes or skips cleanly**

Run: `go test ./internal/repository -run TestUserRepositoryCreateAndFindByEmail`
Expected: PASS when `TEST_DATABASE_URL` is set, otherwise SKIP.

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/repository
git commit -m "feat: add user repository"
```

### Task 3: Auth Service

**Files:**
- Create: `strong-app-api/internal/service/auth.go`
- Create: `strong-app-api/internal/service/auth_test.go`

- [ ] **Step 1: Write the failing service test**

Create `strong-app-api/internal/service/auth_test.go`:

```go
package service_test

import (
	"context"
	"testing"

	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
	"strong-app-api/internal/service"
)

func TestAuthServiceRegisterNormalizesEmail(t *testing.T) {
	users := &fakeUsers{}
	authService := service.NewAuthService(users, "test-secret")

	response, err := authService.Register(context.Background(), " User@Example.COM ", "secret123")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if response.User.Email != "user@example.com" {
		t.Fatalf("expected normalized email, got %q", response.User.Email)
	}
	if response.Token == "" {
		t.Fatal("expected token")
	}
}

type fakeUsers struct {
	user *domain.User
}

func (f *fakeUsers) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	if f.user != nil {
		return domain.User{}, repository.ErrConflict
	}
	f.user = &domain.User{ID: "user-1", Email: email, PasswordHash: passwordHash, CreatedAt: "now"}
	return *f.user, nil
}

func (f *fakeUsers) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if f.user == nil || f.user.Email != email {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeUsers) FindUserByID(ctx context.Context, userID string) (*domain.User, error) {
	if f.user == nil || f.user.ID != userID {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/service -run TestAuthServiceRegisterNormalizesEmail`
Expected: FAIL because `NewAuthService` does not exist.

- [ ] **Step 3: Implement auth service**

Create `strong-app-api/internal/service/auth.go`:

```go
package service

import (
	"context"
	"errors"
	"strings"

	"strong-app-api/internal/auth"
	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrInvalidCredential = errors.New("invalid email or password")
)

type UserStore interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	FindUserByEmail(ctx context.Context, email string) (*domain.User, error)
	FindUserByID(ctx context.Context, userID string) (*domain.User, error)
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

type AuthService struct {
	users     UserStore
	jwtSecret string
}

func NewAuthService(users UserStore, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (AuthResponse, error) {
	email = NormalizeEmail(email)
	if email == "" || strings.TrimSpace(password) == "" {
		return AuthResponse{}, ErrInvalidInput
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return AuthResponse{}, err
	}
	user, err := s.users.CreateUser(ctx, email, hash)
	if errors.Is(err, repository.ErrConflict) {
		return AuthResponse{}, ErrDuplicateEmail
	}
	if err != nil {
		return AuthResponse{}, err
	}
	return s.responseFor(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (AuthResponse, error) {
	user, err := s.users.FindUserByEmail(ctx, NormalizeEmail(email))
	if err != nil {
		return AuthResponse{}, ErrInvalidCredential
	}
	if err := auth.CheckPassword(user.PasswordHash, password); err != nil {
		return AuthResponse{}, ErrInvalidCredential
	}
	return s.responseFor(*user)
}

func (s *AuthService) CurrentUser(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.users.FindUserByID(ctx, userID)
	if err != nil {
		return nil, repository.ErrNotFound
	}
	return user, nil
}

func (s *AuthService) responseFor(user domain.User) (AuthResponse, error) {
	token, err := auth.CreateToken(s.jwtSecret, user.ID, user.Email)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{Token: token, User: user}, nil
}
```

- [ ] **Step 4: Run service tests**

Run: `go test ./internal/service`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add strong-app-api/internal/service/auth.go strong-app-api/internal/service/auth_test.go
git commit -m "feat: add auth service"
```

### Task 4: Router, Auth Handlers, Middleware, And Server Wiring

**Files:**
- Create: `strong-app-api/internal/api/router.go`
- Create: `strong-app-api/internal/api/auth_handlers.go`
- Create: `strong-app-api/internal/api/auth_middleware.go`
- Create: `strong-app-api/internal/api/auth_handlers_test.go`
- Modify: `strong-app-api/internal/api/errors.go`
- Modify: `strong-app-api/cmd/server/main.go`

- [ ] **Step 1: Write the failing API test**

Create `strong-app-api/internal/api/auth_handlers_test.go`:

```go
package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"strong-app-api/internal/api"
	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"
	"strong-app-api/internal/service"
)

func TestRegisterLoginAndMe(t *testing.T) {
	users := &fakeUsers{}
	authService := service.NewAuthService(users, "test-secret")
	server := httptest.NewServer(api.NewRouter(api.Dependencies{
		AuthService: authService,
		JWTSecret:   "test-secret",
	}))
	defer server.Close()

	register := postJSON(t, server.URL+"/api/auth/register", map[string]string{
		"email": "User@Example.COM",
		"password": "secret123",
	})
	if register.StatusCode != http.StatusCreated {
		t.Fatalf("register status = %d", register.StatusCode)
	}
	auth := decodeAuth(t, register)

	me, err := http.NewRequest(http.MethodGet, server.URL+"/api/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	me.Header.Set("Authorization", "Bearer "+auth.Token)
	resp, err := http.DefaultClient.Do(me)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d", resp.StatusCode)
	}
}

type authResponse struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
}

func postJSON(t *testing.T, url string, payload any) *http.Response {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = resp.Body.Close()
	})
	return resp
}

func decodeAuth(t *testing.T, resp *http.Response) authResponse {
	t.Helper()
	var decoded authResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Token == "" {
		t.Fatal("expected token")
	}
	return decoded
}

type fakeUsers struct {
	user *domain.User
}

func (f *fakeUsers) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	if f.user != nil {
		return domain.User{}, repository.ErrConflict
	}
	f.user = &domain.User{ID: "user-1", Email: email, PasswordHash: passwordHash, CreatedAt: "now"}
	return *f.user, nil
}

func (f *fakeUsers) FindUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	if f.user == nil || f.user.Email != email {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeUsers) FindUserByID(ctx context.Context, userID string) (*domain.User, error) {
	if f.user == nil || f.user.ID != userID {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/api -run TestRegisterLoginAndMe`
Expected: FAIL because `NewRouter`, handlers, and middleware do not exist.

- [ ] **Step 3: Implement router and handlers**

Create `strong-app-api/internal/api/router.go`:

```go
package api

import (
	"net/http"

	"strong-app-api/internal/service"

	"github.com/go-chi/chi/v5"
)

type Dependencies struct {
	AuthService *service.AuthService
	JWTSecret   string
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	authHandlers := NewAuthHandlers(deps.AuthService)
	r.Post("/api/auth/register", authHandlers.Register)
	r.Post("/api/auth/login", authHandlers.Login)
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(deps.JWTSecret))
		r.Get("/api/me", authHandlers.Me)
	})
	return r
}
```

Create handlers and middleware with these signatures:

```go
func NewAuthHandlers(authService *service.AuthService) *AuthHandlers
func (h *AuthHandlers) Register(w http.ResponseWriter, r *http.Request)
func (h *AuthHandlers) Login(w http.ResponseWriter, r *http.Request)
func (h *AuthHandlers) Me(w http.ResponseWriter, r *http.Request)
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler
func UserIDFromContext(ctx context.Context) (string, bool)
```

Map errors:
- `service.ErrInvalidInput` -> 400
- `service.ErrDuplicateEmail` -> 409
- `service.ErrInvalidCredential` -> 401
- missing/invalid bearer token -> 401

- [ ] **Step 4: Wire real server**

Modify `strong-app-api/cmd/server/main.go` to:

```go
ctx := context.Background()
cfg := config.Load()
pool, err := db.OpenPool(ctx, cfg.DatabaseURL)
if err != nil {
	log.Fatal(err)
}
defer pool.Close()
if err := db.RunMigrations(ctx, pool, "migrations"); err != nil {
	log.Fatal(err)
}
users := repository.NewUserRepository(pool)
authService := service.NewAuthService(users, cfg.JWTSecret)
handler := api.NewRouter(api.Dependencies{
	AuthService: authService,
	JWTSecret: cfg.JWTSecret,
})
log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
```

- [ ] **Step 5: Run API tests**

Run: `go test ./internal/api -run TestRegisterLoginAndMe`
Expected: PASS

- [ ] **Step 6: Commit**

```bash
git add strong-app-api/internal/api strong-app-api/cmd/server/main.go
git commit -m "feat: add auth router and server wiring"
```

### Task 5: Full Phase 1 Verification And Documentation

**Files:**
- Modify: `strong-app-api/README.md`
- Modify: `docs/specs/backend-phase-1-auth-spec.md`

- [ ] **Step 1: Run full backend tests**

Run: `go test ./...`
Expected: PASS. Tests requiring `TEST_DATABASE_URL` may SKIP when the variable is not set.

- [ ] **Step 2: Update backend README**

Modify `strong-app-api/README.md` to include:

```md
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
```

- [ ] **Step 3: Mark spec validation status**

Append to `docs/specs/backend-phase-1-auth-spec.md`:

```md
## 8. Implementation Status
- Planned: Backend Phase 1 auth API.
- Verification command: `go test ./...`
```

- [ ] **Step 4: Commit**

```bash
git add strong-app-api/README.md docs/specs/backend-phase-1-auth-spec.md
git commit -m "docs: document backend phase 1 validation"
```

### Self-Review

- Spec coverage:
  This plan covers every in-scope route and rule in `docs/specs/backend-phase-1-auth-spec.md`.
- Deliberate exclusions:
  Exercises, templates, workouts, history, frontend integration, and production-grade migration version tracking are excluded from Phase 1.
- Verification:
  Each implementation task includes a failing test step, a passing test step, and a commit step.
