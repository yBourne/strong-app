// @vitest-environment jsdom

import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { TemplateEditor } from "./TemplateEditor";
import { createExerciseDraft, type ExerciseDraft } from "../lib/templateForm";

const { api } = vi.hoisted(() => ({
  api: {
  listExercises: vi.fn(),
  },
}));

vi.mock("../api/client", () => ({
  api,
}));

function EditorHarness() {
  const [name, setName] = useState("Upper A");
  const [exercises, setExercises] = useState<ExerciseDraft[]>([
    createExerciseDraft({ exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" }),
  ]);

  return (
    <TemplateEditor
      ctaLabel="Save Template"
      error={null}
      exercises={exercises}
      heading="Template Builder"
      name={name}
      onNameChange={setName}
      onSave={() => {}}
      setExercises={setExercises}
      subheading="Build your next session"
    />
  );
}

describe("TemplateEditor", () => {
  beforeEach(() => {
    api.listExercises.mockReset();
    api.listExercises.mockResolvedValue([
      {
        id: "exercise-1",
        name: "Bench Press",
        muscleGroup: "Chest",
        isCustom: true,
        archived: false,
        createdAt: "2026-01-01T00:00:00Z",
      },
      {
        id: "exercise-2",
        name: "Cable Row",
        muscleGroup: "Back",
        isCustom: true,
        archived: false,
        createdAt: "2026-01-01T00:00:00Z",
      },
    ]);
  });

  it("keeps focus in the exercise name field while typing", async () => {
    const user = userEvent.setup();
    render(<EditorHarness />);

    const input = await screen.findByDisplayValue("Bench Press");
    await user.click(input);
    await user.type(input, " A");

    expect(document.activeElement).toBe(input);
    expect(screen.getByDisplayValue("Bench Press A")).toBeTruthy();
  });

  it("loads existing exercises as selectable suggestions", async () => {
    render(<EditorHarness />);

    await screen.findByDisplayValue("Bench Press");

    const option = document.querySelector('datalist option[value="Cable Row"]');
    expect(api.listExercises).toHaveBeenCalledWith();
    expect(option).toBeTruthy();
  });
});
