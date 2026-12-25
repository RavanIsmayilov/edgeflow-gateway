import type { TargetTraffic } from "@/api/types";

export type ServerState = "healthy" | "down" | "drained" | "disabled";

export function serverState(target: TargetTraffic): ServerState {
  if (!target.enabled) return "disabled";
  if (target.draining) return "drained";
  return target.healthy ? "healthy" : "down";
}

export const serverStateText: Record<ServerState, string> = {
  healthy: "Healthy",
  down: "Not answering",
  drained: "Traffic stopped",
  disabled: "Turned off",
};
