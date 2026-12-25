export type CircuitState = "closed" | "open" | "half_open";

export interface Rates {
  requests_per_second: number;
  error_rate: number;
  limited_per_second: number;
  p50_ms: number;
  p95_ms: number;
}

export interface TargetTraffic {
  id: string;
  enabled: boolean;
  healthy: boolean;
  draining: boolean;
  active_requests: number;
  requests_per_second: number;
  failure_rate: number;
}

export interface RouteTraffic extends Rates {
  id: string;
  path: string;
  pool: string;
  circuit?: CircuitState;
  targets: TargetTraffic[];
}

export interface Traffic extends Rates {
  version: number;
  window_seconds: number;
  targets_healthy: number;
  targets_total: number;
  unmatched_per_second: number;
  routes: RouteTraffic[];
}

export interface Point extends Rates {
  at: string;
}

export interface Series {
  step_seconds: number;
  routes: Record<string, Point[]>;
}

export type Stage = "cors" | "auth" | "rate_limit" | "circuit" | "body" | "attempt" | "retry_wait";
export type Outcome = "passed" | "refused" | "failed";

export interface Step {
  stage: Stage;
  outcome: Outcome;
  detail?: string;
  target?: string;
  status?: number;
  duration_ms: number;
}

export interface GatewayRequest {
  id: number;
  request_id: string;
  started_at: string;
  route: string;
  pool: string;
  method: string;
  path: string;
  status: number;
  duration_ms: number;
  target?: string;
  attempts: number;
  steps?: Step[];
}

export interface RequestFilter {
  route?: string;
  problems?: boolean;
}

export type EventKind =
  | "target_down"
  | "target_up"
  | "target_drained"
  | "target_reactivated"
  | "circuit_opened"
  | "circuit_half_open"
  | "circuit_closed"
  | "limit_reached"
  | "reload_succeeded"
  | "reload_failed";

export interface GatewayEvent {
  id: number;
  at: string;
  kind: EventKind;
  route?: string;
  pool?: string;
  target?: string;
  detail?: string;
}

export interface Route {
  id: string;
  exact_path: string;
  path_prefix: string;
  hosts: string[] | null;
  methods: string[] | null;
  priority: number;
  backend_pool: string;
  auth_policy: string;
  rate_limit_policy: string;
  retry_policy: string;
  circuit_breaker_policy: string;
}

export interface RateLimit {
  id: string;
  scope: string;
  requests_per_second: number;
  burst: number;
  tracked_identities: number;
}

export interface Retry {
  id: string;
  max_attempts: number;
  initial_delay_ms: number;
  max_delay_ms: number;
  retry_statuses: number[] | null;
  retry_transport_errors: boolean;
}

export interface CircuitBreaker {
  id: string;
  minimum_request_volume: number;
  failure_threshold: number;
  observation_window_ms: number;
  open_duration_ms: number;
  successes_required: number;
}

export interface Policies {
  rate_limits: RateLimit[];
  retries: Retry[];
  circuit_breakers: CircuitBreaker[];
}

export interface Circuit {
  id: string;
  route: string;
  state: CircuitState;
  events: number;
  failures: number;
  retry_in_ms: number;
}

export interface Gateway {
  traffic(windowSeconds: number): Promise<Traffic>;
  series(windowSeconds: number, stepSeconds: number): Promise<Series>;
  requests(filter: RequestFilter): Promise<GatewayRequest[]>;
  request(id: number): Promise<GatewayRequest>;
  events(): Promise<GatewayEvent[]>;
  routes(): Promise<Route[]>;
  policies(): Promise<Policies>;
  circuits(): Promise<Circuit[]>;
  drain(pool: string, target: string): Promise<void>;
  reactivate(pool: string, target: string): Promise<void>;
  reload(): Promise<void>;
}
