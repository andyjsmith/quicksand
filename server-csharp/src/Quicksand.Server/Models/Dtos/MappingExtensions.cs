using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Extension methods for mapping EF Core entity classes to API response DTOs.
/// Controllers should always use these methods rather than serializing entities directly,
/// to ensure the API contract is stable and sensitive fields are never accidentally exposed.
/// </summary>
public static class MappingExtensions
{
	extension(Template template)
	{
		/// <summary>
		/// Maps a <see cref="Template"/> to a public-facing <see cref="TemplateSummaryDto"/>,
		/// excluding sensitive fields (Vmid, Iface, Username, Password).
		/// </summary>
		public TemplateSummaryDto ToSanitizedDto() =>
			new(
				template.Id,
				template.Enabled,
				template.Name,
				template.Subtitle,
				template.Description,
				template.Software,
				template.Icon,
				template.CreatedAt,
				template.CreatedBy);

		/// <summary>
		/// Maps a <see cref="Template"/> to an admin <see cref="TemplateAdminDto"/>,
		/// including all fields (Vmid, Iface, Username, Password).
		/// Only use this in admin-only endpoints.
		/// </summary>
		public TemplateAdminDto ToAdminDto() =>
			new(
				template.Id,
				template.Enabled,
				template.Vmid,
				template.Name,
				template.Subtitle,
				template.Description,
				template.Software,
				template.Icon,
				template.Iface,
				template.Username,
				template.Password,
				template.CreatedAt,
				template.CreatedBy);

		/// <summary>
		/// Applies a <see cref="TemplateRequest"/> to an existing <see cref="Template"/> entity,
		/// updating all mutable fields in place. Used for both create and update operations.
		/// </summary>
		public void ApplyRequest(TemplateRequest request)
		{
			template.Enabled = request.Enabled;
			template.Vmid = request.Vmid;
			template.Name = request.Name;
			template.Subtitle = request.Subtitle;
			template.Description = request.Description;
			template.Software = request.Software;
			template.Icon = request.Icon;
			template.Iface = request.Iface;
			template.Username = request.Username;
			template.Password = request.Password;
		}
	}

	/// <summary>
	/// Maps a <see cref="Deployment"/> to a <see cref="DeploymentDto"/>.
	/// The <see cref="DeploymentStatus"/> enum is serialized as its string name
	/// (e.g., "Running") rather than the raw integer value.
	/// </summary>
	public static DeploymentDto ToDto(this Deployment deployment) =>
		new(
			deployment.Id,
			deployment.UserId,
			deployment.TemplateId,
			deployment.Name,
			deployment.Successful,
			deployment.Completed,
			deployment.Status,
			deployment.Network,
			deployment.CreatedAt,
			deployment.Template.Name,
			deployment.Template?.Icon);

	/// <summary>
	/// Maps an <see cref="Event"/> to an <see cref="EventDto"/>.
	/// Includes both the numeric type code and the human-readable enum name.
	/// </summary>
	/// <param name="evt"></param>
	/// <param name="username">
	/// The triggering user's username, resolved by the caller via a join on the users table.
	/// Null when no matching user exists.
	/// </param>
	public static EventDto ToDto(this Event evt, string? username = null) =>
		new(
			evt.Id,
			evt.Timestamp,
			(short)evt.Type,
			evt.Type.ToString(),
			evt.UserId,
			evt.Message,
			username);
}
