# V2-029 SeaweedFS OpenBao Release-Candidate Stack Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the archived MinIO/Community-KES evidence dependency with a production-shaped single-node Docker Compose stack using SeaweedFS 4.29 and security-patched OpenBao 2.5.5.

**Architecture:** Reuse the existing V2-029 Postgres, ClamAV, and core integration harness. Run SeaweedFS behind a private Caddy ingress with verified TLS on both hops and an absolute 15-minute request-body timeout, back SSE-KMS with an OpenBao transit key, and keep data, storage-client, storage-origin, KMS, and one-shot storage-bootstrap networks separate. Deployment-owned file secrets live outside the checkout; SeaweedFS renders the unavoidable combined S3 identity/OpenBao configuration only into container tmpfs. A deterministic verifier proves S3 capabilities instead of trusting product names.

**Tech Stack:** Docker Compose, SeaweedFS 4.29, OpenBao 2.5.5, Caddy 2.11.4, Postgres 16.8, ClamAV 1.4.5, AWS SDK for Go v2 standard S3 APIs, Go integration tests, Node.js 22.16.0.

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

## Task 2 Review-Failure Invariant Amendment

The original Task 2 file inventory and topology below were stale. The active
implementation does **not** use Nginx, does **not** attach storage ingress or
provider verification to the Postgres/ClamAV data network, and does **not**
persist a combined provider configuration. This amendment is authoritative for
Task 2 and must be enforced by executable tests rather than treated as a later
documentation cleanup.

- Caddy is the private storage ingress. Its only networks are
  `storage-client` and `storage-origin`; SeaweedFS owns `storage-origin` plus
  `kms`; OpenBao owns only `kms`; `core-test` owns `data` plus
  `storage-client`; and `provider-verify` owns only `storage-client`.
  `storage-bootstrap` remains an isolated one-shot network shared only by
  `seaweed-bootstrap` and `storage-provision`. Each sensitive network uses an
  exact service allowlist so adding a new member fails the Compose gate.
- Provider-neutral bucket state (private ACL, no public bucket policy,
  versioning, lifecycle) is applied through standard S3 APIs by the Go
  `storagebootstrap` package. SeaweedFS-specific static identity and OpenBao
  provider configuration are rendered from separate authoritative file secrets
  into container tmpfs by the deployment adapter.
- Production SeaweedFS must mount `upload_provider_environment` because its
  renderer consumes that secret. One shared exact service-secret inventory
  includes every required service, including the zero-secret `clamd` service
  and isolated `seaweed-bootstrap`; the Compose verifier rejects missing and
  extra mounts. Executable consumer-to-mount checks collect literal
  `/run/secrets/*` references from Compose commands and environments plus every
  associated launcher, configuration, renderer, and Postgres init script, then
  prove exact equality with both mounted secrets and the shared inventory.
- Every production operator command uses one typed, secret-safe preflight. The
  preflight derives the exact secret inventory for that phase, rejects missing
  or non-regular files, resolves real paths to reject symlink escape/checkout
  containment, enforces strong POSIX file and output-parent permissions where
  the host exposes POSIX mode semantics, and performs a real Compose render
  without reporting secret paths. Compose rendering and every later operator
  Docker subprocess share one sanitized deployment-tool environment containing
  only an explicit system allowlist plus exact preflight overrides; unrelated
  caller variables and secrets are never inherited. An absent output authority
  is returned as the canonical `realpath(parent) + basename`, and both the
  Compose secret-file override and controller persistence use only that returned
  path. An ancestor symlink may resolve to a secure parent outside the checkout,
  while any resolution into the checkout remains rejected. Windows-only/synthetic behavior is deferred
  to Task 3 and cannot be cited as production weak-permission evidence.
  `start-openbao` additionally verifies the running OpenBao container has zero
  swap after startup.
- OpenBao runtime-token creation uses the 2.5.x token-accessor API as a recovery
  boundary. The operator records a root-authorized baseline of accessors before
  creation, lists the post-create accessor set, looks up only newly observed
  accessors, and accepts a runtime response only when its accessor matches the
  exact role path, policy, orphan flag, bounded TTL, and a random per-run
  non-secret operation ID stored in the API's `data.meta` shape. The operation
  ID travels with attended authority through stdin only, so the fixed Docker
  argv remains unchanged. Concurrent same-role accessors bearing another
  operation ID are unrelated and are never cleanup targets; malformed authority
  claiming the current operation fails closed and is deterministically revoked
  before root authority may be released. If the create response
  is malformed or lost, every exact-match new accessor is revoked by accessor.
  The initial root is retained whenever provisioner or runtime cleanup is
  uncertain; it is revoked only after all created authority is either safely
  persisted or deterministically revoked. Tokens and accessors never enter
  argv, phase reports, or retained output.
- OpenBao lease expectations are one executable contract, not a unit-test
  fixture. Production `openbao.hcl` declares a 30-day (`720h`) maximum lease,
  the runtime role and token request that same bound, and the TypeScript
  classifier consumes the corresponding centralized duration/seconds
  constants. The 15-minute provisioner remains separately bounded. A pinned
  OpenBao 2.5.5 live contract probe creates and looks up both token kinds and
  feeds the real `auth/token/lookup-accessor` JSON to the production classifier,
  so a mock cannot silently encode impossible TTL or response-shape behavior.
