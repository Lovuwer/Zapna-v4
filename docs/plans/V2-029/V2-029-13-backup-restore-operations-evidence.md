# V2-029 Independent Backup Restore And Operations Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement independent-target backup and clean-room restore for the
tenant-isolated, one-store-per-tenant V2-029 candidate, including re-sealing new provider-local
version authority and producing focused recovery/verifier evidence for Plan 08.

**Architecture:** A maintenance-only Go recovery command exports configured
Phase 1 tenant/store/outlet objects through the existing storage seam and
restores through narrow recovery-only methods that atomically re-seal new
provider versions under forced RLS. Restic 0.18.1 encrypts object export,
Postgres dump, OpenBao snapshot, and recovery manifest into an independent
S3-compatible repository. Plan 13 produces focused reports and verifier hooks;
Plan 08 alone records the consolidated live session and live-evidence status,
and Plan 09 alone owns readiness review.

**Tech Stack:** Go 1.26.4, Postgres 16.8, OpenBao 2.5.5, SeaweedFS 4.29,
restic 0.18.1, age 1.3.1, Docker Compose, and Node.js evidence gates.

## Requirements Authority

The **Backup And Restore** section of
`docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md`
is the single recovery requirements contract. Plan 13 implements that design
and retains only its schemas, commands, tests, report producers, verifier
mappings, and explicit deviations.

## Source Inputs And Ownership

- Approved self-hosted design and Plans 10-12.
- Existing storage-reference keyring/inventory and V2-004 forced-RLS helpers.
- Plan 08 observability/privacy/rollback and consolidated live-session tooling.
- Plan 09 frozen-candidate procedure.
- Prerequisites: Plans 10 and 11 complete and review-clean; Plan 12's deepest
  origin path and capability-harness repair implementation-complete/review-clean.
- age release authority:
  https://github.com/FiloSottile/age/releases/tag/v1.3.1.

Plan 13 owns recovery implementation, backup/restore report producers, the
shared external-artifact verifier hooks, recovery runbook inputs, and
`docs/release/production-readiness/v2-029/plan-13-verification.md` only. It does
not own amendments to the normative spec or plan index, the Plan 08 live
session/status ledger, or Plan 09 review artifacts/procedure.

## Recovery Scope

This is an offline V2-029 disaster-recovery operation, not a generic migration,
online rewrap endpoint, replication service, file manager, or automatic
failover. Restore mutation requires the maintenance epoch/read pause and keeps
creation, finalization, workers, readiness, and variant origin disabled until
verified guarded resume.

## Foundation Usage Evidence

- Runtime/RLS owner: V2-004; reuse forced-RLS transactions, audit, idempotency,
  and maintenance controls.
- Auth/capability owner: V2-026; use the existing service identity and protected
  action lifecycle without a new role system.
