package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"anishelf-go/internal/models"

	_ "modernc.org/sqlite"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite", path+"?_pragma=journal_mode(wal)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return d, nil
}

func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) GetAnimeByAnilistID(anilistID int) (*models.Anime, error) {
	row := d.conn.QueryRow(`SELECT id, anilist_id, title_romaji, title_english, cover_url, banner_url,
		total_episodes, status, current_episode, score, notes, synopsis, genres, average_score,
		airing_status, started_at, completed_at, updated_at
		FROM anime WHERE anilist_id = ?`, anilistID)
	return scanAnime(row)
}

func (d *DB) ListLibrary(status string) ([]models.Anime, error) {
	query := `SELECT id, anilist_id, title_romaji, title_english, cover_url, banner_url,
		total_episodes, status, current_episode, score, notes, synopsis, genres, average_score,
		airing_status, started_at, completed_at, updated_at
		FROM anime`
	var args []any
	if status != "" {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY updated_at DESC"

	rows, err := d.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []models.Anime
	for rows.Next() {
		a, err := scanAnimeRows(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *a)
	}
	return result, rows.Err()
}

func (d *DB) AddToLibrary(a *models.Anime) error {
	now := time.Now().UTC().Format(time.RFC3339)
	genresStr := strings.Join(a.Genres, ",")

	_, err := d.conn.Exec(`INSERT INTO anime (anilist_id, title_romaji, title_english, cover_url, banner_url,
		total_episodes, status, current_episode, score, notes, synopsis, genres, average_score,
		airing_status, started_at, completed_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, NULL, NULL, ?, ?, ?, ?, NULL, NULL, ?)
		ON CONFLICT(anilist_id) DO UPDATE SET status = excluded.status, updated_at = excluded.updated_at`,
		a.AnilistID, a.TitleRomaji, a.TitleEnglish, a.CoverURL, a.BannerURL,
		a.TotalEpisodes, a.Status, a.Synopsis, genresStr, a.AverageScore, a.AiringStatus, now)
	if err != nil {
		return err
	}

	// Create episode rows
	if a.TotalEpisodes != nil && *a.TotalEpisodes > 0 {
		anime, err := d.GetAnimeByAnilistID(a.AnilistID)
		if err != nil {
			return err
		}
		for i := 1; i <= *a.TotalEpisodes; i++ {
			_, err := d.conn.Exec(`INSERT OR IGNORE INTO episodes (anime_id, number, watched) VALUES (?, ?, FALSE)`,
				anime.ID, i)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (d *DB) UpdateProgress(anilistID int, req *models.UpdateProgressRequest) error {
	now := time.Now().UTC().Format(time.RFC3339)
	sets := []string{"updated_at = ?"}
	args := []any{now}

	if req.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *req.Status)
	}
	if req.CurrentEpisode != nil {
		sets = append(sets, "current_episode = ?")
		args = append(args, *req.CurrentEpisode)
	}
	if req.Score != nil {
		sets = append(sets, "score = ?")
		args = append(args, *req.Score)
	}
	if req.Notes != nil {
		sets = append(sets, "notes = ?")
		args = append(args, *req.Notes)
	}

	args = append(args, anilistID)
	query := fmt.Sprintf("UPDATE anime SET %s WHERE anilist_id = ?", strings.Join(sets, ", "))
	_, err := d.conn.Exec(query, args...)
	if err != nil {
		return err
	}

	// Auto-mark episodes as watched up to current_episode
	if req.CurrentEpisode != nil {
		anime, err := d.GetAnimeByAnilistID(anilistID)
		if err != nil {
			return err
		}
		_, err = d.conn.Exec(`UPDATE episodes SET watched = TRUE, watched_at = ?
			WHERE anime_id = ? AND number <= ? AND watched = FALSE`, now, anime.ID, *req.CurrentEpisode)
		if err != nil {
			return err
		}
		// Unmark episodes above current
		_, err = d.conn.Exec(`UPDATE episodes SET watched = FALSE, watched_at = NULL
			WHERE anime_id = ? AND number > ?`, anime.ID, *req.CurrentEpisode)
		if err != nil {
			return err
		}
	}
	return nil
}

func (d *DB) RemoveFromLibrary(anilistID int) error {
	anime, err := d.GetAnimeByAnilistID(anilistID)
	if err != nil {
		return err
	}
	_, err = d.conn.Exec("DELETE FROM episodes WHERE anime_id = ?", anime.ID)
	if err != nil {
		return err
	}
	_, err = d.conn.Exec("DELETE FROM anime WHERE id = ?", anime.ID)
	return err
}

func (d *DB) ListEpisodes(anilistID int) ([]models.Episode, error) {
	anime, err := d.GetAnimeByAnilistID(anilistID)
	if err != nil {
		return nil, err
	}
	rows, err := d.conn.Query(`SELECT id, anime_id, number, watched, watched_at
		FROM episodes WHERE anime_id = ? ORDER BY number`, anime.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var eps []models.Episode
	for rows.Next() {
		var ep models.Episode
		if err := rows.Scan(&ep.ID, &ep.AnimeID, &ep.Number, &ep.Watched, &ep.WatchedAt); err != nil {
			return nil, err
		}
		eps = append(eps, ep)
	}
	return eps, rows.Err()
}

func (d *DB) MarkEpisode(anilistID, num int, watched bool) (*models.Episode, error) {
	anime, err := d.GetAnimeByAnilistID(anilistID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	var watchedAt *string
	if watched {
		watchedAt = &now
	}

	_, err = d.conn.Exec(`UPDATE episodes SET watched = ?, watched_at = ?
		WHERE anime_id = ? AND number = ?`, watched, watchedAt, anime.ID, num)
	if err != nil {
		return nil, err
	}

	// Update current_episode on anime
	if watched {
		_, err = d.conn.Exec(`UPDATE anime SET current_episode = MAX(current_episode, ?), updated_at = ?
			WHERE anilist_id = ?`, num, now, anilistID)
	}

	var ep models.Episode
	err = d.conn.QueryRow(`SELECT id, anime_id, number, watched, watched_at
		FROM episodes WHERE anime_id = ? AND number = ?`, anime.ID, num).
		Scan(&ep.ID, &ep.AnimeID, &ep.Number, &ep.Watched, &ep.WatchedAt)
	return &ep, err
}

func (d *DB) GetSettings() (map[string]string, error) {
	rows, err := d.conn.Query("SELECT key, value FROM settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		result[k] = v
	}
	return result, rows.Err()
}

func (d *DB) PutSetting(key, value string) error {
	_, err := d.conn.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (d *DB) HasAnilistID(anilistID int) bool {
	var count int
	d.conn.QueryRow("SELECT COUNT(*) FROM anime WHERE anilist_id = ?", anilistID).Scan(&count)
	return count > 0
}

// helpers

func scanAnime(row *sql.Row) (*models.Anime, error) {
	var a models.Anime
	var genresStr *string
	err := row.Scan(&a.ID, &a.AnilistID, &a.TitleRomaji, &a.TitleEnglish, &a.CoverURL, &a.BannerURL,
		&a.TotalEpisodes, &a.Status, &a.CurrentEpisode, &a.Score, &a.Notes, &a.Synopsis,
		&genresStr, &a.AverageScore, &a.AiringStatus, &a.StartedAt, &a.CompletedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if genresStr != nil && *genresStr != "" {
		a.Genres = strings.Split(*genresStr, ",")
	}
	return &a, nil
}

func scanAnimeRows(rows *sql.Rows) (*models.Anime, error) {
	var a models.Anime
	var genresStr *string
	err := rows.Scan(&a.ID, &a.AnilistID, &a.TitleRomaji, &a.TitleEnglish, &a.CoverURL, &a.BannerURL,
		&a.TotalEpisodes, &a.Status, &a.CurrentEpisode, &a.Score, &a.Notes, &a.Synopsis,
		&genresStr, &a.AverageScore, &a.AiringStatus, &a.StartedAt, &a.CompletedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if genresStr != nil && *genresStr != "" {
		a.Genres = strings.Split(*genresStr, ",")
	}
	return &a, nil
}
