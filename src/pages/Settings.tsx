import { useState, useEffect } from "react";
import { useSettings, useUpdateSettings } from "../hooks/useSettings";
import LoadingSpinner from "../components/LoadingSpinner";

export default function Settings() {
  const { data: settings, isLoading } = useSettings();
  const updateSettings = useUpdateSettings();
  const [form, setForm] = useState({
    player: "mpv",
    ani_cli_path: "ani-cli",
    stream_quality: "best",
    local_library_path: "",
    title_language: "romaji",
  });
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (settings) {
      setForm((prev) => ({ ...prev, ...settings }));
    }
  }, [settings]);

  if (isLoading) return <LoadingSpinner />;

  const handleSave = () => {
    updateSettings.mutate(form, {
      onSuccess: () => {
        setSaved(true);
        setTimeout(() => setSaved(false), 2000);
      },
    });
  };

  return (
    <div className="mx-auto max-w-lg space-y-6">
      <h1 className="text-xl font-bold text-text-primary">Settings</h1>

      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-text-secondary mb-1">
            Video Player
          </label>
          <select
            value={form.player}
            onChange={(e) => setForm({ ...form, player: e.target.value })}
            className="w-full rounded border border-border bg-surface-light px-3 py-2 text-sm text-text-primary"
          >
            <option value="mpv">mpv</option>
            <option value="vlc">VLC</option>
            <option value="iina">IINA</option>
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium text-text-secondary mb-1">
            ani-cli Path
          </label>
          <input
            type="text"
            value={form.ani_cli_path}
            onChange={(e) => setForm({ ...form, ani_cli_path: e.target.value })}
            className="w-full rounded border border-border bg-surface-light px-3 py-2 text-sm text-text-primary"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-text-secondary mb-1">
            Stream Quality
          </label>
          <select
            value={form.stream_quality}
            onChange={(e) => setForm({ ...form, stream_quality: e.target.value })}
            className="w-full rounded border border-border bg-surface-light px-3 py-2 text-sm text-text-primary"
          >
            <option value="best">Best</option>
            <option value="1080">1080p</option>
            <option value="720">720p</option>
            <option value="480">480p</option>
            <option value="360">360p</option>
          </select>
        </div>

        <div>
          <label className="block text-sm font-medium text-text-secondary mb-1">
            Local Library Path
          </label>
          <input
            type="text"
            value={form.local_library_path}
            onChange={(e) => setForm({ ...form, local_library_path: e.target.value })}
            placeholder="/path/to/anime/folder"
            className="w-full rounded border border-border bg-surface-light px-3 py-2 text-sm text-text-primary placeholder:text-text-secondary"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-text-secondary mb-1">
            Title Language
          </label>
          <select
            value={form.title_language}
            onChange={(e) => setForm({ ...form, title_language: e.target.value })}
            className="w-full rounded border border-border bg-surface-light px-3 py-2 text-sm text-text-primary"
          >
            <option value="romaji">Romaji</option>
            <option value="english">English</option>
          </select>
        </div>

        <button
          onClick={handleSave}
          disabled={updateSettings.isPending}
          className="rounded-lg bg-accent px-6 py-2 font-medium text-white transition-colors hover:bg-accent-hover disabled:opacity-50"
        >
          {updateSettings.isPending ? "Saving..." : saved ? "Saved!" : "Save Settings"}
        </button>
      </div>
    </div>
  );
}
