package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	created time.Time
	value   []byte
}

type Cache struct {
	cacheEntries map[string]cacheEntry
	interval     time.Duration
	lock         sync.Mutex
	ticker       *time.Ticker
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{
		cacheEntries: make(map[string]cacheEntry),
		interval:     interval,
	}

	go cache.readLoop()

	return &cache
}

func (cache *Cache) readLoop() {
	cache.ticker = time.NewTicker(cache.interval)

	for time := range cache.ticker.C {
		cache.lock.Lock()
		for key, cacheEntry := range cache.cacheEntries {
			if cacheEntry.created.Add(cache.interval).Before(time) {
				delete(cache.cacheEntries, key)
			}
		}
		cache.lock.Unlock()
	}
}

func (cache *Cache) Add(key string, val []byte) {
	cache.lock.Lock()
	cache.cacheEntries[key] = cacheEntry{
		created: time.Now(),
		value:   val,
	}
	cache.lock.Unlock()
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.lock.Lock()
	defer cache.lock.Unlock()

	if val, ok := cache.cacheEntries[key]; ok {
		return val.value, true
	}

	return []byte{}, false
}
