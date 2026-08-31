package cli

import (
	"flag"
	"testing"

	"github.com/gitstq/storescout/internal/appstore"
)

func TestParseInterspersed(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	var c, n string
	var free bool
	fs.StringVar(&c, "c", "", "")
	fs.StringVar(&c, "country", "", "")
	fs.StringVar(&n, "n", "", "")
	fs.BoolVar(&free, "free", false, "")
	args := []string{"alpha", "-c", "us", "beta", "--free", "-n", "5", "gamma"}
	if err := parseInterspersed(fs, args); err != nil {
		t.Fatal(err)
	}
	if c != "us" || n != "5" || !free {
		t.Fatalf("flags not parsed: c=%q n=%q free=%v", c, n, free)
	}
	got := fs.Args()
	if len(got) != 3 || got[0] != "alpha" || got[1] != "beta" || got[2] != "gamma" {
		t.Fatalf("positionals wrong: %v", got)
	}
}

func TestParseInterspersedEquals(t *testing.T) {
	fs := flag.NewFlagSet("t", flag.ContinueOnError)
	var c string
	fs.StringVar(&c, "c", "", "")
	fs.StringVar(&c, "country", "", "")
	if err := parseInterspersed(fs, []string{"query", "--country=cn"}); err != nil {
		t.Fatal(err)
	}
	if c != "cn" {
		t.Fatalf("--country=cn not parsed: %q", c)
	}
}

func TestFilterAndSort(t *testing.T) {
	apps := []appstore.App{
		{TrackID: 1, TrackName: "Paid Util", PrimaryGenre: "Utilities", PrimaryGenreID: 6002,
			Price: 5, IsFree: false, AverageRating: 4, RatingCount: 10, Country: "us"},
		{TrackID: 2, TrackName: "Free Util", PrimaryGenre: "Utilities", PrimaryGenreID: 6002,
			Price: 0, IsFree: true, AverageRating: 5, RatingCount: 99, Country: "us"},
		{TrackID: 3, TrackName: "Free Game", PrimaryGenre: "Games", PrimaryGenreID: 6014,
			Price: 0, IsFree: true, AverageRating: 3, RatingCount: 5, Country: "us"},
	}
	// Primary-genre + free filter.
	out := filterAndSort(apps, listControls{genre: "utilities", free: true, limit: 10})
	if len(out) != 1 || out[0].TrackID != 2 {
		t.Fatalf("primary-genre/free filter wrong: %+v", out)
	}
	// Sort by rating desc over the full set.
	byRating := filterAndSort(apps, listControls{sort: "rating", limit: 10})
	if byRating[0].TrackID != 2 || byRating[2].TrackID != 3 {
		t.Fatalf("rating sort wrong: %d %d %d", byRating[0].TrackID, byRating[1].TrackID, byRating[2].TrackID)
	}
	// Limit honored.
	if got := filterAndSort(apps, listControls{limit: 1}); len(got) != 1 {
		t.Fatalf("limit not honored: %d", len(got))
	}
}
