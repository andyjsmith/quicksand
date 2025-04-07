import { API_BASE } from "@/api/api.ts";
import { showError } from "@/helpers.ts";
import type { Task, Template } from "@/models.ts";

export async function getTasks() {
  const resp = await fetch(`${API_BASE}/tasks`);
  if (!resp.ok) {
    showError("Failed to get tasks", resp);
    return null;
  }

  return await resp.json() as Task[];
}

export async function getUserTasks(id: number | string) {
  const resp = await fetch(`${API_BASE}/tasks?userId=${id}`);
  if (!resp.ok) {
    showError("Failed to get tasks", resp);
    return null;
  }

  return await resp.json() as Task[];
}