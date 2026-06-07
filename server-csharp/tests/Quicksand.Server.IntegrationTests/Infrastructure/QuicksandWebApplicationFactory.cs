using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.Mvc.Testing;
using Microsoft.AspNetCore.TestHost;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.DependencyInjection.Extensions;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Options;
using Moq;
using Npgsql.NameTranslation;
using Quicksand.Server.BackgroundServices;
using Quicksand.Server.Configuration;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Models.Proxmox;
using Quicksand.Server.Services;
using Testcontainers.PostgreSql;

namespace Quicksand.Server.IntegrationTests.Infrastructure;

/// <summary>
/// WebApplicationFactory fixture for integration tests.
/// Spins up a real PostgreSQL container via Testcontainers and replaces
/// external service dependencies (IProxmoxClient, IConfigManager) with mocks.
/// </summary>
public class QuicksandWebApplicationFactory : WebApplicationFactory<Program>, IAsyncLifetime
{
	private readonly PostgreSqlContainer _postgresContainer = new PostgreSqlBuilder()
		.WithDatabase("quicksand_test")
		.WithUsername("test")
		.WithPassword("test")
		.Build();

	/// <summary>Mock for IProxmoxClient — exposed so tests can set up specific behaviours.</summary>
	public Mock<IProxmoxClient> MockProxmoxClient { get; } = new Mock<IProxmoxClient>();

	/// <summary>Mock for IConfigManager — exposed so tests can set up specific behaviours.</summary>
	public Mock<IConfigManager> MockConfigManager { get; } = new Mock<IConfigManager>();

	public async Task InitializeAsync()
	{
		// Start the PostgreSQL container before the app is built.
		await _postgresContainer.StartAsync();

		// Set up default mock behaviours for IProxmoxClient.
		MockProxmoxClient
			.Setup(p => p.CloneVmAsync(It.IsAny<int>(), It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync((999, "fake-upid"));

		MockProxmoxClient
			.Setup(p => p.StartVmAsync(It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync("start-upid");

		MockProxmoxClient
			.Setup(p => p.StopVmAsync(It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync("stop-upid");

		MockProxmoxClient
			.Setup(p => p.RestartVmAsync(It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync("restart-upid");

		MockProxmoxClient
			.Setup(p => p.SuspendVmAsync(It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync("suspend-upid");

		MockProxmoxClient
			.Setup(p => p.DeleteVmAsync(It.IsAny<Guid>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync("delete-upid");

		MockProxmoxClient
			.Setup(p => p.GetNextVmIdAsync(It.IsAny<CancellationToken>()))
			.ReturnsAsync(100);

		MockProxmoxClient
			.Setup(p => p.GetTaskStatusAsync(It.IsAny<string>(), It.IsAny<CancellationToken>()))
			.ReturnsAsync(new ProxmoxTaskStatus("fake-upid", IsCompleted: true, IsRunning: false, IsSuccessful: true, IsFailed: false));

		MockProxmoxClient
			.Setup(p => p.UpdateVmConfigAsync(It.IsAny<Guid>(), It.IsAny<string>(), It.IsAny<string>(), It.IsAny<CancellationToken>()))
			.Returns(Task.CompletedTask);

		// Set up default mock behaviours for IConfigManager.
		MockConfigManager
			.Setup(c => c.Get())
			.Returns(new QuicksandConfig());

		MockConfigManager
			.Setup(c => c.GetCustomNetwork(It.IsAny<string>()))
			.Returns((CustomNetwork?)null);

		MockConfigManager
			.Setup(c => c.ValidateNetwork(It.IsAny<string>()))
			.Returns(true);

		MockConfigManager
			.Setup(c => c.LoadAsync(It.IsAny<string>(), It.IsAny<CancellationToken>()))
			.Returns(Task.CompletedTask);

		MockConfigManager
			.Setup(c => c.SaveAsync(It.IsAny<string>(), It.IsAny<CancellationToken>()))
			.Returns(Task.CompletedTask);
	}

	protected override void ConfigureWebHost(IWebHostBuilder builder)
	{
		builder.ConfigureTestServices(services =>
		{
			// Replace AppSettings with test values using the container's connection string.
			services.RemoveAll<IOptions<AppSettings>>();
			services.RemoveAll<IConfigureOptions<AppSettings>>();
			services.RemoveAll<IPostConfigureOptions<AppSettings>>();
			services.Configure<AppSettings>(opts =>
			{
				opts.PostgresUri = _postgresContainer.GetConnectionString();
				opts.Environment = "test";
				opts.ProxmoxApi = "https://proxmox.test:8006";
				opts.ProxmoxNode = "pve";
				opts.ProxmoxTokenId = "test@pam!test";
				opts.ProxmoxSecret = "00000000-0000-0000-0000-000000000000";
				opts.GuacdAddr = "localhost:4822";
				opts.IgnoreProxmoxTls = true;
			});

			// Replace the DbContext registration to use the test container connection string.
			services.RemoveAll<DbContextOptions<QuicksandDbContext>>();
			services.RemoveAll<QuicksandDbContext>();
			services.AddDbContext<QuicksandDbContext>(options =>
			{
				options.UseNpgsql(_postgresContainer.GetConnectionString(), npgsqlOptions =>
				{
					npgsqlOptions.MapEnum<DeploymentStatus>("deployment_status", nameTranslator: new NpgsqlSnakeCaseNameTranslator());
				});
			});

			// Replace IProxmoxClient with the mock singleton.
			services.RemoveAll<IProxmoxClient>();
			services.AddSingleton(MockProxmoxClient.Object);

			// Replace IConfigManager with the mock singleton.
			services.RemoveAll<IConfigManager>();
			services.AddSingleton(MockConfigManager.Object);

			// Remove TaskSyncService from hosted services to prevent background polling during tests.
			services.RemoveAll<IHostedService>();
		});
	}

	/// <summary>
	/// Creates an HttpClient pre-configured for the test server.
	/// No auth headers are added since the server uses a stub user ID.
	/// </summary>
	public HttpClient CreateAuthenticatedClient()
	{
		return CreateClient(new WebApplicationFactoryClientOptions
		{
			AllowAutoRedirect = false,
		});
	}

	public new async Task DisposeAsync()
	{
		await base.DisposeAsync();
		await _postgresContainer.StopAsync();
		await _postgresContainer.DisposeAsync();
	}
}
