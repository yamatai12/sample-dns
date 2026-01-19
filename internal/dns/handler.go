package dns

import (
	"fmt"
	"log"
	"strings"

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

	// Validate query
	if len(r.Question) == 0 {
		logDebug("[Handler] Invalid query: no questions")
		msg.Rcode = dns.RcodeFormatError
		w.WriteMsg(msg)
		return
	}

	q := r.Question[0]

	// Only handle A, AAAA, and MX records
	if q.Qtype != dns.TypeA && q.Qtype != dns.TypeAAAA && q.Qtype != dns.TypeMX {
		// サポート外のクエリタイプは静かに処理（ログを出さない）
		logDebug("[Handler] Unsupported query type %d for %s, returning NotImplemented", q.Qtype, q.Name)
		msg.Rcode = dns.RcodeNotImplemented
		w.WriteMsg(msg)
		return
	}

	// Log the query in concise format (A/AAAAのみ)
	qtype := dns.TypeToString[q.Qtype]
	logInfo("Query: %s %s", qtype, q.Name)

	// Resolve the query
	records, err := h.resolver.Resolve(q.Name, q.Qtype)
	if err != nil {
		log.Printf("[ERROR] %s: %v", q.Name, err)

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

	// Log the result in concise format
	if len(records) > 0 {
		var results []string
		for _, rr := range records {
			switch rec := rr.(type) {
			case *dns.A:
				results = append(results, rec.A.String())
			case *dns.AAAA:
				results = append(results, rec.AAAA.String())
			case *dns.MX:
				// Format: "preference exchange"
				results = append(results, fmt.Sprintf("%d %s", rec.Preference, rec.Mx))
			}
		}
		if len(results) > 0 {
			logInfo("Result: %s -> %s", q.Name, strings.Join(results, ", "))
		}
	}

	// Write response
	if err := w.WriteMsg(msg); err != nil {
		log.Printf("[ERROR] Failed to write response: %v", err)
	}
}
