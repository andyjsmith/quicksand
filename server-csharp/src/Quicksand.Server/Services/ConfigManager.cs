using System.Text.Json;
using Quicksand.Server.Configuration;

namespace Quicksand.Server.Services;

/// <summary>
/// Thread-safe implementation of <see cref="IConfigManager"/> that reads and writes
/// <c>config.json</c> using <see cref="System.Text.Json"/>.
///
/// Concurrent reads are allowed simultaneously; writes acquire an exclusive lock via
/// <see cref="ReaderWriterLockSlim"/>. <see cref="Get"/> throws
/// <see cref="InvalidOperationException"/> if called before <see cref="LoadAsync"/> succeeds.
/// </summary>
public sealed class ConfigManager : IConfigManager, IDisposable
{
	private static readonly JsonSerializerOptions JsonOptions = new()
	{
		WriteIndented = true,
		PropertyNameCaseInsensitive = true,
	};

	private readonly ReaderWriterLockSlim _lock = new(LockRecursionPolicy.NoRecursion);
	private QuicksandConfig? _config;

	/// <inheritdoc/>
	/// <exception cref="InvalidOperationException">
	/// Thrown when <see cref="LoadAsync"/> has not been called successfully yet.
	/// </exception>
	public QuicksandConfig Get()
	{
		_lock.EnterReadLock();
		try
		{
			if (_config is null)
				throw new InvalidOperationException(
					"Configuration has not been loaded. Call LoadAsync before accessing the configuration.");

			return _config;
		}
		finally
		{
			_lock.ExitReadLock();
		}
	}

	/// <inheritdoc/>
	public void Update(Action<QuicksandConfig> setter)
	{
		_lock.EnterWriteLock();
		try
		{
			if (_config is null)
				throw new InvalidOperationException(
					"Configuration has not been loaded. Call LoadAsync before updating the configuration.");

			setter(_config);
		}
		finally
		{
			_lock.ExitWriteLock();
		}
	}

	/// <inheritdoc/>
	public void Set(QuicksandConfig config)
	{
		_lock.EnterWriteLock();
		try
		{
			_config = config;
		}
		finally
		{
			_lock.ExitWriteLock();
		}
	}

	/// <inheritdoc/>
	public async Task LoadAsync(string filename, CancellationToken ct = default)
	{
		string json = await File.ReadAllTextAsync(filename, ct);

		if (string.IsNullOrWhiteSpace(json))
			throw new InvalidOperationException($"Configuration file '{filename}' is empty.");

		QuicksandConfig loaded = JsonSerializer.Deserialize<QuicksandConfig>(json, JsonOptions)
		                         ?? throw new InvalidOperationException(
			                         $"Failed to deserialize configuration from '{filename}': result was null.");

		_lock.EnterWriteLock();
		try
		{
			_config = loaded;
		}
		finally
		{
			_lock.ExitWriteLock();
		}
	}

	/// <inheritdoc/>
	public async Task SaveAsync(string filename, CancellationToken ct = default)
	{
		_lock.EnterReadLock();
		QuicksandConfig snapshot;
		try
		{
			// Take a snapshot under the read lock so the write is done outside the lock.
			snapshot = _config ?? throw new InvalidOperationException(
				"Configuration has not been loaded. Call LoadAsync before saving.");
		}
		finally
		{
			_lock.ExitReadLock();
		}

		string json = JsonSerializer.Serialize(snapshot, JsonOptions);
		await File.WriteAllTextAsync(filename, json, ct);
	}

	/// <inheritdoc/>
	public CustomNetwork? GetCustomNetwork(string id)
	{
		QuicksandConfig config = Get();
		return config.Networks.Custom.FirstOrDefault(n => n.Id == id);
	}

	/// <inheritdoc/>
	public bool ValidateNetwork(string id)
	{
		if (id is "internet" or "isolated")
			return true;

		CustomNetwork? network = GetCustomNetwork(id);
		return network is { Enabled: true };
	}

	/// <inheritdoc/>
	public void Dispose() => _lock.Dispose();
}
