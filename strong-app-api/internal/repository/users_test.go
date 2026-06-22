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
