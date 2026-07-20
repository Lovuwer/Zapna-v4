# V2-016 Plan 01 Picking-Policy Review

Review date: 2026-07-20

Reviewed SHA: `901f954810ab5d632c753716c2faeb261b496058`

Parent/plan-set base: `46e01c11bdda6f8af25c6af160b4e5c49e705895`

Remediation commit: `901f954810ab5d632c753716c2faeb261b496058`

## Scope reviewed

This independent review covers only the Plan 01 task-local picking policy and
its deterministic contract fixtures:

1. `services/core/internal/picking/decide.go`
2. `services/core/internal/picking/decide_test.go`
3. `services/core/internal/picking/doc.go`
4. `services/core/internal/picking/problems.go`
5. `services/core/internal/picking/projection.go`
6. `services/core/internal/picking/projection_test.go`
7. `services/core/internal/picking/testdata/cancel-before-action.json`
8. `services/core/internal/picking/testdata/claim-loser.json`
9. `services/core/internal/picking/testdata/claim-winner.json`
10. `services/core/internal/picking/testdata/packed-delivery-input.json`
11. `services/core/internal/picking/testdata/packed-pickup-input.json`
12. `services/core/internal/picking/testdata/picked-input.json`
13. `services/core/internal/picking/testdata/pickup-payment-and-collection-input.json`
14. `services/core/internal/picking/testdata/release-boundary.json`
15. `services/core/internal/picking/testdata/unavailable-input.json`
16. `services/core/internal/picking/testdata/wrong-picker.json`
17. `services/core/internal/picking/types.go`
18. `services/core/internal/picking/types_test.go`

The owning product specification is V2-016. V2-003 remains the order-lifecycle
and cancellation-versus-first-Picked transaction authority. V2-004 owns later
persistence, RLS, idempotency, and runtime integration; V2-026 owns
authentication and picker authorization; V2-050 owns public contracts and
generated clients. This slice introduces none of those foundations.

Forbidden dependencies remain absent: no unmerged donor code, persistence,
route wiring, generated clients, stock mutation, refund/payment decision,
rider assignment, offline mutation queue, or order-lifecycle legality was
added.

## Initial findings and remediation

The first independent review found four material defects:

- Own-active tasks were missing from the queue projection.
- Wrong-picker failures returned `permission.denied`, leaking object
  existence.
- Caller-controlled `IsReplay` and reconstructed replay output duplicated
  idempotency authority that belongs to the later transaction owner.
- Privacy tests searched only a few insensitive key prefixes and did not prove
  that PII-bearing input fields were rejected.

Commit `901f954810ab5d632c753716c2faeb261b496058` corrected every finding:

- `QueueProjection` now includes authorized claimed/picking assignments, keeps
  terminal and unassigned active tasks out, publishes status, and documents
  its tenant/outlet and actor-scoping precondition. Projection tests cover
  available, release-boundary, active, unassigned, terminal, ordering, and
  stable cursor behavior.
- Wrong-picker and absent-assignment guards now return `object.not_found`;
  unit and contract-fixture expectations match.
- `IsReplay` and `Replay` were removed. Same-picker retries now return the
  normal claim conflict without reconstructing events or facts, while a
  duplicate cancellation is a deterministic empty-output no-op. Reflection
  tests prevent policy-level replay authority from returning.
- Input and fact JSON use exact key allowlists. Fake Indian phone, address,
  OTP, and device-token fields are rejected by strict decoding and their
  values are proved absent from serialized policy outputs.

Fresh re-review of the remediated diff returned `NO_MATERIAL_FINDINGS`.

## Independent verification

Immutable worker snapshot:
`/home/jtkongogle25_gmail_com/snapshots/V2-016-plan02-remediation-final1`

Snapshot source hash:
`65818ad571ec6e9fbc42afde852aec996b3ba0c7bf5429bf088ba7e8739e5f5c`

- `GOMAXPROCS=1 go test -p=1 ./internal/picking -count=1` — exit `0`.
- `GOMAXPROCS=1 go vet -p=1 ./internal/picking` — exit `0`, silent.
- `GOMAXPROCS=1 CGO_ENABLED=1 go test -race -p=1 ./internal/picking -count=1`
  — exit `0`; package passed in `1.029s`.
- `gofmt -d services/core/internal/picking` — exit `0`, no diff.
- `git diff --check 46e01c1..901f954` — exit `0`.
- `git status --short` — exit `0`, worktree clean.

The required `gpt-5.6 Luna` high-reasoning re-review found
`NO_MATERIAL_FINDINGS`. Two fresh internal re-review surfaces also found
`NO_MATERIAL_FINDINGS`: policy/ownership/security, and
tests/fixtures/executability.

## Verdict

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The production-readiness block is not a remaining Plan 01 defect. V2-016 Plans
03–17 and their independent reviews remain incomplete, and the required
external contracts must be merged before their dependent slices may execute.
This review does not claim that V2-016 is implemented or production ready.
