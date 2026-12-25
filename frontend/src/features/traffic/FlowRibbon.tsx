import { routeColor } from "@/lib/routeColor";
import type { Ribbon } from "./flowLayout";

const LANE_WIDTH = 16;
const MAX_LANES = 6;

interface FlowRibbonProps {
  ribbon: Ribbon;
  fromX: number;
  toX: number;
  strength: number;
  dim: boolean;
  onActive: () => void;
}

export function FlowRibbon({ ribbon, fromX, toX, strength, dim, onActive }: FlowRibbonProps) {
  const { fromY, toY, height, state } = ribbon;
  const middle = (fromX + toX) / 2;
  const curve = (offset: number) =>
    `M${fromX} ${fromY + offset}C${middle} ${fromY + offset} ${middle} ${toY + offset} ${toX} ${toY + offset}`;

  if (state !== "healthy" && height < 1) {
    return (
      <path
        d={curve(0)}
        fill="none"
        strokeWidth={1.5}
        strokeDasharray="4 5"
        className={state === "down" ? "stroke-danger" : "stroke-mute"}
        opacity={dim ? 0.25 : 1}
      />
    );
  }

  const outline = `${curve(0)}V${toY + height}C${middle} ${toY + height} ${middle} ${fromY + height} ${fromX} ${fromY + height}Z`;
  const lanes = height < 3 ? 0 : Math.min(MAX_LANES, Math.max(1, Math.round(height / LANE_WIDTH)));

  return (
    <g onPointerEnter={onActive} className="transition-opacity" opacity={dim ? 0.25 : 1}>
      <path d={outline} fill={routeColor(ribbon.index)} opacity={strength} />
      {Array.from({ length: lanes }, (_, lane) => (
        <path
          key={`${ribbon.key}-${lane.toString()}`}
          d={curve(((lane + 0.5) * height) / lanes)}
          fill="none"
          stroke="white"
          strokeWidth={2.5}
          strokeLinecap="round"
          strokeDasharray="0.1 39.9"
          className="pointer-events-none animate-flow motion-reduce:animate-none"
          style={{ animationDelay: `${-lane * 0.37}s` }}
        />
      ))}
    </g>
  );
}
