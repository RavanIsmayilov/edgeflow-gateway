import { RouteMark } from "@/components/RouteMark";
import { formatRate } from "@/lib/format";
import { routeColor } from "@/lib/routeColor";
import type { Service } from "./groupServices";
import { ServerRow } from "./ServerRow";

export function ServiceBlock({ service }: { service: Service }) {
  const busiest = Math.max(...service.servers.map((server) => server.requests_per_second), 1);
  const color = routeColor(service.color);
  return (
    <section className="border-line py-6 not-first:border-t">
      <div className="mb-2 flex items-baseline justify-between gap-4">
        <h2 className="flex items-center gap-2.5 text-[20px] tracking-[-0.2px]">
          <RouteMark color={color} />
          {service.pool}
        </h2>
        <p className="text-soft tabular-nums">{formatRate(service.rate)} requests a second</p>
      </div>
      <ul>
        {service.servers.map((server) => (
          <ServerRow
            key={server.id}
            pool={service.pool}
            server={server}
            color={color}
            share={server.requests_per_second / busiest}
          />
        ))}
      </ul>
    </section>
  );
}
