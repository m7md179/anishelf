import { useAppStore } from "../store/appStore";
import { useLibrary } from "../hooks/useLibrary";
import AnimeCard from "../components/AnimeCard";
import FilterBar from "../components/FilterBar";
import LoadingSpinner from "../components/LoadingSpinner";

export default function Library() {
  const activeFilter = useAppStore((s) => s.activeFilter);
  const setActiveFilter = useAppStore((s) => s.setActiveFilter);

  const { data: library, isLoading } = useLibrary(
    activeFilter === "all" ? undefined : activeFilter,
  );

  return (
    <div className="space-y-6">
      <h1 className="text-xl font-bold text-text-primary">Library</h1>
      <FilterBar active={activeFilter} onChange={setActiveFilter} />

      {isLoading && <LoadingSpinner />}

      {library && library.length === 0 && (
        <p className="text-center py-12 text-text-secondary">
          {activeFilter === "all"
            ? "Your library is empty. Search for anime to get started!"
            : "No anime with this status."}
        </p>
      )}

      {library && library.length > 0 && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6">
          {library.map((anime) => (
            <AnimeCard
              key={anime.anilist_id}
              anilistId={anime.anilist_id}
              title={anime.title_english ?? anime.title_romaji}
              coverUrl={anime.cover_url}
              totalEpisodes={anime.total_episodes}
              currentEpisode={anime.current_episode}
              status={anime.status}
              averageScore={anime.average_score}
            />
          ))}
        </div>
      )}
    </div>
  );
}
