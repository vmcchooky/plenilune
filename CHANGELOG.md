# Changelog

All notable changes to Plenilune are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
release versions follow [Semantic Versioning](https://semver.org/).
Schema versions (evidence, analysis, capabilities, bundle, signature)
are versioned separately under the schema policy recorded in
`docs/plan/STATUS.md` (P0-D1) and are pinned in the capabilities
document, not by this file.

## [Unreleased]

## [1.0.1] - 2026-12-16

Patch release adding Cisco IOS-XE `sequence <N>` IPv6 ACL parser support
while keeping `v1.0.0` receipts replayable byte-for-byte.

### Added

- Versioned IPv6 ACL parser `cisco-acl6/v0.2` (`internal/ciscoacl6`):
  accepts the Cisco IOS-XE `sequence <N>` prefix (case-insensitive,
  strictly increasing positive `uint32`) before rules and `remark` lines,
  including mixed unsequenced and sequenced rules (preserving the
  `sequence_partial` warning) with fail-closed validation on malformed,
  missing, or non-increasing sequence numbers. `cisco-acl6/v0.1` stays
  frozen for replay; comparison semantics remain `acl6-exact/v0.1`.
- Native Go fuzz target `FuzzParse` for `internal/ciscoacl6`, wired into
  `scripts/fuzz.sh`.

### Changed

- Versioned IPv6 replay in `internal/analysis`: new analyses stamp
  `cisco-acl6/v0.2` + `acl6-exact/v0.1`, replay dispatches to the
  recorded `acl6_parser` version (preserving `v0.1` outcomes byte-for-byte),
  and unknown or invalidly mixed `acl6` version pairs fail closed.
- Repair enumeration replay (`internal/repair`): `ReplayEnumeration`
  restamps the validated recorded tool identity on embedded candidate
  comparisons before comparing digests, matching `analysis.Replay` and
  `repair.Replay` so `1.0.0`-sealed enumeration artifacts replay cleanly on
  `1.0.1`.
- Capabilities document (`internal/capabilities/testdata/capabilities.json`)
  updated to tool version `1.0.1` and `acl6` parser `cisco-acl6/v0.2`.

### Replay support

- This release replays artifacts sealed by tool versions `1.0.1`, `1.0.0`,
  and the pre-release development line (`0.2.0-dev`, never an official
  release). Artifacts sealed by any other tool version are rejected. See
  the supported-versions policy in `SECURITY.md`.

## [1.0.0] — 2026-12-10

First official release.

### Added

- Semantic diff and intent verification for Cisco IOS IPv4 ACLs and IPv4
  prefix-lists:
  - Named extended IPv4 ACLs (`acl-exact/v0.4`, parser `cisco-acl/v0.4`),
    including `object-group network` and `object-group service`
    (`tcp`/`udp`/`tcp-udp`) references represented as IR-level member
    unions without combinatorial textual expansion.
  - Standard IPv4 ACLs (`ip access-list standard NAME` and numbered
    `1-99`/`1300-1999`, modeled with effective exact-host-then-sequence
    ordering).
  - IPv4 `ip prefix-list` comparison (`prefix-list-exact/v0.2`, parser
    `cisco-prefix-list/v0.2`).
  - Verdicts `EQUIVALENT` / `DIFFERENT` / `INCONCLUSIVE` with
    independently re-evaluated witnesses and per-rule-pair change
    classes; budget exhaustion never upgrades to a verdict and records
    partial `INCONCLUSIVE` with the decided prefix preserved.
- IPv6 ACL comparison (`acl6-exact/v0.1`, parser `cisco-acl6/v0.1`) in
  the analysis flow using a parallel 128-bit engine with ICMPv6 ND
  implicit-tail semantics.
- Obligations (`must_permit`, `must_deny`, `must_remain`) evaluated
  independently of the global verdict, each with its own outcome and
  witness, plus the CIS obligation library shipped as
  `plenilune.obligations/v1` data in `examples/cis/` (no CIS benchmark
  text redistributed).
- Verified in-memory repair with exact collateral checking, and a
  capped deterministic repair enumeration surface (`repair-enumerate`,
  `plenilune.repair-enumeration/v1`).
- Exact single-ACL audit (`audit` / `audit-replay`, `plenilune.audit/v1`)
  for unreachable and redundant rules from cumulative effective regions,
  plus heuristic generalization/correlation relations.
- Evidence artifacts with dual digests — `content_sha256` for semantic
  identity, `sha256` for the exact sealed artifact — and replay as the
  only verification primitive (evidence schema `v2`, analysis schema `v3`).
- A capabilities gating document (`plenilune.capabilities/v1`), an
  85-code error taxonomy across 7 stages with explicit retryability,
  review bundles (`plenilune.bundle/v1`), and Ed25519 detached
  signatures binding both digests of a sealed artifact
  (`plenilune.signature/v1`).
- Verdict inbox in the local server: watches on named objects with
  `verdict_changed`, `any_different`, and `obligation_failed` triggers.
- Offline local web UI: a verdict-first quick flow, the full review
  flow, an opt-in proposal-only interrogation chat (locked to
  `muse-spark-1.3-contributor`), and stale-decision invalidation (a
  recorded human decision turns `stale` when inputs, conditions, scope,
  candidate, or repair proposals change and cannot ground acceptance
  without explicit renewal).
- MoonStorm integration contract (subprocess + versioned JSON, no
  library import), specified in `docs/integration/moonstorm.md` with
  a working sample client in `examples/moonstorm-client/`.
- Runnable before/after example pairs for `examples/standard-acl/`,
  `examples/object-groups/`, and `examples/ipv6-acl/`, pinned by tests.
- Independent Z3 SMT differential oracle workflow
  (`.github/workflows/oracle.yml`, `scripts/oracle/`) and native Go
  fuzzing entry point (`scripts/fuzz.sh`, `.github/workflows/fuzz.yml`)
  as development gates.

### Changed

- License: the project was relicensed from GPL-3.0-only to
  **Apache-2.0** on 2026-11-04 by owner decision
  (`docs/plan/DISPOSITION-2026-11-04-license.md`). Copies received
  under GPL-3.0-only keep those terms.

### Replay support

- This release replays artifacts sealed by tool version `1.0.0` and
  by the pre-release development line (`0.2.0-dev`, never an official
  release). Artifacts sealed by any other tool version are rejected.
  See the supported-versions policy in `SECURITY.md`.

### Known limitations

- Scope depth differs by domain:
  - Named extended IPv4 ACLs support `object-group network` and
    `object-group service` (`tcp`/`udp`/`tcp-udp`) in `cisco-acl/v0.4`;
    protocol object-groups, `range` network members, standard ACL
    object-groups, and IPv6 object-groups are out of scope and fail
    closed (`PARSE_GROUP_*`).
  - IPv6 ACL comparison (`acl6-exact/v0.1`) produces verdicts and
    witnesses only; change classes, obligations, repair, audit,
    object-groups, and global budget ledger accounting are not
    implemented for IPv6 in `1.0.0`.
  - IPv4 prefix-lists (`prefix-list-exact/v0.2`) do not support
    obligations, repair, audit, or partial budget reporting.
  - Route-maps and a second vendor are deferred by owner decision
    (`docs/plan/DISPOSITION-2026-11-02-p3-9-p3-10.md`).
- Qualification is `PARTIAL` (`docs/qualification-p3a.md`): live UI and
  a scoped NVDA pass (5 screens plus verdict inbox) are evidenced, while
  AI-proposed conditions were usable in 0 of 3 recorded runs,
  physical-device qualification has not been completed, and no security
  audit, penetration test, or long-running fuzzing campaign has been
  completed.
- No device connection: Plenilune reads configuration text only and
  never pushes configuration anywhere.
- Verdict-inbox and compare-cache state live in local server memory and
  reset on restart.
