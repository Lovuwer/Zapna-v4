# V2-029 Observability Privacy Rollback Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-029 operable and recoverable with bounded telemetry, privacy-safe evidence, default-off upload policy, emergency pause, and documented rollback behavior.

**Architecture:** Upload handlers and workers emit only bounded outcome metrics and safe audit/log fields. Upload-domain guard policy controls creation/finalization and public variants; rollback stops new unsafe work while preserving safe metadata, audit, quarantine, and recovery paths.

**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, existing audit and observability packages, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec sections: Upload Guards, Thought Experiments, Verification Evidence, Definition Of Done.
- Prerequisites: Plans 02 through 07 plus self-hosted amendment Plans 10 through 13.
- Existing gate roots: `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; use independent Luna xhigh evidence/rollback review and Terra architecture/source-authority adjudication before marking this reopened plan complete.

## Owned Files And Directories

- Create: `services/core/internal/uploads/observability.go`
- Create: `services/core/internal/uploads/observability_test.go`
- Modify: `services/core/internal/uploads/handlers.go`
- Modify: `services/core/internal/jobs/upload_process.go`
- Modify: `services/core/internal/observability/metrics.go`
- Modify: `services/core/internal/observability/logging.go`
- Modify: `services/core/internal/observability/tracing.go`
- Modify: `services/core/internal/observability/observability_test.go`
- Create: `services/core/cmd/upload-access-provision/main.go`
- Create: `services/core/cmd/upload-access-provision/main_test.go`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: `scripts/launch/smoke.ts`
- Modify: `scripts/launch/smoke.test.mjs`
- Modify: `scripts/repo/production-readiness-pack.ts`
- Modify: `scripts/repo/production-readiness-gate.ts`
- Modify: `scripts/repo/production-readiness.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`
- Modify: `.github/workflows/repo-baseline.yml`
- Modify: `tools/gate-runner/src/security-gate.mjs`
- Modify: `tools/gate-runner/src/security-gate.test.mjs`
- Modify: `infra/observability/alerts/upload-service-alerts.yml`
- Modify: `infra/observability/upload-service-dashboard.grafana.json`
- Modify: `infra/v2-029-upload-evidence/core.Dockerfile`
- Modify: `infra/v2-029-upload-evidence/compose.yaml`
- Modify: `ops/runbooks/v2-029-upload-incident.md`
- Modify: `docs/release/production-readiness/v2-029/rollback-drill.md`
- Modify: `docs/release/production-readiness/v2-029/s3-provisioning.md`
- Modify: `docs/release/production-readiness/v2-029/clamd-provisioning.md`
- Modify: `docs/release/production-readiness/v2-029/capability-provisioning.md`
- Modify: `docs/release/production-readiness/v2-029/guard-provisioning.md`
- Create: `docs/release/production-readiness/v2-029/rc-stack-report.json`
- Create: `docs/release/production-readiness/v2-029/rc-stack-cleanup.json`
- Create: `docs/release/production-readiness/v2-029/provider-capabilities.json`
- Create: `docs/release/production-readiness/v2-029/kms-drill.json`
- Create: `docs/release/production-readiness/v2-029/cache-drill.json`
- Create: `docs/release/production-readiness/v2-029/offsite-target-evidence.json`
- Create: `docs/release/production-readiness/v2-029/backup-target-report.json`
- Create: `docs/release/production-readiness/v2-029/backup-create.json`
- Create: `docs/release/production-readiness/v2-029/backup-restore-report.json`
- Modify: `docs/release/production-readiness/v2-029/evidence/upload-provider-contract.fixture.json`
- Modify: `docs/release/production-readiness/v2-029/evidence/upload-scanner-outage.fixture.json`
- Modify: `docs/release/production-readiness/v2-029/evidence/upload-rollback.fixture.json`
- Create: `docs/release/production-readiness/v2-029/evidence/upload-kms-outage.fixture.json`
- Create: `docs/release/production-readiness/v2-029/evidence/upload-cache-origin.fixture.json`
- Create: `docs/release/production-readiness/v2-029/evidence/upload-backup-restore.fixture.json`
- Create: `docs/release/production-readiness/v2-029/evidence/upload-host-recovery.fixture.json`
- Create: seven canonical smoke results named `docs/release/production-readiness/v2-029/evidence/<mode>.v2-029-rc-001.json`
- Create after completion: `docs/release/production-readiness/v2-029/plan-08-verification.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing observability-gate tests for `upload_requests_total`, `upload_finalize_rejections_total`, `upload_scan_transitions_total`, `upload_processing_failures_total`, `upload_ready_checks_total`, and `upload_emergency_pause_active`.
- [ ] Also gate `upload_storage_operations_total`, `upload_scan_queue_oldest_age_seconds`, `upload_scanner_up`, `upload_scanner_signature_age_seconds`, `upload_scanner_signatures_fresh`, and `upload_worker_lease_reclaims_total`, with production recording callsites, central descriptors, dashboard panels, and alerts. Signature metrics expose age/freshness only, never raw engine/version strings.
- [ ] Require only bounded `kind`, `state`, `result`, `problem_code`, and `env` labels. Reject upload IDs, store/outlet IDs, actor IDs, filenames, checksums, variant refs, keys, URLs, and any customer data as metric labels.
- [ ] Add central scrubber and unit/gate tests that reject raw storage details, URL/policy/form fields, S3 credential/signature/token material, sheet rows, scanner/provider output, threat names, EXIF/XMP/IPTC, actor/session/request/object hashes used as identifiers, and personal data across logs, audit, traces, events, fixtures, and evidence. Allowlist lowercase content SHA-256 only in persisted safe metadata, versioned readiness DTOs, and explicitly synthetic verification-evidence fields required by the spec; never allow it as a metric label, log field, trace attribute, or arbitrary evidence value.
- [ ] Emit safe counters and traces for create, finalize, scan, processing, readiness, cancellation, and quarantine outcomes with request/trace correlation handled by existing V2-004 helpers.
- [ ] Document emergency pause: block new creation and finalization, keep safe metadata/readiness recovery/audit visible, retain ready uploads for recovery, and leave already-published catalog, checkout, and orders under their owning specs.
- [ ] Document scanner outage and stale-signature handling: leave work non-ready, alert on bounded failure/freshness state, investigate provider/object-store/signature-update configuration without exposing file contents or raw version replies, and resume only after fresh `zVERSION` evidence plus idempotent worker retry.
- [ ] Document rollback: set upload-domain create/finalize/public-variant policy to safe values, preserve rows/audit/idempotency/quarantine state, validate no new consumer readiness, then restore only after fresh scanner and route evidence.
- [ ] Document and evidence production-shaped self-hosted S3 provisioning: private/versioned SeaweedFS bucket, denied anonymous access, prefix-limited service identities, explicit private HTTPS endpoint/addressing style, OpenBao-backed SSE-KMS policy, CORS limited to the approved operator origin/method/headers, authenticated Nginx variant origin, lifecycle/orphan cleanup, deployment-owned Compose file secrets outside the checkout, monitoring, and credential rotation. Separately evidence application storage-reference keyring delivery/rotation and Plan 13's offline restore re-seal; neither object-store nor application key material may enter config files, logs, or artifacts.
- [ ] Document and evidence private clamd deployment: pinned image digest, UTC container/host clock, network isolation, effective `StreamMaxLength >= 15_728_640`, `MaxScanSize 160M`, `MaxFileSize 40M`, `MaxRecursion 8`, `MaxFiles 5000`, `AlertExceedsMax yes`, CPU request/limit `500m/2`, memory request/limit `2Gi/4Gi`, health checks, bounded `zVERSION` parsing, engine/signature version, named signature-update owner, update schedule, 24-hour maximum-age SLO, timestamp-only cache with network expiry at `min(observed_at + 5 minutes, signature_timestamp + 24 hours)`, 5-minute future-skew tolerance, fresh/stale/malformed/excessively-future tests, crossing the 24-hour boundary with cache time remaining, deployment-clock jumps, EICAR test, outage behavior, and license/security approval. Capture sanitized effective `clamconf` lines plus deployment resource settings and compare them mechanically to the expected contract; missing, lower, disabled, or unparseable values block readiness. Never record a raw version reply, threat name, object payload, or unrelated clamd configuration.
- [ ] Document scoped capability and guard provisioning using real deployment identities supplied through secure channels. Evidence must cover owner/operator finalize-request versus server-finalizer authority, support/security exact-case-object metadata access, controlled activation of canonical action `v2_029_upload_support_case_bind` from disabled/shadow to enabled/enforce without V2-048, security/admin `upload.quarantine_resolve` break-glass, worker, V2-033, V2-025/V2-024 least privilege, and all five tenant/store/outlet guard rows without including secrets or personal identifiers.
- [ ] Add a non-HTTP Go provisioning CLI whose exact step-up operation identity is `CLI upload-access-provision bind`, plus a separate revoke subcommand that cannot consume a bind approval. Bind accepts case ID, upload ID, and bind-request ID only through an approved secure operator channel, invokes Plan 02's bind query under the narrow platform action, and uses the authenticated operator actor rather than caller-supplied binder or scope. In one database transaction it derives tenant/store/outlet from the upload, recomputes the exact V2-026 resource target hash for registered action `v2_029_upload_support_case_bind`, re-verifies the authoritative active case-bound capability and approved/executed case, calls the transaction-aware `ConsumeApprovedTwoPersonApproval` primitive to CAS the matching approved/unexpired request to `executed` while preserving the existing V2-026 two-person execution audit (`auth.two_person.approved`, bounded result `executed`), and writes the unique durable binding plus distinct bounded domain audit `upload.support_case_bind_authorized`. The registry metadata remains the allowlisted `auth.step_up.consumed`; the binding flow does not invent or duplicate that event. Any binding or domain-audit failure rolls the approval and both transactional audits back. It prints only success/failure plus opaque correlation ID. Add unknown/disabled action, dry-run (which never consumes), exact committed retry, double/concurrent consume, duplicate, revoke, revoke-then-old-request rebind denial, wrong/empty/tenant-only target, target-hash/request mismatch, unapproved/denied/rolled-back/expired/revoked case, inactive capability, actor mismatch, caller-scope injection, domain-audit-failure rollback, and secret/PII-output tests; it cannot grant metadata capability, create a support case, mutate approval status outside the V2-026 primitive, or expose an HTTP route.
- [ ] Produce synthetic evidence fixtures for bad checksum, oversized type, unsupported type, scan pending, quarantine, wrong scope, metadata stripping, and no-storage-leak checks.
- [ ] Add evidence-schema tests proving a synthetic sample filename/content SHA-256/final state is accepted only in the required bounded verification record, while malformed, real-looking, misplaced, or high-cardinality hashes are rejected.
- [ ] Add `upload-provider-contract`, `upload-kms-outage`, `upload-cache-origin`, `upload-backup-restore`, `upload-host-recovery`, `upload-scanner-outage`, and `upload-rollback` smoke modes. Sanitized production-shaped Docker artifacts must prove the existing hostile upload/scanner/worker contract plus SeaweedFS versioning/lifecycle/least privilege, OpenBao SSE-KMS/seal/rotation behavior, Nginx authenticated cache behavior, independent-target backup, clean-room restore/re-seal, and rollback.
- [ ] Reuse the existing Postgres/ClamAV/core harness while replacing active MinIO services with the pinned SeaweedFS/OpenBao/Nginx stack from Plans 11/12. Synthetic overrides remain test evidence; only the base production-shaped Compose contract plus clean-room drill may close this slice.
- [ ] Extend security and evidence registries for `--spec V2-029`; reject secret-bearing or stale artifacts.
- [ ] Split production readiness into `--phase pre-review` (all technical/evidence gates, no verdict required) and `--phase final --mode evaluate|validate`. Evaluation requires the frozen-scope independent verdict and emits a bound artifact before the result/status commit; validation accepts only the allowlisted evaluation/evidence/plan-status delta, rechecks `T0`, `B0`, `S0`, packet, ledger, pre-review output, verdict, and every pre-review input, and emits an immutable external PR/CI artifact. The verdict JSON schema must contain the exact `target_sha`, `base_sha`, `reviewed_implementation_sha`, packet SHA-256, ledger SHA-256, and pre-review-output SHA-256. Fixture tests must prove the phases and modes cannot bypass one another, approve a valid two-pass sequence, and reject stale artifacts, changed verdicts, implementation/target/base drift, non-allowlisted files, or inconsistent production-ready status.
- [ ] Add one atomic `production-readiness:pack --target-sha <T0> --base-sha <B0> --reviewed-sha <S0> --out <packet> --ledger-out <ledger>` workflow. Freeze `T0` from fetched `origin/main`, require `T0` to be an ancestor of `S0`, derive `B0=merge-base(T0,S0)`, and require `B0=T0`; the packer rejects a divergent head rather than reviewing an untested prospective merge. Plan 09 must first incorporate a newer target through the normal branch workflow and rerun affected plus full pre-review verification before choosing a new S0. Reject target/base drift, missing/non-HEAD/uncommitted `S0`, or pre-existing dirty state. Read tracked inputs from the exact Git trees and create a complete deterministic `T0..S0` manifest: every add/modify/delete/rename record includes change status, old/new path where applicable, mode, Git blob OID, and SHA-256 content identity for each extant side, plus hashes for the governing spec, all plans, and evidence inputs. Verify the manifest independently against Git so an omitted path, rename/delete, wrong base, divergent/force-pushed lineage, or stale packet fails. Write `T0`, `B0=T0`, and `S0` into both artifacts, write the completed ledger's SHA-256 into the packet, and publish neither on partial failure; permit exactly those two generated outputs as the post-freeze working-tree delta. Fixture tests cover clean S0 containing T0 with a nonempty manifest, omitted files, `B0!=T0`, non-ancestor/divergent target, PR-target drift, force-push/lineage changes, rename/delete, stale packet, dirty output allowlist, partial-write cleanup, and unchanged pair commit in S1.
- [ ] Plan 08 tests the readiness phases and two-pass final flow with synthetic fixtures only. It must not run the real V2-029 packet or candidate pre-review gate against its own unfinished evidence/status. Plan 09 alone runs the real packet and pre-review after Plans 01–08, including this slice's evidence/status commit, are frozen.
- [ ] Wire final validation to the existing PR workflow after a committed evaluation artifact exists. The required check must fetch the configured PR target, require its tip to remain `T0`, re-prove `T0` is an ancestor of `S0` and `B0=T0`, verify the `T0 -> S0 -> S1 -> S2` lineage and complete `T0..S0` manifest, bind the exact head SHA and packet/ledger/pre-review/verdict/evaluation hashes, upload the structured validation JSON as `v2-029-final-gate-validation-<head-sha>`, and retain command/exit metadata outside the reviewed tree. It must validate the `S2` result commit with production readiness still unchecked; for an approving status-only `S3`, it must download/verify the immutable exact-S2 artifact and reject any delta beyond the production-ready checkbox plus its artifact pointer. Missing, stale, cancelled, target/base-drifted, or nonzero validation keeps the PR draft and cannot be substituted with an unretained local temp file.
- [ ] Add alerts for scanner down, signature age warning at 12 hours, signature stale/fail-closed at 24 hours, `scanner_limit_exceeded`/partial-scan result, clamd configuration drift below the pinned contract, container resource pressure/OOM, oldest queue age, storage error rate, processing failures, quarantine detection/spike, emergency pause, and lease reclaims. Every alert links the V2-029 incident runbook and uses bounded labels only.

