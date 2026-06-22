import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import type { TemplateDetail } from "../types/models";

export function TemplateDetailPage() {
  const navigate = useNavigate();
  const { id: templateId = "" } = useParams();
  const [template, setTemplate] = useState<TemplateDetail | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.getTemplate(templateId).then(setTemplate).catch((err) => {
      setError(err instanceof Error ? err.message : "Failed to load template");
      setTemplate(null);
    });
  }, [templateId]);

  async function startWorkout() {
    await api.startWorkout(templateId);
    navigate("/workout/active");
  }

  async function handleDelete() {
    await api.deleteTemplate(templateId);
    navigate("/templates");
  }

  if (error) {
    return (
      <section className="empty-state">
        <p className="error">{error}</p>
        <Link className="button-link" to="/templates">Back to templates</Link>
      </section>
    );
  }

  if (!template) {
    return <section><p>Loading template…</p></section>;
  }

  return (
    <section>
      <div className="page-header">
        <div>
          <p className="eyebrow">Template Detail</p>
          <h2>{template.name}</h2>
        </div>
        <div className="action-row">
          <button onClick={startWorkout}>Start Workout</button>
          <Link className="button-link" to={`/templates/${template.id}/edit`}>Edit Template</Link>
        </div>
      </div>
      <div className="form-stack">
        {template.exercises.map((exercise) => (
          <article className="card" key={exercise.id}>
            <h3>{exercise.exerciseName}</h3>
            {exercise.sets.map((setItem) => (
              <p key={setItem.id}>
                Set {setItem.order + 1}: {setItem.targetReps} reps @ {setItem.targetWeight} kg
              </p>
            ))}
          </article>
        ))}
        <div className="action-row">
          <button type="button" className="danger-button" onClick={handleDelete}>Delete Template</button>
        </div>
      </div>
    </section>
  );
}
