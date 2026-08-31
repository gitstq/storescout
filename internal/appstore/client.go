package appstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultBase is the public iTunes API host. No authentication is used.
	DefaultBase = "https://itunes.apple.com"
	// MaxPageSize is Apple's hard cap for a single search page.
	MaxPageSize = 200
	// MaxResults caps how far the client paginates.
	MaxResults = 2000
)

// Client talks to the public iTunes Search/Lookup API using only the standard
// library. It is safe for concurrent use.
type Client struct {
	HTTP       *http.Client
	Base       string
	Country    string
	Entity     string
	Lang       string
	UserAgent  string
	Cache      *Cache
	MaxRetries int
	// PoliteDelay is slept before every live network request.
	PoliteDelay time.Duration
}

// New returns a Client with sensible defaults.
func New(country, entity string, cache *Cache, timeout time.Duration) *Client {
	if country == "" {
		country = "us"
	}
	if !ValidEntity(entity) {
		entity = "software"
	}
	if timeout <= 0 {
		timeout = 20 * time.Second
	}
	cl := &Client{
		HTTP:        &http.Client{Timeout: timeout},
		Base:        DefaultBase,
		Country:     NormalizeCountry(country, "us"),
		Entity:      entity,
		UserAgent:   "storescout/1.0 (+https://github.com/gitstq/storescout)",
		Cache:       cache,
		MaxRetries:  3,
		PoliteDelay: 120 * time.Millisecond,
	}
	// Allow pointing at a mirror/proxy (or a test server) without code changes.
	if base := strings.TrimSpace(os.Getenv("STORESCOUT_API_BASE")); base != "" {
		cl.Base = strings.TrimRight(base, "/")
		cl.PoliteDelay = 0
	}
	return cl
}

// ErrNotFound is returned when a lookup has zero matches.
var ErrNotFound = errors.New("no result found on the App Store")

// Search runs a (possibly paginated) software search. Category filtering is
// intentionally NOT delegated to the server: the iTunes search endpoint ignores
// genreId when a term is present, so callers filter on the returned apps.
func (c *Client) Search(ctx context.Context, opts SearchOptions) ([]App, error) {
	country := NormalizeCountry(opts.Country, c.Country)
	entity := opts.Entity
	if !ValidEntity(entity) {
		entity = c.Entity
	}
	limit := opts.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > MaxResults {
		limit = MaxResults
	}

	var out []App
	offset := 0
	for len(out) < limit {
		page := MaxPageSize
		if remain := limit - len(out); remain < page {
			page = remain
		}
		q := url.Values{}
		q.Set("term", opts.Term)
		q.Set("country", country)
		q.Set("media", "software")
		q.Set("entity", entity)
		q.Set("limit", strconv.Itoa(page))
		if offset > 0 {
			q.Set("offset", strconv.Itoa(offset))
		}
		if opts.Lang != "" {
			q.Set("lang", opts.Lang)
		}
		u := c.Base + "/search?" + q.Encode()
		apps, err := c.getEnvelope(ctx, u)
		if err != nil {
			return nil, err
		}
		if len(apps) == 0 {
			break
		}
		for i := range apps {
			apps[i].Country = country
			apps[i].Entity = entity
		}
		out = append(out, apps...)
		offset += len(apps)
		if len(apps) < page {
			break // last page
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// LookupIDs resolves one or more numeric track ids on a storefront.
func (c *Client) LookupIDs(ctx context.Context, ids []int64, country string) ([]App, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	q := url.Values{}
	q.Set("id", strings.Join(parts, ","))
	q.Set("country", NormalizeCountry(country, c.Country))
	return c.lookup(ctx, q)
}

// LookupBundles resolves bundle ids. Apple only accepts one bundleId per call,
// so requests are issued concurrently behind a small worker pool.
func (c *Client) LookupBundles(ctx context.Context, bundles []string, country string) ([]App, error) {
	if len(bundles) == 0 {
		return nil, nil
	}
	country = NormalizeCountry(country, c.Country)
	results := make([]App, len(bundles))
	errs := make([]error, len(bundles))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, b := range bundles {
		wg.Add(1)
		go func(i int, b string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				errs[i] = ctx.Err()
				return
			}
			defer func() { <-sem }()
			q := url.Values{}
			q.Set("bundleId", b)
			q.Set("country", country)
			apps, err := c.lookup(ctx, q)
			if err != nil {
				errs[i] = err
				return
			}
			if len(apps) > 0 {
				results[i] = apps[0]
			} else {
				errs[i] = fmt.Errorf("%w: %s", ErrNotFound, b)
			}
		}(i, b)
	}
	wg.Wait()

	var out []App
	var missing []string
	for i := range bundles {
		if errs[i] == nil {
			out = append(out, results[i])
		} else if errors.Is(errs[i], ErrNotFound) {
			missing = append(missing, bundles[i])
		} else {
			return out, errs[i]
		}
	}
	if len(out) == 0 && len(missing) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, strings.Join(missing, ", "))
	}
	return out, nil
}

// LookupRefs resolves a mixed list of numeric track ids and bundle ids.
func (c *Client) LookupRefs(ctx context.Context, refs []string, country string) ([]App, error) {
	var ids []int64
	var bundles []string
	for _, r := range refs {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		if id, err := strconv.ParseInt(r, 10, 64); err == nil {
			ids = append(ids, id)
		} else {
			bundles = append(bundles, r)
		}
	}
	var out []App
	if len(ids) > 0 {
		a, err := c.LookupIDs(ctx, ids, country)
		if err != nil {
			return nil, err
		}
		out = append(out, a...)
	}
	if len(bundles) > 0 {
		a, err := c.LookupBundles(ctx, bundles, country)
		if err != nil && len(out) == 0 {
			return nil, err
		}
		out = append(out, a...)
	}
	return out, nil
}

func (c *Client) lookup(ctx context.Context, q url.Values) ([]App, error) {
	u := c.Base + "/lookup?" + q.Encode()
	apps, err := c.getEnvelope(ctx, u)
	if err != nil {
		return nil, err
	}
	country := q.Get("country")
	for i := range apps {
		apps[i].Country = country
	}
	return apps, nil
}

// getEnvelope performs a cached, retried GET and decodes the results array.
func (c *Client) getEnvelope(ctx context.Context, rawURL string) ([]App, error) {
	body, err := c.getBytes(ctx, rawURL)
	if err != nil {
		return nil, err
	}
	var env struct {
		ResultCount int   `json:"resultCount"`
		Results     []App `json:"results"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, fmt.Errorf("decode iTunes response: %w", err)
	}
	return env.Results, nil
}

// RawGet exposes a cached, retried GET returning the raw JSON bytes (used by the
// `raw` command and tests).
func (c *Client) RawGet(ctx context.Context, rawURL string) ([]byte, error) {
	return c.getBytes(ctx, rawURL)
}

func (c *Client) getBytes(ctx context.Context, rawURL string) ([]byte, error) {
	if b, ok := c.Cache.Get(rawURL); ok {
		return b, nil
	}
	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * 400 * time.Millisecond
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
		if c.PoliteDelay > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.PoliteDelay):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			continue
		}
		switch {
		case resp.StatusCode == http.StatusOK:
			c.Cache.Set(rawURL, body)
			return body, nil
		case resp.StatusCode == 429 || resp.StatusCode >= 500:
			lastErr = fmt.Errorf("iTunes API returned %s", resp.Status)
			continue
		default:
			return nil, fmt.Errorf("iTunes API returned %s", resp.Status)
		}
	}
	return nil, fmt.Errorf("request failed after retries: %w", lastErr)
}
