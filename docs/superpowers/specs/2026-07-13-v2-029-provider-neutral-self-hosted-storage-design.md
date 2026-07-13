# V2-029 Provider-Neutral Self-Hosted Storage Design

**Date:** 2026-07-13
**Status:** Approved design; implementation Plans 10 through 13 created
**Owning product slice:** V2-029 Phase 1 Stock Sheet And Product Image Upload

## Purpose

Replace V2-029's AWS-only production assumptions with a maintainable,
provider-neutral, self-hosted S3 contract. The first tested deployment is a
single-node Docker Compose release candidate using actively maintained open
source components.

This is an amendment to the existing V2-029 implementation, not a rewrite. The
accepted upload domain, HTTP routes, Postgres/RLS model, idempotency, audit,
ClamAV scanning, image normalization, worker fencing, storage-reference
envelope, OpenAPI contracts, generated client, observability, and evidence
gates remain the foundation.

## Approved Decisions

- Deployment is provider-neutral and self-hosted. Hostinger VPS is the first
  target, but no Hostinger-specific behavior enters application code.
- Phase 1 is intentionally single-node and therefore has a documented host
  failure availability limitation.
- Production object encryption is backed by a separately operated self-hosted
  KMS. Key material is not stored in Compose files or application settings.
- Processed image variants use a caching layer with authenticated private
  origin access from the first release.
- Disaster-recovery data is written to an independent S3-compatible backup
  target outside the production VPS and provider failure domain.
- The application contract remains portable across conforming S3-compatible
  servers.
- The pinned open-source release-candidate deployment uses SeaweedFS,
  OpenBao, and Nginx. Archived MinIO OSS and deprecated Community KES are not
  production dependencies.

## Foundation Usage Evidence

- Foundation owner for API/runtime/RLS: V2-004. Existing transaction, RLS,
  idempotency, worker, and HTTP server patterns are extended.
- Foundation owner for auth/capability/audit: V2-026. No parallel role,
  capability, service-token, or audit system is introduced.
- Foundation owner for OpenAPI/generated clients: V2-050. Existing route and
  generated-client gates remain authoritative.
- Foundation owner for release evidence/gates: V2-001 and the existing V2-029
  production-readiness tooling.
- V2-048 remains forbidden as a Phase 1 dependency.
- No generic upload manager, public raw bucket, customer upload scope, POS/ERP
  integration, local agent, Frappe-family runtime, or parallel foundation is
  introduced.

## Alternatives Considered

### 1. SeaweedFS, OpenBao, and Nginx

Selected. SeaweedFS is actively maintained under Apache-2.0, has a supported
single-node Docker mode, implements the S3 operations V2-029 uses, and supports
SSE-KMS through OpenBao/Vault. OpenBao is maintained under MPL-2.0 and owns the
transit encryption keys. Nginx provides an established open-source cache.

The comparatively recent SeaweedFS SSE-KMS and lifecycle implementations are
treated as capabilities that must pass Zapna's hostile integration contract,
not as claims accepted from documentation.

### 2. Ceph RGW and OpenBao

Rejected for the first single-node deployment. Ceph RGW has mature S3 and
Vault-backed SSE-KMS support, but the operational and resource footprint is
disproportionate for a single Hostinger VPS. The provider-neutral contract
keeps Ceph RGW available as a later adapter target without application
redesign.

### 3. Application-managed object encryption over a lighter store

Rejected. Browser-direct presigned uploads would require a client encryption
protocol or an application upload relay. Either choice would broaden Zapna's
cryptographic and large-body handling surface and duplicate behavior already
provided by a conforming S3 server.

### 4. MinIO OSS and Community KES

Rejected for production. The MinIO OSS repository was archived on 2026-04-25,
and Community KES was deprecated in 2025. Pinning unmaintained security-critical
components would violate the repository's long-term-maintainability rule.

## Module Design

### Existing upload storage seam

`internal/uploads.UploadStorage` remains the single interface used by upload
creation, finalize, processing, cancellation, and cleanup. The existing AWS SDK
for Go v2 remains an S3 protocol client; it is not evidence of an AWS deployment
dependency.

The S3 adapter owns:

- endpoint and addressing-mode validation;
- presigned POST constraints;
- version-pinned HEAD, GET, PUT, and delete behavior;
- SSE-KMS request and observed-response validation;
- checksum and metadata validation;
- sealed storage-reference handling; and
- processed-variant storage and version-pinned origin reads.

Provider-specific conditionals must not appear in handlers, workers, or domain
policy. Compatibility differences stay private to the S3 adapter and its
configuration policy.

### Provider capability policy

The AWS-only `S3StorageConfig` validation is generalized into one provider-
neutral S3 deployment policy. Its interface declares only facts callers need:

