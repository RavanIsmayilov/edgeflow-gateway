import { expect, test } from "vitest";
import { formatAgo, formatDuration, formatMs, formatRate, plural } from "./format";

test("numbers are short", () => {
  expect(formatRate(1240.4)).toBe("1,240");
  expect(formatRate(2.54)).toBe("2.5");
  expect(formatMs(0.2)).toBe("under 1 ms");
  expect(formatMs(12_400)).toBe("12.4 s");
  expect(formatDuration(30_000)).toBe("30 seconds");
  expect(plural(1, "route")).toBe("1 route");
});

test("times are relative", () => {
  const now = Date.parse("2026-12-25T10:00:00Z");
  expect(formatAgo("2026-12-25T09:59:58Z", now)).toBe("just now");
  expect(formatAgo("2026-12-25T09:56:00Z", now)).toBe("4 minutes ago");
});
