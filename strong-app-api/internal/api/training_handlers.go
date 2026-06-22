package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"strong-app-api/internal/domain"
	"strong-app-api/internal/repository"

	"github.com/go-chi/chi/v5"
)

type ExerciseStore interface {
	ListExercises(ctx context.Context, userID string, includeArchived bool) ([]domain.Exercise, error)
	CreateExercise(ctx context.Context, userID, name string, muscleGroup *string) (domain.Exercise, error)
	ArchiveExercise(ctx context.Context, userID, exerciseID string) error
}

type TemplateStore interface {
	ListTemplates(ctx context.Context, userID string) ([]domain.TemplateSummary, error)
	GetTemplateDetail(ctx context.Context, userID, templateID string) (*domain.TemplateDetail, error)
	CreateTemplate(ctx context.Context, userID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error)
	UpdateTemplate(ctx context.Context, userID, templateID string, input domain.CreateTemplateInput) (*domain.TemplateDetail, error)
	DeleteTemplate(ctx context.Context, userID, templateID string) error
}

type WorkoutStore interface {
	GetActiveWorkout(ctx context.Context, userID string) (*domain.WorkoutSessionDetail, error)
	StartWorkout(ctx context.Context, userID, templateID string) (*domain.WorkoutSessionDetail, error)
	UpdateWorkoutSet(ctx context.Context, userID, setID string, input domain.UpdateWorkoutSetInput) error
	CompleteWorkout(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error)
	ListWorkoutHistory(ctx context.Context, userID string) ([]domain.HistorySessionSummary, error)
	GetWorkoutDetail(ctx context.Context, userID, sessionID string) (*domain.WorkoutSessionDetail, error)
}

type TrainingHandlers struct {
	exercises ExerciseStore
	templates TemplateStore
	workouts  WorkoutStore
}

func NewTrainingHandlers(exercises ExerciseStore, templates TemplateStore, workouts WorkoutStore) *TrainingHandlers {
	return &TrainingHandlers{
		exercises: exercises,
		templates: templates,
		workouts:  workouts,
	}
}

func (h *TrainingHandlers) ListExercises(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	includeArchived, _ := strconv.ParseBool(r.URL.Query().Get("includeArchived"))
	items, err := h.exercises.ListExercises(r.Context(), userID, includeArchived)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

func (h *TrainingHandlers) CreateExercise(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		Name        string  `json:"name"`
		MuscleGroup *string `json:"muscleGroup"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	exercise, err := h.exercises.CreateExercise(r.Context(), userID, req.Name, req.MuscleGroup)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	WriteJSON(w, http.StatusCreated, exercise)
}

func (h *TrainingHandlers) ArchiveExercise(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.exercises.ArchiveExercise(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			WriteError(w, http.StatusNotFound, "exercise not found")
		default:
			WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TrainingHandlers) ListTemplates(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.templates.ListTemplates(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

func (h *TrainingHandlers) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input domain.CreateTemplateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	template, err := h.templates.CreateTemplate(r.Context(), userID, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrConflict):
			WriteError(w, http.StatusConflict, "template name already exists")
		default:
			WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	WriteJSON(w, http.StatusCreated, template)
}

func (h *TrainingHandlers) GetTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	template, err := h.templates.GetTemplateDetail(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "template not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, template)
}

func (h *TrainingHandlers) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input domain.CreateTemplateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	template, err := h.templates.UpdateTemplate(r.Context(), userID, chi.URLParam(r, "id"), input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			WriteError(w, http.StatusNotFound, "template not found")
		case errors.Is(err, repository.ErrConflict):
			WriteError(w, http.StatusConflict, "template name already exists")
		default:
			WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	WriteJSON(w, http.StatusOK, template)
}

func (h *TrainingHandlers) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.templates.DeleteTemplate(r.Context(), userID, chi.URLParam(r, "id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "template not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TrainingHandlers) GetActiveWorkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	workout, err := h.workouts.GetActiveWorkout(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, workout)
}

func (h *TrainingHandlers) StartWorkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		TemplateID string `json:"templateId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	workout, err := h.workouts.StartWorkout(r.Context(), userID, req.TemplateID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			WriteError(w, http.StatusNotFound, "template not found")
		default:
			WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	WriteJSON(w, http.StatusOK, workout)
}

func (h *TrainingHandlers) UpdateWorkoutSet(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var input domain.UpdateWorkoutSetInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.workouts.UpdateWorkoutSet(r.Context(), userID, chi.URLParam(r, "id"), input); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "set not found")
			return
		}
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TrainingHandlers) CompleteWorkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	workout, err := h.workouts.CompleteWorkout(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "workout not found")
			return
		}
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, workout)
}

func (h *TrainingHandlers) ListWorkoutHistory(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	items, err := h.workouts.ListWorkoutHistory(r.Context(), userID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

func (h *TrainingHandlers) GetWorkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	workout, err := h.workouts.GetWorkoutDetail(r.Context(), userID, chi.URLParam(r, "id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			WriteError(w, http.StatusNotFound, "workout not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	WriteJSON(w, http.StatusOK, workout)
}
