# V2-033 Parser Rollback Drill

Status: `BLOCK_NOT_PRODUCTION_READY`

The stage-use override authorizes development and trusted staging preparation
only. It does not certify this drill or authorize production enablement.

## Required Trusted Staging Proof

The drill must be executed by `role:sre_oncall` against
`v2-033-staging-candidate-001` and produce a scrubbed, non-synthetic,
non-self-attested staging export. It must bind the exact protected artifact
path/digest, reviewed checkout, execution subject, staging environment, and
both `stock_sheet` and `fresh_produce_sheet`. For each kind it proves:

- new parse starts blocked by `import.parser.emergency_stop`;
- in-flight workers cancelled at checkpoints;
- partial handoff remains absent;
- staged evidence and audit remain readable to authorized responders;
- published V2-024 reads and existing orders continue; and
- controlled recovery was verified after an idempotent clean replay.

The healthy result for one kind cannot stand in for the other. Existing staged
evidence must remain readable under its original immutable kind.

The report must contain safe codes, states, counts, duration, execution
identity, timestamp, and reviewed-checkout binding only. It must not contain
source headers or values, product text, formulas, object keys, signed URLs,
file paths, sheet names, cursors, personal data, or secrets.

## Current Result

On 2026-07-19 the fixed 8-vCPU cloud worker exercised the parser rollback,
cancellation, transaction, and scrub fail-closed invariants against the exact
source commit `7327aa87569f3cb2dae31327464fc4173702e2f2`. The focused Go command
passed. A disposable PostgreSQL 16.8 instance with separate migrator, runtime,
raw-executor, and maintenance identities also passed the complete V2-033
integration test prefix.

The repository staging smoke was then executed exactly as documented below. It
exited `1` and failed closed because the worker had neither a staging endpoint
nor the protected detached external-evidence manifest. This is the expected
safe behavior, not a trusted staging drill result.

No trusted staging parser-rollback export is committed. The
production-readiness packet must therefore retain
`BLOCK_NOT_PRODUCTION_READY`. Disposable/synthetic evidence cannot replace the
SRE-controlled signed staging proof.

Code/config rollback keeps emergency stop active, drains workers and traffic,
and deploys a v1-compatible application revision while retaining the additive
database schema. Migration `Down` is prohibited and must fail with
`v2_033_import_kind_expand_only` without changing any schema or data object.

Privacy-safe command results and SHA-256 bindings are recorded in
`evidence/7327aa8/cloud-worker-summary.json`. The failed smoke result is
recorded in
`evidence/smoke.req_v2_033_rollback_001.parser-rollback.json`.

## Exact Command

```powershell
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
```

Expected artifact after an authorized trusted staging execution:
`docs/release/production-readiness/v2-033/evidence/smoke.req_v2_033_rollback_001.parser-rollback.json`.
