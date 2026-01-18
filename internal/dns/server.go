package dns

import (
	"fmt"
	"log"
	"time"

	"github.com/miekg/dns"
)

// DNSServer manages the DNS server lifecycle
type DNSServer struct {
	udpServer   *dns.Server
	tcpServer   *dns.Server
	resolver    *Resolver
	cache       *DNSCache
	recordStore *RecordStore
	port        int
}

// NewDNSServer creates a new DNS server instance
func NewDNSServer(port int) *DNSServer {
	// Initialize components
	cache := NewDNSCache()
	recordStore := NewRecordStore()
	resolver := NewResolver(cache, recordStore)
	handler := NewHandler(resolver)

	// Create server address
	addr := fmt.Sprintf(":%d", port)

	return &DNSServer{
		udpServer: &dns.Server{
			Addr:    addr,
			Net:     "udp",
			Handler: handler,
		},
		tcpServer: &dns.Server{
			Addr:    addr,
			Net:     "tcp",
			Handler: handler,
		},
		resolver:    resolver,
		cache:       cache,
		recordStore: recordStore,
		port:        port,
	}
}

// ListenAndServe starts the DNS server (both UDP and TCP)
func (s *DNSServer) ListenAndServe() error {
	// Start cache cleanup goroutine
	log.Println("[DNS Server] Starting cache cleanup routine")
	s.cache.StartCleanup(1 * time.Minute)

	// Start UDP server in a goroutine
	go func() {
		log.Printf("[DNS Server] Starting UDP server on port %d", s.port)
		if err := s.udpServer.ListenAndServe(); err != nil {
			log.Printf("[DNS Server] UDP server error: %v", err)
		}
	}()

	// Start TCP server (blocks)
	log.Printf("[DNS Server] Starting TCP server on port %d", s.port)
	return s.tcpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the DNS server
func (s *DNSServer) Shutdown() error {
	log.Println("[DNS Server] Shutting down...")

	// Shutdown UDP server
	if err := s.udpServer.Shutdown(); err != nil {
		log.Printf("[DNS Server] UDP shutdown error: %v", err)
		return err
	}

	// Shutdown TCP server
	if err := s.tcpServer.Shutdown(); err != nil {
		log.Printf("[DNS Server] TCP shutdown error: %v", err)
		return err
	}

	log.Println("[DNS Server] Shutdown complete")
	return nil
}

// GetCache returns the DNS cache instance
func (s *DNSServer) GetCache() *DNSCache {
	return s.cache
}

// GetRecordStore returns the record store instance
func (s *DNSServer) GetRecordStore() *RecordStore {
	return s.recordStore
}

// GetResolver returns the resolver instance
func (s *DNSServer) GetResolver() *Resolver {
	return s.resolver
}
