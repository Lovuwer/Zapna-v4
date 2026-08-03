# V2-029 Observability Privacy Rollback Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-029 operable and recoverable with bounded telemetry,
privacy-safe evidence, default-off upload policy, emergency pause, documented
rollback behavior, and one consolidated production-shaped release-candidate
session.

**Architecture:** Upload handlers and workers emit bounded outcomes and safe
audit/log fields. Upload policy controls creation, finalization,
processing-to-ready transitions, and public-variant publication. The current
tenant-isolated, one-store-per-tenant candidate serves processed variants through the authenticated
exact-version origin with shared body caching disabled. Plan 08 consumes focused
Plans 12–16 evidence, runs the sole clean live session, and records live status;
it does not own recovery implementation or independent review procedures.

**Tech Stack:** Go 1.26.4, Prometheus/OpenTelemetry, existing audit and
observability packages, Node.js 22.16.0, pnpm 10.12.1, and the pinned
SeaweedFS/OpenBao/ClamAV/Postgres/Nginx Compose candidate.

## Source Inputs And Authority

- Normative behavior: Upload Guards, Thought Experiments, Verification Evidence,
  and Definition Of Done in `docs/specs/V2-029-upload-service.md`.
- Fixed scanner, support-bind, provider, delivery, recovery, and frozen-review
  decisions: Plan 00.
- Recovery requirements contract: approved self-hosted design.
- Exact-version variant origin: Plan 12.
- Recovery implementation/report producers/verifier hooks: Plan 13.
- Fresh-produce product, persistence, and shared integration: Plans 14–16.
- Independent review/evaluate/validate procedure: Plan 09.
- Prerequisite: Plans 12–16 implementation-complete/review-clean with live
  evidence deliberately pending this session.

Plan 08 owns the one consolidated release-candidate session,
`plan-08-verification.md`, and the live-evidence/status updates for Plans 08,
12–16. Plan 00's ledger is the sole mutable cross-plan status authority.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`,
  `zapna-with-tenant`, `zapna-idempotency-pattern`,
  `zapna-pii-scrubber-india`, `systematic-debugging`,
  `verification-before-completion`, and `requesting-code-review`.
- [ ] Apply `docs/agent-guides/model-orchestration.md` and
  `zapna-slice-review-verdict`; use independent Luna xhigh review for
  security/privacy evidence and rollback, and Terra for architecture/source
  authority.

## Owned Surfaces

- Upload observability, bounded privacy scrubbers/gates, alerts/dashboard,
  incident/rollback evidence, and release-candidate smoke/evidence integration.
- Non-HTTP support access provisioning evidence against Plan 00's fixed
  support-bind decision; implementation ownership remains with the relevant
  upload/auth foundations.
- The single production-shaped session and external artifact root.
- `docs/release/production-readiness/v2-029/plan-08-verification.md`.
- Status/evidence-only updates after the live session to Plan 00's ledger, Plan
  08, Plans 12–16 live-evidence boxes, and their verification files.

Plan 08 does not own backup/restore implementation or report schemas (Plan 13),
the deepest origin path (Plan 12), packet/pre-review construction (Plan 00), or
review/evaluate/validate/PR artifact workflow (Plan 09).

## Tasks

### Task 1: Bounded Observability And Privacy

- [ ] Gate the required upload request/finalize/scan/processing/readiness/storage,
  scanner health/freshness, queue age, lease reclaim, and emergency-pause
  metrics. Labels are limited to bounded `kind`, `state`, `result`,
  `problem_code`, and `env` values.
- [ ] Reject upload/store/outlet/actor/request/object identifiers, filenames,
  checksums, variant refs, storage authority, endpoints, URLs, transfer policy,
  credentials/tokens/signatures, scanner/provider output, threat names,
  sheet/image content, metadata, and personal data from logs, audit, traces,
  metrics, fixtures, and evidence.
- [ ] Enforce Plan 00's fixed named-integrity-field policy for closed frozen
  evidence; reject every non-allowlisted identifier/hash/high-cardinality field.
- [ ] Emit bounded create/finalize/scan/process/readiness/cancel/quarantine
  outcomes using existing V2-004 correlation helpers.

### Task 2: Emergency Pause, Rollback, And Failure Evidence

- [ ] Emergency pause and rollback prevent new creation, finalization,
  processing-to-ready transitions, and public-variant publication.
- [ ] Existing ready stock-sheet and fresh-produce-sheet metadata/readiness
  remains readable unless the separate maintenance epoch or an incident-specific
  read pause is active.
  Existing published catalog, checkout, and orders stay under their owning
  specs.
