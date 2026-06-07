using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.IntegrationTests.Infrastructure;

/// <summary>
/// Abstract base class for integration tests. Provides a shared
/// <see cref="QuicksandWebApplicationFactory"/> fixture, an HTTP client,
/// a scoped <see cref="QuicksandDbContext"/>, and helpers for seeding and
/// cleaning up test data.
/// </summary>
public abstract class IntegrationTestBase : IClassFixture<QuicksandWebApplicationFactory>, IAsyncLifetime
{
	private readonly IServiceScope _scope;

	protected QuicksandWebApplicationFactory Factory { get; }

	/// <summary>HTTP client pointed at the test server.</summary>
	protected HttpClient Client { get; }

	/// <summary>Scoped DbContext for direct DB access in tests.</summary>
	protected QuicksandDbContext DbContext { get; }

	protected IntegrationTestBase(QuicksandWebApplicationFactory factory)
	{
		Factory = factory;
		Client = factory.CreateAuthenticatedClient();
		_scope = factory.Services.CreateScope();
		DbContext = _scope.ServiceProvider.GetRequiredService<QuicksandDbContext>();
	}

	/// <summary>
	/// Resets the database between tests by deleting all rows in dependency order.
	/// Order: Tasks → Deployments → Templates → Events
	/// </summary>
	protected async Task ResetDatabaseAsync()
	{
		await DbContext.Tasks.ExecuteDeleteAsync();
		await DbContext.Deployments.ExecuteDeleteAsync();
		await DbContext.Templates.ExecuteDeleteAsync();
		await DbContext.Events.ExecuteDeleteAsync();
	}

	/// <summary>
	/// Inserts a <see cref="Template"/> directly into the database and returns it.
	/// </summary>
	protected async Task<Template> CreateTemplateAsync(
		string name = "Test Template",
		bool enabled = true,
		int vmid = 100,
		string subtitle = "A test template",
		string description = "Integration test template",
		string[] software = null!,
		string icon = "test-icon",
		string iface = "eth0",
		string username = "testuser",
		string password = "testpass")
	{
		var template = new Template
		{
			Id = Guid.NewGuid(),
			Enabled = enabled,
			Vmid = vmid,
			Name = name,
			Subtitle = subtitle,
			Description = description,
			Software = software ?? [],
			Icon = icon,
			Iface = iface,
			Username = username,
			Password = password,
			CreatedAt = DateTime.UtcNow,
			CreatedBy = Guid.Parse("00000000-0000-0000-0000-000000000001"),
		};

		DbContext.Templates.Add(template);
		await DbContext.SaveChangesAsync();

		// Detach so subsequent queries return fresh data.
		DbContext.Entry(template).State = EntityState.Detached;

		return template;
	}

	public virtual Task InitializeAsync() => ResetDatabaseAsync();

	public virtual Task DisposeAsync()
	{
		_scope.Dispose();
		Client.Dispose();
		return Task.CompletedTask;
	}
}
