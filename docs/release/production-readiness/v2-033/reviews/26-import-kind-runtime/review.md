# V2-033 Plan 27 Import Kind Runtime Review

## Result

Independent `codex-auto-review` review at `xhigh` approved the repaired Plan 26
source head `b39431b33af49f3ebb6a076e2e35c3c7ceb6843e` against review base
`77b5894c82a6ff29599edeac58cb01cac8301ad2`. The reviewer was read-only,
made no repository edits, and found no remaining P0, P1, P2, or P3 finding.

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 28 is the next authorized V2-033 plan. This checkpoint does not approve
full V2-033 production readiness.

## Historical Findings And Repairs

- P2 worker rollout fence: Plan 26 initially appended `import_kind` to the
  deployed stock-sheet worker idempotency key. The repair preserves the exact
  historical stock-sheet key while fresh-produce uses an additional closed-kind
  component. A live PostgreSQL regression seeds completed and in-progress
  durable records, proves replay/fencing across rollout, performs no verified
  source read, and observes no parse-run mutation.
- P2 privilege-fixture cleanup: the V2-033 wrapper initially called its base
  cleanup before removing temporary shared-role memberships. The repair uses a
  bounded cancellation-independent context, closes login pools, revokes schema,
  database, and group grants, drops the disposable logins, and only then invokes
  the base database/application-role/advisory-lease cleanup. A canceled-cleanup
  regression proves zero leaked logins and successful subsequent allocation.
- The first repair reproduction correctly reached the new replay and
  in-progress branches, then exposed an RLS-unsafe test assertion and missing
  database/schema privilege revocation in the fixture cleanup. Those harness
  defects were repaired in separate scoped commits before final verification.

## Verification Reviewed

- Unit gate: exit `0`; `importparser 0.075s`, `jobs 0.036s`, `cmd/core 0.047s`.
- Integration gate: exit `0`; `importparser 22.021s`, `cmd/core 3.752s`.
- Expanded V2-004 foundation gate: exit `0`; package `19.727s`.
- Focused worker rollout regression: exit `0`; package `3.258s`.
- Focused canceled-cleanup regression: exit `0`; package `5.471s`.
- Teardown: fixture databases/application roles/login roles/grants
  `0/0/0/0`; containers/listeners `0/0`.
- `git diff --check`: exit `0`.

Exact commands and remote artifacts are recorded in
`verification-commands.json`.

## Residual Gates

- `future_full_spec_gate`: V2-033 Plans 28-32 must complete the V2-050
  exception, OpenAPI/generated-client/runtime integration, consolidated
  evidence, and final independent production-readiness review.
- `external_evidence`: representative pilot sheets and trusted staging,
  guard, rollback, and operational evidence remain unavailable.
- `inherited_global`: V2-004 full production migration-authority readiness is
  not approved by this bounded compatibility review.

These residual gates do not block the reviewed Plan 26 slice or Plan 28.
