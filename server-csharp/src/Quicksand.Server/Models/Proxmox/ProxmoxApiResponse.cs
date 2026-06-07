using System.Text.Json.Serialization;

namespace Quicksand.Server.Models.Proxmox;

/// <summary>
/// Generic wrapper for all Proxmox REST API responses.
/// Every response from <c>/api2/json/</c> is enveloped in a JSON object with a single
/// <c>"data"</c> key whose value is the actual payload.
/// </summary>
/// <typeparam name="T">The type of the <c>data</c> payload.</typeparam>
internal sealed class ProxmoxApiResponse<T>
{
	[JsonPropertyName("data")]
	public T? Data { get; init; }
}

/// <summary>
/// Wrapper for Proxmox API responses that return a plain string value (e.g. a UPID or a
/// next-VM-ID integer encoded as a string).
/// </summary>
internal sealed class ProxmoxStringResponse
{
	[JsonPropertyName("data")]
	public string? Data { get; init; }
}

/// <summary>
/// Wrapper for Proxmox API responses that return a plain integer value (e.g. next VM ID).
/// </summary>
internal sealed class ProxmoxIntResponse
{
	[JsonPropertyName("data")]
	public int Data { get; init; }
}
