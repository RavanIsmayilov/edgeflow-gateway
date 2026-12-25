import clsx from "clsx";
import { useDraining } from "@/api/queries";
import type { TargetTraffic } from "@/api/types";
import { Button } from "@/components/Button";
import { formatRate } from "@/lib/format";
import { serverState, serverStateText } from "@/lib/server";

interface ServerRowProps {
  pool: string;
  server: TargetTraffic;
  color: string;
  share: number;
}

export function ServerRow({ pool, server, color, share }: ServerRowProps) {
  const draining = useDraining();
  const state = serverState(server);
  return (
    <li className="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 py-2 sm:grid-cols-[130px_130px_1fr_60px_auto]">
      <span className="font-normal">{server.id}</span>
      <span
        className={clsx(
          "max-sm:order-3",
          state === "down" ? "font-medium text-danger" : "text-soft",
        )}
      >
        {serverStateText[state]}
      </span>
      <span className="h-2 overflow-hidden rounded-xs bg-wash max-sm:hidden">
        <span
          className="block h-full rounded-xs transition-[width] duration-700"
          style={{ width: `${share * 100}%`, background: color }}
        />
      </span>
      <span className="text-right tabular-nums max-sm:order-4">
        {formatRate(server.requests_per_second)}
      </span>
      <Button
        variant="secondary"
        className="w-32 py-1.5 text-[14px]"
        disabled={draining.isPending || !server.enabled}
        onClick={() => draining.mutate({ pool, target: server.id, draining: !server.draining })}
      >
        {server.draining ? "Resume traffic" : "Stop traffic"}
      </Button>
    </li>
  );
}
