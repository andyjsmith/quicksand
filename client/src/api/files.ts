import { API_BASE } from "@/api/api.ts";
import type { FileItem } from "@/models.ts";
import { useMessagesStore } from "@/stores/messages.ts";

/**
 *
 * @param deploymentId The ID of the deployment
 * @param path The path on the VM to list, or the shared folder by default
 * @returns List of FileItem, else null
 */
export async function agentListFiles(deploymentId: number | string, path?: string): Promise<FileItem[] | null> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/agent/files/list?` + new URLSearchParams({ path: path || "" }).toString());

  if (!resp.ok) {
    if (resp.status === 404) {
      await useMessagesStore().showError("Deployment not found");
    } else {
      await useMessagesStore().showError("Failed to list files", resp);
    }
    return null;
  }

  return await resp.json();
}

/**
 *
 * @param deploymentId The ID of the deployment
 * @param path The path on the VM to download, or the shared folder by default
 * @param encrypt Encrypt the file before downloading
 */
export async function agentDownloadFile(deploymentId: number | string, path: string, encrypt: boolean = false): Promise<void> {
  const link = document.createElement("a");
  link.setAttribute("download", "");
  link.href = `${API_BASE}/deployments/${deploymentId}/agent/files/download?` + new URLSearchParams({
    name: path || "",
    encrypted: encrypt ? "true" : "false"
  }).toString();
  document.body.appendChild(link);
  link.click();
  link.remove();
}
