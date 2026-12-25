import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { trafficQuery } from "@/api/queries";
import { Notice, QueryNotice } from "@/components/Notice";
import { PageHeader } from "@/components/PageHeader";
import { Sheet } from "@/components/Sheet";
import { formatRate } from "@/lib/format";
import { FlowChart } from "./FlowChart";
import { HealthSummary } from "./HealthSummary";
import { RouteTable } from "./RouteTable";

export function TrafficPage() {
  const { data: traffic, error } = useQuery(trafficQuery);
  const [active, setActive] = useState<string | null>(null);

  if (!traffic) {
    return (
      <>
        <PageHeader title="Traffic" />
        <Sheet>
          <QueryNotice error={error} />
        </Sheet>
      </>
    );
  }

  return (
    <>
      <PageHeader title={`${formatRate(traffic.requests_per_second)} requests a second`}>
        <HealthSummary traffic={traffic} />
      </PageHeader>
      <Sheet className="p-4 sm:px-7 sm:py-6">
        {traffic.routes.length > 0 ? (
          <FlowChart routes={traffic.routes} active={active} onActive={setActive} />
        ) : (
          <Notice>No routes are turned on in the configuration.</Notice>
        )}
      </Sheet>
      <div className="mt-10">
        <RouteTable routes={traffic.routes} active={active} onActive={setActive} />
      </div>
    </>
  );
}
