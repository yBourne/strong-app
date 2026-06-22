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
