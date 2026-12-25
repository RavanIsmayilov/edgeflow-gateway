import { useQuery } from "@tanstack/react-query";
import { routesQuery, trafficQuery } from "@/api/queries";
import type { Route } from "@/api/types";
import { CircuitText } from "@/components/CircuitText";
import { QueryNotice } from "@/components/Notice";
import { PageHeader } from "@/components/PageHeader";
import { RouteMark } from "@/components/RouteMark";
import { Sheet } from "@/components/Sheet";
import { Cell, HeadCell, Table } from "@/components/Table";
import { plural } from "@/lib/format";
import { routeColor } from "@/lib/routeColor";

const SIGN_IN: Record<string, string> = {
  public: "Not needed",
  api_key: "API key",
  jwt: "Token",
  api_key_or_jwt: "API key or token",
};

const listOr = (items: string[] | null, fallback: string) =>
  items && items.length > 0 ? items.join(", ") : fallback;

const pathText = (route: Route) => route.exact_path || `${route.path_prefix}*`;

export function RoutesPage() {
  const { data: routes, error } = useQuery(routesQuery);
  const { data: traffic } = useQuery(trafficQuery);
  const circuitOf = (id: string) => traffic?.routes.find((route) => route.id === id)?.circuit;
  return (
    <>
      <PageHeader title={routes ? plural(routes.length, "route") : "Routes"}>
        <p>The gateway checks them from top to bottom</p>
      </PageHeader>
      <Sheet className="p-4 sm:p-7">
        {!routes && <QueryNotice error={error} />}
        {routes && (
          <Table>
            <thead>
              <tr>
                <HeadCell>Path</HeadCell>
                <HeadCell>Host</HeadCell>
                <HeadCell>Methods</HeadCell>
                <HeadCell>Service</HeadCell>
                <HeadCell>Sign-in</HeadCell>
                <HeadCell>Limit</HeadCell>
                <HeadCell>Retry</HeadCell>
                <HeadCell>Circuit</HeadCell>
              </tr>
            </thead>
            <tbody>
              {routes.map((route, index) => {
                const circuit = circuitOf(route.id);
                return (
                  <tr key={route.id}>
                    <Cell>
                      <span className="flex items-center gap-2.5 font-medium">
                        <RouteMark color={routeColor(index)} />
                        {pathText(route)}
                      </span>
                    </Cell>
                    <Cell>{listOr(route.hosts, "Any")}</Cell>
                    <Cell>{listOr(route.methods, "Any")}</Cell>
                    <Cell>{route.backend_pool}</Cell>
                    <Cell>{SIGN_IN[route.auth_policy] ?? route.auth_policy}</Cell>
                    <Cell>{route.rate_limit_policy || "None"}</Cell>
                    <Cell>{route.retry_policy || "None"}</Cell>
                    <Cell>{circuit ? <CircuitText state={circuit} /> : "None"}</Cell>
                  </tr>
                );
              })}
            </tbody>
          </Table>
        )}
      </Sheet>
    </>
  );
}
