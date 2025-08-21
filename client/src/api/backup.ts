import { API_BASE } from "@/api/constants";
import { useMessagesStore } from "@/stores/messages.ts";

export async function restoreBackup(backup: string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/admin/config/restore`, {
    method: "POST",
    body: backup,
    headers: { "Content-Type": "application/json" }
  });
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to restore backup", resp);
    return false;
  }
  return true;
}

export const backupUrl = `${API_BASE}/admin/config/backup`;