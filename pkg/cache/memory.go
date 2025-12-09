package cache

import (
	"sync"
	"time"
)

type MemoryCache struct {
	data map[string]cacheItem
	mutex sync.RWMutex
}

type cacheItem struct {
	value      interface{}
	expiration time.Time
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		data: make(map[string]cacheItem),
	}
}

// Set 设置缓存
func (m *MemoryCache) Set(key string, value interface{}, expiration time.Duration) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	m.data[key] = cacheItem{
		value:      value,
		expiration: time.Now().Add(expiration),
	}
}

// Get 获取缓存
func (m *MemoryCache) Get(key string) (interface{}, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	item, exists := m.data[key]
	if !exists {
		return nil, false
	}
	
	// 检查是否过期
	if time.Now().After(item.expiration) {
		delete(m.data, key)
		return nil, false
	}
	
	return item.value, true
}

// Delete 删除缓存
func (m *MemoryCache) Delete(key string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.data, key)
}

// Exists 检查键是否存在
func (m *MemoryCache) Exists(key string) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	
	item, exists := m.data[key]
	if !exists {
		return false
	}
	
	// 检查是否过期
	if time.Now().After(item.expiration) {
		delete(m.data, key)
		return false
	}
	
	return true
}

// Clear 清空所有缓存
func (m *MemoryCache) Clear() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.data = make(map[string]cacheItem)
}

// Cleanup 清理过期缓存
func (m *MemoryCache) Cleanup() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	
	now := time.Now()
	for key, item := range m.data {
		if now.After(item.expiration) {
			delete(m.data, key)
		}
	}
}

// Size 获取缓存数量
func (m *MemoryCache) Size() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.data)
}