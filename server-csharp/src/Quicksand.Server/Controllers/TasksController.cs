using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Tasks API. Returns in-progress deployment task records so clients can monitor
/// the status of ongoing Proxmox operations (deploy, destroy, start, stop, etc.).
/// </summary>
[ApiController]
[Route("api/v1/tasks")]
public class TasksController(QuicksandDbContext db) : ControllerBase
{
	/// <summary>
	/// GET /api/v1/tasks
	/// Returns all <see cref="DeploymentTask"/> records.
	/// When <paramref name="userId"/> is provided, only tasks belonging to that user are returned.
	/// Returns an empty array (not null) when no tasks exist.
	/// </summary>
	/// <param name="userId">
	/// Optional user UUID filter. When supplied, only tasks with a matching
	/// <see cref="DeploymentTask.UserId"/> are returned.
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	[HttpGet]
	public async Task<ActionResult<List<DeploymentTask>>> GetTasks(
		[FromQuery] Guid? userId,
		CancellationToken ct)
	{
		IQueryable<DeploymentTask> query = db.Tasks;

		if (userId.HasValue)
			query = query.Where(t => t.UserId == userId.Value);

		var tasks = await query.ToListAsync(ct);
		return Ok(tasks);
	}
}