- Every accessor whose real lookup metadata carries the current operation ID
  is a deterministic rollback target even when another authority field is
  malformed. Accessors for another operation are unrelated and are never
  revoked; diff-only accessors with an unreadable/unknown operation binding are
  also never revoked. The initial root may be revoked only after every provably
  current-operation target has been revoked successfully; incomplete lookup or
  cleanup retains root authority and fails closed.
- Token-create response provenance is independent of list-diff provenance. The
  parsed accessor returned by the provisioner/runtime token-create response is
  owned by the current attended operation and is always a deterministic
  rollback target when later reconciliation fails, even if its lookup metadata
  is missing, malformed, or names another operation. Newly listed diff-only
  accessors remain rollback targets only when authoritative lookup metadata
  binds them to the current operation; concurrent or unknown diff-only
  accessors are never revoked. Adversarial provisioner and runtime controller
  tests must exercise response-ownership disagreement, concurrent accessors,
  cleanup failure, and the rule that initial root revocation follows only
  proven cleanup of every response-owned/current-operation target.
- The Caddy healthcheck is an executable pinned-image contract, not a source
  string assertion. The exact rendered Compose probe must use only tooling
  present in `caddy:2.11.4-alpine`, perform private-CA and `storage-ingress`
  server-name verification, succeed with the intended CA/certificate, and fail
  with an unrelated CA or wrong server identity. The Compose verifier and a
  pinned-container regression jointly reject drift to unsupported or
  verification-bypassing probe flags.
- Caddy upstream failures expose one bounded non-sensitive operational signal
  without enabling request access logs. Pinned-image live regression starts a
  failing upstream, sends request-path, query, Authorization, Cookie, and
  signed-header sentinels, then scans container logs: a fixed failure marker
  must be present while every sentinel is absent. The Caddy config verifier
  enforces the supported logger/filter contract that produces this signal and
  rejects raw request-context logging.
- Atomic authority persistence requires the canonical preflight output path,
  fsyncs the file and containing directory on POSIX where supported, and removes
  a linked target if a later persistence step throws. The OpenBao controller
  independently removes any partial target before revoking the runtime accessor
  and records partial-target removal failure as an explicit failed phase.
- Attended stdin is read as at most 64 KiB plus one detection byte; the process
  never buffers an unbounded file descriptor. Storage credentials are persisted
  only after standard-S3 provisioning has succeeded and the bootstrap
  SeaweedFS container has stopped and been removed.
- The neutral shell libraries under `infra/v2-029-upload-evidence/lib` own both
  bounded single-line file-secret parsing and strict provider-environment
  parsing. Both the Go/core test launcher and SeaweedFS renderer use the same
  provider-environment parser, and tests cover duplicate, unknown, missing, and
  empty keys through both consumers.

Task 2 therefore owns the following implementation surfaces:

- `infra/v2-029-upload-evidence/compose.yaml`, `core.Dockerfile`,
  `run-core-tests.sh`, `lib/*`, `openbao/*`, `seaweed/*`,
  `storage-ingress/Caddyfile`, and the Postgres init script;
- `scripts/v2-029/upload-rc-caddy.ts`, `upload-rc-contract.ts`,
  `upload-rc-process.ts`, `upload-rc-report.ts`, `upload-rc-secrets.ts`,
  `upload-rc-preflight.ts`, `upload-rc-operator.ts`, `upload-rc-stack.ts`, and
  their focused tests, including the pinned Caddy and OpenBao contract tests; and
- `services/core/internal/uploads/storagebootstrap/*` plus the thin
  `services/core/cmd/upload-storage-provision` command.

`compose.test.yaml`, synthetic fixture generation, live KMS/S3 capability
evidence, and public edge/origin behavior remain Tasks 3, 4, and 12 respectively.

## Task 3 Synthetic-Authority Invariant Amendment

Task 3's short command examples were ambiguous about authority ownership and
omitted the report-file arguments already consumed by Plans 00 and 12. The
following contract is authoritative and keeps the synthetic path mechanically
separate from Task 2's production attended workflow:

- `generate-test-secrets` creates only static synthetic fixtures: a temporary
  CA and SAN-bound service certificates, explicitly SYNTHETIC-marked Postgres
  and S3 credentials, provider environment, a complete synthetic
  storage-reference keyring, and a non-secret OpenBao init-parameter manifest.
  It does not pre-create an OpenBao root token, unseal share, provisioner token,
  or runtime transit token.
- `test-up` accepts either a fresh empty caller root (and invokes the same
  generator) or a complete validated generated root. It initializes OpenBao
  only after the isolated synthetic project starts, keeps init/unseal/root
  authority in bounded process memory, reuses the Task 2 OpenBao provisioning
  controller to create and persist only the runtime transit token, and never
  writes attended authority to reports or argv.
- The generated S3 credential is deliberately consumed by a synthetic-only
  storage bootstrap path. The synthetic controller never calls Task 2's
  production storage-credential generator/persistence controller, so the
  production refuse-overwrite and persist-after-bootstrap invariants remain
  unchanged.
