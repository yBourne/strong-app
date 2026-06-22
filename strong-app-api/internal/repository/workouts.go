package repository

import (
	"context"
	"errors"
	"time"

	"strong-app-api/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WorkoutRepository struct {
	pool      *pgxpool.Pool
	templates *TemplateRepository
}

func NewWorkoutRepository(pool *pgxpool.Pool) *WorkoutRepository {
	return &WorkoutRepository{
		pool:      pool,
		templates: NewTemplateRepository(pool),
	}
}

func (r *WorkoutRepository) GetActiveWorkout(ctx context.Context, userID string) (*domain.WorkoutSessionDetail, error) {
	var sessionID string
	err := r.pool.QueryRow(ctx, `
		SELECT id::text
		FROM workout_sessions
		WHERE user_id = $1 AND status = 'active'
		ORDER BY started_at DESC
		LIMIT 1
	`, userID).Scan(&sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r.GetWorkoutDetail(ctx, userID, sessionID)
}

func (r *WorkoutRepository) StartWorkout(ctx context.Context, userID, templateID string) (*domain.WorkoutSessionDetail, error) {
	active, err := r.GetActiveWorkout(ctx, userID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return active, nil
	}

	template, err := r.templates.GetTemplateDetail(ctx, userID, templateID)
	if err != nil {
		return nil, err
	}
	if len(template.Exercises) == 0 {
		return nil, errors.New("template must contain at least one exercise")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	sessionID := uuid.NewString()
	now := time.Now().UTC()
	if _, err := tx.Exec(ctx, `
		INSERT INTO workout_sessions (
			id, user_id, template_id, template_snapshot_name, status, started_at, ended_at
		) VALUES ($1, $2, $3, $4, 'active', $5, NULL)
	`, sessionID, userID, template.ID, template.Name, now); err != nil {
		return nil, err
	}

	for exerciseIndex, exercise := range template.Exercises {
		workoutExerciseID := uuid.NewString()
		if _, err := tx.Exec(ctx, `
			INSERT INTO workout_exercises (
				id, session_id, exercise_id, exercise_name_snapshot, sort_order
			) VALUES ($1, $2, $3, $4, $5)
		`, workoutExerciseID, sessionID, exercise.ExerciseID, exercise.ExerciseName, exerciseIndex); err != nil {
			return nil, err
		}

		for setIndex, setItem := range exercise.Sets {
			if _, err := tx.Exec(ctx, `
				INSERT INTO workout_sets (
					id, workout_exercise_id, sort_order, planned_reps, planned_weight,
					actual_reps, actual_weight, is_completed, completed_at
				) VALUES ($1, $2, $3, $4, $5, NULL, NULL, false, NULL)
			`, uuid.NewString(), workoutExerciseID, setIndex, setItem.TargetReps, setItem.TargetWeight); err != nil {
				return nil, err
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetWorkoutDetail(ctx, userID, sessionID)
}

func (r *WorkoutRepository) UpdateWorkoutSet(ctx context.Context, userID, setID string, input domain.UpdateWorkoutSetInput) error {
	var current struct {
		ActualReps   *int
		ActualWeight *float64
		IsCompleted  bool
	}
	err := r.pool.QueryRow(ctx, `
		SELECT ws.actual_reps, ws.actual_weight, ws.is_completed
		FROM workout_sets ws
		JOIN workout_exercises we ON we.id = ws.workout_exercise_id
		JOIN workout_sessions sess ON sess.id = we.session_id
		WHERE ws.id = $1 AND sess.user_id = $2
	`, setID, userID).Scan(&current.ActualReps, &current.ActualWeight, &current.IsCompleted)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	nextReps := current.ActualReps
	if input.ActualReps != nil {
		nextReps = input.ActualReps
	}
	nextWeight := current.ActualWeight
	if input.ActualWeight != nil {
		nextWeight = input.ActualWeight
	}
	nextCompleted := current.IsCompleted
	if input.IsCompleted != nil {
		nextCompleted = *input.IsCompleted
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE workout_sets
		SET actual_reps = $1,
		    actual_weight = $2,
		    is_completed = $3,
		    completed_at = CASE
		    	WHEN $3 THEN COALESCE(completed_at, $4)
		    	ELSE NULL
		    END
		WHERE id = $5
	`, nextReps, nextWeight, nextCompleted, time.Now().UTC(), setID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *WorkoutRepository) CompleteWorkout(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error) {
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT status
		FROM workout_sessions
		WHERE id = $1 AND user_id = $2
	`, sessionID, userID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	if status == string(domain.SessionStatusCompleted) {
		return r.GetWorkoutDetail(ctx, userID, sessionID)
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE workout_sessions
		SET status = 'completed', ended_at = $1
		WHERE id = $2 AND user_id = $3
	`, time.Now().UTC(), sessionID, userID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.GetWorkoutDetail(ctx, userID, sessionID)
}

func (r *WorkoutRepository) ListWorkoutHistory(ctx context.Context, userID string) ([]domain.HistorySessionSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT
			ws.id::text,
			ws.template_snapshot_name,
			ws.started_at::text,
			ws.ended_at::text,
			COUNT(DISTINCT we.id)::int AS exercise_count,
			COALESCE(SUM(CASE WHEN wset.is_completed THEN 1 ELSE 0 END), 0)::int AS completed_set_count
		FROM workout_sessions ws
		LEFT JOIN workout_exercises we ON we.session_id = ws.id
		LEFT JOIN workout_sets wset ON wset.workout_exercise_id = we.id
		WHERE ws.user_id = $1 AND ws.status = 'completed'
		GROUP BY ws.id
		ORDER BY ws.started_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.HistorySessionSummary
	for rows.Next() {
		var item domain.HistorySessionSummary
		if err := rows.Scan(
			&item.ID,
			&item.TemplateSnapshotName,
			&item.StartedAt,
			&item.EndedAt,
			&item.ExerciseCount,
			&item.CompletedSetCount,
		); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (r *WorkoutRepository) GetWorkoutDetail(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error) {
	var detail domain.WorkoutSessionDetail
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, template_id::text, template_snapshot_name, status, started_at::text, ended_at::text
		FROM workout_sessions
		WHERE id = $1 AND user_id = $2
	`, sessionID, userID).Scan(
		&detail.ID,
		&detail.TemplateID,
		&detail.TemplateSnapshotName,
		&detail.Status,
		&detail.StartedAt,
		&detail.EndedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	exerciseRows, err := r.pool.Query(ctx, `
		SELECT id::text, exercise_id::text, exercise_name_snapshot, sort_order
		FROM workout_exercises
		WHERE session_id = $1
		ORDER BY sort_order ASC
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer exerciseRows.Close()

	var exercises []domain.WorkoutExercise
	indexByID := map[string]int{}
	for exerciseRows.Next() {
		var item domain.WorkoutExercise
		if err := exerciseRows.Scan(&item.ID, &item.ExerciseID, &item.ExerciseNameSnapshot, &item.Order); err != nil {
			return nil, err
		}
		indexByID[item.ID] = len(exercises)
		exercises = append(exercises, item)
	}
	if err := exerciseRows.Err(); err != nil {
		return nil, err
	}

	setRows, err := r.pool.Query(ctx, `
		SELECT id::text, workout_exercise_id::text, sort_order, planned_reps, planned_weight, actual_reps, actual_weight, is_completed, completed_at::text
		FROM workout_sets
		WHERE workout_exercise_id IN (
			SELECT id FROM workout_exercises WHERE session_id = $1
		)
		ORDER BY sort_order ASC
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer setRows.Close()

	for setRows.Next() {
		var set domain.WorkoutSet
		var workoutExerciseID string
		if err := setRows.Scan(
			&set.ID,
			&workoutExerciseID,
			&set.Order,
			&set.PlannedReps,
			&set.PlannedWeight,
			&set.ActualReps,
			&set.ActualWeight,
			&set.IsCompleted,
			&set.CompletedAt,
		); err != nil {
			return nil, err
		}
		if idx, ok := indexByID[workoutExerciseID]; ok {
			exercises[idx].Sets = append(exercises[idx].Sets, set)
		}
	}
	if err := setRows.Err(); err != nil {
		return nil, err
	}

	detail.Exercises = exercises
	return &detail, nil
}
