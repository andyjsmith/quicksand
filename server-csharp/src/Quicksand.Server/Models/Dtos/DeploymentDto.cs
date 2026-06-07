using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Deployment response DTO. The <see cref="Status"/> field is serialized as a lowercase
/// snake_case string (e.g., "running", "deploying") via the global JsonStringEnumConverter,
/// matching the Go API and the client's <c>DeploymentStatus</c> enum.
/// </summary>
/// <param name="Id">Unique deployment identifier.</param>
/// <param name="UserId">ID of the user who owns this deployment.</param>
/// <param name="TemplateId">ID of the template this deployment was cloned from.</param>
/// <param name="Name">Display name of the deployment.</param>
/// <param name="Successful">Whether the deployment completed successfully.</param>
/// <param name="Completed">Whether the deployment lifecycle has finished.</param>
/// <param name="Status">Current lifecycle status as a human-readable string.</param>
/// <param name="Network">Network identifier the deployment is attached to.</param>
/// <param name="CreatedAt">Timestamp when the deployment was created.</param>
/// <param name="TemplateName">Display name of the source template, if available.</param>
/// <param name="TemplateIcon">Icon identifier of the source template, if available.</param>
public record DeploymentDto(
	Guid Id,
	Guid UserId,
	Guid TemplateId,
	string Name,
	bool Successful,
	bool Completed,
	DeploymentStatus Status,
	string Network,
	DateTime CreatedAt,
	string? TemplateName,
	string? TemplateIcon);
