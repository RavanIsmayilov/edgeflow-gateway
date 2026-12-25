import type { Gateway } from "./types";

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export function createHttpGateway(token: () => string): Gateway {
  async function call<T>(path: string, method = "GET"): Promise<T> {
    const response = await fetch(`/api${path}`, {
      method,
      headers: { Authorization: `Bearer ${token()}` },
    });
    if (!response.ok) {
      throw new ApiError(response.status, (await response.text()).trim() || response.statusText);
    }
    return response.json();
  }

  const targetPath = (action: string, pool: string, target: string) =>
    `/${action}/${encodeURIComponent(pool)}/${encodeURIComponent(target)}`;

  return {
    traffic: (window) => call(`/traffic?window=${window}`),
    series: (window, step) => call(`/traffic/series?window=${window}&step=${step}`),
    requests: ({ route = "", problems = false }) =>
      call(`/requests?${new URLSearchParams({ route, problems: String(problems), limit: "60" })}`),
    request: (id) => call(`/requests/${id}`),
    events: () => call("/events?limit=30"),
    routes: () => call("/routes"),
    policies: () => call("/policies"),
    circuits: () => call("/circuits"),
    drain: (pool, target) => call(targetPath("drain", pool, target), "POST"),
    reactivate: (pool, target) => call(targetPath("reactivate", pool, target), "POST"),
    reload: () => call("/reload", "POST"),
  };
}
