using Quicksand.Server.Services;

namespace Quicksand.Server.UnitTests.Services;

public class ProxmoxVmNamingTests
{
	// -------------------------------------------------------------------------
	// ToVmName
	// -------------------------------------------------------------------------

	[Fact]
	public void ToVmName_StartsWithPrefix()
	{
		string name = ProxmoxVmNaming.ToVmName(Guid.NewGuid());
		Assert.StartsWith("QUICKSAND-", name);
	}

	[Fact]
	public void ToVmName_EmptyGuid_ProducesConsistentResult()
	{
		string name = ProxmoxVmNaming.ToVmName(Guid.Empty);
		Assert.StartsWith("QUICKSAND-", name);
		// Empty GUID = 16 zero bytes → all Base32 chars are 'A'
		// 16 bytes × 8 bits = 128 bits; ceil(128 / 5) = 26 Base32 chars (no padding)
		Assert.Equal("QUICKSAND-AAAAAAAAAAAAAAAAAAAAAAAAAA", name);
	}

	[Fact]
	public void ToVmName_SameGuid_ProducesSameResult()
	{
		Guid id = Guid.Parse("550e8400-e29b-41d4-a716-446655440000");
		Assert.Equal(ProxmoxVmNaming.ToVmName(id), ProxmoxVmNaming.ToVmName(id));
	}

	[Fact]
	public void ToVmName_DifferentGuids_ProduceDifferentResults()
	{
		string a = ProxmoxVmNaming.ToVmName(Guid.Parse("550e8400-e29b-41d4-a716-446655440000"));
		string b = ProxmoxVmNaming.ToVmName(Guid.Parse("550e8400-e29b-41d4-a716-446655440001"));
		Assert.NotEqual(a, b);
	}

	[Fact]
	public void ToVmName_ContainsOnlyValidCharacters()
	{
		string name = ProxmoxVmNaming.ToVmName(Guid.NewGuid());
		// After the prefix, only uppercase Base32 chars (A-Z, 2-7) are valid.
		string payload = name["QUICKSAND-".Length..];
		Assert.All(payload, c => Assert.True(
			(c >= 'A' && c <= 'Z') || (c >= '2' && c <= '7'),
			$"Unexpected character '{c}' in Base32 payload"));
	}

	// -------------------------------------------------------------------------
	// FromVmName
	// -------------------------------------------------------------------------

	[Fact]
	public void FromVmName_MissingPrefix_ThrowsFormatException()
	{
		Assert.Throws<FormatException>(() => ProxmoxVmNaming.FromVmName("NOTQUICKSAND-AAAA"));
	}

	[Fact]
	public void FromVmName_InvalidBase32Char_ThrowsFormatException()
	{
		// '1' is not a valid Base32 character in RFC 4648
		Assert.Throws<FormatException>(() => ProxmoxVmNaming.FromVmName("QUICKSAND-1AAAAAAAAAAAAAAAAAAAAAAAAAAAA"));
	}

	// -------------------------------------------------------------------------
	// Round-trip: FromVmName(ToVmName(guid)) == guid
	// -------------------------------------------------------------------------

	[Theory]
	[InlineData("00000000-0000-0000-0000-000000000000")]
	[InlineData("550e8400-e29b-41d4-a716-446655440000")]
	[InlineData("6ba7b810-9dad-11d1-80b4-00c04fd430c8")]
	[InlineData("ffffffff-ffff-ffff-ffff-ffffffffffff")]
	[InlineData("a8098c1a-f86e-11da-bd1a-00112444be1e")]
	public void RoundTrip_ToVmName_ThenFromVmName_ReturnsOriginalGuid(string guidString)
	{
		Guid original = Guid.Parse(guidString);
		string vmName = ProxmoxVmNaming.ToVmName(original);
		Guid recovered = ProxmoxVmNaming.FromVmName(vmName);
		Assert.Equal(original, recovered);
	}

	[Fact]
	public void RoundTrip_RandomGuids_AllRoundTrip()
	{
		// Run 100 random GUIDs through the round-trip to give broad coverage.
		for (var i = 0; i < 100; i++)
		{
			var original = Guid.NewGuid();
			Guid recovered = ProxmoxVmNaming.FromVmName(ProxmoxVmNaming.ToVmName(original));
			Assert.Equal(original, recovered);
		}
	}
}
