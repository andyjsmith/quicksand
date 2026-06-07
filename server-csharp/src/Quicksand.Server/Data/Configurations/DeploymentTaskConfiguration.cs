using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data.Configurations;

public class DeploymentTaskConfiguration : IEntityTypeConfiguration<DeploymentTask>
{
	public void Configure(EntityTypeBuilder<DeploymentTask> builder)
	{
		builder.ToTable("tasks");

		builder.HasKey(t => t.Id);
		builder.Property(t => t.Id).HasColumnName("id");
		builder.Property(t => t.DeploymentId).HasColumnName("deployment_id").IsRequired();
		builder.Property(t => t.UserId).HasColumnName("user_id").IsRequired();

		// UPID must be unique — matches the "tasks_unique_upid" constraint in schema.sql.
		builder.Property(t => t.Upid).HasColumnName("upid").IsRequired();
		builder.HasIndex(t => t.Upid).IsUnique();

		// TaskType and TaskStage are stored as text (matching the Go server's string constants).
		builder.Property(t => t.Type)
			.HasColumnName("type")
			.HasConversion<string>()
			.IsRequired();

		builder.Property(t => t.Stage)
			.HasColumnName("stage")
			.HasConversion(
				v => v == TaskStage.None ? "" : v.ToString().ToLowerInvariant(),
				v => string.IsNullOrEmpty(v) ? TaskStage.None : Enum.Parse<TaskStage>(v, ignoreCase: true))
			.IsRequired();

		builder.Property(t => t.Progress).HasColumnName("progress").IsRequired();
		builder.Property(t => t.StartTime).HasColumnName("start_time").IsRequired();

		builder.HasOne(t => t.Deployment)
			.WithMany(d => d.Tasks)
			.HasForeignKey(t => t.DeploymentId)
			.OnDelete(DeleteBehavior.Cascade);
	}
}
