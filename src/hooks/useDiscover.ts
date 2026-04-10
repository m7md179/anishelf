import { useQuery } from "@tanstack/react-query";
import { api } from "../api/client";

export function useTrending() {
  return useQuery({
    queryKey: ["discover", "trending"],
    queryFn: api.trending,
    staleTime: 30 * 60_000,
  });
}

export function usePopular() {
  return useQuery({
    queryKey: ["discover", "popular"],
    queryFn: api.popular,
    staleTime: 60 * 60_000,
  });
}

export function useCurrentSeason() {
  return useQuery({
    queryKey: ["discover", "season", "current"],
    queryFn: api.currentSeason,
    staleTime: 30 * 60_000,
  });
}
