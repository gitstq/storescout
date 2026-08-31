// Package appstore is a zero-third-party-dependency client for Apple's public
// iTunes Search / Lookup API. It only relies on the Go standard library and
// never requires an Apple ID, password or any private/DRM endpoint.
package appstore

import (
	"encoding/json"
	"strconv"
)

// App is the normalized representation of a software result returned by the
// iTunes Search/Lookup API. Only fields useful for intelligence, comparison
// and tracking are typed explicitly; the original payload is kept in Raw for
// power users that request raw JSON.
type App struct {
	TrackID    int64  `json:"trackId"`
	BundleID   string `json:"bundleId"`
	TrackName  string `json:"trackName"`
	ArtistName string `json:"artistName"`
	SellerName string `json:"sellerName"`
	Version    string `json:"version"`

	Price          float64 `json:"price"`
	FormattedPrice string  `json:"formattedPrice"`
	Currency       string  `json:"currency"`
	IsFree         bool    `json:"isFree"`

	Genres         []string `json:"genres"`
	GenreIDs       []string `json:"genreIds"`
	PrimaryGenre   string   `json:"primaryGenreName"`
	PrimaryGenreID int64    `json:"primaryGenreId"`
	ContentRating  string   `json:"contentAdvisoryRating"`
	MinOS          string   `json:"minimumOsVersion"`

	AverageRating        float64 `json:"averageUserRating"`
	RatingCount          int64   `json:"userRatingCount"`
	AverageRatingCurrent float64 `json:"averageUserRatingForCurrentVersion"`
	RatingCountCurrent   int64   `json:"userRatingCountForCurrentVersion"`

	// Apple returns fileSizeBytes as a string; custom UnmarshalJSON converts it.
	FileSizeBytes int64 `json:"fileSizeBytes"`

	ReleaseDate      string   `json:"releaseDate"`
	CurrentReleaseAt string   `json:"currentVersionReleaseDate"`
	ReleaseNotes     string   `json:"releaseNotes"`
	Description      string   `json:"description"`
	StoreURL         string   `json:"trackViewUrl"`
	IconURL          string   `json:"artworkUrl512"`
	ScreenshotURLs   []string `json:"screenshotUrls"`
	IPadScreenshots  []string `json:"ipadScreenshotUrls"`
	SupportedDevices []string `json:"supportedDevices"`
	LanguageCodes    []string `json:"languageCodesISO2A"`

	// Country is the storefront (ISO 3166-1 alpha-2) the record was fetched
	// from. It is populated by the client, not by Apple.
	Country string `json:"country,omitempty"`
	// Entity is software / iPadSoftware / macSoftware.
	Entity string `json:"entity,omitempty"`

	// Raw keeps the untouched Apple payload when KeepRaw is enabled.
	Raw map[string]any `json:"raw,omitempty"`
}

// UnmarshalJSON is custom because Apple sends fileSizeBytes as a string.
func (a *App) UnmarshalJSON(b []byte) error {
	type alias App
	var shadow struct {
		alias
		FileSizeBytes json.Number `json:"fileSizeBytes"`
	}
	if err := json.Unmarshal(b, &shadow); err != nil {
		return err
	}
	*a = App(shadow.alias)
	if shadow.FileSizeBytes != "" {
		if n, err := strconv.ParseInt(string(shadow.FileSizeBytes), 10, 64); err == nil {
			a.FileSizeBytes = n
		}
	}
	a.IsFree = a.Price == 0
	return nil
}

// SearchResponse mirrors the iTunes search envelope.
type SearchResponse struct {
	ResultCount int   `json:"resultCount"`
	Results     []App `json:"results"`
}

// LookupResponse mirrors the iTunes lookup envelope.
type LookupResponse struct {
	ResultCount int   `json:"resultCount"`
	Results     []App `json:"results"`
}

// SearchOptions controls a search request.
type SearchOptions struct {
	Term    string
	Country string
	Entity  string
	Lang    string
	GenreID string
	// Limit is the desired number of results. A single iTunes page is capped at
	// 200; the client paginates with offset up to Limit.
	Limit int
}

// Snapshot is the compact, time-stamped projection of an App used by the local
// history store for version/price tracking.
type Snapshot struct {
	FetchedAt      string  `json:"fetchedAt"`
	Country        string  `json:"country"`
	TrackID        int64   `json:"trackId"`
	BundleID       string  `json:"bundleId"`
	TrackName      string  `json:"trackName"`
	Version        string  `json:"version"`
	Price          float64 `json:"price"`
	FormattedPrice string  `json:"formattedPrice"`
	Currency       string  `json:"currency"`
	AverageRating  float64 `json:"averageUserRating"`
	RatingCount    int64   `json:"userRatingCount"`
	CurrentRelease string  `json:"currentVersionReleaseDate"`
}

// FromApp builds a Snapshot from an App at the given instant.
func FromApp(a App, fetchedAt string) Snapshot {
	return Snapshot{
		FetchedAt:      fetchedAt,
		Country:        a.Country,
		TrackID:        a.TrackID,
		BundleID:       a.BundleID,
		TrackName:      a.TrackName,
		Version:        a.Version,
		Price:          a.Price,
		FormattedPrice: a.FormattedPrice,
		Currency:       a.Currency,
		AverageRating:  a.AverageRating,
		RatingCount:    a.RatingCount,
		CurrentRelease: a.CurrentReleaseAt,
	}
}
