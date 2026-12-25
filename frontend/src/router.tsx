import { createRootRoute, createRoute, createRouter } from "@tanstack/react-router";
import { AppShell } from "@/components/AppShell";
import { LimitsPage } from "@/features/limits/LimitsPage";
import { RequestsPage } from "@/features/requests/RequestsPage";
import { parseRequestSearch } from "@/features/requests/search";
import { RoutesPage } from "@/features/routes/RoutesPage";
import { ServicesPage } from "@/features/services/ServicesPage";
import { TrafficPage } from "@/features/traffic/TrafficPage";

const root = createRootRoute({ component: AppShell });

const traffic = createRoute({ getParentRoute: () => root, path: "/", component: TrafficPage });
const requests = createRoute({
  getParentRoute: () => root,
  path: "/requests",
  component: RequestsPage,
  validateSearch: parseRequestSearch,
});
const services = createRoute({
  getParentRoute: () => root,
  path: "/services",
  component: ServicesPage,
});
const routes = createRoute({ getParentRoute: () => root, path: "/routes", component: RoutesPage });
const limits = createRoute({ getParentRoute: () => root, path: "/limits", component: LimitsPage });

export const router = createRouter({
  routeTree: root.addChildren([traffic, requests, services, routes, limits]),
  scrollRestoration: true,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
