const whole = new Intl.NumberFormat("en", { maximumFractionDigits: 0 });
const oneDigit = new Intl.NumberFormat("en", { maximumFractionDigits: 1 });
const percent = new Intl.NumberFormat("en", { style: "percent", maximumFractionDigits: 2 });
const relative = new Intl.RelativeTimeFormat("en", { numeric: "always" });
const clock = new Intl.DateTimeFormat("en-GB", { timeStyle: "medium" });

export const formatRate = (value: number) =>
  value >= 10 ? whole.format(value) : oneDigit.format(value);

export const formatPercent = (value: number) => percent.format(value);

export function formatMs(value: number) {
  if (value >= 10_000) return `${oneDigit.format(value / 1000)} s`;
  if (value < 1) return "under 1 ms";
  return `${whole.format(value)} ms`;
}

export function formatDuration(ms: number) {
  if (ms < 1000) return `${whole.format(ms)} ms`;
  const seconds = ms / 1000;
  return `${oneDigit.format(seconds)} ${seconds === 1 ? "second" : "seconds"}`;
}

export const formatClock = (iso: string) => clock.format(new Date(iso));

export function formatAgo(iso: string, now = Date.now()) {
  const seconds = Math.round((now - Date.parse(iso)) / 1000);
  if (seconds < 5) return "just now";
  if (seconds < 60) return relative.format(-seconds, "second");
  if (seconds < 3600) return relative.format(-Math.round(seconds / 60), "minute");
  return relative.format(-Math.round(seconds / 3600), "hour");
}

export const plural = (count: number, one: string, many = `${one}s`) =>
  `${whole.format(count)} ${count === 1 ? one : many}`;
