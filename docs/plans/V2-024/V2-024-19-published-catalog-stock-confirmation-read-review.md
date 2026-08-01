# V2-024 Plan 19: Published Catalog/Stock Confirmation Read Independent Review

> **For agentic workers:** REQUIRED SUB-SKILL: Use `zapna-slice-review-verdict`,
> `zapna-cloud-worker`, `zapna-pii-scrubber-india`, and
> `verification-before-completion`. This plan is review-only and must be run
> by a separate `gpt-5.6-luna` reviewer at reasoning effort `max`.

**Goal:** Produce an independent, reproducible slice-scope verdict for
`V2-024-18-published-catalog-stock-confirmation-read.md` before any serialized
V2-050 route/client integration or V2-013 consumer work begins.

**Review surface:** The immutable Plan 18 diff, Plan 18 itself, the V2-024
universal catalog spec, V2-024 Plans 14-17, the reviewed V2-025 durable
run/apply/receipt read contracts, and the exact focused cloud-worker evidence.
Do not review or approve unrelated worktree changes.

## Review Checklist

The reviewer must independently reproduce or prove each item:

1. The frozen method/path, operation, schema, capability, guard, trusted
   tenant/store/outlet scope, safe not-found behavior, and read-only refresh
   semantics are explicit and compatible with the V2-013 ownerless-contract
   deletion.
2. The implementation consumes existing durable V2-025 run/apply/receipt
   facts and existing V2-024 published listing/stock authority without a new
   table, migration, writer, projection, generic `projection_hash`, or
   transport-derived receipt.
3. A single read-consistent scope checks durable IDs/states/hashes/counts and
   classifies current published lineage separately. Every authoritative
   import-run state has a total mapping. Pending/applying/failed/
   repair-required and durable mismatches cannot become `confirmed`;
   `rolled_forward` is confirmed only when the exact linked receipt agreement
   matches. A legitimate later import reports `partially_superseded` or
   `superseded` projection state without corrupting immutable receipt-based
   confirmation.
   Apply mutation counts agree only with receipt mutation components; current
   lineage counts are compared only with immutable receipt listing/stock row
   counts. Nullable count presence follows the total state matrix without
   substituting zero for absent facts.
4. RLS and exact scope are preserved for every lookup, wrong-scope existence
   is concealed, GET has no idempotency or mutation side effect, and response
   version is the durable run version rather than a synthesized maximum.
5. Counts, fixed-scale quantity semantics, image/orderability state, safe
   problem codes, and telemetry redaction do not leak raw source/provenance,
   actors, keys, or PII.
6. The diff does not touch V2-050 shared route/OpenAPI/generated-client/
   runtime paths, V2-013 TypeScript/UI paths, legacy Plan12B, rollout, or
   production-readiness scope.
7. The focused worker unit/integration commands are exact, fresh, and
   successful; missing infrastructure is reported as a blocker rather than
   waived.

## Required Evidence And Verdict

The reviewer records:

- reviewed base SHA, branch, and changed-file list;
- worker job ID, exact commands, exit codes, pass/fail summaries, and artifact
  paths;
- any reproduced P0-P2 finding, its owner, and the required repair;
- one final verdict: `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.

Conditional approval is a block. A valid material finding requires Plan 18
repair, a fresh focused worker run, and a new independent Luna-max review.
Do not issue a production-readiness verdict from this plan; the later
serialized integration and the repository's production-readiness review own
that decision.

## Explicit Non-Goals

- No source edits, generated artifacts, route registration, OpenAPI/client
  generation, V2-013 adapter/UI work, release rollout, staging attestation,
  Plan12B cutover, or new verification command outside Plan 18's focused
  worker block.
- No approval of V2-050 integration, V2-025 apply implementation, V2-068
  stock accounting, or V2-024 production readiness.
