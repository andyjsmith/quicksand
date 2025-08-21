import type { EventInfo } from "@/models";
import { API_BASE } from "@/api/constants";
import { useMessagesStore } from "@/stores/messages.ts";

type EventQuery = {
  limit?: number;
  offset?: number;
  after?: number;
  before?: number;
}

type EventsResponse = {
  events: EventInfo[];
  total: number;
  offset: number;
}

const messages = useMessagesStore();

/**
 * Get an array of deployments the user has access to
 * @returns Array of deployments
 */
export async function getEvents(query?: EventQuery): Promise<EventsResponse | undefined> {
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
    await messages.showErrorResponse("Failed to get events", resp);
    return;
  }

  return await resp.json();
}