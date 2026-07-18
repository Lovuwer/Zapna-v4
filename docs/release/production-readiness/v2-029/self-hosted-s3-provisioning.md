# V2-029 Self-Hosted S3 Provisioning

This runbook provisions the provider-neutral V2-029 single-node release
candidate. The application depends on private HTTPS S3 behavior, not a vendor
name. The pinned reference deployment uses SeaweedFS, OpenBao, Caddy,
PostgreSQL, and ClamAV, all open-source components.

Plan 11 owns the private storage path only. Caddy is the internal TLS ingress
between Zapna and SeaweedFS. Plan 12 separately owns the public Nginx cache and
authenticated processed-variant origin. Caddy is not a public object gateway,
and neither ingress receives raw object authority beyond its declared role.

## Supported Host And Limitations

- Use one dedicated Linux amd64 host with Docker Engine, Docker Compose v2,
  Node.js 22.16.0, and enough disk for the named data volumes and audit logs.
- The host may be a Hostinger VPS or another provider. No cloud account,
  provider identity service, or proprietary key service is required.
- This topology is single-node. Host, disk-controller, or VPS failure can make
  storage, KMS, PostgreSQL, and scanning unavailable together. It does not
  provide host-level high availability or zero-downtime recovery.
- The independent backup target must be outside this VPS and outside its
  storage failure domain. Plan 13's clean-stack restore evidence is a release
  prerequisite; a same-host copy is not a backup.

## Immutable Inputs

All registry images are `tag@sha256:digest` pinned in
`infra/v2-029-upload-evidence/compose.yaml`. SeaweedFS is the sole authorized
local-image exception:

- local image: `zapna/seaweedfs:4.29-postpolicy-auth-v1`;
- upstream source commit:
  `1355c7a102194d6c461baf090eff50367b575afb`;
- source archive SHA-256:
  `d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed`;
- Zapna patch SHA-256:
  `428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258`;
- builder: `golang:1.25.9-bookworm@sha256:1a1408bf8d2d3077f9508880caf0e8bb0fde195fe3c890e7ea480dfb66dc7827`;
- runtime base: `chrislusf/seaweedfs:4.29@sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e`.

`infra/v2-029-upload-evidence/seaweed-patched/provenance.json` binds those
inputs to the Dockerfile and patch. Before deployment, run the patch/provenance
test and the base Compose verifier. Reject source, patch, Dockerfile, image
label, rebuilt binary hash, or running binary hash drift.

## Network And Process Boundaries

The Compose policy permits only these sensitive memberships:

- `data`: PostgreSQL, ClamAV, and the Core test/runtime consumer;
- `storage-client`: Core, provider verification, and Caddy;
- `storage-origin`: Caddy and SeaweedFS;
- `kms`: SeaweedFS and OpenBao;
- `storage-bootstrap`: the isolated Seaweed bootstrap and storage provisioner.

Every sensitive network is internal. No SeaweedFS, OpenBao, PostgreSQL, or
ClamAV administrative port is published. Caddy exposes the private S3 TLS
endpoint only to `storage-client`, preserves `Host` for S3 signing, and holds
no S3 service credential.

Long-running processes use fixed non-root identities with all Linux
capabilities dropped: PostgreSQL `70:70`, OpenBao `100:1000`, SeaweedFS
`1000:1000`, Caddy `1001:1001`, and ClamAV `100:101`. `no-new-privileges` is
mandatory. OpenBao's memory and swap limits are equal, and startup verifies
zero container/cgroup swap before accepting KMS service.

## Deployment-Owned File Secrets

Create a directory outside the checkout, for example `/srv/zapna/secrets`,
owned by the dedicated deployment account with mode `0700`. Every source file
below must be a regular, non-symlink file owned by that account, mode `0400`
for operator-supplied inputs or `0600` for controller-created outputs. Group
and other permission bits must be zero. The preflight rejects relative paths,
checkout-contained paths, symlinks, missing owner-read permission, and weak
POSIX modes.

Export only absolute paths, never secret values:

