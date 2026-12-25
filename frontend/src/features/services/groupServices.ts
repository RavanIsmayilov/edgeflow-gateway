import type { RouteTraffic, TargetTraffic } from "@/api/types";

export interface Service {
  pool: string;
  color: number;
  paths: string[];
  rate: number;
  servers: TargetTraffic[];
}

export function groupServices(routes: RouteTraffic[]): Service[] {
  const services = new Map<string, Service>();
  routes.forEach((route, index) => {
    const known = services.get(route.pool);
    if (!known) {
      services.set(route.pool, {
        pool: route.pool,
        color: index,
        paths: [route.path],
        rate: route.requests_per_second,
        servers: route.targets,
      });
      return;
    }
    known.paths.push(route.path);
    known.rate += route.requests_per_second;
    known.servers = known.servers.map((server) => addTraffic(server, route.targets));
  });
  return [...services.values()];
}

function addTraffic(server: TargetTraffic, others: TargetTraffic[]): TargetTraffic {
  const other = others.find((candidate) => candidate.id === server.id);
  return {
    ...server,
    requests_per_second: server.requests_per_second + (other?.requests_per_second ?? 0),
  };
}
