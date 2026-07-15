# V2-033 Parse Start API And Upload Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 09 for upstream-boundary fidelity, authorization, idempotency, audit, and atomic enqueue safety.

**Architecture:** Terra and Luna `xhigh` reviewers examine the route-to-upload-to-database-to-queue data flow without modifying code. A separate adjudicator defines repairs for the Plan 09 owner.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), V2-004/V2-026/V2-029/V2-050 evidence, concurrency tests.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: active specs/plans for V2-029 and V2-033, Plans 00/09, diff, route metadata, DB/job evidence, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/09-parse-start/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/09-parse-start/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/09-parse-start/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `xhigh` review across trust boundaries, transaction/enqueue ordering, state transitions, dependency ownership, and failure recovery.
- [ ] Run independent Luna `xhigh` reviews split across auth/capability/object binding and idempotency/concurrency/audit.
- [ ] Confirm no client or queue payload can supply authoritative tenant/store/outlet, checksum, content type, clean state, object reference, or parser version.
- [ ] Confirm the handler uses the real accepted V2-029 readiness/byte-handle contract. A fake production adapter, direct object-store access, or duplicate upload projection is a blocking scope violation.
- [ ] Adversarially review replay, key reuse, simultaneous creates, audit failure, enqueue failure, guard flips, emergency stop, wrong-scope nonexistence behavior, and stale upload state.
- [ ] Route valid findings through separate Terra adjudication, Plan 09 owner TDD repair, fresh verification, and fresh Terra/Luna review. Promote repeated transaction/replay failures into executable invariants.
- [ ] Record both verdicts; absent V2-029 implementation is an inherited/upstream blocker and prevents slice approval if the real integration was not exercised.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Start|Create|Route|Replay|Concurrent)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] No unresolved auth, scope, idempotency, audit, enqueue, upstream-contract, or test finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded only against the accepted V2-029 contract; full production remains blocked.
