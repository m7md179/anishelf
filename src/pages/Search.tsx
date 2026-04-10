import { useCallback, useMemo, useState } from "react";
import { useAnimeSearch } from "../hooks/useAnimeSearch";
import { useAddToLibrary } from "../hooks/useLibrary";
import AnimeCard from "../components/AnimeCard";
import SearchBar from "../components/SearchBar";
import LoadingSpinner from "../components/LoadingSpinner";
import {
  ANILIST_FORMATS,
  ANILIST_GENRES,
  ANILIST_SEASONS,
  ANILIST_STATUSES,
  type LibraryStatus,
  type SearchFilters,
} from "../lib/types";

const CURRENT_YEAR = new Date().getFullYear();
const YEARS = Array.from({ length: CURRENT_YEAR - 1969 }, (_, i) => CURRENT_YEAR + 1 - i);

const EMPTY_FILTERS: SearchFilters = {};

export default function Search() {
  const [query, setQuery] = useState("");
  const [filters, setFilters] = useState<SearchFilters>(EMPTY_FILTERS);
  const [addMenuId, setAddMenuId] = useState<number | null>(null);

  const combined = useMemo<SearchFilters>(
    () => ({ ...filters, query }),
    [filters, query],
  );

  const { data: results, isLoading, isFetching } = useAnimeSearch(combined);
  const addToLibrary = useAddToLibrary();

  const handleAdd = useCallback(
    (anilistId: number, status: LibraryStatus) => {
      addToLibrary.mutate({ anilistId, status });
      setAddMenuId(null);
    },
    [addToLibrary],
  );

  const toggleGenre = (genre: string) => {
    setFilters((f) => {
      const current = f.genres ?? [];
      const next = current.includes(genre)
        ? current.filter((g) => g !== genre)
        : [...current, genre];
      return { ...f, genres: next.length ? next : undefined };
    });
  };

  const updateFilter = <K extends keyof SearchFilters>(
    key: K,
    value: SearchFilters[K] | "",
  ) => {
    setFilters((f) => ({ ...f, [key]: value === "" ? undefined : value }));
  };

  const clearAll = () => {
    setFilters(EMPTY_FILTERS);
    setQuery("");
  };

  const hasFilters =
    !!query.trim() ||
    !!filters.genres?.length ||
    !!filters.year ||
    !!filters.season ||
    !!filters.format ||
    !!filters.status;

  return (
    <div className="space-y-6">
      <h1 className="text-xl font-bold text-text-primary">Search</h1>
      <SearchBar value={query} onChange={setQuery} />

      <div className="space-y-3">
        <div className="flex flex-wrap gap-2">
          <FilterSelect
            label="Year"
            value={filters.year ? String(filters.year) : ""}
            onChange={(v) => updateFilter("year", v ? Number(v) : undefined)}
            options={YEARS.map((y) => ({ value: String(y), label: String(y) }))}
          />
          <FilterSelect
            label="Season"
            value={filters.season ?? ""}
            onChange={(v) => updateFilter("season", v)}
            options={ANILIST_SEASONS.map((s) => ({ value: s.value, label: s.label }))}
          />
          <FilterSelect
            label="Format"
            value={filters.format ?? ""}
            onChange={(v) => updateFilter("format", v)}
            options={ANILIST_FORMATS.map((f) => ({ value: f.value, label: f.label }))}
          />
          <FilterSelect
            label="Airing Status"
            value={filters.status ?? ""}
            onChange={(v) => updateFilter("status", v)}
            options={ANILIST_STATUSES.map((s) => ({ value: s.value, label: s.label }))}
          />
          {hasFilters && (
            <button
              onClick={clearAll}
              className="rounded-lg border border-border bg-surface-light px-3 py-1.5 text-xs text-text-secondary transition-colors hover:bg-surface-lighter"
            >
              Clear filters
            </button>
          )}
        </div>

        <div>
          <div className="mb-1 text-xs font-medium text-text-secondary">Genres</div>
          <div className="flex flex-wrap gap-1.5">
            {ANILIST_GENRES.map((g) => {
              const active = filters.genres?.includes(g) ?? false;
              return (
                <button
                  key={g}
                  onClick={() => toggleGenre(g)}
                  className={
                    "rounded-full px-3 py-1 text-xs transition-colors " +
                    (active
                      ? "bg-accent text-white"
                      : "border border-border bg-surface-light text-text-secondary hover:bg-surface-lighter")
                  }
                >
                  {g}
                </button>
              );
            })}
          </div>
        </div>
      </div>

      {isLoading && !results && <LoadingSpinner />}

      {!hasFilters && !results && (
        <p className="text-center text-text-secondary">
          Type a title or pick a filter to start browsing.
        </p>
      )}

      {results && results.length === 0 && hasFilters && !isFetching && (
        <p className="text-center text-text-secondary">No results found.</p>
      )}

      {results && results.length > 0 && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
          {results.map((anime) => (
            <div key={anime.id} className="relative">
              <AnimeCard
                anilistId={anime.id}
                title={anime.title_english ?? anime.title_romaji}
                coverUrl={anime.cover_url}
                totalEpisodes={anime.total_episodes}
                averageScore={anime.average_score}
                onAdd={
                  anime.in_library ? undefined : () => setAddMenuId(anime.id)
                }
              />
              {addMenuId === anime.id && (
                <div className="absolute right-0 bottom-16 z-10 w-36 rounded-lg border border-border bg-surface-light p-1 shadow-lg">
                  {(
                    [
                      "watching",
                      "plan_to_watch",
                      "completed",
                      "on_hold",
                      "dropped",
                    ] as LibraryStatus[]
                  ).map((status) => (
                    <button
                      key={status}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleAdd(anime.id, status);
                      }}
                      className="w-full rounded px-2 py-1.5 text-left text-xs text-text-primary transition-colors hover:bg-surface-lighter"
                    >
                      {status
                        .replace(/_/g, " ")
                        .replace(/\b\w/g, (c) => c.toUpperCase())}
                    </button>
                  ))}
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

interface FilterSelectProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
  options: { value: string; label: string }[];
}

function FilterSelect({ label, value, onChange, options }: FilterSelectProps) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      className={
        "rounded-lg border px-3 py-1.5 text-xs transition-colors " +
        (value
          ? "border-accent bg-accent/10 text-text-primary"
          : "border-border bg-surface-light text-text-secondary hover:bg-surface-lighter")
      }
    >
      <option value="">{label}</option>
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  );
}
