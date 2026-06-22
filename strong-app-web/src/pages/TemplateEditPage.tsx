import { useEffect, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { TemplateEditor } from "../components/TemplateEditor";
import { buildTemplateInput, createExerciseDraft, type ExerciseDraft } from "../lib/templateForm";

export function TemplateEditPage() {
  const navigate = useNavigate();
  const { id: templateId = "" } = useParams();
  const [name, setName] = useState("");
  const [exercises, setExercises] = useState<ExerciseDraft[]>([createExerciseDraft()]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    api.getTemplate(templateId).then((template) => {
      setName(template.name);
      setExercises(template.exercises.map((exercise) => createExerciseDraft({
        exerciseName: exercise.exerciseName,
        setsText: String(exercise.sets.length),
        repsText: String(exercise.sets[0]?.targetReps ?? 0),
        weightText: String(exercise.sets[0]?.targetWeight ?? 0),
      })));
    }).catch((err) => setError(err instanceof Error ? err.message : "Failed to load template"));
  }, [templateId]);

  async function handleSave() {
    try {
      await api.updateTemplate(templateId, buildTemplateInput(name, exercises));
      navigate(`/templates/${templateId}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to update template");
    }
  }

  return (
    <TemplateEditor
      ctaLabel="Save Changes"
      error={error}
      exercises={exercises}
      heading="Edit Template"
      name={name}
      onNameChange={setName}
      onSave={handleSave}
      setExercises={setExercises}
      subheading="Refine your training block"
    />
  );
}
