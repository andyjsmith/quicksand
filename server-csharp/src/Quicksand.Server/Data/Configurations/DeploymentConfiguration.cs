using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data.Configurations;

public class DeploymentConfiguration : IEntityTypeConfiguration<Deployment>
{
	public void Configure(EntityTypeBuilder<Deployment> builder)
	{
		builder.ToTable("deployments");

		builder.HasKey(d => d.Id);
		builder.Property(d => d.Id).HasColumnName("id");
		builder.Property(d => d.UserId).HasColumnName("user_id").IsRequired();
		builder.Property(d => d.TemplateId).HasColumnName("template_id").IsRequired();
		builder.Property(d => d.Name).HasColumnName("name").IsRequired();
		builder.Property(d => d.Successful).HasColumnName("successful").IsRequired();
		builder.Property(d => d.Completed).HasColumnName("completed").IsRequired();

		// Status is stored as the PostgreSQL native enum type "deployment_status".
		builder.Property(d => d.Status)
			.HasColumnName("status")
			.HasColumnType("deployment_status")
			.IsRequired();

		builder.Property(d => d.Network).HasColumnName("network").IsRequired();
		builder.Property(d => d.CreatedAt).HasColumnName("created_at").IsRequired();

		// Foreign key to Template with DeleteBehavior.Restrict to prevent
		// accidental cascade deletion of deployments when a template is removed.
		builder.HasOne(d => d.Template)
			.WithMany(t => t.Deployments)
			.HasForeignKey(d => d.TemplateId)
			.OnDelete(DeleteBehavior.Restrict);
	}
}
