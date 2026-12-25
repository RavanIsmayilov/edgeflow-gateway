import { useQuery } from "@tanstack/react-query";
import clsx from "clsx";
import { eventsQuery } from "@/api/queries";
import { formatAgo } from "@/lib/format";
import { describeEvent } from "./describeEvent";

export function EventList() {
  const { data: events } = useQuery(eventsQuery);
  return (
    <aside className="border-line p-6 max-lg:border-t">
      <h2 className="text-[20px] tracking-[-0.2px]">What happened</h2>
      {events?.length === 0 && (
        <p className="mt-3 text-soft">Nothing has changed since the gateway started.</p>
      )}
      <ol className="mt-3">
        {events?.slice(0, 12).map((event) => {
          const { title, detail, trouble } = describeEvent(event);
          return (
            <li key={event.id} className="border-line py-3 not-first:border-t">
              <div className="flex justify-between gap-4">
                <p className={clsx("font-normal", trouble && "text-danger")}>{title}</p>
                <time dateTime={event.at} className="text-[13px] whitespace-nowrap text-mute">
                  {formatAgo(event.at)}
                </time>
              </div>
              <p className="text-[14px] break-words text-soft">{detail}</p>
            </li>
          );
        })}
      </ol>
    </aside>
  );
}
