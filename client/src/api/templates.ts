import { showError } from "@/helpers";
import type { Template, TemplateAdmin } from "@/models";

export async function getTemplates() {
	const resp = await fetch('/api/v1/templates');
	if (!resp.ok) {
		showError("Failed to get templates", resp);
		return null;
	}

	return await resp.json() as Template[];
}

export async function getTemplate(id: number | string) {
	const resp = await fetch(`/api/v1/templates/${id}`);
	if (!resp.ok) {
		showError("Failed to get template", resp);
		return null;
	}

	return await resp.json() as Template;
}

export async function getTemplatesAdmin() {
	const resp = await fetch('/api/v1/admin/templates');
	if (!resp.ok) {
		showError("Failed to get templates", resp);
		return null;
	}

	return await resp.json() as TemplateAdmin[];
}

export async function getTemplateAdmin(id: number | string) {
	const resp = await fetch(`/api/v1/admin/templates/${id}`);
	if (!resp.ok) {
		showError("Failed to get template", resp);
		return null;
	}

	return await resp.json() as TemplateAdmin;
}