| Environment variable | File content |
| --- | --- |
| `ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE` | Standard shared-credentials file for the least-privilege runtime S3 service identity. |
| `ZAPNA_V2_029_UPLOAD_PROVIDER_ENVIRONMENT_FILE` | Exact bucket and external KMS key-reference settings consumed by the RC harness. |
| `ZAPNA_V2_029_SEAWEED_TLS_CERT_FILE` / `ZAPNA_V2_029_SEAWEED_TLS_KEY_FILE` | SeaweedFS server certificate and private key. |
| `ZAPNA_V2_029_STORAGE_INGRESS_TLS_CERT_FILE` / `ZAPNA_V2_029_STORAGE_INGRESS_TLS_KEY_FILE` | Caddy private-ingress certificate and private key. |
| `ZAPNA_V2_029_INTERNAL_CA_CERT_FILE` | Private CA trust bundle for internal TLS. |
| `ZAPNA_V2_029_OPENBAO_TLS_CERT_FILE` / `ZAPNA_V2_029_OPENBAO_TLS_KEY_FILE` | OpenBao server certificate and private key. |
| `ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE` | Controller-created, least-privilege OpenBao runtime token. |
| `ZAPNA_V2_029_UPLOAD_STORAGE_REF_KEYRING_FILE` | Existing V2-029 storage-reference primary/decrypt-only keyring. |
| `ZAPNA_V2_029_POSTGRES_PASSWORD_FILE` / `ZAPNA_V2_029_POSTGRES_APP_PASSWORD_FILE` | PostgreSQL administrator bootstrap and forced-RLS application role passwords. |

Compose values contain only these file references. Values are mounted
read-only under `/run/secrets`; they must never appear in Compose environment
values, command arguments, shell history, reports, logs, or Git. The synthetic
fixture generator is test-only and its output is not production authority.

Certificates must contain the exact internal DNS names used by Compose. Issue
them from a private CA, keep the CA signing key offline, and verify the
core-to-Caddy, Caddy-to-SeaweedFS, and SeaweedFS-to-OpenBao chains before
startup. Insecure TLS bypass is prohibited. The S3 endpoint is
`https://storage-ingress:8333` and this release candidate uses tested
path-style addressing.

## OpenBao Initialization And Transit Policy

