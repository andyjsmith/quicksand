import { showError } from "@/helpers";
import type { Networks } from "@/models";

/**
 * Get available networks for deploying to.
 * @returns networks if successful and found, else null
 */
export async function getNetworks(): Promise<Networks | null> {
	const resp = await fetch("/api/v1/networks");

	if (!resp.ok) {
		showError("Could not retrieve networks");
		return null;
	}

	return await resp.json();
}