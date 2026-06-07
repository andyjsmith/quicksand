using System.Text.Json.Serialization;

namespace Quicksand.Server.Models.Proxmox;

/// <summary>
/// Represents a network interface on a Proxmox node, as returned by
/// <c>GET /nodes/{node}/network</c>.
/// </summary>
public sealed class ProxmoxNetworkInterface
{
	[JsonPropertyName("iface")]
	public string Iface { get; init; } = string.Empty;

	/// <summary>Interface type, e.g. <c>"bridge"</c>, <c>"vnet"</c>, <c>"eth"</c>.</summary>
	[JsonPropertyName("type")]
	public string Type { get; init; } = string.Empty;

	/// <summary>Whether the interface is currently active (Proxmox returns 0 or 1).</summary>
	[JsonPropertyName("active")]
	public int ActiveRaw { get; init; }

	/// <summary>Human-readable comments / description for the interface.</summary>
	[JsonPropertyName("comments")]
	public string Comments { get; init; } = string.Empty;

	/// <summary>IPv4 CIDR address assigned to the interface, if any.</summary>
	[JsonPropertyName("cidr")]
	public string Ipv4 { get; init; } = string.Empty;

	/// <summary>IPv6 CIDR address assigned to the interface, if any.</summary>
	[JsonPropertyName("cidr6")]
	public string Ipv6 { get; init; } = string.Empty;

	/// <summary>Convenience property that converts the raw 0/1 active flag to a bool.</summary>
	[JsonIgnore]
	public bool Active => ActiveRaw == 1;
}
