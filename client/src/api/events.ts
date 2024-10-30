import { showError } from "@/helpers";
import type { EventInfo } from "@/models";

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

/**
 * Get an array of deployments the user has access to
 * @returns Array of deployments
 */
export async function getEvents(query?: EventQuery): Promise<EventsResponse | null> {
	const url = new URL('/api/v1/admin/events', location.href);

	if (query) {
		for (const [key, value] of Object.entries(query)) {
			if (value !== undefined) {
				url.searchParams.append(key, value.toString());
			}
		}
	}

	const resp = await fetch(url);
	if (!resp.ok) {
		showError("Failed to get events", resp);
		return null;
	}

	return await resp.json();
}