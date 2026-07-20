# V2-016 Plan 17: Independent Production-Readiness Review

> **For the independent reviewer:** Use `using-git-worktrees` for read-only branch `codex/v2-016-17-readiness-review`, then `requesting-code-review`, `verification-before-completion`, and `review-failure-invariants`. Apply Ponytail review mode to flag needless machinery, but do not trade away correctness or evidence.

**Goal:** Independently decide whether the implemented V2-016 scope is safe to merge and operate.

**Architecture:** This is a read-only review. It validates the active spec, ownership seams, merged dependency contracts, fresh evidence, security/privacy, rollback, observability, and failure behavior. It implements no fixes and grants no conditional approval.

**Tech Stack:** Git diff, repository gates, Go/Postgres evidence, Expo/Android evidence, OpenAPI drift, production-readiness packet.

---

## Scope, evidence, and ownership

Review all files changed by Plans 01-15 and:

```text
docs/specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md
docs/agent-guides/v2-foundation-spec-usage.md
docs/plans/V2-016/**
docs/plans/phase1-architecture-hardening/00-plan-index.md
docs/release/production-readiness/v2-016/**
```

The reviewer owns only `docs/release/production-readiness/v2-016/reviews/v2-016-independent-production-readiness.json`, validated as UTF-8 JSON with fields `schema_version`, `reviewed_sha`, `reviewer`, `model`, `reasoning_effort`, `verdict`, `commands`, `artifact_digests`, `dependency_shas`, `findings`, and `signed_at`. The implementation worktree must not edit it. Owning foundations are V2-001/V2-004/V2-026/V2-050; product authorities are V2-003/V2-068/V2-071/V2-028/V2-038/V2-012. V2-048 and all Plan 00 forbidden scope remain forbidden.

## Ordered review tasks

### Task 1: Prove dependency and ownership integrity

**Required skills:** Ponytail review, `codebase-design`, `code-review`, `zapna-with-tenant`, `zapna-idempotency-pattern`.

1. Verify every dependency is merged, not imported from a worktree.
2. Trace transaction ownership and confirm no second order/line/stock/refund/payment/delivery/session authority.
3. Confirm product slices own disjoint paths/migrations and shared files were changed only by their integration owner.
4. Reject P0-P2 duplicate authority, unmerged donor, hidden integration behavior, or worktree collision findings.

### Task 2: Audit behavior, security, privacy, and failure invariants

**Required skills:** `code-review`, `golang-security`, `golang-database`, `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, `zapna-paise-discipline`.

Review all eight routes and five mutation actions; claim/cancellation races; lock order; same-transaction idempotency/audit/outbox; forced RLS; picker assignment; native Kratos session; secret purge; stale/offline suppression; refund/payment/rider boundaries; logs/metrics/traces; and rollback. Search specifically for legacy pairing, scan, substitution, offline replay, OTP collection, manual assignment, V2-048, Frappe/POS, and non-Razorpay scope. Fixture EAS/update IDs, synthetic smoke, missing device-lab evidence, unresolved BD-001, or any inherited V2-001/global blocker force `BLOCK_NOT_PRODUCTION_READY`.

### Task 3: Re-run and authenticate evidence

**Required skills:** `verification-before-completion`, `requesting-code-review`, `review-failure-invariants`.

Run the complete command block in Plan 15 independently. Verify DB and Android artifacts were produced from the reviewed SHA, contain nonzero tests, and pass schema/digest/PII checks. Sample claim race, cancellation race, audit failure, and rollback logs without trusting the implementer summary.

Expected: all commands exit `0`; every required external artifact is current and attributable. Any command that cannot run is blocking.

### Task 4: Issue the only allowed verdict

Write one of:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional approval is `BLOCK_NOT_PRODUCTION_READY`. Include P0-P2 findings with exact file/line/evidence, dependency status, commands/exits, and artifact digests. An implementation agent fixes valid findings in its owning slice, reruns verification, and obtains a fresh independent review. Repeat until there are no valid blocking/material findings.

## Transaction, retry, RLS, privacy, rollback, and observability criteria

Approve only if one V2-068 transaction owns all writes and response completion; retry is bounded/idempotent; RLS and assignment fail closed; no sensitive data crosses storage/log/evidence boundaries; route/runtime/app/data rollback is rehearsed; and telemetry detects conflicts, failures, latency, stale suppression, and transaction rollback without high-cardinality labels.

## Dependencies, concurrency, and acceptance

Depends on completed, independently reviewed Plans 01-15 and the merged owner specs. It cannot run concurrently with fixes or evidence generation. Its signed artifact is the sole owned output. This planning task does not execute Plan 17 and makes no production-readiness claim.