- `compose.test.yaml` may replace only top-level secret source files with exact
  files below `ZAPNA_V2_029_TEST_SECRETS_ROOT`. It may not alter production
  services, images, commands, privileges, ports, health checks, resource
  limits, networks, volumes, restart behavior, or security options. Test
  commands always use the `synthetic-test` profile and a path-derived synthetic
  Compose project name, so they cannot address the production project.
- `test-up` must run the shared structured base-plus-override renderer and the
  exact additive-only/secret-root policy against the caller-supplied Compose
  paths before its first lifecycle Docker command. Any render or policy failure
  produces a bounded failed preflight report and calls no lifecycle Docker
  runner. The policy implementation is shared with `verify-compose`; lifecycle
  code may not duplicate or weaken it.
- That shared lifecycle preflight includes the complete production Compose
  security policy for both the rendered base and merged models, not only the
  two override-difference rules. Unsafe base topology—including published admin
  ports, unpinned images, host/shared network namespaces, privileged services,
  added capabilities, literal secret environment, missing health checks or
  limits, and forbidden network membership—must fail before snapshots are
  written and before any lifecycle Docker runner call. The policy rules live in
  one reusable module consumed by both `verify-compose` and synthetic
  lifecycle code.
- `test-up` additionally accepts the production base only from the canonical,
  regular, non-symlink repository path
  `infra/v2-029-upload-evidence/compose.yaml`. A caller-controlled copy cannot
  become base authority even when it passes the broad policy: command,
  entrypoint, bind-mount, or other non-secret structural drift in an alternate
  base path fails the bounded preflight and invokes no lifecycle Docker runner.
  The canonical base and merged render still run through the shared Task 2
  policy before freeze; path authority is an additional boundary, not a
  substitute for structured verification.
- A successful render freezes the exact verified base and merged topology into
  private, bounded, refuse-overwrite snapshots plus an exact-schema SHA-256
  integrity manifest below the validated synthetic authority root. Rendered
  secret paths make these files secret-adjacent: they never enter reports,
  artifacts, logs, or argv except as the private Compose `-f` authority, and
  they must be regular non-symlink files with strong permissions. Every
  `test-up` lifecycle and rollback Docker command executes the frozen merged
  snapshot, never a mutable caller Compose path. Source-file mutation after
  verification therefore cannot change executed topology.
- The shared renderer must apply the exact path-derived synthetic Compose
  project identity while producing both frozen models, and the verifier must
  prove that each model's top-level project plus every named network, volume,
  and secret is bound exactly to that synthetic identity. Passing
  `--project-name` only when executing an already rendered snapshot is not an
  isolation boundary: any production-prefixed explicit resource name in a
  frozen model is a failed preflight, invokes no lifecycle Docker command, and
  must never be accepted for `test-up`, rollback, or `test-down`.
- `test-down` never evaluates or passes a caller-supplied test override to
  Docker. It tears down the path-derived isolated project through the
  integrity-validated frozen base snapshot only, using the same synthetic
  secret environment. When no snapshot exists, cleanup may use only a freshly
  exact-validated safe base cleanup authority and may never pass the mutable
  caller path directly. Snapshot and manifest authority is deleted only after
  successful down as part of the validated root removal. This cleanup-only
  boundary cannot execute drifted override or base behavior and does not strand
  an already-started project merely because either caller file changed after
  `test-up`.
- Snapshot hashes prove accidental integrity, not caller authenticity. Every
  authority reload must therefore parse both frozen models again, rerun the
  same shared full base/merged policy and rendered-topology invariants, and
  re-prove the exact path-derived project binding. Every named network, volume,
  and secret must be non-external and exactly synthetic-owned. The base cleanup
  model additionally forbids explicit container names, executable lifecycle
  hooks, writable or checkout-external bind mounts, and malformed mount or
  command shapes. A self-consistent forged snapshot plus recomputed manifest
  that violates any of these rules invokes no Docker runner and retains the
  root for investigation.
- Every generated fixture marker carries a random, non-secret 128-bit synthetic
  instance ID formatted exactly as `syn-` plus 32 lowercase hexadecimal
  characters. The same ID is copied through the
  shared report builder into the `test-up` and `test-down` reports. It does not
  encode a path, credential, or other authority. Fixture validation rejects a
  missing or malformed ID, report schemas allow no extra fields, and artifact
  verification requires the two report IDs to be valid and equal so reports
  from distinct fixture roots cannot be mixed.
- The downstream command contract is `test-up ... --report-file <external
  rc-stack-report.json>` and `test-down ... --remove-secrets --report-file
  <external rc-stack-cleanup.json>`. Both report parents and the secrets root
  must be canonical, outside the checkout, and distinct non-ancestor paths.
  Reports use the existing bounded operator-report schema and refuse overwrite.
- `verify-artifact-root --reject-secret-material` initially accepts exactly the
  Task 3 stack and cleanup report schemas. It rejects missing cleanup success,
  unknown files, directories, symlinks, secret-shaped fields or values, and
  deployment paths. Later plans must extend the exact filename/schema allowlist
  when they add new retained evidence; broad globs are forbidden.
