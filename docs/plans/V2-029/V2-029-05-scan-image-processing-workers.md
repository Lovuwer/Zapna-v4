# V2-029 Scan Image Processing Workers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Process finalized uploads through fail-closed scanning, stock-sheet safety checks, and product-image normalization before any downstream consumer can use them.

**Architecture:** A V2-029 worker reloads the source upload from Postgres and runs through V2-004's tenant-derived, idempotent worker unit. Scanner and image-processor interfaces are narrow adapters behind `internal/uploads`; their raw provider results and storage details never leave the worker boundary.

**Tech Stack:** Go 1.26.4, existing V2-004 worker runtime, Go image codecs, Excelize safety inspection, Postgres, Prometheus/OpenTelemetry.

---

## Source Inputs

- Primary spec sections: Phase 1 Scope, State Machine, Thought Experiments, Verification Evidence.
- Worker foundation: `services/core/internal/jobs/worker_context.go`.
- Prerequisites: Plans 02 through 04.
- External package reference already accepted by the spec: `github.com/xuri/excelize/v2`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/scanner.go`
- Create: `services/core/internal/uploads/scanner_test.go`
- Create: `services/core/internal/uploads/scanner_clamd.go`
- Create: `services/core/internal/uploads/scanner_clamd_test.go`
- Create: `services/core/internal/uploads/sheet_safety.go`
- Create: `services/core/internal/uploads/sheet_safety_test.go`
- Create: `services/core/internal/uploads/image_processing.go`
- Create: `services/core/internal/uploads/image_processing_test.go`
- Create: `services/core/internal/jobs/upload_process.go`
- Create: `services/core/internal/jobs/upload_process_test.go`
- Modify: `services/core/internal/uploads/postgres_store.go`
- Modify: `services/core/internal/db/queries/v2_029_uploads.sql`
- Modify generated: `services/core/internal/db/queries_v2_029.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Modify: `services/core/cmd/core/upload_runtime.go`
- Modify: `services/core/cmd/core/upload_runtime_test.go`
- Modify: `services/core/go.mod`
- Modify: `services/core/go.sum`
- Create: `services/core/internal/uploads/testdata/README.md`
- Modify: `infra/v2-029-upload-evidence/core.Dockerfile`
- Modify: `infra/v2-029-upload-evidence/compose.yaml` to add the pinned private clamd integration service.
- Create after completion: `docs/release/production-readiness/v2-029/plan-05-verification.md`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing scanner tests for clean, EICAR/infected, unavailable, dial/read deadline, oversized stream, malformed/truncated result, retry, replay, cross-scope, and every configured clamd limit/partial-scan alert. Cover `Heuristics.Limits.Exceeded`, nested recursion, file-count, expanded scan-size, inner file-size, and INSTREAM limit crossings; no limit result may parse as clean or retain raw alert text. Add `zVERSION` tests for fresh, exactly-at-limit, stale, missing, malformed, within-5-minute clock skew, excessively future-skewed, cached-then-expired definition timestamps, crossing the 24-hour boundary while the ordinary 5-minute network-cache TTL remains, and forward/backward deployment-clock movement. Scanner or freshness unavailability must leave the upload non-ready and downstream checks must fail closed.
- [ ] Add failing stock-sheet safety tests for CSV/XLSX content confirmation and XLSX traversal, encryption, excessive entries/uncompressed bytes/expansion ratio, hidden sheets, VBA, external relationships, and formulas. These tests may reject unsafe files but must not parse rows, map columns, or make catalog decisions.
- [ ] Add failing product-image tests with GPS/device EXIF, XMP/IPTC, alpha, WebP, bad dimensions, pixel bombs, malformed input, and retry fixtures. Prove decode/re-encode strips metadata, records only safe dimensions/content hashes, and creates exactly `thumbnail`, `listing`, and `detail` with the Plan 00 bounds.
- [ ] Implement an owned standard-library clamd client over a private TCP or Unix socket. Use `zPING\0`, bounded `zVERSION\0`, and `zINSTREAM\0` with 4-byte big-endian 64 KiB chunks, a zero terminator, `io.LimitReader(max+1)`, and the Plan 00 deadlines. Parse only the engine/database version and signature timestamp into bounded fields using the deployment's required UTC clock; discard raw replies and threat names. Recognize every non-complete/limit response, including `Heuristics.Limits.Exceeded`, before the generic infected mapping and return only bounded `scanner_limit_exceeded`; never normalize an unknown/truncated/partial response to clean. Cache the successfully parsed timestamp and observation metadata, never a boolean freshness result. Recompute age before every scan, expire the cached network response at `min(observed_at + 5 minutes, signature_timestamp + 24 hours)`, allow at most 5 minutes of future clock skew, and require signatures no older than 24 hours. A clock jump or boundary crossing triggers recomputation/refetch and cannot extend freshness. Missing, malformed, excessively future-skewed, or stale version data maps to unavailable, never clean.
- [ ] After ClamAV is clean, repeat the ZIP structural checks and stream every entry through bounded readers before Excelize to enforce the actual 4096-entry, 32 MiB per-entry, 128 MiB aggregate-uncompressed, 20:1 aggregate-expansion, and overflow limits even when archive metadata lies; reject traversal, duplicate normalized names, encryption, and per-entry/aggregate limit crossing before Excelize receives the file. Then run the sheet-safety inspector and return bounded reason codes only. It must not expose cells, sheet names, formulas, relationships, or source rows in logs, events, metrics, test evidence, or readiness DTOs.
- [ ] Implement image normalization with the standard Go JPEG/PNG codecs plus `golang.org/x/image/webp` decode and `draw` resize. Run bounded `DecodeConfig` first; for JPEG, read only the bounded EXIF orientation tag and apply its pixel transform before discarding metadata. Re-encode to JPEG/PNG with no source metadata, and persist public variant references only after scan clean, all three writes succeed, the guard allows variants, and the DB variant set commits atomically.
- [ ] Implement a scheduler with an immediate pass and 2-second ticker. Discover bounded `scan_queued`, `processing/queued`, due `processing/blocked_by_policy`, expired `scanning`, and expired `processing/in_progress` candidate IDs using the Plan 02 platform actions. Resolve the authoritative tenant from DB, reject a claimed mismatch, acquire a newly fenced lease, and invoke `jobs.RunWorkerUnit` plus `db.WithTenant` for actual processing.
- [ ] Derive each worker idempotency key from opaque upload ID plus monotonic `work_version`. A failed/stale V2-004 attempt cannot deadlock later retries: lease release/takeover increments the version, and every state write requires the current fence. Prove a stale worker cannot commit after lease loss.
- [ ] Advance through `scan_queued -> scanning -> processing -> ready` or the appropriate terminal/retry state with guarded version updates and required audit. Infected becomes `quarantined`; unsafe sheet/image becomes a bounded validation/processing failure. A clamd limit/partial-scan result becomes terminal `failed_validation` with `scan_state=failed`, bounded code `scanner_limit_exceeded`, no raw alert/threat value, and an operator alert; it can never transition to processing or clean. A handled scanner timeout/outage/stale-signature result CASes `scanning -> scan_queued` with `scan_state=queued`, bounded backoff, cleared lease, a bounded freshness failure code, and a new fence; a retryable processing-provider failure analogously returns to `processing/queued`. A crash may leave `scanning` or `processing/in_progress`; expired-lease discovery must repair/reclaim either state under a new fence while the upload remains non-ready.
- [ ] Write variants to deterministic private staging identities, verify hashes, and publish all three DB references/state in one transaction. Crash after one object write must not expose a partial set; retry is idempotent and orphan cleanup is bounded/audited.
- [ ] When scan-clean image processing reaches a disabled public-variant guard, persist `state=processing, processing_state=blocked_by_policy`, release the lease, and schedule a bounded policy recheck. Candidate discovery claims due blocked images; after the guard becomes enabled, a fenced tenant CAS changes processing state directly to `in_progress` under that lease and processes all three variants inline. Add disabled-then-enabled, still-disabled, scanner-timeout-after-`scanning`, crash-after-clean-before-state-write, expired-`scanning` takeover, expired-`processing/in_progress` takeover, `processing/queued` pickup, two-worker, stale-fence, orphan, and emergency-pause recovery tests proving no queued or expired leased state is stranded.
- [ ] Wire ClamAV address/timeouts/stream maximum, expected production limit contract (`MaxScanSize 160M`, `MaxFileSize 40M`, `MaxRecursion 8`, `MaxFiles 5000`, `AlertExceedsMax yes`), the timestamp-cache policy with a 5-minute network ceiling/hard 24-hour signature boundary, and worker poll/batch/concurrency into the existing upload runtime. Invalid or undersized declared production configuration fails startup; runtime scanner outage, stale definitions, or limit alerts set upload-scoped metrics/alerts but do not make unrelated shared-core commerce globally unready. The application does not claim remote-config introspection: Plan 08 owns sanitized effective `clamconf` and container-resource proof.
- [ ] Extend the local provider-contract harness with real clamd and run clean/EICAR/timeout/oversize/malformed/outage, fresh/stale/malformed signature-version, cache-expiry, 24-hour-boundary-with-cache-time-remaining, clock-jump, worker-retry, and limit-crossing integration tests. Use a pinned small-limit test profile plus synthetic nested/file-count/expanded-size/inner-size fixtures so each real clamd cutoff is exercised cheaply, assert `AlertExceedsMax yes` produces the bounded non-clean result, and separately verify the production-profile config parser values. This is required runtime slice evidence but is not the Plan 08 production deployment/signature-update-owner proof.
- [ ] Prove scanner, image, and worker telemetry contains bounded state/result/kind labels only.

