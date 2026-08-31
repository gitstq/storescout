// Package store manages StoreScout's local-first data: user config, the
// watchlist and append-only per-app snapshots used for version/price tracking.
// Everything lives under a single, OS-appropriate directory and is plain JSON
// so users can inspect or back it up with any tool.
package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gitstq/storescout/internal/appstore"
)

// Config holds user preferences persisted as config.json.
type Config struct {
	Country          string `json:"country"`
	Format           string `json:"format"`
	Entity           string `json:"entity"`
	CacheTTLMin      int    `json:"cacheTtlMinutes"`
	DefaultCountries string `json:"priceCountries,omitempty"`
}

// WatchItem is a tracked app.
type WatchItem struct {
	TrackID int64  `json:"trackId"`
	Bundle  string `json:"bundleId"`
	Name    string `json:"name"`
	Country string `json:"country"`
	AddedAt string `json:"addedAt"`
	Note    string `json:"note,omitempty"`
}

// Watchlist is the persisted set of tracked apps.
type Watchlist struct {
	Items []WatchItem `json:"items"`
}

// Change describes the delta between the two latest snapshots.
type Change struct {
	TrackID       int64
	Name          string
	Country       string
	OldVersion    string
	NewVersion    string
	VersionBumped bool
	OldPrice      float64
	NewPrice      float64
	Currency      string
	PriceDelta    float64
	PriceDropped  bool
	OldRating     float64
	NewRating     float64
	RatingDelta   float64
	OldCount      int64
	NewCount      int64
	At            string
}

// Manager is the entry point for all local persistence.
type Manager struct {
	mu      sync.Mutex
	DataDir string
}

// NewManager resolves the data directory and ensures it exists.
func NewManager(explicit string) (*Manager, error) {
	dir, err := resolveDataDir(explicit)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "snapshots"), 0o755); err != nil {
		return nil, err
	}
	return &Manager{DataDir: dir}, nil
}

func resolveDataDir(explicit string) (string, error) {
	if explicit != "" {
		return explicit, nil
	}
	if env := strings.TrimSpace(os.Getenv("STORESCOUT_HOME")); env != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	switch runtime.GOOS {
	case "windows":
		base := os.Getenv("AppData")
		if base == "" {
			base = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(base, "StoreScout"), nil
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "storescout"), nil
	default:
		if x := os.Getenv("XDG_DATA_HOME"); x != "" {
			return filepath.Join(x, "storescout"), nil
		}
		return filepath.Join(home, ".local", "share", "storescout"), nil
	}
}

// CacheDir returns the on-disk HTTP cache directory.
func (m *Manager) CacheDir() string {
	switch runtime.GOOS {
	case "windows":
		if base := os.Getenv("LocalAppData"); base != "" {
			return filepath.Join(base, "StoreScout", "cache")
		}
	case "darwin":
		return filepath.Join(m.DataDir, "..", "Caches", "storescout")
	default:
		if x := os.Getenv("XDG_CACHE_HOME"); x != "" {
			return filepath.Join(x, "storescout")
		}
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, ".cache", "storescout")
		}
	}
	return filepath.Join(m.DataDir, "cache")
}

func (m *Manager) path(parts ...string) string {
	return filepath.Join(append([]string{m.DataDir}, parts...)...)
}

