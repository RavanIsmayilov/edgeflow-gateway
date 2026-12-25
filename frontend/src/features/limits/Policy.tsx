import type { ReactNode } from "react";

export function Policy({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="max-w-prose">
      <h2 className="text-[20px] tracking-[-0.2px]">{title}</h2>
      <p className="mt-2 text-soft">{children}</p>
    </section>
  );
}
