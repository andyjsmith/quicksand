using System.Collections.Concurrent;
using System.Net.Sockets;
using System.Net.WebSockets;
using System.Text;

namespace Quicksand.Server.Services;

/// <summary>
/// Configuration for a Guacamole connection to guacd.
/// Carries all parameters needed to perform the Guacamole handshake and establish
/// a proxied RDP (or other protocol) session.
/// </summary>
/// <param name="GuacdHost">Hostname or IP address of the guacd daemon.</param>
/// <param name="GuacdPort">TCP port guacd is listening on (typically 4822).</param>
/// <param name="Protocol">Guacamole protocol to use (e.g. <c>"rdp"</c>).</param>
/// <param name="Parameters">
/// Protocol-specific connection parameters forwarded to guacd during the handshake
/// (e.g. <c>hostname</c>, <c>port</c>, <c>username</c>, <c>password</c>).
/// </param>
/// <param name="OptimalWidth">Optimal display width in pixels (sent in the <c>size</c> instruction).</param>
/// <param name="OptimalHeight">Optimal display height in pixels (sent in the <c>size</c> instruction).</param>
/// <param name="AudioMimetypes">
/// Audio MIME types the client supports (sent in the <c>audio</c> instruction).
/// Pass an empty list to indicate no audio support.
/// </param>
/// <param name="ConnectionId">
/// Optional existing Guacamole connection ID to resume. When non-null, the <c>select</c>
/// instruction uses this ID instead of the protocol name.
/// </param>
public record GuacamoleConnectionConfig(
	string GuacdHost,
	int GuacdPort,
	string Protocol,
	Dictionary<string, string> Parameters,
	int OptimalWidth = 1024,
	int OptimalHeight = 768,
	IReadOnlyList<string>? AudioMimetypes = null,
	string? ConnectionId = null);

/// <summary>
/// Proxies the Guacamole protocol between a WebSocket client and the guacd daemon over TCP.
///
/// Registered as a singleton. The session store (<see cref="_sessions"/>) is shared across
/// all concurrent connections and is safe for concurrent access via <see cref="ConcurrentDictionary{TKey,TValue}"/>.
///
/// <para>
/// <b>Guacamole protocol overview</b><br/>
/// Each instruction is a comma-separated list of length-prefixed elements terminated by a semicolon:
/// <code>
///   LENGTH.VALUE,LENGTH.VALUE,...;
/// </code>
/// The first element is the opcode; subsequent elements are arguments. For example:
/// <code>
///   3.rdp,9.localhost,4.3389;
/// </code>
/// This service reads complete instructions (up to and including the terminating <c>;</c>)
/// from each side and forwards them verbatim to the other side.
/// </para>
///
/// <para>
/// <b>Handshake sequence</b><br/>
/// Client → guacd: <c>select</c> (protocol or connection ID)<br/>
/// guacd → client: <c>args</c> (list of required parameter names)<br/>
/// Client → guacd: <c>size</c>, <c>audio</c>, <c>video</c>, <c>image</c>, <c>timezone</c> (optional), <c>connect</c><br/>
/// guacd → client: <c>ready</c> (connection ID)<br/>
/// After <c>ready</c>, both sides exchange arbitrary Guacamole instructions until one closes.
/// </para>
/// </summary>
public sealed class GuacamoleProxyService(ILogger<GuacamoleProxyService> logger)
{
	// Buffer size for reading from the TCP stream and WebSocket.
	// 64 KiB handles most Guacamole frames (images can be large).
	private const int BufferSize = 64 * 1024;

	// Timeout for individual guacd TCP read/write operations.
	private static readonly TimeSpan GuacdTimeout = TimeSpan.FromSeconds(15);

	// Active sessions: connection ID → reference count (number of active WebSocket connections).
	// ConcurrentDictionary provides thread-safe access without explicit locking.
	private readonly ConcurrentDictionary<string, int> _sessions = new(StringComparer.Ordinal);

	// -------------------------------------------------------------------------
	// Public API
	// -------------------------------------------------------------------------

	/// <summary>
	/// Returns a snapshot of the currently active Guacamole session connection IDs and
	/// their reference counts. The dictionary maps connection ID strings to the number
	/// of active WebSocket connections sharing that session.
	/// </summary>
	public IReadOnlyDictionary<string, int> GetActiveSessions() => _sessions;

