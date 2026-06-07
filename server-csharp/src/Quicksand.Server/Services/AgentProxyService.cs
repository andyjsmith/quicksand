using System.Net.WebSockets;
using ICSharpCode.SharpZipLib.Zip;

namespace Quicksand.Server.Services;

/// <summary>
/// Proxies HTTP and WebSocket requests to the in-VM agent running on port 8082.
/// The agent exposes file management and shell execution endpoints that are surfaced
/// through the Quicksand server API.
///
/// Registered as a singleton. HTTP proxying uses the named <c>"agent"</c> HttpClient
/// from <see cref="IHttpClientFactory"/>. WebSocket proxying uses
/// <see cref="ClientWebSocket"/> with <see cref="Memory{T}"/> buffers to minimise
/// allocations in the proxy loop.
/// </summary>
public sealed class AgentProxyService(
	IHttpClientFactory httpClientFactory,
	ILogger<AgentProxyService> logger)
{
	// Buffer size for WebSocket proxy loops — 16 KiB is a reasonable balance between
	// memory usage and the number of round-trips needed for typical shell I/O.
	private const int WebSocketBufferSize = 16 * 1024;

	// -------------------------------------------------------------------------
	// HTTP proxy
	// -------------------------------------------------------------------------

	/// <summary>
	/// Proxies an HTTP request to the agent at the given base URL and writes the response
	/// back to the current <see cref="HttpContext"/>.
	/// </summary>
	/// <param name="context">The current HTTP context whose response will be written.</param>
	/// <param name="agentBaseUrl">
	/// The base URL of the agent (e.g. <c>http://10.0.0.5:8082</c>). The path and query
	/// string from <paramref name="context"/> are appended automatically.
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	public async Task ProxyHttpAsync(HttpContext context, string agentBaseUrl, CancellationToken ct = default)
	{
		HttpClient client = httpClientFactory.CreateClient("agent");

		// Build the target URL: agent base + original path + original query string
		string targetPath = context.Request.Path.Value ?? string.Empty;
		string targetQuery = context.Request.QueryString.Value ?? string.Empty;
		string targetUrl = agentBaseUrl.TrimEnd('/') + targetPath + targetQuery;

		using var agentRequest = new HttpRequestMessage(
			new HttpMethod(context.Request.Method),
			targetUrl);

		// Forward the request body for methods that carry one (POST, PUT, PATCH)
		if (context.Request.ContentLength > 0 || context.Request.Headers.ContainsKey("Transfer-Encoding"))
		{
			agentRequest.Content = new StreamContent(context.Request.Body);
			if (context.Request.ContentType is { } contentType)
				agentRequest.Content.Headers.TryAddWithoutValidation("Content-Type", contentType);
		}

		// Forward selected request headers to the agent
		foreach (var header in context.Request.Headers)
		{
			// Skip hop-by-hop headers that must not be forwarded
			if (IsHopByHopHeader(header.Key))
				continue;
			agentRequest.Headers.TryAddWithoutValidation(header.Key, header.Value.ToArray());
		}

		HttpResponseMessage agentResponse;
		try
		{
			agentResponse = await client.SendAsync(agentRequest, HttpCompletionOption.ResponseHeadersRead, ct);
		}
		catch (TaskCanceledException ex) when (ex.InnerException is TimeoutException || !ct.IsCancellationRequested)
		{
			logger.LogWarning("Agent request to {Url} timed out.", targetUrl);
			context.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await context.Response.WriteAsJsonAsync(new { error = "Request to agent timed out." }, ct);
			return;
		}
		catch (HttpRequestException ex)
		{
			logger.LogError(ex, "Agent request to {Url} failed.", targetUrl);
			context.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await context.Response.WriteAsJsonAsync(new { error = "Agent is unreachable." }, ct);
			return;
		}

		using (agentResponse)
		{
			context.Response.StatusCode = (int)agentResponse.StatusCode;

			// Forward response headers
			foreach (var header in agentResponse.Headers)
				context.Response.Headers.TryAdd(header.Key, header.Value.ToArray());
			foreach (var header in agentResponse.Content.Headers)
				context.Response.Headers.TryAdd(header.Key, header.Value.ToArray());

			// Stream the response body directly to the client
			await agentResponse.Content.CopyToAsync(context.Response.Body, ct);
		}
	}

	// -------------------------------------------------------------------------
	// File download proxy (with optional AES-256 zip encryption)
	// -------------------------------------------------------------------------

	/// <summary>
	/// Proxies a file download from the agent, optionally wrapping the response in an
	/// AES-256 encrypted zip archive before streaming to the client.
	/// </summary>
	/// <param name="context">The current HTTP context whose response will be written.</param>
	/// <param name="agentDownloadUrl">
	/// The full URL of the agent's download endpoint including query parameters
	/// (e.g. <c>http://10.0.0.5:8082/api/v1/files/download?name=malware.exe</c>).
	/// </param>
	/// <param name="encrypt">
	/// When <c>true</c>, the downloaded file is wrapped in an AES-256 encrypted zip with
	/// the password <c>"infected"</c> before being sent to the client. This is intentional
	/// for malware-analysis workflows where analysts need to transfer samples safely.
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	public async Task ProxyFileDownloadAsync(
		HttpContext context,
		string agentDownloadUrl,
		bool encrypt,
		CancellationToken ct = default)
	{
		HttpClient client = httpClientFactory.CreateClient("agent");

		HttpResponseMessage agentResponse;
		try
		{
			agentResponse = await client.GetAsync(agentDownloadUrl, HttpCompletionOption.ResponseHeadersRead, ct);
		}
		catch (TaskCanceledException ex) when (ex.InnerException is TimeoutException || ct.IsCancellationRequested == false)
		{
			logger.LogWarning("Agent download request to {Url} timed out.", agentDownloadUrl);
			context.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await context.Response.WriteAsJsonAsync(new { error = "Request to agent timed out." }, ct);
			return;
		}
		catch (HttpRequestException ex)
		{
			logger.LogError(ex, "Agent download request to {Url} failed.", agentDownloadUrl);
			context.Response.StatusCode = StatusCodes.Status503ServiceUnavailable;
			await context.Response.WriteAsJsonAsync(new { error = "Agent is unreachable." }, ct);
			return;
		}

		using (agentResponse)
		{
			if (!agentResponse.IsSuccessStatusCode)
			{
				context.Response.StatusCode = (int)agentResponse.StatusCode;
				await context.Response.WriteAsJsonAsync(
					new { error = $"Agent returned {(int)agentResponse.StatusCode} for download request." }, ct);
				return;
			}

			// Extract the filename from the agent's Content-Disposition header
			var agentDisposition = agentResponse.Content.Headers.ContentDisposition?.ToString();
			string filename = agentResponse.Content.Headers.ContentDisposition?.FileNameStar
				?? agentResponse.Content.Headers.ContentDisposition?.FileName
				?? "download";
			// Strip surrounding quotes that some servers include
			filename = filename.Trim('"');

			context.Response.Headers.LastModified =
				agentResponse.Content.Headers.LastModified?.ToString("R") ?? string.Empty;

			Stream agentStream = await agentResponse.Content.ReadAsStreamAsync(ct);

			if (encrypt)
			{
				// ---------------------------------------------------------------
				// AES-256 encrypted zip wrapping
				//
				// The password "infected" is intentional. This is a well-known
				// convention in the malware-analysis community: samples are
				// distributed inside password-protected zips so that antivirus
				// scanners on mail gateways and file shares do not quarantine them
				// in transit. Analysts know to use "infected" as the password when
				// receiving samples from sandboxes or analysis platforms.
				// ---------------------------------------------------------------
				context.Response.ContentType = "application/zip";
				context.Response.Headers.ContentDisposition =
					$"attachment; filename=\"{filename}.zip\"";

				var zipStream = new ZipOutputStream(context.Response.Body);
				zipStream.SetLevel(0); // No compression — just encryption
				zipStream.Password = "infected";

				var entry = new ZipEntry(filename)
				{
					AESKeySize = 256, // AES-256 encryption
				};
				await zipStream.PutNextEntryAsync(entry, ct);

				await agentStream.CopyToAsync(zipStream, ct);

				await zipStream.CloseEntryAsync(ct);
				await zipStream.FlushAsync(ct);
				// Do not close/dispose zipStream here — it would close the response body
				// before ASP.NET Core has finished writing. The GC will collect it.
			}
			else
			{
				// Pass through the agent's content headers unchanged
				if (agentDisposition is not null)
					context.Response.Headers.ContentDisposition = agentDisposition;
				context.Response.ContentType =
					agentResponse.Content.Headers.ContentType?.ToString() ?? "application/octet-stream";
				if (agentResponse.Content.Headers.ContentLength is { } length)
					context.Response.ContentLength = length;

				await agentStream.CopyToAsync(context.Response.Body, ct);
			}
		}
	}

	// -------------------------------------------------------------------------
	// WebSocket proxy
	// -------------------------------------------------------------------------

	/// <summary>
	/// Accepts the incoming WebSocket upgrade, connects a <see cref="ClientWebSocket"/>
	/// to the agent WebSocket URL, and bidirectionally proxies all frames until either side closes.
	/// </summary>
	/// <param name="context">
	/// The current HTTP context. Must be a WebSocket upgrade request; the method calls
	/// <c>context.WebSockets.AcceptWebSocketAsync()</c> internally.
	/// </param>
	/// <param name="agentWsUrl">
	/// The full WebSocket URL of the agent endpoint (e.g. <c>ws://10.0.0.5:8082/api/v1/exec/shell</c>).
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	public async Task ProxyWebSocketAsync(HttpContext context, string agentWsUrl, CancellationToken ct = default)
	{
		// Accept the incoming WebSocket upgrade from the browser
		using WebSocket clientSocket = await context.WebSockets.AcceptWebSocketAsync();

		// Connect a ClientWebSocket to the agent
		using var agentSocket = new ClientWebSocket();
		try
		{
			await agentSocket.ConnectAsync(new Uri(agentWsUrl), ct);
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Failed to connect WebSocket to agent at {Url}.", agentWsUrl);
			await clientSocket.CloseAsync(
				WebSocketCloseStatus.InternalServerError,
				"Failed to connect to agent.",
				ct);
			return;
		}

		// Run both proxy directions concurrently; stop as soon as either side closes
		using var linkedCts = CancellationTokenSource.CreateLinkedTokenSource(ct);

		Task clientToAgent = ProxyFramesAsync(
			source: clientSocket,
			destination: agentSocket,
			direction: "client->agent",
			linkedCts);

		Task agentToClient = ProxyFramesAsync(
			source: agentSocket,
			destination: clientSocket,
			direction: "agent->client",
			linkedCts);

		// Wait for the first direction to finish, then cancel the other
		await Task.WhenAny(clientToAgent, agentToClient);
		await linkedCts.CancelAsync();

		// Drain the remaining task (it will exit quickly once canceled)
		await Task.WhenAll(clientToAgent, agentToClient);

		// Gracefully close both sockets if they are still open
		await CloseSocketGracefullyAsync(clientSocket, ct);
		await CloseSocketGracefullyAsync(agentSocket, ct);
	}

	// -------------------------------------------------------------------------
	// Private helpers
	// -------------------------------------------------------------------------

	/// <summary>
	/// Reads frames from <paramref name="source"/> and writes them to
	/// <paramref name="destination"/> until the source closes or the token is canceled.
	/// Uses a stack-allocated <see cref="Memory{T}"/> buffer to avoid per-message heap
	/// allocations in the hot proxy loop.
	/// </summary>
	private async Task ProxyFramesAsync(
		WebSocket source,
		WebSocket destination,
		string direction,
		CancellationTokenSource cts)
	{
		var buffer = new byte[WebSocketBufferSize];
		var memory = new Memory<byte>(buffer);

		try
		{
			while (!cts.Token.IsCancellationRequested)
			{
				ValueWebSocketReceiveResult result;
				try
				{
					result = await source.ReceiveAsync(memory, cts.Token);
				}
				catch (OperationCanceledException)
				{
					break;
				}
				catch (WebSocketException ex)
				{
					logger.LogDebug(ex, "WebSocket {Direction} source closed unexpectedly.", direction);
					break;
				}

				if (result.MessageType == WebSocketMessageType.Close)
				{
					logger.LogDebug("WebSocket {Direction}: received Close frame.", direction);
					// Signal the other direction to stop
					await cts.CancelAsync();
					break;
				}

				try
				{
					await destination.SendAsync(
						memory[..result.Count],
						result.MessageType,
						result.EndOfMessage,
						cts.Token);
				}
				catch (OperationCanceledException)
				{
					break;
				}
				catch (WebSocketException ex)
				{
					logger.LogDebug(ex, "WebSocket {Direction} destination closed unexpectedly.", direction);
					await cts.CancelAsync();
					break;
				}
			}
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Unexpected error in WebSocket proxy {Direction}.", direction);
			await cts.CancelAsync();
		}
	}

	/// <summary>
	/// Sends a normal-closure Close frame if the socket is still open.
	/// Swallows exceptions — best-effort cleanup only.
	/// </summary>
	private static async Task CloseSocketGracefullyAsync(WebSocket socket, CancellationToken ct)
	{
		if (socket.State is WebSocketState.Open or WebSocketState.CloseReceived)
		{
			try
			{
				using var closeCts = CancellationTokenSource.CreateLinkedTokenSource(ct);
				closeCts.CancelAfter(TimeSpan.FromSeconds(3));
				await socket.CloseAsync(WebSocketCloseStatus.NormalClosure, "Proxy closed.", closeCts.Token);
			}
			catch
			{
				// Ignore — the socket may already be gone
			}
		}
	}

	/// <summary>
	/// Returns <c>true</c> for HTTP hop-by-hop headers that must not be forwarded to the agent.
	/// </summary>
	private static bool IsHopByHopHeader(string name) =>
		name.Equals("Connection", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Keep-Alive", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Proxy-Authenticate", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Proxy-Authorization", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("TE", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Trailers", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Transfer-Encoding", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Upgrade", StringComparison.OrdinalIgnoreCase) ||
		name.Equals("Host", StringComparison.OrdinalIgnoreCase);
}
