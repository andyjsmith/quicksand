namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Audit event response DTO. Includes both the numeric type code and a human-readable name
/// so clients can display events without needing to maintain their own enum mapping.
/// </summary>
/// <param name="Id">Database-generated event identifier.</param>
/// <param name="Timestamp">When the event occurred.</param>
/// <param name="Type">Numeric event type code (e.g., 101 for DeploymentCreated).</param>
/// <param name="TypeString">Human-readable event type name (e.g., "DeploymentCreated").</param>
/// <param name="UserId">ID of the user who triggered the event.</param>
/// <param name="Message">Human-readable description of the event.</param>
/// <param name="Username">
/// Username of the triggering user, resolved via a LEFT JOIN on the users table.
/// Null when no matching user row exists (mirrors the Go API's nullable <c>username</c>).
/// </param>
public record EventDto(
	long Id,
	DateTime Timestamp,
	short Type,
	string TypeString,
	Guid UserId,
	string Message,
	string? Username);
