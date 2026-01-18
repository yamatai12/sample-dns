package dns

import (
	"fmt"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// CacheEntry represents a cached DNS record with TTL
type CacheEntry struct {
	Records   []dns.RR
	ExpiresAt time.Time
	CreatedAt time.Time
}

// IsExpired checks if the cache entry has expired
func (e *CacheEntry) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// DNSCache is a thread-safe in-memory cache for DNS records
type DNSCache struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
}

// NewDNSCache creates a new DNS cache
func NewDNSCache() *DNSCache {
	return &DNSCache{
		entries: make(map[string]*CacheEntry),
	}
}

// cacheKey generates a cache key from domain and query type
func cacheKey(domain string, qtype uint16) string {
	return fmt.Sprintf("%s:%d", domain, qtype)
}

// Get retrieves records from the cache if they exist and haven't expired
func (c *DNSCache) Get(domain string, qtype uint16) ([]dns.RR, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := cacheKey(domain, qtype)
	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}

	if entry.IsExpired() {
		return nil, false
	}

	return entry.Records, true
}

// Set stores records in the cache with the specified TTL
func (c *DNSCache) Set(domain string, qtype uint16, records []dns.RR, ttl uint32) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Use minimum TTL if provided, otherwise default to 300 seconds
	if ttl == 0 {
		ttl = 300
	}

	key := cacheKey(domain, qtype)
	c.entries[key] = &CacheEntry{
		Records:   records,
		ExpiresAt: time.Now().Add(time.Duration(ttl) * time.Second),
		CreatedAt: time.Now(),
	}
}

// Delete removes an entry from the cache
func (c *DNSCache) Delete(domain string, qtype uint16) {
	c.mu.Lock()
	defer c.mu.Unlock()

	key := cacheKey(domain, qtype)
	delete(c.entries, key)
}

// Clear removes all entries from the cache
func (c *DNSCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries = make(map[string]*CacheEntry)
}

// cleanup removes expired entries from the cache
func (c *DNSCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for key, entry := range c.entries {
		if now.After(entry.ExpiresAt) {
			delete(c.entries, key)
		}
	}
}

// StartCleanup starts a background goroutine to periodically remove expired entries
func (c *DNSCache) StartCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			c.cleanup()
		}
	}()
}

// Stats returns cache statistics
func (c *DNSCache) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	totalEntries := len(c.entries)
	expiredEntries := 0
	now := time.Now()

	for _, entry := range c.entries {
		if now.After(entry.ExpiresAt) {
			expiredEntries++
		}
	}

	return map[string]interface{}{
		"total_entries":   totalEntries,
		"active_entries":  totalEntries - expiredEntries,
		"expired_entries": expiredEntries,
	}
}
