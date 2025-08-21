import type { Networks, ProxmoxInterface } from "@/models";
import { API_BASE } from "@/api/constants";
import { useMessagesStore } from "@/stores/messages.ts";
import type { NetworkConfig } from "@/models/networks.ts";

/**
 * Get available networks for deploying to.
 * @returns networks if successful and found, else null
 */
export async function list(): Promise<Networks | undefined> {
  const resp = await fetch(`${API_BASE}/networks`);

  if (!resp.ok) {
    useMessagesStore().showError("Could not retrieve networks");
    return;
  }

  return await resp.json();
}

export async function listInterfaces(type: string = "bridge"): Promise<ProxmoxInterface[] | undefined> {
  const resp = await fetch(`${API_BASE}/admin/networks/interfaces?` + new URLSearchParams({ type: type }).toString());
  if (!resp.ok) {
    useMessagesStore().showError("Could not retrieve interfaces");
    return;
  }
  return await resp.json() as ProxmoxInterface[];
}

export async function listAdmin(): Promise<NetworkConfig | undefined> {
  const resp = await fetch(`${API_BASE}/admin/networks`);
  if (!resp.ok) {
    useMessagesStore().showError("Could not retrieve networks");
    return;
  }
  return await resp.json() as NetworkConfig;
}

export async function update(networks: NetworkConfig): Promise<NetworkConfig> {
  const resp = await fetch(`${API_BASE}/admin/networks`, {
    method: "POST",
    body: JSON.stringify(networks),
    headers: {
      "Content-Type": "application/json"
    }
  });
  if (!resp.ok) {
    throw new Error("Could not update networks");
  }
  return await resp.json() as NetworkConfig;
}