# V2-029 Upload Incident Runbook

Owner: SRE with Backend and Security escalation. Scope: V2-029 stock-sheet, fresh-produce-sheet, and product-image upload creation, finalization, scanning, processing, readiness, quarantine, storage, and worker recovery.

## Safety invariants

- Never inspect or paste an upload body, sheet row, filename, checksum, signed transfer, storage reference, object key, scanner reply, threat name, image metadata, credential, or key material into logs, tickets, chat, dashboards, or evidence.
- Use only `kind`, `state`, `result`, `problem_code`, and `env` metric labels. Correlate an individual request through the existing request ID and traceparent controls.
- Scanner, storage, guard, or telemetry uncertainty is fail closed. Work stays non-ready.
- Emergency pause and rollback block new creation, finalization, processing-to-ready transitions, and public-variant publication. They do not delete metadata, audit, idempotency, quarantine, ready uploads, processed variants, or versioned objects.
- Existing ready stock-sheet and fresh-produce-sheet metadata and readiness remain readable unless the durable maintenance epoch or an incident-specific read pause is active. Unsafe, uncertain, or newly processed work remains non-ready until guarded resume.
- Published catalog, checkout, and orders remain unchanged under their owning specs. V2-029 rollback does not mutate them.

## Triage

1. Open `infra/observability/upload-service-dashboard.grafana.json` and identify the bounded failing surface.
2. Confirm `upload_emergency_pause_active`, `upload_scanner_up`, `upload_scanner_signatures_fresh`, signature age, oldest queue age, storage failure rate, processing failures, lease reclaims, and the bounded recovery inputs below.
3. Record only environment, kind, bounded state/result/problem code, alert name, request ID, traceparent, UTC window, and deployment revision.
4. If infection, partial scan, scanner-limit, stale definitions, storage integrity failure, guard corruption, or unexpected public access is possible, activate the emergency pause immediately.

## Emergency pause

Use the approved guard-provisioning workflow to atomically set these exact effective values for every active tenant/store/outlet scope:

| Guard | Safe incident value |
|---|---:|
| `uploads.stock_sheet.enabled` | `false` |
| `uploads.fresh_produce_sheet.enabled` | `false` |
| `uploads.product_image.enabled` | `false` |
| `uploads.scan.enforce` | `true` |
| `uploads.product_image.public_variants.enabled` | `false` unless Security explicitly preserves already-validated image recovery |
| `uploads.emergency_pause` | `true` |

Verify stock-sheet, fresh-produce-sheet, and product-image create and finalize return the canonical feature-disabled problem. Verify processing cannot transition new work to ready, including the bounded fresh-produce processing sentinel, public variants cannot be newly published, and `upload_emergency_pause_active{env=...}` clears stale zeroes by reporting `1`. Existing ready stock-sheet and fresh-produce-sheet metadata/readiness must remain readable unless maintenance or an incident read pause is active. The rollback drill must report `rollback.fresh_create_blocked`, `rollback.fresh_finalize_blocked`, `rollback.fresh_processing_blocked`, and `rollback.fresh_readiness_preserved` as passing before the incident evidence is accepted. Do not use V2-048 controls.

## Scanner outage or stale signatures

1. Keep the emergency pause active for new work when scanner integrity is uncertain.
2. Confirm the private scanner network endpoint and health check without recording its address or raw response.
3. Run bounded `zPING` and `zVERSION` probes. Evidence may contain only UTC observation time, parsed signature time, computed age, fresh/stale result, and command exit status.
4. Require a fresh signature timestamp no more than 24 hours old, no more than five minutes in the future, and a cache expiry of the earlier of observation plus five minutes or signature time plus 24 hours.
5. Compare sanitized effective `clamconf` values and deployment CPU/memory settings to `docs/release/production-readiness/v2-029/clamd-provisioning.md`.
6. Run clean synthetic and EICAR probes through the private staging path. Record only clean/infected/limit/failure outcomes.
7. Keep processing-to-ready transitions fenced until guarded resume. After resume, confirm queue age decreases, lease reclaim rate settles, and no failed-validation or quarantined row becomes ready.

## Storage failure

1. Confirm the private SeaweedFS bucket, denied anonymous access, versioning and lifecycle policy, exact OpenBao-backed SSE-KMS authority, explicit addressing mode, verified private TLS, and least-privilege prefix denials from the sanitized capability evidence.
2. Confirm Nginx remains the only public ingress and the authenticated variant origin remains private, exact-version, bounded-spool, and cache-disabled. Nginx must have no S3 authority.
3. Do not print presigned fields, storage references, object keys, KMS identifiers, credentials, endpoints, or provider error bodies.
4. Verify the storage-reference keyring through safe aggregate counts only: one primary key ID, retained decrypt-only keys, no duplicate ID/material, and every counted envelope authenticated against exact persisted context.
5. Unknown or corrupt envelopes remain fail closed. Do not introduce an online rewrap or early key retirement under V2-029.

## Worker and queue recovery

1. Confirm tenant-scoped work is still derived through `RunWorkerUnit` and the authoritative worker scope resolver.
2. Let expired leases be reclaimed idempotently; do not clear fencing fields manually.
3. Confirm `upload_worker_lease_reclaims_total` and `upload_scan_queue_oldest_age_seconds` return to their normal bounded range.
4. Retain quarantine, failed-validation, and audit evidence. Never force a state directly to ready.

