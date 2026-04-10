import type {
  Anime,
  Episode,
  SearchFilters,
  SearchResult,
  Settings,
} from "../lib/types";

const BASE = "http://localhost:7491";

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...options,
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(`API ${res.status}: ${text}`);
  }
  return res.json();
}

export const api = {
  // Search
  searchAnime: (filters: SearchFilters) => {
    const params = new URLSearchParams();
    if (filters.query) params.set("q", filters.query);
    if (filters.genres?.length) params.set("genres", filters.genres.join(","));
    if (filters.year) params.set("year", String(filters.year));
    if (filters.season) params.set("season", filters.season);
    if (filters.format) params.set("format", filters.format);
    if (filters.status) params.set("status", filters.status);
    return request<SearchResult[]>(`/anime/search?${params.toString()}`);
  },

  // Discover
  trending: () => request<SearchResult[]>("/discover/trending"),
  popular: () => request<SearchResult[]>("/discover/popular"),
  currentSeason: () =>
    request<{ season: string; year: number; results: SearchResult[] }>(
      "/discover/season"
    ),

  // Anime detail
  getAnime: (id: number) => request<Anime>(`/anime/${id}`),

  // Library
  getLibrary: (status?: string) =>
    request<Anime[]>(`/library${status ? `?status=${status}` : ""}`),

  addToLibrary: (anilistId: number, status: string) =>
    request<Anime>(`/library/${anilistId}`, {
      method: "POST",
      body: JSON.stringify({ status }),
    }),

  updateProgress: (anilistId: number, data: Record<string, unknown>) =>
    request<Anime>(`/library/${anilistId}/progress`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),

  removeFromLibrary: (anilistId: number) =>
    request<void>(`/library/${anilistId}`, { method: "DELETE" }),

  // Episodes
  getEpisodes: (anilistId: number) =>
    request<Episode[]>(`/library/${anilistId}/episodes`),

  markEpisode: (anilistId: number, num: number, watched: boolean) =>
    request<Episode>(`/library/${anilistId}/episodes/${num}`, {
      method: "PUT",
      body: JSON.stringify({ watched }),
    }),

  // Watch
  watch: (title: string, episode: number, mode: string) =>
    request<{ launched: boolean }>("/watch", {
      method: "POST",
      body: JSON.stringify({ title, episode, mode }),
    }),

  // Settings
  getSettings: () => request<Settings>("/settings"),

  putSettings: (s: Partial<Settings>) =>
    request<Settings>("/settings", {
      method: "PUT",
      body: JSON.stringify(s),
    }),
};
