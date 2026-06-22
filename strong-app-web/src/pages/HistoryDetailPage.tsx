import { useEffect, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import type { WorkoutSessionDetail } from "../types/models";

export function HistoryDetailPage() {
  const navigate = useNavigate();
  const { id = "" } = useParams();
  const [session, setSession] = useState<WorkoutSessionDetail | null>(null);
  useEffect(() => {
    api.getWorkout(id).then(setSession).catch(() => setSession(null));
  }, [id]);

  if (!session) {
    return (
      <section className="empty-state">
        <p>Workout not found.</p>
        <button type="button" onClick={() => navigate("/history")}>Back to history</button>
      </section>
    );
  }

  const completedSets = session.exercises.reduce(
    (count, exercise) => count + exercise.sets.filter((setItem) => setItem.isCompleted).length,
    0,
  );
  const totalSets = session.exercises.reduce((count, exercise) => count + exercise.sets.length, 0);

  return (
    <section>
      <div className="page-header">
        <div>
          <p className="eyebrow">History Detail</p>
          <h2>{session.templateSnapshotName}</h2>
        </div>
        <Link className="button-link" to="/history">Back to history</Link>
      </div>
      <div className="card summary-card">
        <p>Status: {session.status}</p>
        <p>Started: {new Date(session.startedAt).toLocaleString()}</p>
        <p>Ended: {session.endedAt ? new Date(session.endedAt).toLocaleString() : "In progress"}</p>
        <p>Progress: {completedSets}/{totalSets} sets completed</p>
      </div>
      <div className="form-stack">
        {session.exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.exerciseNameSnapshot}</h3>
            {exercise.sets.map((setItem) => (
              <div className="set-detail" key={setItem.id}>
                <p>
                  Set {setItem.order + 1}: {setItem.actualReps ?? setItem.plannedReps ?? 0} reps @ {setItem.actualWeight ?? setItem.plannedWeight ?? 0} kg
                </p>
                <span className={setItem.isCompleted ? "status-pill done" : "status-pill"}>
                  {setItem.isCompleted ? "Completed" : "Planned"}
                </span>
              </div>
            ))}
          </article>
        ))}
      </div>
    </section>
  );
}
