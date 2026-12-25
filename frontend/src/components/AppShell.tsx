import { useQuery } from "@tanstack/react-query";
import { Outlet } from "@tanstack/react-router";
import { ApiError } from "@/api/http";
import { trafficQuery } from "@/api/queries";
import { SignIn } from "@/features/session/SignIn";
import { DemoNote } from "./DemoNote";
import { NavBar } from "./NavBar";

export function AppShell() {
  const { error } = useQuery(trafficQuery);
  if (error instanceof ApiError && error.status === 401) return <SignIn />;
  return (
    <div className="relative min-h-dvh overflow-x-clip pb-16">
      <div className="mesh absolute inset-x-0 top-0 h-[500px] [clip-path:polygon(0_0,100%_0,100%_82%,0_100%)]" />
      <div className="relative mx-auto max-w-[1440px] px-4 sm:px-8 lg:px-12">
        <NavBar />
        <Outlet />
        <DemoNote className="mt-10 lg:hidden" />
      </div>
    </div>
  );
}
