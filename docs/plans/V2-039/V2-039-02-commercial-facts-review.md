# V2-039 Plan 02: Commercial Facts Review

## Reviewer, inputs, and independence

Use one independent read-only Luna reviewer at `high`. The Plan 01 implementer
cannot review or approve it.

Inputs:

- V2-039 specification and Plan 00;
- Plan 01 and its exact commit;
- scoped diff and fresh verification ledger; and
- current `catalog.Paise` and `tenantscope.Scope` definitions.

Required skills: Ponytail `full`, `domain-modeling`, `golang-security`,
`golang-testing`, `zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Review questions

1. Are all three values the existing signed integer `catalog.Paise`, with no
   float, decimal/currency conversion, new money type, or arithmetic?
2. Do production validation and tests prove canonical scope, positive
   `int64` version, minimum `> 0`, fee `>= 0`, and threshold `>= minimum`?
3. Are errors stable and free of scope IDs, fact values, and raw input?
4. Is the fixture strict, deterministic, bounded, and reusable by V2-068
   without adding quote behavior to V2-039?
5. Are scheduled activation, defaults, generic configuration, persistence,
   mutation, HTTP, runtime wiring, promotion, and coupon concepts absent?
6. Are file ownership and the module interface minimal enough that Plans 03,
   05, and 09 extend through new files?
7. Is Plan 01 executable exactly as written: compile-valid types/imports,
   meaningful RED/GREEN order, selectors that match named tests, correct Go
   working directory, worker-only Go commands, local diff check, and scoped
   checkpoint?

## Focused reproduction

Run only if needed to prove a suspected P0–P2, through
`zapna-cloud-worker` from `services/core`:

```sh
go test ./internal/commercialconfig -run '^TestFactsValidate/' -count=1
go test ./internal/commercialconfig -run '^(TestCommercialConfigurationFixture|TestCommercialConfigurationArchitecture)$' -count=1
```

## Verdict

Return exactly:

```text
APPROVE_PLAN_01
```

or:

```text
BLOCK_PLAN_01
```

A block lists only evidenced P0–P2 findings with exact file/line, failure
class, violated invariant, reproduction or direct proof, and minimum
correction. Conditional approval is a block. Confirm findings before repair,
rerun affected Plan 01 gates, and obtain a fresh independent review.
