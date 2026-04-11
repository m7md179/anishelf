package anilist

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"anishelf-go/internal/models"
)

const endpoint = "https://graphql.anilist.co"

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{}}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type searchResponse struct {
	Data struct {
		Page struct {
			Media []mediaItem `json:"media"`
		} `json:"Page"`
	} `json:"data"`
}

type getResponse struct {
	Data struct {
		Media mediaItem `json:"Media"`
	} `json:"data"`
}

type mediaItem struct {
	ID         int `json:"id"`
	Title      struct {
		Romaji  string  `json:"romaji"`
		English *string `json:"english"`
	} `json:"title"`
	CoverImage struct {
		Large *string `json:"large"`
	} `json:"coverImage"`
	BannerImage  *string  `json:"bannerImage"`
	Episodes     *int     `json:"episodes"`
	Status       *string  `json:"status"`
	AverageScore *int     `json:"averageScore"`
	Genres       []string `json:"genres"`
	Description  *string  `json:"description"`
	Relations    *struct {
		Edges []struct {
			RelationType string       `json:"relationType"`
			Node         relatedMedia `json:"node"`
		} `json:"edges"`
	} `json:"relations,omitempty"`
	Recommendations *struct {
		Nodes []struct {
			MediaRecommendation *relatedMedia `json:"mediaRecommendation"`
		} `json:"nodes"`
	} `json:"recommendations,omitempty"`
}

// relatedMedia is the shape returned for both relations.edges.node and
// recommendations.nodes.mediaRecommendation. It's intentionally a narrow
// subset — just enough to render a clickable card.
type relatedMedia struct {
	ID    int    `json:"id"`
	Type  string `json:"type"`
	Title struct {
		Romaji  string  `json:"romaji"`
		English *string `json:"english"`
	} `json:"title"`
	CoverImage struct {
		Large *string `json:"large"`
	} `json:"coverImage"`
	Format       *string `json:"format"`
	Episodes     *int    `json:"episodes"`
	AverageScore *int    `json:"averageScore"`
	Status       *string `json:"status"`
}

type SearchFilters struct {
	Query  string
	Genres []string
	Year   int
	Season string
	Format string
	Status string
}

func (c *Client) Search(filters SearchFilters, page int) ([]models.SearchResult, error) {
	vars := map[string]any{"page": page}
	if filters.Query != "" {
		vars["search"] = filters.Query
		vars["sort"] = []string{"SEARCH_MATCH"}
	} else {
		vars["sort"] = []string{"POPULARITY_DESC"}
	}
	if len(filters.Genres) > 0 {
		vars["genres"] = filters.Genres
	}
	if filters.Year != 0 {
		vars["year"] = filters.Year
	}
	if filters.Season != "" {
		vars["season"] = filters.Season
	}
	if filters.Format != "" {
		vars["format"] = filters.Format
	}
	if filters.Status != "" {
		vars["status"] = filters.Status
	}

	body, err := c.doQuery(searchQuery, vars)
	if err != nil {
		return nil, err
	}
	return parseSearchPage(body)
}

func (c *Client) Trending(page int) ([]models.SearchResult, error) {
	body, err := c.doQuery(trendingQuery, map[string]any{"page": page})
	if err != nil {
		return nil, err
	}
	return parseSearchPage(body)
}

func (c *Client) Popular(page int) ([]models.SearchResult, error) {
	body, err := c.doQuery(popularQuery, map[string]any{"page": page})
	if err != nil {
		return nil, err
	}
	return parseSearchPage(body)
}

func (c *Client) Season(season string, year, page int) ([]models.SearchResult, error) {
	body, err := c.doQuery(seasonQuery, map[string]any{
		"season": season,
		"year":   year,
		"page":   page,
	})
	if err != nil {
		return nil, err
	}
	return parseSearchPage(body)
}

func parseSearchPage(body []byte) ([]models.SearchResult, error) {
	var resp searchResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal page: %w", err)
	}
	results := make([]models.SearchResult, 0, len(resp.Data.Page.Media))
	for _, m := range resp.Data.Page.Media {
		results = append(results, models.SearchResult{
			ID:            m.ID,
			TitleRomaji:   m.Title.Romaji,
			TitleEnglish:  m.Title.English,
			CoverURL:      m.CoverImage.Large,
			TotalEpisodes: m.Episodes,
			AverageScore:  m.AverageScore,
			AiringStatus:  m.Status,
			Genres:        m.Genres,
			Synopsis:      m.Description,
		})
	}
	return results, nil
}

func (c *Client) GetAnime(id int) (*models.Anime, error) {
	body, err := c.doQuery(getAnimeQuery, map[string]any{"id": id})
	if err != nil {
		return nil, err
	}

	var resp getResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal get: %w", err)
	}

	m := resp.Data.Media
	out := &models.Anime{
		AnilistID:    m.ID,
		TitleRomaji:  m.Title.Romaji,
		TitleEnglish: m.Title.English,
		CoverURL:     m.CoverImage.Large,
		BannerURL:    m.BannerImage,
		TotalEpisodes: m.Episodes,
		AverageScore:  m.AverageScore,
		AiringStatus:  m.Status,
		Genres:        m.Genres,
		Synopsis:      m.Description,
	}

	// Relations — only keep ANIME entries, since manga/novel sources can't
	// navigate to an AnimeDetail page in this app.
	if m.Relations != nil {
		for _, e := range m.Relations.Edges {
			if e.Node.Type != "ANIME" {
				continue
			}
			out.Relations = append(out.Relations, toRelatedAnime(e.Node, e.RelationType))
		}
	}

	// Recommendations — skip nil mediaRecommendation (AniList can return them).
	if m.Recommendations != nil {
		for _, n := range m.Recommendations.Nodes {
			if n.MediaRecommendation == nil || n.MediaRecommendation.Type != "ANIME" {
				continue
			}
			out.Recommendations = append(out.Recommendations, toRelatedAnime(*n.MediaRecommendation, ""))
		}
	}

	return out, nil
}

func toRelatedAnime(r relatedMedia, relationType string) models.RelatedAnime {
	return models.RelatedAnime{
		ID:            r.ID,
		RelationType:  relationType,
		TitleRomaji:   r.Title.Romaji,
		TitleEnglish:  r.Title.English,
		CoverURL:      r.CoverImage.Large,
		Format:        r.Format,
		TotalEpisodes: r.Episodes,
		AverageScore:  r.AverageScore,
		AiringStatus:  r.Status,
	}
}

func (c *Client) doQuery(query string, variables map[string]any) ([]byte, error) {
	reqBody, err := json.Marshal(graphQLRequest{Query: query, Variables: variables})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("anilist request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("anilist returned %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}
