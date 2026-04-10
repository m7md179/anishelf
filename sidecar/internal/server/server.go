package server

import (
	"net/http"

	"anishelf-go/internal/anilist"
	"anishelf-go/internal/db"
	"anishelf-go/internal/handler"
)

func New(database *db.DB) *http.Server {
	al := anilist.NewClient()

	animeH := handler.NewAnimeHandler(database, al)
	libraryH := handler.NewLibraryHandler(database, al)
	episodeH := handler.NewEpisodeHandler(database)
	watchH := handler.NewWatchHandler(database)
	settingsH := handler.NewSettingsHandler(database)
	discoverH := handler.NewDiscoverHandler(database, al)

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Anime (AniList proxy)
	mux.HandleFunc("GET /anime/search", animeH.Search)
	mux.HandleFunc("GET /anime/{id}", animeH.GetAnime)

	// Discover
	mux.HandleFunc("GET /discover/trending", discoverH.Trending)
	mux.HandleFunc("GET /discover/popular", discoverH.Popular)
	mux.HandleFunc("GET /discover/season", discoverH.Season)

	// Library
	mux.HandleFunc("GET /library", libraryH.List)
	mux.HandleFunc("POST /library/{id}", libraryH.Add)
	mux.HandleFunc("PUT /library/{id}/progress", libraryH.UpdateProgress)
	mux.HandleFunc("DELETE /library/{id}", libraryH.Remove)

	// Episodes
	mux.HandleFunc("GET /library/{id}/episodes", episodeH.List)
	mux.HandleFunc("PUT /library/{id}/episodes/{num}", episodeH.Mark)

	// Watch
	mux.HandleFunc("POST /watch", watchH.Watch)

	// Settings
	mux.HandleFunc("GET /settings", settingsH.Get)
	mux.HandleFunc("PUT /settings", settingsH.Put)

	return &http.Server{
		Addr:    "localhost:7491",
		Handler: cors(mux),
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		// Allow Tauri and Vite dev server
		if origin == "http://localhost:1420" || origin == "tauri://localhost" || origin == "https://tauri.localhost" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
