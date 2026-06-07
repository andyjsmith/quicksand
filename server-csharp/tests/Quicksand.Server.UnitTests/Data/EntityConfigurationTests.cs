using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.UnitTests.Data;

/// <summary>
/// Unit tests for EF Core entity configurations.
/// Uses the InMemory provider to verify model metadata and basic persistence behavior.
/// Note: PostgreSQL-specific column type annotations are verified by reading EF Core
/// model annotations directly, since GetColumnType() requires a relational provider.
/// Full round-trip tests against a real PostgreSQL instance are in the integration tests.
/// </summary>
public class EntityConfigurationTests
{
	private static QuicksandDbContext CreateInMemoryContext()
	{
		var options = new DbContextOptionsBuilder<QuicksandDbContext>()
			.UseInMemoryDatabase(databaseName: Guid.NewGuid().ToString())
			.Options;
		return new QuicksandDbContext(options);
	}

	// -------------------------------------------------------------------------
	// Model metadata tests — verify EF Core configuration without a real DB
	// -------------------------------------------------------------------------

	[Fact]
	public void Template_Software_IsConfiguredAsTextArray()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Template))!;
		IProperty softwareProp = entityType.FindProperty(nameof(Template.Software))!;

		// GetColumnType() requires a relational provider; read the annotation directly
		// so this test works with the InMemory provider.
		var columnType = softwareProp.FindAnnotation("Relational:ColumnType")?.Value as string;
		Assert.Equal("text[]", columnType);
	}

	[Fact]
	public void Template_MapsToCorrectTableName()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Template))!;
		Assert.Equal("templates", entityType.GetTableName());
	}

	[Fact]
	public void Deployment_MapsToCorrectTableName()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Deployment))!;
		Assert.Equal("deployments", entityType.GetTableName());
	}

	[Fact]
	public void DeploymentTask_MapsToCorrectTableName()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(DeploymentTask))!;
		Assert.Equal("tasks", entityType.GetTableName());
	}

	[Fact]
	public void Event_MapsToCorrectTableName()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Event))!;
		Assert.Equal("events", entityType.GetTableName());
	}

	[Fact]
	public void User_MapsToCorrectTableName()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(User))!;
		Assert.Equal("users", entityType.GetTableName());
	}

	[Fact]
	public void Deployment_Status_IsConfiguredAsDeploymentStatusColumnType()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Deployment))!;
		IProperty statusProp = entityType.FindProperty(nameof(Deployment.Status))!;

		// Read the annotation directly — GetColumnType() requires a relational provider.
		var columnType = statusProp.FindAnnotation("Relational:ColumnType")?.Value as string;
		Assert.Equal("deployment_status", columnType);
	}

	[Fact]
	public void Deployment_HasForeignKeyToTemplate_WithRestrictDeleteBehavior()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Deployment))!;
		IForeignKey fk = entityType.GetForeignKeys()
			.Single(fk => fk.PrincipalEntityType.ClrType == typeof(Template));

		Assert.Equal(DeleteBehavior.Restrict, fk.DeleteBehavior);
	}

	[Fact]
	public void DeploymentTask_Upid_HasUniqueIndex()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(DeploymentTask))!;
		IIndex? upidIndex = entityType.GetIndexes()
			.SingleOrDefault(i => i.Properties.Any(p => p.Name == nameof(DeploymentTask.Upid)));

		Assert.NotNull(upidIndex);
		Assert.True(upidIndex.IsUnique);
	}

	[Fact]
	public void Event_Id_UsesIdentityAlwaysColumn()
	{
		using QuicksandDbContext ctx = CreateInMemoryContext();
		IEntityType entityType = ctx.Model.FindEntityType(typeof(Event))!;
		IProperty idProp = entityType.FindProperty(nameof(Event.Id))!;

		object? strategy = idProp.FindAnnotation("Npgsql:ValueGenerationStrategy")?.Value;
		Assert.Equal(
			Npgsql.EntityFrameworkCore.PostgreSQL.Metadata.NpgsqlValueGenerationStrategy.IdentityAlwaysColumn,
			strategy);
	}

	// -------------------------------------------------------------------------
	// InMemory persistence tests — verify basic CRUD behavior
	// -------------------------------------------------------------------------

	[Fact]
	public async Task Template_CanBePersistedAndRetrieved_WithSoftwareArray()
	{
		await using QuicksandDbContext ctx = CreateInMemoryContext();

		var template = new Template
		{
			Id = Guid.NewGuid(),
			Enabled = true,
			Vmid = 100,
			Name = "Test Template",
			Subtitle = "A test",
			Description = "Description",
			Software = ["vim", "git", "curl"],
			Icon = "icon.png",
			Iface = "eth0",
			Username = "admin",
			Password = "secret",
			CreatedAt = DateTime.UtcNow,
			CreatedBy = Guid.NewGuid()
		};

		ctx.Templates.Add(template);
		await ctx.SaveChangesAsync();
		ctx.ChangeTracker.Clear();

		Template? retrieved = await ctx.Templates.FindAsync(template.Id);
		Assert.NotNull(retrieved);
		Assert.Equal(["vim", "git", "curl"], retrieved.Software);
	}

	[Fact]
	public async Task Template_EmptySoftwareArray_RoundTrips()
	{
		await using QuicksandDbContext ctx = CreateInMemoryContext();

		var template = new Template
		{
			Id = Guid.NewGuid(),
			Enabled = false,
			Vmid = 200,
			Name = "Empty Software",
			Subtitle = "",
			Description = "",
			Software = [],
			Icon = "",
			Iface = "eth0",
			Username = "",
			Password = "",
			CreatedAt = DateTime.UtcNow,
			CreatedBy = Guid.NewGuid()
		};

		ctx.Templates.Add(template);
		await ctx.SaveChangesAsync();
		ctx.ChangeTracker.Clear();

		Template? retrieved = await ctx.Templates.FindAsync(template.Id);
		Assert.NotNull(retrieved);
		Assert.Empty(retrieved.Software);
	}

	// -------------------------------------------------------------------------
	// Property 7: Software string array round-trips for a range of inputs.
	// Verifies that Template.Software is preserved exactly through the store
	// for varied array shapes (empty, single, multi-element, duplicates, unicode).
	// -------------------------------------------------------------------------

	public static IEnumerable<object[]> SoftwareArrayCases() =>
	[
		[Array.Empty<string>()],
		[new[] { "vim" }],
		[new[] { "vim", "git", "curl" }],
		[new[] { "a", "b", "c", "d", "e", "f", "g", "h", "i", "j" }],
		[new[] { "duplicate", "duplicate" }],
		[new[] { "", "non-empty", "" }],
		[new[] { "spaces in name", "another one" }],
		[new[] { "unicode-αβγ", "emoji-🚀" }],
	];

	[Theory]
	[MemberData(nameof(SoftwareArrayCases))]
	public async Task Template_Software_RoundTrips_ForVariedArrayInputs(string[] softwareInput)
	{
		await using QuicksandDbContext ctx = CreateInMemoryContext();

		var template = new Template
		{
			Id = Guid.NewGuid(),
			Enabled = true,
			Vmid = 1,
			Name = "Round-trip test",
			Subtitle = "",
			Description = "",
			Software = softwareInput,
			Icon = "",
			Iface = "eth0",
			Username = "",
			Password = "",
			CreatedAt = DateTime.UtcNow,
			CreatedBy = Guid.NewGuid()
		};

		ctx.Templates.Add(template);
		await ctx.SaveChangesAsync();
		ctx.ChangeTracker.Clear();

		Template? retrieved = await ctx.Templates.FindAsync(template.Id);
		Assert.NotNull(retrieved);
		Assert.Equal(softwareInput, retrieved.Software);
	}
}
