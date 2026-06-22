import { useEffect, useId, useState, type Dispatch, type SetStateAction } from "react";
import { api } from "../api/client";
import type { Exercise } from "../types/models";
import {
  appendExerciseDraft,
  DEFAULT_EXERCISE_DRAFT,
  duplicateExerciseDraft,
  getExerciseErrors,
  getTemplateNameError,
  moveExerciseDraft,
  removeExerciseDraft,
  type ExerciseDraft,
} from "../lib/templateForm";

interface TemplateEditorProps {
  ctaLabel: string;
  error: string | null;
  exercises: ExerciseDraft[];
  heading: string;
  name: string;
  onNameChange: (value: string) => void;
  onSave: () => void;
  setExercises: Dispatch<SetStateAction<ExerciseDraft[]>>;
  subheading: string;
}

export function TemplateEditor({
  ctaLabel,
  error,
  exercises,
  heading,
  name,
  onNameChange,
  onSave,
  setExercises,
  subheading,
}: TemplateEditorProps) {
  const [exerciseOptions, setExerciseOptions] = useState<Exercise[]>([]);
  const exerciseListId = `${useId()}-exercise-options`;
  const nameError = getTemplateNameError(name);
  const exerciseErrors = getExerciseErrors(exercises);
  const canSave = !nameError && exerciseErrors.every((item) => Object.keys(item).length === 0);

  useEffect(() => {
    api.listExercises()
      .then(setExerciseOptions)
      .catch(() => setExerciseOptions([]));
  }, []);

  function updateExercise(index: number, patch: Partial<ExerciseDraft>) {
    setExercises((current) =>
      current.map((item, itemIndex) => (itemIndex === index ? { ...item, ...patch } : item)),
    );
  }

  return (
    <section>
      <p className="eyebrow">{heading}</p>
      <h2>{subheading}</h2>
      <div className="form-stack">
        <input value={name} onChange={(e) => onNameChange(e.target.value)} placeholder="Push Day A" />
        {nameError ? <p className="error">{nameError}</p> : null}
        {exercises.map((exercise, index) => (
          <div className="card form-card" key={exercise.id}>
            <div className="exercise-card-header">
              <h3>Exercise {index + 1}</h3>
              <span className="exercise-summary">{exercise.setsText || DEFAULT_EXERCISE_DRAFT.setsText} sets</span>
            </div>
            <input
              id={`exercise-name-${exercise.id}`}
              list={exerciseListId}
              value={exercise.exerciseName}
              onChange={(e) => updateExercise(index, { exerciseName: e.target.value })}
              placeholder="Exercise name"
              autoComplete="off"
            />
            {exerciseErrors[index]?.exerciseName ? <p className="error">{exerciseErrors[index].exerciseName}</p> : null}
            <div className="inline-grid">
              <div className="field-stack">
                <label className="field-label" htmlFor={`sets-${exercise.id}`}>Sets</label>
                <input
                  id={`sets-${exercise.id}`}
                  value={exercise.setsText}
                  onChange={(e) => updateExercise(index, { setsText: e.target.value })}
                  placeholder="Sets"
                />
                {exerciseErrors[index]?.setsText ? <p className="error">{exerciseErrors[index].setsText}</p> : null}
              </div>
              <div className="field-stack">
                <label className="field-label" htmlFor={`reps-${exercise.id}`}>Reps</label>
                <input
                  id={`reps-${exercise.id}`}
                  value={exercise.repsText}
                  onChange={(e) => updateExercise(index, { repsText: e.target.value })}
                  placeholder="Reps"
                />
                {exerciseErrors[index]?.repsText ? <p className="error">{exerciseErrors[index].repsText}</p> : null}
              </div>
              <div className="field-stack">
                <label className="field-label" htmlFor={`weight-${exercise.id}`}>Weight</label>
                <input
                  id={`weight-${exercise.id}`}
                  value={exercise.weightText}
                  onChange={(e) => updateExercise(index, { weightText: e.target.value })}
                  placeholder="Weight"
                />
                {exerciseErrors[index]?.weightText ? <p className="error">{exerciseErrors[index].weightText}</p> : null}
              </div>
            </div>
            <div className="action-row editor-actions">
              <button
                type="button"
                onClick={() => setExercises((current) => moveExerciseDraft(current, index, -1))}
                disabled={index === 0}
              >
                Move Up
              </button>
              <button
                type="button"
                onClick={() => setExercises((current) => moveExerciseDraft(current, index, 1))}
                disabled={index === exercises.length - 1}
              >
                Move Down
              </button>
              <button type="button" onClick={() => setExercises((current) => duplicateExerciseDraft(current, index))}>
                Duplicate
              </button>
              {exercises.length > 1 ? (
                <button type="button" onClick={() => setExercises((current) => removeExerciseDraft(current, index))}>
                  Remove
                </button>
              ) : null}
            </div>
          </div>
        ))}
        <datalist id={exerciseListId}>
          {exerciseOptions.map((exercise) => (
            <option key={exercise.id} value={exercise.name} />
          ))}
        </datalist>
        <button type="button" onClick={() => setExercises((current) => appendExerciseDraft(current))}>Add Exercise</button>
        {error ? <p className="error">{error}</p> : null}
        <button type="button" onClick={onSave} disabled={!canSave}>{ctaLabel}</button>
      </div>
    </section>
  );
}
