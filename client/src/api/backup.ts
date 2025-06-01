import { API_BASE } from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

export async function generateBackup(): Promise<any | undefined> {
  const resp = await fetch(`${API_BASE}/admin/config/backup`, { method: "POST" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to backup configuration", resp);
    return;
  }

  return await resp.json();
}

export async function restoreBackup(backup: any): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/admin/config/restore`, {
    method: "POST",
    body: backup,
    headers: { "Content-Type": "application/json" }
  });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to restore backup", resp);
    return false;
  }
  return true;
}

export const backupUrl = `${API_BASE}/admin/config/backup`;