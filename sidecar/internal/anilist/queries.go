package anilist

// All filter params are optional. When `search` is set, pair it with
// `sort: [SEARCH_MATCH]`; otherwise pair with `[POPULARITY_DESC]` so the
// browse-by-filter case still returns sensible results.
const searchQuery = `
query (
  $search: String
  $genres: [String]
  $year: Int
  $season: MediaSeason
  $format: MediaFormat
  $status: MediaStatus
  $sort: [MediaSort]
  $page: Int
) {
  Page(page: $page, perPage: 30) {
    media(
      search: $search
      genre_in: $genres
      seasonYear: $year
      season: $season
      format: $format
      status: $status
      type: ANIME
      isAdult: false
      sort: $sort
    ) {
      id
      title { romaji english native }
      coverImage { large }
      bannerImage
      episodes
      status
      averageScore
      genres
      description(asHtml: true)
    }
  }
}
`

const popularQuery = `
query ($page: Int) {
  Page(page: $page, perPage: 24) {
    media(type: ANIME, isAdult: false, sort: POPULARITY_DESC) {
      id
      title { romaji english }
      coverImage { large }
      bannerImage
      episodes
      status
      averageScore
      genres
      description(asHtml: true)
    }
  }
}
`

const trendingQuery = `
query ($page: Int) {
  Page(page: $page, perPage: 24) {
    media(type: ANIME, sort: TRENDING_DESC) {
      id
      title { romaji english }
      coverImage { large }
      bannerImage
      episodes
      status
      averageScore
      genres
      description(asHtml: true)
    }
  }
}
`

const seasonQuery = `
query ($season: MediaSeason, $year: Int, $page: Int) {
  Page(page: $page, perPage: 24) {
    media(type: ANIME, season: $season, seasonYear: $year, sort: POPULARITY_DESC) {
      id
      title { romaji english }
      coverImage { large }
      bannerImage
      episodes
      status
      averageScore
      genres
      description(asHtml: true)
    }
  }
}
`

const getAnimeQuery = `
query ($id: Int) {
  Media(id: $id, type: ANIME) {
    id
    title {
      romaji
      english
    }
    coverImage {
      large
    }
    bannerImage
    episodes
    status
    averageScore
    genres
    description(asHtml: true)
    studios(isMain: true) {
      nodes {
        name
      }
    }
    startDate {
      year
    }
    relations {
      edges {
        relationType(version: 2)
        node {
          id
          type
          format
          title { romaji english }
          coverImage { large }
          episodes
          averageScore
          status
        }
      }
    }
    recommendations(sort: RATING_DESC, perPage: 12) {
      nodes {
        mediaRecommendation {
          id
          type
          format
          title { romaji english }
          coverImage { large }
          episodes
          averageScore
          status
        }
      }
    }
  }
}
`
