using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Primitives;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Public templates API. Returns sanitized DTOs that never expose credentials
/// (Vmid, Iface, Username, Password). See <see cref="Admin.AdminTemplatesController"/>
/// for the admin endpoints that include all fields.
/// </summary>
[ApiController]
[Route("api/v1/templates")]
public class TemplatesController(
	QuicksandDbContext db,
	IProxmoxClient proxmoxClient,
	IConfigManager configManager,
	IEventService eventService) : ControllerBase
{
	// Stub user ID — the Go server has a TODO for auth throughout.
	// A real auth layer (JWT bearer, etc.) should replace this before production use.
	private static readonly Guid StubUserId = Guid.Parse("38de6de7-322c-4b44-8d00-56476b13c1fa");

	/// <summary>
	/// GET /api/v1/templates
	/// Returns all templates as sanitized DTOs (no credentials).
	/// </summary>
	[HttpGet]
	public async Task<ActionResult<List<TemplateSummaryDto>>> ListTemplates(CancellationToken ct)
	{
		var templates = await db.Templates.ToListAsync(ct);
		return Ok(templates.Select(t => t.ToSanitizedDto()).ToList());
	}

	/// <summary>
	/// GET /api/v1/templates/{id}
	/// Returns a single template as a sanitized DTO. Returns 404 if not found.
	/// </summary>
	[HttpGet("{id:guid}")]
	public async Task<ActionResult<TemplateSummaryDto>> GetTemplate(Guid id, CancellationToken ct)
	{
		Template? template = await db.Templates.FindAsync([id], ct);
		if (template is null)
			return Problem(
				detail: $"Template {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		return Ok(template.ToSanitizedDto());
	}

	/// <summary>
	/// POST /api/v1/templates/{id}/deploy
	/// Clones the template VM via Proxmox, creates a Deployment + DeploymentTask record,
	/// logs a DeploymentCreated event, and returns the DeploymentDto.
	///
	/// Deploy flow:
	/// 1. Look up template by id — 404 if not found
	/// 2. Read network/name from the form body or query string; validate the network
	/// 3. Clone VM via ProxmoxClient.CloneVmAsync(template.Vmid, deploymentId)
	/// 4. Create Deployment record with status Deploying
	/// 5. Create DeploymentTask record with type Deploy, stage Clone, the UPID from clone
	/// 6. Save to DB
	/// 7. Log DeploymentCreated event via EventService
	/// 8. Return Ok(deployment.ToDto())
	///
	/// The client POSTs <c>application/x-www-form-urlencoded</c> (URLSearchParams), matching the
	/// Go server's <c>r.FormValue</c>. Binding a JSON body here would reject those requests with
	/// 415 Unsupported Media Type, so parameters are read from the form/query instead.
	/// </summary>
	[HttpPost("{id:guid}/deploy")]
	public async Task<ActionResult<DeploymentDto>> DeployTemplate(Guid id, CancellationToken ct)
	{
		// Step 1: Look up template
		Template? template = await db.Templates.FindAsync([id], ct);
		if (template is null)
			return Problem(
				detail: $"Template {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		// Step 2: Read parameters from the form body (preferred) or query string.
		IFormCollection? form = Request.HasFormContentType ? await Request.ReadFormAsync(ct) : null;
		string? networkInput = FormOrQuery(form, "network");
		string? nameInput = FormOrQuery(form, "name");

		// Resolve and validate the network (default to "internet" when omitted)
		string network = string.IsNullOrWhiteSpace(networkInput) ? "internet" : networkInput;
		if (!configManager.ValidateNetwork(network))
			return Problem(
				detail: $"Network '{network}' is not valid or not enabled.",
				statusCode: StatusCodes.Status400BadRequest,
				title: "Bad Request");

		// Step 3: Clone VM — deploymentId is used to derive the VM name via ProxmoxVmNaming.
		var deploymentId = Guid.NewGuid();
		(_, string upid) = await proxmoxClient.CloneVmAsync(template.Vmid, deploymentId, ct);

		// Step 4: Create Deployment record
		var deployment = new Deployment
		{
			Id = deploymentId,
			// Stub user ID — pending real auth implementation (see Go server TODO)
			UserId = StubUserId,
			TemplateId = template.Id,
			Name = string.IsNullOrWhiteSpace(nameInput) ? template.Name : nameInput,
			Successful = false,
			Completed = false,
			Status = DeploymentStatus.Deploying,
			Network = network,
			CreatedAt = DateTime.UtcNow,
		};

		// Step 5: Create DeploymentTask record
		var task = new DeploymentTask
		{
			Id = Guid.NewGuid(),
			DeploymentId = deploymentId,
			// Stub user ID — pending real auth implementation (see Go server TODO)
			UserId = StubUserId,
			Upid = upid,
			Type = TaskType.Deploy,
			Stage = TaskStage.Clone,
			Progress = -1,
			StartTime = DateTime.UtcNow,
		};

		// Step 6: Save to DB
		db.Deployments.Add(deployment);
		db.Tasks.Add(task);
		await db.SaveChangesAsync(ct);

		// Step 7: Log DeploymentCreated event (fire-and-forget)
		eventService.LogEvent(
			EventType.DeploymentCreated,
			StubUserId,
			$"Deployment '{deployment.Name}' created from template '{template.Name}'.");

		// Step 8: Return deployment DTO
		return Ok(deployment.ToDto());
	}

	/// <summary>
	/// Reads a value from the form body (when present) falling back to the query string,
	/// mirroring Go's <c>r.FormValue</c> semantics. Returns null when absent or empty.
	/// </summary>
	private string? FormOrQuery(IFormCollection? form, string key)
	{
		if (form is not null && form.TryGetValue(key, out StringValues formValue) && !string.IsNullOrEmpty(formValue))
			return formValue.ToString();
		if (Request.Query.TryGetValue(key, out StringValues queryValue) && !string.IsNullOrEmpty(queryValue))
			return queryValue.ToString();
		return null;
	}
}
