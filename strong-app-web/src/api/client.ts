import type {
  AuthResponse,
  CreateTemplateInput,
  Exercise,
  HistorySessionSummary,
  TemplateDetail,
  TemplateSummary,
  WorkoutSessionDetail,
} from "../types/models";

const API_BASE = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080/api";
const TOKEN_KEY = "strong_app_token";

function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string | null) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token);
    return;
  }
  localStorage.removeItem(TOKEN_KEY);
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  headers.set("Content-Type", "application/json");
  const token = getToken();
  if (token) {
    headers.set("Authorization", `Bearer ${token}`);
  }

  const response = await fetch(`${API_BASE}${path}`, { ...init, headers });
  if (!response.ok) {
    const body = await response.json().catch(() => ({ error: "Request failed" }));
    throw new Error(body.error ?? "Request failed");
  }
  if (response.status === 204) {
    return undefined as T;
  }
  return response.json() as Promise<T>;
}

export const api = {
  register(email: string, password: string) {
    return request<AuthResponse>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
  },
  login(email: string, password: string) {
    return request<AuthResponse>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
  },
  me() {
    return request<AuthResponse["user"]>("/me");
  },
  listTemplates() {
    return request<TemplateSummary[]>("/templates");
  },
  createTemplate(input: CreateTemplateInput) {
    return request<TemplateDetail>("/templates", {
      method: "POST",
      body: JSON.stringify(input),
    });
  },
  getTemplate(id: string) {
    return request<TemplateDetail>(`/templates/${id}`);
  },
  updateTemplate(id: string, input: CreateTemplateInput) {
    return request<TemplateDetail>(`/templates/${id}`, {
      method: "PUT",
      body: JSON.stringify(input),
    });
  },
  deleteTemplate(id: string) {
    return request<void>(`/templates/${id}`, {
      method: "DELETE",
    });
  },
  listExercises(includeArchived = false) {
    const qs = includeArchived ? "?includeArchived=true" : "";
    return request<Exercise[]>(`/exercises${qs}`);
  },
  createExercise(name: string, muscleGroup: string | null) {
    return request<Exercise>("/exercises", {
      method: "POST",
      body: JSON.stringify({ name, muscleGroup }),
    });
  },
  archiveExercise(id: string) {
    return request<void>(`/exercises/${id}/archive`, { method: "POST" });
  },
  getActiveWorkout() {
    return request<WorkoutSessionDetail | null>("/workouts/active");
  },
  startWorkout(templateId: string) {
    return request<WorkoutSessionDetail>("/workouts/start", {
      method: "POST",
      body: JSON.stringify({ templateId }),
    });
  },
  updateWorkoutSet(id: string, input: { actualReps?: number | null; actualWeight?: number | null; isCompleted?: boolean }) {
    return request<void>(`/workout-sets/${id}`, {
      method: "PATCH",
      body: JSON.stringify(input),
    });
  },
  completeWorkout(id: string) {
    return request<WorkoutSessionDetail>(`/workouts/${id}/complete`, { method: "POST" });
  },
  listHistory() {
    return request<HistorySessionSummary[]>("/workouts/history");
  },
  getWorkout(id: string) {
    return request<WorkoutSessionDetail>(`/workouts/${id}`);
  },
};
