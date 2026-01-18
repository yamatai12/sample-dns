package dns

import (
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

	// Only handle A and AAAA records
	if q.Qtype != dns.TypeA && q.Qtype != dns.TypeAAAA {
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
		var ips []string
		for _, rr := range records {
			if a, ok := rr.(*dns.A); ok {
				ips = append(ips, a.A.String())
			} else if aaaa, ok := rr.(*dns.AAAA); ok {
				ips = append(ips, aaaa.AAAA.String())
			}
		}
		if len(ips) > 0 {
			logInfo("Result: %s -> %s", q.Name, strings.Join(ips, ", "))
		}
	}

	// Write response
	if err := w.WriteMsg(msg); err != nil {
		log.Printf("[ERROR] Failed to write response: %v", err)
	}
}
