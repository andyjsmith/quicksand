namespace Quicksand.Server.Models.Entities;

/// <summary>
/// Represents the type of a deployment task operation.
/// Stored as text in the database (matching the Go server's string constants).
/// </summary>
public enum TaskType
{
	Unknown,
	Deploy,
	Destroy,
	Start,
	Stop,
	Suspend,
	Restart
}
