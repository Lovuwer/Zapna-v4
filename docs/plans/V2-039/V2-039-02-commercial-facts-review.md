# V2-039 Plan 02: Commercial Facts Review

## Reviewer and scope

Use an independent read-only Luna reviewer at `high`. The implementer cannot
review or approve Plan 01. Review only the Plan 01 commit and owning spec.

Required skills: Ponytail `full`, `domain-modeling`, `golang-security`,
`golang-testing`, `zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Review questions

1. Are all three values `catalog.Paise`/`int64`, with no floats, decimal
   conversion, second money type, or overflow-prone arithmetic?
2. Do both contract and tests prove minimum `> 0`, fee `>= 0`, threshold
   `>= minimum`, canonical scope, positive version, and non-zero effective time?
3. Is the fixture strict, deterministic, bounded, and reusable by V2-068
   without putting a quote calculator into V2-039?
4. Does the package avoid generic configuration, promotion, coupon, discount,
   pricing, HTTP, persistence, mutation, and runtime-wiring concepts?
5. Do errors avoid tenant IDs, outlet IDs, raw inputs, and paise values?
6. Are file ownership and public API minimal enough that Plans 03 and 05 can
   extend the package without editing Plan 01 files?
7. Is Plan 01 executable as written: exact files, compile-valid type choices,
   ordered RED/GREEN tasks, expected results, focused commands, and checkpoint
   ownership?

## Focused reproductions

Run only when needed to prove a suspected material defect:

```sh
go test ./services/core/internal/commercialconfig -run '^TestFactsValidate/' -count=1
go test ./services/core/internal/commercialconfig -run '^TestCommercialConfigurationFixture$' -count=1
```

All executable review commands run through `zapna-cloud-worker`.

## Verdict

Return exactly `APPROVE_PLAN_01` or `BLOCK_PLAN_01`. A block lists only
reproduced P0-P2 findings with exact file/line, violated invariant, evidence,
and minimum correction. Conditional approval is a block. The planning owner
confirms each material finding, repairs Plan 01, reruns its focused gates, and
requests a fresh independent review until no valid P0-P2 finding remains.
