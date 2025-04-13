import type { Deployment } from "@/models";
import { API_BASE } from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

export enum DeploymentStatus {
  UNKNOWN = "unknown",
  DEPLOYING = "deploying",
  RUNNING = "running",
  DELETING = "deleting",
  STARTING = "starting",
  FAILED = "failed",
  STOPPING = "stopping",
  STOPPED = "stopped",
  SUSPENDING = "suspending",
  SUSPENDED = "suspended"
}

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
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}`, { method: "DELETE" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to destroy deployment", resp);
  }
  return resp.ok;
}

/**
 * Stop a deployment
 * @param deploymentId The ID of the deployment to stop
 * @returns Boolean of success
 */
export async function stopDeployment(deploymentId: number | string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/stop`, { method: "POST" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to stop deployment", resp);
  }
  return resp.ok;
}

/**
 * Start/resume a deployment
 * @param deploymentId The ID of the deployment to start/resume
 * @returns Boolean of success
 */
export async function startDeployment(deploymentId: number | string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/start`, { method: "POST" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to start deployment", resp);
  }
  return resp.ok;
}

/**
 * Restart a deployment
 * @param deploymentId The ID of the deployment to restart
 * @returns Boolean of success
 */
export async function restartDeployment(deploymentId: number | string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/restart`, { method: "POST" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to restart deployment", resp);
  }
  return resp.ok;
}

/**
 * Suspend a deployment
 * @param deploymentId The ID of the deployment to suspend
 * @returns Boolean of success
 */
export async function suspendDeployment(deploymentId: number | string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/deployments/${deploymentId}/suspend`, { method: "POST" });
  if (!resp.ok) {
    await useMessagesStore().showError("Failed to suspend deployment", resp);
  }
  return resp.ok;
}