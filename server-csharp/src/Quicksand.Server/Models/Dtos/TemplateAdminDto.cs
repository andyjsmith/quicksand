namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Admin-only template response DTO. Includes all fields, including sensitive credentials
/// (Vmid, Iface, Username, Password) that are hidden from the public <see cref="TemplateSummaryDto"/>.
/// </summary>
/// <param name="Id">Unique template identifier.</param>
/// <param name="Enabled">Whether the template is available for deployment.</param>
/// <param name="Vmid">Proxmox VM ID of the template.</param>
/// <param name="Name">Display name of the template.</param>
/// <param name="Subtitle">Short subtitle shown in the UI.</param>
/// <param name="Description">Full description of the template.</param>
/// <param name="Software">List of software tags associated with the template.</param>
/// <param name="Icon">Icon identifier or URL for the template.</param>
/// <param name="Iface">Network interface name used to retrieve the VM's IP address.</param>
/// <param name="Username">Default login username for the VM.</param>
/// <param name="Password">Default login password for the VM.</param>
/// <param name="CreatedAt">Timestamp when the template was created.</param>
/// <param name="CreatedBy">User ID of the creator.</param>
public record TemplateAdminDto(
	Guid Id,
	bool Enabled,
	int Vmid,
	string Name,
	string Subtitle,
	string Description,
	string[] Software,
	string Icon,
	string Iface,
	string Username,
	string Password,
	DateTime CreatedAt,
	Guid CreatedBy);
