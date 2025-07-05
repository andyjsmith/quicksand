import { acceptHMRUpdate, defineStore } from "pinia";
import { type Template } from "@/models.ts";
import { computed, ref } from "vue";
import { getTemplates } from "@/api/templates.ts";

export const useTemplatesStore = defineStore("templates", () => {
  const templates = ref<Template[]>([]);
  const loading = ref(false);

  function clear() {
    templates.value = [];
  }

  async function update() {
    loading.value = true;
    templates.value = await getTemplates() || [];
    loading.value = false;
  }

  const count = computed(() => {
    return templates.value.length;
  });

  return { templates, clear, update, count, loading };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useTemplatesStore, import.meta.hot));
}