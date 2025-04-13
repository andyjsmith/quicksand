import { type Deployment, type Template, TemplateAdmin } from "@/models";
import {API_BASE} from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

export async function getTemplates() {
    const resp = await fetch(`${API_BASE}/templates`);
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to get templates", resp);
        return null;
    }

    return await resp.json() as Template[];
}

export async function getTemplate(id: number | string) {
    const resp = await fetch(`${API_BASE}/templates/${id}`);
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to get template", resp);
        return null;
    }

    return await resp.json() as Template;
}

export async function getTemplatesAdmin() {
    const resp = await fetch(`${API_BASE}/admin/templates`);
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to get templates", resp);
        return null;
    }

    return await resp.json() as TemplateAdmin[];
}

export async function getTemplateAdmin(id: number | string) {
    const resp = await fetch(`${API_BASE}/admin/templates/${id}`);
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to get template", resp);
        return null;
    }

    return new TemplateAdmin(await resp.json());
}

export async function deployTemplate(id: number | string, network: string, name: string = "") {
    const resp = await fetch(
        `${API_BASE}/templates/${id}/deploy`,
        {
            method: 'POST',
            body: new URLSearchParams({
                network: network,
                name: name
            })
        }
    );

    if (!resp.ok) {
        await useMessagesStore().showError("Failed to deploy template", resp);
        return null;
    }
    return await resp.json() as Deployment;
}

export async function updateTemplate(id: number | string, template: TemplateAdmin) {
    const resp = await fetch(`${API_BASE}/admin/templates/${id}`, {method: 'PUT', body: JSON.stringify(template)});
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to save template", resp);
        return null;
    }
    return resp;
}

export async function createTemplate(template: TemplateAdmin) {
    const resp = await fetch(`${API_BASE}/admin/templates`, {method: 'PUT', body: JSON.stringify(template)});
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to create template", resp);
        return null;
    }
    return resp;
}

export async function deleteTemplate(id: number | string) {
    const resp = await fetch(`${API_BASE}/admin/templates/${id}`, {method: 'DELETE'});
    if (!resp.ok) {
        await useMessagesStore().showError("Failed to delete template", resp);
        return null;
    }
    return resp;
}