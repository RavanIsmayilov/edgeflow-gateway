import { useQuery } from "@tanstack/react-query";
import { policiesQuery } from "@/api/queries";
import { QueryNotice } from "@/components/Notice";
import { PageHeader } from "@/components/PageHeader";
import { Sheet } from "@/components/Sheet";
import { CircuitTable } from "./CircuitTable";
import { describeBreaker, describeRetry, SCOPES } from "./describePolicy";
import { Policy } from "./Policy";
import { RateLimitTable } from "./RateLimitTable";

export function LimitsPage() {
  const { data: policies, error } = useQuery(policiesQuery);
  return (
    <>
      <PageHeader title="Limits and circuits" />
      <Sheet className="p-4 sm:p-7">
        {!policies && <QueryNotice error={error} />}
        {policies && (
          <div className="grid gap-12">
            <RateLimitTable limits={policies.rate_limits} scopes={SCOPES} />
            <CircuitTable />
            <div className="grid gap-x-12 gap-y-8 lg:grid-cols-2">
              {policies.circuit_breakers.map((breaker) => (
                <Policy key={breaker.id} title={`Circuit rule ${breaker.id}`}>
                  {describeBreaker(breaker)}
                </Policy>
              ))}
              {policies.retries.map((retry) => (
                <Policy key={retry.id} title={`Retry rule ${retry.id}`}>
                  {describeRetry(retry)}
                </Policy>
              ))}
            </div>
          </div>
        )}
      </Sheet>
    </>
  );
}
