import { globalMessage } from './store';

export const complementaryTextColor = (color: string | undefined) => {
	if (!color) {
		return "#fff";
	}
	const r = parseInt(color.substring(0, 2), 16);
	const g = parseInt(color.substring(2, 4), 16);
	const b = parseInt(color.substring(4, 6), 16);
	const uicolors = [r / 255, g / 255, b / 255];
	const c = uicolors.map((col) => {
		if (col <= 0.03928) {
			return col / 12.92;
		}
		return Math.pow((col + 0.055) / 1.055, 2.4);
	});
	const L = (0.2126 * c[0]) + (0.7152 * c[1]) + (0.0722 * c[2]);
	return (L > 0.279) ? "#000" : "#fff";
}

export const parseError = async (message: string, error?: object | string | Response): Promise<string> => {
	let errorText = message;
	if (error instanceof Response) {
		// Try to get message from JSON, otherwise set status text
		try {
			const errorJSON = await error.json();
			if ("error" in errorJSON) {
				errorText += ": " + errorJSON.error;
			}
		} catch (e) {
			errorText += ": " + error.statusText;
		}
	} else if (error && typeof error === "string") {
		errorText += ": " + error;
	} else if (error && typeof error === "object" && "error" in error) {
		errorText += ": " + error.error;
	}

	return errorText;
}

export const showError = async (message: string, error?: object | string | Response) => {
	globalMessage.value = {
		message: await parseError(message, error),
		severity: "error"
	};
}


/**
 * Converts a time delta in milliseconds to a human-readable string.
 * 
 * @param {number} milliseconds - The time delta in milliseconds. Negative values
 *                                represent future times, while positive values
 *                                represent past times.
 * @returns {string} A human-readable string representing the time delta.
 */
export function timeAgo(milliseconds: number) {
	// Define the time units in milliseconds
	const units = [
		{ name: 'year', ms: 365 * 24 * 60 * 60 * 1000 },
		{ name: 'month', ms: 30 * 24 * 60 * 60 * 1000 },
		{ name: 'week', ms: 7 * 24 * 60 * 60 * 1000 },
		{ name: 'day', ms: 24 * 60 * 60 * 1000 },
		{ name: 'hour', ms: 60 * 60 * 1000 },
		{ name: 'minute', ms: 60 * 1000 },
		{ name: 'second', ms: 1000 },
	];

	// Determine the absolute value of milliseconds to handle negative values
	const absMs = Math.abs(milliseconds);

	// If within 10 seconds, return "just now"
	if (absMs < 10000) {
		return milliseconds < 0 ? 'in a few seconds' : 'just now';
	}

	// Find the appropriate time unit
	for (const unit of units) {
		const count = Math.floor(absMs / unit.ms);
		if (count >= 1) {
			const unitName = count === 1 ? unit.name : unit.name + 's';
			return milliseconds < 0 ? `in ${count} ${unitName}` : `${count} ${unitName} ago`;
		}
	}
}