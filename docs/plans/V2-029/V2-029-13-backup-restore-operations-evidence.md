# V2-029 Independent Backup Restore And Operations Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Back up V2-029 to an independent S3-compatible target, prove clean-room restoration despite provider-local version IDs, and replace AWS-specific Plan 08 blockers with production-shaped Docker release-candidate evidence.

**Architecture:** A maintenance-only Go recovery command exports live upload/variant objects through the existing storage seam and restores them through narrowly scoped restore methods that re-seal new provider version IDs atomically. Restic 0.18.1 encrypts the object export, Postgres dump, OpenBao snapshot, and manifest into an independent S3-compatible repository. Plan 08 consumes the resulting operational, rollback, monitoring, and restore evidence before Plan 09 freezes the candidate.

**Tech Stack:** Go 1.26.4, Postgres 16.8, OpenBao 2.5.5, SeaweedFS 4.29, restic 0.18.1, age 1.3.1, Docker Compose, Node.js readiness/evidence gates.

---

## Source Inputs

- Approved self-hosted design and Plans 10 through 12.
- Existing storage-reference keyring/inventory and V2-004 forced-RLS transaction helpers.
- Existing Plan 08 observability, privacy, smoke, rollback, and evidence tooling.
- Existing Plan 09 frozen-candidate procedure.
- Prerequisites: Plans 10 and 11 complete and review-clean; Plan 12 Tasks 1-5
  plus its Task 6 capability-harness repair are implementation-complete and
  review-clean. Plan 12's live cache evidence is intentionally deferred to the
  consolidated Plan 08 release-candidate session.
- age open-source release authority: https://github.com/FiloSottile/age/releases/tag/v1.3.1.

## Recovery Scope

This is an offline V2-029 disaster-recovery operation. It is not a generic migration framework, online rewrap endpoint, replication service, file manager, or failover claim. Upload creation, finalize, workers, public-variant serving, and downstream readiness must be disabled before restore mutation begins.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 single-node disaster recovery and release evidence.
- API/runtime/RLS owner: V2-004; reuse forced-RLS transactions, audit, idempotency, and maintenance controls.
- Auth/capability/audit owner: V2-026; recovery is a non-HTTP operator command with existing strong operator identity and no new role system.
- OpenAPI/generated-client owner: V2-050; no recovery HTTP route or client method is added.
- Release evidence owner: V2-001 and V2-029 Plans 08/09.
- Forbidden/deferred scope considered: no online migration/rewrap product, cross-tenant support export, generic backup platform, V2-048 dependency, or automatic failover.
- New foundation introduced: No.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; use Luna xhigh for recovery transactionality, storage authority, backup privacy, and hostile failure review, and Terra for architecture, source authority, and production readiness before marking this plan complete.

## Verification Cadence

- [ ] Use focused tests for each recovery module while implementing and run
  affected-package/contract gates at the Plan 13 review checkpoint.
- [ ] A running development stack may be reused while debugging recovery, but
  its output is not release evidence. Do not create a separate clean Plan 13
  release-candidate stack and do not rerun full Go or full repository gates.
- [ ] Plan 08 owns the one clean final base-Compose stack with externally
  provisioned deployment secrets and executes provider/KMS, cache, backup,
  clean-room restore, smoke, cleanup, and artifact verification in one retained
  session. The test-only override and generated synthetic secrets remain
  implementation evidence and cannot close release readiness. Plan 00 defines
  the frozen full-gate pass that Plan 09 executes once.

## Owned Files And Directories

