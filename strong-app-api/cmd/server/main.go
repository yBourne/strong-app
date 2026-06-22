package main

import (
	"context"
	"log"
	"net/http"

	"strong-app-api/internal/api"
	"strong-app-api/internal/config"
	"strong-app-api/internal/db"
	"strong-app-api/internal/repository"
	"strong-app-api/internal/service"
)

func main() {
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
	exercises := repository.NewExerciseRepository(pool)
	templates := repository.NewTemplateRepository(pool)
	workouts := repository.NewWorkoutRepository(pool)
	authService := service.NewAuthService(users, cfg.JWTSecret)
	handler := api.NewRouter(api.Dependencies{
		AuthService:   authService,
		JWTSecret:     cfg.JWTSecret,
		ExerciseStore: exercises,
		TemplateStore: templates,
		WorkoutStore:  workouts,
	})

	log.Printf("strong-app-api listening on %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
