import clsx from "clsx";
import type { ComponentProps } from "react";

export function Table({ className, ...props }: ComponentProps<"table">) {
  return (
    <div className="overflow-x-auto">
      <table className={clsx("w-full border-collapse tabular-nums", className)} {...props} />
    </div>
  );
}

export function HeadCell({ className, ...props }: ComponentProps<"th">) {
  return (
    <th
      className={clsx(
        "pr-6 pb-2 text-left text-[13px] font-normal whitespace-nowrap text-mute last:pr-0",
        className,
      )}
      {...props}
    />
  );
}

export function Cell({ className, ...props }: ComponentProps<"td">) {
  return (
    <td
      className={clsx("h-12 border-t border-line py-2 pr-6 whitespace-nowrap last:pr-0", className)}
      {...props}
    />
  );
}
