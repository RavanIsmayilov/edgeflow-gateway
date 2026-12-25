import { expect, test } from "vitest";
import { DEMO_ROUTES } from "./shop";
import { HISTORY, Simulation } from "./simulation";

const START = 1_800_000_000_000;

test("starts with a full history and one server down", () => {
  const simulation = new Simulation(START);
  expect(simulation.seconds).toHaveLength(HISTORY);
  expect(simulation.isHealthy("payments-2")).toBe(false);
  expect(simulation.events.some((event) => event.kind === "target_down")).toBe(true);
});

test("the server comes back after a while", () => {
  const simulation = new Simulation(START);
  simulation.advance(START + 61_000);
  expect(simulation.isHealthy("payments-2")).toBe(true);
  expect(simulation.events[0]?.kind).toBe("target_up");
});

test("a drained server gets no traffic", () => {
  const simulation = new Simulation(START);
  simulation.drained.add("catalog-1");
  simulation.advance(START + 1000);
  const servers = simulation.seconds.at(-1)?.catalog?.servers ?? {};
  expect(Object.keys(servers)).toEqual(["catalog-2", "catalog-3"]);
});

test("a route without servers opens its circuit", () => {
  const simulation = new Simulation(START);
  const search = DEMO_ROUTES.find((route) => route.id === "search");
  for (const server of search?.servers ?? []) simulation.drained.add(server);
  simulation.advance(START + 20_000);
  const refused = simulation.requests.find((request) => request.status === 503);
  expect(refused?.steps?.at(-1)).toMatchObject({ stage: "circuit", outcome: "refused" });
});

test("a long pause in the tab does not replay every second", () => {
  const simulation = new Simulation(START);
  simulation.advance(START + 86_400_000);
  expect(simulation.seconds).toHaveLength(HISTORY);
});
