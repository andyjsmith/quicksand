namespace Quicksand.Server.Configuration;

/// <summary>
/// Strongly-typed application settings bound from appsettings.json and environment variable overrides.
/// </summary>
public class AppSettings
{
    public const string SectionName = "AppSettings";

    /// <summary>The address the server listens on (e.g., "0.0.0.0:8080").</summary>
    public string ListenAddr { get; set; } = string.Empty;

    /// <summary>Base URL of the Proxmox API (e.g., "https://proxmox.example.com:8006").</summary>
    public string ProxmoxApi { get; set; } = string.Empty;

    /// <summary>Proxmox node name (e.g., "pve").</summary>
    public string ProxmoxNode { get; set; } = string.Empty;

    /// <summary>Proxmox API token ID (e.g., "user@pam!tokenname").</summary>
    public string ProxmoxTokenId { get; set; } = string.Empty;

    /// <summary>Proxmox API token secret (UUID).</summary>
    public string ProxmoxSecret { get; set; } = string.Empty;

    /// <summary>Address of the guacd daemon (e.g., "localhost:4822").</summary>
    public string GuacdAddr { get; set; } = string.Empty;

    /// <summary>PostgreSQL connection string.</summary>
    public string PostgresUri { get; set; } = string.Empty;

    /// <summary>Runtime environment: "development" or "production".</summary>
    public string Environment { get; set; } = "production";

    /// <summary>
    /// When true, TLS certificate verification is bypassed for Proxmox API calls.
    /// Should only be used in development/lab environments.
    /// </summary>
    public bool IgnoreProxmoxTls { get; set; } = false;
}
