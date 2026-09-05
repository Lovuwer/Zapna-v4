# Deploying Zapna at `zapna.shop`

This is the operator guide for the dedicated production environment. It does
not operate on, stop, or reuse the retained demo worker.

## Architecture

- GCP VM `zapna-production` in `asia-south1-a`
- `n2-standard-4`, Ubuntu 24.04, 300 GB standard persistent disk. The project
  currently has no remaining regional SSD quota; move this disk to
  `pd-balanced` from a snapshot after the quota increase is approved.
- dedicated VPC, reserved IPv4, and dedicated service account
- public TCP 80/443 only; SSH is available only through GCP IAP
- Caddy public TLS edge
- private Docker networks for PostgreSQL, Kratos admin, OpenBao, SeaweedFS,
  ClamAV, and internal Core traffic
- regional, versioned GCS backups, a daily backup timer, and daily disk snapshots
- GCP KMS auto-unseal for OpenBao and a separate KMS-wrapped backup key

## DNS

Keep the root `zapna.shop` zone records unchanged. Create four A records that
all point at the reserved production IPv4:

- `api.zapna.shop`
- `identity.zapna.shop`
- `images.zapna.shop`
- `operator.zapna.shop`

Hostinger automation is intentionally limited to the pinned
`hostinger-api-mcp@1.35.6` domain and DNS servers. The bearer token belongs only
in private Codex/host configuration and must never be committed.

## Build immutable images

Run the `production-images` GitHub Actions workflow. It publishes:

- `ghcr.io/lovuwer/zapna-core:<commit>`
- `ghcr.io/lovuwer/zapna-operator-dashboard:<commit>`
- `ghcr.io/lovuwer/zapna-seaweedfs:<commit>`

Use the exact `name@sha256:...` values from the workflow artifacts. Production
does not build any image on the VM. Because the repository packages are
private, store a read-only classic package token in Secret Manager as
`zapna-production-ghcr-read-token`; the installer loads it into Docker without
putting it in the environment or command line.

## Provision GCP

On Windows:

```powershell
& tools/zapna-deploy/gcp/provision-production.ps1
```

On Linux:

```bash
bash tools/zapna-deploy/gcp/provision-production.sh
```

Both provisioners are idempotent. They create only the dedicated production
network, firewall rules, service account, KMS keys, reserved address, backup
bucket, snapshot schedule, and VM.

## Install the release

Copy the exact release checkout to `/opt/zapna/releases/<commit>`. The installer
atomically points `/opt/zapna/current` at that immutable directory and retains
the prior release for rollback:

```bash
sudo install -m 0755 \
  /opt/zapna/releases/<commit>/tools/zapna-deploy/bin/zapna \
  /usr/local/bin/zapna
sudo install -d -m 0700 /srv/zapna/config
sudo install -m 0600 \
  /opt/zapna/releases/<commit>/tools/zapna-deploy/production.env.example \
  /srv/zapna/config/production.env
sudo editor /srv/zapna/config/production.env
sudo zapna deploy --env /srv/zapna/config/production.env
```

The deploy command:

1. installs Docker and bounded local log rotation;
2. creates the private directory inventory;
3. generates internal secrets, signing keys, and service certificates once;
4. authenticates private GHCR pulls from a root-only Secret Manager value;
5. reads MSG91 and Google values directly from GCP Secret Manager and performs
   a non-delivering, sanitized configuration smoke;
6. initializes KMS-auto-unsealed OpenBao and its transit authority;
7. provisions SeaweedFS;
8. runs database authority and migrations;
9. starts the digest-pinned stack without rebuilding;
10. writes `/srv/zapna/runtime/identity.json` and immutable release history;
11. enables the daily encrypted-backup timer;
12. verifies public health and readiness.

Rerunning deploy is the supported retry and upgrade path. It does not run
`docker compose down`, delete volumes, or recreate the database.

`sudo zapna rollback` selects the last retained release source, image digests,
and private configuration while preserving the same database and volumes.

## Owner bootstrap

Create the first private invitation:

```bash
sudo zapna invite-owner
```

The command asks interactively for the owner phone and supermarket labels. The
phone is carried in a short-lived root-only file; the invitation secret is
written only beneath `/srv/zapna/private`. Neither is printed to service logs.

Owner OTP activation is deliberately postponed until the human operator is
available. Do not use a demo OTP in this production stack.

## Backup and restore validation

```bash
sudo zapna backup
sudo zapna restore gs://BUCKET/BACKUP/postgres.dump.enc
```

The database dump is encrypted locally before upload. The encryption authority
is wrapped by the dedicated GCP KMS key and copied to the private backup bucket,
so the dump remains recoverable after complete VM-disk loss. Restore validates
the artifact in a dedicated temporary PostgreSQL container and volume; it never
overwrites production.

## Android artifacts

Configure the `production` GitHub environment with a distinct keystore and
password set for customer, picker, and rider plus the Google Maps Android key.
Run `production-android`. The workflow bakes in `api.zapna.shop` and
`identity.zapna.shop`, applies stable release signing, and publishes three APKs
plus SHA-256 checksums.

Play Store submission remains separate.

## Legacy retained-stack acceptance receipt

The commands below remain available to verify the older 16-stage retained-stack production journey. They are supporting operational evidence only and do not constitute v5 Phase 1 acceptance. Current v5 Phase 1 completion follows the real Owner Run in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md`.

When human OTP input is explicitly available:

```bash
pnpm phase1:golden -- \
  --mode production \
  --resume \
  --catalog-mode full \
  --device zapna_pixel \
  --config /srv/zapna/golden-private/production.json

pnpm phase1:golden:check -- \
  --run RUN_ID \
  --config /srv/zapna/golden-private/production.json
```

This legacy retained-stack receipt is complete only when all 16 stages are green on one runtime
identity with Android-backed customer, picker, and rider outcomes. It does not override the v5 Owner Run completion rule.
