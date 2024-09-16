import { ref } from 'vue'

type GlobalMessage = {
	message: string
	severity: "success" | "info" | "warn" | "error" | "secondary" | "contrast" | ""
}

export const globalMessage = ref<GlobalMessage | null>({
	message: "",
	severity: ""
})