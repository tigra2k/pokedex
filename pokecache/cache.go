package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	CreateAt time.Time
	Val      []byte
}

type Cache struct {
	sync.RWMutex
	items  map[string]cacheEntry
	expire time.Duration
}

func NewCache(interval time.Duration) Cache {
	c := Cache{expire: interval, items: make(map[string]cacheEntry)}
	go c.reapLoop(interval)
	return c
}

func (c Cache) Add(key string, val []byte) {
	c.Lock()
	defer c.Unlock()
	c.items[key] = cacheEntry{CreateAt: time.Now(), Val: val}
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.RLock()
	defer c.RUnlock()
	v, ok := c.items[key]
	if !ok {
		return []byte{}, false
	}
	return v.Val, true
}

func (c Cache) reapLoop(interval time.Duration) {
	tiker := time.NewTicker(interval)
	defer tiker.Stop()
	for range tiker.C {

		c.Lock()
		defer c.Unlock()

		for key, val := range c.items {
			if time.Since(val.CreateAt) > c.expire {
				delete(c.items, key)
			}
		}
	}
}
