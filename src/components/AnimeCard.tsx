import { useNavigate } from "react-router-dom";
import type { LibraryStatus } from "../lib/types";
import StatusBadge from "./StatusBadge";

interface AnimeCardProps {
  anilistId: number;
  title: string;
  coverUrl: string | null;
  totalEpisodes: number | null;
  currentEpisode?: number;
  status?: LibraryStatus | null;
  averageScore?: number | null;
  onAdd?: () => void;
}

export default function AnimeCard({
  anilistId,
  title,
  coverUrl,
  totalEpisodes,
  currentEpisode,
  status,
  averageScore,
  onAdd,
}: AnimeCardProps) {
  const navigate = useNavigate();

  const progress =
    currentEpisode != null && totalEpisodes
      ? Math.round((currentEpisode / totalEpisodes) * 100)
      : null;

  return (
    <div
      onClick={() => navigate(`/anime/${anilistId}`)}
      className="group cursor-pointer overflow-hidden rounded-lg bg-surface-light transition-transform hover:scale-[1.02]"
    >
      <div className="relative aspect-[3/4] overflow-hidden">
        {coverUrl ? (
          <img
            src={coverUrl}
            alt={title}
            className="h-full w-full object-cover transition-transform group-hover:scale-105"
            loading="lazy"
          />
        ) : (
          <div className="flex h-full items-center justify-center bg-surface-lighter text-text-secondary">
            No Image
          </div>
        )}
        {averageScore != null && (
          <div className="absolute top-2 right-2 rounded bg-black/70 px-1.5 py-0.5 text-xs font-medium text-white">
            {averageScore}%
          </div>
        )}
        {status && (
          <div className="absolute top-2 left-2">
            <StatusBadge status={status} />
          </div>
        )}
        {onAdd && !status && (
          <button
            onClick={(e) => {
              e.stopPropagation();
              onAdd();
            }}
            className="absolute bottom-2 right-2 rounded bg-accent px-2 py-1 text-xs font-medium text-white opacity-0 transition-opacity hover:bg-accent-hover group-hover:opacity-100"
          >
            + Add
          </button>
        )}
      </div>
      <div className="p-2">
        <h3 className="truncate text-sm font-medium text-text-primary" title={title}>
          {title}
        </h3>
        <div className="mt-1 flex items-center justify-between text-xs text-text-secondary">
          {currentEpisode != null ? (
            <span>
              {currentEpisode} / {totalEpisodes ?? "?"}
            </span>
          ) : (
            <span>{totalEpisodes ? `${totalEpisodes} eps` : ""}</span>
          )}
        </div>
        {progress != null && (
          <div className="mt-1 h-1 w-full overflow-hidden rounded-full bg-surface">
            <div
              className="h-full rounded-full bg-accent transition-all"
              style={{ width: `${progress}%` }}
            />
          </div>
        )}
      </div>
    </div>
  );
}