- Modify: services/core/internal/uploads/storage_s3.go
- Modify: services/core/internal/uploads/storage_s3_test.go
- Create: services/core/internal/uploads/recovery.go
- Create: services/core/internal/uploads/recovery_test.go
- Create: services/core/internal/uploads/recovery_postgres_integration_test.go
- Create: services/core/internal/uploads/maintenance.go
- Create: services/core/internal/uploads/maintenance_test.go
- Create: services/core/internal/uploads/maintenance_postgres_integration_test.go
- Modify: services/core/internal/uploads/handlers.go
- Modify: services/core/internal/uploads/handlers_test.go
- Modify: services/core/internal/uploads/store.go
- Modify: services/core/internal/uploads/store_test.go
- Modify: services/core/internal/uploads/access.go
- Modify: services/core/internal/uploads/access_test.go
- Modify: services/core/internal/uploads/finalizer.go
- Modify: services/core/internal/uploads/finalizer_test.go
- Modify: services/core/internal/uploads/worker_processor.go
- Modify: services/core/internal/uploads/worker_processor_test.go
- Modify: services/core/internal/uploads/worker_store.go
- Modify: services/core/internal/uploads/worker_postgres_integration_test.go
- Modify: services/core/internal/uploads/readiness.go
- Modify: services/core/internal/uploads/stock_sheet_source.go
- Modify: services/core/internal/uploads/stock_sheet_source_test.go
- Modify: services/core/internal/uploads/variant_origin.go
- Modify: services/core/internal/uploads/variant_origin_test.go
- Modify: services/core/internal/uploads/postgres_store.go
- Create: services/core/migrations/202607130002_v2_029_recovery_maintenance.sql
- Modify: services/core/internal/db/queries/v2_029_uploads.sql
- Regenerate: services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go
- Create: services/core/cmd/upload-recovery/main.go
- Create: services/core/cmd/upload-recovery/main_test.go
- Modify: services/core/cmd/core/main.go to consume the shared uploads maintenance module
- Modify: services/core/internal/authz/capability.go
- Modify: services/core/internal/authz/capability_test.go
- Modify: services/core/internal/authstepup/generated_actions.go
- Create: services/core/internal/authstepup/v2_029_upload_disaster_restore_test.go
- Modify: packages/api-client-ts/src/auth-step-up-actions.ts
- Modify: packages/api-client-ts/src/auth-step-up-actions.test.mjs
- Modify: packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json
- Modify: scripts/repo/api-gate.ts
- Modify: scripts/repo/api-gate.test.mjs
- Modify: scripts/repo/db-gate.ts
- Modify: scripts/repo/db-gate.test.mjs
- Create: scripts/v2-029/upload-backup.ts
- Create: scripts/v2-029/upload-backup.test.mjs
- Modify: scripts/v2-029/upload-rc-artifacts.ts
- Create: scripts/v2-029/upload-rc-artifacts.test.mjs
- Modify: scripts/v2-029/upload-rc-stack.ts
- Modify: scripts/v2-029/upload-rc-stack.test.mjs
- Modify: scripts/launch/smoke.ts
- Modify: scripts/launch/smoke.test.mjs
- Modify: scripts/repo/production-readiness-evidence.ts
- Modify: scripts/repo/production-readiness-pack.ts
- Modify: scripts/repo/production-readiness-gate.ts
- Modify: scripts/repo/production-readiness.test.mjs
- Modify: tools/gate-runner/src/security-gate.mjs
- Modify: tools/gate-runner/src/security-gate.test.mjs
- Modify: infra/v2-029-upload-evidence/compose.yaml
- Modify: infra/v2-029-upload-evidence/compose.test.yaml
- Create: infra/v2-029-upload-evidence/backup/README.md
- Modify: infra/observability/alerts/upload-service-alerts.yml
- Modify: infra/observability/upload-service-dashboard.grafana.json
- Modify: ops/runbooks/v2-029-upload-incident.md
- Replace AWS wording in: docs/release/production-readiness/v2-029/s3-provisioning.md
- Modify: docs/release/production-readiness/v2-029/capability-provisioning.md
- Create: docs/release/production-readiness/v2-029/backup-restore-drill.md
- Modify: docs/release/production-readiness/v2-029/rollback-drill.md
- Modify: docs/plans/V2-029/V2-029-08-observability-privacy-rollback-evidence.md
- Modify: docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md
- Modify: docs/plans/V2-029/V2-029-00-plan-index.md
- Modify: docs/specs/V2-029-upload-service.md for backup/restore capability and maintenance invariants
- Create after completion: docs/release/production-readiness/v2-029/plan-13-verification.md

## Independent Backup Credential Contract

