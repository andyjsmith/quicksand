import { acceptHMRUpdate, defineStore } from "pinia";
import { type Task } from "@/models.ts";
import { ref } from "vue";
import { getUserTasks } from "@/api/tasks.ts";
import { useUserStore } from "@/stores/user.ts";

export const useTasksStore = defineStore("tasks", () => {
  const user = useUserStore();

  const tasks = ref<Task[]>([]);
  const fetchInterval = ref<number | null>(null);

  function clear() {
    tasks.value = [];
  }

  async function sync() {
    if (!user.id) {
      return;
    }
    tasks.value = await getUserTasks(user.id) || [];
  }

  function startSync() {
    if (fetchInterval.value) return;

    async function _update() {
      if (!user.id) {
        stopSync();
        return;
      }
      const fetchedTasks = await getUserTasks(user.id);
      if (fetchedTasks == null || fetchedTasks.length === 0) {
        stopSync();
      } else {
        tasks.value = fetchedTasks;
      }
    }

    fetchInterval.value = setInterval(_update, 1000);
    _update().then(() => null);
  }

  function stopSync() {
    if (fetchInterval.value) clearInterval(fetchInterval.value);
    fetchInterval.value = null;
    tasks.value = [];
  }

  return { tasks, fetchInterval, clear, startSync, stopSync, sync };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useTasksStore, import.meta.hot));
}