namespace Quicksand.Server.Models.Entities;

/// <summary>
/// A Proxmox VM template record. Templates are the source VMs that get cloned into deployments.
/// </summary>
public class Template
{
	public Guid Id { get; set; }
	public bool Enabled { get; set; }
	public int Vmid { get; set; }
	public string Name { get; set; } = string.Empty;
	public string Subtitle { get; set; } = string.Empty;
	public string Description { get; set; } = string.Empty;

	/// <summary>
	/// List of software tags. Stored as a PostgreSQL text[] array column.
	/// </summary>
	public string[] Software { get; set; } = [];

	public string Icon { get; set; } = string.Empty;
	public string Iface { get; set; } = string.Empty;
	public string Username { get; set; } = string.Empty;
	public string Password { get; set; } = string.Empty;
	public DateTime CreatedAt { get; set; }
	public Guid CreatedBy { get; set; }

	// Navigation properties
	public ICollection<Deployment> Deployments { get; set; } = [];
}
