import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { TemplateEditor } from "../components/TemplateEditor";
import { buildTemplateInput, createExerciseDraft, type ExerciseDraft } from "../lib/templateForm";

export function TemplateFormPage() {
  const navigate = useNavigate();
  const [name, setName] = useState("");
  const [exercises, setExercises] = useState<ExerciseDraft[]>([createExerciseDraft()]);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    try {
      const created = await api.createTemplate(buildTemplateInput(name, exercises));
      navigate(`/templates/${created.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to save template");
    }
  }

  return (
    <TemplateEditor
      ctaLabel="Save Template"
      error={error}
      exercises={exercises}
      heading="Template Builder"
      name={name}
      onNameChange={setName}
      onSave={handleSave}
      setExercises={setExercises}
      subheading="Build your next session"
    />
  );
}
