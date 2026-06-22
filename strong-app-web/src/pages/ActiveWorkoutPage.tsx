import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import type { TemplateSummary, WorkoutSessionDetail } from "../types/models";

const TIMER_KEY = "strong_app_rest_timer";

export function ActiveWorkoutPage() {
  const navigate = useNavigate();
  const [session, setSession] = useState<WorkoutSessionDetail | null>(null);
  const [templates, setTemplates] = useState<TemplateSummary[]>([]);
  const [draftMap, setDraftMap] = useState<Record<string, { reps: string; weight: string }>>({});
  const [now, setNow] = useState(Date.now());

  async function refresh() {
    const [active, list] = await Promise.all([api.getActiveWorkout(), api.listTemplates()]);
    setSession(active);
    setTemplates(list);
  }

  useEffect(() => {
    refresh().catch(() => undefined);
  }, []);

  useEffect(() => {
    if (!session) return;
    const next: Record<string, { reps: string; weight: string }> = {};
    for (const exercise of session.exercises) {
      for (const setItem of exercise.sets) {
        next[setItem.id] = {
          reps: String(setItem.actualReps ?? setItem.plannedReps ?? ""),
          weight: String(setItem.actualWeight ?? setItem.plannedWeight ?? ""),
        };
      }
    }
    setDraftMap(next);
  }, [session]);

  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, []);

  const remainingSeconds = useMemo(() => {
    const endsAt = Number(localStorage.getItem(TIMER_KEY) ?? "0");
    return endsAt > now ? Math.ceil((endsAt - now) / 1000) : 0;
  }, [now]);

  async function markComplete(setId: string) {
    const draft = draftMap[setId];
    const actualReps = Number.parseInt(draft?.reps ?? "", 10);
    const actualWeight = Number.parseFloat(draft?.weight ?? "");
    await api.updateWorkoutSet(setId, {
      actualReps: Number.isNaN(actualReps) ? null : actualReps,
      actualWeight: Number.isNaN(actualWeight) ? null : actualWeight,
      isCompleted: true,
    });
    localStorage.setItem(TIMER_KEY, String(Date.now() + 90_000));
    await refresh();
  }

  async function finishWorkout() {
    if (!session) return;
    await api.completeWorkout(session.id);
    localStorage.removeItem(TIMER_KEY);
    navigate("/history");
  }

  if (!session) {
    return (
      <section>
        <p className="eyebrow">Active Workout</p>
        <h2>No active workout</h2>
        <div className="card-grid">
          {templates.map((template) => (
            <button className="card left" key={template.id} onClick={() => api.startWorkout(template.id).then(refresh)}>
              <h3>{template.name}</h3>
              <p>{template.exerciseCount} exercises</p>
            </button>
          ))}
        </div>
      </section>
    );
  }

  return (
    <section>
      <p className="eyebrow">Active Workout</p>
      <h2>{session.templateSnapshotName}</h2>
      {remainingSeconds > 0 ? <p className="timer-pill">Rest timer: {remainingSeconds}s</p> : null}
      <div className="form-stack">
        {session.exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.exerciseNameSnapshot}</h3>
            {exercise.sets.map((setItem) => (
              <div className="set-row" key={setItem.id}>
                <span>Set {setItem.order + 1}</span>
                <input value={draftMap[setItem.id]?.reps ?? ""} onChange={(e) => setDraftMap((current) => ({ ...current, [setItem.id]: { ...current[setItem.id], reps: e.target.value } }))} />
                <input value={draftMap[setItem.id]?.weight ?? ""} onChange={(e) => setDraftMap((current) => ({ ...current, [setItem.id]: { ...current[setItem.id], weight: e.target.value } }))} />
                <button onClick={() => markComplete(setItem.id)}>{setItem.isCompleted ? "Done" : "Mark"}</button>
              </div>
            ))}
          </article>
        ))}
      </div>
      <button onClick={finishWorkout}>Finish Workout</button>
    </section>
  );
}
