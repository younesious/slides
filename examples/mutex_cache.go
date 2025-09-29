package main

import (
	"fmt"
	"sync"
)

type SafeCache struct {
	mu    sync.Mutex
	store map[string]string
}

func NewSafeCache() *SafeCache {
	return &SafeCache{
		store: make(map[string]string),
	}
}

func (c *SafeCache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = value
}

func (c *SafeCache) Get(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	val, ok := c.store[key]
	return val, ok
}

func main() {
	cache := NewSafeCache()
	cache.Set("lang", "Go")

	if val, ok := cache.Get("lang"); ok {
		fmt.Println("Found:", val)
	}
}
