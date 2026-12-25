import clsx from "clsx";
import type { ComponentProps } from "react";

export function Sheet({ className, ...props }: ComponentProps<"section">) {
  return <section className={clsx("rounded-xl bg-white shadow-sheet", className)} {...props} />;
}
