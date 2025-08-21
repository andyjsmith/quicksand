import type { EventInfo } from "@/models";
import { API_BASE } from "@/api/constants";

type EventQuery = {
  limit?: number;
  offset?: number;
  after?: number;
  before?: number;
}

export type EventsResponse = {
  events: EventInfo[];
  total: number;
  offset: number;
}

/**
 * Get an array of deployments the user has access to
 * @returns Array of deployments
 */
export async function list(query?: EventQuery): Promise<EventsResponse> {
  const url = new URL(`${API_BASE}/admin/events`, location.href);

  if (query) {
    for (const [key, value] of Object.entries(query)) {
      if (value !== undefined) {
        url.searchParams.append(key, value.toString());
      }
    }
  }

  const resp = await fetch(url);
  if (!resp.ok) {
    throw new Error("Failed to get events");
  }

  return await resp.json();
}