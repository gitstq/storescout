package appstore

import (
	"sort"
	"strings"
)

// Genre is an App Store category with its numeric genreId.
type Genre struct {
	ID   string
	Name string
	// Game is true for the Games sub-genres (70xx).
	Game bool
}

// Genres is the authoritative iOS App Store genreId table, verified against
// live iTunes API payloads (the parallel "genreIds"/"genres" arrays returned by
// every result). Note: the public search endpoint ignores genreId when a term
// is supplied, so category filtering is performed client-side on results.
var Genres = []Genre{
	{"6000", "Business", false},
	{"6001", "Weather", false},
	{"6002", "Utilities", false},
	{"6003", "Travel", false},
	{"6004", "Sports", false},
	{"6005", "Social Networking", false},
	{"6006", "Reference", false},
	{"6007", "Productivity", false},
	{"6008", "Photo & Video", false},
	{"6009", "News", false},
	{"6010", "Navigation", false},
	{"6011", "Music", false},
	{"6012", "Lifestyle", false},
	{"6013", "Health & Fitness", false},
	{"6014", "Games", false},
	{"6015", "Finance", false},
	{"6016", "Entertainment", false},
	{"6017", "Education", false},
	{"6018", "Books", false},
	{"6020", "Medical", false},
	{"6021", "Magazines & Newspapers", false},
	{"6023", "Food & Drink", false},
	{"6024", "Shopping", false},
	{"6026", "Developer Tools", false},
	{"6027", "Graphics & Design", false},
	{"7001", "Action", true},
	{"7002", "Adventure", true},
	{"7003", "Casual", true},
	{"7004", "Board", true},
	{"7005", "Card", true},
	{"7006", "Casino", true},
	{"7009", "Family", true},
	{"7011", "Music (Games)", true},
	{"7012", "Puzzle", true},
	{"7013", "Racing", true},
	{"7014", "Role Playing", true},
	{"7015", "Simulation", true},
	{"7016", "Sports (Games)", true},
	{"7017", "Strategy", true},
	{"7018", "Trivia", true},
	{"7019", "Word", true},
}

var (
	genreByID   = map[string]Genre{}
	genreBySlug = map[string]Genre{}
)

func init() {
	for _, g := range Genres {
		genreByID[g.ID] = g
		genreBySlug[slug(g.Name)] = g
	}
}

// slug normalizes a genre name/id for loose matching: lower-case, drop all
// non-alphanumeric characters.
func slug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ResolveGenre accepts a numeric genreId or a genre name (case/punctuation
// insensitive) and returns the matched Genre and true.
func ResolveGenre(input string) (Genre, bool) {
	input = strings.TrimSpace(input)
	if input == "" {
		return Genre{}, false
	}
	if g, ok := genreByID[input]; ok {
		return g, true
	}
	if g, ok := genreBySlug[slug(input)]; ok {
		return g, true
	}
	return Genre{}, false
}

// SortedGenres returns genres ordered by id, for the `genres` command.
func SortedGenres() []Genre {
	out := make([]Genre, len(Genres))
	copy(out, Genres)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
