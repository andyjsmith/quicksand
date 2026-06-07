using System.Net.WebSockets;
using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Options;
using Microsoft.Extensions.Primitives;
using Quicksand.Server.Configuration;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Guacamole RDP tunnel API. Provides a WebSocket endpoint that proxies the Guacamole
/// protocol between the browser client and the guacd daemon, enabling in-browser RDP
/// access to deployed VMs without requiring a VPN or native RDP client.
///
/// The guacd address is read from <see cref="AppSettings.GuacdAddr"/> (e.g. <c>localhost:4822</c>).
/// The VM's IP address is resolved via the Proxmox guest agent on each connection.
/// </summary>
[ApiController]
[Route("api/v1/guac")]
public class GuacController(
	QuicksandDbContext db,
	IProxmoxClient proxmoxClient,
	GuacamoleProxyService guacamoleProxyService,
	IOptions<AppSettings> appSettings,
	ILogger<GuacController> logger) : ControllerBase
{
	// Default guacd TCP port per the Apache Guacamole documentation
	private const int DefaultGuacdPort = 4822;

	// Default RDP port
	private const string DefaultRdpPort = "3389";

	// -------------------------------------------------------------------------
	// GET /api/v1/guac/tunnel  (WebSocket upgrade)
	// -------------------------------------------------------------------------

	/// <summary>
	/// Opens a Guacamole RDP tunnel to the specified deployment's VM.
	///
	/// This endpoint must be called as a WebSocket upgrade. Once connected, the
	/// Guacamole protocol is proxied bidirectionally between the browser and guacd
	/// until either side closes the connection.
	///
	/// Query parameters:
	/// <list type="bullet">
	///   <item><c>deployment</c> — required; UUID of the deployment to connect to.</item>
	///   <item><c>width</c> — optional; optimal display width in pixels (default 1024).</item>
	///   <item><c>height</c> — optional; optimal display height in pixels (default 768).</item>
	///   <item><c>uuid</c> — optional; existing Guacamole connection ID to resume.</item>
	/// </list>
	/// </summary>
	[HttpGet("tunnel")]
	public async Task OpenTunnel(CancellationToken ct)
	{
		if (!HttpContext.WebSockets.IsWebSocketRequest)
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "This endpoint requires a WebSocket upgrade." }, ct);
			return;
		}

		// Parse the deployment ID from the query string
		string? deploymentIdStr = HttpContext.Request.Query["deployment"];
		if (string.IsNullOrWhiteSpace(deploymentIdStr) || !Guid.TryParse(deploymentIdStr, out Guid deploymentId))
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "Query parameter 'deployment' must be a valid UUID." }, ct);
			return;
		}

		// Load the deployment and its template (needed for credentials and network interface)
		Deployment? deployment = await db.Deployments
			.Include(d => d.Template)
			.FirstOrDefaultAsync(d => d.Id == deploymentId, ct);

		if (deployment is null)
		{
			HttpContext.Response.StatusCode = StatusCodes.Status404NotFound;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = $"Deployment {deploymentId} not found." }, ct);
			return;
		}

		Template template = deployment.Template;

		// Resolve the VM's IP address via the Proxmox guest agent
		string ipAddress;
		try
		{
			ipAddress = await proxmoxClient.GetIpAddressAsync(deployment.Id, template.Iface, ct);
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Failed to resolve IP address for deployment {DeploymentId}.", deploymentId);
			HttpContext.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = $"Failed to resolve IP address for deployment {deploymentId}: {ex.Message}" }, ct);
			return;
		}

		// Parse optional display dimensions from query string
		var optimalWidth = 1024;
		var optimalHeight = 768;

		if (HttpContext.Request.Query.TryGetValue("width", out StringValues widthStr) &&
			int.TryParse(widthStr, out int parsedWidth) && parsedWidth > 0)
		{
			optimalWidth = parsedWidth;
		}

		if (HttpContext.Request.Query.TryGetValue("height", out StringValues heightStr) &&
			int.TryParse(heightStr, out int parsedHeight) && parsedHeight > 0)
		{
			optimalHeight = parsedHeight;
		}

		// Optional: resume an existing Guacamole connection by ID
		string? existingConnectionId = HttpContext.Request.Query["uuid"];
		if (string.IsNullOrWhiteSpace(existingConnectionId))
			existingConnectionId = null;

		// Parse guacd address from AppSettings (format: "host:port" or "host")
		(string guacdHost, int guacdPort) = ParseGuacdAddr(appSettings.Value.GuacdAddr);

		// Build the Guacamole connection configuration.
		var config = new GuacamoleConnectionConfig(
			GuacdHost: guacdHost,
			GuacdPort: guacdPort,
			Protocol: "rdp",
			Parameters: new Dictionary<string, string>
			{
				["hostname"] = ipAddress,
				["port"] = DefaultRdpPort,
				["ignore-cert"] = "true",
				["username"] = template.Username,
				["password"] = template.Password,
				["resize-method"] = "display-update",
				["enable-desktop-composition"] = "true",
				["enable-font-smoothing"] = "true",
				["enable-full-window-drag"] = "true",
				["enable-theming"] = "true",
				["enable-wallpaper"] = "true",
				["width"] = optimalWidth.ToString(),
				["height"] = optimalHeight.ToString(),
			},
			OptimalWidth: optimalWidth,
			OptimalHeight: optimalHeight,
			AudioMimetypes: ["audio/L16", "rate=44100", "channels=2"],
			ConnectionId: existingConnectionId);

		// Accept the WebSocket upgrade and start the Guacamole proxy
		WebSocket clientSocket = await HttpContext.WebSockets.AcceptWebSocketAsync();

		logger.LogInformation(
			"Guacamole tunnel opened for deployment {DeploymentId} → {IpAddress}:{Port}.",
			deploymentId, ipAddress, DefaultRdpPort);

		await guacamoleProxyService.ProxyAsync(clientSocket, config, ct);
	}

	// -------------------------------------------------------------------------
	// GET /api/v1/guac/sessions
	// -------------------------------------------------------------------------

	/// <summary>
	/// Returns the list of currently active Guacamole session connection IDs and their
	/// reference counts (number of active WebSocket connections sharing each session).
	/// </summary>
	[HttpGet("sessions")]
	public ActionResult<IEnumerable<object>> GetSessions()
	{
		var sessions = guacamoleProxyService.GetActiveSessions()
			.Select(kvp => new { uuid = kvp.Key, num = kvp.Value })
			.ToList();

		return Ok(sessions);
	}

	// -------------------------------------------------------------------------
	// Private helpers
	// -------------------------------------------------------------------------

	/// <summary>
	/// Parses a guacd address string of the form <c>"host:port"</c> or <c>"host"</c>.
	/// Returns the host and port (defaulting to <see cref="DefaultGuacdPort"/> if omitted).
	/// </summary>
	private static (string Host, int Port) ParseGuacdAddr(string guacdAddr)
	{
		if (string.IsNullOrWhiteSpace(guacdAddr))
			return ("localhost", DefaultGuacdPort);

		// Handle IPv6 addresses enclosed in brackets: [::1]:4822
		if (guacdAddr.StartsWith('['))
		{
			int closeBracket = guacdAddr.IndexOf(']');
			if (closeBracket > 0)
			{
				string host = guacdAddr[1..closeBracket];
				string remainder = guacdAddr[(closeBracket + 1)..];
				if (remainder.StartsWith(':') && int.TryParse(remainder[1..], out int ipv6Port))
					return (host, ipv6Port);
				return (host, DefaultGuacdPort);
			}
		}

		// Standard "host:port" or just "host"
		int lastColon = guacdAddr.LastIndexOf(':');
		if (lastColon > 0 && int.TryParse(guacdAddr[(lastColon + 1)..], out int port))
			return (guacdAddr[..lastColon], port);

		return (guacdAddr, DefaultGuacdPort);
	}
}
