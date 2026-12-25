import { useQuery } from "@tanstack/react-query";
import { requestQuery } from "@/api/queries";
import type { GatewayRequest } from "@/api/types";
import { Notice } from "@/components/Notice";
import { formatClock, formatMs, plural } from "@/lib/format";
import { TraceStep } from "./TraceStep";

export function TracePanel({ id }: { id: number | undefined }) {
  const { data: request, error } = useQuery({
    ...requestQuery(id ?? 0),
    enabled: id !== undefined,
  });
  return (
    <aside className="border-line max-lg:order-first max-lg:border-b lg:min-h-[640px]">
      {error && <Notice>This request is too old and is no longer kept. Choose another one.</Notice>}
      {request && !error && <Trace request={request} />}
    </aside>
  );
}

function summary(request: GatewayRequest) {
  const time = `${formatMs(request.duration_ms)} in total`;
  if (request.attempts === 0) return `Stopped at the gateway, ${time}`;
  const retries = request.attempts - 1;
  if (retries === 0) return time;
  return `Retried ${retries === 1 ? "once" : plural(retries, "time")}, ${time}`;
}

function Trace({ request }: { request: GatewayRequest }) {
  const steps = request.steps ?? [];
  return (
    <div className="p-6">
      <h2 className="text-[20px] leading-snug font-normal tracking-[-0.2px] break-all">
        {request.method} {request.path}
      </h2>
      <p className="mt-1 text-soft">
        {request.status} at {formatClock(request.started_at)}. {summary(request)}.
      </p>
      <ol className="mt-6">
        {steps.map((step, index) => (
          <TraceStep
            key={`${request.id}-${index.toString()}`}
            step={step}
            last={index === steps.length - 1}
          />
        ))}
      </ol>
      <p className="mt-5 border-t border-line pt-4 text-[13px] break-all text-mute">
        Request ID {request.request_id}
      </p>
    </div>
  );
}
