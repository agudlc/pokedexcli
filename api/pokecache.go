package pokeapi

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	cache    map[string]cacheEntry
	interval time.Duration
	mu       sync.Mutex
}

func NewCache(timer time.Duration) *Cache {
	newCache := &Cache{
		cache:    map[string]cacheEntry{},
		interval: timer,
	}
	go newCache.reapLoop()
	return newCache
}

func (cache *Cache) add(key string, val []byte) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.cache[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (cache *Cache) get(key string) ([]byte, bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	item, isPresent := cache.cache[key]
	return item.val, isPresent
}

func (cache *Cache) reapLoop() {
	ticker := time.NewTicker(cache.interval)
	for range ticker.C {
		cache.mu.Lock()
		for key, entry := range cache.cache {
			if time.Since(entry.createdAt) > cache.interval {
				delete(cache.cache, key)
			}
		}
		cache.mu.Unlock()
	}
}
