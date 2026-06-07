using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Deployments API. Allows users to list, inspect, and control their VM deployments.
/// Lifecycle actions (start, stop, restart, suspend, delete) call the Proxmox API and
/// create a <see cref="DeploymentTask"/> record that the <c>TaskSyncService</c> polls
/// to completion.
/// </summary>
[ApiController]
[Route("api/v1/deployments")]
public class DeploymentsController(
	QuicksandDbContext db,
	IProxmoxClient proxmoxClient,
	IEventService eventService) : ControllerBase
{
	// Stub user ID — the Go server has a TODO for auth throughout.
	// A real auth layer (JWT bearer, etc.) should replace this before production use.
	private static readonly Guid StubUserId = Guid.Parse("38de6de7-322c-4b44-8d00-56476b13c1fa");

	/// <summary>
	/// GET /api/v1/deployments
	/// Returns all deployments belonging to the current user.
	/// Includes the template navigation property so the template name is available.
	/// </summary>
	[HttpGet]
	public async Task<ActionResult<List<DeploymentDto>>> ListDeployments(CancellationToken ct)
	{
		var deployments = await db.Deployments
			.Where(d => d.UserId == StubUserId)
			.Include(d => d.Template)
			.ToListAsync(ct);

		return Ok(deployments.Select(d => d.ToDto()).ToList());
	}

	/// <summary>
	/// GET /api/v1/deployments/{id}
	/// Returns a single deployment by ID. Returns 404 if not found.
	/// </summary>
	[HttpGet("{id:guid}")]
	public async Task<ActionResult<DeploymentDto>> GetDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments
			.FirstOrDefaultAsync(d => d.Id == id && d.UserId == StubUserId, ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// DELETE /api/v1/deployments/{id}
	/// Stops the VM via Proxmox, creates a Destroy task at the Stop stage, marks the
	/// deployment as Deleting, and returns 200. The TaskSyncService drives the destroy
	/// flow: Stop → DeleteVm → remove the deployment record (which cascade-removes the task).
	/// Logs a DeploymentDeleted event.
	/// </summary>
	[HttpDelete("{id:guid}")]
	public async Task<ActionResult<DeploymentDto>> DeleteDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments.FindAsync([id], ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		// Stop the VM — the UPID is used to track the async Proxmox task
		string upid = await proxmoxClient.StopVmAsync(deployment.Id, ct);

		// Create a Destroy task at Stop stage; TaskSyncService handles the rest of the flow
		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Destroy,
			Stage = TaskStage.Stop,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		// Mark the deployment as Deleting so the UI reflects the in-progress destroy.
		// The deployment record is removed once the TaskSyncService completes the
		// Stop → DeleteVm flow (see TaskSyncService.HandleDestroyAsync).
		deployment.Status = DeploymentStatus.Deleting;
		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		// Log DeploymentDeleted event (fire-and-forget)
		eventService.LogEvent(
			EventType.DeploymentDeleted,
			StubUserId,
			$"Deployment '{deployment.Name}' ({deployment.Id}) deleted.");

		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// POST /api/v1/deployments/{id}/stop
	/// Stops the VM via Proxmox, creates a Stop task record, sets deployment status to Stopping,
	/// and returns 200. Logs a DeploymentStopped event.
	/// </summary>
	[HttpPost("{id:guid}/stop")]
	public async Task<ActionResult<DeploymentDto>> StopDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments.FindAsync([id], ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		string upid = await proxmoxClient.StopVmAsync(deployment.Id, ct);

		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Stop,
			Stage = TaskStage.None,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		deployment.Status = DeploymentStatus.Stopping;
		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.DeploymentStopped,
			StubUserId,
			$"Deployment '{deployment.Name}' ({deployment.Id}) stopped.");

		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// POST /api/v1/deployments/{id}/start
	/// Starts the VM via Proxmox, creates a Start task record, sets deployment status to Starting,
	/// and returns 200. Logs a DeploymentStarted event.
	/// </summary>
	[HttpPost("{id:guid}/start")]
	public async Task<ActionResult<DeploymentDto>> StartDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments.FindAsync([id], ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		string upid = await proxmoxClient.StartVmAsync(deployment.Id, ct);

		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Start,
			Stage = TaskStage.None,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		deployment.Status = DeploymentStatus.Starting;
		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.DeploymentStarted,
			StubUserId,
			$"Deployment '{deployment.Name}' ({deployment.Id}) started.");

		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// POST /api/v1/deployments/{id}/restart
	/// Restarts the VM via Proxmox, creates a Restart task record, and returns 200.
	/// Logs a DeploymentRestarted event.
	/// </summary>
	[HttpPost("{id:guid}/restart")]
	public async Task<ActionResult<DeploymentDto>> RestartDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments.FindAsync([id], ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		string upid = await proxmoxClient.RestartVmAsync(deployment.Id, ct);

		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Restart,
			Stage = TaskStage.None,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.DeploymentRestarted,
			StubUserId,
			$"Deployment '{deployment.Name}' ({deployment.Id}) restarted.");

		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// POST /api/v1/deployments/{id}/suspend
	/// Suspends the VM via Proxmox, creates a Suspend task record, sets deployment status to
	/// Suspending, and returns 200. Logs a DeploymentSuspended event.
	/// </summary>
	[HttpPost("{id:guid}/suspend")]
	public async Task<ActionResult<DeploymentDto>> SuspendDeployment(Guid id, CancellationToken ct)
	{
		Deployment? deployment = await db.Deployments.FindAsync([id], ct);
		if (deployment is null)
			return Problem(
				detail: $"Deployment {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		string upid = await proxmoxClient.SuspendVmAsync(deployment.Id, ct);

		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deployment.Id,
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Suspend,
			Stage = TaskStage.None,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		deployment.Status = DeploymentStatus.Suspending;
		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.DeploymentSuspended,
			StubUserId,
			$"Deployment '{deployment.Name}' ({deployment.Id}) suspended.");

		return Ok(deployment.ToDto());
	}
}
