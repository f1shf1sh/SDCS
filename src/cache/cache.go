package cache

import (
	"sync"
)

type Cache struct {
	mutex      sync.Mutex
	lru        *lru
	cacheBytes int64
}

func (c *Cache) Add(key string, value ByteView) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.lru == nil {
		c.lru = New(c.cacheBytes, nil)
	}

	c.lru.Add(key, value)
}

func (c *Cache) Get(key string) (value ByteView, ok bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.lru == nil {
		return
	}

	if v, ok := c.lru.Get(key); ok {
		return v.(ByteView), ok
	}

	return
}

func (c *Cache) Del(key string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.lru == nil {
		return false
	}

	// 成功从缓存中删除key - value
	if c.lru.Del(key) {
		return true
	}

	return false
}