- signing region;
- private bucket;
- HTTPS endpoint;
- virtual-hosted or path-style addressing;
- external KMS key reference;
- raw and processed prefixes;
- transfer expiry; and
- public cache base URL.

Production configuration requires an explicit HTTPS endpoint, valid TLS trust,
private networking, and an explicitly selected addressing mode. Query strings,
userinfo, fragments, loopback public origins, insecure TLS bypass, and implicit
anonymous access fail closed. HTTP is permitted only in unit-test storage
adapters. The Docker release candidate requires verified TLS at ingress,
core-to-S3, S3-to-OpenBao, and Nginx-to-variant-origin. This amendment does not claim
Postgres/ClamAV TLS; those services remain unexposed on single-host internal
networks.

Provider acceptance is behavioral. A release candidate must prove:

- presigned POST policy enforcement for exact key, content type, content
  length, checksum, upload metadata, and SSE-KMS key;
- non-empty authoritative version IDs;
- version-pinned HEAD, GET, and delete;
- checksum preservation;
- private bucket policy and denied anonymous reads;
- bucket versioning;
- lifecycle rules for abandoned and noncurrent objects;
- SSE-KMS backed by the configured OpenBao key; and
- least-privilege denial outside the allowed bucket and prefixes.

### V2-033 safe stock-sheet byte handle

V2-029 publishes one in-process, provider-neutral service method for V2-033 to
open a clean ready stock sheet. It returns the existing
`StockSheetReadiness` metadata plus a bounded exact-version stream that
verifies size and SHA-256 while being consumed. It exposes no endpoint, bucket,
object key, provider version ID, storage-reference envelope, credential, or
signed URL.

The byte-handle implementation reuses the same forced-RLS readiness decision
and `UploadStorage.OpenFinalized` path as V2-029 workers. V2-033 owns its
narrow consumer interface and supplies an adapter over this service; it must
not create an S3 client or duplicate V2-029 state checks. This closes the
existing V2-033 Plan 09 dependency without changing V2-033's parser, staging,
route, or DTO contracts.

### Variant-origin module

A new deep module inside `internal/uploads` owns the complete processed-variant
read decision. It does not create a second storage abstraction. Through a small
interface it:

1. resolves an opaque `safe_public_ref`;
2. checks upload kind, tenant lineage, scan-clean state, processing completion,
   non-deleted/non-quarantined state, and the public-variant guard;
3. resolves the authoritative immutable variant identity;
4. opens the exact object version through `UploadStorage`; and
5. returns bounded content metadata and a stream with safe cache directives.

The HTTP adapter exposes only this module's result to the private origin route.
Unit and integration tests exercise the module interface rather than copying
guard, database, or object-key logic into Nginx configuration.

## Release-Candidate Topology

The production-like Compose stack contains pinned image digests for:

- Zapna core public/internal listeners;
- Postgres 16;
- SeaweedFS single-node object storage;
- OpenBao with persistent integrated storage;
- ClamAV `clamd` plus controlled signature updates;
- Nginx cache and TLS ingress;
- provisioning/verification jobs; and
- backup and restore-verification jobs.

One long-running core service owns separate public and private listener
configurations from the existing runtime composition; it does not duplicate
workers or domain services. Nginx proxies ordinary API traffic without caching
to the public listener and uses the private mTLS listener only for variant
authorization/body routes. `core-test` is verification-only.

Only Nginx's TLS ingress is public. Postgres, SeaweedFS, OpenBao, ClamAV, and
the Zapna variant origin are attached only to internal Docker networks. Admin
interfaces are not published. Containers run without unnecessary privileges,
with read-only root filesystems where supported, bounded resources, health
checks, restart policies, persistent named volumes, and explicit dependency
health conditions.

Networks are segmented rather than flat: Nginx has edge/origin access, core has
origin/data access, Postgres and ClamAV are data-only, SeaweedFS bridges data to
the KMS network, and OpenBao is KMS-only. Nginx cannot reach storage/KMS and
core cannot bypass SeaweedFS to call OpenBao.

Repository Compose files contain secret *references* only. Plain single-node
Docker Compose mounts required deployment-owned secret files from absolute
paths outside the checkout; preflight rejects missing files, repository paths,
weak host permissions, and secret values in rendered configuration or evidence.
Those mounted files provide S3 service credentials, OpenBao service
credentials, TLS keys, the complete storage-reference keyring, database
credentials, and backup credentials. Synthetic generated fixtures are confined
to the test-only override and are rejected as production release evidence.

## Encryption And Key Management

SeaweedFS uses S3-compatible SSE-KMS semantics backed by the OpenBao transit
engine. Zapna continues to send and policy-bind `aws:kms` as the standardized S3
wire value, but configuration and evidence call the identifier an external KMS
key reference rather than an AWS ARN.