func atomicWriteJSON(p string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// DefaultConfig returns the built-in defaults.
func DefaultConfig() Config {
	return Config{Country: "us", Format: "table", Entity: "software", CacheTTLMin: 60,
		DefaultCountries: "us,cn,jp,gb,de"}
}

// LoadConfig reads config.json, falling back to defaults.
func (m *Manager) LoadConfig() (Config, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cfg := DefaultConfig()
	b, err := os.ReadFile(m.path("config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("config.json is invalid: %w", err)
	}
	return cfg, nil
}

// SaveConfig persists the config.
func (m *Manager) SaveConfig(cfg Config) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return atomicWriteJSON(m.path("config.json"), cfg)
}

// LoadWatchlist reads watchlist.json.
func (m *Manager) LoadWatchlist() (Watchlist, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var wl Watchlist
	b, err := os.ReadFile(m.path("watchlist.json"))
	if errors.Is(err, os.ErrNotExist) {
		return wl, nil
	}
	if err != nil {
		return wl, err
	}
	return wl, json.Unmarshal(b, &wl)
}

func (m *Manager) saveWatchlist(wl Watchlist) error {
	sort.Slice(wl.Items, func(i, j int) bool {
		if wl.Items[i].TrackID != wl.Items[j].TrackID {
			return wl.Items[i].TrackID < wl.Items[j].TrackID
		}
		return wl.Items[i].Country < wl.Items[j].Country
	})
	return atomicWriteJSON(m.path("watchlist.json"), wl)
}

// WatchAdd inserts apps if not already present (keyed by track id + country).
func (m *Manager) WatchAdd(apps []appstore.App, note string) (added int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	wl, err := m.loadWatchlistLocked()
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, a := range apps {
		exists := false
		for _, it := range wl.Items {
			if it.TrackID == a.TrackID && it.Country == a.Country {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		wl.Items = append(wl.Items, WatchItem{
			TrackID: a.TrackID, Bundle: a.BundleID, Name: a.TrackName,
			Country: a.Country, AddedAt: now, Note: note,
		})
		added++
	}
	return added, m.saveWatchlist(wl)
}

// WatchRemove removes items matching any reference (numeric id or bundle id).
func (m *Manager) WatchRemove(refs []string) (removed int, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	wl, err := m.loadWatchlistLocked()
	if err != nil {
		return 0, err
	}
	keep := wl.Items[:0]
	for _, it := range wl.Items {
		match := false
		for _, r := range refs {
			r = strings.TrimSpace(r)
			if fmt.Sprintf("%d", it.TrackID) == r || strings.EqualFold(it.Bundle, r) {
				match = true
				break
			}
		}
		if !match {
			keep = append(keep, it)
		} else {
			removed++
		}
	}
	wl.Items = keep
	return removed, m.saveWatchlist(wl)
}

func (m *Manager) loadWatchlistLocked() (Watchlist, error) {
	var wl Watchlist
	b, err := os.ReadFile(m.path("watchlist.json"))
	if errors.Is(err, os.ErrNotExist) {
		return wl, nil
	}
	if err != nil {
		return wl, err
	}
	return wl, json.Unmarshal(b, &wl)
}

// AppendSnapshot appends a snapshot line to snapshots/<id>.jsonl.
func (m *Manager) AppendSnapshot(s appstore.Snapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.path("snapshots", fmt.Sprintf("%d.jsonl", s.TrackID))
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	return enc.Encode(s)
}

// ReadSnapshots returns all snapshots for an app id, oldest first.
func (m *Manager) ReadSnapshots(trackID int64) ([]appstore.Snapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.path("snapshots", fmt.Sprintf("%d.jsonl", trackID))
	f, err := os.Open(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []appstore.Snapshot
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var s appstore.Snapshot
		if err := json.Unmarshal([]byte(line), &s); err == nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FetchedAt < out[j].FetchedAt })
	return out, sc.Err()
}

// DiffLatest computes the change between the last two snapshots of an app.
func DiffLatest(history []appstore.Snapshot) (Change, bool) {
	if len(history) < 2 {
		return Change{}, false
	}
	o, n := history[len(history)-2], history[len(history)-1]
	c := Change{
		TrackID: n.TrackID, Name: n.TrackName, Country: n.Country,
		OldVersion: o.Version, NewVersion: n.Version,
		VersionBumped: o.Version != n.Version,
		OldPrice:      o.Price, NewPrice: n.Price, Currency: n.Currency,
		PriceDelta: n.Price - o.Price, PriceDropped: n.Price < o.Price,
		OldRating: o.AverageRating, NewRating: n.AverageRating,
		RatingDelta: n.AverageRating - o.AverageRating,
		OldCount:    o.RatingCount, NewCount: n.RatingCount, At: n.FetchedAt,
	}
	return c, true
}

// SnapshotFiles lists track ids that have local history.
func (m *Manager) SnapshotFiles() ([]int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entries, err := os.ReadDir(m.path("snapshots"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var ids []int64
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".jsonl")
		var id int64
		if _, err := fmt.Sscanf(name, "%d", &id); err == nil {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}
