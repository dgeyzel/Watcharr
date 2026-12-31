package domain

import (
	"errors"
	"time"

	"github.com/sbondCo/Watcharr/database/entity"
	"github.com/sbondCo/Watcharr/util"
)

type ImportContentType string

const (
	ImportContentTypeMovie       ImportContentType = "movie"
	ImportContentTypeShow        ImportContentType = "tv"
	ImportContentTypeShowEpisode ImportContentType = "tv_episode"
	ImportContentTypeYouTube     ImportContentType = "youtube"
)

func ImportContentTypeToSearchType(t ImportContentType) SearchType {
	switch t {
	case ImportContentTypeMovie:
		return SearchTypeMovie
	case ImportContentTypeShow:
		return SearchTypeShow
	}
	// Empty string should be caught as an error.
	return ""
}

type ImportResponseType string

var (
	// Successful import
	IMPORT_SUCCESS ImportResponseType = "IMPORT_SUCCESS"
	// Import failed for reasons user cant fix
	IMPORT_FAILED ImportResponseType = "IMPORT_FAILED"
	// Import query returned multiple results, user must decide
	IMPORT_MULTI ImportResponseType = "IMPORT_MULTI"
	// Import query returned zero results, user must provide more info
	IMPORT_NOTFOUND ImportResponseType = "IMPORT_NOTFOUND"
	// Item already exists so couldn't import (unique constraint hit when adding)
	IMPORT_EXISTS ImportResponseType = "IMPORT_EXISTS"
)

type ImportRequest struct {
	TmdbID int    `json:"tmdbId"`
	ImdbID string `json:"imdbId"`
	// Channel id, when Type is youtube.
	YouTubeID string `json:"youtubeId"`

	// When set, an ImdbID that can't be found fails the import instead of
	// falling back to a search by name (which could match the wrong title).
	ImdbStrict bool `json:"imdbStrict"`

	Name             string                  `json:"name"`
	Year             int                     `json:"year"`
	Type             ImportContentType       `json:"type"`
	Rating           float64                 `json:"rating" binding:"max=10"`
	RatingCustomDate *time.Time              `json:"ratingCustomDate"`
	Status           entity.WatchedStatus    `json:"status"`
	Thoughts         string                  `json:"thoughts"`
	DatesWatched     []time.Time             `json:"datesWatched"`
	Activity         []entity.Activity       `json:"activity"`
	WatchedEpisodes  []entity.WatchedEpisode `json:"watchedEpisodes"`
	WatchedSeason    []entity.WatchedSeason  `json:"watchedSeasons"`
	Tags             []TagAddRequest         `json:"tags"`
	// Set when restoring a Watcharr export (lossless backup), Tier also by
	// the movie csv import. A numeric rating is never turned into a tier.
	Tier   entity.OptionalTier `json:"tier"`
	Hidden *bool               `json:"hidden"`
}

// Internal struct given to the SuccessfulImport function.
type SuccessfulImportProps struct {
	TmdbID      int
	YouTubeID   string
	ContentType util.SupportedMedia
}

func NewSuccessfulImportPropsFromMedia(m *Media) (SuccessfulImportProps, error) {
	p := SuccessfulImportProps{ContentType: m.GetMediaType()}
	switch p.ContentType {
	case util.SupportedMediaMovie, util.SupportedMediaShow:
		p.TmdbID = m.IDs.TMDB
	case util.SupportedMediaYouTube:
		p.YouTubeID = m.IDs.YouTube
	default:
		return p, errors.New("unsupported content type on media")
	}
	return p, nil
}

type ImportResponse struct {
	Type    ImportResponseType `json:"type"`
	Results []Media            `json:"results,omitempty"`
	Match   Media              `json:"match,omitzero"`
	// On success this will be filled with the new watched entry
	WatchedEntry entity.Watched `json:"watchedEntry,omitzero"`
}