## Slice Completion Record

**Execution status (2026-07-13):** Reopened by the approved provider-neutral self-hosted amendment. The prior local implementation/review evidence remains historical, but fresh Plan 08 completion requires Plans 10 through 13 and the production-shaped Docker release-candidate evidence.

- [ ] Record every fresh command, exit code, summary, artifact, staging environment identifier, and scrub result in `docs/release/production-readiness/v2-029/plan-08-verification.md`.
- [ ] Obtain independent GPT-5.6 Luna `xhigh` reviews for security/privacy evidence and operational rollback. Fix valid blocking or material findings and rerun verification/review.
- [ ] Missing deployment-owned Compose secret files, independent backup target, OpenBao/SeaweedFS/ClamAV/Nginx health, deployment identities, or any required release-candidate command leaves this slice blocked and unchecked; record the exact dependency and never invent evidence.
- [ ] Only after all required evidence exists, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/observability-gate.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/launch/smoke.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/production-readiness.test.mjs }
Invoke-CheckedNative { node --test --test-name-pattern "V2-029" tools/gate-runner/src/security-gate.test.mjs }
Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/observability ./cmd/core ./cmd/upload-access-provision -run "Test.*Upload|Test.*Observability|Test.*Scrub|Test.*Metric|Test.*Trace|Test.*Provision" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm repo:observability -- --spec V2-029 --report json }
Invoke-CheckedNative { corepack pnpm repo:security -- --spec V2-029 --report json }
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --allow-unresolved-deployment-secret-paths --report json }
$plan08SecretsRoot = Join-Path $env:TEMP "v2-029-plan-08-secrets-$([guid]::NewGuid().ToString())"
if (Test-Path -LiteralPath $plan08SecretsRoot) { throw 'fresh Plan 08 secrets root already exists' }
New-Item -ItemType Directory -Path $plan08SecretsRoot | Out-Null
try {
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-up --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $plan08SecretsRoot --report-file docs/release/production-readiness/v2-029/rc-stack-report.json }
  Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.test.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs ./cmd/core -count=1 }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-provider --compose infra/v2-029-upload-evidence/compose.yaml --report-file docs/release/production-readiness/v2-029/provider-capabilities.json }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-kms --warm-and-cold --compose infra/v2-029-upload-evidence/compose.yaml --report-file docs/release/production-readiness/v2-029/kms-drill.json }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-cache --require-hit-authorization --compose infra/v2-029-upload-evidence/compose.yaml --report-file docs/release/production-readiness/v2-029/cache-drill.json }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-backup.ts verify-target --require-offsite-evidence docs/release/production-readiness/v2-029/offsite-target-evidence.json --report docs/release/production-readiness/v2-029/backup-target-report.json }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-backup.ts create --report docs/release/production-readiness/v2-029/backup-create.json }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-backup.ts drill --clean-room --snapshot-report docs/release/production-readiness/v2-029/backup-create.json --report docs/release/production-readiness/v2-029/backup-restore-report.json }
  foreach ($mode in @('upload-provider-contract','upload-scanner-outage','upload-rollback','upload-kms-outage','upload-cache-origin','upload-backup-restore','upload-host-recovery')) {
    $requestID = 'req_v2_029_' + ($mode -replace '-', '_') + '_001'
    $expectedFixture = "docs/release/production-readiness/v2-029/evidence/$mode.fixture.json"
    $canonicalResult = "docs/release/production-readiness/v2-029/evidence/$mode.v2-029-rc-001.json"
    Invoke-CheckedNative { node --experimental-strip-types scripts/launch/smoke.ts --spec V2-029 --window v2-029-rc-001 --env staging --mode $mode --actor-role role:sre_oncall --request-id $requestID --expected-fixture $expectedFixture --report-file $canonicalResult --report json }
  }
} finally {
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-down --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $plan08SecretsRoot --remove-secrets --report-file docs/release/production-readiness/v2-029/rc-stack-cleanup.json }
}
if (Test-Path -LiteralPath $plan08SecretsRoot) { throw 'Plan 08 synthetic secrets were not removed' }
Invoke-CheckedNative { corepack pnpm repo:security -- --spec V2-029 --report json }
```

## Acceptance Criteria

- [ ] V2-029 telemetry is diagnosable without high-cardinality labels or private upload content.
- [ ] Emergency pause and rollback block new unsafe actions without erasing recovery evidence.
- [ ] Scanner/provider failure is fail closed and observable.
- [ ] Runbook and evidence describe exact recovery and rollback steps for the declared upload scope.
- [ ] Production-shaped Docker proof covers private S3 policy/version/lifecycle/SSE-KMS controls, authenticated cache origin, independent backup/restore, clamd health/scan/outage/effective limits, scoped grants/guards, worker recovery, rollback, and artifact scrubbing.
- [ ] Production-shaped Docker release-candidate proof also covers authenticated application AEAD domain/algorithm/version/key-ID/context binding, duplicate-key-material rejection, verified inventory/rotation behavior, and ClamAV signature freshness/cache-boundary fail-closed behavior without exposing key material or raw scanner replies.
- [ ] Production-shaped Docker release-candidate proof covers canonical action metadata/controlled enabled-enforce activation, one approved request consumed exactly once with bind/audit, exact support-case read/revoke with the canonical header, committed retry, and old-request rebind denial; wrong/expired/unapproved/spoofed cases stay hidden and no support case or capability is fabricated by V2-029.
