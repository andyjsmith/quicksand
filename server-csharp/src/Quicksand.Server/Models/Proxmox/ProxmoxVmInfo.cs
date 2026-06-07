using System.Text.Json.Serialization;

namespace Quicksand.Server.Models.Proxmox;

/// <summary>
/// Minimal VM information returned by <c>GET /nodes/{node}/qemu</c> (VM list).
/// Only the fields needed by <see cref="Quicksand.Server.Services.ProxmoxClient"/> are mapped.
/// </summary>
internal sealed class ProxmoxVmInfo
{
	[JsonPropertyName("vmid")]
	public int Vmid { get; init; }

	[JsonPropertyName("name")]
	public string Name { get; init; } = string.Empty;

	[JsonPropertyName("status")]
	public string Status { get; init; } = string.Empty;

	/// <summary>
	/// QEMU/QMP runtime status (e.g. <c>"running"</c>, <c>"paused"</c>). Only populated by the
	/// <c>status/current</c> endpoint; the VM-list endpoint leaves this empty.
	/// </summary>
	[JsonPropertyName("qmpstatus")]
	public string QmpStatus { get; init; } = string.Empty;

	/// <summary>Non-zero when the VM is a template.</summary>
	[JsonPropertyName("template")]
	public int Template { get; init; }

	[JsonIgnore]
	public bool IsTemplate => Template != 0;
}

/// <summary>
/// Represents a single IP address entry from the QEMU guest agent network interface list.
/// </summary>
internal sealed class ProxmoxIpAddress
{
	[JsonPropertyName("ip-address")]
	public string IpAddress { get; init; } = string.Empty;

	/// <summary>Address family: <c>"ipv4"</c> or <c>"ipv6"</c>.</summary>
	[JsonPropertyName("ip-address-type")]
	public string IpAddressType { get; init; } = string.Empty;
}

/// <summary>
/// Represents a network interface entry from the QEMU guest agent network interface list,
/// as returned by <c>GET /nodes/{node}/qemu/{vmid}/agent/network-get-interfaces</c>.
/// </summary>
internal sealed class ProxmoxAgentNetworkInterface
{
	[JsonPropertyName("name")]
	public string Name { get; init; } = string.Empty;

	[JsonPropertyName("ip-addresses")]
	public List<ProxmoxIpAddress> IpAddresses { get; init; } = [];
}

/// <summary>
/// Wrapper for the agent network-get-interfaces response, which nests the interface list
/// under a <c>"result"</c> key inside the standard <c>"data"</c> envelope.
/// </summary>
internal sealed class ProxmoxAgentNetworkResult
{
	[JsonPropertyName("result")]
	public List<ProxmoxAgentNetworkInterface> Result { get; init; } = [];
}

/// <summary>
/// Response from <c>POST /nodes/{node}/qemu/{vmid}/clone</c>.
/// The data field is the UPID string of the clone task.
/// </summary>
internal sealed class ProxmoxCloneResponse
{
	[JsonPropertyName("data")]
	public string? Upid { get; init; }
}
