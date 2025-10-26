package pokeapi

import (
	"time"
	"sync"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}


type Cache struct {
	entries map[string]cacheEntry
	mu sync.Mutex
}


func (c *Cache) Add(key string, val []byte) {

	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val: val,
	}

}


func (c *Cache) Get(key string) ([]byte, bool) {

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, exists := c.entries[key]

	if exists {
		return entry.val, exists
	}

	return []byte{}, false
}


func (c *Cache) reapLoop(interval time.Duration) {
 
	t := time.NewTicker(interval)

	for {

		now := <-t.C
		c.mu.Lock()
		for key, entry := range c.entries {
			if now.After(entry.createdAt.Add(interval)) {
				delete(c.entries, key)
			}
		}

		c.mu.Unlock()
	}


}


func NewCache(interval time.Duration) *Cache {

	c := Cache{
		entries: make(map[string]cacheEntry), 
		mu: sync.Mutex{},
	}

	go c.reapLoop(interval)

	return &c
}
