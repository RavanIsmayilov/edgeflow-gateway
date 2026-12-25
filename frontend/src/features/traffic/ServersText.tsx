import type { TargetTraffic } from "@/api/types";
import { serverState } from "@/lib/server";

export function ServersText({ targets }: { targets: TargetTraffic[] }) {
  const states = targets.map(serverState);
  const healthy = states.filter((state) => state === "healthy").length;
  if (healthy === targets.length) {
    return targets.length === 1 ? "Healthy" : `All ${targets.length} healthy`;
  }
  const text = `${healthy} of ${targets.length} taking traffic`;
  return states.includes("down") ? <span className="font-medium text-danger">{text}</span> : text;
}
