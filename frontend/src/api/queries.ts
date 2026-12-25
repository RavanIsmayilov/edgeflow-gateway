import { keepPreviousData, queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";
import { gateway } from "./gateway";
import type { RequestFilter } from "./types";

const TRAFFIC_WINDOW = 30;
const HISTORY_WINDOW = 900;
const HISTORY_STEP = 15;

export const trafficQuery = queryOptions({
  queryKey: ["traffic"],
  queryFn: () => gateway.traffic(TRAFFIC_WINDOW),
  refetchInterval: 2_000,
});

export const seriesQuery = queryOptions({
  queryKey: ["series"],
  queryFn: () => gateway.series(HISTORY_WINDOW, HISTORY_STEP),
  refetchInterval: 15_000,
});

export const requestsQuery = (filter: RequestFilter, live: boolean) =>
  queryOptions({
    queryKey: ["requests", filter],
    queryFn: () => gateway.requests(filter),
    refetchInterval: live ? 2_000 : false,
    refetchOnWindowFocus: live,
    placeholderData: keepPreviousData,
  });

export const requestQuery = (id: number) =>
  queryOptions({
    queryKey: ["request", id],
    queryFn: () => gateway.request(id),
    staleTime: Number.POSITIVE_INFINITY,
    retry: false,
  });

export const eventsQuery = queryOptions({
  queryKey: ["events"],
  queryFn: () => gateway.events(),
  refetchInterval: 5_000,
});

export const routesQuery = queryOptions({
  queryKey: ["routes"],
  queryFn: () => gateway.routes(),
});

export const policiesQuery = queryOptions({
  queryKey: ["policies"],
  queryFn: () => gateway.policies(),
  refetchInterval: 10_000,
});

export const circuitsQuery = queryOptions({
  queryKey: ["circuits"],
  queryFn: () => gateway.circuits(),
  refetchInterval: 2_000,
});

function useGatewayAction<T>(action: (input: T) => Promise<void>) {
  const client = useQueryClient();
  return useMutation({ mutationFn: action, onSettled: () => client.invalidateQueries() });
}

export const useReload = () => useGatewayAction<void>(() => gateway.reload());

export const useDraining = () =>
  useGatewayAction(
    ({ pool, target, draining }: { pool: string; target: string; draining: boolean }) =>
      draining ? gateway.drain(pool, target) : gateway.reactivate(pool, target),
  );
