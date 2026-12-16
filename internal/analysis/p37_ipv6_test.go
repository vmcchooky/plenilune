package analysis

import (
	"context"
	"encoding/json"
	"testing"

	"plenilune/internal/ciscoacl"
	"plenilune/internal/ciscoacl6"
	"plenilune/internal/evidence"
	"plenilune/internal/verify6"
)

// P3-7 end-to-end: IPv6 ACL objects are analyzed by the current tool,
// sealed, and replayed; runs recorded without a v6 parser identity (the
// pre-P3-7 shape) keep IPv6 unsupported byte-for-byte.

const p37Before = `ipv6 access-list EDGE6
 permit tcp 2001:db8:1::/48 any eq 443
 deny ipv6 any any
`

const p37After = `ipv6 access-list EDGE6
 permit tcp 2001:db8:1::/48 any eq 443
 permit tcp 2001:db8:2::/48 any eq 22
 deny ipv6 any any
`

func TestP37IPv6ObjectAnalyzedAndReplayed(t *testing.T) {
	r := run(t, p37Before, p37After, nil)
	obj := object(t, r, DomainACL, "EDGE6")
	if obj.Kind != "ipv6" || obj.Status != "changed" || obj.ACL6 == nil {
		t.Fatalf("ipv6 object = %+v", obj)
	}
	if obj.ACL6.Verdict != "DIFFERENT" || !obj.ACL6.SearchComplete || len(obj.ACL6.Witnesses) == 0 {
		t.Fatalf("acl6 payload = %+v", obj.ACL6)
	}
	w := obj.ACL6.Witnesses[0]
	if w.Before.Action != "deny" || w.After.Action != "permit" {
		t.Fatalf("witness = %+v, want deny -> permit", w)
	}
	if r.Versions.ACL6Parser != ciscoacl6.ParserVersion || r.Versions.ACL6Engine != verify6.EngineVersion {
		t.Fatalf("versions = %+v", r.Versions)
	}
	out, err := Replay(context.Background(), []byte(p37Before), []byte(p37After), r)
	if err != nil || out.Status != "ANALYSIS_REPLAYED" || out.SHA256 != r.SHA256 {
		t.Fatalf("replay: %+v %v", out, err)
	}
}

func TestP37IPv6EquivalentAndImplicitTail(t *testing.T) {
	before := "ipv6 access-list ND1\n permit icmp any any nd-ns\n permit icmp any any nd-na\n deny tcp any any eq 22\n"
	after := "ipv6 access-list ND1\n deny tcp any any eq 22\n"
	r := run(t, before, after, nil)
	obj := object(t, r, DomainACL, "ND1")
	if obj.Status != "equivalent" || obj.ACL6 == nil || obj.ACL6.Verdict != "EQUIVALENT" {
		t.Fatalf("nd object = %+v", obj)
	}
}

func TestP37PreP37VersionsKeepIPv6Unsupported(t *testing.T) {
	versions := currentVersions()
	versions.ACL6Parser, versions.ACL6Engine = "", ""
	r, err := analyzeVersion(context.Background(), Request{Schema: RequestSchema, Before: Source{Text: p37Before}, After: Source{Text: p37After}}, versions)
	if err != nil {
		t.Fatal(err)
	}
	obj := object(t, r, DomainACL, "EDGE6")
	if obj.Status != "unsupported" || obj.ACL6 != nil {
		t.Fatalf("pre-P3-7 shape changed: %+v", obj)
	}
}

const csrFullBefore = `hostname CSR1000V-LAB
!
object-group network NET-WEB
 192.0.2.0 255.255.255.0
!
ip access-list extended EDGE4
 10 permit tcp object-group NET-WEB any eq 443
 20 deny ip any any
!
ip prefix-list PFX-EDGE seq 10 permit 198.51.100.0/24
!
ipv6 access-list S3L-PLENILUNE-ACL6
 permit tcp 2001:DB8:1::/48 any eq 443
 sequence 20 deny ipv6 any any
!
end
`

