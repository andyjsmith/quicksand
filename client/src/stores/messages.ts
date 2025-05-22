import { acceptHMRUpdate, defineStore } from "pinia";
import { ref } from "vue";

type MessageSeverity = "success" | "info" | "warn" | "error" | "secondary" | "contrast" | "";

export const parseError = async (message: string, error?: object | string | Response): Promise<string> => {
  let errorText = message;
  if (error instanceof Response) {
    // Try to get message from JSON, otherwise set status text
    try {
      const errorJSON = await error.json();
      if ("error" in errorJSON) {
        errorText += ": " + errorJSON.error;
      }
    } catch (e) {
      errorText += ": " + error.statusText;
    }
  } else if (error && typeof error === "string") {
    errorText += ": " + error;
  } else if (error && typeof error === "object" && "error" in error) {
    errorText += ": " + error.error;
  }

  return errorText;
};

export const useMessagesStore = defineStore("messages", () => {
  const text = ref("");
  const severity = ref<MessageSeverity>("");

  async function showError(message: string, error?: object | string | Response) {
    text.value = await parseError(message, error);
    severity.value = "error";
  }

  function showMessage(message: string, msgSeverity: MessageSeverity = "success") {
    text.value = message;
    severity.value = msgSeverity;
  }

  function clear() {
    text.value = "";
    severity.value = "";
  }

  return { text, severity, showError, showMessage, clear };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useMessagesStore, import.meta.hot));
}