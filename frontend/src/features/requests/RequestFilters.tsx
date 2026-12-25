import { useQuery } from "@tanstack/react-query";
import { trafficQuery } from "@/api/queries";
import { Select } from "@/components/Select";
import { Switch } from "@/components/Switch";
import type { RequestSearch } from "./search";

interface RequestFiltersProps {
  search: RequestSearch;
  onChange: (next: Partial<RequestSearch>) => void;
}

export function RequestFilters({ search, onChange }: RequestFiltersProps) {
  const { data: traffic } = useQuery(trafficQuery);
  const options = (traffic?.routes ?? []).map((route) => ({ value: route.id, label: route.path }));
  return (
    <div className="flex flex-wrap items-center gap-5 px-4 py-4 sm:px-6">
      <Select
        label="Route"
        placeholder="All routes"
        value={search.route}
        options={options}
        onChange={(route) => onChange({ route, id: undefined })}
      />
      <Switch
        label="Only failed or retried"
        checked={search.problems ?? false}
        onChange={(problems) => onChange({ problems: problems || undefined, id: undefined })}
      />
    </div>
  );
}
