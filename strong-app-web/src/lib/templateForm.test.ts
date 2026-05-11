import { describe, expect, it } from "vitest";
import { buildTemplateInput, getExerciseErrors, getTemplateNameError } from "./templateForm";

describe("templateForm", () => {
  it("validates required template name", () => {
    expect(getTemplateNameError("")).toBe("Template name is required.");
  });

  it("flags invalid exercise values", () => {
    expect(getExerciseErrors([{ exerciseName: "", setsText: "0", repsText: "", weightText: "-1" }])[0]).toMatchObject({
      exerciseName: "Exercise name is required.",
      setsText: "Sets must be a whole number of at least 1.",
      repsText: "Reps is required.",
      weightText: "Weight must be 0 or more.",
    });
  });

  it("builds template input payload", () => {
    expect(
      buildTemplateInput(" Upper A ", [{ exerciseName: "Bench Press", setsText: "2", repsText: "5", weightText: "80" }]),
    ).toEqual({
      name: "Upper A",
      exercises: [{
        exerciseName: "Bench Press",
        sets: [
          { targetReps: 5, targetWeight: 80 },
          { targetReps: 5, targetWeight: 80 },
        ],
      }],
    });
  });
});
