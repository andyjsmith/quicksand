import { reactive, ref } from "vue";
import type { Task } from "@/models.ts";

type GlobalMessage = {
	message: string
	severity: "success" | "info" | "warn" | "error" | "secondary" | "contrast" | ""
}

export const globalMessage = ref<GlobalMessage | null>({
	message: "",
	severity: ""
})

export const tasks = ref<Task[]>([]);

export const currentUserId = ref<string | null>("0ad0a86d-dbfa-450e-87b9-43a0b4f883af");