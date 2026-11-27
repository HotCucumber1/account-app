package metadata

import (
	"sync"
	"time"

	domainservice "cinemareg/internal/cinemareg/domain/service"
)

type cache struct {
	ttl  time.Duration
	mu   sync.Mutex
	data map[string]cacheEntry
}

type cacheEntry struct {
	value     []domainservice.Suggestion
	expiresAt time.Time
}

func newCache(ttl time.Duration) *cache {
	return &cache{
		ttl:  ttl,
		data: map[string]cacheEntry{},
	}
}

func (c *cache) get(key string) ([]domainservice.Suggestion, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.data[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.value, true
}

func (c *cache) set(key string, value []domainservice.Suggestion) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = cacheEntry{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	}
}
