import { showError } from "@/helpers";
import type { Networks } from "@/models";
import {API_BASE} from "@/api/api.ts";

/**
 * Get available networks for deploying to.
 * @returns networks if successful and found, else null
 */
export async function getNetworks(): Promise<Networks | null> {
	const resp = await fetch(`${API_BASE}/networks`);

	if (!resp.ok) {
		showError("Could not retrieve networks");
		return null;
	}

	return await resp.json();
}