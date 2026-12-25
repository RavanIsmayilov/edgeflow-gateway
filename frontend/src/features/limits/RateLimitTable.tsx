import { useQuery } from "@tanstack/react-query";
import { routesQuery, trafficQuery } from "@/api/queries";
import type { RateLimit } from "@/api/types";
import { Cell, HeadCell, Table } from "@/components/Table";
import { formatRate } from "@/lib/format";

interface RateLimitTableProps {
  limits: RateLimit[];
  scopes: Record<string, string>;
}

export function RateLimitTable({ limits, scopes }: RateLimitTableProps) {
  const { data: routes = [] } = useQuery(routesQuery);
  const { data: traffic } = useQuery(trafficQuery);

  const refusedBy = (limit: string) => {
    const ids = routes.filter((route) => route.rate_limit_policy === limit).map(({ id }) => id);
    return (traffic?.routes ?? [])
      .filter((route) => ids.includes(route.id))
      .reduce((sum, route) => sum + route.limited_per_second, 0);
  };

  return (
    <section>
      <h2 className="mb-4 text-[20px] tracking-[-0.2px]">Rate limits</h2>
      {limits.length === 0 ? (
        <p className="text-soft">The configuration has no rate limits.</p>
      ) : (
        <Table>
          <thead>
            <tr>
              <HeadCell>Limit</HeadCell>
              <HeadCell>Counted for</HeadCell>
              <HeadCell className="text-right">Requests a second</HeadCell>
              <HeadCell className="text-right">At once</HeadCell>
              <HeadCell className="text-right">Visitors counted now</HeadCell>
              <HeadCell className="text-right">Refused a second</HeadCell>
            </tr>
          </thead>
          <tbody>
            {limits.map((limit) => (
              <tr key={limit.id}>
                <Cell className="font-medium">{limit.id}</Cell>
                <Cell>{scopes[limit.scope] ?? "Each route"}</Cell>
                <Cell className="text-right">{formatRate(limit.requests_per_second)}</Cell>
                <Cell className="text-right">{formatRate(limit.burst)}</Cell>
                <Cell className="text-right">{formatRate(limit.tracked_identities)}</Cell>
                <Cell className="text-right">{formatRate(refusedBy(limit.id))}</Cell>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
    </section>
  );
}
