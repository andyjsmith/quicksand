import { API_BASE } from "@/api/api.ts";
import type { Task } from "@/models.ts";
import { currentUserId, Store, tasks } from "@/store.ts";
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

export function startTaskSync() {
  if (Store.taskFetchInterval) return;

  Store.taskFetchInterval = setInterval(async () => {
    if (!currentUserId.value) {
      stopTaskSync();
      return;
    }
    const fetchedTasks = await getUserTasks(currentUserId.value);
    if (fetchedTasks == null || fetchedTasks.length === 0) {
      stopTaskSync();
    } else {
      tasks.value = fetchedTasks;
    }
  }, 1000);
}

export function stopTaskSync() {
  if (Store.taskFetchInterval) clearInterval(Store.taskFetchInterval);
  Store.taskFetchInterval = null;
  tasks.value = [];
}