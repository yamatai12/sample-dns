package dns

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/miekg/dns"
)

var (
	ErrNXDOMAIN      = errors.New("domain does not exist")
	ErrTimeout       = errors.New("query timeout")
	ErrServerFailure = errors.New("upstream server failure")
	ErrMaxDepth      = errors.New("maximum recursion depth exceeded")
)

const (
	maxRecursionDepth = 10
	queryTimeout      = 5 * time.Second
)

// Resolver handles recursive DNS resolution
type Resolver struct {
	cache       *DNSCache
	recordStore *RecordStore
	client      *dns.Client
}

// NewResolver creates a new DNS resolver
func NewResolver(cache *DNSCache, recordStore *RecordStore) *Resolver {
	return &Resolver{
		cache:       cache,
		recordStore: recordStore,
		client: &dns.Client{
			Timeout: queryTimeout,
		},
	}
}

// Resolve resolves a domain name to IP addresses
func (r *Resolver) Resolve(domain string, qtype uint16) ([]dns.RR, error) {
	// Ensure domain ends with a dot (FQDN)
	if len(domain) > 0 && domain[len(domain)-1] != '.' {
		domain = domain + "."
	}

	// 1. Check local record store first
	if records, found := r.recordStore.Get(domain, qtype); found {
		logDebug("[Resolver] Found in local record store: %s (%d)", domain, qtype)
		rrs := make([]dns.RR, len(records))
		for i, record := range records {
			rrs[i] = record.ToRR()
		}
		return rrs, nil
	}

	// 2. Check cache
	if records, found := r.cache.Get(domain, qtype); found {
		logDebug("[Resolver] Cache hit: %s (%d)", domain, qtype)
		return records, nil
	}

	// 3. Perform recursive resolution
	logDebug("[Resolver] Starting recursive resolution for: %s (%d)", domain, qtype)
	return r.recursiveResolve(domain, qtype, 0)
}

// recursiveResolve performs iterative resolution starting from root servers
func (r *Resolver) recursiveResolve(domain string, qtype uint16, depth int) ([]dns.RR, error) {
	// Prevent infinite recursion
	if depth >= maxRecursionDepth {
		return nil, ErrMaxDepth
	}

	// Start from a random root server
	nameserver := GetRandomRootServer() + ":53"
	logDebug("[Resolver] Starting from root server: %s", nameserver)

	return r.iterativeQuery(domain, qtype, nameserver, depth)
}

// iterativeQuery performs iterative queries following NS records
func (r *Resolver) iterativeQuery(domain string, qtype uint16, nameserver string, depth int) ([]dns.RR, error) {
	if depth >= maxRecursionDepth {
		return nil, ErrMaxDepth
	}

	logDebug("[Resolver] Querying %s for %s (type %d)", nameserver, domain, qtype)

	// Create DNS query message
	m := new(dns.Msg)
	m.SetQuestion(domain, qtype)
	m.RecursionDesired = false // We're doing iterative queries

	// Try UDP first
	response, _, err := r.client.Exchange(m, nameserver)
	if err != nil {
		// If UDP fails, try TCP
		tcpClient := &dns.Client{
			Net:     "tcp",
			Timeout: queryTimeout,
		}
		response, _, err = tcpClient.Exchange(m, nameserver)
		if err != nil {
			logDebug("[Resolver] Query failed: %v", err)
			return nil, ErrServerFailure
		}
	}

	// Check response code
	if response.Rcode == dns.RcodeNameError {
		return nil, ErrNXDOMAIN
	}

	if response.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("DNS query failed with rcode: %d", response.Rcode)
	}

	// If we have answers, cache and return them
	if len(response.Answer) > 0 {
		logDebug("[Resolver] Got %d answers from %s", len(response.Answer), nameserver)

		// Filter answers to only include the requested type
		var filteredAnswers []dns.RR
		for _, ans := range response.Answer {
			if ans.Header().Rrtype == qtype {
				filteredAnswers = append(filteredAnswers, ans)
			} else if ans.Header().Rrtype == dns.TypeCNAME {
				// Handle CNAME records
				filteredAnswers = append(filteredAnswers, ans)
			}
		}

		if len(filteredAnswers) > 0 {
			// Cache the result
			ttl := filteredAnswers[0].Header().Ttl
			r.cache.Set(domain, qtype, filteredAnswers, ttl)
			return filteredAnswers, nil
		}
	}

	// If no answers but we have NS records in authority section, follow them
	if len(response.Ns) > 0 {
		logDebug("[Resolver] Got %d NS records, following referral", len(response.Ns))

		// Find NS records
		var nsRecords []*dns.NS
		for _, ns := range response.Ns {
			if nsRec, ok := ns.(*dns.NS); ok {
				nsRecords = append(nsRecords, nsRec)
			}
		}

		if len(nsRecords) == 0 {
			return nil, ErrServerFailure
		}

		// Try to find IP addresses for NS records in additional section
		nsIP := r.findNSIP(nsRecords[0].Ns, response.Extra)

		// If we couldn't find IP in additional section, resolve the NS name
		if nsIP == "" {
			logDebug("[Resolver] Resolving NS name: %s", nsRecords[0].Ns)
			nsAddrs, err := r.iterativeQuery(nsRecords[0].Ns, dns.TypeA, GetRandomRootServer()+":53", depth+1)
			if err != nil {
				return nil, err
			}
			if len(nsAddrs) > 0 {
				if aRec, ok := nsAddrs[0].(*dns.A); ok {
					nsIP = aRec.A.String()
				}
			}
		}

		if nsIP == "" {
			return nil, ErrServerFailure
		}

		// Query the next nameserver
		// IPv6アドレスの場合は角括弧で囲む
		var nameserverWithPort string
		if strings.Contains(nsIP, ":") {
			// IPv6アドレス
			nameserverWithPort = "[" + nsIP + "]:53"
		} else {
			// IPv4アドレス
			nameserverWithPort = nsIP + ":53"
		}
		return r.iterativeQuery(domain, qtype, nameserverWithPort, depth+1)
	}

	// No answers and no referrals
	return nil, ErrServerFailure
}

// findNSIP finds an IP address for a nameserver from additional records
// Prioritizes IPv4 over IPv6
func (r *Resolver) findNSIP(nsName string, additional []dns.RR) string {
	// Ensure nsName ends with dot
	if len(nsName) > 0 && nsName[len(nsName)-1] != '.' {
		nsName = nsName + "."
	}

	// First pass: look for IPv4 addresses (preferred)
	for _, rr := range additional {
		if aRec, ok := rr.(*dns.A); ok {
			if strings.EqualFold(aRec.Hdr.Name, nsName) {
				return aRec.A.String()
			}
		}
	}

	// Second pass: only if no IPv4 found, use IPv6
	for _, rr := range additional {
		if aaaaRec, ok := rr.(*dns.AAAA); ok {
			if strings.EqualFold(aaaaRec.Hdr.Name, nsName) {
				return aaaaRec.AAAA.String()
			}
		}
	}

	return ""
}