OpenBao production rules are:

- TLS-only internal access;
- persistent integrated storage, never development mode;
- least-privilege policy restricted to the named transit key operations;
- service credentials supplied through deployment-owned Compose file secrets
  and rotated through a controlled restart on the single node;
- audit logging with Zapna PII/secret scrubbing rules;
- key rotation with old versions retained for decryption;
- encrypted snapshots sent to the independent backup target; and
- Shamir unseal shares held out of band by separate custodians, never on the
  VPS, in Git, or in evidence artifacts.

OpenBao runs with swap disabled for its container/cgroup and the host preflight
verifies that condition; the removed/obsolete `mlock` control is not used.
OpenBao unavailability makes encrypted object reads and writes fail closed,
including both warm- and cold-data-key paths. It
does not disable unrelated catalog, checkout, or order traffic. Monitoring
distinguishes object-store, KMS, scanner, cache, and backup failures without
logging credentials, key references, object keys, or signed material.

The existing Zapna storage-reference AES-256-GCM keyring remains separate from
object SSE-KMS. Its current primary/decrypt-only rotation and authenticated
inventory invariants remain unchanged.

## Cache And Origin Authentication

Nginx caches only processed image variants. Raw uploads, finalized stock
sheets, rejected objects, quarantine content, and internal readiness payloads
are never cacheable.

The existing opaque `safe_public_ref`, including its established
`/variants/staging/<opaque-token>` path shape and any configured public base
origin, remains the V2-025/V2-024 consumer contract and stable public cache key.
Nginx never addresses SeaweedFS directly. Every public request first performs a
private, authenticated authorization subrequest; only the processed body is
cached, so a cache HIT still rechecks current guard, quarantine, cancellation,
deletion, and maintenance state. A cache miss is fetched from the same private
Zapna variant module over mutually authenticated TLS plus a dedicated,
statically scoped and rotatable origin service credential. The module uses the
core's least-privilege S3 credentials. Nginx never receives S3 credentials or
raw object keys. This origin-authentication design does not add a client-signing
workflow or change the V2-033, V2-025, or V2-024 DTOs.

Before a cacheable 200 is emitted, the bounded variant is spooled, its exact
content type, length, and hash are verified, and only then is the verified body
streamed. Cache purge and emergency disable act on the processed-variant
namespace only. Disabling the cache falls back to the same authenticated origin
module and does not create a second serving path; loss of the authorization
subrequest fails closed rather than serving a stale HIT.

## Backup And Restore

The independent backup target is another private, versioned S3-compatible
bucket outside the production VPS and provider failure domain. The contract is
portable, but release evidence uses an open-source implementation (initially a
separate pinned SeaweedFS deployment), not a proprietary required service. Routine restic
backup uses a repository-prefix writer that can list/read/write and delete only
locks. An attended destructive-prune identity is held off the production VPS,
injected only for retention, and cannot permanently delete protected
noncurrent versions inside the recovery window. Restore uses a separate
read-only/no-lock identity. None can read production objects or administer
either object store.

The backup set contains:

- pending upload authority (including a valid no-object state), immutable copies
  of present pending raw objects, finalized objects, and processed variants;
- an inventory binding each backup object to its source checksum and logical
  upload/variant identity without exposing raw keys in operator artifacts;
- a consistent Postgres dump;
- an OpenBao integrated-storage snapshot;
- an additional age-encrypted (pinned open-source CLI/library) custodian escrow of the complete authenticated
  storage-reference keyring plus sanitized deployment/image/certificate
  inventory (never private TLS keys or OpenBao unseal shares); and
- hashes, timestamps, tool versions, and retention metadata.

One durable, fenced maintenance epoch is held across object export, the
consistent Postgres dump, the OpenBao snapshot, manifest finalization, and final
epoch validation, then released through verified source resume. All upload
mutations, new browser policy issuance, workers, readiness, and cache origin
enforce that epoch; snapshot starts only after transfer TTL, skew, bounded
in-flight request duration, and stable-version drain have elapsed. A future clean-room target restores the captured epoch and acquires
a new target-local restore lease bound to the manifest; no advisory lease is
claimed to survive the disaster. Because S3 version IDs are provider-local, restore does not pretend copied
objects retain their original version IDs. A bounded offline disaster-recovery
command, implemented behind the existing storage and transaction seams,
restores each object, records the new authoritative version, verifies checksum
and SSE-KMS state, and re-seals the server-only storage reference atomically
under forced RLS. It cannot run while upload creation, finalize, or workers are
enabled. It writes a bounded audit record and supports dry-run inventory
validation before mutation. This is a recovery operation, not a general online
rewrap or migration product.

