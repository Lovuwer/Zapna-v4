# V2-068 Stock-Rebase Evidence And Slice Verdict Plan

**Goal:** Capture immutable evidence and obtain an independent verdict for the
bounded current-head stock-account/rebase slice without implying full V2-068
production readiness.

## Candidate and evidence

Record exact base/head/ancestor proof, changed-path manifest, spec/plan hashes,
old/new migration audit, V2-004 authority/owner acceptance, migration source
hash, SQLC drift, and the exact V2-025 integration head.

Final evidence includes:

- clean/pre-migration database apply and rollback/retry;
- two-tenant bounded backfill and continuous coverage;
- owner/ACL/RLS/search-path/isolation/grant cleanup;
- zero/unknown bootstrap with no inferred provenance;
- pure formula, whole-pack/overflow/source-version/provenance cases;
- suppression, lower-import, exception, replay/conflict, and projection parity;
- caller-owned transaction/no internal HTTP/no nested `WithTenant` deletion
  proof;
- exact lock order and all available barrier-controlled concurrency lanes;
- missing future commitment-schema cases explicitly recorded as blockers, not
  skipped passes;
- exact commands, exit codes, durations, counts, zero skips, artifact paths,
  and final worker/resource cleanup.

The root coordinator runs the one final plan-required full verification only
after every prerequisite for this bounded slice exists.

## Independent review

- `codex-auto-review` high: pure rule, query/transaction seam, replay/failure tests.
- `codex-auto-review` xhigh: migration/RLS/ACL, all-tenant authority, concurrency/locks,
  commitment preservation, and ambiguous commit.
- Terra xhigh: source hashes, stale-branch exclusion, migration applied-state,
  V2-004/owner authority, finding adjudication, and final slice decision.

Reviewers do not edit. Reproduced P0-P2 findings require scoped repair, fresh
verification, and fresh affected reviews.

## Verdicts

Terra records:

- `slice_scope_verdict`: `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`;
- `production_readiness_verdict`: always `BLOCK_NOT_PRODUCTION_READY` for full
  V2-068 under this focused plan set.

The slice is blocked by missing owner/migration authority, failed
RLS/backfill/concurrency evidence, or missing required commands. Unknown
external migration state blocks application to every persistent, shared,
staging, preview, or production database and blocks full production readiness;
it does not block bounded source implementation and evidence on disposable
databases under the reserved forward-only migration. Absence of the later
orderroot commitment schema blocks its integration lane and full V2-068
readiness; it does not authorize weakened tables, inferred counters, or
conditional approval.
