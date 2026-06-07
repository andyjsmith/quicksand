using Microsoft.AspNetCore.Mvc;
using Quicksand.Server.Configuration;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Public networks API. Returns available networks without exposing bridge configuration.
/// See <see cref="Admin.AdminNetworksController"/> for the admin endpoints that include bridge info.
/// </summary>
[ApiController]
[Route("api/v1/networks")]
public class NetworksController(IConfigManager configManager) : ControllerBase
{
	/// <summary>
	/// GET /api/v1/networks
	/// Returns all available networks without bridge information (public-safe view).
	/// Custom networks are returned with their ID, name, and enabled flag only — the
	/// underlying Proxmox bridge name is intentionally omitted from this response.
	/// </summary>
	[HttpGet]
	public ActionResult<NetworksResponse> ListNetworks()
	{
		QuicksandConfig cfg = configManager.Get();

		var customNetworks = cfg.Networks.Custom
			.Select(n => new CustomNetworkResponse(n.Id, n.Name, n.Enabled))
			.ToList();

		var response = new NetworksResponse(
			Internet: cfg.Networks.Internet.Enabled,
			Isolated: cfg.Networks.Isolated.Enabled,
			Custom: customNetworks);

		return Ok(response);
	}
}

/// <summary>
/// Public-facing network summary. Bridge info is excluded to avoid exposing
/// internal Proxmox network topology to unprivileged users.
/// </summary>
/// <param name="Internet">Whether the internet network is enabled.</param>
/// <param name="Isolated">Whether the isolated network is enabled.</param>
/// <param name="Custom">List of custom networks (without bridge info).</param>
public record NetworksResponse(bool Internet, bool Isolated, List<CustomNetworkResponse> Custom);

/// <summary>
/// Public-facing custom network entry. The <c>Bridge</c> field from <see cref="CustomNetwork"/>
/// is intentionally excluded here — use the admin endpoint to retrieve bridge info.
/// </summary>
/// <param name="Id">Unique identifier for the custom network.</param>
/// <param name="Name">Human-readable display name.</param>
/// <param name="Enabled">Whether the network is currently enabled.</param>
public record CustomNetworkResponse(string Id, string Name, bool Enabled);
