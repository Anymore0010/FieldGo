package standquery

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// CachedResult is the reusable outcome of one row.
type CachedResult struct {
	Label  Label    `json:"label"`
	Type   string   `json:"type,omitempty"`
	Status string   `json:"status"`
	Issues []string `json:"issues,omitempty"`
}

type cacheEntry struct {
	Key    string       `json:"key"`
	Result CachedResult `json:"result"`
}

// Cache is a content-addressed JSONL cache under the tool directory.
type Cache struct {
	path    string
	mu      sync.Mutex
	entries map[string]CachedResult
}

// CachePath is the cache file location.
func CachePath(dir string) string { return filepath.Join(dir, "cache.jsonl") }

// CacheKey hashes messages, service, intent, type, language, protocol hash,
// model and the entity-check setting.
func CacheKey(turnsText, service, intent, typeCode, lang, protocolHash, model string, ignoreEntity bool) string {
	h := sha256.New()
	flags := "0"
	if ignoreEntity {
		flags = "1"
	}
	for _, part := range []string{turnsText, service, intent, typeCode, NormalizeLang(lang), protocolHash, model, flags} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// OpenCache loads existing entries, ignoring malformed trailing lines so a
// crash mid-append never breaks a later run.
func OpenCache(dir string) (*Cache, error) {
	c := &Cache{path: CachePath(dir), entries: map[string]CachedResult{}}
	f, err := os.Open(c.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, nil
		}
		return c, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e cacheEntry
		if json.Unmarshal([]byte(line), &e) != nil || e.Key == "" {
			continue
		}
		c.entries[e.Key] = e.Result
	}
	if err := sc.Err(); err != nil {
		return c, err
	}
	return c, nil
}

// Get returns a cached result.
func (c *Cache) Get(key string) (CachedResult, bool) {
	if c == nil {
		return CachedResult{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.entries[key]
	return v, ok
}

// Put appends one result and updates the in-memory map.
func (c *Cache) Put(key string, res CachedResult) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil {
		c.entries = map[string]CachedResult{}
	}
	c.entries[key] = res
	if err := os.MkdirAll(filepath.Dir(c.path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(c.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := json.Marshal(cacheEntry{Key: key, Result: res})
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return err
}

// ClearCache removes the cache file (used by "重新生成").
func ClearCache(dir string) error {
	err := os.Remove(CachePath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
