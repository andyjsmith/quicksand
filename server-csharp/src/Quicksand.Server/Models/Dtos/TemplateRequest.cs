using System.ComponentModel.DataAnnotations;

namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Request body for creating or updating a template (PUT /api/v1/admin/templates and
/// PUT /api/v1/admin/templates/{id}).
/// </summary>
/// <param name="Enabled">Whether the template should be available for deployment.</param>
/// <param name="Vmid">Proxmox VM ID of the source template VM.</param>
/// <param name="Name">Display name of the template.</param>
/// <param name="Subtitle">Short subtitle shown in the UI.</param>
/// <param name="Description">Full description of the template.</param>
/// <param name="Software">List of software tags associated with the template.</param>
/// <param name="Icon">Icon identifier or URL for the template.</param>
/// <param name="Iface">Network interface name used to retrieve the VM's IP address.</param>
/// <param name="Username">Default login username for the VM.</param>
/// <param name="Password">Default login password for the VM.</param>
public record TemplateRequest(
	bool Enabled,
	int Vmid,
	[Required] string Name,
	string Subtitle,
	string Description,
	string[] Software,
	string Icon,
	[Required] string Iface,
	string Username,
	string Password);
