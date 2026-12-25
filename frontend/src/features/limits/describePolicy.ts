import type { CircuitBreaker, Retry } from "@/api/types";
import { formatDuration, formatPercent, plural } from "@/lib/format";

export const SCOPES: Record<string, string> = {
  global: "Everyone together",
  api_key: "Each API key",
  authenticated_subject: "Each signed-in user",
  client_ip: "Each IP address",
};

export function describeBreaker(rule: CircuitBreaker) {
  const share = formatPercent(rule.failure_threshold);
  const window = formatDuration(rule.observation_window_ms);
  const rest = formatDuration(rule.open_duration_ms);
  const successes =
    rule.successes_required === 1 ? "one succeeds" : `${rule.successes_required} in a row succeed`;
  return [
    `Opens when ${share} of at least ${plural(rule.minimum_request_volume, "request")} fail within ${window}.`,
    `After ${rest} it lets a few requests through, and closes again when ${successes}.`,
  ].join(" ");
}

export function describeRetry(rule: Retry) {
  const causes = [
    rule.retry_transport_errors && "a server does not answer",
    rule.retry_statuses?.length && `the answer is ${rule.retry_statuses.join(", ")}`,
  ].filter(Boolean);
  const when = causes.length > 0 ? ` when ${causes.join(" or ")}` : "";
  return `Asks up to ${plural(rule.max_attempts, "time")}${when}. The first wait is ${formatDuration(rule.initial_delay_ms)}, and no wait is longer than ${formatDuration(rule.max_delay_ms)}.`;
}
