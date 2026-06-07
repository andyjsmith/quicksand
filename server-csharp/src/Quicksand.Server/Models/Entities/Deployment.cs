namespace Quicksand.Server.Models.Entities;

/// <summary>
/// A cloned VM instance derived from a Template. Tracks the lifecycle of a user's VM.
/// </summary>
public class Deployment
{
	public Guid Id { get; set; }
	public Guid UserId { get; set; }
	public Guid TemplateId { get; set; }
	public string Name { get; set; } = string.Empty;
	public bool Successful { get; set; }
	public bool Completed { get; set; }

	/// <summary>
	/// Current lifecycle status. Stored as a PostgreSQL native enum "deployment_status".
	/// </summary>
	public DeploymentStatus Status { get; set; }

	public string Network { get; set; } = string.Empty;
	public DateTime CreatedAt { get; set; }

	// Navigation properties
	public Template Template { get; set; } = null!;
	public ICollection<DeploymentTask> Tasks { get; set; } = [];
}
