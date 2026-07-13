# V2-029 SeaweedFS OpenBao Release-Candidate Stack Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the archived MinIO/Community-KES evidence dependency with a production-shaped single-node Docker Compose stack using SeaweedFS 4.29 and security-patched OpenBao 2.5.5.

**Architecture:** Reuse the existing V2-029 Postgres, ClamAV, and core integration harness. Run SeaweedFS behind private TLS, back SSE-KMS with an OpenBao transit key, mount credentials/configuration from deployment-owned Compose file secrets outside the checkout, and use a deterministic verifier to prove S3 capabilities instead of trusting product names.

**Tech Stack:** Docker Compose, SeaweedFS 4.29, OpenBao 2.5.5, Postgres 16.8, ClamAV 1.4.5, Go integration tests, Node.js 22.16.0.

---

## Source Inputs

- Approved design: docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md.
- Provider contract: docs/plans/V2-029/V2-029-10-provider-neutral-s3-contract.md.
- Existing harness: infra/v2-029-upload-evidence.
- SeaweedFS SSE-KMS/OpenBao contract: https://github.com/seaweedfs/seaweedfs/wiki/Server-Side-Encryption-SSE-KMS.
- OpenBao production configuration and transit engine documentation.
- OpenBao 2.5.x security release notes: https://openbao.org/community/release-notes/2-5-0/.
- OpenBao mlock-removal guidance: https://openbao.org/docs/rfcs/mlock-removal/.
- Prerequisite: Plan 10 complete and review-clean.

## Foundation Usage Evidence

- V2-001 owns Compose/release evidence conventions.
- V2-004 runtime and Postgres patterns remain unchanged.
- V2-026 owns credentials/capabilities used by core; this stack does not create a new user auth system.
- V2-050 public route and generated-client contracts remain unchanged.
- New foundation introduced: No.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; use Luna xhigh for secrets/TLS/KMS/failure-path review and Terra for architecture/source-authority review before marking this plan complete.

## Owned Files And Directories

- Modify: infra/v2-029-upload-evidence/compose.yaml
- Create: infra/v2-029-upload-evidence/compose.test.yaml
- Create: infra/v2-029-upload-evidence/openbao/openbao.hcl
- Create: infra/v2-029-upload-evidence/openbao/transit-policy.hcl
- Create: infra/v2-029-upload-evidence/openbao/provision-policy.hcl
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

The production-shaped Compose file declares required file-backed secrets whose
source paths are supplied by deployment environment variables as absolute paths
outside the checkout. Plain `docker compose` does not rely on Swarm/external
secret objects:

- upload_s3_credentials
- seaweed_s3_config
- seaweed_tls_cert
- seaweed_tls_key
- internal_ca_cert
- openbao_tls_cert
- openbao_tls_key
- openbao_transit_token
- openbao_provision_token (one-shot provisioning profile only)
- upload_storage_ref_keyring (primary plus every live decrypt-only key)
- postgres_credentials

No secret has a default, committed value, or printed representation. Preflight
rejects repository-relative paths, paths within the checkout, missing files,
weak host permissions, and secret content in rendered Compose/evidence. Shamir
unseal shares are never Compose secrets or resident VPS files. compose.test.yaml
may mount explicitly synthetic generated fixtures under a test-only profile;
its outputs are never accepted as production credentials.

## Tasks

### Task 1: Add A Deterministic Compose Policy Gate

- [x] **Step 1: Write failing Node tests**

The tests load Compose through docker compose config --format json and assert:

    const forbiddenServices = new Set(["minio", "minio-setup", "kes"]);
    const requiredServices = new Set([
      "postgres", "openbao", "seaweed", "clamd", "core-test",
      "storage-provision", "provider-verify",
    ]);

They must also reject unpinned images, published Seaweed/OpenBao/Postgres/ClamAV admin ports, literal secret environment values, host networking, privileged mode, added Linux capabilities, missing health checks, missing resource limits, OpenBao swap access, or non-internal data networks.

