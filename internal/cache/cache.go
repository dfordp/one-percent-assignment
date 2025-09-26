package cache

import (
	"sync"
	"time"
)

type entry struct {
	data   []byte
	expiry time.Time
}

type Cache struct {
	mu       sync.RWMutex
	items    map[string]entry
	hits     int
	misses   int
}


func NewCache() *Cache {
	return &Cache{
		items: make(map[string]entry),
	}
}

func (c *Cache) Set(key string, data []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry{
		data:   data,
		expiry: time.Now().Add(ttl),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.expiry) {
		c.misses++
		return nil, false
	}
	c.hits++
	return e.data, true
}


func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]entry)
}

func (c *Cache) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return map[string]interface{}{
		"items": len(c.items),
		"hits":  c.hits,
		"misses": c.misses,
	}
}

// StartEviction launches a background goroutine to periodically remove expired entries.
func (c *Cache) StartEviction(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			c.mu.Lock()
			for k, v := range c.items {
				if now.After(v.expiry) {
					delete(c.items, k)
				}
			}
			c.mu.Unlock()
		}
	}()
}
