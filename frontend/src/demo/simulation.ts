import type { EventKind, GatewayEvent, GatewayRequest } from "@/api/types";
import { DEMO_ROUTES, type DemoRoute, UNSTABLE_SERVER } from "./shop";
import { type Random, simulateRequest } from "./trace";

export const HISTORY = 900;
const SAMPLES_PER_SECOND = 7;
const OUTAGE = { firstAt: 300, every: 360, lasts: 300, noticedAfter: 6 };

export interface RouteSecond {
  requests: number;
  errors: number;
  limited: number;
  p95: number;
  servers: Record<string, number>;
}

export type Second = Record<string, RouteSecond>;

export class Simulation {
  readonly seconds: Second[] = [];
  readonly requests: GatewayRequest[] = [];
  readonly problems: GatewayRequest[] = [];
  readonly events: GatewayEvent[] = [];
  readonly drained = new Set<string>();
  version = 14;
  private readonly start: number;
  private readonly random: Random;
  private second = 0;
  private lastId = 0;

  constructor(now: number, random: Random = Math.random) {
    this.start = Math.floor(now / 1000) - HISTORY;
    this.random = random;
    this.advance(now);
  }

  advance(now: number) {
    const target = Math.floor(now / 1000) - this.start;
    this.second = Math.max(this.second, target - HISTORY);
    while (this.second < target) this.tick();
  }

  kept() {
    const oldest = this.requests.at(-1)?.id ?? 0;
    return [...this.requests, ...this.problems.filter((request) => request.id < oldest)];
  }

  isHealthy(server: string) {
    return server !== UNSTABLE_SERVER || this.outageAge() < OUTAGE.noticedAfter;
  }

  availableServers(route: DemoRoute) {
    return route.servers.filter((server) => this.isHealthy(server) && !this.drained.has(server));
  }

  circuitOpen(route: DemoRoute) {
    return this.availableServers(route).length === 0;
  }

  emit(kind: EventKind, subject: Partial<GatewayEvent> = {}) {
    const at = new Date((this.start + this.second) * 1000).toISOString();
    this.events.unshift({ id: ++this.lastId, at, kind, ...subject });
    this.events.length = Math.min(this.events.length, 30);
  }

  private outageAge() {
    const age = (this.second - OUTAGE.firstAt) % OUTAGE.every;
    return age >= 0 && age < OUTAGE.lasts ? age : -1;
  }

  private tick() {
    this.second++;
    this.emitOutage();
    const second: Second = {};
    for (const route of DEMO_ROUTES) second[route.id] = this.routeSecond(route);
    this.seconds.push(second);
    if (this.seconds.length > HISTORY) this.seconds.shift();
    for (let i = 0; i < SAMPLES_PER_SECOND; i++) this.sampleRequest(i);
  }

  private emitOutage() {
    const subject = { pool: "payments", target: UNSTABLE_SERVER };
    const age = this.outageAge();
    if (age === OUTAGE.noticedAfter) {
      this.emit("target_down", { ...subject, detail: "transport failed" });
    }
    if (
      this.second > OUTAGE.firstAt &&
      (this.second - OUTAGE.firstAt) % OUTAGE.every === OUTAGE.lasts
    ) {
      this.emit("target_up", subject);
    }
    if (this.second % 210 === 45) {
      this.emit("limit_reached", { route: "search", detail: "search" });
    }
  }

  private failingServers(servers: string[]) {
    return servers.filter((server) => server === UNSTABLE_SERVER && this.outageAge() >= 0);
  }

  private routeSecond(route: DemoRoute): RouteSecond {
    const wave =
      Math.sin(this.second / 160 + route.rate) * 0.17 + Math.sin(this.second / 37) * 0.07;
    const requests = Math.round(route.rate * (1 + wave + (this.random() - 0.5) * 0.08));
    const servers = this.availableServers(route);
    const failing = this.failingServers(servers).length;
    const errorShare = servers.length === 0 ? 1 : (failing / servers.length) * 0.5;
    return {
      requests,
      errors: Math.round(requests * errorShare) + (this.random() < route.rate / 9000 ? 1 : 0),
      limited: route.id === "search" ? Math.round(requests * 0.01 * this.random()) : 0,
      p95: route.latency * (2.1 + this.random() * 0.4),
      servers: Object.fromEntries(servers.map((id) => [id, requests / servers.length])),
    };
  }

  private sampleRequest(index: number) {
    const route = weightedRoute(this.random());
    const servers = this.availableServers(route);
    const failing = this.failingServers(servers);
    const startedAt = (this.start + this.second - 1 + index / SAMPLES_PER_SECOND) * 1000;
    const request = simulateRequest(
      ++this.lastId,
      startedAt,
      route,
      {
        answering: servers.filter((server) => !failing.includes(server)),
        failing,
        authenticated: !["catalog", "search"].includes(route.id),
        circuitOpen: servers.length === 0,
      },
      this.random,
    );
    keep(this.requests, request, 300);
    if (request.status >= 500 || request.attempts > 1) keep(this.problems, request, 100);
  }
}

function weightedRoute(roll: number): DemoRoute {
  const total = DEMO_ROUTES.reduce((sum, route) => sum + route.rate, 0);
  let left = roll * total;
  for (const route of DEMO_ROUTES) {
    left -= route.rate;
    if (left <= 0) return route;
  }
  return DEMO_ROUTES[0] as DemoRoute;
}

function keep<T>(list: T[], item: T, limit: number) {
  list.unshift(item);
  if (list.length > limit) list.pop();
}
