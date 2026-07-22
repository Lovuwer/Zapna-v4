# V2-068 Plan 02 Deep Contract Review

Reviewer: `codex-gpt-5.6-luna-plan02`

Model: `gpt-5.6-luna`

Reasoning effort: `high`

Reviewed base: `cc163992522f5a166f0c5d533aafa8e5122683b0`

Reviewed head: `d70d31443703560c0cbaf5d29a00f1be48df3de5`

Reviewed at: `2026-07-21T17:06:47Z`

## Verdict

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

No current P0-P2 finding remains in the Plan 01 slice. This approval covers only the transaction-free `orderroot` contract, vocabulary, value objects, response sealing, and executable fixtures. It is not an implementation-wide or production-readiness approval.

The required read-only Luna pass independently reviewed the exact head at reasoning effort `high`; the earlier generic GPT-5 diagnostic review supplied finding input but is not the approval authority recorded here.

## Scope reviewed

- Active V2-068 specification, Plan 00, Plan 01, Plan 02, repository instructions, V2 foundation guide, and the complete base-to-head diff.
- All fourteen public interface methods and their route/job justification; command/result scope; absence of exported transaction, repository, lock, SQL, or provider authority.
- Exact guards, problem vocabulary and lifecycle mappings, paise/whole-pack arithmetic, immutable response bytes, fixture strictness, privacy exclusions, and authoritative source metadata.
- Executable fixture derivation for cart totals, stock, admission, lifecycle transitions/effects, rejection mappings, and replay semantics.
- V2-003 reuse for admission, cancellation, payment, picking, fulfilment, and reorder, including exact timeline/effect assertions and adversarial tamper rejection.
- Separate V2-004 request identity and applied-fact identity, canonical metadata-derived fact fingerprints, conflict coordinates, recorded outcomes/effect cardinality, and same-semantic-request A/B replay with the same request fingerprint.

## Historical finding-resolution ledger

1. `fixture_executability` (P1): initial fixtures only decoded and checked names. The implementation added executable evaluators and corruption regressions in `f0469bec4f0798a5b855e53123d5046146824b5c`, followed by stronger invariants in `5d65905e2a0fcbf95a1903eb8b3ef1792a7e4130`.
2. `lifecycle_authority` (P1): fixture-local post-admission transition authority duplicated V2-003. The plan and implementation were corrected through `9d13cdf4f70be9f48a5916d81b542ddd748ae802` and `25f961cc3e0f5222200dcf6cf075bf871e3aed95` to call the merged decisions and reduce their returned timeline/effects.
3. `money_authority` (P2): subtotal was trusted from compact fixture output. `25f961cc3e0f5222200dcf6cf075bf871e3aed95` derives unit paise times whole-pack quantity and rejects MRP/arithmetic drift.
4. `cancellation_replay` (P2): cancellation replay used a fabricated empty result. `3de5d78804bed92825ebeadabccc84e3d2263d32` and `2af52d9a3a41db85dd6edea8d921362297c146df` replaced it with executable request replay and exact effect/timeline checks.
5. `idempotency_scope` (P2): cancellation replay used the admission scope. `5b56e62967bb2eeb6ea63f7880a42171eb3e9e66` and `5aace37b4913b1ba875fbd5c13972cc9885407d3` bind cancellation to `orders.cancel.v1` and separate request from applied-fact identities.
6. `applied_fact_record` (P2): applied-fact replay initially retained presence without all conflict coordinates, the stored outcome, or original effect cardinality. `d2bcaf2295b21d346d7c88e0bcd2fbd1727d9b80` and `76bcefd0c2304977541a9a3fa61fe2b8845275ea` persist and verify those values.
7. `fact_fingerprint_authority` (P2): the applied-fact fingerprint reused or self-verified request identity. `95cd40a63e45f2f9decf5796afc91fd18a2a64b7`, `8f64cd8c3bcb517c34f2225f3e3ec4e5a3fcf6ba`, `3848d78f3b5714eaf430e137d2a7c7678ddead3a`, and `639a40f690f5a72414bf5fd2ab924a06c0ab427a` establish the independent canonical encoder, fixed digest vector, all-field/time-zone/nil mutations, and fact-free request key.
8. `applied_fact_replay_composition` (P2): the cancellation composition rejected a valid stored applied-fact result and never exercised it beneath a new request identity. `d05b400f8aa2782f650d99b5de17128bb328e50c` and `32797c4870591005640cc7513914ac611bdf2f53` added the A/A-replay/B/B-replay composition and preserved the recorded result with zero new effects and one V2-003 call.
9. `admission_lifecycle_authority` (P2): admission state was selected by a fixture-local payment-mode switch. `d05b400f8aa2782f650d99b5de17128bb328e50c` and `32797c4870591005640cc7513914ac611bdf2f53` delegate every eligible case to `orderlifecycle.DecideAdmission` and reject tampered state/timeline output.
10. `request_fingerprint_semantics` (P2): request B initially changed the V2-004 canonical request fingerprint merely because its idempotency key differed. `6c0969764b6b6af13c4d54ad02eba404eb049c43` and `d70d31443703560c0cbaf5d29a00f1be48df3de5` retain the same semantic request fingerprint, vary only the request identity, and assert original effect cardinality at all four stages.

## Verification

Fresh verification ran on cached worker `zapna-v2-029-test` from exact checkout `/home/jtkongogle25_gmail_com/zapna-v2-068-baseline-74f3d881` at the reviewed head. The package test, vet, specification gate, and base-to-head diff check all exited `0`. Exact command records are in `verification-commands.json`.

## Remaining production blockers

Plan 01 intentionally contains no persistence, migration, live PostgreSQL/RLS, transaction/concurrency, HTTP/runtime registration, Linux race, staging/provider, observability, rollback, or release evidence. Those remain owned by later plan/review pairs and the final production-readiness review.
