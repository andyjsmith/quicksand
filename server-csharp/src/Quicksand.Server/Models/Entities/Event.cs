namespace Quicksand.Server.Models.Entities;

/// <summary>
/// An audit log entry recording a user action. The Id is a database-generated identity column.
/// </summary>
public class Event
{
	public long Id { get; set; }
	public DateTime Timestamp { get; set; }

	/// <summary>
	/// Numeric event type code (e.g., 100 = DeploymentConnected, 200 = TemplateCreated).
	/// Stored as int2 (short) in the database.
	/// </summary>
	public EventType Type { get; set; }

	public Guid UserId { get; set; }
	public string Message { get; set; } = string.Empty;
}
