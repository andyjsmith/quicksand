import { API_BASE } from "@/api/constants";
import type { Task } from "@/models.ts";
import { useMessagesStore } from "@/stores/messages.ts";

export async function getTasks(): Promise<Task[] | undefined> {
  const resp = await fetch(`${API_BASE}/tasks`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get tasks", resp);
    return;
  }

  return await resp.json() as Task[];
}

export async function getUserTasks(id: number | string): Promise<Task[] | undefined> {
  const resp = await fetch(`${API_BASE}/tasks?userId=${id}`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get tasks", resp);
    return;
  }

  return await resp.json() as Task[];
}