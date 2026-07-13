# V2-029 Independent Backup Restore And Operations Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Back up V2-029 to an independent S3-compatible target, prove clean-room restoration despite provider-local version IDs, and replace AWS-specific Plan 08 blockers with production-shaped Docker release-candidate evidence.

**Architecture:** A maintenance-only Go recovery command exports live upload/variant objects through the existing storage seam and restores them through narrowly scoped restore methods that re-seal new provider version IDs atomically. Restic 0.18.1 encrypts the object export, Postgres dump, OpenBao snapshot, and manifest into an independent S3-compatible repository. Plan 08 consumes the resulting operational, rollback, monitoring, and restore evidence before Plan 09 freezes the candidate.

**Tech Stack:** Go 1.26.4, Postgres 16.8, OpenBao 2.5.4, SeaweedFS 4.29, restic 0.18.1, Docker Compose, Node.js readiness/evidence gates.

---

## Source Inputs

- Approved self-hosted design and Plans 10 through 12.
- Existing storage-reference keyring/inventory and V2-004 forced-RLS transaction helpers.
- Existing Plan 08 observability, privacy, smoke, rollback, and evidence tooling.
- Existing Plan 09 frozen-candidate procedure.
- Prerequisites: Plans 10, 11, and 12 complete and review-clean.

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
- [ ] Use Luna xhigh for recovery transactionality, storage authority, backup privacy, and hostile failure review; use Terra for architecture, source authority, and production readiness.

## Owned Files And Directories

- Modify: services/core/internal/uploads/storage.go
- Modify: services/core/internal/uploads/storage_s3.go
- Modify: services/core/internal/uploads/storage_s3_test.go
- Create: services/core/internal/uploads/recovery.go
- Create: services/core/internal/uploads/recovery_test.go
- Create: services/core/internal/uploads/recovery_postgres_integration_test.go
- Modify: services/core/internal/uploads/postgres_store.go
- Modify: services/core/internal/db/queries/v2_029_uploads.sql
- Regenerate: services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go
- Create: services/core/cmd/upload-recovery/main.go
- Create: services/core/cmd/upload-recovery/main_test.go
- Modify: services/core/cmd/core/main.go only for maintenance-state validation shared with the CLI
- Create: scripts/v2-029/upload-backup.ts
- Create: scripts/v2-029/upload-backup.test.mjs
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
- Create: docs/release/production-readiness/v2-029/backup-restore-drill.md
- Modify: docs/release/production-readiness/v2-029/rollback-drill.md
- Modify: docs/plans/V2-029/V2-029-08-observability-privacy-rollback-evidence.md
- Modify: docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md
- Create after completion: docs/release/production-readiness/v2-029/plan-13-verification.md

## Independent Backup Credential Contract

- backup-maintainer credentials have repository-prefix-scoped list/read/write/delete authority required for restic locks, snapshots, retention, and prune, but no bucket administration or access outside the V2-029 repository prefix.
- restore-reader credentials use restic read-only/no-lock mode and cannot write/delete the repository or access the primary object store.
- the production core cannot access the backup target.
- the backup job receives read-only primary object access and backup-maintainer access.
- the restore job receives restore-reader access and maintenance-only primary restore access.
- repository password, credentials, OpenBao snapshot material, and unseal shares are separate Docker secrets and never enter logs or evidence.

## Tasks

### Task 1: Define A Canonical Recovery Manifest

- [ ] **Step 1: Write failing manifest tests**

The JSON manifest is versioned, sorted, and free of raw provider authority:

    type RecoveryManifest struct {
        Version        int              `json:"version"`
        CreatedAt      time.Time        `json:"created_at"`
        SourceSpec     string           `json:"source_spec"`
        Objects        []RecoveryObject `json:"objects"`
        DatabaseSHA256 string           `json:"database_sha256"`
        OpenBaoSHA256  string           `json:"openbao_sha256"`
    }

    type RecoveryObject struct {
        LogicalID  string `json:"logical_id"`
        Kind       string `json:"kind"`
        Variant    string `json:"variant,omitempty"`
        SHA256     string `json:"sha256"`
        SizeBytes  int64  `json:"size_bytes"`
        BackupPath string `json:"backup_path"`
    }

