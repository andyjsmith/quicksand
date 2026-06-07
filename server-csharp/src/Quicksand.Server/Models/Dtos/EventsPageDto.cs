namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Paginated event log response (GET /api/v1/admin/events).
/// </summary>
/// <param name="Events">The page of event records.</param>
/// <param name="Total">Total number of events in the database (for pagination UI).</param>
/// <param name="Offset">The offset used to retrieve this page.</param>
public record EventsPageDto(List<EventDto> Events, long Total, int Offset);
