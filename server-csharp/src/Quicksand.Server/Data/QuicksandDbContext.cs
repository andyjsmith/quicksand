using Microsoft.EntityFrameworkCore;
using Npgsql.NameTranslation;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data;

/// <summary>
/// EF Core database context for the Quicksand application.
/// Replaces the sqlc-generated Go queries and pgxpool connection pool.
/// Uses Npgsql.EntityFrameworkCore.PostgreSQL provider.
/// </summary>
public class QuicksandDbContext(DbContextOptions<QuicksandDbContext> options) : DbContext(options)
{
	/// <summary>
	/// Shared snake_case name translator for the PostgreSQL enum mapping. This MUST be a single
	/// reused instance: it forms part of EF Core's internal service-provider cache key, so
	/// creating a new instance per DbContext build produces a distinct provider each time and
	/// triggers the ManyServiceProvidersCreatedWarning (escalated to an exception after 20).
	/// Both this context's model and the <c>MapEnum</c> call in Program.cs reference this instance.
	/// </summary>
	internal static readonly NpgsqlSnakeCaseNameTranslator EnumNameTranslator = new();

	public DbSet<Template> Templates => Set<Template>();
	public DbSet<Deployment> Deployments => Set<Deployment>();
	public DbSet<DeploymentTask> Tasks => Set<DeploymentTask>();
	public DbSet<Event> Events => Set<Event>();
	public DbSet<User> Users => Set<User>();

	protected override void OnModelCreating(ModelBuilder modelBuilder)
	{
		// Register DeploymentStatus as a PostgreSQL native enum type using snake_case translation.
		// This maps C# enum members (e.g., "Deploying") to PostgreSQL enum labels (e.g., "deploying"),
		// matching the "deployment_status" type defined in schema.sql.
		modelBuilder.HasPostgresEnum<DeploymentStatus>(nameTranslator: EnumNameTranslator);

		// Apply all IEntityTypeConfiguration<T> classes found in this assembly
		// (located in Data/Configurations/).
		modelBuilder.ApplyConfigurationsFromAssembly(typeof(QuicksandDbContext).Assembly);
	}
}
