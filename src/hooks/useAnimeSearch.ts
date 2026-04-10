import { useQuery } from "@tanstack/react-query";
import { api } from "../api/client";
import type { SearchFilters } from "../lib/types";

export function useAnimeSearch(filters: SearchFilters) {
  const normalized: SearchFilters = {
    ...filters,
    query: filters.query?.trim() || undefined,
  };

  const enabled = Boolean(
    normalized.query ||
      normalized.genres?.length ||
      normalized.year ||
      normalized.season ||
      normalized.format ||
      normalized.status,
  );

  return useQuery({
    queryKey: ["anime", "search", normalized],
    queryFn: () => api.searchAnime(normalized),
    enabled,
    staleTime: 5 * 60_000,
    placeholderData: (prev) => prev,
  });
}
