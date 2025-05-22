import { defineStore } from "pinia";
import { ref } from "vue";

export const useUserStore = defineStore("user", () => {
  const id = ref<string | null>("38de6de7-322c-4b44-8d00-56476b13c1fa");

  return { id };
});