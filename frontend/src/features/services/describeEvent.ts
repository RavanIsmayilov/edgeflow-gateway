import type { GatewayEvent } from "@/api/types";

export interface EventText {
  title: string;
  detail: string;
  trouble: boolean;
}

export function describeEvent(event: GatewayEvent): EventText {
  const text = (title: string, detail: string, trouble = false) => ({ title, detail, trouble });
  switch (event.kind) {
    case "target_down":
      return text(
        `${event.target} is down`,
        event.detail === "unexpected response"
          ? "The health check got a wrong answer"
          : "It does not answer the health check",
        true,
      );
    case "target_up":
      return text(`${event.target} is back`, "The health check passed");
    case "target_drained":
      return text(`Traffic to ${event.target} stopped`, "New requests go to the other servers");
    case "target_reactivated":
      return text(`Traffic to ${event.target} resumed`, "It takes requests again");
    case "circuit_opened":
      return text(`Circuit opened for ${event.route}`, "Too many requests failed", true);
    case "circuit_half_open":
      return text(`Circuit testing for ${event.route}`, "A few requests may pass");
    case "circuit_closed":
      return text(`Circuit closed for ${event.route}`, "Traffic is back to normal");
    case "limit_reached":
      return text(
        `Limit reached on ${event.route}`,
        `The rule ${event.detail} refused some requests`,
      );
    case "reload_succeeded":
      return text("Configuration reloaded", `Version ${event.detail}`);
    case "reload_failed":
      return text("Configuration was not loaded", event.detail ?? "The old one stays", true);
  }
}
