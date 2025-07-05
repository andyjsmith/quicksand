import { acceptHMRUpdate, defineStore } from "pinia";
import { type Deployment } from "@/models.ts";
import { computed, ref } from "vue";
import { getDeployments } from "@/api/deployments.ts";

export const useDeploymentsStore = defineStore("deployments", () => {
  const deployments = ref<Deployment[]>([]);
  const loading = ref(false);

  function clear() {
    deployments.value = [];
  }

  async function update() {
    loading.value = true;
    deployments.value = await getDeployments() || [];
    loading.value = false;
  }

  const count = computed(() => {
    return deployments.value.length;
  });

  return { deployments, clear, update, count };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useDeploymentsStore, import.meta.hot));
}