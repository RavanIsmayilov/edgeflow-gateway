import clsx from "clsx";
import type { Step } from "@/api/types";
import { formatMs } from "@/lib/format";
import { describeStep } from "./describeStep";

export function TraceStep({ step, last }: { step: Step; last: boolean }) {
  const { title, detail } = describeStep(step);
  const passed = step.outcome === "passed";
  return (
    <li className="relative flex gap-3.5 pb-5 last:pb-0">
      {!last && <span className="absolute top-3 bottom-[-6px] left-[5px] w-0.5 bg-line" />}
      <span
        className={clsx(
          "relative mt-1.5 size-3 shrink-0 rounded-full border-2",
          passed ? "border-accent bg-white" : "border-danger bg-danger",
        )}
      />
      <div className="min-w-0 flex-1">
        <p className={clsx("font-normal", !passed && "text-danger")}>{title}</p>
        {detail && <p className="text-[14px] text-mute">{detail}</p>}
      </div>
      <span className="text-[14px] whitespace-nowrap text-soft tabular-nums">
        {formatMs(step.duration_ms)}
      </span>
    </li>
  );
}
