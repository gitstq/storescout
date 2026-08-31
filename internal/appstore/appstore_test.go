package appstore

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func loadFixture(t *testing.T, name string, v any) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
}

func TestUnmarshalApp(t *testing.T) {
	var env LookupResponse
	loadFixture(t, "lookup.json", &env)
	if len(env.Results) != 1 {
		t.Fatalf("want 1 result, got %d", len(env.Results))
	}
	a := env.Results[0]
	if a.TrackID != 479516143 {
		t.Fatalf("track id = %d", a.TrackID)
	}
	if a.BundleID != "com.mojang.minecraftpe" {
		t.Fatalf("bundle = %q", a.BundleID)
	}
	if a.FileSizeBytes <= 0 {
		t.Fatalf("fileSizeBytes should be parsed from string, got %d", a.FileSizeBytes)
	}
	if a.IsFree {
		t.Fatalf("paid app must not be marked free (price=%f)", a.Price)
	}
	if a.PrimaryGenreID == 0 || a.PrimaryGenre == "" {
		t.Fatalf("primary genre not populated: %+v", a)
	}
}

func TestGenreResolve(t *testing.T) {
	cases := map[string]string{
		"6002":          "Utilities",
		"utilities":     "Utilities",
		"Photo & Video": "Photo & Video",
		"photo-video":   "Photo & Video",
		"7012":          "Puzzle",
	}
	for in, want := range cases {
		g, ok := ResolveGenre(in)
		if !ok {
			t.Fatalf("ResolveGenre(%q) not found", in)
		}
		if g.Name != want {
			t.Fatalf("ResolveGenre(%q)=%q want %q", in, g.Name, want)
		}
	}
	if _, ok := ResolveGenre("nonsense-xyz"); ok {
		t.Fatal("unknown genre should not resolve")
	}
}

func TestCountryAndEntity(t *testing.T) {
	if NormalizeCountry(" CN ", "us") != "cn" {
		t.Fatal("country normalize failed")
	}
	if NormalizeCountry("", "gb") != "gb" {
		t.Fatal("country fallback failed")
	}
	if StorefrontName("jp") != "Japan" {
		t.Fatalf("storefront name = %q", StorefrontName("jp"))
	}
	if StorefrontName("zz") != "ZZ" {
		t.Fatal("unknown code should echo upper-case")
	}
	for _, e := range []string{"software", "iPadSoftware", "macSoftware"} {
		if !ValidEntity(e) {
			t.Fatalf("%s should be valid", e)
		}
	}
	if ValidEntity("windows") {
		t.Fatal("windows is not a valid entity")
	}
}

// newTestServer serves canned pages sized from the request (id = offset+1..)
// and counts requests, optionally failing the first N with HTTP 429.
func newTestServer(t *testing.T, failFirstN int32) (*httptest.Server, *int32) {
	t.Helper()
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&calls, 1)
		if n <= failFirstN {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		q := r.URL.Query()
		country := q.Get("country")
		if strings.Contains(r.URL.Path, "/lookup") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(LookupResponse{ResultCount: 1, Results: []App{{TrackID: 1, Country: country}}})
			return
		}
		lim, _ := strconv.Atoi(q.Get("limit"))
		off, _ := strconv.Atoi(q.Get("offset"))
		results := make([]App, 0, lim)
		for i := 1; i <= lim; i++ {
			results = append(results, App{TrackID: int64(off + i), TrackName: "App", Country: country})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(SearchResponse{ResultCount: len(results), Results: results})
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func testClient(srv *httptest.Server) *Client {
	c := New("us", "software", nil, time.Second)
	c.Base = srv.URL
	c.PoliteDelay = 0
	return c
}

func TestSearchPagination(t *testing.T) {
	srv, _ := newTestServer(t, 0)
	c := testClient(srv)
	// 250 crosses the 200/page boundary, forcing an offset-based second page.
	apps, err := c.Search(context.Background(), SearchOptions{Term: "x", Limit: 250})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 250 {
		t.Fatalf("want 250 paginated results, got %d", len(apps))
	}
	if apps[0].TrackID != 1 || apps[249].TrackID != 250 {
		t.Fatalf("pagination ids not contiguous: %d..%d", apps[0].TrackID, apps[249].TrackID)
	}
	if apps[0].Country != "us" {
		t.Fatalf("country not populated: %q", apps[0].Country)
	}
}

func TestSearchShortPageStops(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always return a short page (2) regardless of requested limit.
		results := []App{{TrackID: 1}, {TrackID: 2}}
		_ = json.NewEncoder(w).Encode(SearchResponse{ResultCount: 2, Results: results})
	}))
	defer srv.Close()
	c := testClient(srv)
	apps, err := c.Search(context.Background(), SearchOptions{Term: "x", Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 2 {
		t.Fatalf("short page should terminate pagination, got %d", len(apps))
	}
}

func TestRetryOn429(t *testing.T) {
	srv, calls := newTestServer(t, 1)
	c := testClient(srv)
	apps, err := c.LookupIDs(context.Background(), []int64{1}, "us")
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) != 1 {
		t.Fatalf("want 1 app after retry, got %d", len(apps))
	}
	if atomic.LoadInt32(calls) < 2 {
		t.Fatal("expected at least one retry after 429")
	}
}

func TestCacheRoundTrip(t *testing.T) {
	dir := t.TempDir()
	cache := NewCache(dir, time.Minute)
	cache.Set("https://example/u", []byte("payload"))
	got, ok := cache.Get("https://example/u")
	if !ok || string(got) != "payload" {
		t.Fatal("cache get/set failed")
	}
	expired := NewCache(dir, -1)
	if _, ok := expired.Get("https://example/u"); ok {
		t.Fatal("non-positive TTL must disable cache reads")
	}
}
