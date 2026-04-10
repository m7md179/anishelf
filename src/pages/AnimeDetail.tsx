import { useMemo } from "react";
import { useParams } from "react-router-dom";
import { useAnimeDetail } from "../hooks/useAnimeDetail";
import { useEpisodes } from "../hooks/useEpisodes";
import { useAddToLibrary, useUpdateProgress } from "../hooks/useLibrary";
import EpisodeList from "../components/EpisodeList";
import StatusBadge from "../components/StatusBadge";
import LoadingSpinner from "../components/LoadingSpinner";
import type { Episode, LibraryStatus } from "../lib/types";

const statuses: LibraryStatus[] = [
  "watching",
  "completed",
  "plan_to_watch",
  "on_hold",
  "dropped",
];

export default function AnimeDetail() {
  const { id } = useParams<{ id: string }>();
  const anilistId = Number(id);
  const { data: anime, isLoading } = useAnimeDetail(anilistId);
  const { data: episodes } = useEpisodes(anilistId);
  const addToLibrary = useAddToLibrary();
  const updateProgress = useUpdateProgress();

  const inLibrary = anime?.status != null;

  // When the show isn't in the library yet, the sidecar has no episode rows,
  // so synthesize a placeholder list from AniList's `total_episodes` so the
  // user can preview/play episodes before adding it.
  const previewEpisodes = useMemo<Episode[]>(() => {
    if (!anime?.total_episodes) return [];
    return Array.from({ length: anime.total_episodes }, (_, i) => ({
      id: 0,
      anime_id: 0,
      number: i + 1,
      watched: false,
      watched_at: null,
    }));
  }, [anime?.total_episodes]);

  if (isLoading || !anime) return <LoadingSpinner />;

  const title = anime.title_english ?? anime.title_romaji;
  const displayedEpisodes = inLibrary ? episodes ?? [] : previewEpisodes;

  return (
    <div className="space-y-6">
      {/* Banner */}
      {anime.banner_url && (
        <div className="-mx-6 -mt-6 h-48 overflow-hidden">
          <img
            src={anime.banner_url}
            alt=""
            className="h-full w-full object-cover opacity-60"
          />
        </div>
      )}

      <div className="flex flex-col gap-6 lg:flex-row">
        {/* Left Column */}
        <div className="w-full space-y-4 lg:w-80 lg:flex-shrink-0">
          {anime.cover_url && (
            <img
              src={anime.cover_url}
              alt={title}
              className="w-full rounded-lg shadow-lg"
            />
          )}

          <div>
            <h1 className="text-xl font-bold text-text-primary">{title}</h1>
            {anime.title_english && anime.title_romaji !== anime.title_english && (
              <p className="text-sm text-text-secondary">{anime.title_romaji}</p>
            )}
          </div>

          {anime.genres && (
            <div className="flex flex-wrap gap-1">
              {anime.genres.map((g) => (
                <span
                  key={g}
                  className="rounded bg-surface-lighter px-2 py-0.5 text-xs text-text-secondary"
                >
                  {g}
                </span>
              ))}
            </div>
          )}

          <div className="space-y-2 text-sm text-text-secondary">
            {anime.airing_status && <p>Status: {anime.airing_status}</p>}
            {anime.total_episodes && <p>Episodes: {anime.total_episodes}</p>}
            {anime.average_score != null && <p>Score: {anime.average_score}%</p>}
          </div>

          {/* Library Actions */}
          {!inLibrary ? (
            <div className="space-y-2">
              <p className="text-xs font-semibold text-text-secondary uppercase tracking-wider">
                Add to Library
              </p>
              <div className="flex flex-wrap gap-1">
                {statuses.map((s) => (
                  <button
                    key={s}
                    onClick={() => addToLibrary.mutate({ anilistId, status: s })}
                    className="rounded bg-surface-lighter px-2 py-1 text-xs text-text-primary hover:bg-accent hover:text-white transition-colors"
                  >
                    {s.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase())}
                  </button>
                ))}
              </div>
            </div>
          ) : (
            <div className="space-y-3">
              {anime.status && <StatusBadge status={anime.status} />}

              <div>
                <label className="block text-xs text-text-secondary mb-1">Status</label>
                <select
                  value={anime.status ?? ""}
                  onChange={(e) =>
                    updateProgress.mutate({
                      anilistId,
                      data: { status: e.target.value },
                    })
                  }
                  className="w-full rounded border border-border bg-surface-light px-2 py-1.5 text-sm text-text-primary"
                >
                  {statuses.map((s) => (
                    <option key={s} value={s}>
                      {s.replace(/_/g, " ").replace(/\b\w/g, (c) => c.toUpperCase())}
                    </option>
                  ))}
                </select>
              </div>

              <div>
                <label className="block text-xs text-text-secondary mb-1">
                  Progress: {anime.current_episode} / {anime.total_episodes ?? "?"}
                </label>
                <div className="flex items-center gap-2">
                  <button
                    onClick={() =>
                      updateProgress.mutate({
                        anilistId,
                        data: { current_episode: Math.max(0, anime.current_episode - 1) },
                      })
                    }
                    className="rounded bg-surface-lighter px-3 py-1 text-sm text-text-primary hover:bg-surface"
                  >
                    -
                  </button>
                  <div className="flex-1 h-2 rounded-full bg-surface overflow-hidden">
                    <div
                      className="h-full bg-accent rounded-full transition-all"
                      style={{
                        width: anime.total_episodes
                          ? `${(anime.current_episode / anime.total_episodes) * 100}%`
                          : "0%",
                      }}
                    />
                  </div>
                  <button
                    onClick={() =>
                      updateProgress.mutate({
                        anilistId,
                        data: { current_episode: anime.current_episode + 1 },
                      })
                    }
                    className="rounded bg-surface-lighter px-3 py-1 text-sm text-text-primary hover:bg-surface"
                  >
                    +
                  </button>
                </div>
              </div>

              <div>
                <label className="block text-xs text-text-secondary mb-1">Score</label>
                <select
                  value={anime.score ?? ""}
                  onChange={(e) =>
                    updateProgress.mutate({
                      anilistId,
                      data: { score: e.target.value ? Number(e.target.value) : null },
                    })
                  }
                  className="w-full rounded border border-border bg-surface-light px-2 py-1.5 text-sm text-text-primary"
                >
                  <option value="">Not rated</option>
                  {[10, 9, 8, 7, 6, 5, 4, 3, 2, 1].map((n) => (
                    <option key={n} value={n}>
                      {n} / 10
                    </option>
                  ))}
                </select>
              </div>
            </div>
          )}

          {anime.synopsis && (
            <div>
              <p className="text-xs font-semibold text-text-secondary uppercase tracking-wider mb-1">
                Synopsis
              </p>
              <p
                className="text-sm text-text-secondary leading-relaxed"
                dangerouslySetInnerHTML={{ __html: anime.synopsis }}
              />
            </div>
          )}
        </div>

        {/* Right Column — Episodes */}
        <div className="flex-1 min-w-0">
          <EpisodeList
            anilistId={anilistId}
            title={anime.title_romaji}
            episodes={displayedEpisodes}
            inLibrary={inLibrary}
          />
        </div>
      </div>
    </div>
  );
}