## Slice Completion Record

- [ ] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-05-verification.md`.
- [ ] Obtain independent GPT-5.6 Luna `xhigh` reviews for worker tenant/fencing/idempotency and file-processing security/privacy. Fix valid blocking or material findings and rerun verification/review.
- [ ] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Push-Location services/core; go test ./internal/uploads ./internal/jobs -run "TestUploadScan|TestSheetSafety|TestImageProcessing|TestUploadProcess" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/idempotency ./internal/db ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-029 worker lease evidence' }
Push-Location services/core; go test -tags=integration ./internal/uploads ./internal/jobs -run "TestV2029UploadWorker|TestUploadLease|TestUploadProcessConcurrent" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml build }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -run "TestClamdIntegration|TestClamdSignatureFreshnessIntegration|TestUploadProcessProviderIntegration" -count=1 }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Non-clean and non-ready objects cannot cross the V2-029 boundary.
- [ ] Stock-sheet handling remains safety-only; parsing and approval remain outside this slice.
- [ ] Processed image variants have no retained source metadata and no raw-object exposure.
- [ ] Worker ownership derives scope from the persisted upload and preserves V2-004 idempotency/audit behavior.
- [ ] Two worker instances, scanner timeouts, expired `scanning`/`processing/in_progress` leases, crashes, and retries cannot strand work or publish a stale or partial result.
- [ ] No scan can become clean while ClamAV signature freshness is unknown, malformed, more than 5 minutes future-skewed, or older than 24 hours; stale definitions requeue through the fenced failure path.
- [ ] clamd cannot silently truncate archive inspection: effective production scan/file/recursion/file-count/stream limits exceed the accepted application envelope, `AlertExceedsMax` is on, and every limit/partial-scan result is terminal non-ready rather than clean.
