import { useQuery } from "@tanstack/react-query";
import { api } from "../api/client";

export function useAnimeDetail(id: number) {
  return useQuery({
    queryKey: ["anime", "detail", id],
    queryFn: () => api.getAnime(id),
    enabled: id > 0,
  });
}
