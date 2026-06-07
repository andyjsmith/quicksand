namespace Quicksand.Server.Models.Entities;

/// <summary>
/// Tracks an in-progress Proxmox async operation (identified by a UPID) for a deployment.
/// </summary>
public class DeploymentTask
{
	public Guid Id { get; set; }
	public Guid DeploymentId { get; set; }
	public Guid UserId { get; set; }

	/// <summary>
	/// Proxmox Universal Process ID — a colon-delimited string identifying the async Proxmox task.
	/// Must be unique across all tasks.
	/// </summary>
	public string Upid { get; set; } = string.Empty;

	/// <summary>
	/// The type of operation being performed (e.g., Deploy, Destroy, Start).
	/// Stored as text in the database.
	/// </summary>
	public TaskType Type { get; set; }

	/// <summary>
	/// The current stage within a multistep operation (e.g., Clone, Start).
	/// Stored as text in the database.
	/// </summary>
	public TaskStage Stage { get; set; }

	/// <summary>
	/// Task progress percentage. Defaults to -1 (indeterminate).
	/// </summary>
	public int Progress { get; set; } = -1;

	public DateTime StartTime { get; set; }

	// Navigation properties
	public Deployment Deployment { get; set; } = null!;
}
