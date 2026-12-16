# Security policy

Status: **active for the prepared public repository** (16 December 2026).
Plenilune is licensed under the Apache License, Version 2.0 (Apache-2.0); see [LICENSE](LICENSE) and [NOTICE](NOTICE).
The curated public snapshot is described in
[docs/public-catalog.md](docs/public-catalog.md). Remote push, deployment and
publication remain owner actions; the local workflow does not perform them.

## Supported versions

| Release | Supported |
| --- | --- |
| 1.x — the latest release (currently 1.0.1) | Yes: security fixes land on the latest 1.x release. |
| Pre-release development snapshots (tool version `0.2.0-dev`) | No: never an official release line; upgrade to a 1.x release. Older snapshots and local builds are not supported. |

Artifact replay is supported for artifacts sealed by tool versions
`1.0.1`, `1.0.0` and `0.2.0-dev` (the pre-release development line); artifacts
sealed by any other tool version are rejected. The schema versions a
build supports are the ones its capabilities document
(`plenilune.capabilities/v1`) lists — currently evidence v1–v2,
analysis v1–v3, bundle v1 and signature v1. The release procedure is
documented in [RELEASING.md](RELEASING.md).

## Reporting a vulnerability

**Security contact: chooky@quorix.io.vn** (public by owner decision). Report
privately; do not open a public issue for an unpatched vulnerability. If the
hosting platform offers private vulnerability reporting, that channel may also
be used; email is the current reporting address.

A useful report includes the affected version/commit, a minimal synthetic
reproduction, expected and actual behavior, and whether the issue crosses the
loopback boundary, the parser/engine boundary, receipt binding or key handling.
Do not include real credentials or customer data. No PGP key is published yet;
do not send secrets. Reports are handled on a best-effort basis; no response or
fix SLA is promised.

## What this software is

Plenilune is a local Go binary with an optional localhost review UI. It parses
synthetic network configuration, compares modeled behavior, can build an
in-memory repair, and exports receipts that another local session can replay.
It does **not** contact a device, apply configuration, authenticate users, or
provide a hosted multi-tenant service.

The security model is a **single-user localhost trust model**:

- The demo server binds loopback only. There is no authentication, authorization,
  TLS, audit log or tenant isolation.
- Anyone who can reach the loopback port can call the local API while the server
  runs. Do not expose the port through a proxy, tunnel, port-forward or container
  publish.
- As defense in depth inside that single-user model, every `/api/*` route sits
  behind a local-request guard: the `Host` authority must be a loopback name or
  address carrying the server's listen port, a present `Origin` must be an
  http(s) loopback origin, and `Sec-Fetch-Site: cross-site` is rejected. This
  blunts DNS-rebinding and cross-site requests from other pages in the same
  browser; it is a localhost mitigation, **not** multi-user security and not a
  substitute for authentication. The server also bounds its header, read and
  write phases with timeouts, caps request bodies per route, and runs at most
  two heavy analyses (analyze/compare/repair/replay/agent session)
  concurrently — excess requests get a typed `429 SERVER_BUSY` instead of
  queueing without bound.
- Configuration files, obligations and receipts are handled in memory for the
  current session. The UI does not persist configuration or receipts in
  `localStorage`; it stores only the locale choice.
- The interface is not a substitute for a change-control system, a device
  authorization boundary or a security review of the modeled policy.

## AI key handling

- AI is off by default. A request is sent only after an explicit UI consent
  action.
- The server reads `META_MODEL_API_KEY` from its own process environment. The
  browser never receives the key, and the key is not serialized into receipts,
  session files, reports or logs.
- `scripts/start-local.ps1` shows a local WinForms box. The key stays in that
  PowerShell process and is removed when the server exits. Its **Paste** button
  reads the clipboard only when the user clicks it; Plenilune itself does not
  read the clipboard, process memory or an environment dump.
- The provider model is fixed to `muse-spark-1.3-contributor`; model override and
  fallback are rejected before a provider request.
- When AI is enabled, the selected ACL excerpt, intent, accepted conditions and
  change list are sent to the configured provider. Do not enable AI for
  configuration you are not allowed to share with that provider.
- A failed, partial, malformed, refused or timed-out provider response is never
  turned into a completed or verified engine result.

## Evidence signing keys

Plenilune can attach a detached Ed25519 signature to a sealed evidence
(`plenilune.evidence/v2`) or analysis (`plenilune.analysis/v3`) artifact
(schema `plenilune.signature/v1`); see CONTRACTS §4 for the wire rules.
The key model is deliberately small:

- The private key belongs to the signer and never enters Plenilune's
  artifacts, envelopes, logs or outputs. Standalone, the signer is the
  local user: `plenilune sign-keygen --out FILE` writes the private key
  to a caller-named file with 0600 permissions and refuses to overwrite
  an existing key; only the fingerprint (SHA-256 of the raw public key)
  and the public key are printed. When Plenilune is integrated with
  MoonStorm, MoonStorm holds the key and signs on its side; Plenilune
  then only needs its `verify-signature` path with a public key or a
  pinned fingerprint.
