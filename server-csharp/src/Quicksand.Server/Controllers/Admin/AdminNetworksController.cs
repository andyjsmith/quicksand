using System.Text.Json.Serialization;
using Microsoft.AspNetCore.Mvc;
using Quicksand.Server.Configuration;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers.Admin;

/// <summary>
/// Admin networks API. Returns full network configuration including bridge names,
/// and exposes the Proxmox node's available network interfaces.
/// See <see cref="NetworksController"/> for the public endpoint that omits bridge info.
/// </summary>
[ApiController]
[Route("api/v1/admin/networks")]
public class AdminNetworksController(
	IConfigManager configManager,
	IProxmoxClient proxmoxClient) : ControllerBase
{
	/// <summary>
	/// GET /api/v1/admin/networks
	/// Returns the full network configuration including bridge names for all network types.
	/// This is the admin view — bridge info is intentionally excluded from the public endpoint.
	/// </summary>
	[HttpGet]
	public ActionResult<NetworkConfig> ListNetworks()
	{
		QuicksandConfig cfg = configManager.Get();
		return Ok(cfg.Networks);
	}

	/// <summary>
	/// GET /api/v1/admin/networks/interfaces
	/// Returns the list of available network interfaces on the configured Proxmox node.
	/// Proxmox is always queried with the <c>"any_bridge"</c> filter, and the results are
	/// then narrowed by the optional <paramref name="type"/> query parameter — mirroring the
	/// Go server's <c>GetAvailableInterfaces</c>:
	/// an empty type returns everything Proxmox returned; an exact type matches that type;
	/// and <c>"any_bridge"</c> matches <c>bridge</c> or <c>vnet</c> interfaces.
	/// </summary>
	/// <param name="type">Optional interface type filter (e.g. <c>"bridge"</c>, <c>"vnet"</c>, <c>"any_bridge"</c>).</param>
	/// <param name="ct">Cancellation token.</param>
	[HttpGet("interfaces")]
	public async Task<ActionResult<List<ProxmoxInterfaceResponse>>> GetInterfaces(
		[FromQuery] string? type,
		CancellationToken ct)
	{
		var interfaces = await proxmoxClient.GetNodeNetworksAsync(type: "any_bridge", ct: ct);
		
		var filtered = interfaces.Where(i =>
			string.IsNullOrEmpty(type) ||
			type == i.Type ||
			(type == "any_bridge" && i.Type is "bridge" or "vnet"));

		// Project to the public response shape and sort by interface name for consistent ordering
		var sorted = filtered
			.OrderBy(i => i.Iface)
			.Select(i => new ProxmoxInterfaceResponse(i.Iface, i.Type, i.Active, i.Comments, i.Ipv4, i.Ipv6))
			.ToList();
		return Ok(sorted);
	}
}

/// <summary>
/// Admin-facing network interface entry returned by <c>GET /api/v1/admin/networks/interfaces</c>.
/// Mirrors the Go server's <c>ProxmoxInterface</c> JSON contract: <c>active</c> is a bool and the
/// address fields are exposed as <c>ipv4</c>/<c>ipv6</c> (mapped from Proxmox's <c>cidr</c>/<c>cidr6</c>).
/// </summary>
/// <param name="Iface">Interface name (e.g. <c>"vmbr0"</c>).</param>
/// <param name="Type">Interface type (e.g. <c>"bridge"</c>, <c>"vnet"</c>).</param>
/// <param name="Active">Whether the interface is currently active.</param>
/// <param name="Comments">Human-readable comments / description.</param>
/// <param name="Ipv4">IPv4 CIDR address, if any.</param>
/// <param name="Ipv6">IPv6 CIDR address, if any.</param>
public record ProxmoxInterfaceResponse(
	[property: JsonPropertyName("iface")] string Iface,
	[property: JsonPropertyName("type")] string Type,
	[property: JsonPropertyName("active")] bool Active,
	[property: JsonPropertyName("comments")] string Comments,
	[property: JsonPropertyName("ipv4")] string Ipv4,
	[property: JsonPropertyName("ipv6")] string Ipv6);
