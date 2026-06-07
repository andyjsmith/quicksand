using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Services;

/// <summary>
/// Fire-and-forget audit event logging service.
///
/// Registered as a singleton. Because <see cref="QuicksandDbContext"/> has scoped lifetime,
/// this service uses <see cref="IServiceScopeFactory"/> to create a short-lived scope for
/// each log call, resolves a fresh <see cref="QuicksandDbContext"/> within that scope,
/// inserts the event record, and disposes the scope — all on a background thread.
///
/// The caller is never blocked and exceptions are never propagated back to the caller.
/// </summary>
public sealed class EventService(
	IServiceScopeFactory scopeFactory,
	ILogger<EventService> logger) : IEventService
{
	/// <inheritdoc />
	public void LogEvent(EventType eventType, Guid userId, string message)
	{
		// Fire and forget — do not await. The Task is intentionally discarded.
		// Exceptions are caught inside the async lambda so they cannot surface as
		// unobserved task exceptions.
		_ = Task.Run(async () =>
		{
			try
			{
				await using AsyncServiceScope scope = scopeFactory.CreateAsyncScope();
				var db = scope.ServiceProvider.GetRequiredService<QuicksandDbContext>();

				db.Events.Add(new Event
				{
					Timestamp = DateTime.UtcNow,
					Type = eventType,
					UserId = userId,
					Message = message,
				});

				await db.SaveChangesAsync();
			}
			catch (Exception ex)
			{
				// Log the error but never rethrow — event logging must not affect the caller.
				logger.LogError(ex,
					"Failed to log event {EventType} for user {UserId}: {Message}",
					eventType, userId, message);
			}
		});
	}
}
