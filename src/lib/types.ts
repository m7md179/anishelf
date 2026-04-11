export type LibraryStatus =
  | "watching"
  | "completed"
  | "plan_to_watch"
  | "on_hold"
  | "dropped";

export interface Anime {
  id: number;
  anilist_id: number;
  title_romaji: string;
  title_english: string | null;
  cover_url: string | null;
  banner_url: string | null;
  total_episodes: number | null;
  status: LibraryStatus | null;
  current_episode: number;
  score: number | null;
  notes: string | null;
  synopsis: string | null;
  genres: string[] | null;
  average_score: number | null;
  airing_status: string | null;
  started_at: string | null;
  completed_at: string | null;
  updated_at: string;
  relations?: RelatedAnime[];
  recommendations?: RelatedAnime[];
}

export interface RelatedAnime {
  id: number;
  /** Only present on entries from `relations` (PREQUEL, SEQUEL, SPIN_OFF, …). */
  relation_type?: string;
  title_romaji: string;
  title_english: string | null;
  cover_url: string | null;
  format?: string | null;
  total_episodes: number | null;
  average_score: number | null;
  airing_status: string | null;
}

export interface Episode {
  id: number;
  anime_id: number;
  number: number;
  watched: boolean;
  watched_at: string | null;
}

export interface Settings {
  player: string;
  ani_cli_path: string;
  stream_quality: string;
  local_library_path: string;
  title_language: string;
  [key: string]: string;
}

export interface SearchFilters {
  query?: string;
  genres?: string[];
  year?: number;
  season?: string;
  format?: string;
  status?: string;
}

export const ANILIST_GENRES = [
  "Action",
  "Adventure",
  "Comedy",
  "Drama",
  "Ecchi",
  "Fantasy",
  "Horror",
  "Mahou Shoujo",
  "Mecha",
  "Music",
  "Mystery",
  "Psychological",
  "Romance",
  "Sci-Fi",
  "Slice of Life",
  "Sports",
  "Supernatural",
  "Thriller",
] as const;

export const ANILIST_SEASONS = [
  { value: "WINTER", label: "Winter" },
  { value: "SPRING", label: "Spring" },
  { value: "SUMMER", label: "Summer" },
  { value: "FALL", label: "Fall" },
] as const;

export const ANILIST_FORMATS = [
  { value: "TV", label: "TV" },
  { value: "TV_SHORT", label: "TV Short" },
  { value: "MOVIE", label: "Movie" },
  { value: "SPECIAL", label: "Special" },
  { value: "OVA", label: "OVA" },
  { value: "ONA", label: "ONA" },
  { value: "MUSIC", label: "Music" },
] as const;

export const ANILIST_STATUSES = [
  { value: "RELEASING", label: "Releasing" },
  { value: "FINISHED", label: "Finished" },
  { value: "NOT_YET_RELEASED", label: "Not Yet Released" },
  { value: "CANCELLED", label: "Cancelled" },
  { value: "HIATUS", label: "Hiatus" },
] as const;

export interface SearchResult {
  id: number;
  title_romaji: string;
  title_english: string | null;
  cover_url: string | null;
  total_episodes: number | null;
  average_score: number | null;
  airing_status: string | null;
  genres: string[] | null;
  synopsis: string | null;
  in_library: boolean;
}
