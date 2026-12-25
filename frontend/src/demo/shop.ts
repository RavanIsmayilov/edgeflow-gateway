import type { Policies, Route } from "@/api/types";

export interface DemoRoute {
  id: string;
  rate: number;
  latency: number;
  servers: string[];
  calls: [method: string, path: string][];
}

export const DEMO_ROUTES: DemoRoute[] = [
  {
    id: "catalog",
    rate: 520,
    latency: 18,
    servers: ["catalog-1", "catalog-2", "catalog-3"],
    calls: [
      ["GET", "/catalog/lamps"],
      ["GET", "/catalog/desks"],
      ["GET", "/catalog/rugs/214"],
    ],
  },
  {
    id: "search",
    rate: 310,
    latency: 38,
    servers: ["search-1", "search-2"],
    calls: [["GET", "/search"]],
  },
  {
    id: "orders",
    rate: 210,
    latency: 28,
    servers: ["orders-1", "orders-2"],
    calls: [
      ["GET", "/orders/5512"],
      ["POST", "/orders"],
    ],
  },
  {
    id: "accounts",
    rate: 130,
    latency: 13,
    servers: ["accounts-1", "accounts-2"],
    calls: [["GET", "/accounts/me"]],
  },
  {
    id: "payments",
    rate: 70,
    latency: 92,
    servers: ["payments-1", "payments-2"],
    calls: [
      ["POST", "/payments"],
      ["GET", "/payments/8841"],
    ],
  },
];

export const UNSTABLE_SERVER = "payments-2";

export const DEMO_CONFIG: Route[] = DEMO_ROUTES.map((route, index) => ({
  id: route.id,
  exact_path: "",
  path_prefix: `/${route.id}`,
  hosts: null,
  methods: null,
  priority: 50 - index * 10,
  backend_pool: route.id,
  auth_policy: ["orders", "accounts", "payments"].includes(route.id) ? "api_key" : "public",
  rate_limit_policy: route.id === "search" ? "search" : "visitors",
  retry_policy: "standard",
  circuit_breaker_policy: "default",
}));

export const DEMO_POLICIES: Policies = {
  rate_limits: [
    {
      id: "search",
      scope: "client_ip",
      requests_per_second: 20,
      burst: 40,
      tracked_identities: 418,
    },
    {
      id: "visitors",
      scope: "client_ip",
      requests_per_second: 100,
      burst: 200,
      tracked_identities: 1306,
    },
  ],
  retries: [
    {
      id: "standard",
      max_attempts: 3,
      initial_delay_ms: 50,
      max_delay_ms: 500,
      retry_statuses: [502, 503, 504],
      retry_transport_errors: true,
    },
  ],
  circuit_breakers: [
    {
      id: "default",
      minimum_request_volume: 10,
      failure_threshold: 0.5,
      observation_window_ms: 30_000,
      open_duration_ms: 10_000,
      successes_required: 1,
    },
  ],
};
