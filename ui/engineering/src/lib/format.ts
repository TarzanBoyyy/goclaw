// Convert an ISO timestamp to a short relative-time label.
// Mirrors the cadence used elsewhere in goclaw: 1m, 23m, 4h, 3d, 2w.
export function timeAgo(iso?: string | null, now: Date = new Date()): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return "";
  const diffMs = now.getTime() - t;
  if (diffMs < 0) return "now";
  const sec = Math.floor(diffMs / 1000);
  if (sec < 60) return `${sec}s`;
  const min = Math.floor(sec / 60);
  if (min < 60) return `${min}m`;
  const hr = Math.floor(min / 60);
  if (hr < 24) return `${hr}h`;
  const day = Math.floor(hr / 24);
  if (day < 7) return `${day}d`;
  const week = Math.floor(day / 7);
  if (week < 5) return `${week}w`;
  const month = Math.floor(day / 30);
  if (month < 12) return `${month}mo`;
  return `${Math.floor(day / 365)}y`;
}

/** Build owner initials from a free-form display string. Falls back to "?". */
export function initialsOf(input?: string | null): string {
  if (!input) return "?";
  const cleaned = input.replace(/[^A-Za-z0-9 ]/g, " ").trim();
  if (!cleaned) return "?";
  const parts = cleaned.split(/\s+/);
  if (parts.length === 1) return parts[0]!.slice(0, 2).toUpperCase();
  return (parts[0]![0]! + parts[1]![0]!).toUpperCase();
}

/** Format a UUID for display by truncating to the first segment. */
export function shortId(id?: string | null): string {
  if (!id) return "";
  const idx = id.indexOf("-");
  return idx > 0 ? id.slice(0, idx) : id.slice(0, 8);
}
