package db

func (d *DB) migrate() error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS anime (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			anilist_id      INTEGER UNIQUE NOT NULL,
			title_romaji    TEXT NOT NULL,
			title_english   TEXT,
			cover_url       TEXT,
			banner_url      TEXT,
			total_episodes  INTEGER,
			status          TEXT CHECK(status IN ('watching','completed','plan_to_watch','on_hold','dropped')),
			current_episode INTEGER DEFAULT 0,
			score           INTEGER CHECK(score IS NULL OR (score BETWEEN 1 AND 10)),
			notes           TEXT,
			synopsis        TEXT,
			genres          TEXT,
			average_score   INTEGER,
			airing_status   TEXT,
			started_at      TEXT,
			completed_at    TEXT,
			updated_at      TEXT DEFAULT (datetime('now'))
		)`,
		`CREATE TABLE IF NOT EXISTS episodes (
			id        INTEGER PRIMARY KEY AUTOINCREMENT,
			anime_id  INTEGER NOT NULL REFERENCES anime(id) ON DELETE CASCADE,
			number    INTEGER NOT NULL,
			watched   BOOLEAN DEFAULT FALSE,
			watched_at TEXT,
			UNIQUE(anime_id, number)
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		// Default settings
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('player', 'mpv')`,
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('ani_cli_path', 'ani-cli')`,
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('stream_quality', 'best')`,
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('local_library_path', '')`,
		`INSERT OR IGNORE INTO settings (key, value) VALUES ('title_language', 'romaji')`,
	}

	for _, stmt := range statements {
		if _, err := d.conn.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}