The interface remains S3-compatible and provider-neutral, but accepted release
evidence uses an open-source implementation; the first pinned target is a
separate SeaweedFS 4.29 deployment on a different host/provider failure domain.
No proprietary backup service is a required component.

- routine backup-writer credentials have repository-prefix list/read/write and
  may delete only restic lock objects; they cannot delete data, indexes,
  snapshots, keys, current/noncurrent versions, or anything outside the prefix.
- destructive backup-pruner credentials are held off the production VPS and are
  injected only for an attended retention window. They remain prefix-scoped,
  cannot administer the bucket or permanently delete protected noncurrent
  versions inside the recovery window, and are removed immediately afterward.
- restore-reader credentials use restic read-only/no-lock mode and cannot write/delete the repository or access the primary object store.
- the production core cannot access the backup target.
- the routine backup job receives read-only primary object access and
  backup-writer access; the primary never receives backup-pruner credentials.
- the restore job receives restore-reader access and maintenance-only primary restore access.
- repository password, credentials, OpenBao snapshot credential, and the
  custodian-encrypted storage-reference keyring escrow are separate
  deployment-owned secret files and never enter logs or evidence. Pruner
  credentials are not among the primary deployment files. OpenBao
  unseal shares are never stored in Compose, on the VPS, or in the backup;
  synthetic shares exist only in the disposable test override.

## Tasks

### Task 0: Register Recovery Authorization And The Shared Maintenance Fence

- [ ] Add failing capability/migration/integration tests for the dedicated
  `upload.backup` service capability, the attended
  `v2_029_upload_disaster_restore` V2-026 protected action, exact dry-run hash
  binding, double-consume denial, maintenance epoch acquisition/renew/release,
  advisory exclusion, stale owner fencing, and denial from ordinary runtime
  identities.
- [ ] Seed disaster restore through the canonical V2-026 action registry as
  disabled/shadow, regenerate Go and TypeScript action authorities plus the
  canonical fixture, teach API/DB gates the new action, and document controlled
  activation to enabled/enforce only for an attended drill. No raw migration
  status flip or parallel approval consumer is allowed.
- [ ] Add the maintenance migration, sqlc queries, and shared
  `internal/uploads` maintenance module. Both `cmd/core` and
  `cmd/upload-recovery` consume this module; no validation is duplicated between
  two `package main` directories.
- [ ] Make every V2-029 mutation, worker claim, readiness read, and variant
  authorization/body origin fail closed while the epoch is active. Tests prove
  cache HIT authorization also observes it.
- [ ] At epoch acquisition, atomically stop all new presigned-policy issuance and
  record that database time. Wait the ten-minute transfer TTL plus configured
  clock-skew allowance plus the provider-verified maximum in-flight upload
  request duration, then prove a policy issued immediately before the epoch is
  expired/denied. Drain provider requests and require two stable version-pinned
  HEAD observations for every present pending object before export. If the
  provider cannot prove a bounded request duration and zero active writes, the
  backup is blocked. This provider-neutral drain needs no bucket-policy admin
  credential; the restore write identity is absent on the source.
- [ ] Run DB, authz, uploads, worker, and core tests and commit the shared fence
  before implementing export/restore.

### Task 1: Define A Canonical Recovery Manifest

- [ ] **Step 1: Write failing manifest tests**

The JSON manifest is versioned, sorted, and free of raw provider authority:

    type RecoveryManifest struct {
        Version        int              `json:"version"`
        CreatedAt      time.Time        `json:"created_at"`
        SourceSpec     string           `json:"source_spec"`
        MaintenanceEpoch string         `json:"maintenance_epoch"`
        DatabaseSnapshotID string       `json:"database_snapshot_id"`
        ObjectCount    int              `json:"object_count"`
        TotalBytes     int64            `json:"total_bytes"`
        Objects        []RecoveryObject `json:"objects"`
        DatabaseSHA256 string           `json:"database_sha256"`
        OpenBaoSHA256  string           `json:"openbao_sha256"`
        DeploymentInventorySHA256 string `json:"deployment_inventory_sha256"`
        StorageKeyringEscrowSHA256 string `json:"storage_keyring_escrow_sha256"`
    }

    type RecoveryObject struct {
        LogicalID  string `json:"logical_id"`
        Kind       string `json:"kind"`
        Variant    string `json:"variant,omitempty"`
        Present    bool   `json:"present"`
        ContentType string `json:"content_type"`
        SHA256     string `json:"sha256"`
        SizeBytes  int64  `json:"size_bytes"`
        BackupPath string `json:"backup_path"`
    }

