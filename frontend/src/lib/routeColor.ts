const COLORS = [
  "var(--color-route-1)",
  "var(--color-route-2)",
  "var(--color-route-3)",
  "var(--color-route-4)",
  "var(--color-route-5)",
];

export const routeColor = (index: number) => COLORS[index] ?? "var(--color-route-other)";
