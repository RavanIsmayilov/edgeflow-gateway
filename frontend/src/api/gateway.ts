import { readToken } from "@/features/session/token";
import { createHttpGateway } from "./http";
import type { Gateway } from "./types";

export const isDemo = import.meta.env.MODE === "demo";

export const gateway: Gateway = isDemo
  ? (await import("@/demo/gateway")).createDemoGateway()
  : createHttpGateway(readToken);
