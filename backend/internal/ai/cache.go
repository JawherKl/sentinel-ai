package ai

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
	"fmt"

	"github.com/JawherKl/backend/internal/types"
)

type CacheItem struct {
	Explanation string
	ModelUsed   string
	Timestamp   time.Time
}

type ExplanationCache struct {
	mu    sync.RWMutex
	items map[string]CacheItem
	ttl   time.Duration
}

func NewExplanationCache(ttl time.Duration) *ExplanationCache {
	cache := &ExplanationCache{
		items: make(map[string]CacheItem),
		ttl:   ttl,
	}
	
	// Start background cleanup goroutine
	go cache.cleanupPeriodically()
	
	return cache
}

func (c *ExplanationCache) GenerateKey(vuln types.Vulnerability, code, language string) string {
	// Create a unique key based on vulnerability, code, and language
	data := fmt.Sprintf("%s-%s-%s-%s-%s", 
		vuln.RuleID, vuln.Title, code, language, vuln.Severity)
	
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (c *ExplanationCache) Get(key string) (CacheItem, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	item, exists := c.items[key]
	if !exists {
		return CacheItem{}, false
	}
	
	// Check if item is expired
	if time.Since(item.Timestamp) > c.ttl {
		return CacheItem{}, false
	}
	
	return item, true
}

func (c *ExplanationCache) Set(key string, explanation, modelUsed string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.items[key] = CacheItem{
		Explanation: explanation,
		ModelUsed:   modelUsed,
		Timestamp:   time.Now(),
	}
}

func (c *ExplanationCache) cleanupPeriodically() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.Sub(item.Timestamp) > c.ttl {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

// Global cache with 24-hour TTL
var globalCache = NewExplanationCache(24 * time.Hour)

func GetGlobalCache() *ExplanationCache {
	return globalCache
}