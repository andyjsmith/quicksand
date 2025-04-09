import { ref } from "vue";
import type { Task } from "@/models.ts";

export class Store {
	public static taskFetchInterval: number | null = null;
}

export const tasks = ref<Task[]>([]);

export const currentUserId = ref<string | null>("38de6de7-322c-4b44-8d00-56476b13c1fa");