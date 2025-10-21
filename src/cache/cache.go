package cache

import (
	"sdcs/util"
	"sync"
)

type Cache struct {
	mutex      sync.Mutex
	lru        *lru
	cacheBytes int64
}

func (c *Cache) Add(key string, value util.ByteView) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.lru == nil {
		c.lru = New(c.cacheBytes, nil)
	}

	c.lru.Add(key, value)
}

func (c *Cache) Get(key string) (value util.ByteView, ok bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.lru == nil {
		return
	}

	if v, ok := c.lru.Get(key); ok {
		return v.(util.ByteView), ok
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
