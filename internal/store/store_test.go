package store

import (
	"testing"

	"github.com/gitstq/storescout/internal/appstore"
)

func sampleApp(id int64, name string, price float64, ver string) appstore.App {
	return appstore.App{
		TrackID: id, BundleID: "com.example.x", TrackName: name,
		Country: "us", Price: price, FormattedPrice: "$", Version: ver,
	}
}

func TestWatchlistAddRemove(t *testing.T) {
	m, err := NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	apps := []appstore.App{sampleApp(1, "A", 0, "1.0"), sampleApp(2, "B", 1, "2.0")}
	added, err := m.WatchAdd(apps, "")
	if err != nil || added != 2 {
		t.Fatalf("add = %d, %v", added, err)
	}
	// Re-adding is idempotent.
	added, _ = m.WatchAdd(apps, "")
	if added != 0 {
		t.Fatalf("duplicate add should be 0, got %d", added)
	}
	wl, _ := m.LoadWatchlist()
	if len(wl.Items) != 2 {
		t.Fatalf("want 2 items, got %d", len(wl.Items))
	}
	removed, err := m.WatchRemove([]string{"1"})
	if err != nil || removed != 1 {
		t.Fatalf("remove = %d, %v", removed, err)
	}
	wl, _ = m.LoadWatchlist()
	if len(wl.Items) != 1 || wl.Items[0].TrackID != 2 {
		t.Fatalf("remove by id failed: %+v", wl.Items)
	}
}

func TestSnapshotsAndDiff(t *testing.T) {
	m, _ := NewManager(t.TempDir())
	id := int64(42)
	snap := func(ver string, price, rating float64, rc int64, at string) appstore.Snapshot {
		s := appstore.FromApp(sampleApp(id, "X", price, ver), at)
		s.AverageRating = rating
		s.RatingCount = rc
		return s
	}
	for _, s := range []appstore.Snapshot{
		snap("1.0", 9.99, 4.40, 100, "2026-09-01T00:00:00Z"),
		snap("1.1", 6.99, 4.50, 180, "2026-09-02T00:00:00Z"),
	} {
		if err := m.AppendSnapshot(s); err != nil {
			t.Fatal(err)
		}
	}
	hist, err := m.ReadSnapshots(id)
	if err != nil || len(hist) != 2 {
		t.Fatalf("read snapshots = %d, %v", len(hist), err)
	}
	c, ok := DiffLatest(hist)
	if !ok {
		t.Fatal("expected a diff")
	}
	if !c.VersionBumped || c.OldVersion != "1.0" || c.NewVersion != "1.1" {
		t.Fatalf("version diff wrong: %+v", c)
	}
	if !c.PriceDropped || c.PriceDelta != -3.0 {
		t.Fatalf("price drop wrong: %+v", c)
	}
	if c.NewCount-c.OldCount != 80 {
		t.Fatalf("rating count delta wrong: %d", c.NewCount-c.OldCount)
	}
}

func TestDiffNeedsTwoSnapshots(t *testing.T) {
	m, _ := NewManager(t.TempDir())
	_ = m.AppendSnapshot(appstore.FromApp(sampleApp(1, "A", 0, "1.0"), "t1"))
	hist, _ := m.ReadSnapshots(1)
	if _, ok := DiffLatest(hist); ok {
		t.Fatal("single snapshot must not produce a diff")
	}
}

func TestConfigRoundTrip(t *testing.T) {
	m, _ := NewManager(t.TempDir())
	cfg, _ := m.LoadConfig()
	if cfg.Country != "us" {
		t.Fatal("default country should be us")
	}
	cfg.Country = "jp"
	if err := m.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	got, _ := m.LoadConfig()
	if got.Country != "jp" {
		t.Fatalf("config persistence failed: %+v", got)
	}
}
