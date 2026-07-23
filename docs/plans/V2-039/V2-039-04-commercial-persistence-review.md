# V2-039 Plan 04: Persistence, RLS, and Immutability Review

## Reviewer split

Run two independent read-only Luna reviewers in parallel at `xhigh`:

- **RLS/paise reviewer:** constraints, ACL, forced RLS, composite outlet scope,
  runtime role, and leakage/fail-closed behavior.
- **immutability/concurrency reviewer:** append-only versions, trigger defense,
  indexing, migration allocation, initial state, rollback, and later lock seam.

The scopes are distinct. Neither reviewer edits files or approves its own work.
Required skills: Ponytail `full`, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, `zapna-paise-discipline`,
`zapna-with-tenant`, and `verification-before-completion`.

## Required evidence

Review the Plan 03 commit, owning spec, remediated V2-004 authority commit, SQL,
and fresh worker evidence. Confirm:

- exact migration reservation and authority allocation;
- all three database invariants and positive version;
- forced RLS plus canonical tenant policy;
- `NOBYPASSRLS` cross-tenant and missing-context tests;
- no `UPDATE`/`DELETE` runtime grant and trigger rejection under owner/migrator;
- composite outlet FK and deterministic current-read index;
- no default row, current pointer, JSON configuration, generic platform, or
  copied V2-068 DDL;
- non-destructive rollback and safe error/log behavior.
- plan executability: exact migration/tests, remediated authority prerequisite,
  reproducible RED/GREEN order, runnable commands, and checkpoint ownership.

Focused reproductions, when required, run through the worker:

```sh
go test ./services/core/internal/commercialconfig -run '^TestV2039SchemaIntegration/(forced_rls|immutable|paise_constraints)$' -count=1
```

## Verdict

Each reviewer returns `APPROVE_PLAN_03` or `BLOCK_PLAN_03`. A block contains
only reproduced P0-P2 findings with exact evidence and minimum remedy.
Conditional approval is a block. The planning owner confirms findings,
repairs, reruns affected gates, and obtains fresh independent approval from
both scopes.