	/// <summary>
	/// Accepts the incoming WebSocket upgrade, connects to guacd via TCP, performs the
	/// Guacamole handshake, and bidirectionally proxies Guacamole instruction frames
	/// between the WebSocket client and guacd until either side closes.
	/// </summary>
	/// <param name="clientSocket">
	/// The already-accepted WebSocket connection from the browser client.
	/// </param>
	/// <param name="config">Connection configuration including guacd address and RDP parameters.</param>
	/// <param name="ct">Cancellation token.</param>
	public async Task ProxyAsync(
		WebSocket clientSocket,
		GuacamoleConnectionConfig config,
		CancellationToken ct = default)
	{
		// Connect to guacd over TCP
		using var tcpClient = new TcpClient();
		tcpClient.ReceiveTimeout = (int)GuacdTimeout.TotalMilliseconds;
		tcpClient.SendTimeout = (int)GuacdTimeout.TotalMilliseconds;

		try
		{
			await tcpClient.ConnectAsync(config.GuacdHost, config.GuacdPort, ct);
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Failed to connect to guacd at {Host}:{Port}.", config.GuacdHost, config.GuacdPort);
			await CloseWebSocketAsync(clientSocket, WebSocketCloseStatus.InternalServerError,
				"Failed to connect to guacd.", ct);
			return;
		}

		NetworkStream stream = tcpClient.GetStream();
		string? connectionId;

		try
		{
			connectionId = await PerformHandshakeAsync(stream, config, ct);
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Guacamole handshake failed for protocol '{Protocol}'.", config.Protocol);
			await CloseWebSocketAsync(clientSocket, WebSocketCloseStatus.InternalServerError,
				"Guacamole handshake failed.", ct);
			return;
		}

		// Track the active session
		_sessions.AddOrUpdate(connectionId, 1, (_, count) => count + 1);
		logger.LogInformation("Guacamole session '{ConnectionId}' started.", connectionId);

		try
		{
			await RunProxyLoopAsync(clientSocket, stream, ct);
		}
		finally
		{
			// Decrement session reference count; remove when it reaches zero
			_sessions.AddOrUpdate(connectionId, 0, (_, count) =>
			{
				int next = count - 1;
				return next < 0 ? 0 : next;
			});
			_sessions.TryRemove(new KeyValuePair<string, int>(connectionId, 0));

			logger.LogInformation("Guacamole session '{ConnectionId}' ended.", connectionId);
		}
	}

	// -------------------------------------------------------------------------
	// Handshake
	// -------------------------------------------------------------------------

	/// <summary>
	/// Performs the Guacamole handshake with guacd and returns the connection ID from
	/// the <c>ready</c> instruction.
	///
	/// Sequence:
	/// <list type="number">
	///   <item>Send <c>select</c> with the protocol name (or existing connection ID).</item>
	///   <item>Receive <c>args</c> from guacd listing required parameter names.</item>
	///   <item>Send <c>size</c>, <c>audio</c>, <c>video</c>, <c>image</c>, <c>connect</c>.</item>
	///   <item>Receive <c>ready</c> from guacd containing the new connection ID.</item>
	/// </list>
	/// </summary>
	private async Task<string> PerformHandshakeAsync(
		NetworkStream stream,
		GuacamoleConnectionConfig config,
		CancellationToken ct)
	{
		// Step 1: send "select" — use existing connection ID if resuming, otherwise protocol name
		string selectTarget = config.ConnectionId ?? config.Protocol;
		await WriteInstructionAsync(stream, "select", [selectTarget], ct);

		// Step 2: receive "args" from guacd — list of parameter names it expects
		GuacamoleInstruction argsInstruction = await ReadInstructionAsync(stream, ct);
		if (argsInstruction.Opcode != "args")
			throw new InvalidOperationException(
				$"Expected 'args' instruction from guacd, got '{argsInstruction.Opcode}'.");

		// Step 3: send client capability instructions
		// size: optimal display dimensions
		await WriteInstructionAsync(stream, "size",
			[config.OptimalWidth.ToString(), config.OptimalHeight.ToString(), "96"], ct);

		// audio: supported audio MIME types (empty list = no audio)
		var audioMimetypes = config.AudioMimetypes ?? ["audio/L16", "rate=44100", "channels=2"];
		await WriteInstructionAsync(stream, "audio", audioMimetypes.ToArray(), ct);

		// video: no video support
		await WriteInstructionAsync(stream, "video", [], ct);

		// image: supported image MIME types
		await WriteInstructionAsync(stream, "image",
			["image/png", "image/jpeg", "image/webp"], ct);

		// connect: supply parameter values in the order guacd requested them via "args"
		// For each parameter name guacd listed, look it up in config.Parameters (default to empty string)
		string[] connectArgs = argsInstruction.Args
			.Select(paramName => config.Parameters.TryGetValue(paramName, out var val) ? val : string.Empty)
			.ToArray();
		await WriteInstructionAsync(stream, "connect", connectArgs, ct);

		// Step 4: receive "ready" from guacd — contains the connection ID
		GuacamoleInstruction readyInstruction = await ReadInstructionAsync(stream, ct);
		if (readyInstruction.Opcode != "ready")
			throw new InvalidOperationException(
				$"Expected 'ready' instruction from guacd, got '{readyInstruction.Opcode}'.");

		if (readyInstruction.Args.Count == 0)
			throw new InvalidOperationException("guacd 'ready' instruction contained no connection ID.");

		return readyInstruction.Args[0];
	}

