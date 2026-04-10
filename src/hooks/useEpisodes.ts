import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "../api/client";

export function useEpisodes(anilistId: number) {
  return useQuery({
    queryKey: ["episodes", anilistId],
    queryFn: () => api.getEpisodes(anilistId),
    enabled: anilistId > 0,
  });
}

export function useMarkEpisode() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      anilistId,
      num,
      watched,
    }: {
      anilistId: number;
      num: number;
      watched: boolean;
    }) => api.markEpisode(anilistId, num, watched),
    onSuccess: (_data, vars) => {
      qc.invalidateQueries({ queryKey: ["episodes", vars.anilistId] });
      qc.invalidateQueries({ queryKey: ["anime", "detail", vars.anilistId] });
      qc.invalidateQueries({ queryKey: ["library"] });
    },
  });
}

export function useWatch() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      title,
      episode,
      mode,
    }: {
      title: string;
      episode: number;
      mode: string;
    }) => api.watch(title, episode, mode),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["episodes"] });
      qc.invalidateQueries({ queryKey: ["library"] });
    },
  });
}
