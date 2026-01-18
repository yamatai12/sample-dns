package dns

import (
	"errors"
	"fmt"
	"net"
	"sync"

	"github.com/miekg/dns"
)

var (
	ErrInvalidRecord  = errors.New("invalid record format")
	ErrInvalidDomain  = errors.New("invalid domain name")
	ErrInvalidIP      = errors.New("invalid IP address")
	ErrRecordNotFound = errors.New("record not found")
)

// DNSRecord represents a manually configured DNS record
type DNSRecord struct {
	Domain string `json:"domain"` // Fully qualified domain name
	Type   uint16 `json:"type"`   // dns.TypeA or dns.TypeAAAA
	Value  string `json:"value"`  // IP address
	TTL    uint32 `json:"ttl"`    // Time to live in seconds
}

// Validate checks if the DNS record is valid
func (r *DNSRecord) Validate() error {
	// Check domain
	if r.Domain == "" {
		return ErrInvalidDomain
	}

	// Ensure domain ends with a dot (FQDN)
	if r.Domain[len(r.Domain)-1] != '.' {
		r.Domain = r.Domain + "."
	}

	// Check record type
	if r.Type != dns.TypeA && r.Type != dns.TypeAAAA {
		return fmt.Errorf("unsupported record type: %d (only A and AAAA supported)", r.Type)
	}

	// Check IP address
	ip := net.ParseIP(r.Value)
	if ip == nil {
		return ErrInvalidIP
	}

	// Validate IP type matches record type
	if r.Type == dns.TypeA {
		if ip.To4() == nil {
			return fmt.Errorf("type A record requires IPv4 address")
		}
	} else if r.Type == dns.TypeAAAA {
		if ip.To4() != nil {
			return fmt.Errorf("type AAAA record requires IPv6 address")
		}
	}

	// Set default TTL if not specified
	if r.TTL == 0 {
		r.TTL = 300
	}

	return nil
}

// ToRR converts DNSRecord to dns.RR (resource record)
func (r *DNSRecord) ToRR() dns.RR {
	if r.Type == dns.TypeA {
		return &dns.A{
			Hdr: dns.RR_Header{
				Name:   r.Domain,
				Rrtype: dns.TypeA,
				Class:  dns.ClassINET,
				Ttl:    r.TTL,
			},
			A: net.ParseIP(r.Value).To4(),
		}
	} else if r.Type == dns.TypeAAAA {
		return &dns.AAAA{
			Hdr: dns.RR_Header{
				Name:   r.Domain,
				Rrtype: dns.TypeAAAA,
				Class:  dns.ClassINET,
				Ttl:    r.TTL,
			},
			AAAA: net.ParseIP(r.Value).To16(),
		}
	}
	return nil
}

// RecordStore manages manually registered DNS records
type RecordStore struct {
	mu      sync.RWMutex
	records map[string][]DNSRecord // Key: "domain:type"
}

// NewRecordStore creates a new record store
func NewRecordStore() *RecordStore {
	return &RecordStore{
		records: make(map[string][]DNSRecord),
	}
}

// recordKey generates a storage key from domain and record type
func recordKey(domain string, qtype uint16) string {
	return fmt.Sprintf("%s:%d", domain, qtype)
}

// Add adds a new DNS record to the store
func (rs *RecordStore) Add(record DNSRecord) error {
	if err := record.Validate(); err != nil {
		return err
	}

	rs.mu.Lock()
	defer rs.mu.Unlock()

	key := recordKey(record.Domain, record.Type)

	// Check if record already exists
	for _, existing := range rs.records[key] {
		if existing.Value == record.Value {
			// Update existing record
			existing.TTL = record.TTL
			return nil
		}
	}

	// Add new record
	rs.records[key] = append(rs.records[key], record)
	return nil
}

// Get retrieves DNS records for a given domain and type
func (rs *RecordStore) Get(domain string, qtype uint16) ([]DNSRecord, bool) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	// Ensure domain ends with a dot
	if len(domain) > 0 && domain[len(domain)-1] != '.' {
		domain = domain + "."
	}

	key := recordKey(domain, qtype)
	records, exists := rs.records[key]
	if !exists || len(records) == 0 {
		return nil, false
	}

	return records, true
}

// Delete removes a specific DNS record
func (rs *RecordStore) Delete(domain string, qtype uint16, value string) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	// Ensure domain ends with a dot
	if len(domain) > 0 && domain[len(domain)-1] != '.' {
		domain = domain + "."
	}

	key := recordKey(domain, qtype)
	records, exists := rs.records[key]
	if !exists {
		return ErrRecordNotFound
	}

	// Find and remove the record
	for i, record := range records {
		if record.Value == value {
			rs.records[key] = append(records[:i], records[i+1:]...)

			// Remove key if no records left
			if len(rs.records[key]) == 0 {
				delete(rs.records, key)
			}
			return nil
		}
	}

	return ErrRecordNotFound
}

// DeleteAll removes all records for a given domain and type
func (rs *RecordStore) DeleteAll(domain string, qtype uint16) error {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	// Ensure domain ends with a dot
	if len(domain) > 0 && domain[len(domain)-1] != '.' {
		domain = domain + "."
	}

	key := recordKey(domain, qtype)
	if _, exists := rs.records[key]; !exists {
		return ErrRecordNotFound
	}

	delete(rs.records, key)
	return nil
}

// List returns all registered DNS records
func (rs *RecordStore) List() []DNSRecord {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	var allRecords []DNSRecord
	for _, records := range rs.records {
		allRecords = append(allRecords, records...)
	}

	return allRecords
}

// Clear removes all records from the store
func (rs *RecordStore) Clear() {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	rs.records = make(map[string][]DNSRecord)
}

// Count returns the total number of records
func (rs *RecordStore) Count() int {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	count := 0
	for _, records := range rs.records {
		count += len(records)
	}

	return count
}