- [ ] Scanner, S3/provider, KMS, origin, and backup failures fail affected work
  closed without globally disabling unrelated commerce.
- [ ] Rollback preserves rows, audit, idempotency, quarantine, versioned objects,
  OpenBao state, and backup history; guarded resume requires fresh mechanical
  evidence.
- [ ] The rollback drill seeds and verifies an exact nonzero V2-024 published
  commerce sentinel inventory before its preservation snapshot. Empty-before
  and empty-after state cannot satisfy catalog/checkout preservation, and
  adversarial mutation of each owned table must fail the check.
- [ ] The drill seeds an actually due processing item, proves the
  processing-to-ready transition is blocked while rollback guards are active,
  restores a known recovery-permitting guard state, and then mechanically
  observes the real production worker processor recover the item to `ready`.
  The drill must finally restore and verify the operator's exact pre-drill guard
  state even when that state was empty or disabled. Raw resume/complete queries,
  a leased or merely unchanged row, or recovery performed while the effective
  public-variant guard is still disabled cannot satisfy worker-recovery
  evidence. Adversarial tests must cover stale fences and every owned
  category/product/listing/stock/ledger mutation, missing-row, and extra-row
  case. Recovery work and final operator-guard restoration must use independent
  bounded cleanup contexts, so a hung or deadline-exhausting worker recovery
  cannot consume the budget reserved for restoring the exact operator state.

### Task 3: Mechanical Provider, Scanner, Origin, And Access Evidence

- [ ] Prove the private/versioned SeaweedFS bucket, explicit verified-TLS
  endpoint/addressing, OpenBao-backed SSE-KMS, lifecycle, least privilege,
  private networking, external deployment-owned secrets, monitoring, and
  credential rotation against Plan 00's fixed decisions.
- [ ] Prove the approved design's operator-to-S3 private reachability and Nginx
  ingress boundary without restating or broadening its topology.
- [ ] Mechanically compare sanitized `clamconf`, deployment resources, bounded
  `zVERSION` freshness, EICAR/limit/outage behavior, and fail-closed results to
  Plan 00's fixed scanner decision. Do not restate or vary its limits, freshness
  calculation, or privacy rules here.
- [ ] Prove Plan 12's authenticated variant-origin contract: fixed-scope forced
  RLS, live state/guard decision, exact-version storage read, full bounded
  content-type/length/SHA-256 verification, safe headers, mTLS plus dedicated
  service credential, no raw-object exposure, and shared caching disabled.
- [ ] Prove the canonical support-bind action, controlled activation,
  single-use approved request consumption, exact case/upload binding,
  bind/audit atomicity, committed retry, revoke/old-request denial, hidden wrong
  cases, and secret/PII-safe output against Plan 00's fixed support decision.
  Plan 08 records evidence obligations only and does not duplicate the bind
  implementation algorithm.

### Task 4: Synthetic Contracts And Deterministic Gate Integration

- [ ] Keep synthetic fixtures for invalid type/size/checksum, scan pending,
  quarantine, wrong scope, metadata stripping, no-storage-leak, provider/KMS,
  backup/restore, host recovery, scanner outage, and rollback behavior.
- [ ] Add fresh-produce synthetic coverage for distinct create guard and
  idempotency scope, route/finalize, scan-clean/readiness, safe-source, wrong
  scope, and cross-kind replay rejection. Reuse the stock-sheet safety fixtures
  instead of creating a second parser or worker harness.
- [ ] Keep synthetic logic evidence distinct from the production-shaped session;
  generated secrets and `compose.test.yaml` cannot close release readiness.
- [ ] Use the smoke-mode and accepted-artifact inventory defined by Plan 13
  Task 6; do not maintain a duplicate list here.
- [ ] Require Plan 16's fresh scenario IDs inside the existing
  `upload-provider-contract` report:
  `fresh_csv_create_finalize_ready_source`,
  `fresh_xlsx_create_finalize_ready_source`, `fresh_guard_isolation`, and
  `fresh_idempotency_scope_isolation`; and inside `upload-rollback`:
  `fresh_create_blocked`, `fresh_finalize_blocked`,
  `fresh_processing_blocked`, and `fresh_readiness_preserved`. Missing,
  duplicate, or unknown scenarios block the existing six-mode session; no
  seventh mode or report is permitted.
