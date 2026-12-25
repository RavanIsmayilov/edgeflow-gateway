import type { Circuit, Gateway, Point, Rates, RouteTraffic } from "@/api/types";
import { DEMO_CONFIG, DEMO_POLICIES, DEMO_ROUTES, type DemoRoute } from "./shop";
import { type RouteSecond, type Second, Simulation } from "./simulation";

const sum = (values: number[]) => values.reduce((total, value) => total + value, 0);
const share = (part: number, whole: number) => (whole === 0 ? 0 : part / whole);

function rates(seconds: RouteSecond[]): Rates {
  const requests = sum(seconds.map((second) => second.requests));
  const p95 = share(sum(seconds.map((second) => second.p95 * second.requests)), requests);
  return {
    requests_per_second: share(requests, seconds.length),
    error_rate: share(sum(seconds.map((second) => second.errors)), requests),
    limited_per_second: share(sum(seconds.map((second) => second.limited)), seconds.length),
    p50_ms: p95 / 2.2,
    p95_ms: p95,
  };
}

const ofRoute = (seconds: Second[], id: string) => seconds.flatMap((second) => second[id] ?? []);

function routeTraffic(simulation: Simulation, route: DemoRoute, seconds: Second[]): RouteTraffic {
  const own = ofRoute(seconds, route.id);
  return {
    ...rates(own),
    id: route.id,
    path: `/${route.id}`,
    pool: route.id,
    circuit: simulation.circuitOpen(route) ? "open" : "closed",
    targets: route.servers.map((id) => ({
      id,
      enabled: true,
      healthy: simulation.isHealthy(id),
      draining: simulation.drained.has(id),
      active_requests: 0,
      requests_per_second: share(sum(own.map((second) => second.servers[id] ?? 0)), own.length),
      failure_rate: 0,
    })),
  };
}

function points(simulation: Simulation, route: string, window: number, step: number): Point[] {
  const seconds = simulation.seconds.slice(-window);
  const now = Date.now();
  return Array.from({ length: Math.floor(seconds.length / step) }, (_, index) => ({
    at: new Date(now - (seconds.length - index * step) * 1000).toISOString(),
    ...rates(ofRoute(seconds.slice(index * step, (index + 1) * step), route)),
  }));
}

export function createDemoGateway(): Gateway {
  const simulation = new Simulation(Date.now());
  const live = async <T>(read: () => T): Promise<T> => {
    simulation.advance(Date.now());
    return read();
  };

  return {
    traffic: (window) =>
      live(() => {
        const seconds = simulation.seconds.slice(-Math.min(window, 6));
        const routes = DEMO_ROUTES.map((route) => routeTraffic(simulation, route, seconds));
        const targets = routes.flatMap((route) => route.targets);
        const combined = seconds.map((second) => {
          const all = Object.values(second);
          const requests = sum(all.map((route) => route.requests));
          return {
            requests,
            errors: sum(all.map((route) => route.errors)),
            limited: sum(all.map((route) => route.limited)),
            p95: share(sum(all.map((route) => route.p95 * route.requests)), requests),
            servers: {},
          };
        });
        return {
          ...rates(combined),
          version: simulation.version,
          window_seconds: window,
          targets_healthy: targets.filter((target) => target.healthy && !target.draining).length,
          targets_total: targets.length,
          unmatched_per_second: 0,
          routes,
        };
      }),
    series: (window, step) =>
      live(() => ({
        step_seconds: step,
        routes: Object.fromEntries(
          DEMO_ROUTES.map(({ id }) => [id, points(simulation, id, window, step)]),
        ),
      })),
    requests: ({ route, problems }) =>
      live(() =>
        simulation
          .kept()
          .filter((request) => !route || request.route === route)
          .filter((request) => !problems || request.status >= 400 || request.attempts > 1)
          .slice(0, 60),
      ),
    request: (id) =>
      live(() => {
        const found = simulation.kept().find((request) => request.id === id);
        if (!found) throw new Error("This request is no longer kept");
        return found;
      }),
    events: () => live(() => [...simulation.events]),
    routes: async () => DEMO_CONFIG,
    policies: async () => DEMO_POLICIES,
    circuits: () =>
      live(() =>
        DEMO_ROUTES.map((route): Circuit => {
          const recent = ofRoute(simulation.seconds.slice(-30), route.id);
          const open = simulation.circuitOpen(route);
          return {
            id: `default:${route.id}`,
            route: route.id,
            state: open ? "open" : "closed",
            events: open ? 0 : sum(recent.map((second) => second.requests)),
            failures: open ? 0 : sum(recent.map((second) => second.errors)),
            retry_in_ms: open ? 10_000 - (Date.now() % 10_000) : 0,
          };
        }),
      ),
    drain: (pool, target) =>
      live(() => {
        simulation.drained.add(target);
        simulation.emit("target_drained", { pool, target });
      }),
    reactivate: (pool, target) =>
      live(() => {
        simulation.drained.delete(target);
        simulation.emit("target_reactivated", { pool, target });
      }),
    reload: () =>
      live(() => {
        simulation.drained.clear();
        simulation.version++;
        simulation.emit("reload_succeeded", { detail: String(simulation.version) });
      }),
  };
}
