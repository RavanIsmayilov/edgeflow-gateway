import { line } from "d3-shape";

const HEIGHT = 28;
const INSET = 3;

interface SparklineProps {
  values: number[];
  slots: number;
  color: string;
  label: string;
  width?: number;
}

export function Sparkline({ values, slots, color, label, width = 260 }: SparklineProps) {
  const top = Math.max(...values, 1) * 1.15;
  const start = slots - values.length;
  const path = line<number>()
    .x((_, index) => INSET + ((start + index) / Math.max(slots - 1, 1)) * (width - INSET * 2))
    .y((value) => HEIGHT - INSET - (value / top) * (HEIGHT - INSET * 2))(values);
  return (
    <svg width={width} height={HEIGHT} role="img" aria-label={label}>
      <path
        d={path ?? undefined}
        fill="none"
        stroke={color}
        strokeWidth={2}
        strokeLinejoin="round"
        strokeLinecap="round"
      />
    </svg>
  );
}
