import type {Deployment} from "@/models";
import {API_BASE} from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

/**
 * Get an array of deployments the user has access to
 * @returns Array of deployments
 */
export async function getDeployments(): Promise<Deployment[] | null> {
    const resp = await fetch(`${API_BASE}/deployments`);
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to get deployments", resp);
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
    const resp = await fetch(`${API_BASE}/deployments/${deploymentId}`);

    if (!resp.ok) {
        if (resp.status === 404) {
            await useMessagesStore().showError("Deployment not found");
        } else {
            await useMessagesStore().showError("Failed to get deployment", resp);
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
    const resp = await fetch(`${API_BASE}/deployments/${deploymentId}`, {method: 'DELETE'});
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to destroy deployment", resp);
    }
    return resp.ok;
}