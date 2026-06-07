namespace Quicksand.Server.Models.Entities;

/// <summary>
/// Audit event type codes. Stored as int2 (short) in the database.
/// Numeric values match the Go server's event type constants.
/// </summary>
public enum EventType : short
{
	Unknown = 0,
	DeploymentConnected = 100,
	DeploymentCreated = 101,
	DeploymentDeleted = 102,
	DeploymentStarted = 103,
	DeploymentStopped = 104,
	DeploymentRestarted = 105,
	DeploymentSuspended = 106,
	DeploymentResumed = 107,
	TemplateCreated = 200,
	TemplateDeleted = 201,
	TemplateModified = 202,
	FileUploaded = 300,
	FileDownloaded = 301,
}