- Portable certificate creation is owned by the cross-platform Node command
  through a pinned open-source library. No host shell or host OpenSSL executable
  is part of the fixture contract.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [x] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; use Luna xhigh for secrets/TLS/KMS/failure-path review and Terra for architecture/source-authority review before marking this plan complete.

## Owned Files And Directories

- Modify: .gitleaksignore (exact historical finding fingerprints only)
- Modify: infra/v2-029-upload-evidence/compose.yaml
- Create: infra/v2-029-upload-evidence/compose.test.yaml
- Create: infra/v2-029-upload-evidence/openbao/openbao.hcl
- Create: infra/v2-029-upload-evidence/openbao/transit-policy.hcl
- Create: infra/v2-029-upload-evidence/openbao/provision-policy.hcl
- Create: infra/v2-029-upload-evidence/seaweed/README.md
- Create: infra/v2-029-upload-evidence/seaweed/prepare-data.sh
- Create: infra/v2-029-upload-evidence/storage-ingress/Caddyfile
- Create: infra/v2-029-upload-evidence/storage-ingress/run-unprivileged.sh
- Create: infra/v2-029-upload-evidence/lib/file-secret.lib
- Create: infra/v2-029-upload-evidence/lib/provider-environment.lib
- Create: infra/v2-029-upload-evidence/run-core-tests.sh
- Create: infra/v2-029-upload-evidence/run-s3-tests.sh
- Modify: infra/v2-029-upload-evidence/core.Dockerfile
- Delete from active composition: MinIO and minio-setup services; historical evidence documents remain immutable
- Create: scripts/v2-029/upload-rc-stack.ts
- Create: scripts/v2-029/upload-rc-stack.test.mjs
- Create: scripts/v2-029/upload-rc-artifacts.ts
- Create: scripts/v2-029/upload-rc-compose-policy.ts
- Create: scripts/v2-029/upload-rc-compose-render.ts
- Create: scripts/v2-029/upload-rc-compose.ts
- Create: scripts/v2-029/upload-rc-contract.ts
- Create: scripts/v2-029/upload-rc-external-paths.ts
- Create: scripts/v2-029/upload-rc-openbao.ts
- Create: scripts/v2-029/upload-rc-operator.ts
- Create: scripts/v2-029/upload-rc-preflight.ts
- Create: scripts/v2-029/upload-rc-process.ts
- Create: scripts/v2-029/upload-rc-report.ts
- Create: scripts/v2-029/upload-rc-secrets.ts
- Create: scripts/v2-029/upload-rc-synthetic-authority.ts
- Create: scripts/v2-029/upload-rc-synthetic-compose.ts
- Create: scripts/v2-029/upload-rc-synthetic-contract.ts
- Create: scripts/v2-029/upload-rc-synthetic.ts
- Create: scripts/v2-029/upload-rc-synthetic.test.mjs
- Create: scripts/v2-029/upload-rc-helpers.test.mjs
- Create: scripts/v2-029/upload-rc-operator.test.mjs
- Create: scripts/v2-029/upload-rc-preflight.test.mjs
- Modify: scripts/launch/smoke.ts
- Modify: scripts/launch/smoke.test.mjs
- Modify: package.json
- Modify: pnpm-lock.yaml
- Modify: services/core/internal/uploads/storage_s3_integration_test.go
- Create: services/core/internal/safefile/open.go
- Create: services/core/internal/safefile/open_test.go
- Modify: services/core/cmd/core/upload_public_postgres_integration_test.go
- Create: docs/release/production-readiness/v2-029/self-hosted-s3-provisioning.md
- Create after completion: docs/release/production-readiness/v2-029/plan-11-verification.md

## Secret Contract

The production-shaped Compose file declares required file-backed secrets whose
source paths are supplied by deployment environment variables as absolute paths
outside the checkout. Plain `docker compose` does not rely on Swarm/external
secret objects:

- upload_s3_credentials
- upload_provider_environment
- seaweed_tls_cert
- seaweed_tls_key
- storage_ingress_tls_cert
- storage_ingress_tls_key
- internal_ca_cert
- openbao_tls_cert
- openbao_tls_key
- openbao_transit_token
- upload_storage_ref_keyring (primary plus every live decrypt-only key)
- postgres_password
- postgres_app_password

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

Require the amended Plan 11 storage segmentation above. In particular,
Postgres and ClamAV join `data`; `core-test` joins `data` and `storage-client`;
provider verification has no database credential or data-network reach; Caddy
bridges only `storage-client` and `storage-origin`; SeaweedFS bridges only
`storage-origin` and `kms`; and OpenBao joins `kms` only. Plan 12 additively
owns the public edge/origin topology and proves its long-running core cannot
reach OpenBao directly.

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

- [x] **Step 1: Resolve and record immutable Linux amd64 image digests**

Resolve current signed/released tags, then use digest-qualified references only:

    docker buildx imagetools inspect chrislusf/seaweedfs:4.29
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    docker buildx imagetools inspect quay.io/openbao/openbao:2.5.5
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    docker buildx imagetools inspect postgres:16.8-alpine
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    docker buildx imagetools inspect clamav/clamav:1.4.5

