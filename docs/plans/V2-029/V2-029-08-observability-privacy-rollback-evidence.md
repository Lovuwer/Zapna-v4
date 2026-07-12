# V2-029 Observability Privacy Rollback Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-029 operable and recoverable with bounded telemetry, privacy-safe evidence, default-off upload policy, emergency pause, and documented rollback behavior.

**Architecture:** Upload handlers and workers emit only bounded outcome metrics and safe audit/log fields. Upload-domain guard policy controls creation/finalization and public variants; rollback stops new unsafe work while preserving safe metadata, audit, quarantine, and recovery paths.

**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, existing audit and observability packages, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec sections: Upload Guards, Thought Experiments, Verification Evidence, Definition Of Done.
- Prerequisites: Plans 02 through 07.
- Existing gate roots: `scripts/repo/observability-gate.ts`, `scripts/repo/production-readiness-pack.ts`, `scripts/repo/production-readiness-gate.ts`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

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
- Create: `infra/observability/alerts/upload-service-alerts.yml`
- Create: `infra/observability/upload-service-dashboard.grafana.json`
- Modify: `infra/v2-029-upload-evidence/core.Dockerfile`
- Modify: `infra/v2-029-upload-evidence/compose.yaml`
- Create: `ops/runbooks/v2-029-upload-incident.md`
- Create: `docs/release/production-readiness/v2-029/rollback-drill.md`
- Create: `docs/release/production-readiness/v2-029/s3-provisioning.md`
- Create: `docs/release/production-readiness/v2-029/clamd-provisioning.md`
- Create: `docs/release/production-readiness/v2-029/capability-provisioning.md`
- Create: `docs/release/production-readiness/v2-029/guard-provisioning.md`
- Create after completion: `docs/release/production-readiness/v2-029/plan-08-verification.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing observability-gate tests for `upload_requests_total`, `upload_finalize_rejections_total`, `upload_scan_transitions_total`, `upload_processing_failures_total`, `upload_ready_checks_total`, and `upload_emergency_pause_active`.
- [ ] Also gate `upload_storage_operations_total`, `upload_scan_queue_oldest_age_seconds`, `upload_scanner_up`, `upload_scanner_signature_age_seconds`, `upload_scanner_signatures_fresh`, and `upload_worker_lease_reclaims_total`, with production recording callsites, central descriptors, dashboard panels, and alerts. Signature metrics expose age/freshness only, never raw engine/version strings.
- [ ] Require only bounded `kind`, `state`, `result`, `problem_code`, and `env` labels. Reject upload IDs, store/outlet IDs, actor IDs, filenames, checksums, variant refs, keys, URLs, and any customer data as metric labels.
- [ ] Add central scrubber and unit/gate tests that reject raw storage details, URL/policy/form fields, AWS credential/signature/token material, sheet rows, scanner/provider output, threat names, EXIF/XMP/IPTC, actor/session/request/object hashes used as identifiers, and personal data across logs, audit, traces, events, fixtures, and evidence. Allowlist lowercase content SHA-256 only in persisted safe metadata, versioned readiness DTOs, and explicitly synthetic verification-evidence fields required by the spec; never allow it as a metric label, log field, trace attribute, or arbitrary evidence value.
- [ ] Emit safe counters and traces for create, finalize, scan, processing, readiness, cancellation, and quarantine outcomes with request/trace correlation handled by existing V2-004 helpers.
- [ ] Document emergency pause: block new creation and finalization, keep safe metadata/readiness recovery/audit visible, retain ready uploads for recovery, and leave already-published catalog, checkout, and orders under their owning specs.
- [ ] Document scanner outage and stale-signature handling: leave work non-ready, alert on bounded failure/freshness state, investigate provider/object-store/signature-update configuration without exposing file contents or raw version replies, and resume only after fresh `zVERSION` evidence plus idempotent worker retry.
- [ ] Document rollback: set upload-domain create/finalize/public-variant policy to safe values, preserve rows/audit/idempotency/quarantine state, validate no new consumer readiness, then restore only after fresh scanner and route evidence.
- [ ] Document and evidence production S3 provisioning: private/versioned bucket, Block Public Access, bucket-owner-enforced ownership, SSE-KMS/key policy, workload IAM least privilege, CORS limited to approved operator origin/method/headers, CloudFront OAC for processed variants, lifecycle/orphan cleanup, and no static credentials/custom endpoints. Separately evidence secret-manager delivery and rotation of the application storage-reference keyring: one primary key ID, retained decrypt-only keys, duplicate-ID/material rejection, safe aggregate counts attributed only after each live envelope authenticates against exact persisted context, removal blocked until natural deletion/retention reaches zero, fail-closed corrupt/unknown-envelope behavior, rollback, and proof that no key material enters config files, logs, or artifacts. V2-029 does not claim early retirement or introduce an online rewrap mutation; an operational requirement for earlier retirement is an explicit production-readiness blocker for a future accepted scope.
- [ ] Document and evidence private clamd deployment: pinned image digest, UTC container/host clock, network isolation, effective `StreamMaxLength >= 15_728_640`, `MaxScanSize 160M`, `MaxFileSize 40M`, `MaxRecursion 8`, `MaxFiles 5000`, `AlertExceedsMax yes`, CPU request/limit `500m/2`, memory request/limit `2Gi/4Gi`, health checks, bounded `zVERSION` parsing, engine/signature version, named signature-update owner, update schedule, 24-hour maximum-age SLO, timestamp-only cache with network expiry at `min(observed_at + 5 minutes, signature_timestamp + 24 hours)`, 5-minute future-skew tolerance, fresh/stale/malformed/excessively-future tests, crossing the 24-hour boundary with cache time remaining, deployment-clock jumps, EICAR test, outage behavior, and license/security approval. Capture sanitized effective `clamconf` lines plus deployment resource settings and compare them mechanically to the expected contract; missing, lower, disabled, or unparseable values block readiness. Never record a raw version reply, threat name, object payload, or unrelated clamd configuration.
- [ ] Document scoped capability and guard provisioning using real deployment identities supplied through secure channels. Evidence must cover owner/operator finalize-request versus server-finalizer authority, support/security exact-case-object metadata access, controlled activation of canonical action `v2_029_upload_support_case_bind` from disabled/shadow to enabled/enforce without V2-048, security/admin `upload.quarantine_resolve` break-glass, worker, V2-033, V2-025/V2-024 least privilege, and all five tenant/store/outlet guard rows without including secrets or personal identifiers.
- [ ] Add a non-HTTP Go provisioning CLI whose exact step-up operation identity is `CLI upload-access-provision bind`, plus a separate revoke subcommand that cannot consume a bind approval. Bind accepts case ID, upload ID, and bind-request ID only through an approved secure operator channel, invokes Plan 02's bind query under the narrow platform action, and uses the authenticated operator actor rather than caller-supplied binder or scope. In one database transaction it derives tenant/store/outlet from the upload, recomputes the exact V2-026 resource target hash for registered action `v2_029_upload_support_case_bind`, re-verifies the authoritative active case-bound capability and approved/executed case, calls the transaction-aware `ConsumeApprovedTwoPersonApproval` primitive to CAS the matching approved/unexpired request to `executed` while preserving the existing V2-026 two-person execution audit (`auth.two_person.approved`, bounded result `executed`), and writes the unique durable binding plus distinct bounded domain audit `upload.support_case_bind_authorized`. The registry metadata remains the allowlisted `auth.step_up.consumed`; the binding flow does not invent or duplicate that event. Any binding or domain-audit failure rolls the approval and both transactional audits back. It prints only success/failure plus opaque correlation ID. Add unknown/disabled action, dry-run (which never consumes), exact committed retry, double/concurrent consume, duplicate, revoke, revoke-then-old-request rebind denial, wrong/empty/tenant-only target, target-hash/request mismatch, unapproved/denied/rolled-back/expired/revoked case, inactive capability, actor mismatch, caller-scope injection, domain-audit-failure rollback, and secret/PII-output tests; it cannot grant metadata capability, create a support case, mutate approval status outside the V2-026 primitive, or expose an HTTP route.
- [ ] Produce synthetic evidence fixtures for bad checksum, oversized type, unsupported type, scan pending, quarantine, wrong scope, metadata stripping, and no-storage-leak checks.
- [ ] Add evidence-schema tests proving a synthetic sample filename/content SHA-256/final state is accepted only in the required bounded verification record, while malformed, real-looking, misplaced, or high-cardinality hashes are rejected.
- [ ] Add `upload-provider-contract`, `upload-scanner-outage`, and `upload-rollback` V2-029 smoke modes to the existing launch CLI. Real sanitized staging artifacts must prove a valid presigned POST/finalize; rejection of wrong type/size/checksum/policy fields and adversarial full-container MIME inputs (prefix/suffix/trailing data, conflicting lengths/signatures, malformed terminal markers/chunks, pre-scan ZIP entry/aggregate/ratio, inspected-XML decompression/token/depth/attribute/value overflow or directives/entities, and duplicate/injected/alternate workbook parts); version pinning; authenticated AEAD domain/algorithm/version/key-ID/context plus primary/decrypt-only rotation and inventory behavior without key disclosure; ClamAV PING/VERSION/clean/EICAR/outage/stale-signature/cache-boundary behavior; effective clamd archive/resource contract; and real limit-crossing responses that remain failed-validation/non-ready rather than clean. Also prove worker recovery and rollback. Unit mocks or local-only MinIO are useful test evidence but do not replace staging proof.
- [ ] Reuse and verify the complete MinIO/ClamAV evidence stack created by Plans 04 and 05; pin images by digest and keep all fixtures synthetic. It may not be described as production/staging evidence.
- [ ] Extend security and evidence registries for `--spec V2-029`; reject secret-bearing or stale artifacts.
- [ ] Split production readiness into `--phase pre-review` (all technical/evidence gates, no verdict required) and `--phase final --mode evaluate|validate`. Evaluation requires the frozen-scope independent verdict and emits a bound artifact before the result/status commit; validation accepts only the allowlisted evaluation/evidence/plan-status delta, rechecks `T0`, `B0`, `S0`, packet, ledger, pre-review output, verdict, and every pre-review input, and emits an immutable external PR/CI artifact. The verdict JSON schema must contain the exact `target_sha`, `base_sha`, `reviewed_implementation_sha`, packet SHA-256, ledger SHA-256, and pre-review-output SHA-256. Fixture tests must prove the phases and modes cannot bypass one another, approve a valid two-pass sequence, and reject stale artifacts, changed verdicts, implementation/target/base drift, non-allowlisted files, or inconsistent production-ready status.
- [ ] Add one atomic `production-readiness:pack --target-sha <T0> --base-sha <B0> --reviewed-sha <S0> --out <packet> --ledger-out <ledger>` workflow. Freeze `T0` from fetched `origin/main`, require `T0` to be an ancestor of `S0`, derive `B0=merge-base(T0,S0)`, and require `B0=T0`; the packer rejects a divergent head rather than reviewing an untested prospective merge. Plan 09 must first incorporate a newer target through the normal branch workflow and rerun affected plus full pre-review verification before choosing a new S0. Reject target/base drift, missing/non-HEAD/uncommitted `S0`, or pre-existing dirty state. Read tracked inputs from the exact Git trees and create a complete deterministic `T0..S0` manifest: every add/modify/delete/rename record includes change status, old/new path where applicable, mode, Git blob OID, and SHA-256 content identity for each extant side, plus hashes for the governing spec, all plans, and evidence inputs. Verify the manifest independently against Git so an omitted path, rename/delete, wrong base, divergent/force-pushed lineage, or stale packet fails. Write `T0`, `B0=T0`, and `S0` into both artifacts, write the completed ledger's SHA-256 into the packet, and publish neither on partial failure; permit exactly those two generated outputs as the post-freeze working-tree delta. Fixture tests cover clean S0 containing T0 with a nonempty manifest, omitted files, `B0!=T0`, non-ancestor/divergent target, PR-target drift, force-push/lineage changes, rename/delete, stale packet, dirty output allowlist, partial-write cleanup, and unchanged pair commit in S1.
- [ ] Plan 08 tests the readiness phases and two-pass final flow with synthetic fixtures only. It must not run the real V2-029 packet or candidate pre-review gate against its own unfinished evidence/status. Plan 09 alone runs the real packet and pre-review after Plans 01–08, including this slice's evidence/status commit, are frozen.
- [ ] Wire final validation to the existing PR workflow after a committed evaluation artifact exists. The required check must fetch the configured PR target, require its tip to remain `T0`, re-prove `T0` is an ancestor of `S0` and `B0=T0`, verify the `T0 -> S0 -> S1 -> S2` lineage and complete `T0..S0` manifest, bind the exact head SHA and packet/ledger/pre-review/verdict/evaluation hashes, upload the structured validation JSON as `v2-029-final-gate-validation-<head-sha>`, and retain command/exit metadata outside the reviewed tree. It must validate the `S2` result commit with production readiness still unchecked; for an approving status-only `S3`, it must download/verify the immutable exact-S2 artifact and reject any delta beyond the production-ready checkbox plus its artifact pointer. Missing, stale, cancelled, target/base-drifted, or nonzero validation keeps the PR draft and cannot be substituted with an unretained local temp file.
- [ ] Add alerts for scanner down, signature age warning at 12 hours, signature stale/fail-closed at 24 hours, `scanner_limit_exceeded`/partial-scan result, clamd configuration drift below the pinned contract, container resource pressure/OOM, oldest queue age, storage error rate, processing failures, quarantine detection/spike, emergency pause, and lease reclaims. Every alert links the V2-029 incident runbook and uses bounded labels only.

## Slice Completion Record

**Execution status (2026-07-12):** Local implementation and independent slice reviews are complete and clean, but the slice is blocked by the plan's explicit real-staging rule. See `docs/release/production-readiness/v2-029/plan-08-verification.md`. The boxes below remain unchecked intentionally; synthetic/local MinIO/ClamAV proof is not production evidence.

- [ ] Record every fresh command, exit code, summary, artifact, staging environment identifier, and scrub result in `docs/release/production-readiness/v2-029/plan-08-verification.md`.
- [ ] Obtain independent GPT-5.6 Luna `xhigh` reviews for security/privacy evidence and operational rollback. Fix valid blocking or material findings and rerun verification/review.
- [ ] Missing AWS/ClamAV/deployment identities or any required staging command leaves this slice blocked and its boxes unchecked; record the exact external input, never invent evidence.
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
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml build }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -count=1 }
Invoke-CheckedNative { corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-provider-contract --actor-role role:sre_oncall --request-id req_v2_029_provider_001 }
Invoke-CheckedNative { corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-scanner-outage --actor-role role:sre_oncall --request-id req_v2_029_scanner_outage_001 }
Invoke-CheckedNative { corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-rollback --actor-role role:sre_oncall --request-id req_v2_029_rollback_001 }
```

## Acceptance Criteria

- [ ] V2-029 telemetry is diagnosable without high-cardinality labels or private upload content.
- [ ] Emergency pause and rollback block new unsafe actions without erasing recovery evidence.
- [ ] Scanner/provider failure is fail closed and observable.
- [ ] Runbook and evidence describe exact recovery and rollback steps for the declared upload scope.
- [ ] Real staging proof covers S3 policy/version/KMS controls, clamd health/scan/outage/effective limit profile/resource settings/limit-crossing non-clean behavior, scoped grants/guards, worker recovery, and artifact scrubbing.
- [ ] Real staging proof also covers authenticated application AEAD domain/algorithm/version/key-ID/context binding, duplicate-key-material rejection, verified inventory/rotation behavior, and ClamAV signature freshness/cache-boundary fail-closed behavior without exposing key material or raw scanner replies.
- [ ] Real staging proof covers canonical action metadata/controlled enabled-enforce activation, one approved request consumed exactly once with bind/audit, exact support-case read/revoke with the canonical header, committed retry, and old-request rebind denial; wrong/expired/unapproved/spoofed cases stay hidden and no support case or capability is fabricated by V2-029.
