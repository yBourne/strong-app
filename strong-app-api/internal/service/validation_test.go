package service

import (
	"testing"

	"strong-app-api/internal/domain"
)

func TestValidateTemplateInput(t *testing.T) {
	t.Run("rejects empty template name", func(t *testing.T) {
		err := ValidateTemplateInput(domain.CreateTemplateInput{})
		if err == nil || err.Error() != "template name is required" {
			t.Fatalf("expected template name validation error, got %v", err)
		}
	})

	t.Run("rejects empty exercises", func(t *testing.T) {
		err := ValidateTemplateInput(domain.CreateTemplateInput{Name: "Upper A"})
		if err == nil || err.Error() != "template requires at least one exercise" {
			t.Fatalf("expected exercise validation error, got %v", err)
		}
	})

	t.Run("accepts valid template", func(t *testing.T) {
		err := ValidateTemplateInput(domain.CreateTemplateInput{
			Name: "Upper A",
			Exercises: []domain.TemplateExerciseInput{{
				ExerciseName: "Bench Press",
				Sets: []domain.TemplateSetInput{{
					TargetReps:   5,
					TargetWeight: 80,
				}},
			}},
		})
		if err != nil {
			t.Fatalf("expected valid template, got %v", err)
		}
	})
}