- OpenAPI/client owner: V2-050; add no recovery HTTP route or client method.
- Release evidence/status owner: Plan 08. Independent review owner: Plan 09.
- New foundation introduced: No.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`,
  `zapna-with-tenant`, `zapna-idempotency-pattern`,
  `zapna-pii-scrubber-india`, `systematic-debugging`,
  `verification-before-completion`, and `requesting-code-review`.
- [x] Apply `docs/agent-guides/model-orchestration.md` and
  `zapna-slice-review-verdict`; use Luna xhigh for transaction/storage/privacy
  review and Terra for architecture/source authority.

## Verification Cadence

- [x] Use focused tests while implementing and affected-package/contract gates at
  the Plan 13 review checkpoint.
- [x] A development stack may be reused for debugging, but its output is not
  release evidence. Do not create a separate clean Plan 13 release-candidate
  session or run Plan 00's full repository suite.
- [ ] Plan 08 owns the one clean base-Compose session with deployment-owned
  external secrets and executes provider/KMS, authenticated variant origin with
  caching disabled, backup, clean-room restore, smoke, cleanup, and artifact
  verification. Plan 00 defines the frozen pre-review block; Plan 09 executes it
  once.

## Owned Implementation Surfaces

- Upload/recovery storage, maintenance, handlers, readiness, workers, variant
  origin, Postgres store, focused tests, and the additive maintenance migration
  under `services/core/internal/uploads`, `services/core/internal/db`, and
  `services/core/migrations`.
- Non-HTTP `services/core/cmd/upload-recovery` and shared core maintenance wiring.
- V2-026 recovery action/capability generated authorities and DB/API gate parity.
- `scripts/v2-029/upload-backup.ts`, RC artifact/stack verifier hooks, smoke and
  production-readiness evidence integration, and their focused tests.
- Compose backup/restore jobs plus recovery runbook inputs, backup/restore drill,
  capability provisioning, rollback inputs, and bounded observability rules.
- Focused evidence only: `plan-13-verification.md`.

## Independent Backup Credential Identities

The provider-neutral target is a separate private/versioned S3-compatible
bucket outside the production VPS/provider failure domain; the first pinned
release target is SeaweedFS 4.29.

- `backup-writer`: repository-prefix list/read/write and lock deletion only; no
  data/index/snapshot/key/version deletion and no primary-store authority.
- `backup-pruner`: attended, off-primary, prefix-scoped, absent from the
  production VPS, unable to delete protected noncurrent versions inside the
  recovery window, and removed after use.
- `restore-reader`: read-only/no-lock repository access; no write/delete and no
  production-store authority.
- `upload.backup` service identity: configured tenant/store/outlet export under the
  exact maintenance epoch and read-only primary object authority.
- `v2_029_upload_disaster_restore`: attended V2-026 protected action bound to the
  manifest/dry-run hash and consumed exactly once for apply.
- Repository password, target credentials, OpenBao snapshot credential,
  storage-reference keyring escrow, TLS keys, and unseal shares remain separate
  deployment-owned authorities. Unseal shares never enter Compose, the VPS,
  backups, logs, or evidence; synthetic shares are test-override only.

## Tasks

### Task 0: Register Recovery Authorization And Shared Maintenance Fencing

- [x] Add `upload.backup` and canonical protected action
  `v2_029_upload_disaster_restore` through existing V2-026 authorities; seed the
  protected action disabled/shadow and activate only for an attended drill.
- [x] Add the durable source maintenance epoch, exclusive advisory lease, shared
  uploads maintenance module, and target-local restore lease. `cmd/core` and the
  recovery CLI use the same module.
- [x] Make creation/finalization/cancel, policy issuance, workers, readiness, and
  variant origin enforce the maintenance epoch at their deepest seams. Ordinary
  emergency pause semantics remain distinct.
- [x] Before export, stop policy issuance, wait transfer TTL plus skew and the
  provider-verified maximum request duration, prove a pre-epoch policy is
  expired/denied, drain active writes, and require stable exact-version
  observations for every present pending object.
- [x] Test exact dry-run hash binding, double consume, stale owner/lease fencing,
  ordinary-runtime denial, crash recovery, and audit rollback.

### Task 1: Implement The Canonical Encrypted Recovery Manifest

The operational manifest schema is:

```go
type RecoveryManifest struct {
    Version                     int              `json:"version"`
    CreatedAt                   time.Time        `json:"created_at"`
    SourceSpec                  string           `json:"source_spec"`
    MaintenanceEpoch            string           `json:"maintenance_epoch"`
    DatabaseSnapshotID          string           `json:"database_snapshot_id"`
    ObjectCount                 int              `json:"object_count"`
    TotalBytes                  int64            `json:"total_bytes"`
    Objects                     []RecoveryObject `json:"objects"`
    DatabaseSHA256              string           `json:"database_sha256"`
    OpenBaoSHA256               string           `json:"openbao_sha256"`
    DeploymentInventorySHA256   string           `json:"deployment_inventory_sha256"`
    StorageKeyringEscrowSHA256  string           `json:"storage_keyring_escrow_sha256"`
}

type RecoveryObject struct {
    LogicalID   string `json:"logical_id"`
    Kind        string `json:"kind"`
    Variant     string `json:"variant,omitempty"`
    Present     bool   `json:"present"`
    ContentType string `json:"content_type"`
    SHA256      string `json:"sha256"`
    SizeBytes   int64  `json:"size_bytes"`
    BackupPath  string `json:"backup_path"`
}
```

- [x] Use one shared `recoveryLogicalID` helper for export and restore. It
  computes lowercase SHA-256 over the domain
  `zapna.upload.recovery-logical-id.v1` plus canonical length-delimited tenant,
  store, outlet, upload, kind, and optional variant name, in that order. Derive
  paths only as `objects/<first-two-hex>/<logical-id>`; both directions reject
  logical-ID collisions and duplicate inventory entries.
- [x] Keep raw tenant/store/outlet/upload IDs, filenames, public refs, object
  keys, provider versions, and credentials out of operator reports and frozen
  evidence. The encrypted manifest may carry only the schema above.
- [x] Reject duplicates, unknown kinds, traversal, unsorted entries, trailing
  JSON, count/byte mismatch, wrong hashes/sizes, missing DB rows, and extra rows.
- [x] Test pending no-object/present-object authority, finalized objects, and all
  processed variants.

Focused command:

```powershell
Push-Location services/core
go test ./internal/uploads -run "TestRecoveryManifest" -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

