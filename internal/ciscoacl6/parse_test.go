package ciscoacl6

import (
	"errors"
	"net/netip"
	"reflect"
	"testing"
)

const doc6 = `ipv6 access-list EDGE6
 10 permit tcp 2001:db8:1::/48 any eq 443
 20 deny udp any host 2001:db8::53 eq 53
 30 permit icmp any any echo-request
 40 deny ipv6 2001:db8:bad::/48 any
`

func TestParseIPv6Basics(t *testing.T) {
	a, err := Parse([]byte(doc6))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(a.Rules) != 4 {
		t.Fatalf("rules = %d, want 4", len(a.Rules))
	}
	r := a.Rules[0]
	// 2001:db8:1::/48: hi word fixed in its top 48 bits.
	want := Address128{
		Value:    [2]uint64{0x20010db800010000, 0},
		Wildcard: [2]uint64{0x000000000000FFFF, ^uint64(0)},
	}
	if r.Src != want {
		t.Fatalf("src cube = %+v, want %+v", r.Src, want)
	}
	if a.Rules[2].IcmpType == nil || *a.Rules[2].IcmpType != IcmpEchoRequest {
		t.Fatalf("icmp rule type = %v, want echo-request", a.Rules[2].IcmpType)
	}
	if a.Rules[3].Protocol != nil {
		t.Fatalf("ipv6 protocol must be nil (all), got %v", *a.Rules[3].Protocol)
	}
}

func TestEvaluateIPv6AndImplicitTail(t *testing.T) {
	a, err := Parse([]byte(doc6))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	pkt := func(proto uint8, src, dst string, dport uint16, icmp uint8) Packet {
		return Packet{Protocol: proto, SrcIP: netip.MustParseAddr(src), DstIP: netip.MustParseAddr(dst), DstPort: dport, IcmpType: icmp}
	}
	cases := []struct {
		p        Packet
		want     string
		implicit bool
	}{
		{pkt(6, "2001:db8:1::5", "2001:db8:2::9", 443, 0), "permit", false},
		{pkt(6, "2001:db8:1::5", "2001:db8:2::9", 80, 0), "deny", true},  // falls through to implicit deny
		{pkt(17, "2001:db8::1", "2001:db8::53", 53, 0), "deny", false},   // explicit udp deny
		{pkt(58, "2001:db8::1", "2001:db8::2", 0, 128), "permit", false}, // explicit echo-request
		{pkt(58, "2001:db8::1", "2001:db8::2", 0, 135), "permit", true},  // implicit nd-ns
		{pkt(58, "2001:db8::1", "2001:db8::2", 0, 136), "permit", true},  // implicit nd-na
		{pkt(58, "2001:db8::1", "2001:db8::2", 0, 2), "deny", true},      // packet-too-big is NOT implicit
		{pkt(6, "2001:db8:bad::1", "2001:db8::2", 443, 0), "deny", false},
	}
	for i, c := range cases {
		d, err := a.Evaluate(c.p)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if d.Action != c.want || d.Implicit != c.implicit {
			t.Fatalf("case %d: decision = %+v, want action %q implicit %v", i, d, c.want, c.implicit)
		}
	}
}

func TestParseIPv6Errors(t *testing.T) {
	docs := map[string]string{
		"ipv4 wildcard form": "ipv6 access-list X\n permit tcp 2001:db8::1 0.0.0.255 any\n",
		"object group":       "ipv6 access-list X\n permit tcp object-group G any eq 80\n",
		"icmp with ports":    "ipv6 access-list X\n permit icmp any any eq 8\n",
		"port on ipv6 proto": "ipv6 access-list X\n permit ipv6 any any eq 80\n",
		"unknown icmp type":  "ipv6 access-list X\n permit icmp any any mld-query\n",
		"two acls":           "ipv6 access-list X\n permit ipv6 any any\nipv6 access-list Y\n permit ipv6 any any\n",
		"ipv4 prefix":        "ipv6 access-list X\n permit tcp 192.0.2.0/24 any\n",
	}
	for name, doc := range docs {
		if _, err := Parse([]byte(doc)); err == nil {
			t.Fatalf("%s: expected parse error", name)
		}
	}
}

