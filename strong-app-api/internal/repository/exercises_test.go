package repository_test

import (
	"context"
	"strings"
	"testing"

	"strong-app-api/internal/repository"
)

func TestExerciseRepositoryArchiveConstraints(t *testing.T) {
	pool := testPool(t)
	repo := repository.NewExerciseRepository(pool)
	ctx := context.Background()

	_, err := pool.Exec(ctx, `
		INSERT INTO users (id, email, password_hash)
		VALUES ('11111111-1111-1111-1111-111111111111', 'repo-user@example.com', 'hash')
	`)
	if err != nil {
		t.Fatalf("insert user error = %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO exercises (id, user_id, name, is_custom, archived)
		VALUES
			('22222222-2222-2222-2222-222222222222', '11111111-1111-1111-1111-111111111111', 'Unused Exercise', true, false),
			('33333333-3333-3333-3333-333333333333', '11111111-1111-1111-1111-111111111111', 'Template Exercise', true, false),
			('44444444-4444-4444-4444-444444444444', '11111111-1111-1111-1111-111111111111', 'History Exercise', true, false)
	`)
	if err != nil {
		t.Fatalf("insert exercises error = %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO templates (id, user_id, name)
		VALUES ('55555555-5555-5555-5555-555555555555', '11111111-1111-1111-1111-111111111111', 'Upper A')
	`)
	if err != nil {
		t.Fatalf("insert template error = %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO template_exercises (id, template_id, exercise_id, sort_order)
		VALUES ('66666666-6666-6666-6666-666666666666', '55555555-5555-5555-5555-555555555555', '33333333-3333-3333-3333-333333333333', 0)
	`)
	if err != nil {
		t.Fatalf("insert template exercise error = %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO workout_sessions (id, user_id, template_snapshot_name, status, started_at, ended_at)
		VALUES ('77777777-7777-7777-7777-777777777777', '11111111-1111-1111-1111-111111111111', 'History Session', 'completed', now(), now())
	`)
	if err != nil {
		t.Fatalf("insert workout session error = %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO workout_exercises (id, session_id, exercise_id, exercise_name_snapshot, sort_order)
		VALUES ('88888888-8888-8888-8888-888888888888', '77777777-7777-7777-7777-777777777777', '44444444-4444-4444-4444-444444444444', 'History Exercise', 0)
	`)
	if err != nil {
		t.Fatalf("insert workout exercise error = %v", err)
	}

	if err := repo.ArchiveExercise(ctx, "11111111-1111-1111-1111-111111111111", "22222222-2222-2222-2222-222222222222"); err != nil {
		t.Fatalf("ArchiveExercise(unused) error = %v", err)
	}

	var archived bool
	if err := pool.QueryRow(ctx, `
		SELECT archived
		FROM exercises
		WHERE id = '22222222-2222-2222-2222-222222222222'
	`).Scan(&archived); err != nil {
		t.Fatalf("scan archived flag error = %v", err)
	}
	if !archived {
		t.Fatal("expected unused exercise to be archived")
	}

	err = repo.ArchiveExercise(ctx, "11111111-1111-1111-1111-111111111111", "33333333-3333-3333-3333-333333333333")
	if err == nil || !strings.Contains(err.Error(), "cannot be archived") {
		t.Fatalf("expected template-linked archive error, got %v", err)
	}

	err = repo.ArchiveExercise(ctx, "11111111-1111-1111-1111-111111111111", "44444444-4444-4444-4444-444444444444")
	if err == nil || !strings.Contains(err.Error(), "cannot be archived") {
		t.Fatalf("expected history-linked archive error, got %v", err)
	}
}
