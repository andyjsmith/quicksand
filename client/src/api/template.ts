import { type Deployment, type Template, TemplateAdmin } from "@/models";
import { API_BASE } from "@/api/constants";
import { useMessagesStore } from "@/stores/messages.ts";

export async function list(): Promise<Template[] | undefined> {
  const resp = await fetch(`${API_BASE}/templates`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get templates", resp);
    return;
  }

  return await resp.json() as Template[];
}

export async function get(id: number | string): Promise<Template | undefined> {
  const resp = await fetch(`${API_BASE}/templates/${id}`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get template", resp);
    return;
  }

  return await resp.json() as Template;
}

export async function listAdmin(): Promise<TemplateAdmin[] | undefined> {
  const resp = await fetch(`${API_BASE}/admin/templates`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get templates", resp);
    return;
  }

  return await resp.json() as TemplateAdmin[];
}

export async function getAdmin(id: number | string): Promise<TemplateAdmin | undefined> {
  const resp = await fetch(`${API_BASE}/admin/templates/${id}`);
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to get template", resp);
    return;
  }

  return new TemplateAdmin(await resp.json());
}

export async function deploy(id: number | string, network: string, name: string = ""): Promise<Deployment | undefined> {
  const resp = await fetch(
    `${API_BASE}/templates/${id}/deploy`,
    {
      method: "POST",
      body: new URLSearchParams({
        network: network,
        name: name
      })
    }
  );

  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to deploy template", resp);
    return;
  }
  return await resp.json() as Deployment;
}

export async function update(id: number | string, template: TemplateAdmin): Promise<Template | undefined> {
  const resp = await fetch(`${API_BASE}/admin/templates/${id}`, { method: "PUT", body: JSON.stringify(template) });
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to save template", resp);
    return;
  }
  return await resp.json() as Template;
}

export async function create(template: TemplateAdmin): Promise<Template | undefined> {
  const resp = await fetch(`${API_BASE}/admin/templates`, { method: "PUT", body: JSON.stringify(template) });
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to create template", resp);
    return;
  }
  return await resp.json() as Template;
}

export async function remove(id: number | string): Promise<boolean> {
  const resp = await fetch(`${API_BASE}/admin/templates/${id}`, { method: "DELETE" });
  if (!resp.ok) {
    await useMessagesStore().showErrorResponse("Failed to delete template", resp);
    return false;
  }
  return true;
}