namespace Quicksand.Server.Models.Entities;

/// <summary>
/// A user account. Authentication is currently a stub (TODO) — a real auth layer is deferred.
/// </summary>
public class User
{
	public Guid Id { get; set; }
	public string Username { get; set; } = string.Empty;
	public string Password { get; set; } = string.Empty;
	public string Email { get; set; } = string.Empty;

	/// <summary>Stored as int8 (long) in the database.</summary>
	public long Role { get; set; }

	/// <summary>Stored as int8 (long) in the database.</summary>
	public long Type { get; set; }

	public DateTime LastLogin { get; set; }
	public DateTime CreatedAt { get; set; }
}
