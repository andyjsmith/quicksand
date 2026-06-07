using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Dtos;

namespace Quicksand.Server.Controllers.Admin;

/// <summary>
/// Admin events API. Returns a paginated audit log of all user actions.
/// </summary>
[ApiController]
[Route("api/v1/admin/events")]
public class AdminEventsController(QuicksandDbContext db) : ControllerBase
{
	/// <summary>Maximum number of events that can be returned in a single request.</summary>
	private const int MaxLimit = 1000;

	/// <summary>
	/// GET /api/v1/admin/events
	/// Returns a paginated <see cref="EventsPageDto"/> containing audit event records.
	/// Supports optional query parameters for pagination and time-range filtering:
	/// <list type="bullet">
	///   <item><c>limit</c> — max records to return (default 1000, capped at 1000)</item>
	///   <item><c>offset</c> — number of records to skip (default 0)</item>
	///   <item><c>after</c> — Unix timestamp (seconds); only return events after this time</item>
	///   <item><c>before</c> — Unix timestamp (seconds); only return events before this time</item>
	/// </list>
	/// </summary>
	[HttpGet]
	public async Task<ActionResult<EventsPageDto>> GetEvents(
		[FromQuery] int limit = MaxLimit,
		[FromQuery] int offset = 0,
		[FromQuery] long? after = null,
		[FromQuery] long? before = null,
		CancellationToken ct = default)
	{
		// Clamp limit to the maximum allowed value.
		if (limit > MaxLimit) limit = MaxLimit;
		if (limit < 1) limit = 1;
		if (offset < 0) offset = 0;

		// Convert Unix timestamps to UTC DateTimes for EF Core filtering.
		// Default to the full representable range when not specified.
		DateTime afterDt = after.HasValue
			? DateTimeOffset.FromUnixTimeSeconds(after.Value).UtcDateTime
			: DateTime.MinValue;

		DateTime beforeDt = before.HasValue
			? DateTimeOffset.FromUnixTimeSeconds(before.Value).UtcDateTime
			: DateTime.MaxValue;

		// Build the base query with time-range filter applied.
		var baseQuery = db.Events
			.Where(e => e.Timestamp > afterDt && e.Timestamp < beforeDt)
			.OrderByDescending(e => e.Id);

		// Count total matching events for pagination metadata.
		long total = await baseQuery.LongCountAsync(ct);

		// Fetch the requested page, LEFT JOINing the users table to resolve each event's
		// username (mirrors the Go QueryEvents LEFT JOIN). Username is null when the event's
		// user_id has no matching users row.
		var rows = await baseQuery
			.Skip(offset)
			.Take(limit)
			.Select(e => new
			{
				Event = e,
				Username = db.Users
					.Where(u => u.Id == e.UserId)
					.Select(u => u.Username)
					.FirstOrDefault(),
			})
			.ToListAsync(ct);

		var dtos = rows.Select(r => r.Event.ToDto(r.Username)).ToList();

		return Ok(new EventsPageDto(dtos, total, offset));
	}
}