One shared `recoveryLogicalID` helper hashes a versioned domain plus canonical
length-delimited tenant/store/outlet/upload/kind and optional variant name. The
path is derived only as `objects/<first-two-hex>/<logical-id>`; neither field
contains upload IDs, tenant IDs, object keys, filenames, public refs, or
provider version IDs. Restore enumerates the restored DB rows under the same
maintenance epoch, recomputes the helper, and requires an exact one-to-one
bijection with the sorted manifest before any write.

Kinds distinguish pending raw upload authority, finalized upload authority, and
processed variants. A pending upload with no object yet has `present=false` and
empty byte/content fields; if its object exists, export captures the current bounded
version and metadata as untrusted pending bytes. Finalized/variant entries must
be present. The manifest rejects duplicates, unknown kinds, wrong hash/size,
traversal, unsorted entries, trailing JSON, mismatched counts/bytes, missing DB
rows, or extra DB rows.

- [ ] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestRecoveryManifest" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Implement canonical encode/decode/validate in recovery.go**
- [ ] **Step 4: Run GREEN**
- [ ] **Step 5: Commit**

    git add services/core/internal/uploads/recovery.go services/core/internal/uploads/recovery_test.go
    git commit -m "feat: define V2-029 recovery manifest"

### Task 2: Export Live Objects Through Existing Storage Authority

- [ ] **Step 1: Add failing forced-RLS integration tests**

Export enumerates all live pending/finalized stock/image uploads plus complete
processed variants. Discovery uses a new exact `WithPlatformGlobal` maintenance
action and policy that returns scope/identity only; every object load then
enters `db.WithTenant`. Finalized/variant references are authenticated against
their exact persisted context and read by exact version. Pending references are
authenticated as pending; the exporter records an absent object or captures the
current bounded version as untrusted pending bytes. Every present object has
type/size/hash recomputed and is written to an empty output directory.
Unknown/tampered/missing authoritative references fail the entire export; no
partial manifest is published.

- [ ] **Step 2: Run RED**

    Push-Location services/core
    go test -tags=integration ./internal/uploads -run "TestRecoveryExport" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Implement Export on a RecoveryService that accepts existing store/storage interfaces and an io/filesystem adapter private to the command**
- [ ] **Step 4: Add the upload-recovery export command**

    $maintenanceEpoch = [guid]::NewGuid().ToString()
    go run ./cmd/upload-recovery export --database-url-file /run/secrets/postgres_credentials --output /recovery/staging --authorization-file /run/secrets/upload_backup_service_authorization --maintenance-epoch $maintenanceEpoch

Scheduled backup authenticates a dedicated V2-026 service identity with the new
least-privilege `upload.backup` capability and exact maintenance epoch. Restore
uses a separate attended strong operator identity and the existing V2-026
two-person protected-action lifecycle for
`v2_029_upload_disaster_restore`, bound to the manifest/dry-run hash; no generic
`maintenance-proof` token is invented. The command refuses a non-empty output
directory, absent/mismatched fenced epoch, stdout manifest output, or an output
path outside its configured root.

- [ ] **Step 5: Run GREEN and privacy tests**
- [ ] **Step 6: Commit**

    git add services/core/internal/uploads services/core/cmd/upload-recovery
    git commit -m "feat: export V2-029 recovery objects"

### Task 3: Restore And Re-Seal New Provider Versions

- [ ] **Step 1: Add failing clean-room restore tests**

Restore starts from a restored Postgres dump whose sealed references point to the old provider. It first verifies the full authenticated storage-reference keyring inventory and its custodian-encrypted escrow hash. For every manifest entry it:

1. validates manifest/file checksum and size;
2. writes the object to the empty primary S3 server with SSE-KMS;
3. reads the authoritative new version ID;
4. verifies version-pinned HEAD/GET/checksum/KMS;
5. seals a new upload or variant storage reference; and
6. updates exactly one forced-RLS row under an optimistic old-envelope predicate plus bounded audit.

