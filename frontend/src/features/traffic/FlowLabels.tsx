import { Link } from "@tanstack/react-router";
import clsx from "clsx";
import { formatRate } from "@/lib/format";
import { routeColor } from "@/lib/routeColor";
import { serverStateText } from "@/lib/server";
import type { RouteNode, ServerNode } from "./flowLayout";

export function RouteLabel({ node, x }: { node: RouteNode; x: number }) {
  const y = node.slotY + node.slotHeight / 2;
  return (
    <Link to="/requests" search={{ route: node.route.id }} tabIndex={-1}>
      <text textAnchor="end" className="fill-ink text-[15px] font-medium hover:underline">
        <tspan x={x} y={y - 2}>
          {node.route.path}
        </tspan>
        <tspan x={x} dy={16} className="fill-soft text-[13px] font-light">
          {formatRate(node.route.requests_per_second)} a second
        </tspan>
      </text>
    </Link>
  );
}

interface ServerLabelProps {
  node: ServerNode;
  x: number;
  bar: number;
  narrow: boolean;
}

export function ServerLabel({ node, x, bar, narrow }: ServerLabelProps) {
  const middle = node.slotY + node.slotHeight / 2;
  const troubled = node.state !== "healthy";
  const color = node.state === "down" ? "stroke-danger" : "stroke-mute";
  return (
    <g>
      {troubled ? (
        <circle
          cx={x + bar / 2}
          cy={middle}
          r={5}
          strokeWidth={2}
          className={clsx("fill-white", color)}
        />
      ) : (
        <rect
          x={x}
          y={node.y}
          width={bar}
          height={node.height}
          fill={node.owner === null ? "var(--color-route-other)" : routeColor(node.owner)}
        />
      )}
      <text
        x={x + 20}
        y={middle + 5}
        className={clsx(
          "text-[14px]",
          node.state === "down" ? "fill-danger font-medium" : "fill-soft",
        )}
      >
        {node.id}
        {troubled && !narrow && `, ${serverStateText[node.state].toLowerCase()}`}
      </text>
    </g>
  );
}
