package dns

import (
	"log"

	"github.com/miekg/dns"
)

// Handler implements dns.Handler interface for processing DNS queries
type Handler struct {
	resolver *Resolver
}

// NewHandler creates a new DNS handler
func NewHandler(resolver *Resolver) *Handler {
	return &Handler{
		resolver: resolver,
	}
}

// ServeDNS handles incoming DNS queries
func (h *Handler) ServeDNS(w dns.ResponseWriter, r *dns.Msg) {
	msg := new(dns.Msg)
	msg.SetReply(r)
	msg.Authoritative = false
	msg.RecursionAvailable = true

	// Log the query
	if len(r.Question) > 0 {
		q := r.Question[0]
		log.Printf("[Handler] Received query: %s (type %d) from %s", q.Name, q.Qtype, w.RemoteAddr())
	}

	// Validate query
	if len(r.Question) == 0 {
		log.Printf("[Handler] Invalid query: no questions")
		msg.Rcode = dns.RcodeFormatError
		w.WriteMsg(msg)
		return
	}

	q := r.Question[0]

	// Only handle A and AAAA records
	if q.Qtype != dns.TypeA && q.Qtype != dns.TypeAAAA {
		log.Printf("[Handler] Unsupported query type: %d", q.Qtype)
		msg.Rcode = dns.RcodeNotImplemented
		w.WriteMsg(msg)
		return
	}

	// Resolve the query
	records, err := h.resolver.Resolve(q.Name, q.Qtype)
	if err != nil {
		log.Printf("[Handler] Resolution failed for %s: %v", q.Name, err)

		if err == ErrNXDOMAIN {
			msg.Rcode = dns.RcodeNameError
		} else {
			msg.Rcode = dns.RcodeServerFailure
		}
		w.WriteMsg(msg)
		return
	}

	// Add records to answer section
	msg.Answer = records
	msg.Rcode = dns.RcodeSuccess

	log.Printf("[Handler] Successfully resolved %s with %d answers", q.Name, len(records))

	// Write response
	if err := w.WriteMsg(msg); err != nil {
		log.Printf("[Handler] Failed to write response: %v", err)
	}
}
