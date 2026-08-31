package render

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gitstq/storescout/internal/appstore"
	"github.com/gitstq/storescout/internal/store"
)

func sample() []appstore.App {
	return []appstore.App{
		{TrackID: 1, TrackName: "Alpha", ArtistName: "Dev A", Version: "1.0",
			Price: 0, IsFree: true, FormattedPrice: "Free", AverageRating: 4.5,
			RatingCount: 1200, PrimaryGenre: "Utilities", Country: "us", FileSizeBytes: 2048},
		{TrackID: 2, TrackName: "Beta", ArtistName: "Dev B", Version: "2.0",
			Price: 3.99, FormattedPrice: "$3.99", Currency: "USD", AverageRating: 3.2,
			RatingCount: 50, PrimaryGenre: "Games", Country: "jp", FileSizeBytes: 5 * 1024 * 1024},
	}
}

func TestHumanSize(t *testing.T) {
	cases := map[int64]string{0: "-", 512: "512 B", 2048: "2.00 KiB", 1048576: "1.00 MiB"}
	for in, want := range cases {
		if got := HumanSize(in); got != want {
			t.Fatalf("HumanSize(%d)=%q want %q", in, got, want)
		}
	}
}

func TestTableAndFormats(t *testing.T) {
	apps := sample()
	tbl, err := RenderApps(apps, Table)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tbl, "NAME") || !strings.Contains(tbl, "Alpha") {
		t.Fatalf("table missing content:\n%s", tbl)
	}
	csvOut, err := RenderApps(apps, CSV)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(csvOut)).ReadAll()
	if err != nil {
		t.Fatalf("csv not parseable: %v", err)
	}
	if len(rows) != 3 || rows[1][1] != "Alpha" {
		t.Fatalf("csv rows wrong: %v", rows)
	}
	md, _ := RenderApps(apps, MD)
	if !strings.HasPrefix(md, "| ID |") {
		t.Fatalf("markdown header wrong: %q", md[:40])
	}
	js, err := RenderApps(apps, JSON)
	if err != nil {
		t.Fatal(err)
	}
	var back []appstore.App
	if err := json.Unmarshal([]byte(js), &back); err != nil {
		t.Fatalf("json not valid: %v", err)
	}
	if len(back) != 2 {
		t.Fatal("json roundtrip count mismatch")
	}
}

func TestUnknownFormat(t *testing.T) {
	if _, err := RenderApps(sample(), "xml"); err == nil {
		t.Fatal("xml should be rejected")
	}
}

func TestHTMLReport(t *testing.T) {
	out, err := RenderHTMLReport(HTMLReport{Title: "T", Apps: sample()})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<!doctype html>", "Alpha", "Beta", "Free"} {
		if !strings.Contains(out, want) {
			t.Fatalf("html missing %q", want)
		}
	}
}

func TestRenderChangesHighlightsDrop(t *testing.T) {
	changes := []store.Change{
		{Name: "Beta", Country: "us", OldVersion: "1", NewVersion: "2",
			VersionBumped: true, OldPrice: 9.9, NewPrice: 4.9, PriceDelta: -5,
			PriceDropped: true, Currency: "USD"},
	}
	out := RenderChanges(changes)
	if !strings.Contains(out, "PRICE DROP") || !strings.Contains(out, "version bump") {
		t.Fatalf("change rendering missing markers:\n%s", out)
	}
	if !strings.Contains(RenderChanges(nil), "No changes") {
		t.Fatal("empty changes should explain itself")
	}
}

func TestCompareAndPriceMatrix(t *testing.T) {
	apps := sample()
	if !strings.Contains(RenderCompare(apps), "Price") {
		t.Fatal("compare missing Price row")
	}
	matrix := map[string][]PriceCell{
		"1": {{App: apps[0], Found: true, Country: "us"}, {Found: false, Country: "cn"}},
	}
	out := RenderPriceMatrix(matrix, []string{"1"}, []string{"us", "cn"})
	if !strings.Contains(out, "n/a") || !strings.Contains(out, "US") {
		t.Fatalf("price matrix wrong:\n%s", out)
	}
}
