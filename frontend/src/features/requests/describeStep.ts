import type { Step } from "@/api/types";

interface StepText {
  title: string;
  detail?: string;
}

const ATTEMPT_REASONS: Record<string, string> = {
  retryable_status: "Temporary error",
  connection_refused: "Connection refused",
  connection_failed: "Connection failed",
  dns: "Host name not found",
  timeout: "No answer in time",
  client_closed: "The visitor left before the answer",
};

const IDENTITIES: Record<string, string> = {
  public: "No sign-in needed",
  api_key: "API key accepted",
  jwt: "Token accepted",
};

export function describeStep(step: Step): StepText {
  switch (step.stage) {
    case "cors":
      return { title: "Browser check answered", detail: `CORS policy ${step.detail}` };
    case "auth":
      return step.outcome === "passed"
        ? { title: IDENTITIES[step.detail ?? ""] ?? "Signed in" }
        : { title: "Sign-in refused", detail: "Missing or wrong key" };
    case "rate_limit":
      return {
        title: step.outcome === "passed" ? "Under the limit" : "Over the limit",
        detail: `Rule ${step.detail}`,
      };
    case "circuit":
      return describeCircuit(step);
    case "body":
      return { title: "Body could not be read", detail: "Too large or cut off" };
    case "retry_wait":
      return { title: "Waited before the retry" };
    case "attempt":
      return describeAttempt(step);
  }
}

function describeCircuit(step: Step): StepText {
  if (step.outcome === "refused") {
    return { title: "Circuit open", detail: "Too many failures, so no server was asked" };
  }
  return step.detail === "half_open"
    ? { title: "Circuit testing", detail: "One of the first requests after a break" }
    : { title: "Circuit closed", detail: "Traffic may pass" };
}

function describeAttempt(step: Step): StepText {
  if (!step.target) return { title: "No server available", detail: "None of them is healthy" };
  const reason = ATTEMPT_REASONS[step.detail ?? ""];
  if (step.status) return { title: `${step.target} answered ${step.status}`, detail: reason };
  if (step.detail === "client_closed") return { title: `${step.target} was asked`, detail: reason };
  return { title: `${step.target} did not answer`, detail: reason };
}
