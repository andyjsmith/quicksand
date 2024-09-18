import { showError } from "@/helpers";
import type { Deployment } from "@/models";

/**
 * Get an array of deployments the user has access to
 * @returns Array of deployments
 */
export async function getDeployments(): Promise<Deployment[] | null> {
	const resp = await fetch('/api/v1/deployments');
	if (!resp.ok) {
		showError("Failed to get deployments", resp);
		return null;
	}

	return await resp.json();
}

/**
 * 
 * @param deploymentId The ID of the deployment
 * @returns Deployment if successful and found, else null
 */
export async function getDeployment(deploymentId: number | string): Promise<Deployment | null> {
	const resp = await fetch(`/api/v1/deployments/${deploymentId}`);

	if (!resp.ok) {
		if (resp.status === 404) {
			showError("Deployment not found");
		} else {
			showError("Failed to get deployment", resp);
		}
		return null;
	}

	return await resp.json();
}


/**
 * Delete/destroy a deployment
 * @param deploymentId The ID of the deployment to delete
 * @returns Boolean of success
 */
export async function deleteDeployment(deploymentId: number | string): Promise<boolean> {
	const resp = await fetch(`/api/v1/deployments/${deploymentId}`, { method: 'DELETE' });
	if (!resp.ok) {
		showError("Failed to destroy deployment", resp);
	}
	return resp.ok;
}