package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"anishelf-go/internal/anilist"
	"anishelf-go/internal/db"
	"anishelf-go/internal/models"
)

type LibraryHandler struct {
	db      *db.DB
	anilist *anilist.Client
}

func NewLibraryHandler(db *db.DB, al *anilist.Client) *LibraryHandler {
	return &LibraryHandler{db: db, anilist: al}
}

func (h *LibraryHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list, err := h.db.ListLibrary(status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if list == nil {
		list = []models.Anime{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *LibraryHandler) Add(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var req models.AddToLibraryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	// Fetch metadata from AniList
	anime, err := h.anilist.GetAnime(anilistID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	anime.Status = &req.Status

	if err := h.db.AddToLibrary(anime); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	result, err := h.db.GetAnimeByAnilistID(anilistID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *LibraryHandler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	var req models.UpdateProgressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	if err := h.db.UpdateProgress(anilistID, &req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	result, err := h.db.GetAnimeByAnilistID(anilistID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *LibraryHandler) Remove(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	if err := h.db.RemoveFromLibrary(anilistID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