### Task 2: Export The Configured Phase 1 Scope

- [x] Enumerate exactly the configured tenant/store/outlet under the held epoch;
  enter `db.WithTenant` for every load. Do not use `WithPlatformGlobal`,
  BYPASSRLS, SECURITY DEFINER, or platform-wide discovery.
- [x] Authenticate each finalized/variant reference against persisted context and
  read the exact version. For pending authority, record the valid no-object state
  or capture the current bounded version as untrusted pending bytes.
- [x] Recompute type/size/SHA-256 for every present object, write only into a new
  empty output root, and publish no partial manifest on failure.
- [x] Expose only the non-HTTP command below, constrained to its configured root
  and exact service identity/maintenance epoch:

```powershell
$maintenanceEpoch = [guid]::NewGuid().ToString()
go run ./cmd/upload-recovery export --database-url-file /run/secrets/postgres_credentials --output /recovery/staging --authorization-file /run/secrets/upload_backup_service_authorization --maintenance-epoch $maintenanceEpoch
```

- [x] Run forced-RLS integration, tampered/missing authority, provider failure,
  non-empty output, wrong scope/epoch, and privacy tests.

### Task 3: Restore And Re-Seal New Provider Versions

Keep restore authority private to `RecoveryService`; do not broaden normal
runtime storage interfaces:

```go
type RecoveryObjectInput struct {
    Body        io.Reader
    Present     bool
    SizeBytes   int64
    SHA256      string
    ContentType string
}

type PendingRestoreInput struct {
    Object              RecoveryObjectInput
    DeclaredContentType string
}
```

The private recovery storage adapter supplies `RestorePending`,
`RestoreFinalized`, and `RestoreProcessedVariant`, each returning the new sealed
reference after exact SSE-KMS/version/type/size/checksum verification.

- [x] Dry-run validates the restored DB, authenticated keyring inventory,
  manifest/file aggregate, one-to-one logical inventory, target lease, and all
  provider inputs without mutation or approval consumption.
- [x] Apply consumes the exact approved V2-026 request once, writes to the empty
  target, obtains the new provider version, verifies exact HEAD/GET/SSE-KMS, and
  atomically re-seals one forced-RLS row under an optimistic old-envelope
  predicate plus bounded audit.
- [x] Pending fields come only from the authenticated DB row, manifest bytes, and
  existing kind policy. A no-object pending row remains no-object until normal
  create replay re-mints a valid policy.

```powershell
$targetLeaseID = [guid]::NewGuid().ToString()
$dryRunReport = '/evidence/upload-restore-dry-run.json'
go run ./cmd/upload-recovery restore --mode dry-run --input /recovery/restored --operator-authorization-file /run/secrets/upload_restore_operator_authorization --source-maintenance-epoch-from-manifest --target-lease-id $targetLeaseID --report $dryRunReport
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$dryRunHash = (Get-FileHash -LiteralPath $dryRunReport -Algorithm SHA256).Hash.ToLowerInvariant()
go run ./cmd/upload-recovery restore --mode apply --input /recovery/restored --operator-authorization-file /run/secrets/upload_restore_operator_authorization --source-maintenance-epoch-from-manifest --target-lease-id $targetLeaseID --approved-dry-run-sha256 $dryRunHash
```

- [x] Test changed input/hash/lease/epoch, reused or wrong approval, concurrent
  invocation, committed retry, wrong old envelope, partial provider cleanup,
  audit rollback, crash resume, and guarded post-restore readiness/finalization.

### Task 4: Produce Independent Backup And Clean-Room Reports

Plan 13 owns these report producers and their focused tests:

```powershell
node --experimental-strip-types scripts/v2-029/upload-backup.ts verify-target --require-offsite-evidence /evidence/offsite-target-evidence.json --report /evidence/backup-target-report.json
node --experimental-strip-types scripts/v2-029/upload-backup.ts create --workdir /recovery/staging --report /evidence/backup-create.json
node --experimental-strip-types scripts/v2-029/upload-backup.ts prune --authorization-file /run/secrets/offsite_backup_pruner_authorization --report /evidence/backup-prune.json
node --experimental-strip-types scripts/v2-029/upload-backup.ts drill --clean-room --snapshot-report /evidence/backup-create.json --report /evidence/backup-restore-report.json
```

- [x] Use fixed argv arrays, bounded scrubbed output, pinned restic/age images,
  and atomic report publication after all required checks succeed.
- [ ] Verify target TLS/privacy/versioning/failure-domain independence,
  least-privilege identities, retention/protected noncurrent versions, and that
  the production host never receives prune authority.
