package edns

import (
	"testing"

	"github.com/coredns/coredns/plugin/pkg/transport"

	"github.com/miekg/dns"
)

func TestVersion(t *testing.T) {
	m := ednsMsg()
	m.Extra[0].(*dns.OPT).SetVersion(2)

	r, err := Version(m)
	if err == nil {
		t.Errorf("Expected wrong version, but got OK")
	}
	if r.Question == nil {
		t.Errorf("Expected question section, but got nil")
	}
	if r.Rcode != dns.RcodeBadVers {
		t.Errorf("Expected Rcode to be of BADVER (16), but got %d", r.Rcode)
	}
	if r.Extra == nil {
		t.Errorf("Expected OPT section, but got nil")
	}
}

func TestVersionNoEdns(t *testing.T) {
	m := ednsMsg()
	m.Extra = nil

	r, err := Version(m)
	if err != nil {
		t.Errorf("Expected no error, but got one: %s", err)
	}
	if r != nil {
		t.Errorf("Expected nil since not an EDNS0 request, but did not got nil")
	}
}

func ednsMsg() *dns.Msg {
	m := new(dns.Msg)
	m.SetQuestion("example.com.", dns.TypeA)
	o := new(dns.OPT)
	o.Hdr.Name = "."
	o.Hdr.Rrtype = dns.TypeOPT
	m.Extra = append(m.Extra, o)
	return m
}

func TestSize(t *testing.T) {
	tests := []struct {
		proto string
		size  uint16
		want  uint16
	}{
		{"udp", 2000, 2000},
		{"udp", 0, dns.MinMsgSize},
		{"udp", 100, dns.MinMsgSize},
		{"tcp", 2000, dns.MaxMsgSize},
		{"tcp", 0, dns.MaxMsgSize},
		// RFC 9250 4.6: the EDNS0 UDP size is ignored by DoQ; the maximum
		// message size is always 65535, even without an OPT record.
		{transport.QUIC, 2000, dns.MaxMsgSize},
		{transport.QUIC, 0, dns.MaxMsgSize},
	}
	for _, tc := range tests {
		if got := Size(tc.proto, tc.size); got != tc.want {
			t.Errorf("Size(%q, %d) = %d, want %d", tc.proto, tc.size, got, tc.want)
		}
	}
}
