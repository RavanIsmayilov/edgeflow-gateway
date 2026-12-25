import clsx from "clsx";
import { isDemo } from "@/api/gateway";

const SOURCE = "https://github.com/RavanIsmayilov/edgeflow-gateway";

export function DemoNote({ className }: { className?: string }) {
  if (!isDemo) return null;
  return (
    <p className={clsx("text-[14px] font-normal", className)}>
      Demo with simulated traffic.{" "}
      <a href={SOURCE} className="underline underline-offset-2 hover:text-accent-deep">
        Source code
      </a>
    </p>
  );
}
