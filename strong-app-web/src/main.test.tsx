// @vitest-environment jsdom

import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";

const api = {
  register: vi.fn(),
  login: vi.fn(),
  me: vi.fn(),
  listTemplates: vi.fn(),
  createTemplate: vi.fn(),
  getTemplate: vi.fn(),
  updateTemplate: vi.fn(),
  deleteTemplate: vi.fn(),
  listExercises: vi.fn(),
  createExercise: vi.fn(),
  archiveExercise: vi.fn(),
  getActiveWorkout: vi.fn(),
  startWorkout: vi.fn(),
  updateWorkoutSet: vi.fn(),
  completeWorkout: vi.fn(),
  listHistory: vi.fn(),
  getWorkout: vi.fn(),
};

vi.mock("./api/client", () => ({
  api,
  setToken: vi.fn(),
}));

describe("main entry routes", () => {
  beforeEach(() => {
    vi.resetModules();
    for (const mockFn of Object.values(api)) {
      mockFn.mockReset();
    }
    document.body.innerHTML = '<div id="root"></div>';
    window.history.pushState({}, "", "/templates");
    localStorage.setItem("strong_app_token", "test-token");
    api.me.mockResolvedValue({ id: "user-1", email: "tester@example.com" });
    api.listTemplates.mockResolvedValue([]);
  });

  afterEach(() => {
    localStorage.clear();
    document.body.innerHTML = "";
  });

  test("renders the templates route on page load", async () => {
    await import("./main");

    expect(await screen.findByText("Training blocks you can actually reuse")).toBeTruthy();
  });

  test("deletes a template from the detail page and returns to templates", async () => {
    window.history.pushState({}, "", "/templates/template-1");
    api.getTemplate.mockResolvedValue({
      id: "template-1",
      name: "Upper A",
      createdAt: "2026-01-01T00:00:00Z",
      updatedAt: "2026-01-01T00:00:00Z",
      exercises: [{
        id: "exercise-1",
        exerciseId: "exercise-1",
        exerciseName: "Bench Press",
        order: 0,
        sets: [{ id: "set-1", order: 0, targetReps: 5, targetWeight: 80 }],
      }],
    });
    api.deleteTemplate.mockResolvedValue(undefined);

    await import("./main");

    await userEvent.click(await screen.findByRole("button", { name: "Delete Template" }));

    expect(api.deleteTemplate).toHaveBeenCalledWith("template-1");
    expect(await screen.findByText("Training blocks you can actually reuse")).toBeTruthy();
  });

  test("navigates to history after finishing a workout", async () => {
    window.history.pushState({}, "", "/workout/active");
    localStorage.setItem("strong_app_rest_timer", String(Date.now() + 90_000));
    api.getActiveWorkout
      .mockResolvedValueOnce({
        id: "workout-1",
        templateId: "template-1",
        templateSnapshotName: "Upper A",
        status: "active",
        startedAt: "2026-01-01T00:00:00Z",
        endedAt: null,
        exercises: [{
          id: "exercise-1",
          exerciseId: "exercise-1",
          exerciseNameSnapshot: "Bench Press",
          order: 0,
          sets: [{
            id: "set-1",
            order: 0,
            plannedReps: 5,
            plannedWeight: 80,
            actualReps: null,
            actualWeight: null,
            isCompleted: false,
            completedAt: null,
          }],
        }],
      })
      .mockResolvedValueOnce({
        id: "workout-1",
        templateId: "template-1",
        templateSnapshotName: "Upper A",
        status: "active",
        startedAt: "2026-01-01T00:00:00Z",
        endedAt: null,
        exercises: [{
          id: "exercise-1",
          exerciseId: "exercise-1",
          exerciseNameSnapshot: "Bench Press",
          order: 0,
          sets: [{
            id: "set-1",
            order: 0,
            plannedReps: 5,
            plannedWeight: 80,
            actualReps: null,
            actualWeight: null,
            isCompleted: false,
            completedAt: null,
          }],
        }],
      })
      .mockResolvedValueOnce(null);
    api.listTemplates.mockResolvedValue([]);
    api.completeWorkout.mockResolvedValue({
      id: "workout-1",
      templateId: "template-1",
      templateSnapshotName: "Upper A",
      status: "completed",
      startedAt: "2026-01-01T00:00:00Z",
      endedAt: "2026-01-01T01:00:00Z",
      exercises: [],
    });
    api.listHistory.mockResolvedValue([{
      id: "workout-1",
      templateSnapshotName: "Upper A",
      startedAt: "2026-01-01T00:00:00Z",
      endedAt: "2026-01-01T01:00:00Z",
      exerciseCount: 1,
      completedSetCount: 1,
    }]);

    await import("./main");

    await userEvent.click(await screen.findByRole("button", { name: "Finish Workout" }));

    expect(api.completeWorkout).toHaveBeenCalledWith("workout-1");
    expect(await screen.findByText("Completed sessions")).toBeTruthy();
    expect(localStorage.getItem("strong_app_rest_timer")).toBeNull();
  });

  test("archives an exercise and refreshes the exercise list", async () => {
    window.history.pushState({}, "", "/exercises");
    api.listExercises
      .mockResolvedValueOnce([
        {
          id: "exercise-1",
          name: "Cable Fly",
          muscleGroup: "Chest",
          isCustom: true,
          archived: false,
          createdAt: "2026-01-01T00:00:00Z",
        },
      ])
      .mockResolvedValueOnce([
        {
          id: "exercise-1",
          name: "Cable Fly",
          muscleGroup: "Chest",
          isCustom: true,
          archived: false,
          createdAt: "2026-01-01T00:00:00Z",
        },
      ])
      .mockResolvedValueOnce([
        {
          id: "exercise-1",
          name: "Cable Fly",
          muscleGroup: "Chest",
          isCustom: true,
          archived: true,
          createdAt: "2026-01-01T00:00:00Z",
        },
      ]);
    api.archiveExercise.mockResolvedValue(undefined);

    await import("./main");

    await userEvent.click(await screen.findByRole("button", { name: "Archive" }));

    expect(api.archiveExercise).toHaveBeenCalledWith("exercise-1");
    expect(await screen.findByText("Archived")).toBeTruthy();
  });

  test("shows the backend archive constraint error", async () => {
    window.history.pushState({}, "", "/exercises");
    api.listExercises.mockResolvedValue([
      {
        id: "exercise-1",
        name: "Bench Press",
        muscleGroup: "Chest",
        isCustom: true,
        archived: false,
        createdAt: "2026-01-01T00:00:00Z",
      },
    ]);
    api.archiveExercise.mockRejectedValue(new Error("exercise is used by template/history and cannot be archived"));

    await import("./main");

    await userEvent.click(await screen.findByRole("button", { name: "Archive" }));

    expect(await screen.findByText("exercise is used by template/history and cannot be archived")).toBeTruthy();
    expect(await screen.findByText("Active")).toBeTruthy();
  });

  test("restores and displays an active workout rest timer from local storage", async () => {
    window.history.pushState({}, "", "/workout/active");
    localStorage.setItem("strong_app_rest_timer", String(Date.now() + 45_000));
    api.getActiveWorkout.mockResolvedValue({
      id: "workout-1",
      templateId: "template-1",
      templateSnapshotName: "Upper A",
      status: "active",
      startedAt: "2026-01-01T00:00:00Z",
      endedAt: null,
      exercises: [{
        id: "exercise-1",
        exerciseId: "exercise-1",
        exerciseNameSnapshot: "Bench Press",
        order: 0,
        sets: [{
          id: "set-1",
          order: 0,
          plannedReps: 5,
          plannedWeight: 80,
          actualReps: null,
          actualWeight: null,
          isCompleted: false,
          completedAt: null,
        }],
      }],
    });

    await import("./main");

    expect(await screen.findByText(/Rest timer:/)).toBeTruthy();
    expect(await screen.findByText("Upper A")).toBeTruthy();
  });

  test("renders history detail summary and set statuses", async () => {
    window.history.pushState({}, "", "/history/workout-1");
    api.getWorkout.mockResolvedValue({
      id: "workout-1",
      templateId: "template-1",
      templateSnapshotName: "Upper A",
      status: "completed",
      startedAt: "2026-01-01T00:00:00Z",
      endedAt: "2026-01-01T01:00:00Z",
      exercises: [{
        id: "exercise-1",
        exerciseId: "exercise-1",
        exerciseNameSnapshot: "Bench Press",
        order: 0,
        sets: [
          {
            id: "set-1",
            order: 0,
            plannedReps: 5,
            plannedWeight: 80,
            actualReps: 5,
            actualWeight: 80,
            isCompleted: true,
            completedAt: "2026-01-01T00:10:00Z",
          },
          {
            id: "set-2",
            order: 1,
            plannedReps: 5,
            plannedWeight: 82.5,
            actualReps: null,
            actualWeight: null,
            isCompleted: false,
            completedAt: null,
          },
        ],
      }],
    });

    await import("./main");

    expect(await screen.findByText("History Detail")).toBeTruthy();
    expect(await screen.findByText("Status: completed")).toBeTruthy();
    expect(await screen.findByText("Progress: 1/2 sets completed")).toBeTruthy();
    expect(await screen.findByText("Completed")).toBeTruthy();
    expect(await screen.findByText("Planned")).toBeTruthy();
  });
});
