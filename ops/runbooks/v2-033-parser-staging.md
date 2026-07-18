# V2-033 Parser Staging Runbook

Owner: Import Platform
On-call: `role:sre_oncall`
Production state: default off; `BLOCK_NOT_PRODUCTION_READY`

## Scope

V2-033 reads only a V2-029 clean `stock_sheet` through the opaque readiness
boundary, parses CSV/XLSX, and writes immutable tenant-scoped staging evidence.
V2-024 remains the only published catalog, stock, checkout, and order authority.

The stage-use override permits development and trusted staging preparation. It
does not authorize production enablement or replace V2-029, pilot, role,
rollback, or independent-review evidence.

## Safe Telemetry

Allowed labels are bounded `format`, `state`, stable `code`, and bounded
`result`. Logs may include request ID, access-controlled opaque IDs, parser
version, safe state/code, counts, duration, and a short digest prefix.

Never emit source headers or values, normalized product text, formulas, object
keys, signed URLs, file paths, checksums, sheet names, cursors, personal data,
secrets, or tenant/store/outlet/upload/run/row/actor IDs as metric labels.

## Alerts

Every alert routes here and pages Import Platform for:

- sustained parser failure or worker retry growth;
- unsafe-file or checksum-mismatch spikes;
- RLS denials;
- timeout, row, memory, or spool-resource limits;
- emergency cancellation failures; or
- any raw-value or scrubber invariant failure.

Treat raw-value/scrubber alerts as a privacy incident: set emergency stop,
restrict evidence access, preserve audit metadata, and do not copy source data
into tickets or chat.

## Enablement Order

All guards start off. Enable only after the preceding evidence is review-clean:

1. V2-004/V2-026/V2-050 foundations and V2-029 production-readiness proof.
2. Representative scrubbed pilot CSV and XLSX with fixture/oracle digests.
3. `import.parser.enabled` for the CSV pilot.
4. Internal tenant rollout.
5. XLSX safety fixtures, then `import.parser.xlsx.enabled`.
6. `import.parser.safe_raw_values.enabled` last, only after explicit approval.

Never enable while `import.parser.emergency_stop` is active.

## Incident And Rollback

1. Set `import.parser.emergency_stop`.
2. Confirm new parse starts fail with `import_parser.feature_disabled`.
3. Confirm workers cancel at checkpoints and no incomplete run becomes eligible
   for sample or handoff.
4. Keep staged evidence and audit readable to authorized responders.
5. Confirm published V2-024 reads and existing orders remain healthy.
6. Run the trusted staging parser-rollback smoke and retain its scrubbed report.
7. Diagnose from bounded metrics and safe codes. Do not inspect storage
   authority through V2-033.

## Controlled Recovery

Recovery requires the incident owner and SRE on-call to verify the cause is
fixed, replay a clean parse idempotently in trusted staging, prove no partial
handoff, confirm V2-024/order continuity, and rerun the same rollback smoke.
Clear emergency stop only after those checks pass and the evidence is bound to
the reviewed checkout.

## Evidence Command

```powershell
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
```

The command intentionally fails unless the protected staging environment
supplies all three inputs below:

- `ZAPNA_V2_033_EXTERNAL_EVIDENCE_MANIFEST`: absolute path to the canonical
  external evidence manifest.
- `ZAPNA_V2_033_EXTERNAL_EVIDENCE_SIGNATURE`: absolute path to its detached
  Ed25519 signature.
- `ZAPNA_V2_033_EXTERNAL_EVIDENCE_PUBLIC_KEY`: protected-environment Ed25519
  SPKI public key encoded as canonical base64.

The manifest and signature must remain outside the repository with private
permissions. Repository-authored JSON, evidence-supplied keys, unknown fields,
PII, stale or mismatched digests, and incomplete rollback assertions fail
closed.
