package api

import (
	"net/http"

	"strong-app-api/internal/service"

	"github.com/go-chi/chi/v5"
)

type Dependencies struct {
	AuthService   *service.AuthService
	JWTSecret     string
	ExerciseStore ExerciseStore
	TemplateStore TemplateStore
	WorkoutStore  WorkoutStore
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()
	r.Use(CORSMiddleware())

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	authHandlers := NewAuthHandlers(deps.AuthService)
	trainingHandlers := NewTrainingHandlers(deps.ExerciseStore, deps.TemplateStore, deps.WorkoutStore)
	r.Post("/api/auth/register", authHandlers.Register)
	r.Post("/api/auth/login", authHandlers.Login)
	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(deps.JWTSecret))
		r.Get("/api/me", authHandlers.Me)
		r.Get("/api/exercises", trainingHandlers.ListExercises)
		r.Post("/api/exercises", trainingHandlers.CreateExercise)
		r.Post("/api/exercises/{id}/archive", trainingHandlers.ArchiveExercise)
		r.Get("/api/templates", trainingHandlers.ListTemplates)
		r.Post("/api/templates", trainingHandlers.CreateTemplate)
		r.Get("/api/templates/{id}", trainingHandlers.GetTemplate)
		r.Put("/api/templates/{id}", trainingHandlers.UpdateTemplate)
		r.Delete("/api/templates/{id}", trainingHandlers.DeleteTemplate)
		r.Get("/api/workouts/active", trainingHandlers.GetActiveWorkout)
		r.Post("/api/workouts/start", trainingHandlers.StartWorkout)
		r.Patch("/api/workout-sets/{id}", trainingHandlers.UpdateWorkoutSet)
		r.Post("/api/workouts/{id}/complete", trainingHandlers.CompleteWorkout)
		r.Get("/api/workouts/history", trainingHandlers.ListWorkoutHistory)
		r.Get("/api/workouts/{id}", trainingHandlers.GetWorkout)
	})

	return r
}
