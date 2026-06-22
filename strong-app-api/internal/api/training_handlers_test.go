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

func TestExercisesTemplatesAndWorkoutRoutes(t *testing.T) {
	users := &fakeUsers{}
	exercises := &fakeExercises{
		list: []domain.Exercise{{
			ID:        "ex-1",
			Name:      "Bench Press",
			IsCustom:  true,
			Archived:  false,
			CreatedAt: "now",
		}},
	}
	templates := &fakeTemplates{
		created: &domain.TemplateDetail{
			ID:        "tpl-1",
			Name:      "Upper A",
			CreatedAt: "now",
			UpdatedAt: "now",
			Exercises: []domain.TemplateExercise{{
				ID:           "tpe-1",
				ExerciseID:   "ex-1",
				ExerciseName: "Bench Press",
				Order:        0,
				Sets: []domain.TemplateSet{{
					ID:           "set-1",
					Order:        0,
					TargetReps:   5,
					TargetWeight: 80,
				}},
			}},
		},
	}
	workouts := &fakeWorkouts{
		active: &domain.WorkoutSessionDetail{
			ID:                   "wo-1",
			TemplateID:           ptr("tpl-1"),
			TemplateSnapshotName: "Upper A",
			Status:               domain.SessionStatusActive,
			StartedAt:            "now",
			Exercises:            []domain.WorkoutExercise{},
		},
	}
	authService := service.NewAuthService(users, "test-secret")
	server := httptest.NewServer(api.NewRouter(api.Dependencies{
		AuthService:   authService,
		JWTSecret:     "test-secret",
		ExerciseStore: exercises,
		TemplateStore: templates,
		WorkoutStore:  workouts,
	}))
	defer server.Close()

	register := postJSON(t, server.URL+"/api/auth/register", map[string]string{
		"email":    "user@example.com",
		"password": "secret123",
	})
	auth := decodeAuth(t, register)

	req, err := http.NewRequest(http.MethodGet, server.URL+"/api/exercises", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+auth.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list exercises status = %d", resp.StatusCode)
	}

	createTemplateReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/templates", bytes.NewReader(mustJSON(t, domain.CreateTemplateInput{
		Name: "Upper A",
		Exercises: []domain.TemplateExerciseInput{{
			ExerciseName: "Bench Press",
			Sets: []domain.TemplateSetInput{{
				TargetReps:   5,
				TargetWeight: 80,
			}},
		}},
	})))
	if err != nil {
		t.Fatal(err)
	}
	createTemplateReq.Header.Set("Authorization", "Bearer "+auth.Token)
	createTemplateReq.Header.Set("Content-Type", "application/json")
	createTemplateResp, err := http.DefaultClient.Do(createTemplateReq)
	if err != nil {
		t.Fatal(err)
	}
	if createTemplateResp.StatusCode != http.StatusCreated {
		t.Fatalf("create template status = %d", createTemplateResp.StatusCode)
	}

	startWorkoutReq, err := http.NewRequest(http.MethodPost, server.URL+"/api/workouts/start", bytes.NewReader(mustJSON(t, map[string]string{
		"templateId": "tpl-1",
	})))
	if err != nil {
		t.Fatal(err)
	}
	startWorkoutReq.Header.Set("Authorization", "Bearer "+auth.Token)
	startWorkoutReq.Header.Set("Content-Type", "application/json")
	startWorkoutResp, err := http.DefaultClient.Do(startWorkoutReq)
	if err != nil {
		t.Fatal(err)
	}
	if startWorkoutResp.StatusCode != http.StatusOK {
		t.Fatalf("start workout status = %d", startWorkoutResp.StatusCode)
	}
}

type fakeExercises struct {
	list []domain.Exercise
}

func (f *fakeExercises) ListExercises(ctx context.Context, userID string, includeArchived bool) ([]domain.Exercise, error) {
	return f.list, nil
}

func (f *fakeExercises) CreateExercise(ctx context.Context, userID, name string, muscleGroup *string) (domain.Exercise, error) {
	return f.list[0], nil
}

func (f *fakeExercises) ArchiveExercise(ctx context.Context, userID, exerciseID string) error {
	return nil
}

type fakeTemplates struct {
	created *domain.TemplateDetail
}

func (f *fakeTemplates) ListTemplates(ctx context.Context, userID string) ([]domain.TemplateSummary, error) {
	return []domain.TemplateSummary{{
		ID:            "tpl-1",
		Name:          "Upper A",
		CreatedAt:     "now",
		UpdatedAt:     "now",
		ExerciseCount: 1,
	}}, nil
}

func (f *fakeTemplates) GetTemplateDetail(ctx context.Context, userID, templateID string) (*domain.TemplateDetail, error) {
	return f.created, nil
}

func (f *fakeTemplates) CreateTemplate(ctx context.Context, userID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error) {
	return f.created, nil
}

func (f *fakeTemplates) UpdateTemplate(ctx context.Context, userID, templateID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error) {
	return f.created, nil
}

func (f *fakeTemplates) DeleteTemplate(ctx context.Context, userID, templateID string) error {
	return nil
}

type fakeWorkouts struct {
	active *domain.WorkoutSessionDetail
}

func (f *fakeWorkouts) GetActiveWorkout(ctx context.Context, userID string) (*domain.WorkoutSessionDetail, error) {
	return f.active, nil
}

func (f *fakeWorkouts) StartWorkout(ctx context.Context, userID, templateID string) (*domain.WorkoutSessionDetail, error) {
	return f.active, nil
}

func (f *fakeWorkouts) UpdateWorkoutSet(ctx context.Context, userID, setID string, input domain.UpdateWorkoutSetInput) error {
	return nil
}

func (f *fakeWorkouts) CompleteWorkout(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error) {
	return f.active, nil
}

func (f *fakeWorkouts) ListWorkoutHistory(ctx context.Context, userID string) ([]domain.HistorySessionSummary, error) {
	return []domain.HistorySessionSummary{}, nil
}

func (f *fakeWorkouts) GetWorkoutDetail(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error) {
	return f.active, nil
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func ptr(value string) *string {
	return &value
}

var _ = repository.ErrNotFound
