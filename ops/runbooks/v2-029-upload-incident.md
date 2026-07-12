# V2-029 Upload Incident Runbook

Owner: SRE with Backend and Security escalation. Scope: V2-029 stock-sheet and product-image upload creation, finalization, scanning, processing, readiness, quarantine, storage, and worker recovery.

## Safety invariants

- Never inspect or paste an upload body, sheet row, filename, checksum, signed transfer, storage reference, object key, scanner reply, threat name, image metadata, credential, or key material into logs, tickets, chat, dashboards, or evidence.
- Use only `kind`, `state`, `result`, `problem_code`, and `env` metric labels. Correlate an individual request through the existing request ID and traceparent controls.
- Scanner, storage, guard, or telemetry uncertainty is fail closed. Work stays non-ready.
- Emergency pause blocks new create and finalize work. Public-variant recovery is controlled separately by `uploads.product_image.public_variants.enabled`. The pause does not delete metadata, audit, idempotency, quarantine, ready uploads, or processed variants.
- Already-finalized, clean uploads may continue through recovery and become ready. Unsafe or uncertain work remains non-ready under the scanner, validation, quarantine, and readiness gates.
- Published catalog, checkout, and orders remain unchanged under their owning specs. V2-029 rollback does not mutate them.

## Triage

1. Open `infra/observability/upload-service-dashboard.grafana.json` and identify the bounded failing surface.
2. Confirm `upload_emergency_pause_active`, `upload_scanner_up`, `upload_scanner_signatures_fresh`, signature age, oldest queue age, storage failure rate, processing failures, and lease reclaims.
3. Record only environment, kind, bounded state/result/problem code, alert name, request ID, traceparent, UTC window, and deployment revision.
4. If infection, partial scan, scanner-limit, stale definitions, storage integrity failure, guard corruption, or unexpected public access is possible, activate the emergency pause immediately.

## Emergency pause

Use the approved guard-provisioning workflow to atomically set these exact effective values for every active tenant/store/outlet scope:

| Guard | Safe incident value |
|---|---:|
| `uploads.stock_sheet.enabled` | `false` |
| `uploads.product_image.enabled` | `false` |
| `uploads.scan.enforce` | `true` |
| `uploads.product_image.public_variants.enabled` | `false` unless Security explicitly preserves already-validated image recovery |
| `uploads.emergency_pause` | `true` |

Verify create and finalize return the canonical feature-disabled problem and `upload_emergency_pause_active{env=...}` clears stale zeroes by reporting `1`. Emergency pause is not a worker/readiness freeze: already-finalized, clean uploads may continue through recovery and become ready, while unsafe or uncertain work remains non-ready. If the incident requires a worker/readiness freeze, treat it as active only when a separate deployment or worker control, its owner, and its recovery procedure are explicitly recorded for the incident. Do not infer that control from `uploads.emergency_pause`, and do not use V2-048 controls.

## Scanner outage or stale signatures

1. Keep the emergency pause active for new work when scanner integrity is uncertain.
2. Confirm the private scanner network endpoint and health check without recording its address or raw response.
3. Run bounded `zPING` and `zVERSION` probes. Evidence may contain only UTC observation time, parsed signature time, computed age, fresh/stale result, and command exit status.
4. Require a fresh signature timestamp no more than 24 hours old, no more than five minutes in the future, and a cache expiry of the earlier of observation plus five minutes or signature time plus 24 hours.
5. Compare sanitized effective `clamconf` values and deployment CPU/memory settings to `docs/release/production-readiness/v2-029/clamd-provisioning.md`.
6. Run clean synthetic and EICAR probes through the private staging path. Record only clean/infected/limit/failure outcomes.
7. If a separately documented worker/readiness freeze was applied, resume idempotent workers through that control; otherwise workers continue recovery. Confirm queue age decreases, lease reclaim rate settles, and no failed-validation or quarantined row becomes ready.

## Storage failure

1. Confirm the private bucket, Block Public Access, bucket-owner-enforced ownership, versioning, SSE-KMS, workload identity, CORS, OAC, and lifecycle controls from the sanitized provisioning evidence.
2. Do not print presigned fields, storage references, object keys, KMS identifiers, credentials, or provider error bodies.
3. Verify the storage-reference keyring through safe aggregate counts only: one primary key ID, retained decrypt-only keys, no duplicate ID/material, and every counted envelope authenticated against exact persisted context.
4. Unknown or corrupt envelopes remain fail closed. Do not introduce an online rewrap or early key retirement under V2-029.

## Worker and queue recovery

1. Confirm tenant-scoped work is still derived through `RunWorkerUnit` and the authoritative worker scope resolver.
2. Let expired leases be reclaimed idempotently; do not clear fencing fields manually.
3. Confirm `upload_worker_lease_reclaims_total` and `upload_scan_queue_oldest_age_seconds` return to their normal bounded range.
4. Retain quarantine, failed-validation, and audit evidence. Never force a state directly to ready.

## Restore service

Restore only after scanner freshness, scanner limits, storage controls, route/auth controls, worker recovery, and privacy scrub checks are fresh and passing. Clear `uploads.emergency_pause` last. Enable stock-sheet or product-image creation independently, leave scan enforcement true, and enable public variants only after the image recovery contract is verified. Monitor all V2-029 alerts for at least one complete operational window.

## Escalation

- Security: infection, unexpected public access, signature/config drift, credential/key exposure, or scrub failure.
- Backend: repeated processing, readiness, fencing, or transaction failures.
- SRE: scanner/storage outage, queue age, lease reclaim, resource pressure, or emergency-pause operation.
- Data: RLS, migration, tenant/store/outlet guard, or platform-action policy drift.
