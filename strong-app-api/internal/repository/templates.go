package repository

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"strong-app-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TemplateRepository struct {
	pool      *pgxpool.Pool
	exercises *ExerciseRepository
}

func NewTemplateRepository(pool *pgxpool.Pool) *TemplateRepository {
	return &TemplateRepository{
		pool:      pool,
		exercises: NewExerciseRepository(pool),
	}
}

func (r *TemplateRepository) ListTemplates(ctx context.Context, userID string) ([]domain.TemplateSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			t.id::text,
			t.name,
			t.created_at::text,
			t.updated_at::text,
			COUNT(te.id)::int AS exercise_count
		FROM templates t
		LEFT JOIN template_exercises te ON te.template_id = t.id
		WHERE t.user_id = $1
		GROUP BY t.id
		ORDER BY t.updated_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.TemplateSummary
	for rows.Next() {
		var item domain.TemplateSummary
		if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt, &item.ExerciseCount); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *TemplateRepository) GetTemplateDetail(ctx context.Context, userID, templateID string) (*domain.TemplateDetail, error) {
	var template domain.TemplateDetail
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, name, created_at::text, updated_at::text
		FROM templates
		WHERE id = $1 AND user_id = $2
	`, templateID, userID).Scan(&template.ID, &template.Name, &template.CreatedAt, &template.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	exerciseRows, err := r.pool.Query(ctx, `
		SELECT te.id::text, te.exercise_id::text, e.name, te.sort_order
		FROM template_exercises te
		JOIN exercises e ON e.id = te.exercise_id
		WHERE te.template_id = $1
		ORDER BY te.sort_order ASC
	`, templateID)
	if err != nil {
		return nil, err
	}
	defer exerciseRows.Close()

	var exercises []domain.TemplateExercise
	indexByID := map[string]int{}
	for exerciseRows.Next() {
		var item domain.TemplateExercise
		if err := exerciseRows.Scan(&item.ID, &item.ExerciseID, &item.ExerciseName, &item.Order); err != nil {
			return nil, err
		}
		indexByID[item.ID] = len(exercises)
		exercises = append(exercises, item)
	}
	if err := exerciseRows.Err(); err != nil {
		return nil, err
	}

	setRows, err := r.pool.Query(ctx, `
		SELECT id::text, template_exercise_id::text, sort_order, target_reps, target_weight
		FROM template_sets
		WHERE template_exercise_id IN (
			SELECT id FROM template_exercises WHERE template_id = $1
		)
		ORDER BY sort_order ASC
	`, templateID)
	if err != nil {
		return nil, err
	}
	defer setRows.Close()

	for setRows.Next() {
		var set domain.TemplateSet
		var templateExerciseID string
		if err := setRows.Scan(&set.ID, &templateExerciseID, &set.Order, &set.TargetReps, &set.TargetWeight); err != nil {
			return nil, err
		}
		if idx, ok := indexByID[templateExerciseID]; ok {
			exercises[idx].Sets = append(exercises[idx].Sets, set)
		}
	}
	if err := setRows.Err(); err != nil {
		return nil, err
	}

	template.Exercises = exercises
	return &template, nil
}

func (r *TemplateRepository) CreateTemplate(ctx context.Context, userID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error) {
	name := strings.TrimSpace(input.Name)
	if err := validateTemplateInput(name, input); err != nil {
		return nil, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	templateID := uuid.NewString()
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx, `
		INSERT INTO templates (id, user_id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4)
	`, templateID, userID, name, now); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, err
	}

	if err := r.replaceTemplateExercises(ctx, tx, userID, templateID, input.Exercises); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetTemplateDetail(ctx, userID, templateID)
}

func (r *TemplateRepository) UpdateTemplate(ctx context.Context, userID, templateID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error) {
	name := strings.TrimSpace(input.Name)
	if err := validateTemplateInput(name, input); err != nil {
		return nil, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		UPDATE templates
		SET name = $1, updated_at = $2
		WHERE id = $3 AND user_id = $4
	`, name, time.Now().UTC(), templateID, userID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrConflict
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}

	if _, err := tx.Exec(ctx, `DELETE FROM template_exercises WHERE template_id = $1`, templateID); err != nil {
		return nil, err
	}
	if err := r.replaceTemplateExercises(ctx, tx, userID, templateID, input.Exercises); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetTemplateDetail(ctx, userID, templateID)
}

func (r *TemplateRepository) DeleteTemplate(ctx context.Context, userID, templateID string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM templates
		WHERE id = $1 AND user_id = $2
	`, templateID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *TemplateRepository) replaceTemplateExercises(ctx context.Context, tx pgx.Tx, userID, templateID string, inputs []domain.TemplateExerciseInput) error {
	for exerciseIndex, exerciseInput := range inputs {
		exerciseName := strings.TrimSpace(exerciseInput.ExerciseName)
		exercise, err := r.ensureExercise(ctx, tx, userID, exerciseName)
		if err != nil {
			return err
		}

		templateExerciseID := uuid.NewString()
		if _, err := tx.Exec(ctx, `
			INSERT INTO template_exercises (id, template_id, exercise_id, sort_order)
			VALUES ($1, $2, $3, $4)
		`, templateExerciseID, templateID, exercise.ID, exerciseIndex); err != nil {
			return err
		}

		for setIndex, setInput := range exerciseInput.Sets {
			if _, err := tx.Exec(ctx, `
				INSERT INTO template_sets (id, template_exercise_id, sort_order, target_reps, target_weight)
				VALUES ($1, $2, $3, $4, $5)
			`, uuid.NewString(), templateExerciseID, setIndex, setInput.TargetReps, setInput.TargetWeight); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *TemplateRepository) ensureExercise(ctx context.Context, tx pgx.Tx, userID, name string) (*domain.Exercise, error) {
	var exercise domain.Exercise
	err := tx.QueryRow(ctx, `
		SELECT id::text, name, muscle_group, is_custom, archived, created_at::text
		FROM exercises
		WHERE user_id = $1 AND lower(name) = lower($2)
		LIMIT 1
	`, userID, name).Scan(&exercise.ID, &exercise.Name, &exercise.MuscleGroup, &exercise.IsCustom, &exercise.Archived, &exercise.CreatedAt)
	if err == nil {
		return &exercise, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO exercises (id, user_id, name, is_custom, archived)
		VALUES ($1, $2, $3, true, false)
		RETURNING id::text, name, muscle_group, is_custom, archived, created_at::text
	`, uuid.NewString(), userID, name).Scan(
		&exercise.ID,
		&exercise.Name,
		&exercise.MuscleGroup,
		&exercise.IsCustom,
		&exercise.Archived,
		&exercise.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &exercise, nil
}

func validateTemplateInput(name string, input domain.CreateTemplateInput) error {
	if name == "" {
		return errors.New("template name is required")
	}
	if len(input.Exercises) == 0 {
		return errors.New("template requires at least one exercise")
	}
	for _, exercise := range input.Exercises {
		if strings.TrimSpace(exercise.ExerciseName) == "" {
			return errors.New("exercise name is required")
		}
		if len(exercise.Sets) == 0 {
			return errors.New("each exercise requires at least one set")
		}
		for _, setInput := range exercise.Sets {
			if setInput.TargetReps < 0 {
				return errors.New("target reps must be a whole number")
			}
			if math.IsNaN(setInput.TargetWeight) || math.IsInf(setInput.TargetWeight, 0) {
				return errors.New("target weight must be a valid number")
			}
			if setInput.TargetWeight < 0 {
				return errors.New("target weight must be a valid number")
			}
		}
	}
	return nil
}
