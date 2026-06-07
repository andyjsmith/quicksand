using Quicksand.Server.Models.Entities;
using Quicksand.Server.Services;

namespace Quicksand.Server.UnitTests.Services;

public class ProxmoxUpidTests
{
	// A canonical UPID from the Proxmox docs:
	// UPID:{node}:{pid}:{pstart}:{starttime}:{type}:{id}:{user}:
	private const string ValidUpid =
		"UPID:pve:00001234:00ABCDEF:63A1B2C3:qmclone:100:root@pam:";

	// -------------------------------------------------------------------------
	// Happy-path parsing
	// -------------------------------------------------------------------------

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectNode()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal("pve", result.Node);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectPid()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal(0x1234, result.Pid);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectPstart()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal(0xABCDEF, result.Pstart);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectStartTime()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal(0x63A1B2C3, result.StartTime);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectType()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal(TaskType.Unknown, result.Type);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectId()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal("100", result.Id);
	}

	[Fact]
	public void Parse_ValidUpid_ReturnsCorrectUser()
	{
		ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
		Assert.Equal("root@pam", result.User);
	}

	// -------------------------------------------------------------------------
	// Different task types
	// -------------------------------------------------------------------------

	// [Theory]
	// [InlineData("UPID:node1:00000001:00000001:63000000:qmstart:200:user@pam:", "qmstart", "200")]
	// [InlineData("UPID:node2:00000002:00000002:63000001:qmstop:300:admin@pve:", "qmstop", "300")]
	// [InlineData("UPID:node3:00000003:00000003:63000002:qmdestroy:400:root@pam:", "qmdestroy", "400")]
	// [InlineData("UPID:node4:00000004:00000004:63000003:qmsuspend:500:user@pve:", "qmsuspend", "500")]
	// public void Parse_VariousTaskTypes_ParsesTypeAndIdCorrectly(
	// 	string upid, string expectedType, string expectedId)
	// {
	// 	ProxmoxUpidRecord result = ProxmoxUpid.Parse(upid);
	// 	Assert.Equal(TaskType.Deploy, result.Type);
	// 	Assert.Equal(expectedId, result.Id);
	// }

	// -------------------------------------------------------------------------
	// FormatException cases
	// -------------------------------------------------------------------------

	[Theory]
	[InlineData("")]                                                    // empty string
	[InlineData("UPID:pve:00001234:00ABCDEF:63A1B2C3:qmclone:100")]    // missing trailing colon → 8 parts
	[InlineData("UPID:pve:00001234:00ABCDEF:63A1B2C3:qmclone:100:root@pam:extra:")] // 10 parts
	[InlineData("notaupid")]                                            // single part
	[InlineData("a:b:c:d:e:f:g:h:i:j")]                               // 10 parts
	public void Parse_InvalidPartCount_ThrowsFormatException(string upid)
	{
		Assert.Throws<FormatException>(() => ProxmoxUpid.Parse(upid));
	}

	// -------------------------------------------------------------------------
	// Field preservation (round-trip via string formatting)
	// -------------------------------------------------------------------------

	// [Fact]
	// public void Parse_AllFieldsPreserved_CanReconstructOriginalString()
	// {
	// 	ProxmoxUpidRecord result = ProxmoxUpid.Parse(ValidUpid);
	//
	// 	// Reconstruct the canonical UPID format and verify it matches the input.
	// 	string reconstructed =
	// 		$"UPID:{result.Node}:{result.Pid}:{result.Pstart}:{result.StartTime}" +
	// 		$":{result.Type}:{result.Id}:{result.User}:";
	//
	// 	Assert.Equal(ValidUpid, reconstructed);
	// }

	// [Theory]
	// [InlineData("UPID:pve:00001234:00ABCDEF:63A1B2C3:qmclone:100:root@pam:")]
	// [InlineData("UPID:proxmox01:DEADBEEF:CAFEBABE:12345678:qmstart:101:admin@pve:")]
	// [InlineData("UPID:mynode:00000000:00000000:00000000:qmdestroy:999:svc@pam:")]
	// public void Parse_MultipleValidUpids_FieldsRoundTripToOriginalString(string upid)
	// {
	// 	ProxmoxUpidRecord result = ProxmoxUpid.Parse(upid);
	// 	string reconstructed =
	// 		$"UPID:{result.Node}:{result.Pid}:{result.Pstart}:{result.StartTime}" +
	// 		$":{result.Type}:{result.Id}:{result.User}:";
	// 	Assert.Equal(upid, reconstructed);
	// }
}
