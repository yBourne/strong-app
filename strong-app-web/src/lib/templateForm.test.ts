import { describe, expect, it } from "vitest";
import {
  buildTemplateInput,
  createExerciseDraft,
  duplicateExerciseDraft,
  getExerciseErrors,
  getTemplateNameError,
  moveExerciseDraft,
  removeExerciseDraft,
} from "./templateForm";

describe("templateForm", () => {
  it("validates required template name", () => {
    expect(getTemplateNameError("")).toBe("Template name is required.");
  });

  it("flags invalid exercise values", () => {
    expect(getExerciseErrors([createExerciseDraft({ exerciseName: "", setsText: "0", repsText: "", weightText: "-1" })])[0]).toMatchObject({
      exerciseName: "Exercise name is required.",
      setsText: "Sets must be a whole number of at least 1.",
      repsText: "Reps is required.",
      weightText: "Weight must be 0 or more.",
    });
  });

  it("builds template input payload", () => {
    expect(
      buildTemplateInput(" Upper A ", [createExerciseDraft({ exerciseName: "Bench Press", setsText: "2", repsText: "5", weightText: "80" })]),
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

  it("duplicates an exercise draft after the current item", () => {
    const input = [
      createExerciseDraft({ exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" }),
      createExerciseDraft({ exerciseName: "Row", setsText: "3", repsText: "8", weightText: "60" }),
    ];

    const duplicated = duplicateExerciseDraft(input, 0);

    expect(duplicated.map(({ id, ...item }) => item)).toEqual([
      { exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" },
      { exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" },
      { exerciseName: "Row", setsText: "3", repsText: "8", weightText: "60" },
    ]);
    expect(duplicated[0]?.id).not.toBe(duplicated[1]?.id);
  });

  it("moves an exercise draft up or down within bounds", () => {
    const input = [
      createExerciseDraft({ exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" }),
      createExerciseDraft({ exerciseName: "Row", setsText: "3", repsText: "8", weightText: "60" }),
      createExerciseDraft({ exerciseName: "Curl", setsText: "2", repsText: "12", weightText: "15" }),
    ];

    expect(moveExerciseDraft(input, 1, -1).map((item) => item.exerciseName)).toEqual(["Row", "Bench Press", "Curl"]);
    expect(moveExerciseDraft(input, 1, 1).map((item) => item.exerciseName)).toEqual(["Bench Press", "Curl", "Row"]);
    expect(moveExerciseDraft(input, 0, -1).map((item) => item.exerciseName)).toEqual(["Bench Press", "Row", "Curl"]);
  });

  it("removes an exercise draft but keeps at least one row", () => {
    const input = [
      createExerciseDraft({ exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" }),
      createExerciseDraft({ exerciseName: "Row", setsText: "3", repsText: "8", weightText: "60" }),
    ];

    expect(removeExerciseDraft(input, 1).map(({ id, ...item }) => item)).toEqual([
      { exerciseName: "Bench Press", setsText: "3", repsText: "5", weightText: "80" },
    ]);
    expect(removeExerciseDraft([input[0]], 0)).toEqual([input[0]]);
  });
});