The committed Compose file must contain tag@sha256 references; the verifier rejects tags without digests.

- [x] **Step 2: Add production OpenBao configuration**

openbao.hcl must define persistent integrated storage, TLS, no UI publication,
and a declarative `audit "file" "zapna-v2-029"` stanza writing redacted
(`log_raw = "false"`) events to the persistent OpenBao audit volume:

    storage "raft" {
      path    = "/openbao/file"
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

The pinned image owns `/openbao/file` and `/openbao/logs`; the integrated raft
volume and redacted audit volume use those writable non-root mount targets.

Initialization is an attended OpenBao-native ceremony outside the operator CLI:
Shamir shares and the initial root token must be PGP-encrypted to separate
custodians. The CLI never captures, persists, or prints initialization output;
it accepts unseal shares and the initial root token only through bounded stdin
for the one provisioning run.

The runtime transit policy permits encrypt/decrypt only for the named V2-029
key paths and denies key creation, rotation, deletion, export, and policy
mutation. A separate short-lived provisioner policy owns enable/create/policy/
token operations and is revoked immediately after bootstrap.

- [x] **Step 3: Add SeaweedFS single-node configuration**

Run SeaweedFS with persistent data, TLS, IAM enabled, versioning, private bucket policy, and a secret-mounted S3/KMS JSON using OpenBao over HTTPS. The config uses `default_provider=openbao`, `transit_path=transit`, the dedicated least-privilege token, `ca_cert=/run/secrets/internal_ca_cert`, and `tls_skip_verify=false`. Core mounts the same trust bundle through Plan 10's provider-neutral `TLSCAFile` and verifies Seaweed's server name. Tests reject unknown, mismatched, expired, and stale rotated CAs in both core→SeaweedFS and SeaweedFS→OpenBao directions. Disable any provider data-key cache that could allow warm encrypted reads while OpenBao is sealed/unavailable; the verifier proves warm- and cold-path fail-closed behavior.

Configure and mechanically verify a bounded maximum S3 upload request duration
(no more than 15 minutes for this release candidate). A live slow-upload test
must prove the provider terminates an over-duration request and exposes a
bounded active-request/drain signal used by Plan 13; absent evidence blocks the
provider contract.

The private Caddy ingress rejects
`X-Amz-Server-Side-Encryption-Bucket-Key-Enabled` before proxying so callers
cannot request bucket-key reuse. SeaweedFS 4.29's OpenBao provider performs the
per-object transit operation without relying on its parsed but unused cache
fields; the configuration does not claim those fields as a cache control.
Lifecycle configuration aborts incomplete raw/variant multipart uploads after
one day and expires noncurrent raw/variant versions after a bounded 30-day
recovery window.

- [x] **Step 4: Add health checks and startup ordering**

Production bootstrap is an explicit phased operator workflow implemented as
typed, tested `upload-rc-stack.ts` subcommands with fixed argv and secret-safe
reports:

1. start only OpenBao, initialize it once, and have separate custodians receive
   Shamir shares outside the VPS;
2. unseal OpenBao through attended ephemeral input, use a 15-minute provisioner
   to create the transit key, runtime policy, orphan runtime-token role, and
   runtime token, revoke the provisioner with the still-ephemeral root, store
   only the runtime token, and then revoke the initial root;
3. refuse authority overwrite, stop/remove any production storage volume
   owners, start IAM-disabled `seaweed-bootstrap` only on the isolated internal
   bootstrap network with verified private TLS, apply private bucket ACL,
   versioning, lifecycle, and the static prefix-limited identity idempotently
   through standard S3 APIs, stop/remove bootstrap, store only the generated S3
   credential, and only then start production SeaweedFS plus Caddy; and
4. start the remaining stack and run capability verification.

`storage-provision` may apply/verify bucket and identity policy only; it cannot
create OpenBao keys with the runtime transit token or print generated secrets.
Plan 11 validates storage through `core-test`; Plan 12 owns the later
long-running dual-listener core/Nginx topology, so this slice does not pretend a
test job is a serving origin.

- [x] **Step 5: Validate Compose**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --allow-unresolved-deployment-secret-paths --report json

Expected: exit 0 after structural validation without substituting or printing
deployment secrets. Task 3 renders `docker compose config` with generated
out-of-checkout synthetic paths; the production operator preflight renders it
with deployment-owned paths before startup.

- [x] **Step 6: Commit**

    git add infra/v2-029-upload-evidence scripts/v2-029/upload-rc-stack.ts
    git commit -m "infra: add SeaweedFS OpenBao upload stack"

### Task 3: Provide A Separate Synthetic Test Override

- [x] **Step 1: Add tests proving compose.test.yaml cannot weaken the base topology outside the test profile**
- [x] **Step 2: Implement a cross-platform fixture command**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts generate-test-secrets --out $env:TEMP/v2-029-upload-test-secrets

It generates a temporary CA, service certificates, a non-secret OpenBao init
parameter manifest, S3 credentials, Postgres credentials, and a complete
storage-reference keyring with explicit SYNTHETIC markers. It does not generate
OpenBao unseal/root/runtime authority. It refuses repository paths and deletes
partial output on failure.

- [x] **Step 3: Configure compose.test.yaml to replace only secret sources with exact files below the generated temporary directory**
- [x] **Step 4: Run the synthetic stack through the explicit two-phase test bootstrap**

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-up --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $env:TEMP/v2-029-upload-test-secrets --report-file $env:TEMP/v2-029-upload-test-artifacts/rc-stack-report.json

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

    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-down --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $env:TEMP/v2-029-upload-test-secrets --remove-secrets --report-file $env:TEMP/v2-029-upload-test-artifacts/rc-stack-cleanup.json

- [x] **Step 5: Commit**

    git add infra/v2-029-upload-evidence/compose.test.yaml scripts/v2-029/upload-rc-stack.ts scripts/v2-029/upload-rc-stack.test.mjs
    git commit -m "test: isolate V2-029 synthetic stack secrets"

### Task 4: Prove The Complete S3/KMS Capability Contract

#### Authorized SeaweedFS POST-policy patch amendment (2026-07-14)

Independent source review and the first live capability run proved that
SeaweedFS 4.29, 4.39, and current upstream authorize browser POST policy
signatures against `Write:<bucket>` before considering the already validated
object key. That behavior rejects this plan's required prefix-limited runtime
identity. Granting bucket-wide `Write` remains forbidden.

Task 4 therefore owns one bounded Apache-2.0 source patch based on exact
SeaweedFS 4.29 commit `1355c7a102194d6c461baf090eff50367b575afb`.
The handler passes its already expanded and normalized bucket/object values to
both SigV4 and SigV2 policy-signature authorization. Each path verifies the
signature first, then authorizes `ACTION_WRITE` against that exact object. It
must not reparse a second key, change the application adapter, or add a
provider-specific application branch. Focused upstream-package tests prove an
allowed raw prefix, denied sibling prefix, bad signature, `${filename}`
expansion, existing bucket-wide compatibility, and SSE-KMS POST behavior.

The first patched live run then proved a second pinned-upstream defect: the
SeaweedFS POST policy handler writes directly through `putToFiler`, bypassing
the PUT handler's Enabled/Suspended/default versioning state machine. Two POSTs
therefore overwrite one `null` version, making a supposedly version-pinned
reference alias newer bytes. This is a Task 4 production-safety failure, not an
application-adapter concern. The same bounded patch must extract one shared
`putObjectByVersioningState` boundary used by PUT and POST. It reuses the
existing `putVersionedObject`, `putSuspendedVersioningObject`, and regular
`putToFiler` paths and receives the logical object size/precomputed lifecycle
TTL so a POST never uses multipart `Content-Length`.

Executable upstream/live coverage must prove that two enabled-bucket POSTs to
one key return distinct non-empty, non-`null` versions and checksums; current
HEAD/GET returns the second object while historical version-pinned HEAD/GET
returns the first; a wrong version fails; version-pinned deletion leaves the
current version intact; a never-configured bucket retains ordinary overwrite
behavior; SSE-KMS checksum and key authority survive the versioned POST path;
and the suspended branch remains unchanged. The patch-source pattern test is
only a guardrail and does not replace those behavior tests.

The pinned upstream package must include executable dispatch/behavior tests
for all three shared-helper branches. In particular, the never-configured
default branch must overwrite the canonical object without returning a version
ID, and the suspended branch must reuse the existing null-version write path
without returning a version ID; enabled coverage remains mandatory. The image
build gate must name and execute these exact upstream tests so a source-pattern
match cannot make an unexercised provider binary releasable.

The maintainable build surface is exactly
`infra/v2-029-upload-evidence/seaweed-patched`. It contains the small patch,
Dockerfile, Apache-2.0/source provenance, and concrete upstream removal/rebase
criteria; it does not vendor a full fork. The Dockerfile uses a digest-pinned
frontend, digest-pinned Go 1.25 builder, checksum-pinned source archive,
upstream `go.sum` verification, no package installation, focused source tests,
and the accepted digest-pinned 4.29 runtime base. Only `/usr/bin/weed` is
replaced.

Because this single-node release candidate deliberately does not push an
external registry artifact, Compose may use exactly the local image tag
`zapna/seaweedfs:4.29-postpolicy-auth-v1` for `seaweed` and
`seaweed-bootstrap`; every other production-shaped image remains
`tag@sha256`. The Compose gate permits that exception only with the exact
source-build context, the pinned upstream commit's exact
`SOURCE_DATE_EPOCH=1779774085`, and BuildKit default provenance disabled.
Two direct no-source-change builds must return one exact image ID. Docker
Compose 5.1 nevertheless emits variable manifest-list identities for cached
builds through exporter attestation metadata, so a Compose manifest-list ID is
not accepted as the sole content authority. `test-up` builds the image before either Seaweed service
starts and proves the bootstrap and runtime containers use the resulting local
`sha256:` image ID. `test-capabilities` rebuilds, verifies image labels, and
requires the rebuilt tag and running Seaweed container to expose the same exact
`/usr/bin/weed` SHA-256 while recording both image IDs. Source, patch,
Dockerfile, label, or running-binary drift fails closed.

The bounded provider capability artifact additionally records the exact source
commit/archive hash, patch hash, Dockerfile hash, builder/runtime base refs, and
rebuilt/running image IDs plus the bound `weed` binary SHA-256. It contains no build paths, logs, downloaded source, or mutable
tags other than the fixed local contract name.

- [x] **Step 1: Amend and test the retained capability-evidence contract**

The authoritative operator command is:

    corepack pnpm v2-029:upload-rc-stack -- test-capabilities --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root <external-synthetic-root> --stack-report-file <external-artifact-root>/rc-stack-report.json --report-file <external-artifact-root>/provider-capabilities.json

`test-capabilities` must reuse the Task 3 synthetic target, sanitized
environment, frozen Compose authority, project identity, topology snapshot,
instance binding, report writer, and artifact policy. It validates that the
stack report is successful and carries the same exact `synthetic_instance_id`
as the validated fixture root, then executes the existing `core-test` service
from the frozen merged snapshot. It never executes mutable caller Compose
paths. Caller environment values outside the shared allowlist are not inherited.

The capability report is a bounded exact-schema document that refuses
overwrite. It contains only schema version, the synthetic instance ID, start
and finish timestamps, exact capability rule IDs with boolean outcomes, exact
pinned image references/digests, and exact command exits. Raw child output,
credentials, tokens, paths, queries, object keys, request data, and
secret-shaped values are forbidden. The artifact verifier extends its exact
allowlist by exactly `provider-capabilities.json`; broad globs remain forbidden.

Node RED tests must cover exact argv and target selection, caller-environment
sanitization, report schema and refusal to overwrite, secret-shaped output
rejection, wrong instance, frozen-authority drift, no-Docker preflight failure,
provider-outage failure, and unconditional provider recovery.

- [x] **Step 2: Extend the live provider-neutral integration seams test-first**

Add one small shared `services/core/internal/testsupport/providerfixture`
package for exact endpoint/bucket/KMS/CA loading plus a verified TLS HTTP
client. The three live constructors in
`storage_s3_integration_test.go`,
`stock_sheet_source_postgres_integration_test.go`, and
`upload_public_postgres_integration_test.go` must use
`ZAPNA_TEST_S3_CA_FILE`/`TLSCAFile`; MinIO-era insecure-endpoint allowance is
removed. Presigned POST uses that verified client rather than
`http.DefaultClient`.

Integration tests prove real presigned POST constraints, anonymous denial,
wrong-prefix denial, bucket-key form-field denial, version IDs,
version-pinned HEAD/GET/delete, checksum preservation, lifecycle
configuration/provenance, observed SSE-KMS key authority, and fail-closed
behavior plus recovery while OpenBao is unavailable. Browser POST must enforce
the bucket-key field as well as the SSE-KMS header. Caddy must preserve `Host`
for SigV4. The application adapter stays provider-neutral; no SeaweedFS or
provider-name branch is permitted.

Use the existing `storagebootstrap` standard-S3 verifier as the authority for
private ACL, versioning, and lifecycle. Do not grant the runtime storage
identity bucket administration or list permissions merely to collect evidence.
Preserve the exact SeaweedFS 4.29 private-ACL compatibility already accepted by
Task 2.

KMS outage evidence uses provider pause/unpause or network isolation and always
recovers in a `finally` path. No OpenBao root token or unseal share is persisted
for this drill. An affected warm read and a cold write/read must fail closed
within bounded timeouts and then recover.

- [x] **Step 3: Prove bounded slow-upload drain behavior through the production mechanism**

Add only a private storage-client-facing, bounded, non-sensitive active-request
and drain signal. Evidence must observe in-flight requests above zero, terminate
the provider at the configured request-body bound of at most 15 minutes, and
then observe zero. A shorter test bound is acceptable only when it uses the
same production mechanism and configuration path and the test mechanically
proves its equivalence to the production bound. Otherwise the final live gate
runs the real bound. This evidence is owned here and is not deferred to Plan
13.

- [x] **Step 4: Run focused RED then GREEN against the frozen synthetic stack**

`core-test` already prepends `go test -tags=integration`; arguments therefore
start with package paths. The focused command target is:

    ./internal/uploads ./cmd/core -run "TestS3StorageIntegration|TestReadyStockSheetSourcePostgresS3Integration|TestUploadPromotedRegressionsCrossPublicHTTPAndPostgres" -count=1

The capability runner must reuse Task 3's path-hashed synthetic Compose project,
sanitized environment, exact frozen authority, and instance binding. It must not
invoke `TestUploadPublicBoundary`, which does not exist.

- [x] **Step 5: Run the complete live release-candidate gate**

Start a fresh synthetic stack with `test-up`, run `test-capabilities`, then run
the existing ClamAV, Postgres, worker, upload-storage, ready-stock-sheet, and
public-boundary integration suite. In particular,
`TestReadyStockSheetSourcePostgresS3Integration` must execute without a skip.
Run `test-down --remove-secrets`, verify the exact artifact root, and prove zero
residual containers, networks, volumes, or synthetic secret root. Also run the
affected/full Go tests as proportionate, repository lint, typecheck, V2-029
security and observability gates, both base and base-plus-test Compose gates,
the Caddy gate, shell syntax checks, and `git diff --check`.

Expected: PASS with real SeaweedFS, OpenBao, ClamAV, and Postgres, plus exact
sanitized retained evidence and no teardown residue.

- [x] **Step 6: Commit**

    git add services/core/internal/uploads/storage_s3_integration_test.go services/core/cmd/core/upload_public_postgres_integration_test.go infra/v2-029-upload-evidence scripts/v2-029
    git commit -m "test: verify self-hosted S3 KMS contract"

### Task 5: Document Provisioning And Complete The Slice

Attended OpenBao controller invariant: once bounded stdin has supplied a root
authority, both initial provisioning and rotation must establish the shared
threshold-unseal/root-finalization path before repeating filesystem authority
checks. A preflight-to-controller race may still fail the absent/current-file
check, but it must also attempt bounded root self-revocation and report any
uncertainty; no attended-root path may return directly from a filesystem
recheck.

- [x] Replace AWS IAM/KMS/CloudFront terminology in the provisioning document with S3 service identities, OpenBao transit policy, private TLS endpoint, versioning, lifecycle, rotation, monitoring, and single-node limitations.
- [x] Document that OpenBao unseal shares are held by separate custodians outside the VPS and that sealed KMS behavior blocks affected encrypted storage operations on both warm and cold data-key paths.
- [x] Run the compose gate, complete integration suite, go test ./... -count=1, repo security/observability gates, and git diff --check.
- [x] Record exact commands, exits, sanitized artifacts, image digests, capability booleans, reviewed SHA, and blockers in docs/release/production-readiness/v2-029/plan-11-verification.md.
- [x] Obtain Luna xhigh reviews for secrets/TLS/KMS/policy/failure behavior and Terra architecture/source-authority review.
- [x] Repair confirmed material findings test-first and rerun fresh verification/reviews.
- [x] Update Plan 00's ledger and check only verified boxes. The scoped status/evidence commit and push are the orchestration owner's immediate mechanical handoff; PR #3 remains draft until the full V2-029 gate.

## V2-004 Migration Credential Preflight Ownership Decision

V2-029 owns the production deployment preflight in:

- `scripts/v2-029/upload-rc-preflight.ts`
- `scripts/v2-029/upload-rc-preflight.test.mjs`

The reviewed base is
`56768a6d9f083856ebf7c8268f8af26c46a4cd1b`. The immutable source SHA is
`8aebbd8b7bd7442df681bb9c16c27739d35ddf9e`; both owned files are
byte-identical from that source through the reviewed base. The complete
credential-distinctness change is
`4cda549faa06292a94c3d62330bed0fb39bc1809`.

Only `start-stack` compares exactly `postgres_password`,
`postgres_app_password`, and `postgres_migrator_password`. It first validates
and canonicalizes each required secret path, rejects duplicate canonical paths,
then reads only those three validated canonical paths using the bounded
32-to-128-character credential syntax and rejects duplicate values before the
Compose runner. Secret values are not printed, returned from the preflight
interface, hashed, cached, persisted, placed in reports or environments, or
resolved through a fallback. All other phase inventories remain exact.

The focused cloud command was:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && node --experimental-strip-types --test scripts/v2-029/upload-rc-preflight.test.mjs"
```

It exited `0`: 11 tests passed, 0 failed, and 0 were skipped. Independent
same-path and same-value fixtures each rejected before Compose and each proved
that the Compose runner was not called.

An independent GPT-5.6 Sol reviewer performed the Luna-role forensic review at
`xhigh`, read-only, against the reviewed base and immutable source. It reported
no P0-P3 findings and required no resolution:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

This decision prohibits credential fallback or reuse and does not authorize a
preflight refactor, router change, Compose-policy change, or production
readiness claim.

## Acceptance Criteria

- [x] No active V2-029 Compose or test dependency uses MinIO OSS or Community KES.
- [x] Every registry-sourced production image is pinned as `tag@digest`. The sole authorized local image is `zapna/seaweedfs:4.29-postpolicy-auth-v1`, whose exact source commit/archive, digest-pinned builder and runtime base, patch, Dockerfile, labels, rebuilt binary, and running binary are content-bound by the Compose, provenance, and live capability gates. This slice makes TLS mandatory and verifies core-to-SeaweedFS S3 plus SeaweedFS-to-OpenBao KMS. Plan 12 owns public ingress and Nginx-to-core variant-origin TLS. Postgres and ClamAV remain unexposed on single-host internal networks, and Plan 11 makes no broader TLS claim for them.
- [x] Compose contains only required deployment-owned file-secret references; preflight proves the files are outside the checkout with strong permissions, and synthetic credentials are isolated to the test override.
- [x] SeaweedFS/OpenBao pass the existing S3 adapter without provider-specific application branches.
- [x] Private bucket, versioning, lifecycle, least privilege, SSE-KMS, KMS outage, and version-pinned operations are mechanically proven.
- [x] The stack is explicitly single-node and does not claim host-level high availability.
