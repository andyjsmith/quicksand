import { showError } from "@/helpers";
import { API_BASE } from "@/api/api.ts";

export async function generateBackup(): Promise<any | null> {
  const resp = await fetch(`${API_BASE}/admin/config/backup`, { method: "POST" });
  if (!resp.ok) {
    showError("Failed to backup configuration", resp);
    return null;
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
    showError("Failed to restore backup", resp);
    return false;
  }
  return true;
}

export const backupUrl = `${API_BASE}/admin/config/backup`;