Any failure rolls back that row, leaves readiness/creation/workers disabled, and records no secret authority.

- [ ] **Step 2: Add a narrow recovery-only storage interface**

Do not expand the normal `UploadStorage` interface or force runtime fakes to
gain restore authority. Define a private `recoveryStorage` interface accepted
only by `RecoveryService`; `s3Storage` satisfies it with:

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

    RestorePending(
        context.Context,
        storageReferenceContext,
        PendingRestoreInput,
    ) ([]byte, error)

    RestoreFinalized(
        context.Context,
        storageReferenceContext,
        RecoveryObjectInput,
    ) ([]byte, error)

    RestoreProcessedVariant(
        context.Context,
        variantStorageReferenceContext,
        RecoveryObjectInput,
    ) ([]byte, error)

The returned byte slice is the new sealed reference. Pending restore reseals the
new provider/bucket/key context and either recreates the captured raw object or
records the valid no-object pending state. Pending policy fields come only from
their actual authority: scope/kind and declared content type come from the
authenticated restored DB row; a present object's content type/checksum/size
come from the authenticated manifest and are recomputed from its bytes; and the
maximum comes from the existing kind policy, not caller input. Pre-finalize rows
do not invent a persisted declared checksum/size. An absent pending object has
empty byte fields; its exact checksum/range constraints arise only when the
unchanged create replay receives the original canonical request and re-mints a
policy. The storage module regenerates exact kind/upload metadata and SSE-KMS,
verifies HEAD version/content/checksum/size/metadata/KMS for present bytes, and
never trusts a free-form manifest map. Finalized/variant restore writes and
pins a new provider version. These methods are available only to the internal
recovery module, never HTTP handlers.

- [ ] **Step 3: Run RED**

    Push-Location services/core
    go test -tags=integration ./internal/uploads -run "TestRecoveryRestore" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 4: Implement restore with dry-run and apply modes**

    $targetLeaseID = [guid]::NewGuid().ToString()
    $dryRunReport = '/evidence/upload-restore-dry-run.json'
    go run ./cmd/upload-recovery restore --mode dry-run --input /recovery/restored --operator-authorization-file /run/secrets/upload_restore_operator_authorization --source-maintenance-epoch-from-manifest --target-lease-id $targetLeaseID --report $dryRunReport
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    $dryRunHash = (Get-FileHash -LiteralPath $dryRunReport -Algorithm SHA256).Hash.ToLowerInvariant()
    go run ./cmd/upload-recovery restore --mode apply --input /recovery/restored --operator-authorization-file /run/secrets/upload_restore_operator_authorization --source-maintenance-epoch-from-manifest --target-lease-id $targetLeaseID --approved-dry-run-sha256 $dryRunHash

Dry-run performs every validation except primary writes and database mutation
under an authenticated strong operator identity, but consumes no two-person
approval. After its report hash is known, the attended operator obtains the
V2-026 approval bound to that hash and refreshes the authorization file with the
approved request ID. Apply consumes that exact approval once and refuses changed
input, stale source epoch, changed manifest/input aggregate hash, wrong target
lease ID, reused approval, or a different report hash. Reports are always
outside the immutable restored input root.

- [ ] **Step 5: Prove idempotent committed retry, concurrent invocation exclusion, wrong old-envelope denial, partial provider write cleanup, audit rollback, and resume after crash**
- [ ] **Step 6: After guarded resume, prove an object-present restored pending upload finalizes through the unchanged production path, while a restored no-object pending upload can only receive a newly minted policy and cannot finalize until valid bytes arrive**
- [ ] **Step 7: Run GREEN and commit**

    git add services/core/internal/uploads services/core/internal/db services/core/cmd/upload-recovery
    git commit -m "feat: restore and reseal V2-029 objects"

### Task 4: Encrypt Backups Into An Independent S3 Target

- [ ] **Step 1: Write failing backup-orchestration tests**

upload-backup.ts executes fixed argv arrays only, scrubs stdout/stderr, verifies each artifact hash, and rejects primary/backup endpoints with the same normalized host, credential identity, or provider-failure-domain marker.

