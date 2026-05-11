import { useEffect, useState } from "react";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import type { WorkoutSessionDetail } from "../types/models";

export function HistoryDetailPage() {
  const { id = "" } = useParams();
  const [session, setSession] = useState<WorkoutSessionDetail | null>(null);
  useEffect(() => {
    api.getWorkout(id).then(setSession).catch(() => setSession(null));
  }, [id]);

  if (!session) return <section><p>Workout not found.</p></section>;

  return (
    <section>
      <p className="eyebrow">History Detail</p>
      <h2>{session.templateSnapshotName}</h2>
      <div className="form-stack">
        {session.exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.exerciseNameSnapshot}</h3>
            {exercise.sets.map((setItem) => (
              <p key={setItem.id}>
                Set {setItem.order + 1}: {setItem.actualReps ?? setItem.plannedReps ?? 0} reps @ {setItem.actualWeight ?? setItem.plannedWeight ?? 0} kg
              </p>
            ))}
          </article>
        ))}
      </div>
    </section>
  );
}
