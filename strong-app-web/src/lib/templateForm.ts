import type { CreateTemplateInput } from "../types/models";

export interface ExerciseDraft {
  exerciseName: string;
  setsText: string;
  repsText: string;
  weightText: string;
}

export interface ExerciseErrors {
  exerciseName?: string;
  setsText?: string;
  repsText?: string;
  weightText?: string;
}

export const DEFAULT_EXERCISE_DRAFT: ExerciseDraft = {
  exerciseName: "",
  setsText: "3",
  repsText: "8",
  weightText: "40",
};

export function getTemplateNameError(name: string): string | null {
  if (!name.trim()) {
    return "Template name is required.";
  }
  return null;
}

export function getExerciseErrors(exercises: ExerciseDraft[]): ExerciseErrors[] {
  return exercises.map((item) => {
    const errors: ExerciseErrors = {};
    if (!item.exerciseName.trim()) errors.exerciseName = "Exercise name is required.";
    const sets = Number.parseInt(item.setsText, 10);
    if (!item.setsText.trim()) errors.setsText = "Sets is required.";
    else if (Number.isNaN(sets) || sets < 1) errors.setsText = "Sets must be a whole number of at least 1.";
    const reps = Number.parseInt(item.repsText, 10);
    if (!item.repsText.trim()) errors.repsText = "Reps is required.";
    else if (Number.isNaN(reps) || reps < 0) errors.repsText = "Reps must be a whole number of 0 or more.";
    const weight = Number.parseFloat(item.weightText);
    if (!item.weightText.trim()) errors.weightText = "Weight is required.";
    else if (Number.isNaN(weight) || weight < 0) errors.weightText = "Weight must be 0 or more.";
    return errors;
  });
}

export function buildTemplateInput(name: string, exercises: ExerciseDraft[]): CreateTemplateInput {
  return {
    name: name.trim(),
    exercises: exercises.map((item) => {
      const sets = Math.max(1, Number.parseInt(item.setsText, 10));
      const reps = Math.max(0, Number.parseInt(item.repsText, 10));
      const weight = Math.max(0, Number.parseFloat(item.weightText));
      return {
        exerciseName: item.exerciseName.trim(),
        sets: Array.from({ length: sets }, () => ({
          targetReps: Number.isNaN(reps) ? 0 : reps,
          targetWeight: Number.isNaN(weight) ? 0 : weight,
        })),
      };
    }),
  };
}
