using Quicksand.Server.Models.Proxmox;

namespace Quicksand.Server.Services;

/// <summary>
/// Abstraction over the Proxmox REST API (<c>/api2/json/</c>).
/// All operations are scoped to the single Proxmox node configured in
/// <see cref="Quicksand.Server.Configuration.AppSettings.ProxmoxNode"/>.
/// </summary>
public interface IProxmoxClient
{
	/// <summary>
	/// Clones a template VM to create a new deployment VM.
	/// </summary>
	/// <param name="templateVmid">The VMID of the source template.</param>
	/// <param name="deploymentId">The deployment UUID; used to derive the new VM name via
	/// <see cref="ProxmoxVmNaming.ToVmName"/>.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>
	/// A tuple of the new VM's VMID and the UPID string of the clone task.
	/// </returns>
	Task<(int NewVmid, string Upid)> CloneVmAsync(int templateVmid, Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Starts (or resumes) the VM associated with the given deployment.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The UPID string of the start task.</returns>
	Task<string> StartVmAsync(Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Stops the VM associated with the given deployment.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The UPID string of the stop task.</returns>
	Task<string> StopVmAsync(Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Resets (hard-restarts) the VM associated with the given deployment.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The UPID string of the reset task.</returns>
	Task<string> RestartVmAsync(Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Suspends (pauses) the VM associated with the given deployment.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The UPID string of the suspend task.</returns>
	Task<string> SuspendVmAsync(Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Deletes the VM associated with the given deployment.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The UPID string of the delete task.</returns>
	Task<string> DeleteVmAsync(Guid deploymentId, CancellationToken ct = default);

	/// <summary>
	/// Retrieves the current status of a Proxmox task identified by its UPID.
	/// </summary>
	/// <param name="upid">The raw UPID string.</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>A <see cref="ProxmoxTaskStatus"/> describing the task's current state.</returns>
	Task<ProxmoxTaskStatus> GetTaskStatusAsync(string upid, CancellationToken ct = default);

	/// <summary>
	/// Resolves the IPv4 address of the VM associated with the given deployment by querying
	/// the QEMU guest agent for its network interfaces.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="networkInterface">
	/// The name of the network interface inside the VM (e.g. <c>"eth0"</c>).
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The IPv4 address string.</returns>
	Task<string> GetIpAddressAsync(Guid deploymentId, string networkInterface, CancellationToken ct = default);

	/// <summary>
	/// Updates a single VM configuration option (e.g. network bridge assignment).
	/// </summary>
	/// <param name="deploymentId">The deployment UUID.</param>
	/// <param name="optionName">The Proxmox config option name (e.g. <c>"net9"</c>).</param>
	/// <param name="value">The new value for the option.</param>
	/// <param name="ct">Cancellation token.</param>
	Task UpdateVmConfigAsync(Guid deploymentId, string optionName, string value, CancellationToken ct = default);

	/// <summary>
	/// Lists the network interfaces available on the configured Proxmox node.
	/// </summary>
	/// <param name="type">
	/// Optional interface type filter (e.g. <c>"any_bridge"</c>). Pass <c>null</c> to
	/// return all interface types.
	/// </param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>A list of <see cref="ProxmoxNetworkInterface"/> entries.</returns>
	Task<List<ProxmoxNetworkInterface>> GetNodeNetworksAsync(string? type = null, CancellationToken ct = default);

	/// <summary>
	/// Lists recent tasks on the configured Proxmox node.
	/// </summary>
	/// <param name="limit">Maximum number of task entries to return (default 1000).</param>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>A list of <see cref="ProxmoxTaskSummary"/> entries.</returns>
	Task<List<ProxmoxTaskSummary>> GetNodeTasksAsync(int limit = 1000, CancellationToken ct = default);

	/// <summary>
	/// Retrieves the next available VMID from the Proxmox cluster.
	/// </summary>
	/// <param name="ct">Cancellation token.</param>
	/// <returns>The next free VMID integer.</returns>
	Task<int> GetNextVmIdAsync(CancellationToken ct = default);
}