The additive maintenance migration defines one durable source epoch record plus
an exclusive advisory lease. The shared `uploads` maintenance module is consumed
by core and the recovery CLI. Create/finalize/cancel, workers, readiness,
variant authorization/body origin, and recovery all check the same epoch/fence.
The backup orchestrator acquires and renews it before enumeration and holds it
across object export, `pg_dump`, an OpenBao key-rotation freeze/snapshot,
deployment/keyring inventory, manifest finalization, restic verification, and a
final unchanged-epoch check. After successful backup verification, source
cleanup releases the OpenBao rotation freeze, marks the source epoch released, releases its advisory lease, and
resumes guarded runtime. Abort cleanup leaves the source disabled until an
explicit verified release; no process can resume mutations between artifacts.

The source advisory lease does not span a future disaster. The dump captures
the active source epoch. A clean-room target restores that record, acquires a
new target-local exclusive restore lease bound to the captured epoch and
manifest hash, and keeps target runtime disabled until restore completes. Its
guarded resume marks the restored epoch complete and releases only the target
lease.

- [ ] **Step 2: Pin restic 0.18.1 and age 1.3.1 by digest and add backup/restore jobs**
- [ ] **Step 3: Implement the backup sequence**

    node --experimental-strip-types scripts/v2-029/upload-backup.ts create --workdir /recovery/staging --report /evidence/backup-create.json

The fixed sequence, all under that held fence, is:

1. acquire/verify the maintenance epoch, stop signing, wait transfer TTL plus
   skew plus bounded maximum request duration, deny an expired pre-epoch signed
   POST, prove stable pending versions, and drain active leases;
2. `upload-recovery export` of pending/finalized/variant authority;
3. `pg_dump` with a captured snapshot marker and checksum;
4. freeze OpenBao transit-key rotation and save a Raft snapshot with checksum;
5. create a sanitized deployment/image-digest/public-certificate inventory and
   a separately custodian-encrypted escrow of the complete storage-reference
   keyring, then hash both;
6. finalize the canonical manifest and revalidate the unchanged epoch;
7. restic backup to the configured independent private S3 repository;
8. `restic check --read-data-subset=100%`;
9. routine retention bookkeeping without destructive prune;
10. structured secret-free report write only after all commands succeed; and
11. verified source cleanup/release of rotation freeze, epoch, and advisory
    lease.

The target verifier must prove private TLS, bucket privacy, versioning,
repository-prefix least privilege, lifecycle/retention behavior, separate
credentials, and a sanitized offsite VPS/provider-failure-domain distinction.
It also proves the routine writer can delete locks but cannot mass-delete
repository data or delete versions, the primary has no pruner credential, and
the attended pruner cannot permanently delete protected noncurrent versions
inside the recovery window.
The synthetic target proves logic only and cannot close Plan 08's offsite
evidence requirement.

    node --experimental-strip-types scripts/v2-029/upload-backup.ts verify-target --require-offsite-evidence /evidence/offsite-target-evidence.json --report /evidence/backup-target-report.json

- [ ] **Step 4: Implement attended off-primary retention/prune**

    node --experimental-strip-types scripts/v2-029/upload-backup.ts prune --authorization-file /run/secrets/offsite_backup_pruner_authorization --report /evidence/backup-prune.json

The command refuses the production host identity, requires the off-primary
pruner credential and an exact retained-snapshot policy, runs restic forget/
prune, verifies protected noncurrent versions remain recoverable, removes the
credential after use, and emits only a bounded report.

- [ ] **Step 5: Implement the fixed clean-room restore order and retain no restored secrets after the drill**

    node --experimental-strip-types scripts/v2-029/upload-backup.ts drill --clean-room --snapshot-report /evidence/backup-create.json --report /evidence/backup-restore-report.json

