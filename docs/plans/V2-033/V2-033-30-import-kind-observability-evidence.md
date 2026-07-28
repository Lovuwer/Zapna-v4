# V2-033 Import Kind Observability And Evidence Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-033 operations, fixtures, rollback evidence, and release ledgers distinguish stock-sheet and fresh-produce parser runs without leaking private data or converting external evidence gaps into false repository failures.

**Architecture:** Existing parser metrics gain one bounded `import_kind` label only where a validated run kind is already available. Existing fixture manifests and readiness tooling bind kind to parser/checksum/count/hash evidence, while protected pilot/staging inputs remain detached-signed external evidence; repository checks can approve the bounded implementation even when those external artifacts correctly keep production readiness blocked.

**Tech Stack:** Go/OpenTelemetry-Prometheus bridge, existing observability gate, Node repository readiness tools, launch smoke validator, Markdown/JSON evidence ledgers.

---

> **Source authority:** Plans 26 and 28 provide the review-clean runtime and contract. V2-029 remains upload-kind authority; V2-033 telemetry and evidence observe the immutable value but never infer, mutate, or configure it.

## Foundation Usage Evidence And Dependencies

- Metrics/alerts/runbooks and release evidence: extend existing V2-001/V2-004 repository tooling.
- Parser runtime facts: exact Plan 26 head.
- OpenAPI/client artifact facts: exact Plan 28 head.
- Required reviewed ancestor: Plan 29 `APPROVE_SLICE_SCOPE`.
- Forbidden: tenant/store/outlet/upload/run/row/actor labels, filenames, headers, cell values, object references, signed URLs, checksums as labels, self-attested pilot trust, V2-048, or another readiness/evidence platform.
- New foundation introduced: No.

## Files

- Modify: `services/core/internal/importparser/observability.go`
- Modify: `services/core/internal/importparser/observability_test.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/storefront_runtime.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Modify: `infra/observability/import-parser-dashboard.grafana.json`
- Modify: `infra/observability/alerts/import-parser-alerts.yml`
- Read/verify: `services/core/internal/importparser/testdata/csv/manifest.json`
- Read/verify: `services/core/internal/importparser/testdata/xlsx/manifest.json`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`
- Modify: `scripts/repo/production-readiness-evidence.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/launch/smoke.test.mjs`
- Modify: `ops/runbooks/v2-033-parser-staging.md`
- Modify: `docs/release/production-readiness/v2-033/rollback-drill.md`
- Create: `docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json`
- Modify: `docs/release/production-readiness/v2-033/verification-commands.json`
- Modify/generated: `docs/release/production-readiness/v2-033/reviewer-packet.md`

Plan 22 owns parser behavior and its source fixtures. This plan consumes the
review-clean manifests without editing them and adds exact kind/digest/count
bindings only to the release ledger. Any missing or incorrect fixture oracle
returns to the Plan 22 review loop.

## Mandatory Skills And Execution Order

- [ ] Use Ponytail `full`, `executing-plans`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, and `verification-before-completion`.
- [ ] Start only after Plan 29 approves. Serialize fixture-ledger generation and all readiness/smoke writes.
- [ ] Run Go/Node tests, observability/security/readiness gates, and smoke validation only through `zapna-cloud-worker`.

## Tasks

### Task 1: Add One Bounded Operational Dimension

- [ ] Add `ImportKind` to the internal `parserTelemetry` value and pass it only after Plan 26 has validated the immutable run kind.
- [ ] Change exactly these descriptors: `import_parser_runs_total` labels become `import_kind,format,state,code,result`; `import_parser_duration_seconds_bucket` becomes `import_kind,format,result`; `import_parser_rows_total` becomes `import_kind,result`.
- [ ] Keep security, idempotency, emergency, scrub, and handoff-denial descriptors unchanged when they can fire before a valid kind is known. Do not add an `unknown` kind or copy identifiers into labels.
- [ ] Restrict runtime and gate allowlists to exactly `stock_sheet | fresh_produce_sheet`. Invalid/missing kinds fail the metric write safely and produce no high-cardinality fallback.
- [ ] Add tests proving both kinds record separately, invalid values are rejected, logs/traces use only bounded kind plus existing safe hashes/counts, and no private field enters metrics, logs, audit, dashboards, or alerts.
- [ ] Update existing dashboards and alerts to aggregate or filter the new label without hiding either kind or duplicating alert policy.

### Task 2: Bind Repository Fixture Evidence To Kind

- [ ] Require every CSV/XLSX fixture manifest entry to declare the exact closed kind and retain its existing file checksum, parser version, source format, row counts, safe error counts, and oracle hashes.
- [ ] Create the deterministic fixture ledger from the committed manifests for four review cases: stock CSV, stock XLSX, fresh-produce CSV, and fresh-produce XLSX. Each entry binds kind, relative fixture path, SHA-256, parser identity, physical/staged/error counts, and expected safe codes.
- [ ] Reject missing, duplicate, unknown-kind, wrong-format, stale-checksum, count/hash mismatch, untracked fixture, absolute path, raw cell value, PII, object key, signed URL, or free-form error content.
- [ ] Keep synthetic repository fixtures separate from pilot evidence. The ledger proves deterministic repository compatibility only and cannot claim production pilot execution.

### Task 3: Extend Protected Evidence And Rollback Contracts