const csrFullAfter = `hostname CSR1000V-LAB
!
object-group network NET-WEB
 192.0.2.0 255.255.255.0
 192.0.2.128 255.255.255.128
!
ip access-list extended EDGE4
 10 permit tcp object-group NET-WEB any eq 443
 20 deny ip any any
!
ip prefix-list PFX-EDGE seq 10 permit 198.51.100.0/24
ip prefix-list PFX-EDGE seq 20 permit 203.0.113.0/24
!
ipv6 access-list S3L-PLENILUNE-ACL6
 permit tcp 2001:DB8:1::/48 any eq 443
 sequence 15 permit tcp 2001:DB8:2::/48 any eq 8443
 sequence 20 deny ipv6 any any
!
end
`

func TestACL6V02IOSXESequenceFullConfigAndReplay(t *testing.T) {
	r := run(t, csrFullBefore, csrFullAfter, nil)
	if r.Versions.ACL6Parser != "cisco-acl6/v0.2" || r.Versions.ACL6Engine != "acl6-exact/v0.1" {
		t.Fatalf("versions = %+v", r.Versions)
	}
	if r.Tool.Version != "1.0.1" {
		t.Fatalf("tool.version = %q, want 1.0.1", r.Tool.Version)
	}

	acl4 := object(t, r, DomainACL, "EDGE4")
	if acl4.Status != "equivalent" || acl4.ACL == nil || acl4.ACL.Verdict != "EQUIVALENT" {
		t.Fatalf("EDGE4 = %+v, want equivalent", acl4)
	}
	pfx := object(t, r, DomainPrefixList, "PFX-EDGE")
	if pfx.Status != "changed" || pfx.PrefixList == nil || pfx.PrefixList.Report.Verdict != "DIFFERENT" {
		t.Fatalf("PFX-EDGE = %+v, want changed", pfx)
	}

	acl6 := object(t, r, DomainACL, "S3L-PLENILUNE-ACL6")
	if acl6.Kind != "ipv6" || acl6.Status != "changed" || acl6.ACL6 == nil {
		t.Fatalf("S3L-PLENILUNE-ACL6 = %+v, want changed", acl6)
	}
	if acl6.ACL6.Parser != "cisco-acl6/v0.2" || acl6.ACL6.Engine != "acl6-exact/v0.1" {
		t.Fatalf("acl6 versions = %+v", acl6.ACL6)
	}
	if acl6.ACL6.Verdict != "DIFFERENT" || !acl6.ACL6.SearchComplete || len(acl6.ACL6.Witnesses) == 0 {
		t.Fatalf("acl6 payload = %+v", acl6.ACL6)
	}
	w := acl6.ACL6.Witnesses[0]
	if w.Before.Action != "deny" || w.After.Action != "permit" {
		t.Fatalf("witness = %+v, want deny -> permit", w)
	}

	out, err := Replay(context.Background(), []byte(csrFullBefore), []byte(csrFullAfter), r)
	if err != nil || out.Status != "ANALYSIS_REPLAYED" || out.SHA256 != r.SHA256 || out.ContentSHA256 != r.ContentSHA256 {
		t.Fatalf("replay: %+v %v", out, err)
	}
}

