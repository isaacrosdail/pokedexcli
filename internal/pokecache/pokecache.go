package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	cache map[string]cacheEntry
	mutex *sync.Mutex // ptr to it so it doesn't get copied accidentally
}

type cacheEntry struct {
	createdAt time.Time
	val []byte 	        // raw data we're caching
}


func (c *Cache) Add(key string, val []byte) {
	// lock mutex before, unlock after:
	c.mutex.Lock()
	defer c.mutex.Unlock() // ensures unlock happens even if something panics
	c.cache[key] = cacheEntry{createdAt: time.Now(), val: val}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	entry, ok := c.cache[key]
	if !ok {
		return nil, false
	}
	return entry.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	// remove any entries older than the interval

	ticker := time.NewTicker(interval)
	// loop over ticker.c - each tick triggers the reap logic
	for range ticker.C { // blank identifier (no val := thing, just for range)
		c.mutex.Lock()
		intervalAgo := time.Now().Add(-interval)
		// loop over entries -> check if their createdAt field is older than 'interval ago'?
		for key, entry := range c.cache {
			if entry.createdAt.Before(intervalAgo) {
				delete(c.cache, key)
			}
		}
		c.mutex.Unlock()
	}
}

func NewCache(interval time.Duration) Cache {
	// initialize the map
	c := Cache{
		cache: make(map[string]cacheEntry),
		mutex: &sync.Mutex{},
	}

	// init reapLoop
	go c.reapLoop(interval)

	return c
}
