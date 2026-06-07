using Quicksand.Server.Models.Entities;

namespace Quicksand.Server.Services;

/// <summary>
/// Represents a parsed Proxmox Universal Process ID (UPID).
/// </summary>
/// <param name="Node">The Proxmox node name (e.g. <c>pve</c>).</param>
/// <param name="Pid">The process ID of the task worker.</param>
/// <param name="Pstart">The process start time (hex-encoded epoch seconds).</param>
/// <param name="StartTime">The task start time (hex-encoded epoch seconds).</param>
/// <param name="Type">The task type string (e.g. <c>qmclone</c>, <c>qmstart</c>).</param>
/// <param name="Id">The task subject identifier (e.g. VM ID or storage name).</param>
/// <param name="User">The Proxmox user that initiated the task (e.g. <c>root@pam</c>).</param>
public record ProxmoxUpidRecord(
	string Node,
	long Pid,
	long Pstart,
	long StartTime,
	TaskType Type,
	string Id,
	string User);

/// <summary>
/// Provides parsing of Proxmox Universal Process ID (UPID) strings.
///
/// A UPID is a colon-delimited string with exactly 9 parts:
/// <code>UPID:{node}:{pid}:{pstart}:{starttime}:{type}:{id}:{user}:</code>
///
/// Example: <c>UPID:pve:00001234:00ABCDEF:63A1B2C3:qmclone:100:root@pam:</c>
/// </summary>
public static class ProxmoxUpid
{
	private const int ExpectedPartCount = 9;

	/// <summary>
	/// Parses a UPID string into its constituent fields.
	/// </summary>
	/// <param name="upid">The raw UPID string from the Proxmox API.</param>
	/// <returns>A <see cref="ProxmoxUpidRecord"/> containing the parsed fields.</returns>
	/// <exception cref="FormatException">
	/// Thrown when <paramref name="upid"/> does not contain exactly 9 colon-delimited parts.
	/// </exception>
	public static ProxmoxUpidRecord Parse(string upid)
	{
		// UPIDs are colon-delimited and always end with a trailing colon, producing an
		// empty string as the last element when split. The canonical format is:
		//   UPID:{node}:{pid}:{pstart}:{starttime}:{type}:{id}:{user}:
		// Splitting on ':' yields exactly 9 parts (the last being an empty string).
		string[] parts = upid.Split(':');

		if (parts.Length != ExpectedPartCount)
			throw new FormatException(
				$"Invalid UPID '{upid}': expected {ExpectedPartCount} colon-delimited parts " +
				$"but found {parts.Length}.");

		// parts[0] = "UPID" (literal prefix)
		// parts[1] = node
		var pid = Convert.ToInt64(parts[2], 16);
		var pstart = Convert.ToInt64(parts[3], 16);
		var startTime = Convert.ToInt64(parts[4], 16);
		bool success = Enum.TryParse(parts[5], out TaskType type);
		if (!success)
		{
			type = TaskType.Unknown;
		}
		// parts[6] = id
		// parts[7] = user
		// parts[8] = "" (trailing colon produces empty final element)
		return new ProxmoxUpidRecord(
			Node: parts[1],
			Pid: pid,
			Pstart: pstart,
			StartTime: startTime,
			Type: type,
			Id: parts[6],
			User: parts[7]);
	}
}