The drill restores the restic snapshot in read-only/no-lock mode, starts and
temporarily initializes/unseals an empty OpenBao instance, uses the documented
forced Raft snapshot restore, restarts, and unseals the restored state with the
original custodian-held shares injected only for the attended ceremony. It
verifies the restored transit key, revokes/rotates restored service tokens, and
removes all temporary root/unseal material. It restores Postgres with the
maintenance epoch active, starts an empty SeaweedFS primary with OpenBao
SSE-KMS, verifies/decrypts the escrowed storage-reference keyring, runs
upload-recovery dry-run and approved apply, rotates S3/origin credentials, then
verifies readiness and cache behavior before guarded resume. Any order
deviation, missing key, retained share, or enabled mutation surface fails the
drill.
- [ ] **Step 6: Run the Node tests and synthetic independent-target drill**
- [ ] **Step 7: Commit**

    git add scripts/v2-029 infra/v2-029-upload-evidence
    git commit -m "infra: back up V2-029 to independent S3"

### Task 5: Add Monitoring, Rollback, And Host-Failure Operations

- [ ] Add bounded metrics/alerts for object store unavailable, OpenBao sealed/unavailable, KMS request failures, cache origin failures, backup age/failure, restore drill age/failure, credential expiry/rotation due, lifecycle drift, disk pressure, and single-node host outage.
- [ ] Prove labels exclude endpoints, credentials, keys, object/upload IDs, filenames, checksums, provider replies, and backup paths.
- [ ] Update the incident runbook with sealed-KMS recovery, credential rotation, cache disable/purge, backup failure, host replacement, clean-room restore, validation, and guarded resume commands.
- [ ] Update rollback evidence so rollback preserves primary versioned data, Postgres/audit/idempotency, OpenBao state, and backup history while stopping new create/finalize/workers/cache origin.
- [ ] Commit operational changes.

    git add infra/observability ops/runbooks docs/release/production-readiness/v2-029
    git commit -m "ops: document self-hosted upload recovery"

### Task 6: Prepare The Reopened Plan 08 Evidence Contract

- [ ] Replace Plan 08's AWS account/IAM/KMS/CloudFront/real-staging requirements with the approved provider-neutral Docker release-candidate contract.
- [ ] Keep synthetic unit fixtures distinct, but accept the production-shaped Compose stack only when TLS, deployment-owned file secrets outside the checkout, private networks, real SeaweedFS/OpenBao/ClamAV/Postgres/Nginx, independent backup target, and clean-room restore all pass.
- [ ] Add one release runtime adapter behind the existing RC lifecycle,
  capability, and cache modules. Its `release-up`, `release-capabilities`,
  `release-cache`, and `release-down` commands use the base Compose file only,
  require pre-existing deployment-owned secret files outside the checkout,
  never generate or delete those secrets, and reuse the same deep checks as the
  synthetic adapter. Tests prove the release adapter rejects
  `compose.test.yaml`, generated fixture identities, unresolved secret paths,
  checkout-local secrets, and a non-independent backup target.
- [ ] Extend smoke modes with `upload-kms-outage`, `upload-cache-origin`, `upload-backup-restore`, and `upload-host-recovery` while preserving exact existing `upload-provider-contract`, `upload-scanner-outage`, and `upload-rollback` modes. Remove V2-029's implicit tracked write: require explicit `--expected-fixture` and `--report-file`, add `--expected-result` for frozen semantic comparison, and make `--forbid-repository-write` reject any report path inside the checkout. The frozen comparison permits only the fresh `checked_at` value and external report location to differ; all stable fields, check IDs/results, request/window/environment/actor binding, and referenced artifact identities must match canonical Plan 08 evidence.
- [ ] Extend `scripts/v2-029/upload-rc-artifacts.ts` and its focused tests
  before the live run. The exact accepted external artifact inventory is one
  `candidate-manifest.json`, one `rc-stack-report.json`, one `provider-capabilities.json`, one
  `cache-drill.json`, one `backup-target-report.json`, one `backup-create.json`,
  one `backup-restore-report.json`, seven `smoke-<mode>.json` reports, and one
  `rc-stack-cleanup.json`. Reject every missing, extra, secret-bearing,
  stale-candidate, mutable, or cross-session artifact. A single
  `candidate-manifest.json` binds `verified_implementation_sha=V0`, the
  release-candidate window, every other artifact's SHA-256, and the shared stack
  instance identities. It also records only sanitized booleans proving the
  deployment-secrets root was external, permission-checked, and disjoint from
  the artifact root; it never records the root path, file contents, or secret
  hashes. The manifest does not hash itself. This avoids copying SHA-binding
  fields into every report schema.
