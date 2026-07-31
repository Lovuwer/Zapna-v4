# V2-035 Plan 03: Persistence, Run Service, And Worker Recovery

## Migration and owned files

After a fresh global/applied-ledger scan, create
`services/core/migrations/202607310035_v2_035_mapping_suggestions.sql`.

Create:

- `mapping_run`, `mapping_suggestion`, `mapping_profile`, and
  `mapping_guard_policy`;
- `services/core/internal/db/queries/v2_035_mapping.sql`;
- `services/core/sqlc.v2_035.yaml` and generated
  `services/core/internal/db/v2035sqlc/**`;
- mapping-owned `store.go`, `store_postgres.go`, `service.go`, `worker.go`, and
  focused tests.

Do not edit the crowded global SQLC module unless the serialized database
contract review explicitly requires it.

## Schema contract

- [ ] Every table carries tenant/store/outlet scope, forced RLS, least
  privileges, composite scoped foreign keys, and no existence leak.
- [ ] Runs bind the exact parse run, immutable import kind, sample hash, input
  snapshot hash, rules version, provider/model metadata, and state version.
- [ ] Suggestions use typed column/staged-row refs, allowlisted targets,
  confidence `0..100`, review state, and reviewer identity where reviewed.
- [ ] Profiles contain validated mappings; at most one active profile exists
  per tenant/store/outlet/import kind.
- [ ] No catalog/stock FK or mutation authority is introduced.
- [ ] Down is expand-only/fail-closed according to current migration policy.

## Transaction and recovery contract

1. A tenant transaction reads the audited V2-033 sample, creates the run, and
   stores deterministic suggestions.
2. Commit.
3. Optional provider I/O occurs outside every transaction.
4. A second tenant transaction locks/rechecks run state/version and snapshot
   hash, validates the complete provider result, and stores all proposals
   atomically.
5. Duplicate/retried delivery is harmless through run/version/provider-result
   uniqueness and V2-004 idempotency.

Emergency stop blocks new provider calls and activation but preserves reads,
review history, deterministic results, and recovery.

## Required tests

- [ ] Clean migration, upgrade from predecessor, checksum/identifier, ACL,
  forced-RLS, no-context and cross-tenant denial.
- [ ] Same-key exact replay, conflicting replay, retry/restart, duplicate
  worker delivery, stale version, snapshot drift, crash before/after provider,
  and provider-outside-transaction proof.
- [ ] Whole provider response rollback on any invalid element.
- [ ] Guard disable/read/recovery behavior.

## Focused verification

The Plan 03 slice also registers an exact V2-035 profile in the shared
database migration gate. Its focused tests must prove the profile accepts the
owned migration/query surface and rejects drift in the worker resolver,
forced-RLS contract, and provider-recovery queries. This serialized expansion
must preserve every existing spec profile.

```powershell
corepack pnpm db:migration:check --report json --spec V2-035
Push-Location services/core; go test ./internal/mapping ./internal/db -run "Test.*(V2035|MappingPostgres|MappingRLS|MappingTenant|MappingIdempotency|MappingRun|MappingWorker|EmergencyStop|ProviderOutsideTransaction)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Run through the worker; run `git diff --check` locally. Commit as
`feat(v2-035): persist recoverable mapping runs`.
