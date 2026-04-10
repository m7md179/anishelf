package handler

import (
	"net/http"
	"strconv"
	"time"

	"anishelf-go/internal/anilist"
	"anishelf-go/internal/db"
	"anishelf-go/internal/models"
)

type DiscoverHandler struct {
	db      *db.DB
	anilist *anilist.Client
}

func NewDiscoverHandler(db *db.DB, al *anilist.Client) *DiscoverHandler {
	return &DiscoverHandler{db: db, anilist: al}
}

// seasonForMonth maps a calendar month to AniList's MediaSeason enum.
func seasonForMonth(m time.Month) string {
	switch {
	case m >= time.January && m <= time.March:
		return "WINTER"
	case m >= time.April && m <= time.June:
		return "SPRING"
	case m >= time.July && m <= time.September:
		return "SUMMER"
	default:
		return "FALL"
	}
}

func currentSeason(now time.Time) (string, int) {
	return seasonForMonth(now.Month()), now.Year()
}

func (h *DiscoverHandler) Trending(w http.ResponseWriter, r *http.Request) {
	results, err := h.anilist.Trending(pageParam(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.markInLibrary(results)
	writeJSON(w, http.StatusOK, results)
}

func (h *DiscoverHandler) Popular(w http.ResponseWriter, r *http.Request) {
	results, err := h.anilist.Popular(pageParam(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.markInLibrary(results)
	writeJSON(w, http.StatusOK, results)
}

func (h *DiscoverHandler) Season(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	season, year := currentSeason(now)
	if s := r.URL.Query().Get("season"); s != "" {
		season = s
	}
	if y := r.URL.Query().Get("year"); y != "" {
		if v, err := strconv.Atoi(y); err == nil {
			year = v
		}
	}

	results, err := h.anilist.Season(season, year, pageParam(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	h.markInLibrary(results)
	writeJSON(w, http.StatusOK, map[string]any{
		"season":  season,
		"year":    year,
		"results": results,
	})
}

func (h *DiscoverHandler) markInLibrary(results []models.SearchResult) {
	for i := range results {
		results[i].InLibrary = h.db.HasAnilistID(results[i].ID)
	}
}

func pageParam(r *http.Request) int {
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			return v
		}
	}
	return 1
}
