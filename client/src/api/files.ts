import { API_BASE } from "@/api/constants";
import type { FileItem } from "@/models.ts";
import { useMessagesStore } from "@/stores/messages.ts";

/**
 *
 * @param deploymentId The ID of the deployment
 * @param path The path on the VM to list, or the shared folder by default
 * @returns List of FileItem, else null
 */
export async function agentListFiles(deploymentId: number | string, path?: string): Promise<FileItem[] | undefined> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/agent/files/list?` + new URLSearchParams({ path: path || "" }).toString());

  if (!resp.ok) {
    if (resp.status === 404) {
      useMessagesStore().showError("Deployment not found");
    } else {
      await useMessagesStore().showErrorResponse("Failed to list files", resp);
    }
    return;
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

/**
 *
 * @param deploymentId The ID of the deployment
 * @param file The file to upload
 * @param progressCallback Optional callback that updates with progress percent
 */
export async function agentUploadFile(deploymentId: number | string, file: File, progressCallback?: (percent: number) => void): Promise<void> {
  const req = new XMLHttpRequest();
  const formData = new FormData();
  formData.append("file", file);
  
  const success = await new Promise((resolve: (s: boolean) => void) => {
    req.upload.addEventListener("progress", (event) => {
      if (event.lengthComputable) {
        progressCallback?.(event.loaded / event.total);
      }
    });
    req.addEventListener("progress", (event) => {
      if (event.lengthComputable) {
        progressCallback?.(event.loaded / event.total);
      }
    });
    req.addEventListener("loadend", () => {
      resolve(req.readyState === 4 && req.status === 200);
    });
    req.open("POST", `${API_BASE}/deployments/${deploymentId}/agent/files/upload`, true);
    req.setRequestHeader("Content-Type", "application/octet-stream");
    req.setRequestHeader("X-Quicksand-Filename", btoa(file.name));
    req.send(file);
  });

  if (!success) {
    throw new Error("Upload failed.");
  }
}
