# V2-029 SeaweedFS OpenBao Release-Candidate Stack Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the archived MinIO/Community-KES evidence dependency with a production-shaped single-node Docker Compose stack using SeaweedFS 4.29 and OpenBao 2.5.4.

**Architecture:** Reuse the existing V2-029 Postgres, ClamAV, and core integration harness. Run SeaweedFS behind private TLS, back SSE-KMS with an OpenBao transit key, mount all credentials/configuration as Docker secrets, and use a deterministic verifier to prove S3 capabilities instead of trusting product names.

**Tech Stack:** Docker Compose, SeaweedFS 4.29, OpenBao 2.5.4, Postgres 16.8, ClamAV 1.4.5, Go integration tests, Node.js 22.16.0.

---

## Source Inputs

- Approved design: docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md.
- Provider contract: docs/plans/V2-029/V2-029-10-provider-neutral-s3-contract.md.
- Existing harness: infra/v2-029-upload-evidence.
- SeaweedFS SSE-KMS/OpenBao contract: https://github.com/seaweedfs/seaweedfs/wiki/Server-Side-Encryption-SSE-KMS.
- OpenBao production configuration and transit engine documentation.
- Prerequisite: Plan 10 complete and review-clean.

## Foundation Usage Evidence

- V2-001 owns Compose/release evidence conventions.
- V2-004 runtime and Postgres patterns remain unchanged.
- V2-026 owns credentials/capabilities used by core; this stack does not create a new user auth system.
- V2-050 public route and generated-client contracts remain unchanged.
- New foundation introduced: No.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Use Luna xhigh for secrets/TLS/KMS/failure-path review and Terra for architecture/source-authority review.

## Owned Files And Directories

- Modify: infra/v2-029-upload-evidence/compose.yaml
- Create: infra/v2-029-upload-evidence/compose.test.yaml
- Create: infra/v2-029-upload-evidence/openbao/openbao.hcl
- Create: infra/v2-029-upload-evidence/openbao/transit-policy.hcl
- Create: infra/v2-029-upload-evidence/seaweed/README.md
- Create: infra/v2-029-upload-evidence/nginx/internal-ca/README.md
- Modify: infra/v2-029-upload-evidence/core.Dockerfile
- Delete from active composition: MinIO and minio-setup services; historical evidence documents remain immutable
- Create: scripts/v2-029/upload-rc-stack.ts
- Create: scripts/v2-029/upload-rc-stack.test.mjs
- Modify: scripts/launch/smoke.ts
- Modify: scripts/launch/smoke.test.mjs
- Modify: package.json
- Modify: services/core/internal/uploads/storage_s3_integration_test.go
- Modify: services/core/cmd/core/upload_public_postgres_integration_test.go
- Create: docs/release/production-readiness/v2-029/self-hosted-s3-provisioning.md
- Create after completion: docs/release/production-readiness/v2-029/plan-11-verification.md

## Secret Contract

The production-shaped compose file declares external secrets only:

- upload_s3_credentials
- seaweed_s3_config
- seaweed_tls_cert
- seaweed_tls_key
- internal_ca_cert
- openbao_tls_cert
- openbao_tls_key
- openbao_transit_token
- openbao_unseal_material_reference
- upload_storage_ref_primary
- postgres_credentials

No secret has a default, committed value, or printed representation. compose.test.yaml may mount explicitly synthetic generated fixtures under a test-only profile; its outputs are never accepted as production credentials.

## Tasks

### Task 1: Add A Deterministic Compose Policy Gate

- [ ] **Step 1: Write failing Node tests**

The tests load Compose through docker compose config --format json and assert:

    const forbiddenServices = new Set(["minio", "minio-setup", "kes"]);
    const requiredServices = new Set([
      "postgres", "openbao", "seaweed", "clamd", "core-test",
      "storage-provision", "provider-verify",
    ]);

They must also reject unpinned images, published Seaweed/OpenBao/Postgres/ClamAV admin ports, literal secret environment values, host networking, privileged mode, missing health checks, missing resource limits, or non-internal data networks.

- [ ] **Step 2: Run RED**

    node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs

Expected: FAIL because the new verifier and release-candidate services do not exist.

- [ ] **Step 3: Implement upload-rc-stack.ts as a structured JSON/YAML verifier**

The CLI supports:

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --report json

It emits only bounded booleans, service names, image references, and failed rule IDs. It never reads or prints secret contents.

- [ ] **Step 4: Run GREEN**
- [ ] **Step 5: Commit**

    git add scripts/v2-029/upload-rc-stack.ts scripts/v2-029/upload-rc-stack.test.mjs package.json
    git commit -m "test: gate V2-029 release-candidate topology"

### Task 2: Replace MinIO With Pinned SeaweedFS And OpenBao

- [ ] **Step 1: Resolve and record immutable Linux amd64 image digests**

Resolve current signed/released tags, then use digest-qualified references only:

    docker buildx imagetools inspect chrislusf/seaweedfs:4.29
    docker buildx imagetools inspect quay.io/openbao/openbao:2.5.4
    docker buildx imagetools inspect postgres:16.8-alpine
    docker buildx imagetools inspect clamav/clamav:1.4.5

The committed Compose file must contain tag@sha256 references; the verifier rejects tags without digests.

- [ ] **Step 2: Add production OpenBao configuration**

