package dns

import (
	"testing"

	"github.com/miekg/dns"
)

func TestRecordValidation(t *testing.T) {
	tests := []struct {
		name      string
		record    DNSRecord
		shouldErr bool
	}{
		{
			name: "valid A record",
			record: DNSRecord{
				Domain: "example.com",
				Type:   dns.TypeA,
				Value:  "192.0.2.1",
				TTL:    300,
			},
			shouldErr: false,
		},
		{
			name: "valid AAAA record",
			record: DNSRecord{
				Domain: "example.com",
				Type:   dns.TypeAAAA,
				Value:  "2001:db8::1",
				TTL:    300,
			},
			shouldErr: false,
		},
		{
			name: "invalid IP for A record",
			record: DNSRecord{
				Domain: "example.com",
				Type:   dns.TypeA,
				Value:  "2001:db8::1", // IPv6 for A record
				TTL:    300,
			},
			shouldErr: true,
		},
		{
			name: "invalid IP for AAAA record",
			record: DNSRecord{
				Domain: "example.com",
				Type:   dns.TypeAAAA,
				Value:  "192.0.2.1", // IPv4 for AAAA record
				TTL:    300,
			},
			shouldErr: true,
		},
		{
			name: "empty domain",
			record: DNSRecord{
				Domain: "",
				Type:   dns.TypeA,
				Value:  "192.0.2.1",
				TTL:    300,
			},
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.record.Validate()
			if tt.shouldErr && err == nil {
				t.Errorf("Expected error but got none")
			}
			if !tt.shouldErr && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

func TestRecordStoreAddGet(t *testing.T) {
	store := NewRecordStore()

	record := DNSRecord{
		Domain: "example.com",
		Type:   dns.TypeA,
		Value:  "192.0.2.1",
		TTL:    300,
	}

	if err := store.Add(record); err != nil {
		t.Fatalf("Failed to add record: %v", err)
	}

	records, found := store.Get("example.com.", dns.TypeA)
	if !found {
		t.Fatal("Expected to find record")
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if records[0].Value != "192.0.2.1" {
		t.Errorf("Expected IP 192.0.2.1, got %s", records[0].Value)
	}
}

func TestRecordStoreDelete(t *testing.T) {
	store := NewRecordStore()

	record := DNSRecord{
		Domain: "example.com",
		Type:   dns.TypeA,
		Value:  "192.0.2.1",
		TTL:    300,
	}

	store.Add(record)

	// Delete the record
	err := store.Delete("example.com", dns.TypeA, "192.0.2.1")
	if err != nil {
		t.Fatalf("Failed to delete record: %v", err)
	}

	// Should not be found
	_, found := store.Get("example.com.", dns.TypeA)
	if found {
		t.Fatal("Expected record to be deleted")
	}
}

func TestRecordStoreList(t *testing.T) {
	store := NewRecordStore()

	record1 := DNSRecord{
		Domain: "example.com",
		Type:   dns.TypeA,
		Value:  "192.0.2.1",
		TTL:    300,
	}

	record2 := DNSRecord{
		Domain: "test.com",
		Type:   dns.TypeA,
		Value:  "192.0.2.2",
		TTL:    300,
	}

	store.Add(record1)
	store.Add(record2)

	records := store.List()
	if len(records) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(records))
	}
}

func TestRecordToRR(t *testing.T) {
	record := DNSRecord{
		Domain: "example.com.",
		Type:   dns.TypeA,
		Value:  "192.0.2.1",
		TTL:    300,
	}

	rr := record.ToRR()
	if rr == nil {
		t.Fatal("Expected non-nil RR")
	}

	aRec, ok := rr.(*dns.A)
	if !ok {
		t.Fatal("Expected A record")
	}

	if aRec.A.String() != "192.0.2.1" {
		t.Errorf("Expected IP 192.0.2.1, got %s", aRec.A.String())
	}

	if aRec.Hdr.Ttl != 300 {
		t.Errorf("Expected TTL 300, got %d", aRec.Hdr.Ttl)
	}
}

func TestDNSRecordValidate_MX(t *testing.T) {
	tests := []struct {
		name    string
		record  DNSRecord
		wantErr bool
	}{
		{
			name: "valid MX record",
			record: DNSRecord{
				Domain: "example.com.",
				Type:   dns.TypeMX,
				Value:  "10 mail.example.com.",
				TTL:    300,
			},
			wantErr: false,
		},
		{
			name: "MX with high preference",
			record: DNSRecord{
				Domain: "example.com.",
				Type:   dns.TypeMX,
				Value:  "65535 mail.example.com.",
				TTL:    300,
			},
			wantErr: false,
		},
		{
			name: "invalid MX - missing exchange",
			record: DNSRecord{
				Domain: "example.com.",
				Type:   dns.TypeMX,
				Value:  "10",
				TTL:    300,
			},
			wantErr: true,
		},
		{
			name: "invalid MX - non-numeric preference",
			record: DNSRecord{
				Domain: "example.com.",
				Type:   dns.TypeMX,
				Value:  "abc mail.example.com.",
				TTL:    300,
			},
			wantErr: true,
		},
		{
			name: "invalid MX - exchange without trailing dot",
			record: DNSRecord{
				Domain: "example.com.",
				Type:   dns.TypeMX,
				Value:  "10 mail.example.com",
				TTL:    300,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.record.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDNSRecordToRR_MX(t *testing.T) {
	record := DNSRecord{
		Domain: "example.com.",
		Type:   dns.TypeMX,
		Value:  "10 mail.example.com.",
		TTL:    300,
	}

	rr := record.ToRR()
	mx, ok := rr.(*dns.MX)
	if !ok {
		t.Fatalf("ToRR() did not return *dns.MX")
	}

	if mx.Preference != 10 {
		t.Errorf("MX Preference = %d, want 10", mx.Preference)
	}
	if mx.Mx != "mail.example.com." {
		t.Errorf("MX Exchange = %s, want mail.example.com.", mx.Mx)
	}
	if mx.Hdr.Ttl != 300 {
		t.Errorf("MX TTL = %d, want 300", mx.Hdr.Ttl)
	}
}