LogicalID and BackupPath are deterministic domain-separated hashes, not upload IDs, tenant IDs, object keys, filenames, public refs, or provider version IDs. The manifest rejects duplicates, unknown kinds, wrong hash/size, traversal, unsorted entries, trailing JSON, and mismatched aggregate counts.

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

Export selects live finalized stock/image uploads and complete processed variants only. It authenticates every sealed reference against its exact persisted context, performs exact-version bounded reads, recomputes SHA-256/size/type, and writes deterministic files to an empty output directory. Unknown/tampered/missing references fail the entire export; no partial manifest is published.

- [ ] **Step 2: Run RED**

    Push-Location services/core
    go test -tags=integration ./internal/uploads -run "TestRecoveryExport" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Implement Export on a RecoveryService that accepts existing store/storage interfaces and an io/filesystem adapter private to the command**
- [ ] **Step 4: Add the upload-recovery export command**

    go run ./cmd/upload-recovery export --database-url-file /run/secrets/postgres_credentials --output /recovery/staging --maintenance-proof /run/secrets/upload_maintenance_proof

The command refuses a non-empty output directory, active upload guards/workers, missing maintenance proof, stdout manifest output, or an output path outside its configured root.

- [ ] **Step 5: Run GREEN and privacy tests**
- [ ] **Step 6: Commit**

    git add services/core/internal/uploads services/core/cmd/upload-recovery
    git commit -m "feat: export V2-029 recovery objects"

### Task 3: Restore And Re-Seal New Provider Versions

- [ ] **Step 1: Add failing clean-room restore tests**

Restore starts from a restored Postgres dump whose sealed references point to the old provider. For every manifest entry it:

1. validates manifest/file checksum and size;
2. writes the object to the empty primary S3 server with SSE-KMS;
3. reads the authoritative new version ID;
4. verifies version-pinned HEAD/GET/checksum/KMS;
5. seals a new upload or variant storage reference; and
6. updates exactly one forced-RLS row under an optimistic old-envelope predicate plus bounded audit.

Any failure rolls back that row, leaves readiness/creation/workers disabled, and records no secret authority.

- [ ] **Step 2: Add narrow storage methods**

    RestoreFinalized(
        context.Context,
        storageReferenceContext,
        io.Reader,
        int64,
        string,
        string,
    ) ([]byte, error)

    RestoreProcessedVariant(
        context.Context,
        variantStorageReferenceContext,
        io.Reader,
        int64,
        string,
        string,
    ) ([]byte, error)

The returned byte slice is the new sealed reference. These methods are available only to the internal recovery module, never HTTP handlers.

- [ ] **Step 3: Run RED**

    Push-Location services/core
    go test -tags=integration ./internal/uploads -run "TestRecoveryRestore" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 4: Implement restore with dry-run and apply modes**

    go run ./cmd/upload-recovery restore --mode dry-run --input /recovery/restored --maintenance-proof /run/secrets/upload_maintenance_proof
    go run ./cmd/upload-recovery restore --mode apply --input /recovery/restored --maintenance-proof /run/secrets/upload_maintenance_proof

Dry-run performs every validation except primary writes and database mutation. Apply requires an exact dry-run artifact hash and refuses changed input.

- [ ] **Step 5: Prove idempotent committed retry, concurrent invocation exclusion, wrong old-envelope denial, partial provider write cleanup, audit rollback, and resume after crash**
- [ ] **Step 6: Run GREEN and commit**

    git add services/core/internal/uploads services/core/internal/db services/core/cmd/upload-recovery
    git commit -m "feat: restore and reseal V2-029 objects"

### Task 4: Encrypt Backups Into An Independent S3 Target