Require the Plan 11 storage segmentation: Postgres, ClamAV, `core-test`, and
SeaweedFS join data; SeaweedFS alone also joins KMS; and OpenBao joins KMS only.
The verifier rejects direct core-test access to OpenBao. Plan 12 additively owns
the edge/origin networks and proves Nginx cannot reach data/KMS while the
long-running core cannot reach OpenBao directly.

- [x] **Step 2: Run RED**

    node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs

Expected: FAIL because the new verifier and release-candidate services do not exist.

- [x] **Step 3: Implement upload-rc-stack.ts as a structured JSON/YAML verifier**

The CLI supports:

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --report json

It emits only bounded booleans, service names, image references, and failed rule IDs. It never reads or prints secret contents.

- [x] **Step 4: Run GREEN**
- [x] **Step 5: Commit**

    git add scripts/v2-029/upload-rc-stack.ts scripts/v2-029/upload-rc-stack.test.mjs package.json
    git commit -m "test: gate V2-029 release-candidate topology"

### Task 2: Replace MinIO With Pinned SeaweedFS And OpenBao

- [ ] **Step 1: Resolve and record immutable Linux amd64 image digests**

Resolve current signed/released tags, then use digest-qualified references only:

    docker buildx imagetools inspect chrislusf/seaweedfs:4.29
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    docker buildx imagetools inspect quay.io/openbao/openbao:2.5.5
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    docker buildx imagetools inspect postgres:16.8-alpine
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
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
OpenBao 2.5 has removed `mlock`; do not add the obsolete `disable_mlock`
directive or `IPC_LOCK`. Compose and host preflight instead require zero swap
for the OpenBao cgroup/container and verify it at runtime.

The runtime transit policy permits encrypt/decrypt only for the named V2-029
key paths and denies key creation, rotation, deletion, export, and policy
mutation. A separate short-lived provisioner policy owns enable/create/policy/
token operations and is revoked immediately after bootstrap.

- [ ] **Step 3: Add SeaweedFS single-node configuration**

Run SeaweedFS with persistent data, TLS, IAM enabled, versioning, private bucket policy, and a secret-mounted S3/KMS JSON using OpenBao over HTTPS. The config uses `default_provider=openbao`, `transit_path=transit`, the dedicated least-privilege token, `ca_cert=/run/secrets/internal_ca_cert`, and `tls_skip_verify=false`. Core mounts the same trust bundle through Plan 10's provider-neutral `TLSCAFile` and verifies Seaweed's server name. Tests reject unknown, mismatched, expired, and stale rotated CAs in both core→SeaweedFS and SeaweedFS→OpenBao directions. Disable any provider data-key cache that could allow warm encrypted reads while OpenBao is sealed/unavailable; the verifier proves warm- and cold-path fail-closed behavior.

Configure and mechanically verify a bounded maximum S3 upload request duration
(no more than 15 minutes for this release candidate). A live slow-upload test
must prove the provider terminates an over-duration request and exposes a
bounded active-request/drain signal used by Plan 13; absent evidence blocks the
provider contract.

- [ ] **Step 4: Add health checks and startup ordering**

Production bootstrap is an explicit phased operator workflow implemented as
typed, tested `upload-rc-stack.ts` subcommands with fixed argv and secret-safe
reports:

1. start only OpenBao, initialize it once, and have separate custodians receive
   Shamir shares outside the VPS;
2. unseal OpenBao through attended ephemeral input, use the short-lived
   provisioner credential to create the transit key/policy/runtime token, store
   only the runtime token in the deployment secret path, then revoke the
   provisioner;
3. start SeaweedFS, apply private bucket/versioning/lifecycle and prefix-limited
   service identities idempotently, store the resulting service credential in
   its deployment secret path, and remove all bootstrap artifacts; and
4. start the remaining stack and run capability verification.

`storage-provision` may apply/verify bucket and identity policy only; it cannot
create OpenBao keys with the runtime transit token or print generated secrets.
Plan 11 validates storage through `core-test`; Plan 12 owns the later
long-running dual-listener core/Nginx topology, so this slice does not pretend a
test job is a serving origin.

