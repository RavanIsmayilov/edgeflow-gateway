import type { ReactNode } from "react";

export function Notice({ children }: { children: ReactNode }) {
  return <p className="px-6 py-16 text-center text-soft">{children}</p>;
}

export function QueryNotice({
  error,
  loading = "Loading",
}: {
  error: Error | null;
  loading?: string;
}) {
  return <Notice>{error ? `The gateway did not answer: ${error.message}` : loading}</Notice>;
}
