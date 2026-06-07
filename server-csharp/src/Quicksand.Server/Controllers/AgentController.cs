using Microsoft.AspNetCore.Mvc;
using Microsoft.EntityFrameworkCore;
using Quicksand.Server.Data;
using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.Controllers;

/// <summary>
/// Agent proxy API. Forwards file management and shell execution requests to the
/// in-VM agent running on port 8082. The VM's IP address is resolved via the Proxmox
/// guest agent on each request.
///
/// All endpoints require the deployment to exist in the database. The VM's network
/// interface name is taken from the associated template's <c>Iface</c> field.
/// </summary>
[ApiController]
[Route("api/v1/deployments/{id:guid}/agent")]
public class AgentController(
	QuicksandDbContext db,
	IProxmoxClient proxmoxClient,
	AgentProxyService agentProxyService,
	IEventService eventService) : ControllerBase
{
	// Stub user ID — the Go server has a TODO for auth throughout.
	// A real auth layer (JWT bearer, etc.) should replace this before production use.
	private static readonly Guid StubUserId = Guid.Parse("38de6de7-322c-4b44-8d00-56476b13c1fa");

	// Base port the in-VM agent listens on
	private const int AgentPort = 8082;

	// -------------------------------------------------------------------------
	// GET /api/v1/deployments/{id}/agent/files/list
	// -------------------------------------------------------------------------

	/// <summary>
	/// Returns the list of files in the VM's shared directory by proxying the request
	/// to the in-VM agent's <c>/api/v1/files/list</c> endpoint.
	/// </summary>
	[HttpGet("files/list")]
	public async Task ListFiles(Guid id, CancellationToken ct)
	{
		(Deployment? deployment, Template? template, string? ipAddress) = await ResolveDeploymentAsync(id, ct);
		if (deployment is null || template is null || ipAddress is null)
			return; // ResolveDeploymentAsync already wrote the error response

		var agentBase = $"http://{ipAddress}:{AgentPort}";

		// Override the path so the proxy targets the agent's files/list endpoint
		HttpContext.Request.Path = "/api/v1/files/list";
		HttpContext.Request.QueryString = default;

		await agentProxyService.ProxyHttpAsync(HttpContext, agentBase, ct);
	}

	// -------------------------------------------------------------------------
	// GET /api/v1/deployments/{id}/agent/files/download
	// -------------------------------------------------------------------------

	/// <summary>
	/// Downloads a file from the VM's shared directory.
	///
	/// Query parameters:
	/// <list type="bullet">
	///   <item><c>name</c> — required; the filename to download.</item>
	///   <item><c>encrypted</c> — optional; when <c>true</c>, the file is wrapped in an
	///   AES-256 encrypted zip with password <c>"infected"</c> before being sent to the
	///   client. This is intentional for malware-analysis workflows.</item>
	/// </list>
	///
	/// Logs a <see cref="EventType.FileDownloaded"/> event on success.
	/// </summary>
	[HttpGet("files/download")]
	public async Task DownloadFile(Guid id, CancellationToken ct)
	{
		(Deployment? deployment, Template? template, string? ipAddress) = await ResolveDeploymentAsync(id, ct);
		if (deployment is null || template is null || ipAddress is null)
			return;

		string? name = HttpContext.Request.Query["name"];
		if (string.IsNullOrWhiteSpace(name))
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "Query parameter 'name' is required." }, ct);
			return;
		}

		bool encrypt = HttpContext.Request.Query["encrypted"] == "true";

		var agentDownloadUrl =
			$"http://{ipAddress}:{AgentPort}/api/v1/files/download?name={Uri.EscapeDataString(name)}";

		await agentProxyService.ProxyFileDownloadAsync(HttpContext, agentDownloadUrl, encrypt, ct);

		// Log the download event (fire-and-forget) — only if the response was successful
		if (HttpContext.Response.StatusCode < 400)
		{
			eventService.LogEvent(
				EventType.FileDownloaded,
				StubUserId,
				$"File '{name}' downloaded from deployment '{deployment.Name}' ({deployment.Id}).");
		}
	}

	// -------------------------------------------------------------------------
	// POST /api/v1/deployments/{id}/agent/files/upload
	// -------------------------------------------------------------------------

	/// <summary>
	/// Uploads a file to the VM's shared directory by proxying the request to the
	/// in-VM agent's <c>/api/v1/files/upload</c> endpoint.
	///
	/// The request must use <c>Content-Type: application/octet-stream</c> and include
	/// the <c>X-Quicksand-Filename</c> header with the target filename.
	///
	/// Logs a <see cref="EventType.FileUploaded"/> event on success.
	/// </summary>
	[HttpPost("files/upload")]
	public async Task UploadFile(Guid id, CancellationToken ct)
	{
		(Deployment? deployment, Template? template, string? ipAddress) = await ResolveDeploymentAsync(id, ct);
		if (deployment is null || template is null || ipAddress is null)
			return;

		// Validate required headers before forwarding to the agent
		string? contentType = HttpContext.Request.ContentType;
		if (contentType != "application/octet-stream")
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "Content-Type must be application/octet-stream." }, ct);
			return;
		}

		string? filename = HttpContext.Request.Headers["X-Quicksand-Filename"];
		if (string.IsNullOrWhiteSpace(filename))
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "X-Quicksand-Filename header is required." }, ct);
			return;
		}

		var agentBase = $"http://{ipAddress}:{AgentPort}";

		// Override the path so the proxy targets the agent's upload endpoint
		HttpContext.Request.Path = "/api/v1/files/upload";
		HttpContext.Request.QueryString = default;

		await agentProxyService.ProxyHttpAsync(HttpContext, agentBase, ct);

		// Log the upload event (fire-and-forget) — only if the response was successful
		if (HttpContext.Response.StatusCode < 400)
		{
			eventService.LogEvent(
				EventType.FileUploaded,
				StubUserId,
				$"File '{filename}' uploaded to deployment '{deployment.Name}' ({deployment.Id}).");
		}
	}

	// -------------------------------------------------------------------------
	// GET /api/v1/deployments/{id}/agent/exec/shell  (WebSocket upgrade)
	// -------------------------------------------------------------------------

	/// <summary>
	/// Opens a bidirectional WebSocket shell proxy to the in-VM agent.
	///
	/// The request must be a WebSocket upgrade. Once connected, all frames are proxied
	/// transparently between the browser and the agent's shell endpoint until either
	/// side closes the connection.
	///
	/// Logs a <see cref="EventType.DeploymentConnected"/> event when the connection is
	/// established.
	/// </summary>
	[HttpGet("exec/shell")]
	public async Task OpenShell(Guid id, CancellationToken ct)
	{
		if (!HttpContext.WebSockets.IsWebSocketRequest)
		{
			HttpContext.Response.StatusCode = StatusCodes.Status400BadRequest;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = "This endpoint requires a WebSocket upgrade." }, ct);
			return;
		}

		(Deployment? deployment, Template? template, string? ipAddress) = await ResolveDeploymentAsync(id, ct);
		if (deployment is null || template is null || ipAddress is null)
			return;

		var agentWsUrl = $"ws://{ipAddress}:{AgentPort}/api/v1/exec/shell";

		// Log the connection event before starting the proxy (fire-and-forget)
		eventService.LogEvent(
			EventType.DeploymentConnected,
			StubUserId,
			$"Shell connection opened to deployment '{deployment.Name}' ({deployment.Id}).");

		await agentProxyService.ProxyWebSocketAsync(HttpContext, agentWsUrl, ct);
	}

	// -------------------------------------------------------------------------
	// Private helpers
	// -------------------------------------------------------------------------

	/// <summary>
	/// Looks up the deployment and its template, then resolves the VM's IP address via
	/// the Proxmox guest agent. Writes an appropriate error response and returns
	/// <c>(null, null, null)</c> if any step fails.
	/// </summary>
	private async Task<(Deployment? deployment, Template? template, string? ipAddress)>
		ResolveDeploymentAsync(Guid id, CancellationToken ct)
	{
		// Load deployment with its template (needed for Iface)
		Deployment? deployment = await db.Deployments
			.Include(d => d.Template)
			.FirstOrDefaultAsync(d => d.Id == id, ct);

		if (deployment is null)
		{
			HttpContext.Response.StatusCode = StatusCodes.Status404NotFound;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = $"Deployment {id} not found." }, ct);
			return (null, null, null);
		}

		Template template = deployment.Template;

		string ipAddress;
		try
		{
			ipAddress = await proxmoxClient.GetIpAddressAsync(deployment.Id, template.Iface, ct);
		}
		catch (Exception ex)
		{
			HttpContext.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await HttpContext.Response.WriteAsJsonAsync(
				new { error = $"Failed to resolve IP address for deployment {id}: {ex.Message}" }, ct);
			return (null, null, null);
		}

		return (deployment, template, ipAddress);
	}
}