- [ ] **Step 5: Validate Compose**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --allow-unresolved-deployment-secret-paths --report json

Expected: exit 0 after structural validation without substituting or printing
deployment secrets. Task 3 renders `docker compose config` with generated
out-of-checkout synthetic paths; the production operator preflight renders it
with deployment-owned paths before startup.

- [ ] **Step 6: Commit**

    git add infra/v2-029-upload-evidence scripts/v2-029/upload-rc-stack.ts
    git commit -m "infra: add SeaweedFS OpenBao upload stack"

### Task 3: Provide A Separate Synthetic Test Override

- [ ] **Step 1: Add tests proving compose.test.yaml cannot weaken the base topology outside the test profile**
- [ ] **Step 2: Implement a cross-platform fixture command**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts generate-test-secrets --out $env:TEMP/v2-029-upload-test-secrets

It generates a temporary CA, service certificates, OpenBao bootstrap inputs, S3 credentials, and a complete storage-reference keyring with explicit SYNTHETIC markers. It refuses repository paths and deletes partial output on failure.

- [ ] **Step 3: Configure compose.test.yaml to mount only the generated temporary directory and permit loopback/test HTTP only where Plan 10 explicitly allows it**
- [ ] **Step 4: Run the synthetic stack through the explicit two-phase test bootstrap**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-up --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $env:TEMP/v2-029-upload-test-secrets --report json

The command starts OpenBao alone, performs synthetic-only init/unseal and
provisioning without logging shares/tokens, starts SeaweedFS and applies its
policy, then starts the remaining services with `--wait`. Expected: all required
health checks succeed; no admin port is published. Production evidence must use
the attended external-custodian workflow, never this synthetic bootstrap.

`upload-rc-stack.ts` also owns a fail-closed `test-down` subcommand that stops
the synthetic stack and removes the caller-supplied secrets root, plus a
`verify-artifact-root --reject-secret-material` subcommand that structurally
parses every retained report and rejects credentials, private keys, Shamir
shares, tokens, deployment secret paths, unknown files, or nested secret
directories. Tests prove the secrets root and evidence root must be distinct
non-ancestor paths, cleanup failure is non-zero, and no artifact root is
packable until cleanup and secret-material verification succeed.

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
- [ ] Document that OpenBao unseal shares are held by separate custodians outside the VPS and that sealed KMS behavior blocks affected encrypted storage operations on both warm and cold data-key paths.
- [ ] Run the compose gate, complete integration suite, go test ./... -count=1, repo security/observability gates, and git diff --check.
- [ ] Record exact commands, exits, sanitized artifacts, image digests, capability booleans, reviewed SHA, and blockers in docs/release/production-readiness/v2-029/plan-11-verification.md.
- [ ] Obtain Luna xhigh reviews for secrets/TLS/KMS/policy/failure behavior and Terra architecture/source-authority review.
- [ ] Repair confirmed material findings test-first and rerun fresh verification/reviews.
- [ ] Update Plan 00's ledger, check only verified boxes, commit the status/evidence delta, and push PR #3.

## Acceptance Criteria

- [ ] No active V2-029 Compose or test dependency uses MinIO OSS or Community KES.
- [ ] Every production-shaped image is pinned by digest. This slice makes TLS mandatory and verifies core→SeaweedFS S3 plus SeaweedFS→OpenBao KMS. Plan 12 owns public ingress and Nginx→core variant-origin TLS. Postgres and ClamAV remain unexposed on single-host internal networks, and Plan 11 makes no broader TLS claim for them.
- [ ] Compose contains only required deployment-owned file-secret references; preflight proves the files are outside the checkout with strong permissions, and synthetic credentials are isolated to the test override.
- [ ] SeaweedFS/OpenBao pass the existing S3 adapter without provider-specific application branches.
- [ ] Private bucket, versioning, lifecycle, least privilege, SSE-KMS, KMS outage, and version-pinned operations are mechanically proven.
- [ ] The stack is explicitly single-node and does not claim host-level high availability.
