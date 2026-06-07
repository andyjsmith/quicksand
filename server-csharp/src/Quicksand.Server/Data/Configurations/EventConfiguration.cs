using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data.Configurations;

public class EventConfiguration : IEntityTypeConfiguration<Event>
{
	public void Configure(EntityTypeBuilder<Event> builder)
	{
		builder.ToTable("events");

		// Id is a database-generated identity column (GENERATED ALWAYS AS IDENTITY in schema.sql).
		builder.HasKey(e => e.Id);
		builder.Property(e => e.Id)
			.HasColumnName("id")
			.UseIdentityAlwaysColumn();

		builder.Property(e => e.Timestamp).HasColumnName("timestamp").IsRequired();

		// EventType is stored as int2 (short) in the database.
		builder.Property(e => e.Type)
			.HasColumnName("type")
			.HasConversion<short>()
			.IsRequired();

		builder.Property(e => e.UserId).HasColumnName("user_id").IsRequired();
		builder.Property(e => e.Message).HasColumnName("message").IsRequired();
	}
}
