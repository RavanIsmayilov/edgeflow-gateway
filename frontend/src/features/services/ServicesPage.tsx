import { useQuery } from "@tanstack/react-query";
import { trafficQuery } from "@/api/queries";
import { QueryNotice } from "@/components/Notice";
import { PageHeader } from "@/components/PageHeader";
import { Sheet } from "@/components/Sheet";
import { EventList } from "./EventList";
import { groupServices } from "./groupServices";
import { ServiceBlock } from "./ServiceBlock";

export function ServicesPage() {
  const { data: traffic, error } = useQuery(trafficQuery);
  const title = traffic
    ? `${traffic.targets_healthy} of ${traffic.targets_total} servers take traffic`
    : "Services";
  return (
    <>
      <PageHeader title={title} />
      <Sheet className="grid lg:grid-cols-[1fr_400px]">
        <div className="min-w-0 border-line px-4 sm:px-7 lg:border-r">
          {traffic ? (
            groupServices(traffic.routes).map((service) => (
              <ServiceBlock key={service.pool} service={service} />
            ))
          ) : (
            <QueryNotice error={error} />
          )}
        </div>
        <EventList />
      </Sheet>
    </>
  );
}
