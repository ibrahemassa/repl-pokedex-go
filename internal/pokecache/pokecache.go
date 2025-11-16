package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	sync.Mutex
	entries  map[string]CacheEntry
	interval time.Duration
}

func NewCache(dur time.Duration) *Cache {
	c := Cache{
		entries:  make(map[string]CacheEntry),
		interval: dur,
	}

	go c.reapLoop()
	return &c
}

func newCacheEntry(val []byte) CacheEntry {
	return CacheEntry{
		createdAt: time.Now().UTC(),
		val:       val,
	}
}

func (c *Cache) Add(key string, val []byte) error {
	c.Lock()
	defer c.Unlock()
	c.entries[key] = newCacheEntry(val)
	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.Lock()
	defer c.Unlock()
	entry, ok := c.entries[key]

	return entry.val, ok
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for range ticker.C {

		c.Lock()
		defer c.Unlock()
		for k, v := range c.entries {
			if time.Since(v.createdAt) >= c.interval {
				delete(c.entries, k)
			}
		}
	}
}
