using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data.Configurations;

public class TemplateConfiguration : IEntityTypeConfiguration<Template>
{
	public void Configure(EntityTypeBuilder<Template> builder)
	{
		builder.ToTable("templates");

		builder.HasKey(t => t.Id);
		builder.Property(t => t.Id).HasColumnName("id");
		builder.Property(t => t.Enabled).HasColumnName("enabled").IsRequired();
		builder.Property(t => t.Vmid).HasColumnName("vmid").IsRequired();
		builder.Property(t => t.Name).HasColumnName("name").IsRequired();
		builder.Property(t => t.Subtitle).HasColumnName("subtitle").IsRequired();
		builder.Property(t => t.Description).HasColumnName("description").IsRequired();

		// Software is stored as a PostgreSQL text[] array column.
		builder.Property(t => t.Software)
			.HasColumnName("software")
			.HasColumnType("text[]")
			.IsRequired();

		builder.Property(t => t.Icon).HasColumnName("icon").IsRequired();
		builder.Property(t => t.Iface).HasColumnName("iface").IsRequired();
		builder.Property(t => t.Username).HasColumnName("username").IsRequired();
		builder.Property(t => t.Password).HasColumnName("password").IsRequired();
		builder.Property(t => t.CreatedAt).HasColumnName("created_at").IsRequired();
		builder.Property(t => t.CreatedBy).HasColumnName("created_by").IsRequired();

		// Navigation property — relationship is configured in DeploymentConfiguration.
	}
}
