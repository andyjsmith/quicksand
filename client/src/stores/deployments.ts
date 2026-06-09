import { acceptHMRUpdate, defineStore } from "pinia";
import { type Deployment } from "@/models.ts";
import { computed, ref } from "vue";
import { api } from "@/api/api.ts";

export const useDeploymentsStore = defineStore("deployments", () => {
  const deployments = ref<Deployment[]>([]);
  const loading = ref(false);

  function clear() {
    deployments.value = [];
  }

  async function update() {
    loading.value = true;
    deployments.value = await api.deployment.list() || [];
    loading.value = false;
  }

  const count = computed(() => {
    return deployments.value.length;
  });

  return { deployments, loading, clear, update, count };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useDeploymentsStore, import.meta.hot));
}