- A signature binds the artifact's two digests together
  (`content_sha256` and the whole-envelope digest). Verification
  recomputes both digests from the artifact payload and never trusts
  the values printed in the envelope.
- A valid signature proves only that the holder of the private key
  signed those digests. It does not identify the signer, does not
  record an approval, does not certify that the analysis is correct,
  and carries no timestamp. Verification is therefore never a gate on
  a verdict, a seal check or a replay: an artifact with an invalid or
  absent signature replays exactly like a signed one, and the
  signature status is only reported alongside.
- There is no PKI, key distribution, revocation or key escrow. The
  fingerprint pin is the only signer-binding mechanism; whoever
  controls distribution of the fingerprint controls which signer is
  trusted. Treat a private key file like any other secret: it is not
  encrypted at rest, and losing it means losing the ability to sign as
  that key — previously made signatures still verify.

## License and third-party boundary

Plenilune's own source, including its Meta HTTP adapter and orchestration code,
is Apache-2.0. Third-party components retain their own licenses; see
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and `third_party/licenses/`.

Meta's model and API are a third-party service, not code distributed with
Plenilune. They are governed by Meta's terms, not by Plenilune's license. As
reviewed on 31 October 2026, the relevant documents were the
[Meta Model API Terms of Service](https://dev.meta.ai/legal/terms-of-service)
(page dated 9 October 2026) and the
[Meta Acceptable Use Policy](https://dev.meta.ai/legal/acceptable-use-policy).
The terms describe the API as a service and include restrictions on resale and
on using outputs to train competing models. This summary is not legal advice;
review the current terms before enabling AI. Plenilune's license does not relicense Meta's
service, model, marks or outputs, and Plenilune is not endorsed by Meta.

## Data rules

- Use synthetic configuration, packets, obligations and receipts. Do not put real
  device configuration, credentials, API keys, packet captures, customer names or
  other personal data in the repository, screenshots, issues or test fixtures.
- The sample data uses documentation address ranges and is labelled as sample.
- Export only what the review needs. Receipts and reports can still reveal
  configuration details even when they contain no key.
- Hashes in receipts check content consistency. They are not signatures and do
  not authenticate the author, approver or build. A detached signature, when
  one is present, is verified separately (see "Evidence signing keys" above)
  and likewise proves key possession only, not identity or approval.

## Known limitations and non-goals

- No device, firmware, NAT, routing-table, TCP-state or real-connectivity
  validation. A packet witness is not an equivalence proof.
- No user authentication, authorization, encryption at rest, remote audit or
  tamper-proof ledger. Detached evidence signatures exist (see "Evidence
  signing keys" above) but are key-possession attestations, not signed
  approvals, identity or authorization.
- No guarantee that the parser covers every vendor syntax; unsupported syntax is
  reported, not guessed.
- No security audit, penetration test, long-running fuzzing campaign or full
  screen-reader qualification has been completed (`scripts/fuzz.sh` runs
  10 native Go fuzz targets in CI/locally; a scoped NVDA pass covering 5
  screens and the verdict inbox is recorded in
  [docs/qualification-p3a.md](docs/qualification-p3a.md)).
- Qualification is PARTIAL ([docs/qualification-p3a.md](docs/qualification-p3a.md)):
  live UI with Meta is evidenced for engine/compare, repair, replay and
  inbox flows, while AI-proposed conditions failed in 3 of 3 recorded runs
  (0/3 usable), and physical-device qualification and model-quality
  evaluation remain open; a successful mocked provider test is not live
  evidence.
- The supported release line is the latest 1.x release (see "Supported
  versions" above and `RELEASING.md`); pre-release snapshots are not
  supported.

## Local checks before sharing

```sh
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build ./...
cd web && npm ci && npm test && npm run build
cd ..
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/secret-scan.ps1
```

The secret scan prints `file:line [pattern]` only, never a matched value. A
non-zero exit blocks sharing. It is a targeted pattern scan, not proof that a
tree is free of secrets. It skips binary/media files; screenshots and other
assets must be reviewed separately.

## Publication gate

The owner has selected Apache-2.0 (changed from GPL-3.0-only on
4 November 2026), added [LICENSE](LICENSE)/[NOTICE](NOTICE)
and assigned the security contact. Before a remote push or deployment:

1. the owner reviews the final [public catalog](docs/public-catalog.md), public
   READMEs, walkthroughs and screenshots;
2. `scripts/public-snapshot.ps1` produces the snapshot and
   `scripts/secret-scan.ps1 -Root <snapshot>` exits 0;
3. the full local checks above pass on the release snapshot;
4. no credentials, local evidence, QA output, build output or `Sơ khai/`
   research originals are included;
5. the owner approves the publication and performs the remote action.

`docs/public-manifest.sha256` records the reviewed snapshot. This policy does
not authorize a push by itself.

See [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) for the dependency and
license boundary.