- [x] Keep one source epoch across export, Postgres dump, OpenBao snapshot,
  sanitized deployment/certificate inventory, encrypted keyring escrow,
  manifest finalization, restic backup/check, and final unchanged-epoch
  validation; verified cleanup alone resumes the source.
- [ ] Restore into empty Postgres/SeaweedFS/OpenBao, use the documented attended
  OpenBao snapshot/unseal ceremony, rotate restored service credentials, re-seal
  object authority, verify authenticated variant-origin serving with caching
  disabled, and remove ephemeral root/unseal material before success.
- [x] Test same-host/endpoint/credential/failure-domain rejection, missing or
  retained secrets, wrong restore order, incomplete backup, destructive routine
  writer, protected-version deletion, and source/target lease failure.

### Task 5: Add Recovery Operations Inputs

- [x] Add bounded monitoring/report inputs for object-store/KMS/variant-origin
  failure, backup age/failure, restore-drill age/failure, credential rotation,
  lifecycle drift, disk pressure, and single-node host outage. Labels exclude
  identifiers, endpoints, credentials, keys, hashes, provider replies, and paths.
- [x] Supply recovery runbook inputs for KMS recovery, credential rotation,
  backup failure, host replacement, clean-room restore, exact validation, and
  guarded resume. Plan 08 owns live evidence obligations; do not duplicate the
  design's recovery algorithm here or in Plan 08.
- [x] Ensure emergency pause/rollback evidence stops creation, finalization,
  processing-to-ready transitions, and public-variant publication while
  preserving existing ready stock-sheet metadata/readiness unless maintenance or
  an incident read pause is active.

### Task 6: Add Shared Artifact-Verifier Hooks And Focused Evidence

- [x] Reuse the existing RC lifecycle/capability/origin modules through one
  release adapter. It uses base Compose, pre-existing deployment-owned secrets
  outside the checkout, and no generated/test-override identities.
- [x] Keep current smoke modes limited to `upload-provider-contract`,
  `upload-scanner-outage`, `upload-rollback`, `upload-kms-outage`,
  `upload-backup-restore`, and `upload-host-recovery`. A future cache-specific
  mode is outside the candidate.
- [ ] The accepted external inventory is exactly one each of
  `candidate-manifest.json`, `rc-stack-report.json`,
  `provider-capabilities.json`, `variant-origin-report.json`,
  `backup-target-report.json`, `backup-create.json`,
  `backup-restore-report.json`, six `smoke-<mode>.json` reports, and
  `rc-stack-cleanup.json`. Reject missing, extra, stale, mutable,
  cross-session, or secret-bearing artifacts.
- [ ] Bind the external root to `verified_implementation_sha=V0`, the RC window,
  every artifact SHA-256, stack identities, and sanitized external/disjoint
  secret-root booleans. Never record secret paths, values, or hashes.
- [ ] Verify artifact-root/deployment-secret-root externality, disjointness,
  permissions, immutable hashes, and no tracked-tree mutation before Plan 00
  packet production. Frozen Plan 00/09 verification never reruns Docker.
- [x] Extend only the narrow `S0` evidence/status allowlist needed for Plan 08,
  Plan 12/13 verification files, and Plan 00's ledger. Every implementation,
  fixture, runbook, and canonical result must already exist in `V0`.
- [x] Record Plan 13 focused commands/exits, report schemas, reviewed SHA, reviews,
  and residual blockers in `plan-13-verification.md`. Plan 08 alone updates live
  session/status; Plan 09 alone creates review artifacts.
- [x] Obtain independent Luna/Terra review, repair confirmed material findings
  test-first, rerun affected gates, and mark Plan 13
  implementation-complete/review-clean without self-closing live evidence.

## Acceptance Criteria

- [ ] The design's independent-target, maintenance-fence, Postgres/OpenBao,
  keyring escrow, clean-room restore, credential separation, hostile-test, and
  re-sealing invariants are implemented without deviation.
- [x] Export is limited to the authenticated tenant/store/outlet and
  every row/object operation is forced-RLS and exact-version bound.
- [ ] Restore cannot mutate while runtime surfaces are enabled and cannot resume
  until exact provider authority, SSE-KMS, references, readiness, and private
  variant-origin delivery are verified.
- [x] Backup and recovery reports expose no raw authority, PII, arbitrary hashes,
  or high-cardinality identifiers; frozen evidence follows Plan 00's fixed
  named-integrity-field policy.
- [x] Plan 13 produces focused evidence and verifier hooks only; Plan 08 owns the
  consolidated live session/status and Plan 09 owns readiness review.
- [x] The single-node deployment makes no zero-downtime or high-availability
  claim.
