package ciscoacl6

import (
	"encoding/json"
	"net/netip"
	"reflect"
	"testing"
)

func fuzzPacket6(data []byte, i int) Packet {
	b := func(off int, def byte) byte {
		if i+off < len(data) {
			return data[i+off]
		}
		return def
	}
	proto := []uint8{6, 17, 58, 47}[b(0, 6)%4]
	var srcBytes, dstBytes [16]byte
	srcBytes[0], srcBytes[1], srcBytes[2], srcBytes[3] = 0x20, 0x01, 0x0d, 0xb8
	dstBytes[0], dstBytes[1], dstBytes[2], dstBytes[3] = 0x20, 0x01, 0x0d, 0xb8
	srcBytes[5], srcBytes[15] = b(1, 1), b(2, 1)
	dstBytes[5], dstBytes[15] = b(3, 2), b(4, 2)
	p := Packet{
		Protocol: proto,
		SrcIP:    netip.AddrFrom16(srcBytes),
		DstIP:    netip.AddrFrom16(dstBytes),
	}
	if proto == 6 || proto == 17 {
		p.SrcPort = uint16(b(5, 0))<<8 | uint16(b(6, 0))
		p.DstPort = uint16(b(7, 1))<<8 | uint16(b(8, 187))
	}
	if proto == 58 {
		types := []uint8{1, 2, 3, 4, 128, 129, 133, 134, 135, 136}
		p.IcmpType = types[int(b(9, 0))%len(types)]
	}
	return p
}

func FuzzParse(f *testing.F) {
	f.Add([]byte(doc6))
	f.Add([]byte("ipv6 access-list S3L-PLENILUNE-ACL6\n permit tcp 2001:DB8:1::/48 any eq 443\n sequence 15 permit tcp 2001:DB8:2::/48 any eq 8443\n sequence 20 deny ipv6 any any\n"))
	f.Add([]byte("ipv6 access-list SEQ6\n sequence 5 remark web\n SEQUENCE 10 permit icmp any any nd-ns\n sequence 20 deny ipv6 any any log\n!\n"))
	f.Add([]byte("ipv6 access-list BAD\n sequence\n"))
	f.Add([]byte("ipv6 access-list BAD\n sequence 0 permit ipv6 any any\n"))
	f.Add([]byte("ipv6 access-list BAD\n sequence 15\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		a1, err1 := ParseVersion(data, ParserVersion)
		a2, err2 := ParseVersion(data, ParserVersion)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic parse error: %v vs %v", err1, err2)
		}
		if err1 == nil && !reflect.DeepEqual(a1, a2) {
			t.Fatalf("non-deterministic parse ACL")
		}
		// Any input accepted by frozen v0.1 must remain accepted with identical IR in v0.2.
		if leg, legErr := ParseVersion(data, LegacyParserVersion); legErr == nil {
			if err1 != nil || !reflect.DeepEqual(leg, a1) {
				t.Fatalf("v0.2 broke v0.1 compatibility: err=%v leg=%+v v2=%+v", err1, leg, a1)
			}
		}
		if err1 != nil {
			return
		}
		raw, err := json.Marshal(a1)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		var back ACL
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if !reflect.DeepEqual(a1, back) {
			t.Fatalf("JSON round trip changed ACL")
		}
		for i := 0; i < 3; i++ {
			p := fuzzPacket6(data, i*10)
			d1, e1 := a1.Evaluate(p)
			d2, e2 := back.Evaluate(p)
			if e1 != nil || e2 != nil || !reflect.DeepEqual(d1, d2) {
				t.Fatalf("evaluate mismatch: %+v/%v vs %+v/%v", d1, e1, d2, e2)
			}
		}
	})
}
