import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import clsx from "clsx";
import { seriesQuery } from "@/api/queries";
import type { RouteTraffic } from "@/api/types";
import { RouteMark } from "@/components/RouteMark";
import { Cell, HeadCell, Table } from "@/components/Table";
import { formatMs, formatPercent, formatRate } from "@/lib/format";
import { routeColor } from "@/lib/routeColor";
import { ServersText } from "./ServersText";
import { Sparkline } from "./Sparkline";

const SLOTS = 60;
const HIGH_ERROR_RATE = 0.01;

interface RouteTableProps {
  routes: RouteTraffic[];
  active: string | null;
  onActive: (route: string | null) => void;
}

export function RouteTable({ routes, active, onActive }: RouteTableProps) {
  const { data: series } = useQuery(seriesQuery);
  return (
    <Table>
      <thead>
        <tr>
          <HeadCell>Route</HeadCell>
          <HeadCell>Requests, last 15 minutes</HeadCell>
          <HeadCell className="text-right">Requests a second</HeadCell>
          <HeadCell className="text-right">95% answered within</HeadCell>
          <HeadCell className="text-right">Errors</HeadCell>
          <HeadCell className="lg:pl-14">Servers</HeadCell>
        </tr>
      </thead>
      <tbody onPointerLeave={() => onActive(null)}>
        {routes.map((route, index) => (
          <tr
            key={route.id}
            onPointerEnter={() => onActive(route.id)}
            className={clsx("transition-colors", active === route.id && "bg-wash")}
          >
            <Cell>
              <Link
                to="/requests"
                search={{ route: route.id }}
                className="inline-flex items-center gap-2.5 font-medium hover:underline"
              >
                <RouteMark color={routeColor(index)} />
                {route.path}
              </Link>
            </Cell>
            <Cell>
              <Sparkline
                values={(series?.routes[route.id] ?? []).map((point) => point.requests_per_second)}
                slots={SLOTS}
                color={routeColor(index)}
                label={`Requests to ${route.path} in the last 15 minutes`}
              />
            </Cell>
            <Cell className="text-right">{formatRate(route.requests_per_second)}</Cell>
            <Cell className="text-right">{formatMs(route.p95_ms)}</Cell>
            <Cell
              className={clsx(
                "text-right",
                route.error_rate >= HIGH_ERROR_RATE && "font-medium text-danger",
              )}
            >
              {formatPercent(route.error_rate)}
            </Cell>
            <Cell className="lg:pl-14">
              <ServersText targets={route.targets} />
            </Cell>
          </tr>
        ))}
      </tbody>
    </Table>
  );
}
