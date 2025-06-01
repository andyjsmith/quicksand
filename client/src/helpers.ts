/**
 * Converts a time delta in milliseconds to a human-readable string.
 *
 * @param {number} milliseconds - The time delta in milliseconds. Negative values
 *                                represent future times, while positive values
 *                                represent past times.
 * @returns {string} A human-readable string representing the time delta.
 */
export function timeAgo(milliseconds: number) {
  // Define the time units in milliseconds
  const units = [
    { name: "year", ms: 365 * 24 * 60 * 60 * 1000 },
    { name: "month", ms: 30 * 24 * 60 * 60 * 1000 },
    { name: "week", ms: 7 * 24 * 60 * 60 * 1000 },
    { name: "day", ms: 24 * 60 * 60 * 1000 },
    { name: "hour", ms: 60 * 60 * 1000 },
    { name: "minute", ms: 60 * 1000 },
    { name: "second", ms: 1000 }
  ];

  // Determine the absolute value of milliseconds to handle negative values
  const absMs = Math.abs(milliseconds);

  // If within 10 seconds, return "just now"
  if (absMs < 10000) {
    return milliseconds < 0 ? "in a few seconds" : "just now";
  }

  // Find the appropriate time unit
  for (const unit of units) {
    const count = Math.floor(absMs / unit.ms);
    if (count >= 1) {
      const unitName = count === 1 ? unit.name : unit.name + "s";
      return milliseconds < 0 ? `in ${count} ${unitName}` : `${count} ${unitName} ago`;
    }
  }
}

/**
 * Format bytes as human-readable text.
 *
 * @param bytes Number of bytes.
 * @param si True to use metric (SI) units, aka powers of 1000. False to use
 *           binary (IEC), aka powers of 1024.
 * @param dp Number of decimal places to display.
 *
 * @return Formatted string.
 */
export function humanFileSize(bytes: number, si = false, dp = 1) {
  const thresh = si ? 1000 : 1024;

  if (Math.abs(bytes) < thresh) {
    return bytes + " B";
  }

  const units = si
    ? ["kB", "MB", "GB", "TB", "PB", "EB", "ZB", "YB"]
    : ["KiB", "MiB", "GiB", "TiB", "PiB", "EiB", "ZiB", "YiB"];
  let u = -1;
  const r = 10 ** dp;

  do {
    bytes /= thresh;
    ++u;
  } while (Math.round(Math.abs(bytes) * r) / r >= thresh && u < units.length - 1);


  return bytes.toFixed(dp) + " " + units[u];
}