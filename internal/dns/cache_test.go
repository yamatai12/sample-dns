package dns

import (
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestCacheGetSet(t *testing.T) {
	cache := NewDNSCache()

	// Create a test record
	rr, _ := dns.NewRR("example.com. 300 IN A 192.0.2.1")
	records := []dns.RR{rr}

	// Set the record
	cache.Set("example.com.", dns.TypeA, records, 300)

	// Get the record
	retrieved, found := cache.Get("example.com.", dns.TypeA)
	if !found {
		t.Fatal("Expected to find record in cache")
	}

	if len(retrieved) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(retrieved))
	}

	if retrieved[0].String() != records[0].String() {
		t.Errorf("Retrieved record doesn't match: expected %s, got %s", records[0].String(), retrieved[0].String())
	}
}

func TestCacheExpiration(t *testing.T) {
	cache := NewDNSCache()

	// Create a test record with short TTL
	rr, _ := dns.NewRR("example.com. 1 IN A 192.0.2.1")
	records := []dns.RR{rr}

	// Set the record with 1 second TTL
	cache.Set("example.com.", dns.TypeA, records, 1)

	// Should be found immediately
	_, found := cache.Get("example.com.", dns.TypeA)
	if !found {
		t.Fatal("Expected to find record in cache")
	}

	// Wait for expiration
	time.Sleep(2 * time.Second)

	// Should not be found after expiration
	_, found = cache.Get("example.com.", dns.TypeA)
	if found {
		t.Fatal("Expected record to be expired")
	}
}

func TestCacheClear(t *testing.T) {
	cache := NewDNSCache()

	// Add multiple records
	rr1, _ := dns.NewRR("example.com. 300 IN A 192.0.2.1")
	rr2, _ := dns.NewRR("test.com. 300 IN A 192.0.2.2")

	cache.Set("example.com.", dns.TypeA, []dns.RR{rr1}, 300)
	cache.Set("test.com.", dns.TypeA, []dns.RR{rr2}, 300)

	// Clear cache
	cache.Clear()

	// Both should be gone
	_, found1 := cache.Get("example.com.", dns.TypeA)
	_, found2 := cache.Get("test.com.", dns.TypeA)

	if found1 || found2 {
		t.Fatal("Expected cache to be empty after clear")
	}
}

func TestCacheStats(t *testing.T) {
	cache := NewDNSCache()

	// Add some records
	rr, _ := dns.NewRR("example.com. 300 IN A 192.0.2.1")
	cache.Set("example.com.", dns.TypeA, []dns.RR{rr}, 300)

	stats := cache.Stats()

	totalEntries, ok := stats["total_entries"].(int)
	if !ok || totalEntries != 1 {
		t.Errorf("Expected 1 total entry, got %v", totalEntries)
	}
}
