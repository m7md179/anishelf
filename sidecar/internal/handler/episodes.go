package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"anishelf-go/internal/db"
	"anishelf-go/internal/models"
)

type EpisodeHandler struct {
	db *db.DB
}

func NewEpisodeHandler(db *db.DB) *EpisodeHandler {
	return &EpisodeHandler{db: db}
}

func (h *EpisodeHandler) List(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	eps, err := h.db.ListEpisodes(anilistID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if eps == nil {
		eps = []models.Episode{}
	}
	writeJSON(w, http.StatusOK, eps)
}

func (h *EpisodeHandler) Mark(w http.ResponseWriter, r *http.Request) {
	anilistID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	num, err := strconv.Atoi(r.PathValue("num"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid episode number"})
		return
	}

	var req models.MarkEpisodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	ep, err := h.db.MarkEpisode(anilistID, num, req.Watched)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, ep)
}
