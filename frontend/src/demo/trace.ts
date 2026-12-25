import type { GatewayRequest, Step } from "@/api/types";
import type { DemoRoute } from "./shop";

export interface Conditions {
  answering: string[];
  failing: string[];
  authenticated: boolean;
  circuitOpen: boolean;
}

export type Random = () => number;

const pick = <T>(items: T[], random: Random) => items[Math.floor(random() * items.length)] as T;
const round = (value: number) => Math.round(value * 100) / 100;
const quick = (random: Random) => round(0.01 + random() * 0.05);

export function simulateRequest(
  id: number,
  startedAt: number,
  route: DemoRoute,
  conditions: Conditions,
  random: Random,
): GatewayRequest {
  const [method, path] = pick(route.calls, random);
  const limited = route.id === "search" && random() < 0.006;
  const steps = limited
    ? [authStep(conditions, random), limitStep("refused", route, random)]
    : [
        authStep(conditions, random),
        limitStep("passed", route, random),
        ...serverSteps(route, conditions, method, random),
      ];
  const attempts = steps.filter((step) => step.stage === "attempt");
  return {
    id,
    request_id: Math.floor(random() * 2 ** 48)
      .toString(16)
      .padStart(12, "0"),
    started_at: new Date(startedAt).toISOString(),
    route: route.id,
    pool: route.id,
    method,
    path,
    status: limited ? 429 : (attempts.at(-1)?.status ?? lastStatus(steps)),
    duration_ms: round(steps.reduce((sum, step) => sum + step.duration_ms, 0)),
    target: attempts.at(-1)?.target,
    attempts: attempts.length,
    steps,
  };
}

const lastStatus = (steps: Step[]) => (steps.at(-1)?.stage === "circuit" ? 503 : 502);

const authStep = ({ authenticated }: Conditions, random: Random): Step => ({
  stage: "auth",
  outcome: "passed",
  detail: authenticated ? "api_key" : "public",
  duration_ms: quick(random),
});

const limitStep = (outcome: Step["outcome"], route: DemoRoute, random: Random): Step => ({
  stage: "rate_limit",
  outcome,
  detail: route.id === "search" ? "search" : "visitors",
  duration_ms: quick(random),
});

function serverSteps(
  route: DemoRoute,
  { answering, failing, circuitOpen }: Conditions,
  method: string,
  random: Random,
): Step[] {
  const circuit: Step = {
    stage: "circuit",
    outcome: circuitOpen ? "refused" : "passed",
    detail: circuitOpen ? "open" : "closed",
    duration_ms: quick(random),
  };
  if (circuitOpen) return [circuit];
  const first = pick([...answering, ...failing], random);
  if (!failing.includes(first)) return [circuit, answer(route, method, first, random)];
  const refused: Step = {
    stage: "attempt",
    outcome: "failed",
    detail: "connection_refused",
    target: first,
    duration_ms: round(0.4 + random()),
  };
  if (method === "POST" || answering.length === 0) return [circuit, refused];
  return [
    circuit,
    refused,
    { stage: "retry_wait", outcome: "passed", duration_ms: round(50 + random() * 6) },
    answer(route, method, pick(answering, random), random),
  ];
}

function answer(route: DemoRoute, method: string, target: string, random: Random): Step {
  const spread = Math.exp((random() + random() + random() - 1.5) * 0.9);
  return {
    stage: "attempt",
    outcome: "passed",
    target,
    status: method === "POST" ? 201 : 200,
    duration_ms: round(route.latency * spread),
  };
}
