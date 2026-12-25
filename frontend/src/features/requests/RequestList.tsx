import clsx from "clsx";
import type { GatewayRequest } from "@/api/types";
import { formatClock, formatMs } from "@/lib/format";

const COLUMNS =
  "grid grid-cols-[44px_1fr_72px] items-center gap-x-3 px-4 sm:grid-cols-[76px_44px_56px_1fr_110px_84px] sm:px-6";

interface RequestListProps {
  requests: GatewayRequest[];
  selected: number | undefined;
  onSelect: (id: number) => void;
}

export function RequestList({ requests, selected, onSelect }: RequestListProps) {
  return (
    <div className="tabular-nums">
      <div className={clsx(COLUMNS, "pb-2 text-[13px] font-normal text-mute")}>
        <span className="max-sm:hidden">Time</span>
        <span>Status</span>
        <span className="max-sm:hidden">Method</span>
        <span>Path</span>
        <span className="max-sm:hidden">Server</span>
        <span className="text-right">Time taken</span>
      </div>
      <div className="max-h-[560px] overflow-y-auto">
        {requests.map((request) => (
          <button
            key={request.id}
            type="button"
            aria-pressed={request.id === selected}
            onClick={() => onSelect(request.id)}
            className={clsx(
              COLUMNS,
              "h-10 w-full border-t border-line text-left -outline-offset-2 hover:bg-wash aria-pressed:bg-accent-wash",
            )}
          >
            <span className="text-mute max-sm:hidden">{formatClock(request.started_at)}</span>
            <StatusCode status={request.status} />
            <span className="text-mute max-sm:hidden">{request.method}</span>
            <span className="truncate font-normal">{request.path}</span>
            <span className="truncate text-soft max-sm:hidden">{request.target ?? "None"}</span>
            <span className="text-right">{formatMs(request.duration_ms)}</span>
          </button>
        ))}
      </div>
    </div>
  );
}

export function StatusCode({ status }: { status: number }) {
  return (
    <span
      className={clsx(
        "font-medium",
        status >= 500 && "text-danger",
        status >= 400 && status < 500 && "text-warn",
      )}
    >
      {status}
    </span>
  );
}
