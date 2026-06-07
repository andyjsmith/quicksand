namespace Quicksand.Server.Models.Entities;

/// <summary>
/// Represents the current stage within a multi-step deployment task.
/// Stored as text in the database (matching the Go server's string constants).
/// </summary>
public enum TaskStage
{
	None,
	Clone,
	Start,
	Stop,
	Destroy
}