OpenBao runs with persistent integrated Raft storage, TLS, and the file audit
device at `/openbao/logs/audit.log`. Development mode and automatic unseal are
not accepted for this single-node contract. OpenBao 2.5.5 keeps
`disable_unauthed_generate_root_endpoints = true` on the normal internal TLS
listener. That setting is explicit in the reviewed configuration; it is not
left to a version default. See the OpenBao
[TCP listener](https://openbao.org/docs/configuration/listener/tcp/),
[operator init](https://openbao.org/docs/commands/operator/init/), and
[generate-root](https://openbao.org/docs/commands/operator/generate-root/)
contracts.

1. Start only the OpenBao boundary:

   ```sh
   node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts start-openbao --compose infra/v2-029-upload-evidence/compose.yaml --report json
   ```

2. Before first initialization, collect five distinct custodian public PGP
   keys plus a separate initial-root public PGP key. Copy public keys only into
   the running container under `/tmp/openbao-init-pgp/`; private keys remain on
   custodian workstations. The deployment account first copies the six reviewed
   public files to `/srv/zapna/public-pgp/`, then uses this exact container
   context:

   ```powershell
   ssh -T zapna-operator@vps.example `
     'cd /srv/zapna/release && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml exec -T openbao mkdir -m 0700 /tmp/openbao-init-pgp && for key in custodian-01.asc custodian-02.asc custodian-03.asc custodian-04.asc custodian-05.asc initial-root.asc; do docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml cp "/srv/zapna/public-pgp/$key" "openbao:/tmp/openbao-init-pgp/$key"; done'
   ```

   From the operator workstation, run initialization over SSH and capture its
   JSON locally:

   ```powershell
   ssh -T zapna-operator@vps.example `
     'cd /srv/zapna/release && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml exec -T openbao bao operator init -key-shares=5 -key-threshold=3 -pgp-keys=/tmp/openbao-init-pgp/custodian-01.asc,/tmp/openbao-init-pgp/custodian-02.asc,/tmp/openbao-init-pgp/custodian-03.asc,/tmp/openbao-init-pgp/custodian-04.asc,/tmp/openbao-init-pgp/custodian-05.asc -root-token-pgp-key=/tmp/openbao-init-pgp/initial-root.asc -format=json' |
     Set-Content -LiteralPath .\openbao-init-encrypted.json -NoNewline
   ```

   Verify that the local document contains only PGP-encrypted, base64-encoded
   unseal shares and the PGP-encrypted initial root token. Distribute each
   encrypted share only to its matching custodian, archive the encrypted
   ceremony record in the offline recovery package, and remove the container
   copies of the public keys. Custodians decrypt on their own workstations;
   plaintext shares and root authority never land in a VPS file, command
   argument, shell history, log, report, Compose value, or evidence artifact.
3. The checked-in PowerShell 7 entry program
   `scripts/v2-029/openbao-attended-input.ps1` prompts with `Read-Host
   -AsSecureString`, converts only in process memory, validates each value, and
   emits exactly one compressed JSON value on stdout. Its controller schema is
   closed: the only keys are `unseal_shares` (one to ten strings) and
   `initial_root_token` (one string); every string must match
   `^[A-Za-z0-9._+/=:-]{16,4096}$`; total UTF-8 input is at most 64 KiB. Run it
   on the operator workstation and pipe stdin over SSH into the controller:

   ```powershell
   pwsh -NoProfile -File .\scripts\v2-029\openbao-attended-input.ps1 -ShareCount 3 |
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts provision-openbao --compose infra/v2-029-upload-evidence/compose.yaml --runtime-token /srv/zapna/secrets/openbao_transit_token --report json'
   ```

   The remote deployment account supplies only the already-documented absolute
   secret-file path environment variables. Do not use transcript capture,
   `Tee-Object`, shell tracing, terminal logging, redirection, clipboard entry,
   or a temporary JSON file for this pipeline.
4. Confirm the controller created `transit/keys/zapna-v2-029-upload`, installed
   `zapna-v2-029-upload-runtime`, persisted only its non-renewable 30-day
   runtime token, and revoked its temporary provisioner and initial root
   authority. Any uncertain revocation is a failed provisioning run; preserve
   its recovery evidence and do not start storage.

The runtime policy grants only `transit/encrypt/zapna-v2-029-upload` and
`transit/decrypt/zapna-v2-029-upload`. It cannot create, configure, rotate, or
delete keys or policies. Audit records stay on the persistent audit volume and
must be shipped to the protected monitoring/backup path without credentials,
tokens, object keys, upload identifiers, or request bodies.

## Bucket And Service Identity Provisioning

Run storage provisioning with an absent credentials output file:

```sh
node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts provision-storage --compose infra/v2-029-upload-evidence/compose.yaml --credentials /srv/zapna/secrets/upload_s3_credentials --report json
```

The isolated bootstrap creates and verifies the private
`zapna-private-uploads` bucket, removes public bucket policy, applies an
owner-only private ACL, enables versioning, and installs lifecycle rules for
`raw/` and `variants/`. Incomplete multipart uploads expire after one day and
noncurrent versions after 30 days. Provisioning creates one S3 service
identity limited to read/write under those two prefixes; it grants no bucket
administration, unrelated bucket, or sibling-prefix authority.

All application object writes use S3 SSE-KMS (`aws:kms` on the wire) with the
external OpenBao key reference `zapna-v2-029-upload`. Provider acceptance is
capability-based: anonymous access, wrong prefixes, wrong policy fields,
unversioned operations, checksum loss, wrong KMS authority, and access outside
the exact bucket/prefix set must fail.

## Startup And Verification

After OpenBao and storage provisioning succeed:

```sh
node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts start-stack --compose infra/v2-029-upload-evidence/compose.yaml --report json
node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-capabilities --compose infra/v2-029-upload-evidence/compose.yaml --report json
```

Require every production service to become healthy with zero restarts and no
published administrative ports. The release evidence must prove real
presigned POST restrictions, private/versioned state, version-pinned
HEAD/GET/delete, checksum preservation, lifecycle provenance, SSE-KMS
authority, least privilege, bounded slow-upload drain, and zero-resource
cleanup after the synthetic drill.

Sealing, pausing, or losing OpenBao must fail closed for affected warm reads
and cold writes/reads within bounded timeouts. It must not silently serve a
cached data key. After attended unseal/recovery, the same operations must
recover. Unrelated commerce is not globally disabled by this storage-specific
failure.

## Rotation

- Rotate the S3 service identity by stopping upload create/finalize and workers,
  provisioning an absent replacement credentials file through the isolated
  bootstrap, switching the mounted path, restarting the storage consumers,
  verifying the full capability contract, then removing the prior file. A
  failed verification restores the prior file reference and keeps traffic
  blocked.
- Rotate the OpenBao runtime token at least every 30 days in a blocked-traffic
  single-node maintenance window. The native root-generation endpoint is
  disabled by default in pinned OpenBao 2.5.5, so do not start by running
  `bao operator generate-root`; it will fail while the reviewed listener
  remains hardened.

  1. Block upload create/finalize and workers, stop SeaweedFS, record the
     change, and copy a dedicated recovery-root public PGP key into the OpenBao
     container. Create `/srv/zapna/maintenance` as a deployment-owned `0700`
     directory. The bounded generator refuses overwrite, reads the hardened
     checked-in configuration, and writes an outside-checkout copy whose only
     change is the exact `true` to `false` listener setting. Start it only with
     the checked-in maintenance override:

     ```powershell
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && mkdir -p /srv/zapna/maintenance && chmod 0700 /srv/zapna/maintenance && node scripts/v2-029/openbao-root-maintenance.mjs prepare --source infra/v2-029-upload-evidence/openbao/openbao.hcl --out /srv/zapna/maintenance/openbao-generate-root.hcl && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml up -d --wait --force-recreate openbao && node scripts/v2-029/openbao-root-maintenance.mjs verify --source /srv/zapna/maintenance/openbao-generate-root.hcl --state enabled && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao grep -Fqx "  disable_unauthed_generate_root_endpoints = false" /openbao-maintenance/openbao.hcl'
     ```

     The override changes only the OpenBao config command and adds one
     read-only bind. The base Compose still supplies the unpublished internal
     network, TLS files, persistent Raft/audit volumes, non-root identity,
     capability drop, resource limits, and healthcheck. Audit shipping remains
     active.
  2. The maintenance recreate starts OpenBao sealed; its healthcheck accepts
     sealed status code 2, so `--wait` is not unseal evidence. Each threshold
     custodian decrypts one share only on their workstation and runs the exact
     stdin-only command below in turn. Repeat it one custodian at a time until
     the configured threshold is reached; never concatenate shares or put one
     on argv, disk, logs, or clipboard.

     ```powershell
     pwsh -NoProfile -File .\scripts\v2-029\openbao-attended-input.ps1 -Mode SingleSecret -Prompt 'Custodian unseal share' |
       ssh -T zapna-operator@vps.example `
         'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao write -format=json sys/unseal key=-'
     ```

     After the threshold response reports unsealed, independently require the
     bounded status response to contain `sealed=false`. Do not initialize root
     generation unless this PowerShell check succeeds:

     ```powershell
     $SealStatus = ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao status -format=json' |
       ConvertFrom-Json
     if ($SealStatus.sealed -ne $false) {
       throw 'OpenBao remains sealed; root generation is blocked.'
     }
     ```

  3. Copy the reviewed recovery-root public key to
     `/tmp/openbao-root-pgp/recovery-root.asc` in the container. Initialize the
     attempt, capture the public nonce, and inspect status from this exact
     SSH/Compose context:

     ```powershell
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao mkdir -m 0700 /tmp/openbao-root-pgp && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml cp /srv/zapna/public-pgp/recovery-root.asc openbao:/tmp/openbao-root-pgp/recovery-root.asc'
     $Init = ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao operator generate-root -init -pgp-key=/tmp/openbao-root-pgp/recovery-root.asc -format=json' |
       ConvertFrom-Json
     $Nonce = $Init.nonce
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao operator generate-root -status -format=json'
     ```

     Each threshold custodian decrypts only on their workstation and submits
     one share through the shared secure prompt mode below, replacing
     `<public-nonce>` with `$Nonce`. The share crosses only stdin; it is never
     an argument or file. Save only the final PGP-encrypted root-token response
     on the workstation.

     ```powershell
     pwsh -NoProfile -File .\scripts\v2-029\openbao-attended-input.ps1 -Mode SingleSecret -Prompt 'Custodian unseal share' |
       ssh -T zapna-operator@vps.example `
         'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao operator generate-root -nonce=<public-nonce> -format=json -'
     ```

     If any participant, nonce, output, or listener state is wrong, cancel and
     prove the attempt is cleared before restoring the hardened listener:

     ```powershell
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && export ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE=/srv/zapna/maintenance/openbao-generate-root.hcl && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao operator generate-root -cancel -format=json && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml exec -T openbao bao operator generate-root -status -format=json'
     ```
  4. Immediately restore
     `disable_unauthed_generate_root_endpoints = true`, recreate OpenBao, verify
     the hardened value and internal TLS listener, and remove the copied public
     key. A successful token generation does not justify leaving the legacy
     unauthenticated endpoints enabled. The recovery-root holder decrypts the
     token only on the off-VPS workstation. The exact restoration drops the
     maintenance override, verifies both the source and running config, then
     deletes the non-secret temporary copy:

     ```powershell
     ssh -T zapna-operator@vps.example `
       'cd /srv/zapna/release && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml up -d --wait --force-recreate openbao && node scripts/v2-029/openbao-root-maintenance.mjs verify --source infra/v2-029-upload-evidence/openbao/openbao.hcl --state hardened && docker compose --profile operator-bootstrap -f infra/v2-029-upload-evidence/compose.yaml exec -T openbao grep -Fqx "  disable_unauthed_generate_root_endpoints = true" /openbao/config/openbao.hcl && rm -f -- /srv/zapna/maintenance/openbao-generate-root.hcl'
     ```
  5. Pipe the threshold unseal shares and ephemeral recovery root through the
     same bounded PowerShell program into the rotation controller. The existing
     runtime token path comes from the mounted-secret environment; only the
     absent replacement path is an argument:

     ```powershell
     pwsh -NoProfile -File .\scripts\v2-029\openbao-attended-input.ps1 -ShareCount 3 |
       ssh -T zapna-operator@vps.example `
         'cd /srv/zapna/release && node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts rotate-openbao --compose infra/v2-029-upload-evidence/compose.yaml --next-runtime-token /srv/zapna/secrets/openbao_transit_token.next --report json'
     ```

     The controller uses the ephemeral root to bind one exact prior runtime
     accessor, creates and reconciles one replacement with the exact runtime
     policy, proves the replacement through the pinned transit key, writes it
     atomically, revokes that exact prior accessor, and attempts recovery-root
     self-revocation on every outcome. It refuses a missing, malformed, or
     ambiguous prior binding. Any prior-accessor or recovery-root revocation
     uncertainty is a failed report: keep traffic blocked, retain both token
     files, and open a credential incident rather than guessing.
  6. On a successful report, switch
     `ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE` to the replacement, recreate
     SeaweedFS, rerun the full capability and KMS failure/recovery checks, then
     delete the old file containing the already-revoked token. On failure,
     cancel any in-progress root generation, confirm the hardened listener is
     restored, and do not resume traffic.
- Rotate the transit key through attended OpenBao administration. Old key
  versions remain available for decryption. Verify both an existing encrypted
  object and a new write before accepting the rotation.
- Rotate internal TLS certificates before expiry. Deploy the new trust bundle
  first, verify both TLS hops, roll server certificates, and reject stale,
  unknown, expired, or hostname-mismatched certificates.
- The separate storage-reference AES-256-GCM keyring follows its existing
  primary/decrypt-only inventory rule; it is not the OpenBao transit key.

## Monitoring And Alerts

Monitor service health, restart count, persistent-volume capacity, SeaweedFS
S3 failures, OpenBao sealed/standby state, audit-log shipping, KMS latency and
denials, Caddy's bounded `zapna_storage_upstream_failure` marker, ClamAV
signature age, lifecycle verification, certificate expiry, credential age,
and backup/restore drill age. Alert separately for object storage, KMS,
scanner, PostgreSQL, private ingress, and backup failures. Never attach tenant,
upload, bucket, object key, key reference, credential, token, signed policy, or
request body as a label or log field.

## Backup And Restore Boundary

The release backup must capture versioned objects, a consistent PostgreSQL
dump, an OpenBao Raft snapshot plus audit/configuration manifests, the
authenticated storage-reference keyring escrow, image/certificate inventory,
and hashes/tool versions. Encrypt it and write it to an independent private,
versioned S3-compatible target outside this VPS/provider failure domain.

Restore is accepted only after Plan 13 restores into empty Compose volumes,
unseals the restored OpenBao state with custodian-held shares supplied
ephemerally, rotates restored service credentials, imports objects under new
provider-local version IDs, verifies checksums and SSE-KMS, re-seals storage
references under forced RLS, and proves upload/readiness and fail-closed
behavior before guarded resume. Cache data is disposable and is not backed up.

## Rollback And Cleanup

For configuration or image rollback, first block new upload create/finalize,
stop workers, and drain active S3 requests. Stop Caddy and SeaweedFS without
deleting named volumes. Restore the previous reviewed Compose, provenance,
certificate references, and service-credential references; verify OpenBao is
unsealed and the exact prior transit key is available; then rerun Compose,
TLS, bucket, versioning, lifecycle, SSE-KMS, and version-pinned capability
checks before guarded resume.

Never use `docker compose down --volumes` during a normal rollback. Named
PostgreSQL, OpenBao, SeaweedFS, ClamAV-signature, and audit volumes are durable
authority. Destructive cleanup is permitted only after a verified independent
backup and restore drill, an explicit operator change record, and confirmation
that the node is being retired. Remove obsolete secret files only after their
service authority has been revoked and the replacement has passed verification.

The deprecated MinIO/Community KES stack and cloud-account-specific identity,
key-management, and CDN controls are not dependencies of this contract.
