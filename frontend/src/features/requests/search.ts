export interface RequestSearch {
  route?: string;
  problems?: boolean;
  id?: number;
}

export function parseRequestSearch(search: Record<string, unknown>): RequestSearch {
  return {
    route: typeof search.route === "string" ? search.route : undefined,
    problems: search.problems === true || undefined,
    id: typeof search.id === "number" ? search.id : undefined,
  };
}
