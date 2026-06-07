using Quicksand.Server.Configuration;

namespace Quicksand.Server.Models.Dtos;

/// <summary>
/// Backup/restore payload for the admin config endpoints.
/// Used by POST /api/v1/admin/config/backup (response) and
/// POST /api/v1/admin/config/restore (request body).
/// </summary>
/// <param name="Timestamp">When the backup was created.</param>
/// <param name="Config">
/// The runtime configuration snapshot. May be null when used as a restore request
/// if only templates need to be restored.
/// </param>
/// <param name="Templates">
/// All templates at the time of backup, including credentials (admin view).
/// May be null when used as a restore request if only config needs to be restored.
/// </param>
public record BackupDto(
	DateTime Timestamp,
	QuicksandConfig? Config,
	List<TemplateAdminDto>? Templates);
