import { useQuery } from "@tanstack/react-query";
import { useNavigate, useSearch } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { requestsQuery } from "@/api/queries";
import { Button } from "@/components/Button";
import { Notice, QueryNotice } from "@/components/Notice";
import { PageHeader } from "@/components/PageHeader";
import { Sheet } from "@/components/Sheet";
import { RequestFilters } from "./RequestFilters";
import { RequestList } from "./RequestList";
import type { RequestSearch } from "./search";
import { TracePanel } from "./TracePanel";

export function RequestsPage() {
  const search = useSearch({ from: "/requests" });
  const navigate = useNavigate({ from: "/requests" });
  const [live, setLive] = useState(true);
  const {
    data: requests,
    error,
    isPlaceholderData,
  } = useQuery(requestsQuery({ route: search.route, problems: search.problems }, live));
  const change = (next: Partial<RequestSearch>) =>
    navigate({ search: (current) => ({ ...current, ...next }), replace: true, resetScroll: false });
  const newest = requests?.[0]?.id;

  useEffect(() => {
    if (search.id === undefined && newest !== undefined && !isPlaceholderData) {
      navigate({
        search: (current) => ({ ...current, id: newest }),
        replace: true,
        resetScroll: false,
      });
    }
  }, [search.id, newest, isPlaceholderData, navigate]);

  return (
    <>
      <PageHeader title="Recent requests">
        <Button variant="secondary" onClick={() => setLive(!live)}>
          {live ? "Pause" : "Continue"}
        </Button>
      </PageHeader>
      <Sheet className="grid lg:grid-cols-[1fr_400px]">
        <div className="min-w-0 border-line lg:border-r">
          <RequestFilters search={search} onChange={change} />
          {!requests && <QueryNotice error={error} />}
          {requests?.length === 0 && <Notice>No requests match yet.</Notice>}
          {requests && requests.length > 0 && (
            <RequestList
              requests={requests}
              selected={search.id}
              onSelect={(id) => change({ id })}
            />
          )}
        </div>
        <TracePanel id={search.id} />
      </Sheet>
    </>
  );
}
