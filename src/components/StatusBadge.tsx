import type { LibraryStatus } from "../lib/types";

const colors: Record<LibraryStatus, string> = {
  watching: "bg-blue-500/80",
  completed: "bg-green-500/80",
  plan_to_watch: "bg-yellow-500/80",
  on_hold: "bg-orange-500/80",
  dropped: "bg-red-500/80",
};

const labels: Record<LibraryStatus, string> = {
  watching: "Watching",
  completed: "Completed",
  plan_to_watch: "Plan to Watch",
  on_hold: "On Hold",
  dropped: "Dropped",
};

export default function StatusBadge({ status }: { status: LibraryStatus }) {
  return (
    <span
      className={`rounded px-1.5 py-0.5 text-[10px] font-semibold text-white ${colors[status]}`}
    >
      {labels[status]}
    </span>
  );
}
