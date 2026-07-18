# V2-033 Parser Rollback Drill

Status: `BLOCK_NOT_PRODUCTION_READY`

The stage-use override authorizes development and trusted staging preparation
only. It does not certify this drill or authorize production enablement.

## Required Trusted Staging Proof

The drill must be executed by `role:sre_oncall` against
`v2-033-staging-candidate-001` and produce a scrubbed, non-synthetic,
non-self-attested staging export proving:

- new parse starts blocked by `import.parser.emergency_stop`;
- in-flight workers cancelled at checkpoints;
- partial handoff remains absent;
- staged evidence and audit remain readable to authorized responders;
- published V2-024 reads and existing orders continue; and
- controlled recovery was verified after an idempotent clean replay.

The report must contain safe codes, states, counts, duration, execution
identity, timestamp, and reviewed-checkout binding only. It must not contain
source headers or values, product text, formulas, object keys, signed URLs,
file paths, sheet names, cursors, personal data, or secrets.

## Current Result

No trusted staging parser-rollback export is committed. The repository smoke
therefore fails closed, and the production-readiness packet must retain
`BLOCK_NOT_PRODUCTION_READY`. Synthetic/local evidence cannot change this
result.

## Exact Command

```powershell
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
```

Expected artifact after an authorized trusted staging execution:
`docs/release/production-readiness/v2-033/evidence/smoke.req_v2_033_rollback_001.parser-rollback.json`.
