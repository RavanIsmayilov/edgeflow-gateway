import type { CircuitState } from "@/api/types";

const TEXT: Record<CircuitState, string> = {
  closed: "Closed",
  half_open: "Testing",
  open: "Open, no traffic",
};

export function CircuitText({ state }: { state: CircuitState }) {
  return (
    <span className={state === "closed" ? undefined : "font-medium text-danger"}>
      {TEXT[state]}
    </span>
  );
}
