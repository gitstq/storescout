package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gitstq/storescout/internal/appstore"
)

// TestSearchCommandEndToEnd drives the full command through App.Run against a
// fake iTunes API, covering flag parsing, client, filtering and rendering.
func TestSearchCommandEndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apps := []appstore.App{
			{TrackID: 1, TrackName: "Free Tool", ArtistName: "Dev", PrimaryGenre: "Utilities",
				PrimaryGenreID: 6002, Price: 0, IsFree: true, FormattedPrice: "Free",
				AverageRating: 4.9, RatingCount: 100, Version: "1.0", Country: "us",
				FileSizeBytes: 1024},
			{TrackID: 2, TrackName: "Paid Game", ArtistName: "Dev2", PrimaryGenre: "Games",
				PrimaryGenreID: 6014, Price: 2.99, FormattedPrice: "$2.99", Currency: "USD",
				AverageRating: 4.0, RatingCount: 5, Version: "1.1", Country: "us"},
		}
		_ = json.NewEncoder(w).Encode(appstore.SearchResponse{ResultCount: 2, Results: apps})
	}))
	defer srv.Close()
	t.Setenv("STORESCOUT_API_BASE", srv.URL)

	var out, errb bytes.Buffer
	app := New(&out, &errb)
	code := app.Run([]string{"search", "tool", "--free", "--genre", "utilities",
		"--sort", "rating", "-n", "5", "--no-cache", "--data-dir", t.TempDir()})
	if code != 0 {
		t.Fatalf("exit code %d, stderr=%s", code, errb.String())
	}
	got := out.String()
	if !strings.Contains(got, "Free Tool") {
		t.Fatalf("expected Free Tool in output:\n%s", got)
	}
	if strings.Contains(got, "Paid Game") {
		t.Fatalf("paid/non-utilities app should have been filtered out:\n%s", got)
	}
}

func TestVersionAndHelp(t *testing.T) {
	var out, errb bytes.Buffer
	app := New(&out, &errb)
	if app.Run([]string{"version"}) != 0 || !strings.Contains(out.String(), "storescout version") {
		t.Fatal("version command failed")
	}
	out.Reset()
	if app.Run([]string{"help"}) != 0 || !strings.Contains(out.String(), "Usage:") {
		t.Fatal("help command failed")
	}
	if app.Run([]string{"bogus"}) != 2 {
		t.Fatal("unknown command must exit 2")
	}
}