	// -------------------------------------------------------------------------
	// Bidirectional proxy loop
	// -------------------------------------------------------------------------

	/// <summary>
	/// Runs the bidirectional proxy loop: forwards Guacamole instruction frames from the
	/// WebSocket client to guacd and vice versa until either side closes.
	///
	/// The WebSocket side sends/receives text frames containing Guacamole instructions.
	/// The TCP side sends/receives raw UTF-8 bytes containing Guacamole instructions.
	/// Both sides use the same instruction format, so frames are forwarded verbatim.
	/// </summary>
	private async Task RunProxyLoopAsync(
		WebSocket clientSocket,
		NetworkStream guacdStream,
		CancellationToken ct)
	{
		using var linkedCts = CancellationTokenSource.CreateLinkedTokenSource(ct);

		Task wsToGuacd = ForwardWebSocketToTcpAsync(clientSocket, guacdStream, linkedCts);
		Task guacdToWs = ForwardTcpToWebSocketAsync(guacdStream, clientSocket, linkedCts);

		// Stop as soon as either direction finishes
		await Task.WhenAny(wsToGuacd, guacdToWs);
		await linkedCts.CancelAsync();

		// Drain the other direction
		await Task.WhenAll(wsToGuacd, guacdToWs);

		// Gracefully close the WebSocket if still open
		await CloseWebSocketAsync(clientSocket, WebSocketCloseStatus.NormalClosure, "Proxy closed.", ct);
	}

	/// <summary>
	/// Reads Guacamole instruction frames from the WebSocket and writes them to the guacd TCP stream.
	/// </summary>
	private async Task ForwardWebSocketToTcpAsync(
		WebSocket ws,
		NetworkStream guacdStream,
		CancellationTokenSource cts)
	{
		var buffer = new byte[BufferSize];
		var memory = new Memory<byte>(buffer);

		try
		{
			while (!cts.Token.IsCancellationRequested)
			{
				// Accumulate a complete WebSocket message (may span multiple frames)
				using var ms = new MemoryStream();
				ValueWebSocketReceiveResult result;

				do
				{
					try
					{
						result = await ws.ReceiveAsync(memory, cts.Token);
					}
					catch (OperationCanceledException)
					{
						return;
					}
					catch (WebSocketException ex)
					{
						logger.LogDebug(ex, "WebSocket closed (client→guacd).");
						await cts.CancelAsync();
						return;
					}

					if (result.MessageType == WebSocketMessageType.Close)
					{
						logger.LogDebug("WebSocket close frame received (client→guacd).");
						await cts.CancelAsync();
						return;
					}

					ms.Write(buffer, 0, result.Count);
				}
				while (!result.EndOfMessage);

				byte[] data = ms.ToArray();
				if (data.Length == 0)
					continue;

				try
				{
					await guacdStream.WriteAsync(data, cts.Token);
					await guacdStream.FlushAsync(cts.Token);
				}
				catch (OperationCanceledException)
				{
					return;
				}
				catch (IOException ex)
				{
					logger.LogDebug(ex, "guacd TCP stream closed (client→guacd).");
					await cts.CancelAsync();
					return;
				}
			}
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Unexpected error in WebSocket→guacd proxy direction.");
			await cts.CancelAsync();
		}
	}

