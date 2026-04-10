import { useEffect, useState } from "react";
import { Routes, Route } from "react-router-dom";
import { useAppStore } from "./store/appStore";
import { startSidecar, stopSidecar } from "./lib/sidecar";
import Layout from "./components/Layout";
import Home from "./pages/Home";
import Search from "./pages/Search";
import Library from "./pages/Library";
import AnimeDetail from "./pages/AnimeDetail";
import Settings from "./pages/Settings";

export default function App() {
  const sidecarReady = useAppStore((s) => s.sidecarReady);
  const setSidecarReady = useAppStore((s) => s.setSidecarReady);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    startSidecar()
      .then(() => setSidecarReady(true))
      .catch((err) => {
        console.error("Failed to start sidecar:", err);
        setError(err.message || "Failed to start sidecar");
      });

    return () => {
      stopSidecar();
    };
  }, [setSidecarReady]);

  if (!sidecarReady) {
    return (
      <div className="flex h-screen items-center justify-center bg-surface">
        <div className="text-center max-w-md">
          {error ? (
            <>
              <p className="mb-2 text-accent font-semibold">Failed to start</p>
              <p className="text-sm text-text-secondary whitespace-pre-line">{error}</p>
            </>
          ) : (
            <>
              <div className="mb-4 h-10 w-10 mx-auto animate-spin rounded-full border-4 border-accent border-t-transparent" />
              <p className="text-text-secondary">Starting AniShelf...</p>
            </>
          )}
        </div>
      </div>
    );
  }

  return (
    <Layout>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/search" element={<Search />} />
        <Route path="/library" element={<Library />} />
        <Route path="/anime/:id" element={<AnimeDetail />} />
        <Route path="/settings" element={<Settings />} />
      </Routes>
    </Layout>
  );
}
