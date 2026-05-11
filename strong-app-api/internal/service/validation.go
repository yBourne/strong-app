package service

import (
	"errors"
	"math"
	"strings"

	"strong-app-api/internal/domain"
)

func NormalizeEmail(email string) string {
	return strings.TrimSpace(strings.ToLower(email))
}

func ValidateTemplateInput(input domain.CreateTemplateInput) error {
	if strings.TrimSpace(input.Name) == "" {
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
			if math.Trunc(float64(setInput.TargetReps)) != float64(setInput.TargetReps) {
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
