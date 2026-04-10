import type { Episode } from "../lib/types";
import { useMarkEpisode, useWatch } from "../hooks/useEpisodes";

interface EpisodeListProps {
  anilistId: number;
  title: string;
  episodes: Episode[];
  inLibrary?: boolean;
}

export default function EpisodeList({
  anilistId,
  title,
  episodes,
  inLibrary = true,
}: EpisodeListProps) {
  const markEpisode = useMarkEpisode();
  const watch = useWatch();

  return (
    <div className="space-y-1">
      <div className="mb-2 flex items-baseline justify-between">
        <h3 className="text-sm font-semibold text-text-secondary uppercase tracking-wider">
          Episodes
        </h3>
        {!inLibrary && (
          <span className="text-xs text-text-secondary">
            Add to library to track watch progress
          </span>
        )}
      </div>
      {episodes.length === 0 && (
        <p className="text-sm text-text-secondary">No episodes available.</p>
      )}
      {episodes.map((ep) => (
        <div
          key={ep.number}
          className="flex items-center gap-3 rounded-md px-3 py-2 transition-colors hover:bg-surface-lighter"
        >
          {inLibrary && (
            <input
              type="checkbox"
              checked={ep.watched}
              onChange={() =>
                markEpisode.mutate({
                  anilistId,
                  num: ep.number,
                  watched: !ep.watched,
                })
              }
              className="h-4 w-4 rounded border-border accent-accent"
            />
          )}
          <span
            className={`flex-1 text-sm ${
              ep.watched ? "text-text-secondary line-through" : "text-text-primary"
            }`}
          >
            Episode {ep.number}
          </span>
          <button
            onClick={() =>
              watch.mutate({ title, episode: ep.number, mode: "ani-cli" })
            }
            disabled={watch.isPending}
            className="rounded bg-accent/20 px-2 py-1 text-xs text-accent transition-colors hover:bg-accent hover:text-white"
          >
            Play
          </button>
        </div>
      ))}
    </div>
  );
}
