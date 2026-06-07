namespace Quicksand.Server.Services;

/// <summary>
/// Provides deterministic, reversible encoding of deployment <see cref="Guid"/> values as
/// Proxmox VM names, and the inverse decoding operation.
///
/// Encoding: UUID bytes → Base32 (RFC 4648, no padding) → prepend <c>QUICKSAND-</c> prefix.
/// This keeps VM names within Proxmox's alphanumeric naming constraints while allowing any
/// deployment to be identified directly from its VM name without a separate lookup table.
/// </summary>
public static class ProxmoxVmNaming
{
	private const string Prefix = "QUICKSAND-";
	private const string Base32Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";

	/// <summary>
	/// Encodes a deployment <see cref="Guid"/> as a Proxmox VM name.
	/// </summary>
	/// <param name="deploymentId">The deployment UUID to encode.</param>
	/// <returns>
	/// A string of the form <c>QUICKSAND-{BASE32}</c> where <c>{BASE32}</c> is the
	/// Base32-encoded (no padding) representation of the UUID's 16 bytes.
	/// </returns>
	public static string ToVmName(Guid deploymentId)
	{
		byte[] bytes = deploymentId.ToByteArray();
		string encoded = Base32Encode(bytes);
		return Prefix + encoded;
	}

	/// <summary>
	/// Decodes a Proxmox VM name back to the original deployment <see cref="Guid"/>.
	/// </summary>
	/// <param name="vmName">
	/// A VM name previously produced by <see cref="ToVmName"/>. Must start with
	/// <c>QUICKSAND-</c>.
	/// </param>
	/// <returns>The original deployment <see cref="Guid"/>.</returns>
	/// <exception cref="FormatException">
	/// Thrown when <paramref name="vmName"/> does not start with the expected prefix or
	/// the Base32 payload cannot be decoded to exactly 16 bytes.
	/// </exception>
	public static Guid FromVmName(string vmName)
	{
		if (!vmName.StartsWith(Prefix, StringComparison.OrdinalIgnoreCase))
		{
			throw new FormatException(
				$"VM name '{vmName}' does not start with the expected prefix '{Prefix}'.");
		}

		string encoded = vmName[Prefix.Length..].ToUpperInvariant();
		byte[] bytes = Base32Decode(encoded);

		if (bytes.Length != 16)
		{
			throw new FormatException(
				$"Decoded VM name '{vmName}' produced {bytes.Length} bytes; expected 16.");
		}

		return new Guid(bytes);
	}

	// -------------------------------------------------------------------------
	// Base32 helpers (RFC 4648, no padding)
	// -------------------------------------------------------------------------

	private static string Base32Encode(byte[] data)
	{
		if (data.Length == 0)
			return string.Empty;

		// Each Base32 character encodes 5 bits. We accumulate bits in a buffer and
		// emit a character every time we have at least 5 bits available.
		var result = new char[(data.Length * 8 + 4) / 5]; // ceil(bits / 5)
		var buffer = 0;
		var bitsLeft = 0;
		var index = 0;

		foreach (byte b in data)
		{
			buffer = (buffer << 8) | b;
			bitsLeft += 8;

			while (bitsLeft >= 5)
			{
				bitsLeft -= 5;
				result[index++] = Base32Alphabet[(buffer >> bitsLeft) & 0x1F];
			}
		}

		// Emit any remaining bits (padded with zeros on the right).
		if (bitsLeft > 0)
			result[index++] = Base32Alphabet[(buffer << (5 - bitsLeft)) & 0x1F];

		return new string(result, 0, index);
	}

	private static byte[] Base32Decode(string encoded)
	{
		if (encoded.Length == 0)
			return [];

		// Each Base32 character contributes 5 bits; 8 bits make one output byte.
		var result = new byte[encoded.Length * 5 / 8];
		var buffer = 0;
		var bitsLeft = 0;
		var index = 0;

		foreach (char c in encoded)
		{
			int value = Base32Alphabet.IndexOf(c);
			if (value < 0)
				throw new FormatException(
					$"Invalid Base32 character '{c}' in encoded string '{encoded}'.");

			buffer = (buffer << 5) | value;
			bitsLeft += 5;

			if (bitsLeft < 8) continue;
			bitsLeft -= 8;
			result[index++] = (byte)((buffer >> bitsLeft) & 0xFF);
		}

		return result;
	}
}
