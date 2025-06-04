import { acceptHMRUpdate, defineStore } from "pinia";
import { ref } from "vue";

type MessageSeverity = "success" | "info" | "warn" | "error" | "secondary" | "contrast" | "";

export const parseErrorResponse = async (message: string, error: Response): Promise<string> => {
  let errorText = message;
  // Try to get message from JSON, otherwise set status text
  try {
    const errorJSON = await error.json();
    if ("error" in errorJSON) {
      errorText += ": " + errorJSON.error;
    }
  } catch (_) {
    errorText += ": " + error.statusText;
  }

  return errorText;
};

export const parseError = (message: string, error?: object | string): string => {
  let errorText = message;
  if (error && typeof error === "string") {
    errorText += ": " + error;
  } else if (error && typeof error === "object" && "error" in error) {
    errorText += ": " + error.error;
  }

  return errorText;
};

export const useMessagesStore = defineStore("messages", () => {
  const text = ref("");
  const severity = ref<MessageSeverity>("");

  async function showErrorResponse(message: string, error: | Response) {
    text.value = await parseErrorResponse(message, error);
    severity.value = "error";
  }

  function showError(message: string, error?: object | string) {
    text.value = parseError(message, error);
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

  return { text, severity, showError, showErrorResponse, showMessage, clear };
});

if (import.meta.hot) {
  import.meta.hot.accept(acceptHMRUpdate(useMessagesStore, import.meta.hot));
}