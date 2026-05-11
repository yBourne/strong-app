export type SessionStatus = "active" | "completed";

export interface Exercise {
  id: string;
  name: string;
  muscleGroup: string | null;
  isCustom: boolean;
  archived: boolean;
  createdAt: string;
}

export interface TemplateSetInput {
  targetReps: number;
  targetWeight: number;
}

export interface TemplateExerciseInput {
  exerciseName: string;
  sets: TemplateSetInput[];
}

export interface CreateTemplateInput {
  name: string;
  exercises: TemplateExerciseInput[];
}

export interface TemplateSummary {
  id: string;
  name: string;
  createdAt: string;
  updatedAt: string;
  exerciseCount: number;
}

export interface TemplateSet {
  id: string;
  order: number;
  targetReps: number;
  targetWeight: number;
}

export interface TemplateExercise {
  id: string;
  exerciseId: string;
  exerciseName: string;
  order: number;
  sets: TemplateSet[];
}

export interface TemplateDetail {
  id: string;
  name: string;
  createdAt: string;
  updatedAt: string;
  exercises: TemplateExercise[];
}

export interface WorkoutSet {
  id: string;
  order: number;
  plannedReps: number | null;
  plannedWeight: number | null;
  actualReps: number | null;
  actualWeight: number | null;
  isCompleted: boolean;
  completedAt: string | null;
}

export interface WorkoutExercise {
  id: string;
  exerciseId: string;
  exerciseNameSnapshot: string;
  order: number;
  sets: WorkoutSet[];
}

export interface WorkoutSessionDetail {
  id: string;
  templateId: string | null;
  templateSnapshotName: string;
  status: SessionStatus;
  startedAt: string;
  endedAt: string | null;
  exercises: WorkoutExercise[];
}

export interface HistorySessionSummary {
  id: string;
  templateSnapshotName: string;
  startedAt: string;
  endedAt: string | null;
  exerciseCount: number;
  completedSetCount: number;
}

export interface AuthResponse {
  token: string;
  user: {
    id: string;
    email: string;
    createdAt?: string;
  };
}
