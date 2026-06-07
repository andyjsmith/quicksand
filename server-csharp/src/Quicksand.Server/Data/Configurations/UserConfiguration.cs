using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;
using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Data.Configurations;

public class UserConfiguration : IEntityTypeConfiguration<User>
{
	public void Configure(EntityTypeBuilder<User> builder)
	{
		builder.ToTable("users");

		builder.HasKey(u => u.Id);
		builder.Property(u => u.Id).HasColumnName("id");
		builder.Property(u => u.Username).HasColumnName("username").IsRequired();
		builder.Property(u => u.Password).HasColumnName("password").IsRequired();
		builder.Property(u => u.Email).HasColumnName("email").IsRequired();

		// Role and Type are stored as int8 (long) in the database.
		builder.Property(u => u.Role).HasColumnName("role").IsRequired();
		builder.Property(u => u.Type).HasColumnName("type").IsRequired();

		builder.Property(u => u.LastLogin).HasColumnName("last_login").IsRequired();
		builder.Property(u => u.CreatedAt).HasColumnName("created_at").IsRequired();
	}
}
