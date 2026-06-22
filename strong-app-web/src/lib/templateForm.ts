import type { CreateTemplateInput } from "../types/models";

export interface ExerciseDraft {
  id: string;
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

let nextExerciseDraftId = 0;

function createExerciseDraftId() {
  nextExerciseDraftId += 1;
  return `exercise-draft-${nextExerciseDraftId}`;
}

export function createExerciseDraft(overrides?: Partial<Omit<ExerciseDraft, "id">>): ExerciseDraft {
  return {
    id: createExerciseDraftId(),
    exerciseName: "",
    setsText: "3",
    repsText: "8",
    weightText: "40",
    ...overrides,
  };
}

export const DEFAULT_EXERCISE_DRAFT: ExerciseDraft = createExerciseDraft();

export function appendExerciseDraft(exercises: ExerciseDraft[]): ExerciseDraft[] {
  return [...exercises, createExerciseDraft()];
}

export function removeExerciseDraft(exercises: ExerciseDraft[], index: number): ExerciseDraft[] {
  if (exercises.length <= 1) {
    return exercises;
  }
  return exercises.filter((_, itemIndex) => itemIndex !== index);
}

export function duplicateExerciseDraft(exercises: ExerciseDraft[], index: number): ExerciseDraft[] {
  const item = exercises[index];
  if (!item) {
    return exercises;
  }
  const next = [...exercises];
  next.splice(index + 1, 0, createExerciseDraft({
    exerciseName: item.exerciseName,
    setsText: item.setsText,
    repsText: item.repsText,
    weightText: item.weightText,
  }));
  return next;
}

export function moveExerciseDraft(exercises: ExerciseDraft[], index: number, direction: -1 | 1): ExerciseDraft[] {
  const targetIndex = index + direction;
  if (targetIndex < 0 || targetIndex >= exercises.length) {
    return exercises;
  }
  const next = [...exercises];
  const [item] = next.splice(index, 1);
  next.splice(targetIndex, 0, item);
  return next;
}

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
