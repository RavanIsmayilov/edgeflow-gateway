import type { ReactNode } from "react";

interface PageHeaderProps {
  title: ReactNode;
  children?: ReactNode;
}

export function PageHeader({ title, children }: PageHeaderProps) {
  return (
    <div className="flex flex-wrap items-end justify-between gap-x-10 gap-y-3 pt-4 pb-7 sm:pb-9">
      <h1 className="text-[34px] leading-[1.08] font-light tracking-[-1.2px] sm:text-[48px] sm:tracking-[-1.6px]">
        {title}
      </h1>
      {children && <div className="pb-1 font-normal lg:text-right">{children}</div>}
    </div>
  );
}