- [ ] Run only Plan 13's focused and affected Go, DB, API, security, Compose,
  backup, restore, and artifact-contract verification at this checkpoint.
  Provider/KMS, cache, clean-room restore, and smoke live proofs execute later in
  the one Plan 08 session; Plan 00 performs the full repository gates once.
- [ ] Replace Plan 00's former live-drill block with validation and hash binding
  of Plan 08's retained external artifact root. Production-readiness pack/gate
  generation must run only after that exact artifact inventory passes.
- [ ] Extend the existing `S0` evidence-only allowlist, without broadening it, to
  the verification-command evidence source plus Plan 08/12/13 verification
  files and Plan 00/08/12/13 status documents. Require every other code, config,
  fixture, canonical smoke result, runbook, and tracked evidence input to exist
  already in `V0`; reject a missing command-evidence source or any other
  `V0..S0` path.
- [ ] Teach the packet/ledger tooling to accept only a fresh, non-repository
  external artifact root that is distinct from and neither an ancestor nor a
  descendant of the external deployment-secrets root; hash and list every retained command report
  from that root. The Plan 08 workflow starts from clean tracked implementation
  `V0`, stops the stack in `finally`, proves the deployment secrets were neither
  generated, changed, nor deleted, proves the tracked tree is still byte-for-byte
  clean, writes the candidate manifest only after cleanup, structurally scrubs
  the artifact root with
  `verify-artifact-root --reject-secret-material`, and then retains it for Plan
  00 packing. Frozen Plan 00 and Plan 09 verification never rewrite canonical
  tracked evidence or rerun Docker.
- [ ] Require `verify-artifact-root` at both Plan 08 and the frozen Plan 00
  boundary to receive the deployment-secrets root again, recheck path
  disjointness/externality/permissions without logging secret paths or values,
  and compare those results to the sanitized candidate-manifest booleans.
- [ ] Record exact commands/exits, artifact hashes, image digests, capability
  booleans, backup/restore reports, `V0`, and residual blockers in Plan 13
  evidence.
- [ ] Obtain Luna xhigh reviews split across recovery transaction/storage authority, backup secret/privacy behavior, and operations/evidence. Use Terra for Plan 13 architecture and source authority.
- [ ] Repair confirmed material findings test-first, rerun affected gates, and obtain fresh clean reviews.
- [ ] Mark Plan 13 implementation-complete/review-clean when its focused and
  affected commands and reviews are clean, then commit/push. Leave final
  live-evidence and Plan 00 completion boxes unchecked until Plan 08's exact
  artifact inventory passes. Plan 08 owns the consolidated readiness run and
  later status update; Plan 13 cannot self-complete it.

## Acceptance Criteria

- [ ] Backup data is encrypted by restic and stored on an independently authenticated S3-compatible target outside the production failure domain.
- [ ] Postgres, OpenBao, pending/finalized upload authority, processed variants, sanitized deployment/certificate inventory, and the custodian-encrypted complete storage-reference keyring are all present and hash-bound in the backup; unseal shares and TLS private keys are absent.
- [ ] A clean-room restore writes new provider versions and atomically re-seals exact internal references under forced RLS.
- [ ] Restore cannot run while upload mutation, workers, readiness, or cache origin are enabled.
- [ ] One durable source maintenance epoch and lease spans export, database/OpenBao snapshots, manifest finalization, and restic verification, then releases cleanly; a separate target-local restore lease binds to the captured epoch/manifest and every affected target runtime surface enforces it.
- [ ] V2-033 readiness remains unchanged after restore and returns the original logical checksum/type/size/state.
- [ ] Backup/cache/KMS/storage failures are observable without secret or PII leakage.
- [ ] Plan 08 no longer depends on AWS or fabricated cloud evidence and has complete Docker release-candidate evidence before Plan 09 begins.
- [ ] The single-node deployment makes no zero-downtime or high-availability claim.
