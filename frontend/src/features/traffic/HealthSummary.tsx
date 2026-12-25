import { useQuery } from "@tanstack/react-query";
import { eventsQuery } from "@/api/queries";
import type { Traffic } from "@/api/types";
import { formatAgo } from "@/lib/format";
import { serverState } from "@/lib/server";

export function HealthSummary({ traffic }: { traffic: Traffic }) {
  const { data: events = [] } = useQuery(eventsQuery);
  const down = traffic.routes
    .flatMap((route) => route.targets)
    .find((target) => serverState(target) === "down");
  const since = events.find((event) => event.kind === "target_down" && event.target === down?.id);
  return (
    <>
      <p>
        {traffic.targets_healthy} of {traffic.targets_total} servers take traffic
      </p>
      {down && (
        <p>
          {down.id} stopped answering {since && formatAgo(since.at)}
        </p>
      )}
    </>
  );
}