	/// <summary>
	/// Reads Guacamole instruction frames from the guacd TCP stream and sends them to the WebSocket.
	/// Reads complete instructions (up to and including the terminating <c>;</c>) to ensure
	/// each WebSocket text frame contains exactly one complete Guacamole instruction.
	/// </summary>
	private async Task ForwardTcpToWebSocketAsync(
		NetworkStream guacdStream,
		WebSocket ws,
		CancellationTokenSource cts)
	{
		var buffer = new byte[BufferSize];

		try
		{
			while (!cts.Token.IsCancellationRequested)
			{
				// Read a complete Guacamole instruction from the TCP stream.
				// Instructions are terminated by ';'. We accumulate bytes until we see one.
				using var ms = new MemoryStream();
				var instructionComplete = false;

				while (!instructionComplete && !cts.Token.IsCancellationRequested)
				{
					int bytesRead;
					try
					{
						bytesRead = await guacdStream.ReadAsync(buffer, cts.Token);
					}
					catch (OperationCanceledException)
					{
						return;
					}
					catch (IOException ex)
					{
						logger.LogDebug(ex, "guacd TCP stream closed (guacd→client).");
						await cts.CancelAsync();
						return;
					}

					if (bytesRead == 0)
					{
						// guacd closed the connection
						logger.LogDebug("guacd closed the TCP connection.");
						await cts.CancelAsync();
						return;
					}

					ms.Write(buffer, 0, bytesRead);

					// Check if the accumulated data ends with a complete instruction (ends with ';')
					// A single read may contain multiple instructions; we send them all at once.
					byte[] data = ms.ToArray();
					if (data.Length > 0 && data[^1] == (byte)';')
						instructionComplete = true;
				}

				if (!instructionComplete)
					break;

				byte[] instructionBytes = ms.ToArray();

				try
				{
					await ws.SendAsync(
						new ArraySegment<byte>(instructionBytes),
						WebSocketMessageType.Text,
						endOfMessage: true,
						cts.Token);
				}
				catch (OperationCanceledException)
				{
					return;
				}
				catch (WebSocketException ex)
				{
					logger.LogDebug(ex, "WebSocket closed (guacd→client).");
					await cts.CancelAsync();
					return;
				}
			}
		}
		catch (Exception ex)
		{
			logger.LogError(ex, "Unexpected error in guacd→WebSocket proxy direction.");
			await cts.CancelAsync();
		}
	}

	// -------------------------------------------------------------------------
	// Guacamole instruction encoding / decoding
	// -------------------------------------------------------------------------

	/// <summary>
	/// Encodes and writes a Guacamole instruction to the TCP stream.
	///
	/// Format: <c>LENGTH.OPCODE,LENGTH.ARG1,LENGTH.ARG2,...;</c>
	/// </summary>
	private static async Task WriteInstructionAsync(
		NetworkStream stream,
		string opcode,
		string[] args,
		CancellationToken ct)
	{
		var sb = new StringBuilder();

		// Opcode element
		sb.Append(Encoding.UTF8.GetByteCount(opcode));
		sb.Append('.');
		sb.Append(opcode);

		// Argument elements
		foreach (string arg in args)
		{
			sb.Append(',');
			sb.Append(Encoding.UTF8.GetByteCount(arg));
			sb.Append('.');
			sb.Append(arg);
		}

		sb.Append(';');

		byte[] bytes = Encoding.UTF8.GetBytes(sb.ToString());
		await stream.WriteAsync(bytes, ct);
		await stream.FlushAsync(ct);
	}

