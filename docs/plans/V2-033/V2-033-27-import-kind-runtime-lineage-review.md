# V2-033 Import Kind Runtime And Downstream Lineage Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` for the review checkpoint. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 26 for immutable source authority, tenant isolation, idempotency separation, exact worker revalidation, response lineage, and failure safety.

**Architecture:** One read-only `codex-auto-review` reviewer at `xhigh` examines the Plan 26 diff and fresh cloud evidence end to end. The implementation owner proves or reproduces findings, repairs confirmed P0-P2 issues minimally, reruns affected focused verification, and requests a fresh independent review until clear.

**Tech Stack:** `codex-auto-review` (`xhigh`), Go tests, Postgres integration evidence, `zapna-slice-review-verdict`.

---

> **Independence:** The reviewer must not have implemented or repaired Plan 26 and must not edit source or evidence. `codex-auto-review` is the required Luna-equivalent review model for this checkpoint.

## Review Inputs And Artifacts

- Input: active V2-029/V2-033 specs, foundation guide, Plans 22-26, exact Plan 26 commit diff, fresh unit/integration logs, and verification ledger.
- Coordinator records after the read-only review:
  `docs/release/production-readiness/v2-033/reviews/26-import-kind-runtime/review.md`,
  `finding-resolution.json`, and `verification-commands.json`.

## Review Tasks

- [ ] Verify the reviewer is independent and record model `codex-auto-review`, effort `xhigh`, exact reviewed commit/base, and read-only scope.
- [ ] Trace kind authority from V2-029 readiness through start persistence, exact-run resolver/reload, worker readiness, opened-source readiness, parser options, safe reads, samples, and handoffs.
- [ ] Confirm neither the create body nor River job accepts kind, and no empty/unknown value defaults to stock.
- [ ] Review hostile interleavings: readiness kind changes between start and worker, opened-source mismatch, duplicate delivery, retry/restart, idempotency replay/key reuse, emergency cancellation, commit failure, stale worker authority, and concurrent same-upload runs.
- [ ] Confirm mismatch fails before staging visibility, rolls back partial rows, preserves the immutable run, and cannot be converted into a different terminal lineage.
- [ ] Confirm parser/candidate/worker idempotency identities and sample/input/handoff hashes include kind wherever otherwise identical cross-kind inputs could alias.
- [ ] Confirm summary/rows/sample/handoff mappings reject invalid database kinds and keep tenant/store/outlet, raw-executor, cursor, service-purpose, scrubber, audit, and count-integrity protections unchanged.
- [ ] Confirm Plan 26 did not edit Plan 24's authority without a recorded ownership expansion and fresh Plan 24 review, and introduced no route, OpenAPI/client, upload/storage, catalog/stock, guard-platform, or V2-048 authority.
- [ ] Report findings first with severity, exact file/line, evidence, failure class, and required invariant. Classify blockers as `slice_owned`, `inherited_global`, `external_evidence`, or `future_full_spec_gate`.
- [ ] Reproduce or prove every proposed P0-P2 before repair. The Plan 26 owner applies the smallest repair, reruns affected verification, and obtains a fresh `codex-auto-review` pass. Record P3 findings without blocking.
- [ ] After the reviewer returns, the coordinator transcribes the immutable
  reviewer output and evidence ledger into the named artifacts without
  changing the verdict or reviewer identity.

## Focused Cloud Verification

The reviewer reuses the Plan 26 ledger. Run a cloud-worker reproduction only for a concrete material hypothesis; otherwise the checkpoint command is:

```powershell
Push-Location services/core
go test ./internal/importparser ./internal/jobs ./cmd/core -run "Test.*ImportKind|Test.*ParseRun.*(Worker|Replay|Retry|Summary|Rows|Sample|Handoff)" -count=1
$code = $LASTEXITCODE
Pop-Location
exit $code
```

Any reproduction must run through `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand`, record its exact source head and artifact path, and never use local builds/tests.

## Verdict And Acceptance Criteria

- [ ] No valid unresolved P0-P2 finding remains.
- [ ] Record `slice_scope_verdict: APPROVE_SLICE_SCOPE` only when Plan 26 is complete and review-clean.
- [ ] Record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; this compatibility checkpoint cannot self-approve full V2-033 production readiness.
- [ ] Plan 28 may start only after this review approves the exact Plan 26 head.
