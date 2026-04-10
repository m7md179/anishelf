package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"anishelf-go/internal/anilist"
	"anishelf-go/internal/db"
)

type AnimeHandler struct {
	db     *db.DB
	anilist *anilist.Client
}

func NewAnimeHandler(db *db.DB, al *anilist.Client) *AnimeHandler {
	return &AnimeHandler{db: db, anilist: al}
}

func (h *AnimeHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filters := anilist.SearchFilters{
		Query:  q.Get("q"),
		Season: q.Get("season"),
		Format: q.Get("format"),
		Status: q.Get("status"),
	}
	if y := q.Get("year"); y != "" {
		if v, err := strconv.Atoi(y); err == nil {
			filters.Year = v
		}
	}
	if g := q.Get("genres"); g != "" {
		for _, s := range strings.Split(g, ",") {
			if s = strings.TrimSpace(s); s != "" {
				filters.Genres = append(filters.Genres, s)
			}
		}
	}

	if filters.Query == "" && len(filters.Genres) == 0 && filters.Year == 0 &&
		filters.Season == "" && filters.Format == "" && filters.Status == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "search query or at least one filter required"})
		return
	}

	page := 1
	if p := q.Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	results, err := h.anilist.Search(filters, page)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Mark which results are in library
	for i := range results {
		results[i].InLibrary = h.db.HasAnilistID(results[i].ID)
	}

	writeJSON(w, http.StatusOK, results)
}

func (h *AnimeHandler) GetAnime(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	// Try local DB first
	local, localErr := h.db.GetAnimeByAnilistID(id)

	// Fetch from AniList for fresh metadata
	remote, err := h.anilist.GetAnime(id)
	if err != nil {
		if localErr == nil {
			writeJSON(w, http.StatusOK, local)
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Merge local data into remote
	if localErr == nil {
		remote.ID = local.ID
		remote.Status = local.Status
		remote.CurrentEpisode = local.CurrentEpisode
		remote.Score = local.Score
		remote.Notes = local.Notes
		remote.StartedAt = local.StartedAt
		remote.CompletedAt = local.CompletedAt
		remote.UpdatedAt = local.UpdatedAt
	}

	writeJSON(w, http.StatusOK, remote)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
