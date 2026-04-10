import { create } from "zustand";
import type { LibraryStatus } from "../lib/types";

interface AppState {
  sidecarReady: boolean;
  setSidecarReady: (v: boolean) => void;

  activeFilter: LibraryStatus | "all";
  setActiveFilter: (f: LibraryStatus | "all") => void;

  searchQuery: string;
  setSearchQuery: (q: string) => void;

  viewMode: "grid" | "list";
  setViewMode: (m: "grid" | "list") => void;
}

export const useAppStore = create<AppState>((set) => ({
  sidecarReady: false,
  setSidecarReady: (v) => set({ sidecarReady: v }),

  activeFilter: "all",
  setActiveFilter: (f) => set({ activeFilter: f }),

  searchQuery: "",
  setSearchQuery: (q) => set({ searchQuery: q }),

  viewMode: "grid",
  setViewMode: (m) => set({ viewMode: m }),
}));
