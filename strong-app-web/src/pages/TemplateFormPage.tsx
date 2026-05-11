import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { buildTemplateInput, DEFAULT_EXERCISE_DRAFT, getExerciseErrors, getTemplateNameError, type ExerciseDraft } from "../lib/templateForm";

export function TemplateFormPage() {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [exercises, setExercises] = useState<ExerciseDraft[]>([{ ...DEFAULT_EXERCISE_DRAFT }]);
  const [error, setError] = useState<string | null>(null);

  const nameError = useMemo(() => getTemplateNameError(name), [name]);
  const exerciseErrors = useMemo(() => getExerciseErrors(exercises), [exercises]);
  const canSave = !nameError && exerciseErrors.every((item) => Object.keys(item).length === 0);

  function updateExercise(index: number, patch: Partial<ExerciseDraft>) {
    setExercises((current) => current.map((item, itemIndex) => itemIndex === index ? { ...item, ...patch } : item));
  }

  async function handleSave() {
    try {
      const created = await api.createTemplate(buildTemplateInput(name, exercises));
      navigate(`/templates/${created.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save template");
    }
  }

  return (
    <section>
      <p className="eyebrow">Template Builder</p>
      <h2>Build your next session</h2>
      <div className="form-stack">
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Push Day A" />
        {nameError ? <p className="error">{nameError}</p> : null}
        {exercises.map((exercise, index) => (
          <div className="card" key={index}>
            <input value={exercise.exerciseName} onChange={(e) => updateExercise(index, { exerciseName: e.target.value })} placeholder="Exercise name" />
            <div className="inline-grid">
              <input value={exercise.setsText} onChange={(e) => updateExercise(index, { setsText: e.target.value })} placeholder="Sets" />
              <input value={exercise.repsText} onChange={(e) => updateExercise(index, { repsText: e.target.value })} placeholder="Reps" />
              <input value={exercise.weightText} onChange={(e) => updateExercise(index, { weightText: e.target.value })} placeholder="Weight" />
            </div>
            {Object.values(exerciseErrors[index] ?? {}).map((value) => <p className="error" key={value}>{value}</p>)}
          </div>
        ))}
        <button type="button" onClick={() => setExercises((current) => [...current, { ...DEFAULT_EXERCISE_DRAFT }])}>Add Exercise</button>
        {error ? <p className="error">{error}</p> : null}
        <button type="button" onClick={handleSave} disabled={!canSave}>Save Template</button>
      </div>
    </section>
  );
}
