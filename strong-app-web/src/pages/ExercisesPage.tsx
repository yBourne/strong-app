import { FormEvent, useEffect, useState } from "react";
import { api } from "../api/client";
import type { Exercise } from "../types/models";

export function ExercisesPage() {
  const [exercises, setExercises] = useState<Exercise[]>([]);
  const [name, setName] = useState("");
  const [muscleGroup, setMuscleGroup] = useState("");

  async function refresh() {
    const items = await api.listExercises(true);
    setExercises(items);
  }

  useEffect(() => {
    refresh().catch(() => setExercises([]));
  }, []);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    await api.createExercise(name, muscleGroup || null);
    setName("");
    setMuscleGroup("");
    await refresh();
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
      <div className="card-grid">
        {exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.name}</h3>
            <p>{exercise.muscleGroup ?? "Unassigned"}</p>
            <p>{exercise.archived ? "Archived" : "Active"}</p>
          </article>
        ))}
      </div>
    </section>
  );
}
