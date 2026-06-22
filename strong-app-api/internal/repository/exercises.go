package repository

import (
	"context"
	"errors"
	"strings"

	"strong-app-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ExerciseRepository struct {
	pool *pgxpool.Pool
}

func NewExerciseRepository(pool *pgxpool.Pool) *ExerciseRepository {
	return &ExerciseRepository{pool: pool}
}

func (r *ExerciseRepository) ListExercises(ctx context.Context, userID string, includeArchived bool) ([]domain.Exercise, error) {
	query := `
		SELECT id::text, name, muscle_group, is_custom, archived, created_at::text
		FROM exercises
		WHERE user_id = $1
	`
	if !includeArchived {
		query += ` AND archived = false`
	}
	query += ` ORDER BY archived ASC, is_custom ASC, name ASC`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exercises []domain.Exercise
	for rows.Next() {
		var exercise domain.Exercise
		if err := rows.Scan(
			&exercise.ID,
			&exercise.Name,
			&exercise.MuscleGroup,
			&exercise.IsCustom,
			&exercise.Archived,
			&exercise.CreatedAt,
		); err != nil {
			return nil, err
		}
		exercises = append(exercises, exercise)
	}
	return exercises, rows.Err()
}

func (r *ExerciseRepository) CreateExercise(ctx context.Context, userID, name string, muscleGroup *string) (domain.Exercise, error) {
	normalized := strings.TrimSpace(name)
	if normalized == "" {
		return domain.Exercise{}, errors.New("exercise name is required")
	}

	existing, err := r.findByName(ctx, userID, normalized)
	if err == nil {
		return *existing, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return domain.Exercise{}, err
	}

	var exercise domain.Exercise
	err = r.pool.QueryRow(ctx, `
		INSERT INTO exercises (id, user_id, name, muscle_group, is_custom, archived)
		VALUES ($1, $2, $3, $4, true, false)
		RETURNING id::text, name, muscle_group, is_custom, archived, created_at::text
	`, uuid.NewString(), userID, normalized, muscleGroup).Scan(
		&exercise.ID,
		&exercise.Name,
		&exercise.MuscleGroup,
		&exercise.IsCustom,
		&exercise.Archived,
		&exercise.CreatedAt,
	)
	if err != nil {
		return domain.Exercise{}, err
	}
	return exercise, nil
}

func (r *ExerciseRepository) ArchiveExercise(ctx context.Context, userID, exerciseID string) error {
	var exists bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM exercises WHERE id = $1 AND user_id = $2
		)
	`, exerciseID, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}

	var inUse bool
	if err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM template_exercises te
			JOIN templates t ON t.id = te.template_id
			WHERE te.exercise_id = $1 AND t.user_id = $2
		) OR EXISTS (
			SELECT 1
			FROM workout_exercises we
			JOIN workout_sessions ws ON ws.id = we.session_id
			WHERE we.exercise_id = $1 AND ws.user_id = $2
		)
	`, exerciseID, userID).Scan(&inUse); err != nil {
		return err
	}
	if inUse {
		return errors.New("exercise is used by template/history and cannot be archived")
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE exercises
		SET archived = true
		WHERE id = $1 AND user_id = $2
	`, exerciseID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ExerciseRepository) findByName(ctx context.Context, userID, name string) (*domain.Exercise, error) {
	var exercise domain.Exercise
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name, muscle_group, is_custom, archived, created_at::text
		FROM exercises
		WHERE user_id = $1 AND lower(name) = lower($2)
		LIMIT 1
	`, userID, strings.TrimSpace(name)).Scan(
		&exercise.ID,
		&exercise.Name,
		&exercise.MuscleGroup,
		&exercise.IsCustom,
		&exercise.Archived,
		&exercise.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &exercise, nil
}
