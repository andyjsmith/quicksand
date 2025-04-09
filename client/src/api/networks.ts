import type {Networks, ProxmoxInterface} from "@/models";
import {API_BASE} from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

/**
 * Get available networks for deploying to.
 * @returns networks if successful and found, else null
 */
export async function getNetworks(): Promise<Networks | null> {
    const resp = await fetch(`${API_BASE}/networks`);

    if (!resp.ok) {
        useMessagesStore().showError("Could not retrieve networks");
        return null;
    }

    return await resp.json();
}

export async function getInterfaces(type: string = "bridge") {
    const resp = await fetch(`${API_BASE}/admin/networks/interfaces?` + new URLSearchParams({type: type}).toString());
    if (!resp.ok) {
        useMessagesStore().showError("Could not retrieve interfaces");
        return null;
    }
    return await resp.json() as ProxmoxInterface[];
}