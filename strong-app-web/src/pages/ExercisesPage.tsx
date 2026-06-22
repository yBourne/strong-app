import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";
import type { Exercise } from "../types/models";

export function ExercisesPage() {
  const [exercises, setExercises] = useState<Exercise[]>([]);
  const [name, setName] = useState("");
  const [muscleGroup, setMuscleGroup] = useState("");
  const [error, setError] = useState<string | null>(null);

  async function refresh() {
    const items = await api.listExercises(true);
    setExercises(items);
  }

  useEffect(() => {
    refresh().catch(() => setExercises([]));
  }, []);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    try {
      await api.createExercise(name, muscleGroup || null);
      setName("");
      setMuscleGroup("");
      setError(null);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to create exercise");
    }
  }

  async function handleArchive(exerciseID: string) {
    try {
      await api.archiveExercise(exerciseID);
      setError(null);
      await refresh();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to archive exercise");
    }
  }

  return (
    <section>
      <p className="eyebrow">Exercises</p>
      <h2>Your movement library</h2>
      <form className="inline-grid" onSubmit={handleSubmit}>
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Exercise name" />
        <input value={muscleGroup} onChange={(e) => setMuscleGroup(e.target.value)} placeholder="Muscle group" />
        <button type="submit">Add</button>
      </form>
      {error ? <p className="error">{error}</p> : null}
      <div className="card-grid">
        {exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.name}</h3>
            <p>{exercise.muscleGroup ?? "Unassigned"}</p>
            <p>{exercise.archived ? "Archived" : "Active"}</p>
            {!exercise.archived ? (
              <button type="button" onClick={() => handleArchive(exercise.id)}>Archive</button>
            ) : null}
          </article>
        ))}
      </div>
    </section>
  );
}