- [ ] Bind the live stack proof to the actual runtime environment and the exact
  rollback producer image. Production export accepts only a runtime-proven
  `staging` environment; `local` authority is confined to the synthetic test
  override. The base production Compose must also satisfy every staging startup
  invariant, including a persistent compatibility-telemetry backend; relabeling
  a local-mode configuration as staging is invalid. Rebuilding or replacing the
  proven producer after `release-up` invalidates the proof.
- [ ] Extend security/evidence registries for `--spec V2-029` and reject stale,
  secret-bearing, high-cardinality, or non-allowlisted artifacts.

### Task 5: Run The One Consolidated Release-Candidate Session

Run only after Plans 12–16 are implementation-complete/review-clean. The base
Compose stack uses pre-existing deployment-owned secret files outside the
checkout. The test override and generated synthetic identities are forbidden.

The session must produce exactly the smoke-mode and accepted-artifact inventory
owned by Plan 13 Task 6.

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/observability-gate.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/launch/smoke.test.mjs }
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/production-readiness.test.mjs }
Invoke-CheckedNative { node --test --test-name-pattern "V2-029" tools/gate-runner/src/security-gate.test.mjs }
Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/observability ./cmd/core ./cmd/upload-access-provision -run "Test.*Upload|Test.*Observability|Test.*Scrub|Test.*Metric|Test.*Trace|Test.*Provision" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm repo:observability -- --spec V2-029 --report json }
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --allow-unresolved-deployment-secret-paths --report json }
$trackedBefore = (& git status --porcelain=v1 --untracked-files=no) -join "`n"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($trackedBefore) { throw 'consolidated Plan 08 evidence requires a clean tracked worktree' }
$verifiedImplementationSha = (git rev-parse HEAD).Trim()
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$plan08DeploymentSecretsRoot = $env:ZAPNA_V2_029_DEPLOYMENT_SECRETS_ROOT
if (!$plan08DeploymentSecretsRoot -or !(Test-Path -LiteralPath $plan08DeploymentSecretsRoot -PathType Container)) {
  throw 'ZAPNA_V2_029_DEPLOYMENT_SECRETS_ROOT must name the externally provisioned deployment secrets directory'
}
$plan08OffsiteTargetEvidence = $env:ZAPNA_V2_029_OFFSITE_TARGET_EVIDENCE_FILE
if (!$plan08OffsiteTargetEvidence -or !(Test-Path -LiteralPath $plan08OffsiteTargetEvidence -PathType Leaf)) {
  throw 'ZAPNA_V2_029_OFFSITE_TARGET_EVIDENCE_FILE must name the attended external offsite-target attestation'
}
$plan08LiveSmokeFixtureRoot = $env:ZAPNA_V2_029_LIVE_SMOKE_FIXTURE_ROOT
if (!$plan08LiveSmokeFixtureRoot -or !(Test-Path -LiteralPath $plan08LiveSmokeFixtureRoot -PathType Container)) {
  throw 'ZAPNA_V2_029_LIVE_SMOKE_FIXTURE_ROOT must name a fresh external private live-smoke export directory'
}
if ((Get-ChildItem -LiteralPath $plan08LiveSmokeFixtureRoot -Force | Measure-Object).Count -ne 0) {
  throw 'ZAPNA_V2_029_LIVE_SMOKE_FIXTURE_ROOT must be empty before the current session'
}
$plan08RunID = [guid]::NewGuid().ToString()
$plan08Base = Join-Path $env:TEMP "v2-029-plan-08-$plan08RunID"
$plan08ArtifactRoot = "$plan08Base-artifacts"
if (Test-Path -LiteralPath $plan08ArtifactRoot) { throw 'fresh Plan 08 artifact root already exists' }
New-Item -ItemType Directory -Path $plan08ArtifactRoot | Out-Null
$recoverySourceCeremony = $env:ZAPNA_V2_029_RECOVERY_OPENBAO_SOURCE_CEREMONY_FILE
if (!$recoverySourceCeremony -or !(Test-Path -LiteralPath $recoverySourceCeremony -PathType Leaf)) {
  throw 'ZAPNA_V2_029_RECOVERY_OPENBAO_SOURCE_CEREMONY_FILE must name the attended external source ceremony'
}
$recoveryPreAuthorityRoot = "$plan08Base-recovery-pre-authority"
$recoveryPostAuthorityRoot = "$plan08Base-recovery-post-authority"
$recoveryCleanRoomRoot = "$plan08Base-recovery-clean-room"
$recoverySourceRoot = "$plan08Base-recovery-source"
New-Item -ItemType Directory -Path $recoveryPreAuthorityRoot,$recoveryPostAuthorityRoot,$recoveryCleanRoomRoot,$recoverySourceRoot | Out-Null
$recoveryComplete = $false
if ($env:OS -ne 'Windows_NT') {
  Invoke-CheckedNative { chmod 700 $plan08ArtifactRoot $recoveryPreAuthorityRoot $recoveryPostAuthorityRoot $recoveryCleanRoomRoot $recoverySourceRoot }
}
$recoverySourceCopy = Join-Path $recoveryPostAuthorityRoot 'openbao-source-ceremony.json'
Copy-Item -LiteralPath $recoverySourceCeremony -Destination $recoverySourceCopy
if ($env:OS -ne 'Windows_NT') { Invoke-CheckedNative { chmod 600 $recoverySourceCopy } }
$env:ZAPNA_V2_029_RECOVERY_PROJECT = "v2-029-materialize-$plan08RunID"
$env:ZAPNA_V2_029_RECOVERY_CLEAN_ROOM_DIRECTORY = $recoveryCleanRoomRoot
$env:ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY = $plan08ArtifactRoot
$env:ZAPNA_V2_029_RECOVERY_ROOT_DIRECTORY = $recoverySourceRoot
$env:ZAPNA_V2_029_RECOVERY_PRE_AUTHORITY_DIRECTORY = $recoveryPreAuthorityRoot
$env:ZAPNA_V2_029_RECOVERY_POST_AUTHORITY_DIRECTORY = $recoveryPostAuthorityRoot
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-preflight --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --report json }
try {
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-up --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --report-file (Join-Path $plan08ArtifactRoot 'rc-stack-report.json') }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-capabilities --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --stack-report-file (Join-Path $plan08ArtifactRoot 'rc-stack-report.json') --report-file (Join-Path $plan08ArtifactRoot 'provider-capabilities.json') }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-rollback-drill --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --stack-report-file (Join-Path $plan08ArtifactRoot 'rc-stack-report.json') --report-file (Join-Path $plan08ArtifactRoot 'rollback-drill-report.json') }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-variant-origin --require-cache-disabled --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --report-file (Join-Path $plan08ArtifactRoot 'variant-origin-report.json') }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-backup.ts verify-target --require-offsite-evidence $plan08OffsiteTargetEvidence --report (Join-Path $plan08ArtifactRoot 'backup-target-report.json') }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-backup --compose infra/v2-029-upload-evidence/compose.yaml --recovery-compose infra/v2-029-upload-evidence/compose.recovery-backup.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --report json }
  $sourceCleanupEvidence = Join-Path $plan08ArtifactRoot 'source-cleanup.json'
  if (!(Test-Path -LiteralPath $sourceCleanupEvidence -PathType Leaf)) { throw 'guarded source resume requires source-cleanup evidence' }
  Remove-Item -LiteralPath $sourceCleanupEvidence -Force
  if (Test-Path -LiteralPath $sourceCleanupEvidence) { throw 'private source-cleanup evidence removal failed' }
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-recovery-openbao-restart.ts orchestrate --evidence-root $plan08ArtifactRoot --pre-authority-root $recoveryPreAuthorityRoot --post-authority-root $recoveryPostAuthorityRoot }
  $recoveryComplete = $true
  Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-smoke-export.ts --artifact-root $plan08ArtifactRoot --fixture-root $plan08LiveSmokeFixtureRoot --window v2-029-rc-001 --environment staging --actor-role role:sre_oncall --report json }
  foreach ($mode in @('upload-provider-contract','upload-scanner-outage','upload-rollback','upload-kms-outage','upload-backup-restore','upload-host-recovery')) {
    $requestID = 'req_v2_029_' + ($mode -replace '-', '_') + '_001'
    $expectedFixture = Join-Path $plan08LiveSmokeFixtureRoot "$mode.fixture.json"
    $expectedResult = "docs/release/production-readiness/v2-029/evidence/$mode.v2-029-rc-001.json"
    $externalReport = Join-Path $plan08ArtifactRoot "smoke-$mode.json"
    Invoke-CheckedNative { node --experimental-strip-types scripts/launch/smoke.ts --spec V2-029 --window v2-029-rc-001 --env staging --mode $mode --actor-role role:sre_oncall --request-id $requestID --expected-fixture $expectedFixture --expected-result $expectedResult --report-file $externalReport --forbid-repository-write --report json }
  }
} finally {
  try {
    Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts release-down --compose infra/v2-029-upload-evidence/compose.yaml --deployment-secrets-root $plan08DeploymentSecretsRoot --report-file (Join-Path $plan08ArtifactRoot 'rc-stack-cleanup.json') }
  } finally {
    if ($recoveryComplete) {
      foreach ($privateRoot in @($recoveryPreAuthorityRoot,$recoveryPostAuthorityRoot,$recoveryCleanRoomRoot,$recoverySourceRoot)) {
        if (Test-Path -LiteralPath $privateRoot) { Remove-Item -LiteralPath $privateRoot -Recurse -Force }
        if (Test-Path -LiteralPath $privateRoot) { throw "Plan 08 completed recovery cleanup failed: $privateRoot" }
      }
    } else {
      Write-Warning "Plan 08 recovery is incomplete; retain private retry authority: source=$recoverySourceRoot pre=$recoveryPreAuthorityRoot post=$recoveryPostAuthorityRoot cleanroom=$recoveryCleanRoomRoot. Resume only with the attended recovery procedure."
    }
  }
}
Invoke-CheckedNative { corepack pnpm repo:security -- --spec V2-029 --report json }
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts bind-artifact-root --root $plan08ArtifactRoot --deployment-secrets-root $plan08DeploymentSecretsRoot --verified-implementation-sha $verifiedImplementationSha --window v2-029-rc-001 --report-file (Join-Path $plan08ArtifactRoot 'candidate-manifest.json') }
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-artifact-root --root $plan08ArtifactRoot --deployment-secrets-root $plan08DeploymentSecretsRoot --reject-secret-material --report json }
$trackedAfter = (& git status --porcelain=v1 --untracked-files=no) -join "`n"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($trackedAfter -ne $trackedBefore) { throw 'consolidated Plan 08 evidence mutated the tracked tree' }
$env:ZAPNA_V2_029_RC_ARTIFACT_ROOT = $plan08ArtifactRoot
```

This is the only clean Docker release-candidate session. Retain the external
artifact root unchanged through Plan 00's sole pre-review block, which Plan 09
executes exactly once. Neither Plan 00 nor Plan 09 repeats Docker, provider/KMS,
origin, backup/restore, or smoke work.

### Task 6: Record Live Evidence And Hand Off Review

- [ ] Record every session command and exit, the reviewed implementation Git
  SHA, bounded results, scrubbing results, blockers, and only Plan-00-allowlisted
  integrity fields in `plan-08-verification.md`. Raw image digests and every
  non-allowlisted hash remain external and appear in tracked evidence only
  through candidate-manifest/artifact integrity fields.
- [ ] Obtain independent Luna/Terra review, repair confirmed material findings
  test-first, rerun affected verification, and obtain fresh clean review.
- [ ] Missing external secrets, private operator-to-S3 reachability, independent
  backup target, service health, deployment identities, current origin evidence,
  or any required report leaves the session blocked and unchecked.
- [ ] Only after the exact artifact inventory passes, update Plan 00's ledger and
  the Plans 12–16 live-evidence status. Commit only the allowlisted status/evidence
  delta as `S0` with `parent(S0)=V0`. Any code/config/runtime repair creates a new
  `V0` and invalidates the session.
- [ ] Do not construct the packet, rerun pre-review, evaluate a verdict, validate
  an evaluation, or manage PR artifacts here. Plan 00 owns the one pre-review
  command block and Plan 09 owns all post-review procedure.

## Acceptance Criteria

- [ ] Telemetry is diagnosable without high-cardinality labels or private upload
  content.
- [ ] Emergency pause/rollback semantics match the normative spec and preserve
  existing ready stock-sheet and fresh-produce-sheet metadata/readiness except
  during maintenance or an incident-specific read pause.
- [ ] Provider, KMS, scanner, exact-version origin, backup, and restore failures
  fail closed and are observable without secret/PII leakage.
- [ ] The production-shaped session proves private S3 policy/version/lifecycle,
  operator-to-S3 private reachability, OpenBao SSE-KMS, scanner freshness/limits,
  scoped access, authenticated variant-origin delivery with caching disabled,
  independent backup, clean-room restore/re-seal, host recovery, rollback, and
  artifact scrubbing.
- [ ] Plan 08 records one live session and status update only; Plans 12–16 own
  their implementation surfaces, Plan 13 owns
  recovery producers, Plan 00 owns pre-review command authority/status ledger,
  and Plan 09 owns independent review/evaluate/validate.
