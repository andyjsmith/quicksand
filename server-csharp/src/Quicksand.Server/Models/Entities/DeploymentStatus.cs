namespace Quicksand.Server.Models.Entities;

/// <summary>
/// Represents the lifecycle status of a VM deployment.
/// Stored as a PostgreSQL native enum type "deployment_status" via Npgsql enum mapping.
/// </summary>
public enum DeploymentStatus
{
	Unknown,
	Deploying,
	Running,
	Deleting,
	Starting,
	Failed,
	Stopping,
	Stopped,
	Suspending,
	Suspended
}