## Bounded recovery monitoring inputs

The deployment monitoring adapter supplies these Prometheus inputs. Every
series has exactly one label, `env`; report-derived values are aggregate
numbers or booleans. Identifiers, endpoints, credentials, keys, hashes,
provider replies, and filesystem paths are forbidden in labels, annotations,
and report values.

| Input | Meaning |
|---|---|
| `zapna_v2_029_object_store_up` | Private object-store capability probe passed. |
| `zapna_v2_029_kms_up` | OpenBao-backed SSE-KMS probe passed. |
| `zapna_v2_029_variant_origin_up` | Authenticated exact-version origin probe passed with shared caching disabled. |
| `zapna_v2_029_backup_age_seconds`, `zapna_v2_029_backup_max_age_seconds`, `zapna_v2_029_backup_failures_total` | Last verified independent-backup age, deployment-owned maximum age, and bounded failure count. |
| `zapna_v2_029_restore_drill_age_seconds`, `zapna_v2_029_restore_drill_max_age_seconds`, `zapna_v2_029_restore_drill_failures_total` | Last successful clean-room-drill age, deployment-owned maximum age, and bounded failure count. |
| `zapna_v2_029_credential_age_seconds`, `zapna_v2_029_credential_max_age_seconds` | Oldest required upload/recovery credential age and the strictest applicable deployment rotation maximum. |
| `zapna_v2_029_lifecycle_contract_up` | Private/versioned object lifecycle matches the reviewed contract. |
| `zapna_v2_029_disk_pressure` | Any authoritative single-node persistent volume has crossed the deployment pressure policy. |
| `zapna_v2_029_single_node_host_up` | The sole production host is reachable and healthy; this is not an HA signal. |

The adapter accepts only `v2-029.provider-capabilities.v1`,
`v2-029.backup-target.v1`, `v2-029.backup-create.v1`, and
`v2-029.backup-restore.v1`. It stores the acceptance time outside the report
and exposes only elapsed age, never a report path or integrity value. Missing,
stale, malformed, failed, or scrub-rejected input emits the corresponding
unhealthy value and increments the bounded failure counter; it must not be
normalized to success.

## Disaster-recovery inputs

This section is an operator input checklist, not a second recovery algorithm.
The approved self-hosted design owns the algorithm, Plan 13 owns the recovery
commands and report producers, and Plan 08 alone owns live evidence.

- **KMS recovery:** active incident/maintenance fence; custodian availability;
  reviewed OpenBao snapshot; ephemeral stdin-only unseal ceremony; current
  private TLS, transit, audit-shipping, and fail-closed capability checks.
- **Credential rotation:** active fence; absent replacement secret files;
  distinct least-privilege writer, pruner, restore-reader, origin, storage, and
  OpenBao service authorities; successful replacement capability checks;
  revocation/removal proof for prior and ephemeral authority.
- **Backup failure:** preserved primary state; held source maintenance epoch
  when a backup attempt has started; independent target health; bounded failed
  report; no prune authority on the production host; verified cleanup before
  source resume.
- **Host replacement:** reviewed immutable deployment inputs; empty replacement
  Postgres, object-store, and OpenBao volumes; independent restore-reader
  authority; custodian availability; single-node outage acknowledgement.
- **Clean-room restore:** successful target and backup reports; exact encrypted
  recovery set; empty targets; target-local restore lease; attended protected
  restore approval bound to the exact dry-run report.
- **Exact validation:** restored database and OpenBao state; one-to-one object
  inventory; exact bytes, sizes, content types, new provider-local versions,
  SSE-KMS, re-sealed references, readiness, and authenticated no-cache variant
  origin; removed ephemeral root/unseal material.
- **Guarded resume:** unchanged source epoch or verified replacement authority;
  successful cleanup; fresh object-store, KMS, scanner, lifecycle, disk, origin,
  credential-rotation, backup, and restore-drill signals; creation and
  finalization re-enabled independently for stock-sheet, fresh-produce-sheet,
  and product-image; workers/readiness resumed and the fresh-produce ready
  source verified before public variants; emergency pause cleared last.

## Restore service

Restore only after scanner freshness, scanner limits, storage controls, route/auth controls, worker recovery, and privacy scrub checks are fresh and passing. Keep `uploads.stock_sheet.enabled`, `uploads.fresh_produce_sheet.enabled`, and `uploads.product_image.enabled` independently controlled throughout recovery. Re-enable fresh-produce creation/finalization only after the fresh guard-isolation and idempotency-scope checks pass; resume fresh processing only after the fresh rollback checks and ready-source verification pass. Confirm fresh readiness remains available for the preserved sentinel. Leave scan enforcement true, enable public variants only after the image recovery contract is verified, and clear `uploads.emergency_pause` last. Monitor all V2-029 alerts for at least one complete operational window.

## Escalation

- Security: infection, unexpected public access, signature/config drift, credential/key exposure, or scrub failure.
- Backend: repeated processing, readiness, fencing, or transaction failures.
- SRE: scanner/storage outage, queue age, lease reclaim, resource pressure, or emergency-pause operation.
- Data: RLS, migration, tenant/store/outlet guard, or platform-action policy drift.
