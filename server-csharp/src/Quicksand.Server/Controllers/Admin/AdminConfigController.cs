using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Configuration;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers.Admin;

/// <summary>
/// Admin configuration API. Provides endpoints to inspect the current runtime configuration
/// and to back up or restore the full application state (config + templates).
/// </summary>
[ApiController]
[Route("api/v1/admin/config")]
public class AdminConfigController(
    IConfigManager configManager,
    QuicksandDbContext db,
    ILogger<AdminConfigController> logger) : ControllerBase
{
    /// <summary>
    /// GET /api/v1/admin/config
    /// Returns the current runtime configuration as JSON.
    /// </summary>
    [HttpGet]
    public ActionResult<QuicksandConfig> GetConfig()
    {
        return Ok(configManager.Get());
    }

    /// <summary>
    /// POST /api/v1/admin/config/backup
    /// Creates a full backup of the current runtime configuration and all templates.
    /// Returns the backup as a JSON file download with a timestamped filename.
    /// </summary>
    [HttpPost("backup")]
    public async Task<ActionResult<BackupDto>> BackupConfiguration(CancellationToken ct)
    {
        var templates = await db.Templates.ToListAsync(ct);
        QuicksandConfig cfg = configManager.Get();

        var backup = new BackupDto(
            Timestamp: DateTime.UtcNow,
            Config: cfg,
            Templates: templates.Select(t => t.ToAdminDto()).ToList());

        // Return as a downloadable JSON file with a timestamped filename.
        long timestamp = DateTimeOffset.UtcNow.ToUnixTimeSeconds();
        Response.Headers.ContentDisposition = $"attachment; filename=quicksand_backup_{timestamp}.conf";

        return Ok(backup);
    }

    /// <summary>
    /// POST /api/v1/admin/config/restore
    /// Restores the application state from a <see cref="BackupDto"/> request body.
    /// <list type="bullet">
    ///   <item>If <c>Config</c> is present, replaces the current runtime configuration.</item>
    ///   <item>
    ///     If <c>Templates</c> is present, drops all existing deployments, templates, and events,
    ///     then re-inserts the templates from the backup. This is a destructive operation.
    ///   </item>
    /// </list>
    /// Returns 400 if the backup body is empty (no config and no templates).
    /// </summary>
    [HttpPost("restore")]
    public async Task<IActionResult> RestoreConfiguration(
        [FromBody] BackupDto backup,
        CancellationToken ct)
    {
        if (backup.Config is null && backup.Templates is null)
        {
            return Problem(
                detail: "Backup must contain at least one of: Config, Templates.",
                statusCode: StatusCodes.Status400BadRequest,
                title: "Bad Request");
        }

        if (backup.Config is not null)
        {
            configManager.Set(backup.Config);
            logger.LogInformation("Restored runtime configuration from backup.");
        }

        if (backup.Templates is not null)
        {
            // Drop all deployments first (FK constraint: deployments reference templates).
            await db.Deployments.ExecuteDeleteAsync(ct);
            logger.LogDebug("Deleted all deployments during restore.");

            // Drop all templates.
            await db.Templates.ExecuteDeleteAsync(ct);
            logger.LogDebug("Deleted all templates during restore.");

            // Drop all events.
            await db.Events.ExecuteDeleteAsync(ct);
            logger.LogDebug("Deleted all events during restore.");

            // Re-insert templates from the backup.
            foreach (TemplateAdminDto dto in backup.Templates)
            {
                db.Templates.Add(new Template
                {
                    Id = dto.Id,
                    Enabled = dto.Enabled,
                    Vmid = dto.Vmid,
                    Name = dto.Name,
                    Subtitle = dto.Subtitle,
                    Description = dto.Description,
                    Software = dto.Software,
                    Icon = dto.Icon,
                    Iface = dto.Iface,
                    Username = dto.Username,
                    Password = dto.Password,
                    CreatedAt = dto.CreatedAt,
                    CreatedBy = dto.CreatedBy,
                });
            }

            await db.SaveChangesAsync(ct);
            logger.LogInformation("Restored {Count} template(s) from backup.", backup.Templates.Count);
        }

        return Ok();
    }
}