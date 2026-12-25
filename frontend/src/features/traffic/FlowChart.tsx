import { useMemo, useState } from "react";
import type { RouteTraffic } from "@/api/types";
import { formatRate } from "@/lib/format";
import { routeColor } from "@/lib/routeColor";
import { useWidth } from "@/lib/useWidth";
import { RouteLabel, ServerLabel } from "./FlowLabels";
import { FlowRibbon } from "./FlowRibbon";
import { FlowTooltip } from "./FlowTooltip";
import { type FlowLayout, layoutFlow } from "./flowLayout";

const BAR = 8;
const NARROW = 720;

const columns = (width: number) =>
  width < NARROW
    ? { source: 0, route: width * 0.46, server: width - 104 }
    : { source: 150, route: width * 0.47, server: width - 210 };

interface FlowChartProps {
  routes: RouteTraffic[];
  active: string | null;
  onActive: (route: string | null) => void;
}

export function FlowChart({ routes, active, onActive }: FlowChartProps) {
  const [ref, width] = useWidth<HTMLElement>();
  const [pointer, setPointer] = useState<{ x: number; y: number } | null>(null);
  const layout = useMemo(() => layoutFlow(routes), [routes]);
  const activeRoute = routes.find((route) => route.id === active);

  return (
    <figure
      ref={ref}
      aria-label="Traffic from visitors to servers"
      className="relative"
      style={{ height: layout.height }}
      onPointerMove={(event) => {
        const box = event.currentTarget.getBoundingClientRect();
        setPointer({ x: event.clientX - box.left, y: event.clientY - box.top });
      }}
      onPointerLeave={() => {
        setPointer(null);
        onActive(null);
      }}
    >
      {width > 0 && <Drawing layout={layout} width={width} active={active} onActive={onActive} />}
      {activeRoute && pointer && (
        <FlowTooltip route={activeRoute} pointer={pointer} width={width} />
      )}
    </figure>
  );
}

interface DrawingProps {
  layout: FlowLayout;
  width: number;
  active: string | null;
  onActive: (route: string | null) => void;
}

function Drawing({ layout, width, active, onActive }: DrawingProps) {
  const x = columns(width);
  const narrow = width < NARROW;
  const total = layout.routes.reduce((sum, node) => sum + node.route.requests_per_second, 0);
  const isDim = (index: number) => active !== null && layout.routes[index]?.route.id !== active;
  const activate = (index: number) => onActive(layout.routes[index]?.route.id ?? null);

  return (
    <svg width={width} height={layout.height} className="block" aria-hidden="true">
      {layout.sourceRibbons.map((ribbon) => (
        <FlowRibbon
          key={ribbon.key}
          ribbon={ribbon}
          fromX={x.source + BAR}
          toX={x.route}
          strength={0.4}
          dim={isDim(ribbon.index)}
          onActive={() => activate(ribbon.index)}
        />
      ))}
      {layout.serverRibbons.map((ribbon) => (
        <FlowRibbon
          key={ribbon.key}
          ribbon={ribbon}
          fromX={x.route + BAR}
          toX={x.server}
          strength={0.26}
          dim={isDim(ribbon.index)}
          onActive={() => activate(ribbon.index)}
        />
      ))}
      <rect
        x={x.source}
        y={layout.source.y}
        width={BAR}
        height={layout.source.height}
        className="fill-ink"
      />
      {!narrow && (
        <text x={x.source - 14} textAnchor="end" className="fill-ink text-[15px] font-medium">
          <tspan x={x.source - 14} y={layout.height / 2 - 2}>
            All visitors
          </tspan>
          <tspan x={x.source - 14} dy={18} className="fill-soft text-[13px] font-light">
            {formatRate(total)} a second
          </tspan>
        </text>
      )}
      {layout.routes.map((node) => (
        <g key={node.route.id}>
          <rect
            x={x.route}
            y={node.y}
            width={BAR}
            height={node.height}
            fill={routeColor(node.index)}
          />
          <RouteLabel node={node} x={x.route - 12} />
        </g>
      ))}
      {layout.servers.map((node) => (
        <ServerLabel key={node.key} node={node} x={x.server} bar={BAR} narrow={narrow} />
      ))}
    </svg>
  );
}
