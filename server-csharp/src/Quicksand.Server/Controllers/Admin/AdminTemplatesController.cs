using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers.Admin;

/// <summary>
/// Admin templates API. Returns full <see cref="TemplateAdminDto"/> responses that include
/// all fields (Vmid, Iface, Username, Password). Requires admin access.
/// See <see cref="TemplatesController"/> for the public endpoints that exclude credentials.
/// </summary>
[ApiController]
[Route("api/v1/admin/templates")]
public class AdminTemplatesController(
	QuicksandDbContext db,
	IEventService eventService) : ControllerBase
{
	// Stub user ID — the Go server has a TODO for auth throughout.
	// A real auth layer (JWT bearer, etc.) should replace this before production use.
	private static readonly Guid StubUserId = Guid.Parse("38de6de7-322c-4b44-8d00-56476b13c1fa");

	/// <summary>
	/// GET /api/v1/admin/templates
	/// Returns all templates as admin DTOs, including credentials.
	/// </summary>
	[HttpGet]
	public async Task<ActionResult<List<TemplateAdminDto>>> ListTemplates(CancellationToken ct)
	{
		var templates = await db.Templates.ToListAsync(ct);
		return Ok(templates.Select(t => t.ToAdminDto()).ToList());
	}

	/// <summary>
	/// GET /api/v1/admin/templates/{id}
	/// Returns a single template as an admin DTO. Returns 404 if not found.
	/// </summary>
	[HttpGet("{id:guid}")]
	public async Task<ActionResult<TemplateAdminDto>> GetTemplate(Guid id, CancellationToken ct)
	{
		Template? template = await db.Templates.FindAsync([id], ct);
		if (template is null)
			return Problem(
				detail: $"Template {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		return Ok(template.ToAdminDto());
	}

	/// <summary>
	/// PUT /api/v1/admin/templates
	/// Creates a new template record and returns the admin DTO.
	/// Logs a TemplateCreated event.
	/// </summary>
	[HttpPut]
	public async Task<ActionResult<TemplateAdminDto>> CreateTemplate(
		[FromBody] TemplateRequest request,
		CancellationToken ct)
	{
		var template = new Template
		{
			Id = Guid.NewGuid(),
			CreatedAt = DateTime.UtcNow,
			// Stub user ID — pending real auth implementation (see Go server TODO)
			CreatedBy = StubUserId,
		};

		template.ApplyRequest(request);

		db.Templates.Add(template);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.TemplateCreated,
			StubUserId,
			$"Template '{template.Name}' (VMID {template.Vmid}) created.");

		return Ok(template.ToAdminDto());
	}

	/// <summary>
	/// PUT /api/v1/admin/templates/{id}
	/// Updates an existing template and returns the updated admin DTO.
	/// Returns 404 if the template does not exist.
	/// Logs a TemplateModified event.
	/// </summary>
	[HttpPut("{id:guid}")]
	public async Task<ActionResult<TemplateAdminDto>> UpdateTemplate(
		Guid id,
		[FromBody] TemplateRequest request,
		CancellationToken ct)
	{
		Template? template = await db.Templates.FindAsync([id], ct);
		if (template is null)
			return Problem(
				detail: $"Template {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		template.ApplyRequest(request);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.TemplateModified,
			StubUserId,
			$"Template '{template.Name}' (VMID {template.Vmid}) updated.");

		return Ok(template.ToAdminDto());
	}

	/// <summary>
	/// DELETE /api/v1/admin/templates/{id}
	/// Deletes a template record. Returns 404 if the template does not exist.
	/// Logs a TemplateDeleted event.
	/// </summary>
	[HttpDelete("{id:guid}")]
	public async Task<IActionResult> DeleteTemplate(Guid id, CancellationToken ct)
	{
		Template? template = await db.Templates.FindAsync([id], ct);
		if (template is null)
			return Problem(
				detail: $"Template {id} not found.",
				statusCode: StatusCodes.Status404NotFound,
				title: "Not Found");

		db.Templates.Remove(template);
		await db.SaveChangesAsync(ct);

		eventService.LogEvent(
			EventType.TemplateDeleted,
			StubUserId,
			$"Template '{template.Name}' (ID {id}) deleted.");

		return Ok();
	}
}
