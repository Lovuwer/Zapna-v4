# V2-033 Observability Privacy Rollback And Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add bounded parser telemetry, privacy-safe operational evidence, emergency-stop/rollback drills, and V2-033 production-readiness packet support.

**Architecture:** Metrics use bounded format/state/code labels, logs and audit carry safe IDs/hashes/counts only, and rollback stops new parsing while preserving published reads and immutable evidence. Production-readiness tooling requires every prior slice report plus external pilot/staging evidence.

**Tech Stack:** Go/OpenTelemetry, Prometheus, Node repository gates, launch smoke tooling, Markdown/JSON evidence packets.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 spec defines guard behavior and verification evidence. Supplemental event, certification, retention, support-SLA, and adapter-platform programs are not dependencies; do not claim them or block disabled implementation on them.

## Files

- Create: `services/core/internal/importparser/observability.go`
- Create: `services/core/internal/importparser/observability_test.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/storefront_runtime.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Modify: `scripts/launch/smoke.ts`
- Create: `ops/runbooks/v2-033-parser-staging.md`
- Create: `docs/release/production-readiness/v2-033/rollback-drill.md`
- Create: `docs/release/production-readiness/v2-033/verification-commands.json`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `zapna-paise-discipline`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing draft PR.
- [ ] The repository's accepted metric descriptor registry is
  `services/core/internal/observability/metrics.go`, with runtime recording in
  `storefront_runtime.go`; the earlier `registry.go` paths did not exist. Extend
  those shared modules instead of creating a parallel V2-033 registry.

## Tasks

- [ ] Add failing observability-gate tests for parse starts/outcomes, duration, physical/staged/error rows, unsafe files, RLS denials, idempotency replay/conflict, emergency cancellations, sample scrubs, and handoff denials.
- [ ] Define metrics with labels limited to `format`, bounded `state`, stable `code`, and bounded `result`. Never label by tenant/store/outlet/upload/run/row/actor IDs, header/value, item name, checksum, filename, sheet name, or cursor.
- [ ] Define structured logs/audit with request ID, scoped opaque IDs where access-controlled, parser version, safe state/code, counts, durations, and digest prefixes. Exclude raw headers/values, normalized product text, object keys, signed URLs, paths, formulas, PII, secrets, and high-cardinality labels.
- [ ] Add safe alerts for sustained parser failures, unsafe-file spikes, RLS denials, checksum mismatches, worker retries, timeout/resource breaches, and any production raw-value/scrubber invariant failure. Link every alert to the runbook.
- [ ] Document enablement order: foundations/V2-029 ready, pilot fixture passes, CSV guard, internal tenant, XLSX safety fixtures then XLSX guard, safe-raw guard last if approved. All guards remain default off.
- [ ] Add a rollback drill that sets emergency stop, proves new starts fail, in-flight work cancels at checkpoints, partial rows do not hand off, staged evidence/audit remains readable, published V2-024 reads and existing orders continue, then verifies controlled recovery.
- [ ] Extend launch smoke with a V2-033 parser-rollback mode requiring closed-schema evidence outside the repository plus a detached Ed25519 signature manifest verified against a protected-environment trust root. Repository JSON, evidence-supplied keys, unknown fields, synthetic/self-attested output, PII, and mismatched digests cannot satisfy production readiness.
- [ ] Extend readiness packet/gate for source files, changed files, exact commands/exit codes, fixture checksums/oracles, RLS/idempotency/API/forbidden/observability/security reports, pilot CSV/XLSX evidence, rollback drill, all paired review verdicts, and final independent verdict.
- [ ] Require the detached signed external-evidence manifest to bind pilot CSV/XLSX, V2-029 readiness, V2-004 role provisioning, and rollback artifacts. Bind repository-generated observability, security, and forbidden-scope artifacts to exact SHA-256 values in the verification ledger.
- [ ] Require a separate detached signed final-review attestation, using an independent protected-review trust root, that binds the exact review content, packet, checkout, reviewer subject, and implementation-owner subject.
- [ ] Add readiness-negative tests for missing pilot fixture, missing V2-029 proof, missing RLS/atomicity/XLSX/contract/privacy/rollback evidence, conditional/self approval, stale checkout binding, and any forbidden scope.
- [ ] Add hostile verifier tests for locally fabricated trust flags, dummy hashes, wrong or evidence-supplied keys, unknown/free-form fields, PII, altered gate artifacts, stale digests, and unsigned or self-authored review claims.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/observability -run "Test.*V2033.*Observability" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-033 --report json
corepack pnpm repo:security -- --spec V2-033 --report json
corepack pnpm repo:production-ready:test
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
corepack pnpm production-readiness:pack -- --spec V2-033 --out docs/release/production-readiness/v2-033/reviewer-packet.md
```

## Acceptance Criteria

- [ ] Telemetry and evidence contain bounded safe metadata only.
- [ ] Emergency stop and rollback prevent new/partial handoff while preserving recovery, audit, and published commerce.
- [ ] Readiness tooling fails closed on missing external, review, security, privacy, atomicity, or rollback evidence.
- [ ] No V2-048, V2-051, V2-052 program, adapter certification, live ERP, or canonical publish scope is introduced.
