namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Public-facing template response DTO. Excludes sensitive fields (Vmid, Iface, Username, Password)
/// that are only available to administrators via <see cref="TemplateAdminDto"/>.
/// </summary>
/// <param name="Id">Unique template identifier.</param>
/// <param name="Enabled">Whether the template is available for deployment.</param>
/// <param name="Name">Display name of the template.</param>
/// <param name="Subtitle">Short subtitle shown in the UI.</param>
/// <param name="Description">Full description of the template.</param>
/// <param name="Software">List of software tags associated with the template.</param>
/// <param name="Icon">Icon identifier or URL for the template.</param>
/// <param name="CreatedAt">Timestamp when the template was created.</param>
/// <param name="CreatedBy">User ID of the creator.</param>
public record TemplateSummaryDto(
	Guid Id,
	bool Enabled,
	string Name,
	string Subtitle,
	string Description,
	string[] Software,
	string Icon,
	DateTime CreatedAt,
	Guid CreatedBy);
