package appstore

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"time"
)

// Cache is a tiny content-addressed HTTP response cache on disk. Each cached
// payload is a file named after the sha256 of its request URL; freshness is
// derived from the file mtime. It exists to be polite to Apple's public API
// and to make repeated CLI invocations instant.
type Cache struct {
	Dir string
	TTL time.Duration
}

// NewCache creates the cache directory if needed. A zero dir disables caching.
func NewCache(dir string, ttl time.Duration) *Cache {
	if dir == "" {
		return &Cache{Dir: "", TTL: ttl}
	}
	_ = os.MkdirAll(dir, 0o755)
	return &Cache{Dir: dir, TTL: ttl}
}

func (c *Cache) key(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:])
}

// Get returns the cached bytes when a fresh entry exists.
func (c *Cache) Get(url string) ([]byte, bool) {
	if c == nil || c.Dir == "" || c.TTL <= 0 {
		return nil, false
	}
	p := filepath.Join(c.Dir, c.key(url))
	fi, err := os.Stat(p)
	if err != nil || time.Since(fi.ModTime()) > c.TTL {
		return nil, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

// Set stores a payload under the URL's key.
func (c *Cache) Set(url string, body []byte) {
	if c == nil || c.Dir == "" {
		return
	}
	p := filepath.Join(c.Dir, c.key(url))
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, body, 0o644); err == nil {
		_ = os.Rename(tmp, p)
	}
}
