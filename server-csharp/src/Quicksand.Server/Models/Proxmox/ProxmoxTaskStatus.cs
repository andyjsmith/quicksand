using System.Text.Json.Serialization;

namespace Quicksand.Server.Models.Proxmox;

/// <summary>
/// Represents the status of a Proxmox asynchronous task identified by a UPID.
/// </summary>
/// <param name="Upid">The raw UPID string for this task.</param>
/// <param name="IsCompleted">Whether the task has finished (successfully or not).</param>
/// <param name="IsRunning">Whether the task is currently executing.</param>
/// <param name="IsSuccessful">Whether the task completed with a successful outcome.</param>
/// <param name="IsFailed">Whether the task completed with a failure outcome.</param>
public record ProxmoxTaskStatus(
	string Upid,
	bool IsCompleted,
	bool IsRunning,
	bool IsSuccessful,
	bool IsFailed);

/// <summary>
/// Raw Proxmox task status response from <c>GET /nodes/{node}/tasks/{upid}/status</c>.
/// </summary>
internal sealed class ProxmoxTaskStatusRaw
{
	[JsonPropertyName("upid")]
	public string Upid { get; init; } = string.Empty;

	/// <summary>
	/// Task status string. Known values: <c>"running"</c>, <c>"stopped"</c>.
	/// </summary>
	[JsonPropertyName("status")]
	public string Status { get; init; } = string.Empty;

	/// <summary>
	/// Exit code / result string. Known values: <c>"OK"</c> (success), or an error message.
	/// Only present when <see cref="Status"/> is <c>"stopped"</c>.
	/// </summary>
	[JsonPropertyName("exitstatus")]
	public string? ExitStatus { get; init; }

	/// <summary>Maps this raw response to the public <see cref="ProxmoxTaskStatus"/> record.</summary>
	public ProxmoxTaskStatus ToTaskStatus()
	{
		bool isRunning = string.Equals(Status, "running", StringComparison.OrdinalIgnoreCase);
		bool isCompleted = !isRunning;
		bool isSuccessful = isCompleted && string.Equals(ExitStatus, "OK", StringComparison.OrdinalIgnoreCase);
		bool isFailed = isCompleted && !isSuccessful;

		return new ProxmoxTaskStatus(Upid, isCompleted, isRunning, isSuccessful, isFailed);
	}
}

/// <summary>
/// Summary entry returned by <c>GET /nodes/{node}/tasks</c>.
/// </summary>
public sealed class ProxmoxTaskSummary
{
	[JsonPropertyName("upid")]
	public string Upid { get; init; } = string.Empty;

	/// <summary>
	/// Task status string. Known values: <c>"OK"</c>, <c>"RUNNING"</c>, or an error message.
	/// </summary>
	[JsonPropertyName("status")]
	public string Status { get; init; } = string.Empty;

	/// <summary>Task type string, e.g. <c>"qmclone"</c>, <c>"qmstart"</c>.</summary>
	[JsonPropertyName("type")]
	public string Type { get; init; } = string.Empty;
}
