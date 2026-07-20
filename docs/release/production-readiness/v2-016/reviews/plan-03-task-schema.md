# V2-016 Plan 03 Task-Schema Review

Review date: 2026-07-20

Reviewed implementation SHA:
`57620d58fda09fe52db2d0fb420c505900469248`

Plan 03 base:
`9ceb420c7534105413ca2ad5869ac7298d525cb9`

Implementation and remediation history:

- `dff0a7a` — original picking-task schema and PostgreSQL integration proof.
- `8a9d91e` — PII, RLS-role, cleanup, claimant-bound, and timeout hardening.
- `4095f75` — append-only protection and proof for owner `TRUNCATE`.
- `0d22747` — promoted negative SQL checks to required failure invariants in
  the executable plan.
- `57620d5` — bound the verifier to exact SQLSTATE and constraint/trigger
  identities and corrected the payload-size proof.

## Scope and ownership

This independent review covers only:

1. `services/core/migrations/202607200016_v2_016_picking_tasks.sql`
2. `services/core/internal/picking/postgres_integration_test.go`
3. The Plan 03 failure-invariant clarification in
   `docs/plans/V2-016/V2-016-03-task-schema-and-rls.md`

V2-016 owns the task projection, claim state, and append-only task facts.
V2-004 owns PostgreSQL runtime, tenant context, RLS, and transaction
foundations. V2-068 remains the order and order-line authority. V2-026 owns
authentication and picker authorization, V2-050 owns public contracts and
generated clients, and V2-001 owns release evidence conventions.

The reviewed migration adds only `picking_task` and `picking_task_event`. It
does not add an order FK while V2-068 is unmerged, an order-line table, stock
authority, payment/refund state, idempotency storage, audit/outbox storage,
HTTP/runtime wiring, or a parallel tenant/auth foundation. Only Plan 13's
reserved `202607210016_v2_016_picking_order_fk.sql` may add the tenant-scoped
order FK after the owning order-root contract merges.

## Initial material findings and corrections

Independent review found these valid material defects before closure:

- `reason_code` was a free-form event payload channel that could smuggle an
  Indian phone number, OTP, payment identifier, or device token.
- Event RLS tests did not prove a cross-tenant write was rejected.
- The integration application role was passwordless, weakening the fidelity of
  the forced-RLS proof.
- Database and role cleanup errors were ignored.
- Picker/actor identifiers were unbounded.
- The table owner could bypass row triggers with `TRUNCATE`, violating the
  append-only claim.
- The payload-size test used a disallowed key, so the key allowlist could reject
  the row before the size constraint and produce a false-positive test.

The final implementation corrects each finding:

- Event payloads now permit only the bounded, typed `fulfilment_mode` key.
  Tests reject raw and `reason_code`-smuggled phone, OTP, payment-ID, address,
  and device-token values with SQLSTATE `23514` and
  `picking_task_event_payload_keys_check`.
- Task and event cross-tenant writes are exercised through the application
  role, while missing and wrong tenant contexts fail closed.
- Every test database uses a randomly passworded `LOGIN NOSUPERUSER
  NOBYPASSRLS` owner/application role. Tests inspect the live role and require
  a password, `rolsuper = false`, and `rolbypassrls = false`.
- Cleanup has bounded contexts, reports close/terminate/drop failures, and the
  evidence run proves zero leftover V2-016 databases and roles.
- Assigned-picker and event-actor values must be trimmed, nonempty, and at most
  256 characters.
- Statement-level `BEFORE TRUNCATE` and row-level `BEFORE UPDATE OR DELETE`
  triggers raise SQLSTATE `23514` with
  `picking_task_event_append_only`; tests prove all three mutations fail and
  the event survives.
- The size verifier now overfills the allowed `fulfilment_mode` key and requires
  SQLSTATE `23514` plus
  `picking_task_event_payload_size_check`.

The exact SQLSTATE/constraint assertions also cover tenant/store/outlet
lineage, duplicate order and event identity, orphan/wrong-task facts, event
type/sequence, payload shape/keys/values, and append-only behavior. These are
now executable failure invariants rather than incidental error assertions.

## Schema, transaction, and rollback review

Both tables enable and force RLS with tenant `USING` and `WITH CHECK`
policies. `picking_task` preserves composite tenant/store/outlet lineage to the
canonical outlet and unique tenant/task and tenant/order identities.
`picking_task_event` preserves tenant/task lineage, unique tenant/event
identity, and unique result-version/command-sequence identity.

The deterministic claim proof uses two connections against the same released
task. Exactly one claimant advances the task to `picking`, assigns the picker,
and increments the version. The committed result contains ordered internal
facts `picking.task.claimed` sequence 1 and `picking.task.started` sequence 2 at
the same result version; the loser maps to `picker.claim_conflict`. The lock
observer, result drain, and rollback helpers are bounded by timeouts.

Up/Down/Up is exercised. Down removes triggers, policies, events, the trigger
function, and tasks in dependency order. Stable release ordering and its
tenant/store/outlet/state/release/order index are covered. No order FK or
picking-line authority is present.

## Immutable verification evidence

Worker snapshot:
`/home/jtkongogle25_gmail_com/snapshots/V2-016-plan03-invariants-green1`

Evidence directory:
`/home/jtkongogle25_gmail_com/evidence/V2-016-plan04-closure-57620d5-run6`

Migration SHA-256:
`a2c21bf2e41a003a4f78ead852b7762ce4cff1ceb3260462454ce43afa425015`

PostgreSQL test SHA-256:
`e23c5bd9061f7479ffe00a6b305d835c5fb74eeb248653185be311509e9e978b`

The database URL was injected as a secret and was not printed.

- `GOMAXPROCS=1 go test -p=1 ./internal/picking -run
  TestPostgresEventIntegrity -count=1` — exit `0`; passed in `2.002s`.
- `GOMAXPROCS=1 go test -p=1 ./internal/picking -run TestPostgres -count=1`
  — exit `0`; passed in `11.282s`.
- `GOMAXPROCS=1 go test -p=1 ./internal/picking -count=1` — exit `0`;
  passed in `9.517s`.
- `GOMAXPROCS=1 go vet -p=1 ./internal/picking` — exit `0`, silent.
- `corepack pnpm db:migration:check --report json --spec V2-016` — exit
  `0`; `71` passed, `0` failed, `0` warnings.
- Cleanup inspection — exit `0`; `0` leftover V2-016 roles and `0` leftover
  V2-016 databases.
- `git diff --check` — exit `0`.
- `git status --short` — exit `0`; the verified implementation worktree was
  clean.

## Independent review closure

Two independent closure surfaces reviewed the final slice:

1. RLS, tenant isolation, migration ownership, append-only behavior, PII, and
   rollback.
2. Claim concurrency, exact failure invariants, test determinism, cleanup, and
   executable evidence.

Both found no remaining code P0-P2 defects. The required independent
`gpt-5.6 Luna` review ran at `xhigh` because the slice contains RLS and a
migration. Its final static review found no code P0-P2 defects. After the fresh
immutable evidence run, its exact closure output was:

```text
NO_MATERIAL_FINDINGS
slice_scope_verdict=APPROVE_SLICE_SCOPE
production_readiness_verdict=BLOCK_NOT_PRODUCTION_READY
```

## Verdict

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The production-readiness block is not a remaining Plan 03 defect. Plan 05 is
still blocked on its unmerged external contract prerequisites, and Plans
05–17 retain their own implementation, integration, release, and independent
production-readiness gates. This artifact does not claim that V2-016 is
implemented or production ready.