- [ ] **Step 1: Write failing backup-orchestration tests**

upload-backup.ts executes fixed argv arrays only, scrubs stdout/stderr, verifies each artifact hash, and rejects primary/backup endpoints with the same normalized host, credential identity, or provider-failure-domain marker.

- [ ] **Step 2: Pin restic 0.18.1 by digest and add backup/restore jobs**
- [ ] **Step 3: Implement the backup sequence**

    node --experimental-strip-types scripts/v2-029/upload-backup.ts create --workdir /recovery/staging --report /evidence/backup-create.json

The fixed sequence is:

1. upload-recovery export;
2. pg_dump with checksum;
3. bao operator raft snapshot save with checksum;
4. canonical manifest finalization;
5. restic backup to s3:https://independent-backup.example/zapna-v2-029;
6. restic check --read-data-subset=100%;
7. retention application with daily/weekly/monthly policy; and
8. structured secret-free report write only after all commands succeed.

- [ ] **Step 4: Implement the fixed clean-room restore order and retain no restored secrets after the drill**

The drill restores the restic snapshot in read-only/no-lock mode, initializes an empty OpenBao instance, restores and verifies its integrated-storage snapshot, restores the Postgres dump with upload guards/worker/readiness/cache-origin disabled, starts an empty SeaweedFS primary with OpenBao SSE-KMS, runs upload-recovery dry-run and apply, then verifies readiness and cache behavior before guarded resume. Any order deviation or enabled mutation surface fails the drill.
- [ ] **Step 5: Run the Node tests and synthetic independent-target drill**
- [ ] **Step 6: Commit**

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

### Task 6: Complete Plan 08 With Release-Candidate Evidence

- [ ] Replace Plan 08's AWS account/IAM/KMS/CloudFront/real-staging requirements with the approved provider-neutral Docker release-candidate contract.
- [ ] Keep synthetic unit fixtures distinct, but accept the production-shaped Compose stack only when TLS, external secrets, private networks, real SeaweedFS/OpenBao/ClamAV/Postgres/Nginx, independent backup target, and clean-room restore all pass.
- [ ] Extend smoke modes with upload-kms-outage, upload-cache-origin, upload-backup-restore, and upload-host-recovery while preserving provider-contract, scanner-outage, and rollback modes.
- [ ] Run full Go, DB, API, observability, security, Compose, KMS, cache, backup, restore, and readiness gates.
- [ ] Record exact commands/exits, artifact hashes, image digests, capability booleans, backup/restore reports, reviewed SHA, and residual blockers in Plan 08 and Plan 13 evidence.
- [ ] Obtain Luna xhigh reviews split across recovery transaction/storage authority, backup secret/privacy behavior, and operations/evidence. Use Terra for architecture, source authority, and Plan 08 slice readiness.
- [ ] Repair confirmed material findings test-first, rerun all affected/full gates, and obtain fresh clean reviews.
- [ ] Mark Plan 13 and then Plan 08 complete only when all required commands have exit 0. Update Plan 00's ledger in a scoped status commit and push PR #3.

## Acceptance Criteria

- [ ] Backup data is encrypted by restic and stored on an independently authenticated S3-compatible target outside the production failure domain.
- [ ] Postgres, OpenBao, finalized upload objects, and processed variants are all present and hash-bound in the backup.
- [ ] A clean-room restore writes new provider versions and atomically re-seals exact internal references under forced RLS.
- [ ] Restore cannot run while upload mutation, workers, readiness, or cache origin are enabled.
- [ ] V2-033 readiness remains unchanged after restore and returns the original logical checksum/type/size/state.
- [ ] Backup/cache/KMS/storage failures are observable without secret or PII leakage.
- [ ] Plan 08 no longer depends on AWS or fabricated cloud evidence and has complete Docker release-candidate evidence before Plan 09 begins.
- [ ] The single-node deployment makes no zero-downtime or high-availability claim.
