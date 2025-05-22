import { API_BASE } from "@/api/api.ts";
import type { Task } from "@/models.ts";
import { useMessagesStore } from "@/stores/messages.ts";

export async function getTasks() {
  const resp = await fetch(`${API_BASE}/tasks`);
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to get tasks", resp);
    return null;
  }

  return await resp.json() as Task[];
}

export async function getUserTasks(id: number | string) {
  const resp = await fetch(`${API_BASE}/tasks?userId=${id}`);
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to get tasks", resp);
    return null;
  }

  return await resp.json() as Task[];
}