func TestParseIPv6IOSXESequencePrefix(t *testing.T) {
	csrDoc := `ipv6 access-list S3L-PLENILUNE-ACL6
 permit tcp 2001:DB8:1::/48 any eq 443
 sequence 15 permit tcp 2001:DB8:2::/48 any eq 8443
 sequence 20 deny ipv6 any any
`
	a, err := Parse([]byte(csrDoc))
	if err != nil {
		t.Fatalf("v0.2 parse CSR1000v output: %v", err)
	}
	if a.Name != "S3L-PLENILUNE-ACL6" || len(a.Rules) != 3 {
		t.Fatalf("got name=%q rules=%d, want S3L-PLENILUNE-ACL6/3", a.Name, len(a.Rules))
	}
	if a.Rules[0].Sequence != nil {
		t.Fatalf("rule 0 sequence = %v, want nil", *a.Rules[0].Sequence)
	}
	if a.Rules[1].Sequence == nil || *a.Rules[1].Sequence != 15 {
		t.Fatalf("rule 1 sequence = %v, want 15", a.Rules[1].Sequence)
	}
	if a.Rules[2].Sequence == nil || *a.Rules[2].Sequence != 20 {
		t.Fatalf("rule 2 sequence = %v, want 20", a.Rules[2].Sequence)
	}
	if !reflect.DeepEqual(a.Warnings, []string{"sequence_partial"}) {
		t.Fatalf("warnings = %v, want [sequence_partial]", a.Warnings)
	}

	// Sequenced remark and case-insensitive SEQUENCE keyword, all rules sequenced.
	seqDoc := `ipv6 access-list SEQ6
 sequence 5 remark allow web traffic
 sequence 10 permit tcp 2001:db8:1::/48 any eq 443
 SEQUENCE 20 deny ipv6 any any
`
	b, err := Parse([]byte(seqDoc))
	if err != nil {
		t.Fatalf("v0.2 parse sequenced remark/SEQUENCE: %v", err)
	}
	if len(b.Rules) != 2 || *b.Rules[0].Sequence != 10 || *b.Rules[1].Sequence != 20 {
		t.Fatalf("rules = %+v", b.Rules)
	}
	if len(b.Warnings) != 0 {
		t.Fatalf("unexpected warnings = %v", b.Warnings)
	}

	// Mixing bare <N> and sequence <N> in strictly increasing order.
	mixedDoc := `ipv6 access-list MIX6
 10 permit tcp 2001:db8:1::/48 any eq 443
 sequence 20 permit tcp 2001:db8:2::/48 any eq 8443
 30 deny ipv6 any any
`
	m, err := Parse([]byte(mixedDoc))
	if err != nil {
		t.Fatalf("v0.2 parse mixed sequence syntax: %v", err)
	}
	if len(m.Rules) != 3 || *m.Rules[0].Sequence != 10 || *m.Rules[1].Sequence != 20 || *m.Rules[2].Sequence != 30 {
		t.Fatalf("mixed rules = %+v", m.Rules)
	}
	if len(m.Warnings) != 0 {
		t.Fatalf("unexpected mixed warnings = %v", m.Warnings)
	}
}

func TestParseIPv6SequenceFailClosedAndVersionPinning(t *testing.T) {
	if !SupportedParser(LegacyParserVersion) || !SupportedParser(ParserVersion) {
		t.Fatal("SupportedParser must accept v0.1 and v0.2")
	}
	for _, bad := range []string{"", "cisco-acl6/v0.0", "cisco-acl6/v0.3", "cisco-acl/v0.4"} {
		if SupportedParser(bad) {
			t.Fatalf("SupportedParser(%q) = true, want false", bad)
		}
		if _, err := ParseVersion([]byte(doc6), bad); err == nil {
			t.Fatalf("ParseVersion(%q) succeeded, want error", bad)
		}
	}

	// v0.1 stays frozen: rejects IOS-XE sequence keyword with PARSE_UNSUPPORTED,
	// while bare <N> syntax produces identical ACL across v0.1 and v0.2.
	v1, err := ParseVersion([]byte(doc6), LegacyParserVersion)
	if err != nil {
		t.Fatalf("v0.1 parse doc6: %v", err)
	}
	v2, err := ParseVersion([]byte(doc6), ParserVersion)
	if err != nil {
		t.Fatalf("v0.2 parse doc6: %v", err)
	}
	if !reflect.DeepEqual(v1, v2) {
		t.Fatalf("v0.1 and v0.2 diverged on v0.1 input:\nv1=%+v\nv2=%+v", v1, v2)
	}

	seqInput := "ipv6 access-list X\n sequence 15 permit tcp 2001:db8:2::/48 any eq 8443\n"
	_, err = ParseVersion([]byte(seqInput), LegacyParserVersion)
	var pe *Error
	if !errors.As(err, &pe) || pe.Code != "PARSE_UNSUPPORTED" {
		t.Fatalf("v0.1 on sequence keyword = %v, want PARSE_UNSUPPORTED", err)
	}

	cases := []struct {
		name     string
		doc      string
		wantCode string
	}{
		{"sequence alone", "ipv6 access-list X\n sequence\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence zero", "ipv6 access-list X\n sequence 0 permit ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence negative", "ipv6 access-list X\n sequence -1 permit ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence uint32 overflow", "ipv6 access-list X\n sequence 4294967296 permit ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence non-numeric", "ipv6 access-list X\n sequence abc permit ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence missing rule", "ipv6 access-list X\n sequence 15\n", "PARSE_INVALID_TOKEN"},
		{"sequence remark missing text", "ipv6 access-list X\n sequence 5 remark\n", "PARSE_INVALID_TOKEN"},
		{"duplicate sequence keyword", "ipv6 access-list X\n sequence 10 permit tcp any any eq 443\n sequence 10 deny ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"decreasing sequence keyword", "ipv6 access-list X\n sequence 20 permit tcp any any eq 443\n sequence 10 deny ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"bare then equal sequence keyword", "ipv6 access-list X\n 10 permit tcp any any eq 443\n sequence 10 deny ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequence keyword then lower bare", "ipv6 access-list X\n sequence 20 permit tcp any any eq 443\n 15 deny ipv6 any any\n", "PARSE_SEQUENCE_ORDER"},
		{"sequenced remark then equal rule", "ipv6 access-list X\n sequence 10 remark web\n sequence 10 permit tcp any any eq 443\n", "PARSE_SEQUENCE_ORDER"},
		{"double sequence keyword", "ipv6 access-list X\n sequence 10 sequence 20 permit ipv6 any any\n", "PARSE_UNSUPPORTED"},
		{"bare then sequence keyword", "ipv6 access-list X\n 10 sequence 20 permit ipv6 any any\n", "PARSE_UNSUPPORTED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.doc))
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("got err=%v, want *Error(%s)", err, tc.wantCode)
			}
			if e.Code != tc.wantCode {
				t.Fatalf("code=%q, want %q (err=%v)", e.Code, tc.wantCode, e)
			}
		})
	}
}
