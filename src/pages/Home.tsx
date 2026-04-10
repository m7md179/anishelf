import { Link } from "react-router-dom";
import { useLibrary } from "../hooks/useLibrary";
import {
  useTrending,
  useCurrentSeason,
  usePopular,
} from "../hooks/useDiscover";
import AnimeCard from "../components/AnimeCard";
import LoadingSpinner from "../components/LoadingSpinner";
import type { SearchResult } from "../lib/types";

const SEASON_LABEL: Record<string, string> = {
  WINTER: "Winter",
  SPRING: "Spring",
  SUMMER: "Summer",
  FALL: "Fall",
};

function formatSeason(season?: string, year?: number) {
  if (!season || !year) return "";
  return `${SEASON_LABEL[season] ?? season} ${year}`;
}

interface RowProps {
  title: string;
  results: SearchResult[] | undefined;
  isLoading: boolean;
}

function DiscoverRow({ title, results, isLoading }: RowProps) {
  if (isLoading) {
    return (
      <section>
        <h2 className="mb-4 text-lg font-semibold text-text-primary">{title}</h2>
        <div className="flex gap-4 overflow-x-auto pb-2">
          {Array.from({ length: 6 }).map((_, i) => (
            <div
              key={i}
              className="aspect-[3/4] w-40 flex-shrink-0 animate-pulse rounded-lg bg-surface-light"
            />
          ))}
        </div>
      </section>
    );
  }

  if (!results || results.length === 0) return null;

  return (
    <section>
      <h2 className="mb-4 text-lg font-semibold text-text-primary">{title}</h2>
      <div className="flex gap-4 overflow-x-auto pb-2">
        {results.map((r) => (
          <div key={r.id} className="relative w-40 flex-shrink-0">
            <AnimeCard
              anilistId={r.id}
              title={r.title_english ?? r.title_romaji}
              coverUrl={r.cover_url}
              totalEpisodes={r.total_episodes}
              averageScore={r.average_score}
            />
            {r.in_library && (
              <div className="pointer-events-none absolute top-2 left-2 rounded bg-accent/90 px-1.5 py-0.5 text-[10px] font-semibold uppercase tracking-wide text-white">
                In Library
              </div>
            )}
          </div>
        ))}
      </div>
    </section>
  );
}

export default function Home() {
  const watching = useLibrary("watching");
  const recent = useLibrary();
  const trending = useTrending();
  const current = useCurrentSeason();
  const popular = usePopular();

  if (watching.isLoading) return <LoadingSpinner />;

  const watchingList = watching.data ?? [];
  const recentList = (recent.data ?? []).slice(0, 12);

  return (
    <div className="space-y-8">
      {watchingList.length === 0 && recentList.length === 0 && (
        <div className="rounded-lg bg-surface-light p-6">
          <h1 className="mb-2 text-xl font-bold text-text-primary">
            Welcome to AniShelf
          </h1>
          <p className="mb-4 text-text-secondary">
            Browse the rows below or search for something specific to add to your
            library.
          </p>
          <Link
            to="/search"
            className="inline-block rounded-lg bg-accent px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-accent-hover"
          >
            Search Anime
          </Link>
        </div>
      )}

      {watchingList.length > 0 && (
        <section>
          <h2 className="mb-4 text-lg font-semibold text-text-primary">
            Continue Watching
          </h2>
          <div className="flex gap-4 overflow-x-auto pb-2">
            {watchingList.map((anime) => (
              <div key={anime.anilist_id} className="w-40 flex-shrink-0">
                <AnimeCard
                  anilistId={anime.anilist_id}
                  title={anime.title_english ?? anime.title_romaji}
                  coverUrl={anime.cover_url}
                  totalEpisodes={anime.total_episodes}
                  currentEpisode={anime.current_episode}
                  status={anime.status}
                />
              </div>
            ))}
          </div>
        </section>
      )}

      <DiscoverRow
        title="Trending Now"
        results={trending.data}
        isLoading={trending.isLoading}
      />

      <DiscoverRow
        title={`This Season${
          current.data ? ` — ${formatSeason(current.data.season, current.data.year)}` : ""
        }`}
        results={current.data?.results}
        isLoading={current.isLoading}
      />

      <DiscoverRow
        title="All Time Popular"
        results={popular.data}
        isLoading={popular.isLoading}
      />

      {recentList.length > 0 && (
        <section>
          <h2 className="mb-4 text-lg font-semibold text-text-primary">
            Recently Updated
          </h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
            {recentList.map((anime) => (
              <AnimeCard
                key={anime.anilist_id}
                anilistId={anime.anilist_id}
                title={anime.title_english ?? anime.title_romaji}
                coverUrl={anime.cover_url}
                totalEpisodes={anime.total_episodes}
                currentEpisode={anime.current_episode}
                status={anime.status}
              />
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