	/// <summary>
	/// Reads a single complete Guacamole instruction from the TCP stream and parses it.
	///
	/// Reads bytes until a <c>;</c> terminator is found, then parses the instruction
	/// into its opcode and argument list.
	/// </summary>
	private static async Task<GuacamoleInstruction> ReadInstructionAsync(
		NetworkStream stream,
		CancellationToken ct)
	{
		var buffer = new byte[BufferSize];
		using var ms = new MemoryStream();

		// Read until we find the ';' terminator
		while (true)
		{
			int bytesRead = await stream.ReadAsync(buffer, ct);
			if (bytesRead == 0)
				throw new EndOfStreamException("guacd closed the connection during handshake.");

			ms.Write(buffer, 0, bytesRead);

			// Check if we have a complete instruction
			byte[] data = ms.ToArray();
			int semicolonIndex = Array.IndexOf(data, (byte)';');
			if (semicolonIndex < 0) continue;
			// Parse only up to and including the first ';'
			string raw = Encoding.UTF8.GetString(data, 0, semicolonIndex);
			return ParseInstruction(raw);
		}
	}

	/// <summary>
	/// Parses a raw Guacamole instruction string (without the trailing <c>;</c>) into
	/// an opcode and argument list.
	///
	/// Each element has the form <c>LENGTH.VALUE</c>. The length is the UTF-8 byte count
	/// of the value, not the character count.
	/// </summary>
	private static GuacamoleInstruction ParseInstruction(string raw)
	{
		var elements = new List<string>();
		var pos = 0;

		while (pos < raw.Length)
		{
			// Read the length prefix (digits before '.')
			int dotIndex = raw.IndexOf('.', pos);
			if (dotIndex < 0)
				break;

			if (!int.TryParse(raw.AsSpan(pos, dotIndex - pos), out int byteLength))
				throw new FormatException($"Invalid Guacamole instruction element length at position {pos}.");

			// The value starts after the '.' and has byteLength UTF-8 bytes.
			// Since we're working with a decoded string, we need to find the character
			// boundary corresponding to byteLength bytes.
			int valueStart = dotIndex + 1;
			int charCount = GetCharCountForByteLength(raw, valueStart, byteLength);
			string value = raw.Substring(valueStart, charCount);
			elements.Add(value);

			// Advance past the value and the following ',' separator (if any)
			pos = valueStart + charCount;
			if (pos < raw.Length && raw[pos] == ',')
				pos++;
		}

		if (elements.Count == 0)
			throw new FormatException("Empty Guacamole instruction.");

		return new GuacamoleInstruction(elements[0], elements.Skip(1).ToList());
	}

	/// <summary>
	/// Returns the number of characters in <paramref name="s"/> starting at
	/// <paramref name="startIndex"/> that correspond to exactly <paramref name="byteLength"/>
	/// UTF-8 bytes. Used to correctly slice multibyte UTF-8 strings.
	/// </summary>
	private static int GetCharCountForByteLength(string s, int startIndex, int byteLength)
	{
		var bytes = 0;
		var chars = 0;
		while (bytes < byteLength && startIndex + chars < s.Length)
		{
			bytes += Encoding.UTF8.GetByteCount(s, startIndex + chars, 1);
			chars++;
		}
		return chars;
	}

	// -------------------------------------------------------------------------
	// WebSocket helpers
	// -------------------------------------------------------------------------

	/// <summary>
	/// Sends a close frame to the WebSocket if it is still open. Best-effort — swallows exceptions.
	/// </summary>
	private static async Task CloseWebSocketAsync(
		WebSocket ws,
		WebSocketCloseStatus status,
		string description,
		CancellationToken ct)
	{
		if (ws.State is WebSocketState.Open or WebSocketState.CloseReceived)
		{
			try
			{
				using var closeCts = CancellationTokenSource.CreateLinkedTokenSource(ct);
				closeCts.CancelAfter(TimeSpan.FromSeconds(3));
				await ws.CloseAsync(status, description, closeCts.Token);
			}
			catch
			{
				// Ignore — the socket may already be gone
			}
		}
	}

	// -------------------------------------------------------------------------
	// Inner types
	// -------------------------------------------------------------------------

	/// <summary>A parsed Guacamole instruction with its opcode and argument list.</summary>
	private sealed record GuacamoleInstruction(string Opcode, IReadOnlyList<string> Args);
}
