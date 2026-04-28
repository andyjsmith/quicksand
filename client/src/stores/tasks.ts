import { acceptHMRUpdate, defineStore } from "pinia";
import { type Task } from "@/models.ts";
import { ref } from "vue";
import { useUserStore } from "@/stores/user.ts";
import { useDeploymentsStore } from "@/stores/deployments.ts";
import { api } from "@/api/api.ts";

export const useTasksStore = defineStore("tasks", () => {
  const user = useUserStore();
  const deployments = useDeploymentsStore();

  const tasks = ref<Task[]>([]);
  const fetchInterval = ref<number | null>(null);

  function clear() {
    tasks.value = [];
  }

  async function sync() {
    if (!user.id) {
      return;
    }
    tasks.value = await api.task.listForUser(user.id) || [];
  }

  function startSync() {
    if (fetchInterval.value) return;

    async function _update() {
      if (!user.id) {
        stopSync();
        return;
      }
      const fetchedTasks = await api.task.listForUser(user.id);
      if (fetchedTasks !== undefined && tasks.value.length != fetchedTasks.length) {
        // Tasks changed, reload deployments
        void deployments.update();
      }
      if (fetchedTasks == undefined || fetchedTasks.length === 0) {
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