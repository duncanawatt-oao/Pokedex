package pokecache

import (
	"sync"
	"time"
)


type cacheEntry struct {
	createdAt 	time.Time
	val 		[]byte
}

type Cache struct {
	entries 	map[string]cacheEntry
	mu 			sync.Mutex
	interval 	time.Duration
}


func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	for range ticker.C {
		c.mu.Lock()
		for thing, val := range c.entries {
			if time.Since(val.createdAt) > c.interval {
				delete(c.entries, thing)
			}
		}
		c.mu.Unlock()

	}

}

func NewCache(ntrvl time.Duration) Cache {
	cch := Cache {
		entries: make(map[string]cacheEntry),
		interval: ntrvl,
	}

	go cch.reapLoop()

	return cch
}

func  (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry {
		createdAt: time.Now(),
		val:		val,
	}
	return
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	res, ok := c.entries[key] 
	return res.val, ok
}