using System.Net.Http.Json;
using System.Text.Json;
using Microsoft.Extensions.Options;
using Quicksand.Server.Configuration;
using Quicksand.Server.Models.Proxmox;

namespace Quicksand.Server.Services;

/// <summary>
/// Calls the Proxmox REST API (<c>/api2/json/</c>) using the named <c>"proxmox"</c>
/// <see cref="HttpClient"/> registered via <see cref="IHttpClientFactory"/>.
///
/// VM identity is encoded as a Proxmox VM name using
/// <see cref="ProxmoxVmNaming.ToVmName"/> (Base32, no padding, <c>QUICKSAND-</c> prefix).
/// UPID strings are parsed with <see cref="ProxmoxUpid.Parse"/>.
/// </summary>
public sealed class ProxmoxClient(
    IHttpClientFactory httpClientFactory,
    IOptions<AppSettings> settings,
    ILogger<ProxmoxClient> logger)
    : IProxmoxClient
{
    private readonly string _node = settings.Value.ProxmoxNode;

    // Shared JSON options — Proxmox uses camelCase / lowercase property names.
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNameCaseInsensitive = true,
    };

    // -------------------------------------------------------------------------
    // IProxmoxClient implementation
    // -------------------------------------------------------------------------

    /// <inheritdoc/>
    public async Task<(int NewVmid, string Upid)> CloneVmAsync(
        int templateVmid,
        Guid deploymentId,
        CancellationToken ct = default)
    {
        int newVmid = await GetNextVmIdAsync(ct);
        string vmName = ProxmoxVmNaming.ToVmName(deploymentId);

        var payload = new Dictionary<string, string>
        {
            ["newid"] = newVmid.ToString(),
            ["name"] = vmName,
            ["full"] = "0",
        };

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.PostAsync(
            $"nodes/{_node}/qemu/{templateVmid}/clone",
            new FormUrlEncodedContent(payload),
            ct);

        response.EnsureSuccessStatusCode();

        ProxmoxStringResponse result = await response.Content.ReadFromJsonAsync<ProxmoxStringResponse>(JsonOptions, ct)
                                       ?? throw new InvalidOperationException("Proxmox clone response was null.");

        string upid = result.Data
                      ?? throw new InvalidOperationException("Proxmox clone response contained no UPID.");

        logger.LogInformation(
            "Cloned VM {TemplateVmid} → new VMID {NewVmid} for deployment {DeploymentId}",
            templateVmid, newVmid, deploymentId);

        return (newVmid, upid);
    }

    /// <inheritdoc/>
    public async Task<string> StartVmAsync(Guid deploymentId, CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);

        // A VM suspended to RAM reports status=running, qmpstatus=paused and must be
        // resumed, not started — Proxmox rejects status/start on a live QEMU process.
        // Mirrors the Go server's StartVM (internal/proxmox/proxmox.go).
        ProxmoxVmInfo status = await GetVmStatusAsync(vmid, ct);
        bool isPaused =
            string.Equals(status.Status, "running", StringComparison.OrdinalIgnoreCase) &&
            string.Equals(status.QmpStatus, "paused", StringComparison.OrdinalIgnoreCase);

        return await PostVmActionAsync(vmid, isPaused ? "resume" : "start", ct);
    }

    /// <inheritdoc/>
    public async Task<string> StopVmAsync(Guid deploymentId, CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);
        return await PostVmActionAsync(vmid, "stop", ct);
    }

    /// <inheritdoc/>
    public async Task<string> RestartVmAsync(Guid deploymentId, CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);
        return await PostVmActionAsync(vmid, "reset", ct);
    }

    /// <inheritdoc/>
    public async Task<string> SuspendVmAsync(Guid deploymentId, CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);
        return await PostVmActionAsync(vmid, "suspend", ct);
    }

    /// <inheritdoc/>
    public async Task<string> DeleteVmAsync(Guid deploymentId, CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.DeleteAsync(
            $"nodes/{_node}/qemu/{vmid}",
            ct);

        response.EnsureSuccessStatusCode();

        ProxmoxStringResponse result = await response.Content.ReadFromJsonAsync<ProxmoxStringResponse>(JsonOptions, ct)
                                       ?? throw new InvalidOperationException("Proxmox delete response was null.");

        return result.Data
               ?? throw new InvalidOperationException("Proxmox delete response contained no UPID.");
    }

    /// <inheritdoc/>
    public async Task<ProxmoxTaskStatus> GetTaskStatusAsync(string upid, CancellationToken ct = default)
    {
        // UPID format: UPID:{node}:{pid}:{pstart}:{starttime}:{type}:{id}:{user}:
        // The node is embedded in the UPID; we use the configured node for the API path.
        ProxmoxUpidRecord parsed = ProxmoxUpid.Parse(upid);

        // URL-encode the UPID — colons must be percent-encoded for path segments.
        string encodedUpid = Uri.EscapeDataString(upid);

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync(
            $"nodes/{parsed.Node}/tasks/{encodedUpid}/status",
            ct);

        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<ProxmoxTaskStatusRaw>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox task status response was null.");

        ProxmoxTaskStatusRaw raw = wrapper.Data
                                   ?? throw new InvalidOperationException("Proxmox task status data was null.");

        return raw.ToTaskStatus();
    }

    /// <inheritdoc/>
    public async Task<string> GetIpAddressAsync(
        Guid deploymentId,
        string networkInterface,
        CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync(
            $"nodes/{_node}/qemu/{vmid}/agent/network-get-interfaces",
            ct);

        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<ProxmoxAgentNetworkResult>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox agent network response was null.");

        var interfaces = wrapper.Data?.Result
                         ?? throw new InvalidOperationException("Proxmox agent network data was null.");

        ProxmoxAgentNetworkInterface iface = interfaces.FirstOrDefault(i =>
                                                 string.Equals(i.Name, networkInterface,
                                                     StringComparison.OrdinalIgnoreCase))
                                             ?? throw new InvalidOperationException(
                                                 $"Interface '{networkInterface}' not found on VM {vmid}.");

        ProxmoxIpAddress ipv4 = iface.IpAddresses.FirstOrDefault(a =>
                                    string.Equals(a.IpAddressType, "ipv4", StringComparison.OrdinalIgnoreCase))
                                ?? throw new InvalidOperationException(
                                    $"No IPv4 address found on interface '{networkInterface}' of VM {vmid}.");

        return ipv4.IpAddress;
    }

    /// <inheritdoc/>
    public async Task UpdateVmConfigAsync(
        Guid deploymentId,
        string optionName,
        string value,
        CancellationToken ct = default)
    {
        int vmid = await FindVmidAsync(deploymentId, ct);

        var payload = new Dictionary<string, string>
        {
            [optionName] = value,
        };

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.PutAsync(
            $"nodes/{_node}/qemu/{vmid}/config",
            new FormUrlEncodedContent(payload),
            ct);

        response.EnsureSuccessStatusCode();
    }

    /// <inheritdoc/>
    public async Task<List<ProxmoxNetworkInterface>> GetNodeNetworksAsync(
        string? type = null,
        CancellationToken ct = default)
    {
        var url = $"nodes/{_node}/network";
        if (!string.IsNullOrEmpty(type))
            url += $"?type={Uri.EscapeDataString(type)}";

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync(url, ct);
        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<List<ProxmoxNetworkInterface>>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox network list response was null.");

        return wrapper.Data ?? [];
    }

    /// <inheritdoc/>
    public async Task<List<ProxmoxTaskSummary>> GetNodeTasksAsync(
        int limit = 1000,
        CancellationToken ct = default)
    {
        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync(
            $"nodes/{_node}/tasks?source=all&limit={limit}",
            ct);

        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<List<ProxmoxTaskSummary>>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox task list response was null.");

        return wrapper.Data ?? [];
    }

    /// <inheritdoc/>
    public async Task<int> GetNextVmIdAsync(CancellationToken ct = default)
    {
        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync("cluster/nextid", ct);
        response.EnsureSuccessStatusCode();

        ProxmoxStringResponse wrapper = await response.Content
                                            .ReadFromJsonAsync<ProxmoxStringResponse>(JsonOptions, ct)
                                        ?? throw new InvalidOperationException("Proxmox nextid response was null.");

        string raw = wrapper.Data
                     ?? throw new InvalidOperationException("Proxmox nextid data was null.");

        if (!int.TryParse(raw, out int vmid))
            throw new InvalidOperationException($"Proxmox nextid returned non-integer value: '{raw}'.");

        return vmid;
    }

    // -------------------------------------------------------------------------
    // Private helpers
    // -------------------------------------------------------------------------

    /// <summary>Creates a new <see cref="HttpClient"/> from the named <c>"proxmox"</c> factory.</summary>
    private HttpClient CreateClient() => httpClientFactory.CreateClient("proxmox");

    /// <summary>
    /// Lists all VMs on the configured node and returns the VMID of the VM whose name
    /// matches the Base32-encoded deployment UUID.
    /// </summary>
    private async Task<int> FindVmidAsync(Guid deploymentId, CancellationToken ct)
    {
        string expectedName = ProxmoxVmNaming.ToVmName(deploymentId);

        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync($"nodes/{_node}/qemu", ct);
        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<List<ProxmoxVmInfo>>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox VM list response was null.");

        var vms = wrapper.Data ?? [];

        ProxmoxVmInfo vm = vms.FirstOrDefault(v =>
                               string.Equals(v.Name, expectedName, StringComparison.OrdinalIgnoreCase))
                           ?? throw new InvalidOperationException(
                               $"VM '{expectedName}' not found on node '{_node}'.");

        return vm.Vmid;
    }

    /// <summary>
    /// Retrieves the VM's current runtime status (including <c>status</c> and <c>qmpstatus</c>)
    /// from <c>GET /nodes/{node}/qemu/{vmid}/status/current</c>. Used to distinguish a
    /// suspended-to-RAM VM (which must be resumed) from a stopped VM (which must be started).
    /// </summary>
    private async Task<ProxmoxVmInfo> GetVmStatusAsync(int vmid, CancellationToken ct)
    {
        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.GetAsync(
            $"nodes/{_node}/qemu/{vmid}/status/current",
            ct);

        response.EnsureSuccessStatusCode();

        var wrapper = await response.Content
                          .ReadFromJsonAsync<ProxmoxApiResponse<ProxmoxVmInfo>>(JsonOptions, ct)
                      ?? throw new InvalidOperationException("Proxmox status/current response was null.");

        return wrapper.Data
               ?? throw new InvalidOperationException("Proxmox status/current data was null.");
    }

    /// <summary>
    /// Posts a lifecycle action (start, resume, stop, reset, suspend) to the VM status endpoint
    /// and returns the resulting UPID.
    /// </summary>
    private async Task<string> PostVmActionAsync(int vmid, string action, CancellationToken ct)
    {
        HttpClient client = CreateClient();
        using HttpResponseMessage response = await client.PostAsync(
            $"nodes/{_node}/qemu/{vmid}/status/{action}",
            content: null,
            ct);

        response.EnsureSuccessStatusCode();

        ProxmoxStringResponse result = await response.Content.ReadFromJsonAsync<ProxmoxStringResponse>(JsonOptions, ct)
                                       ?? throw new InvalidOperationException($"Proxmox {action} response was null.");

        return result.Data
               ?? throw new InvalidOperationException($"Proxmox {action} response contained no UPID.");
    }
}