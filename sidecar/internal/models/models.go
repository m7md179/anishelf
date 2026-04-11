package models

type Anime struct {
	ID              int            `json:"id"`
	AnilistID       int            `json:"anilist_id"`
	TitleRomaji     string         `json:"title_romaji"`
	TitleEnglish    *string        `json:"title_english"`
	CoverURL        *string        `json:"cover_url"`
	BannerURL       *string        `json:"banner_url"`
	TotalEpisodes   *int           `json:"total_episodes"`
	Status          *string        `json:"status"`
	CurrentEpisode  int            `json:"current_episode"`
	Score           *int           `json:"score"`
	Notes           *string        `json:"notes"`
	Synopsis        *string        `json:"synopsis"`
	Genres          []string       `json:"genres"`
	AverageScore    *int           `json:"average_score"`
	AiringStatus    *string        `json:"airing_status"`
	StartedAt       *string        `json:"started_at"`
	CompletedAt     *string        `json:"completed_at"`
	UpdatedAt       string         `json:"updated_at"`
	Relations       []RelatedAnime `json:"relations,omitempty"`
	Recommendations []RelatedAnime `json:"recommendations,omitempty"`
}

// RelatedAnime is a compact projection used for both relations (prequels,
// sequels, spin-offs) and recommendations. RelationType is only populated
// for relations.
type RelatedAnime struct {
	ID            int     `json:"id"`
	RelationType  string  `json:"relation_type,omitempty"`
	TitleRomaji   string  `json:"title_romaji"`
	TitleEnglish  *string `json:"title_english"`
	CoverURL      *string `json:"cover_url"`
	Format        *string `json:"format,omitempty"`
	TotalEpisodes *int    `json:"total_episodes"`
	AverageScore  *int    `json:"average_score"`
	AiringStatus  *string `json:"airing_status"`
}

type Episode struct {
	ID        int     `json:"id"`
	AnimeID   int     `json:"anime_id"`
	Number    int     `json:"number"`
	Watched   bool    `json:"watched"`
	WatchedAt *string `json:"watched_at"`
}

type SearchResult struct {
	ID            int      `json:"id"`
	TitleRomaji   string   `json:"title_romaji"`
	TitleEnglish  *string  `json:"title_english"`
	CoverURL      *string  `json:"cover_url"`
	TotalEpisodes *int     `json:"total_episodes"`
	AverageScore  *int     `json:"average_score"`
	AiringStatus  *string  `json:"airing_status"`
	Genres        []string `json:"genres"`
	Synopsis      *string  `json:"synopsis"`
	InLibrary     bool     `json:"in_library"`
}

type WatchRequest struct {
	Title   string `json:"title"`
	Episode int    `json:"episode"`
	Mode    string `json:"mode"`
}

type AddToLibraryRequest struct {
	Status string `json:"status"`
}

type UpdateProgressRequest struct {
	Status         *string `json:"status,omitempty"`
	CurrentEpisode *int    `json:"current_episode,omitempty"`
	Score          *int    `json:"score,omitempty"`
	Notes          *string `json:"notes,omitempty"`
}

type MarkEpisodeRequest struct {
	Watched bool `json:"watched"`
}