openbao.hcl must define persistent integrated storage, TLS, no UI publication, and audit-capable file output:

    storage "raft" {
      path    = "/openbao/data"
      node_id = "zapna-v2-029-single-node"
    }

    listener "tcp" {
      address            = "0.0.0.0:8200"
      cluster_address    = "0.0.0.0:8201"
      tls_cert_file      = "/run/secrets/openbao_tls_cert"
      tls_key_file       = "/run/secrets/openbao_tls_key"
      tls_client_ca_file = "/run/secrets/internal_ca_cert"
    }

    api_addr     = "https://openbao:8200"
    cluster_addr = "https://openbao:8201"
    disable_mlock = false

The transit policy permits encrypt/decrypt only for the named V2-029 key paths and denies key deletion/export.

- [ ] **Step 3: Add SeaweedFS single-node configuration**

Run SeaweedFS with persistent data, TLS, IAM enabled, versioning, private bucket policy, and a secret-mounted S3/KMS JSON using OpenBao over HTTPS. The config uses default_provider openbao, transit_path transit, and the dedicated least-privilege token.

- [ ] **Step 4: Add health checks and startup ordering**

OpenBao must be initialized and unsealed by an explicit operator bootstrap outside Compose auto-start. storage-provision waits for unsealed OpenBao and healthy SeaweedFS, creates the transit key and private bucket, enables versioning/lifecycle rules, and installs prefix-limited service identities idempotently.

- [ ] **Step 5: Validate Compose**

    docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet
    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --report json

Expected: both commands exit 0.

- [ ] **Step 6: Commit**

    git add infra/v2-029-upload-evidence scripts/v2-029/upload-rc-stack.ts
    git commit -m "infra: add SeaweedFS OpenBao upload stack"

### Task 3: Provide A Separate Synthetic Test Override

- [ ] **Step 1: Add tests proving compose.test.yaml cannot weaken the base topology outside the test profile**
- [ ] **Step 2: Implement a cross-platform fixture command**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts generate-test-secrets --out $env:TEMP/v2-029-upload-test-secrets

It generates a temporary CA, service certificates, OpenBao bootstrap inputs, S3 credentials, and storage-reference keys with explicit SYNTHETIC markers. It refuses repository paths and deletes partial output on failure.

- [ ] **Step 3: Configure compose.test.yaml to mount only the generated temporary directory and permit loopback/test HTTP only where Plan 10 explicitly allows it**
- [ ] **Step 4: Run the synthetic stack**

    docker compose -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.test.yaml up -d --wait

Expected: all required health checks succeed; no admin port is published.

- [ ] **Step 5: Commit**

    git add infra/v2-029-upload-evidence/compose.test.yaml scripts/v2-029/upload-rc-stack.ts scripts/v2-029/upload-rc-stack.test.mjs
    git commit -m "test: isolate V2-029 synthetic stack secrets"

### Task 4: Prove The Complete S3/KMS Capability Contract

- [ ] **Step 1: Extend integration tests before changing fixtures**

Tests must prove real presigned POST constraints, anonymous denial, wrong-prefix denial, version IDs, version-pinned HEAD/GET/delete, checksum preservation, lifecycle configuration, SSE-KMS observed key authority, and failure when OpenBao is sealed or unavailable.

- [ ] **Step 2: Run RED against the incomplete stack**

    docker compose -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.test.yaml run --rm core-test go test -tags=integration ./internal/uploads ./cmd/core -run "TestS3StorageIntegration|TestUploadPublicBoundary" -count=1

- [ ] **Step 3: Complete SeaweedFS policies/configuration until the unchanged S3 adapter passes without provider branches**
- [ ] **Step 4: Run GREEN and the existing ClamAV/Postgres worker suite**

    docker compose -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.test.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs ./cmd/core -count=1

Expected: PASS with real SeaweedFS, OpenBao, ClamAV, and Postgres.

- [ ] **Step 5: Add provider-verify output containing only booleans, rule IDs, image digests, timestamps, and command exits**
- [ ] **Step 6: Commit**

    git add services/core/internal/uploads/storage_s3_integration_test.go services/core/cmd/core/upload_public_postgres_integration_test.go infra/v2-029-upload-evidence scripts/v2-029
    git commit -m "test: verify self-hosted S3 KMS contract"

### Task 5: Document Provisioning And Complete The Slice

- [ ] Replace AWS IAM/KMS/CloudFront terminology in the provisioning document with S3 service identities, OpenBao transit policy, private TLS endpoint, versioning, lifecycle, rotation, monitoring, and single-node limitations.
- [ ] Document that OpenBao unseal shares are held by separate custodians outside the VPS and that sealed KMS behavior blocks only affected upload storage operations.
- [ ] Run the compose gate, complete integration suite, go test ./... -count=1, repo security/observability gates, and git diff --check.
- [ ] Record exact commands, exits, sanitized artifacts, image digests, capability booleans, reviewed SHA, and blockers in docs/release/production-readiness/v2-029/plan-11-verification.md.
- [ ] Obtain Luna xhigh reviews for secrets/TLS/KMS/policy/failure behavior and Terra architecture/source-authority review.
- [ ] Repair confirmed material findings test-first and rerun fresh verification/reviews.
- [ ] Update Plan 00's ledger, check only verified boxes, commit the status/evidence delta, and push PR #3.

## Acceptance Criteria

- [ ] No active V2-029 Compose or test dependency uses MinIO OSS or Community KES.
- [ ] Every production-shaped image is pinned by digest and every data/control interface is private TLS.
- [ ] Compose contains secret references only; synthetic credentials are isolated to the test override.
- [ ] SeaweedFS/OpenBao pass the existing S3 adapter without provider-specific application branches.
- [ ] Private bucket, versioning, lifecycle, least privilege, SSE-KMS, KMS outage, and version-pinned operations are mechanically proven.
- [ ] The stack is explicitly single-node and does not claim host-level high availability.
