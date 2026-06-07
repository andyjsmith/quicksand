using System.Net;
using System.Net.Http.Json;
using System.Text.Json;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.IntegrationTests.Infrastructure;
using Quicksand.Server.Models.Dtos;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.IntegrationTests;

/// <summary>
/// Integration tests for the backup and restore admin API endpoints.
/// </summary>
public class BackupRestoreTests(QuicksandWebApplicationFactory factory) : IntegrationTestBase(factory)
{
	private static readonly JsonSerializerOptions JsonOptions = new()
	{
		PropertyNameCaseInsensitive = true,
	};

	[Fact]
	public async Task Backup_ReturnsAllTemplatesAndConfig()
	{
		// Arrange: seed 3 templates.
		Template t1 = await CreateTemplateAsync(name: "Template 1");
		Template t2 = await CreateTemplateAsync(name: "Template 2");
		Template t3 = await CreateTemplateAsync(name: "Template 3");

		// Act
		HttpResponseMessage response = await Client.PostAsync("/api/v1/admin/config/backup", null);

		// Assert
		Assert.Equal(HttpStatusCode.OK, response.StatusCode);

		string body = await response.Content.ReadAsStringAsync();
		var backup = JsonSerializer.Deserialize<BackupDto>(body, JsonOptions);

		Assert.NotNull(backup);
		Assert.NotNull(backup.Templates);
		Assert.Equal(3, backup.Templates.Count);
		Assert.Contains(backup.Templates, t => t.Id == t1.Id);
		Assert.Contains(backup.Templates, t => t.Id == t2.Id);
		Assert.Contains(backup.Templates, t => t.Id == t3.Id);
		Assert.NotNull(backup.Config);
	}

	[Fact]
	public async Task Restore_RecreatesTemplates()
	{
		// Arrange: seed 2 templates.
		Template t1 = await CreateTemplateAsync(name: "Restore Template 1");
		Template t2 = await CreateTemplateAsync(name: "Restore Template 2");

		// Get a backup via the backup endpoint.
		HttpResponseMessage backupResponse = await Client.PostAsync("/api/v1/admin/config/backup", null);
		Assert.Equal(HttpStatusCode.OK, backupResponse.StatusCode);

		string backupBody = await backupResponse.Content.ReadAsStringAsync();
		var backup = JsonSerializer.Deserialize<BackupDto>(backupBody, JsonOptions);
		Assert.NotNull(backup);

		// Delete all templates via the admin API.
		await Client.DeleteAsync($"/api/v1/admin/templates/{t1.Id}");
		await Client.DeleteAsync($"/api/v1/admin/templates/{t2.Id}");

		// Verify templates are gone.
		int countAfterDelete = await DbContext.Templates.CountAsync();
		Assert.Equal(0, countAfterDelete);

		// Act: restore from backup.
		HttpResponseMessage restoreResponse = await Client.PostAsJsonAsync("/api/v1/admin/config/restore", backup, JsonOptions);

		// Assert
		Assert.Equal(HttpStatusCode.OK, restoreResponse.StatusCode);

		var templatesAfterRestore = await DbContext.Templates.ToListAsync();
		Assert.Equal(2, templatesAfterRestore.Count);
		Assert.Contains(templatesAfterRestore, t => t.Id == t1.Id);
		Assert.Contains(templatesAfterRestore, t => t.Id == t2.Id);
	}

	[Fact]
	public async Task Restore_WithEmptyBody_Returns400()
	{
		// Arrange: a backup with null Config and null Templates.
		var emptyBackup = new
		{
			timestamp = DateTime.UtcNow,
			config = (object?)null,
			templates = (object?)null,
		};

		// Act
		HttpResponseMessage response = await Client.PostAsJsonAsync("/api/v1/admin/config/restore", emptyBackup);

		// Assert
		Assert.Equal(HttpStatusCode.BadRequest, response.StatusCode);
	}
}
