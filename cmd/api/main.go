package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	dnsserver "sample-dns/internal/dns"
)

func main() {
	// Get DNS port from environment or use default 53
	dnsPort := 53
	if portStr := os.Getenv("DNS_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			dnsPort = port
		}
	}

	// Create DNS server
	dnsServer := dnsserver.NewDNSServer(dnsPort)

	// Setup signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start DNS server in goroutine
	go func() {
		log.Printf("[Main] Starting DNS server on port %d", dnsPort)
		if err := dnsServer.ListenAndServe(); err != nil {
			log.Printf("[Main] DNS server error: %s", err)
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()
	log.Println("[Main] Shutting down gracefully, press Ctrl+C again to force")
	stop() // Allow Ctrl+C to force shutdown

	// Shutdown DNS server
	log.Println("[Main] Shutting down DNS server...")
	if err := dnsServer.Shutdown(); err != nil {
		log.Printf("[Main] DNS server shutdown error: %v", err)
	}

	log.Println("[Main] Graceful shutdown complete")
}
