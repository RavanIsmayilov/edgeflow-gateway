import { expect, test } from "vitest";
import type { RouteTraffic, TargetTraffic } from "@/api/types";
import { layoutFlow } from "./flowLayout";

const target = (id: string, rate: number, healthy = true): TargetTraffic => ({
  id,
  healthy,
  enabled: true,
  draining: false,
  active_requests: 0,
  requests_per_second: rate,
  failure_rate: 0,
});

const route = (id: string, pool: string, targets: TargetTraffic[]): RouteTraffic => ({
  id,
  pool,
  path: `/${id}`,
  targets,
  requests_per_second: targets.reduce((sum, item) => sum + item.requests_per_second, 0),
  error_rate: 0,
  limited_per_second: 0,
  p50_ms: 1,
  p95_ms: 2,
});

test("everything fits and nothing overlaps", () => {
  const layout = layoutFlow([
    route("a", "a", [target("a1", 900), target("a2", 900)]),
    route("b", "b", [target("b1", 1)]),
    route("c", "c", [target("c1", 0, false), target("c2", 30)]),
  ]);
  for (const column of [layout.routes, layout.servers]) {
    column.forEach((node, index) => {
      const next = column[index + 1];
      const bottom = node.slotY + node.slotHeight;
      expect(node.slotY).toBeGreaterThanOrEqual(-0.01);
      expect(bottom).toBeLessThanOrEqual((next?.slotY ?? layout.height) + 0.01);
    });
  }
});

test("bars keep the proportions of the traffic", () => {
  const { routes } = layoutFlow([
    route("a", "a", [target("a1", 300)]),
    route("b", "b", [target("b1", 100)]),
  ]);
  expect((routes[0]?.height ?? 0) / (routes[1]?.height ?? 1)).toBeCloseTo(3);
});

test("a server shared by two routes appears once and has no route colour", () => {
  const { servers, serverRibbons } = layoutFlow([
    route("a", "app", [target("one", 60)]),
    route("b", "app", [target("one", 40)]),
  ]);
  expect(servers).toHaveLength(1);
  expect(servers[0]?.owner).toBeNull();
  expect(serverRibbons[1]?.toY).toBeCloseTo(
    (serverRibbons[0]?.toY ?? 0) + (serverRibbons[0]?.height ?? 0),
  );
});

test("no traffic gives a drawing without broken numbers", () => {
  const layout = layoutFlow([route("a", "a", [target("a1", 0)])]);
  expect(JSON.stringify(layout)).not.toContain("null,");
  expect(layout.routes[0]?.height).toBe(0);
});
