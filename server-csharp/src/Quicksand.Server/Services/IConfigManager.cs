using Quicksand.Server.Configuration;

namespace Quicksand.Server.Services;

/// <summary>
/// Thread-safe manager for the runtime configuration stored in <c>config.json</c>.
/// This configuration is separate from <c>appsettings.json</c> — it is mutable at runtime
/// and can be backed up and restored via the admin API without restarting the server.
/// </summary>
public interface IConfigManager
{
	/// <summary>
	/// Returns the current configuration.
	/// </summary>
	/// <exception cref="InvalidOperationException">
	/// Thrown if <see cref="LoadAsync"/> has not been called successfully yet.
	/// </exception>
	QuicksandConfig Get();

	/// <summary>
	/// Applies <paramref name="setter"/> to the current configuration in a thread-safe manner.
	/// </summary>
	/// <param name="setter">An action that mutates the current <see cref="QuicksandConfig"/>.</param>
	void Update(Action<QuicksandConfig> setter);

	/// <summary>
	/// Replaces the current configuration with <paramref name="config"/> in a thread-safe manner.
	/// </summary>
	void Set(QuicksandConfig config);

	/// <summary>
	/// Reads and deserializes the JSON file at <paramref name="filename"/> into the current configuration.
	/// </summary>
	Task LoadAsync(string filename, CancellationToken ct = default);

	/// <summary>
	/// Serializes the current configuration to JSON and writes it to <paramref name="filename"/>.
	/// </summary>
	Task SaveAsync(string filename, CancellationToken ct = default);

	/// <summary>
	/// Returns the <see cref="CustomNetwork"/> with the matching <paramref name="id"/>,
	/// or <c>null</c> if no such network exists.
	/// </summary>
	CustomNetwork? GetCustomNetwork(string id);

	/// <summary>
	/// Returns <c>true</c> if a custom network with <paramref name="id"/> exists and is enabled;
	/// <c>false</c> otherwise.
	/// </summary>
	bool ValidateNetwork(string id);
}
