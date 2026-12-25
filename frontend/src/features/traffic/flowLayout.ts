import type { RouteTraffic } from "@/api/types";
import { type ServerState, serverState } from "@/lib/server";

const ROUTE_SLOT = 38;
const SERVER_SLOT = 21;
const ROUTE_GAP = 10;
const SERVER_GAP = 3;
const SERVICE_GAP = 11;
const MIN_HEIGHT = 360;

export interface Node {
  y: number;
  height: number;
  slotY: number;
  slotHeight: number;
}

export interface RouteNode extends Node {
  index: number;
  route: RouteTraffic;
  sourceY: number;
}

export interface ServerNode extends Node {
  key: string;
  id: string;
  state: ServerState;
  owner: number | null;
}

export interface Ribbon {
  key: string;
  index: number;
  fromY: number;
  toY: number;
  height: number;
  state: ServerState;
}

export interface FlowLayout {
  height: number;
  source: Node;
  routes: RouteNode[];
  servers: ServerNode[];
  sourceRibbons: Ribbon[];
  serverRibbons: Ribbon[];
}

interface Server {
  key: string;
  id: string;
  pool: string;
  state: ServerState;
  rate: number;
  routes: number[];
}

export function layoutFlow(routes: RouteTraffic[]): FlowLayout {
  const servers = collectServers(routes);
  const height = Math.max(MIN_HEIGHT, routesHeight(routes, 0), serversHeight(servers, 0));
  const scale = fitScale(
    height,
    (value) => Math.max(routesHeight(routes, value), serversHeight(servers, value)),
    routes,
  );
  const routeNodes = placeRoutes(routes, scale, height);
  const serverNodes = placeServers(servers, scale, height);
  const total = routes.reduce((sum, route) => sum + route.requests_per_second, 0) * scale;
  return {
    height,
    source: { y: (height - total) / 2, height: total, slotY: 0, slotHeight: height },
    routes: routeNodes,
    servers: serverNodes,
    sourceRibbons: routeNodes.map((node) => ({
      key: node.route.id,
      index: node.index,
      fromY: node.sourceY,
      toY: node.y,
      height: node.height,
      state: "healthy",
    })),
    serverRibbons: connectServers(routeNodes, serverNodes, scale),
  };
}

function collectServers(routes: RouteTraffic[]): Server[] {
  const servers = new Map<string, Server>();
  routes.forEach((route, index) => {
    for (const target of route.targets) {
      const key = `${route.pool}/${target.id}`;
      const known = servers.get(key);
      if (known) {
        known.rate += target.requests_per_second;
        known.routes.push(index);
        continue;
      }
      servers.set(key, {
        key,
        id: target.id,
        pool: route.pool,
        state: serverState(target),
        rate: target.requests_per_second,
        routes: [index],
      });
    }
  });
  return [...servers.values()];
}

const routeSlot = (route: RouteTraffic, scale: number) =>
  Math.max(route.requests_per_second * scale, ROUTE_SLOT);

const serverSlot = (server: Server, scale: number) => Math.max(server.rate * scale, SERVER_SLOT);

const serverGap = (server: Server, next: Server | undefined) => {
  if (!next) return 0;
  return next.pool === server.pool ? SERVER_GAP : SERVICE_GAP;
};

const routesHeight = (routes: RouteTraffic[], scale: number) =>
  routes.reduce((sum, route) => sum + routeSlot(route, scale) + ROUTE_GAP, -ROUTE_GAP);

const serversHeight = (servers: Server[], scale: number) =>
  servers.reduce(
    (sum, server, index) => sum + serverSlot(server, scale) + serverGap(server, servers[index + 1]),
    0,
  );

function fitScale(
  height: number,
  heightAt: (scale: number) => number,
  routes: RouteTraffic[],
): number {
  const total = routes.reduce((sum, route) => sum + route.requests_per_second, 0);
  if (total === 0) return 0;
  let low = 0;
  let high = height / total;
  for (let step = 0; step < 40; step++) {
    const middle = (low + high) / 2;
    if (heightAt(middle) <= height) low = middle;
    else high = middle;
  }
  return low;
}

function place(slotY: number, slotHeight: number, height: number): Node {
  return { slotY, slotHeight, height, y: slotY + (slotHeight - height) / 2 };
}

function placeRoutes(routes: RouteTraffic[], scale: number, height: number): RouteNode[] {
  const total = routes.reduce((sum, route) => sum + route.requests_per_second, 0) * scale;
  let slotY = (height - routesHeight(routes, scale)) / 2;
  let sourceY = (height - total) / 2;
  return routes.map((route, index) => {
    const slot = routeSlot(route, scale);
    const node = {
      ...place(slotY, slot, route.requests_per_second * scale),
      index,
      route,
      sourceY,
    };
    slotY += slot + ROUTE_GAP;
    sourceY += node.height;
    return node;
  });
}

function placeServers(servers: Server[], scale: number, height: number): ServerNode[] {
  let slotY = (height - serversHeight(servers, scale)) / 2;
  return servers.map((server, index) => {
    const slot = serverSlot(server, scale);
    const node = {
      ...place(slotY, slot, server.rate * scale),
      key: server.key,
      id: server.id,
      state: server.state,
      owner: server.routes.length === 1 ? (server.routes[0] ?? null) : null,
    };
    slotY += slot + serverGap(server, servers[index + 1]);
    return node;
  });
}

function connectServers(routes: RouteNode[], servers: ServerNode[], scale: number): Ribbon[] {
  const filled = new Map(servers.map((server) => [server.key, server.y]));
  return routes.flatMap(({ route, index, y, height }) => {
    const attempts = route.targets.reduce((sum, target) => sum + target.requests_per_second, 0);
    let fromY = y;
    return route.targets.map((target) => {
      const key = `${route.pool}/${target.id}`;
      const size = attempts === 0 ? 0 : (target.requests_per_second / attempts) * height;
      const toY = filled.get(key) ?? 0;
      const ribbon = {
        key: `${route.id}/${target.id}`,
        index,
        fromY,
        toY,
        height: size,
        state: serverState(target),
      };
      filled.set(key, toY + target.requests_per_second * scale);
      fromY += size;
      return ribbon;
    });
  });
}
