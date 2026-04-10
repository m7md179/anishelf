import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "../api/client";

export function useLibrary(status?: string) {
  return useQuery({
    queryKey: ["library", status ?? "all"],
    queryFn: () => api.getLibrary(status === "all" ? undefined : status),
  });
}

export function useAddToLibrary() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ anilistId, status }: { anilistId: number; status: string }) =>
      api.addToLibrary(anilistId, status),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["library"] });
    },
  });
}

export function useUpdateProgress() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      anilistId,
      data,
    }: {
      anilistId: number;
      data: Record<string, unknown>;
    }) => api.updateProgress(anilistId, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["library"] });
      qc.invalidateQueries({ queryKey: ["anime"] });
    },
  });
}

export function useRemoveFromLibrary() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (anilistId: number) => api.removeFromLibrary(anilistId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["library"] });
    },
  });
}
