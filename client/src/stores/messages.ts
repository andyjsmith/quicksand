import { defineStore } from "pinia";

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
}

export const useMessagesStore = defineStore("messages", {
  state: () => ({
    text: "",
    severity: "" as MessageSeverity
  }),
  actions: {
    async showError(message: string, error?: object | string | Response) {
      this.text = await parseError(message, error);
      this.severity = "error";
    },
    showMessage(message: string, severity: MessageSeverity = "success") {
      this.text = message;
      this.severity = severity;
    },
    clearMessage() {
      this.text = "";
      this.severity = "";
    }
  }
});