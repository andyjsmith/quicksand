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