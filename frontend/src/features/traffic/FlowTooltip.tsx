import type { RouteTraffic } from "@/api/types";
import { formatMs, formatPercent, formatRate } from "@/lib/format";

const WIDTH = 210;

interface FlowTooltipProps {
  route: RouteTraffic;
  pointer: { x: number; y: number };
  width: number;
}

export function FlowTooltip({ route, pointer, width }: FlowTooltipProps) {
  const left = pointer.x + WIDTH + 24 > width ? pointer.x - WIDTH - 16 : pointer.x + 16;
  const rows = [
    ["Requests a second", formatRate(route.requests_per_second)],
    ["95% answered within", formatMs(route.p95_ms)],
    ["Errors", formatPercent(route.error_rate)],
  ];
  return (
    <div
      className="pointer-events-none absolute z-10 rounded-lg bg-ink px-4 py-3 text-[13px] text-white"
      style={{ left: Math.max(0, left), top: pointer.y + 12, width: WIDTH }}
    >
      <p className="mb-1 text-[15px] font-medium">{route.path}</p>
      <dl>
        {rows.map(([name, value]) => (
          <div key={name} className="flex justify-between gap-3">
            <dt>{name}</dt>
            <dd className="font-medium tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}