- [ ] Extend the existing detached signed external-evidence schema so pilot parse and rollback entries bind `import_kind`, exact artifact path/digest, reviewed checkout, protected execution subject, and staging environment.
- [ ] Require representative protected evidence for both stock and fresh-produce enablement before `APPROVE_PRODUCTION_READY`. Evidence-supplied keys, repository-authored trust flags, unknown fields, dummy hashes, synthetic/self-attested output, or one kind relabeled as the other must fail.
- [ ] Extend rollback smoke assertions so emergency stop blocks new starts and in-flight handoff for both kinds, existing immutable staged evidence remains readable under its original kind, and current V2-024 published catalog/stock/order reads remain authoritative.
- [ ] Document and test code/config rollback: enable emergency stop, drain
  workers/traffic, and deploy a v1-compatible application revision while
  retaining the additive database schema. `Down` is never a rollback step and
  must always fail with `v2_033_import_kind_expand_only` without changing any
  schema/data object.
- [ ] Update the parser runbook with kind-specific enable, observe, pause, retry, and recovery checks while retaining the existing V2-033 guards and one recovery procedure.

### Task 4: Update Readiness Packet And Ledger Rules

- [ ] Add Plans 22-31, the fixture ledger, kind-aware observability reports, API compatibility reports, and exact source/artifact SHA-256 bindings to the existing V2-033 packet.
- [ ] In `production-readiness-gate.ts`, append the Plan 23, 25, 27, 29, and
  31 review paths to `V2_033_REQUIRED_SLICE_REVIEWS`; add Plans 25 and 27 to
  `RLS-ATOMICITY`, Plan 23 to `XLSX-SAFETY`, Plan 29 to `API-CONTRACTS`, and
  Plan 31 to `PRIVACY`.
- [ ] Add a V2-033-only `current-spec-compatibility` classification mode to the
  existing readiness gate/pack command. It reads Plan 32 from
  `reviews/32-import-kind-final/review.md` and its verdict JSON, validates the
  exact Plans 22-31 review registry and Plan 32 reviewer/implementation-owner
  separation, and leaves the historical default Plan 21 production mode
  unchanged.
- [ ] In compatibility mode, require the exact focused commands from Plan 32
  and distinguish slice verdict from full production verdict. The only allowed
  production-only blocker codes are `V2-033-PILOT-CSV`,
  `V2-033-PILOT-XLSX`, `V2-033-V2-029-PRODUCTION-READINESS`,
  `V2-033-V2-004-ROLE-PROVISIONING`, `V2-033-ROLLBACK`, and the detached
  Plan-32 final-attestation condition when its record says
  `BLOCK_NOT_PRODUCTION_READY` solely because of those codes. Every other gate,
  review, command, digest, privacy, RLS, API, or evidence code blocks slice
  scope.
- [ ] Make readiness tests fail on missing/altered kind bindings, only-one-kind evidence, mismatched runtime/OpenAPI/client enum, unreviewed repairs, conditional/self approval, stale checkout, and any unresolved P0-P2.
- [ ] Add hostile tests for stale Plan 21 used in compatibility mode, absent
  Plan 32, each missing Plan 23/25/27/29/31 review, wrong review-group
  membership, self-review, an external blocker relabeled as repository-owned,
  and every non-allowlisted failure code. Prove default historical production
  mode remains unchanged.
- [ ] Preserve blocker classification. Missing protected pilot fixtures, V2-029 live certification, V2-004 protected role proof, staging rollback, or detached final-review attestation is `external_evidence`/`future_full_spec_gate`: it blocks production readiness but not a review-clean repository compatibility slice.
- [ ] Require the packet to report both verdicts independently. Never translate `APPROVE_SLICE_SCOPE` into production approval.

## Focused Cloud Verification

Run only these commands through `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand` against the exact source snapshot:

```powershell
Push-Location services/core
go test ./internal/importparser ./internal/observability -run "Test.*V2033.*(ImportKind|Observability|Fixture|Telemetry)|Test.*ImportParser.*Kind" -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
node --experimental-strip-types --test --test-name-pattern "V2-033|import_kind" scripts/repo/observability-gate.test.mjs scripts/repo/production-readiness-evidence.test.mjs scripts/repo/production-readiness.test.mjs scripts/launch/smoke.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:observability -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:production-ready:test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm production-readiness:pack -- --spec V2-033 --scope current-spec-compatibility --out docs/release/production-readiness/v2-033/reviewer-packet.md
exit $LASTEXITCODE
```

Expected: every command exits `0`; metric labels are bounded; all four repository fixture cases are digest-bound; hostile evidence mutations fail; the packet truthfully distinguishes repository slice completion from unavailable protected pilot/staging proof.

Run local `git diff --check`, inspect all JSON/Markdown for private data, and record exact commands, exits, summaries, source SHA, fixture/artifact digests, and cloud paths.

## External Blockers To Record, Not Fabricate

- Protected representative pilot stock/fresh fixture executions and detached signatures.
- Remaining V2-029 live Plan 08 evidence and Plan 09 production certification, if not already completed at execution time.
- Protected V2-004 production role-provisioning catalog evidence.
- Trusted staging rollback and recovery execution for both kinds.
- Detached independent final-review attestation and human production enablement decision.

These blockers require `BLOCK_NOT_PRODUCTION_READY` but do not prevent Plan 31 from approving and merging the bounded repository slice when all repository-owned work is complete.

## Acceptance Criteria

- [ ] Operational metrics distinguish exactly two kinds without adding private or high-cardinality labels.
- [ ] Repository fixtures and release ledgers bind kind to exact deterministic evidence for CSV and XLSX.
- [ ] Protected pilot/staging evidence remains external, signed, checkout-bound, and impossible to replace with repository self-attestation.
- [ ] Rollback and readiness logic cover both kinds while V2-024 remains publish/checkout authority.
- [ ] Repository compatibility can receive `APPROVE_SLICE_SCOPE` while genuine external evidence keeps production readiness blocked.
