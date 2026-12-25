import { Link } from "@tanstack/react-router";
import { useReload } from "@/api/queries";
import { Button } from "./Button";
import { DemoNote } from "./DemoNote";

const PAGES = [
  { to: "/", label: "Traffic" },
  { to: "/requests", label: "Requests" },
  { to: "/services", label: "Services" },
  { to: "/routes", label: "Routes" },
  { to: "/limits", label: "Limits" },
] as const;

export function NavBar() {
  return (
    <header className="flex flex-wrap items-center gap-x-10 gap-y-1 py-4">
      <Link to="/" className="text-[21px] font-semibold tracking-[-0.6px]">
        EdgeFlow
      </Link>
      <nav className="order-last -mx-4 flex w-screen gap-6 overflow-x-auto px-4 sm:-mx-8 sm:px-8 lg:order-none lg:mx-0 lg:w-auto lg:flex-1 lg:gap-8 lg:px-0">
        {PAGES.map(({ to, label }) => (
          <Link
            key={to}
            to={to}
            className="grid py-2 font-normal hover:text-accent-deep"
            activeProps={{ className: "font-semibold" }}
          >
            {label}
          </Link>
        ))}
      </nav>
      <DemoNote className="ml-auto max-lg:hidden" />
      <ReloadButton />
    </header>
  );
}

function ReloadButton() {
  const reload = useReload();
  const label = reload.isError ? "Reload failed, try again" : "Reload configuration";
  return (
    <Button
      className="max-lg:ml-auto"
      disabled={reload.isPending}
      onClick={() => reload.mutate()}
      title={reload.error?.message}
    >
      {label}
    </Button>
  );
}