Every release candidate performs a clean-room restore drill into empty
Postgres, SeaweedFS, and OpenBao volumes. An attended production restore uses a
forced Raft snapshot restore, restarts OpenBao, and unseals the restored state
with original custodian-held shares supplied ephemerally and removed
immediately; synthetic shares are permitted only in the test override. The
drill rotates restored service credentials before guarded resume and proves upload/readiness
state, exact object bytes, version-pinned reads, KMS enforcement, variant
serving, and fail-closed behavior before its evidence is accepted. Cache data
is disposable and is never backed up.

## Migration Of The Existing Implementation

The amendment is delivered as reviewable extensions:

1. Amend the normative V2-029 spec, plan index, Plans 04/08/09, runbooks, and
   evidence language from AWS-specific controls to the approved provider-
   neutral contract.
2. Add failing tests for production HTTPS endpoints, addressing mode,
   provider-neutral KMS key authority, and capability failures.
3. Refactor the existing S3 adapter configuration and validation without
   changing the `UploadStorage` calling model.
4. Replace the MinIO evidence services with pinned SeaweedFS and OpenBao,
   retaining the existing Postgres, ClamAV, and core integration harness.
5. Add the variant-origin authorization/body module, private mTLS routes,
   per-request Nginx authorization, and cache tests through the existing
   HTTP/auth foundations without changing `safe_public_ref`.
6. Add backup, restore, monitoring, rotation, and rollback automation plus
   hostile clean-room evidence.
7. Run the existing V2-029 full verification set, independent Luna forensic
   reviews, Terra architecture adjudication, and independent Terra production-
   readiness review against the frozen commit.

Existing accepted behavior is protected by regression tests throughout. No
database migration is added merely to rename AWS terminology. A schema change
is permitted only if the variant-origin or offline restore invariant cannot be
represented safely by the existing sealed references and variant records; such
a change must be additive, forced-RLS protected, generated through the existing
sqlc path, and independently reviewed.

## Failure Behavior And Rollback

- S3, KMS, scanner, or origin failure keeps affected uploads or variants
  non-ready and retryable under existing fenced worker policy.
- Cache failure bypasses only to the authenticated origin module when the
  emergency policy permits it; every HIT still requires live authorization and
  SeaweedFS is never exposed directly.
- Credential or key mismatch fails startup or the affected operation closed.
- Backup failure alerts and blocks release evidence but does not delete primary
  data.
- Rollback stops new create/finalize work and workers, disables cache ingress,
  preserves versioned objects and Postgres state, restores the previously
  pinned images/configuration, validates OpenBao access, and resumes through
  the existing guarded recovery procedure.
- The single-node topology explicitly has no host-level high availability.
  Offsite backup and a rehearsed restore reduce data-loss and recovery risk but
  do not claim zero downtime.

## Verification And Evidence Contract

The Docker Compose stack is the release-candidate environment, not a mock.
Plan 08 may accept its evidence only when it uses production-shaped TLS,
externalized secrets, private networks, real SeaweedFS/OpenBao/ClamAV/Postgres,
real least-privilege credentials, and a clean-room restore target.

Required evidence includes exact commands and exit codes for:

- Compose syntax, image-digest, secret-reference, network, health, and resource
  gates;
- the existing Go unit, integration, RLS, worker, OpenAPI, generated-client,
  observability, privacy, security, and readiness suites;
- hostile S3 POST/finalize/version/checksum/SSE-KMS tests;
- private-bucket and least-privilege denial tests;
- OpenBao sealed, unavailable, rotated-key, and stale-credential behavior;
- cache authorization on HIT and MISS, post-fill guard/quarantine/delete denial,
  cache-key isolation, purge, origin mTLS, and forbidden raw-object tests;
- backup completeness, independent-target isolation, retention, and credential
  separation; and
- clean-room restore with new provider version IDs and re-sealed references.

Local success cannot self-approve production readiness. Luna reviewers examine
security, privacy, failure paths, concurrency, tests, and evidence. Terra
reviews architecture/source authority and independently returns only
`APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` for the declared
single-node Docker release-candidate scope.

## Primary References

- SeaweedFS repository and single-node Docker guidance:
  https://github.com/seaweedfs/seaweedfs
- SeaweedFS SSE-KMS with OpenBao/Vault:
  https://github.com/seaweedfs/seaweedfs/wiki/Server-Side-Encryption-SSE-KMS
- OpenBao repository and security model: https://github.com/openbao/openbao
- Ceph RGW SSE-KMS reference:
  https://docs.ceph.com/en/latest/radosgw/config-ref/
- Archived MinIO OSS releases: https://github.com/minio/minio/releases
- Deprecated Community KES notice: https://min.io/docs/kes/
