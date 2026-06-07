using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Services;

/// <summary>
/// Fire-and-forget audit event logging service.
/// Callers invoke <see cref="LogEvent"/> and return immediately — the event is persisted
/// asynchronously on a background thread. Exceptions are swallowed and logged internally.
/// </summary>
public interface IEventService
{
	/// <summary>
	/// Logs an audit event asynchronously without blocking the caller.
	/// </summary>
	/// <param name="eventType">The type of event (e.g., DeploymentCreated, FileDownloaded).</param>
	/// <param name="userId">The ID of the user who triggered the event.</param>
	/// <param name="message">A human-readable description of the event.</param>
	void LogEvent(EventType eventType, Guid userId, string message);
}
