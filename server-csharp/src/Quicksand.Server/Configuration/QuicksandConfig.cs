using System.Text.Json.Serialization;

namespace Quicksand.Server.Configuration;

/// <summary>
/// Root runtime configuration object. Loaded from and saved to <c>config.json</c>.
/// This is separate from <see cref="AppSettings"/> — it is runtime-mutable and can be
/// backed up and restored via the admin API without restarting the server.
/// </summary>
public class QuicksandConfig
{
	[JsonPropertyName("networks")]
	public NetworkConfig Networks { get; set; } = new();

	[JsonPropertyName("deployments")]
	public DeploymentConfig Deployments { get; set; } = new();
}

/// <summary>
/// Network configuration: management, isolated, internet, and custom networks.
/// </summary>
public class NetworkConfig
{
	[JsonPropertyName("management")]
	public ManagementNetworkConfig Management { get; set; } = new();

	[JsonPropertyName("isolated")]
	public IsolatedNetworkConfig Isolated { get; set; } = new();

	[JsonPropertyName("internet")]
	public InternetNetworkConfig Internet { get; set; } = new();

	[JsonPropertyName("custom")]
	public List<CustomNetwork> Custom { get; set; } = [];
}

/// <summary>
/// Management network configuration — the bridge used for VM management traffic.
/// </summary>
public class ManagementNetworkConfig
{
	[JsonPropertyName("bridge")]
	public string Bridge { get; set; } = string.Empty;

	[JsonPropertyName("ip")]
	public string Ip { get; set; } = string.Empty;
}

/// <summary>
/// Isolated network configuration — VMs on this network have no external connectivity.
/// </summary>
public class IsolatedNetworkConfig
{
	[JsonPropertyName("enabled")]
	public bool Enabled { get; set; }
}

/// <summary>
/// Internet network configuration — VMs on this network have outbound internet access.
/// </summary>
public class InternetNetworkConfig
{
	[JsonPropertyName("enabled")]
	public bool Enabled { get; set; }

	[JsonPropertyName("bridge")]
	public string Bridge { get; set; } = string.Empty;
}

/// <summary>
/// A user-defined custom network backed by a specific Proxmox bridge.
/// </summary>
public class CustomNetwork
{
	[JsonPropertyName("id")]
	public string Id { get; set; } = string.Empty;

	[JsonPropertyName("name")]
	public string Name { get; set; } = string.Empty;

	[JsonPropertyName("bridge")]
	public string Bridge { get; set; } = string.Empty;

	[JsonPropertyName("enabled")]
	public bool Enabled { get; set; }
}

/// <summary>
/// Deployment lifecycle configuration — automatic suspend and destroy timers.
/// </summary>
public class DeploymentConfig
{
	[JsonPropertyName("cleanup")]
	public CleanupConfig Cleanup { get; set; } = new();
}

/// <summary>
/// Automatic cleanup timers for idle deployments.
/// </summary>
public class CleanupConfig
{
	/// <summary>Suspend the deployment after this many seconds of inactivity (0 = disabled).</summary>
	[JsonPropertyName("suspendAfter")]
	public uint SuspendAfter { get; set; }

	/// <summary>Destroy the deployment after this many seconds of inactivity (0 = disabled).</summary>
	[JsonPropertyName("destroyAfter")]
	public uint DestroyAfter { get; set; }
}