func TestACL6CrossVersionAndToolVersionReplay(t *testing.T) {
	// Receipt sealed at tool 1.0.0 with cisco-acl6/v0.1 on IOS-XE sequence
	// input: v0.1 rejected `sequence 15` as PARSE_UNSUPPORTED, and replay
	// on 1.0.1 must reproduce that exact v0.1 unsupported outcome.
	v1Versions := currentVersions()
	v1Versions.ACL6Parser = ciscoacl6.LegacyParserVersion
	v1Receipt, err := analyzeVersion(context.Background(), Request{
		Schema: RequestSchema,
		Before: Source{Text: csrFullBefore},
		After:  Source{Text: csrFullAfter},
	}, v1Versions)
	if err != nil {
		t.Fatalf("analyze v0.1: %v", err)
	}
	v1Receipt.Tool = evidence.Tool{Version: "1.0.0", Commit: "unversioned"}
	v1Receipt, err = Seal(v1Receipt)
	if err != nil {
		t.Fatalf("seal v1.0.0 receipt: %v", err)
	}
	v1Obj := object(t, v1Receipt, DomainACL, "S3L-PLENILUNE-ACL6")
	if v1Obj.Status != "unsupported" || v1Obj.ACL6 != nil || len(v1Obj.Errors) == 0 || v1Obj.Errors[0].Code != "PARSE_UNSUPPORTED" {
		t.Fatalf("v0.1 object = %+v, want unsupported/PARSE_UNSUPPORTED", v1Obj)
	}
	out, err := Replay(context.Background(), []byte(csrFullBefore), []byte(csrFullAfter), v1Receipt)
	if err != nil || out.Status != "ANALYSIS_REPLAYED" || out.SHA256 != v1Receipt.SHA256 {
		t.Fatalf("replay v0.1 unsupported receipt on 1.0.1: %+v %v", out, err)
	}

	// Receipt sealed at tool 1.0.0 with cisco-acl6/v0.1 on valid v0.1 IPv6
	// input must also replay cleanly on 1.0.1.
	v1Valid, err := analyzeVersion(context.Background(), Request{
		Schema: RequestSchema,
		Before: Source{Text: p37Before},
		After:  Source{Text: p37After},
	}, v1Versions)
	if err != nil {
		t.Fatalf("analyze v0.1 valid: %v", err)
	}
	v1Valid.Tool = evidence.Tool{Version: "1.0.0", Commit: "unversioned"}
	v1Valid, err = Seal(v1Valid)
	if err != nil {
		t.Fatalf("seal v1.0.0 valid receipt: %v", err)
	}
	if obj := object(t, v1Valid, DomainACL, "EDGE6"); obj.Status != "changed" || obj.ACL6 == nil || obj.ACL6.Parser != "cisco-acl6/v0.1" {
		t.Fatalf("v0.1 valid object = %+v", obj)
	}
	out, err = Replay(context.Background(), []byte(p37Before), []byte(p37After), v1Valid)
	if err != nil || out.Status != "ANALYSIS_REPLAYED" || out.SHA256 != v1Valid.SHA256 {
		t.Fatalf("replay v0.1 valid receipt on 1.0.1: %+v %v", out, err)
	}
}

func TestACL6ReplayRejectsInvalidOrMixedVersions(t *testing.T) {
	base := run(t, csrFullBefore, csrFullAfter, nil)
	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		edit func(*Result)
	}{
		{"parser without engine", func(r *Result) { r.Versions.ACL6Engine = "" }},
		{"engine without parser", func(r *Result) { r.Versions.ACL6Parser = "" }},
		{"unknown acl6 parser", func(r *Result) { r.Versions.ACL6Parser = "cisco-acl6/v999" }},
		{"unknown acl6 engine", func(r *Result) { r.Versions.ACL6Engine = "acl6-exact/v999" }},
		{"legacy intake with acl6", func(r *Result) {
			r.Versions.Intake = LegacyIntakeVersion
			r.Versions.ACLParser = ciscoacl.LegacyParserVersion
		}},
		{"relabel v0.2 to v0.1", func(r *Result) {
			r.Versions.ACL6Parser = ciscoacl6.LegacyParserVersion
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var r Result
			if err := json.Unmarshal(raw, &r); err != nil {
				t.Fatal(err)
			}
			tc.edit(&r)
			r, err := Seal(r)
			if err != nil {
				t.Fatal(err)
			}
			if out, err := Replay(context.Background(), []byte(csrFullBefore), []byte(csrFullAfter), r); err == nil {
				t.Fatalf("invalid version replay passed: %+v", out)
			}
		})
	}
}
