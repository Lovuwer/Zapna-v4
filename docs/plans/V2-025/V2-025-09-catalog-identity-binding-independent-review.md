# V2-025 Catalog Identity Binding Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use
> `verification-before-completion` and `zapna-cloud-worker` for focused
> reproductions. Reviewers may reproduce findings but do not edit the
> candidate.

**Goal:** Prove that Plan 08 freezes explicit catalog identities before
approval and carries them through atomic apply/recovery/API evidence without
auto-matching, regeneration, cross-scope access, or partial effects.

**Architecture:** Luna reviews forensic correctness at maximum effort. Terra
independently reviews source authority and foundation ownership. Confirmed
material findings return to the owning serialized Plan 08 stage.

**Tech Stack:** Git/source review, recorded cloud evidence, focused Go/
PostgreSQL/OpenAPI/client reproductions, and immutable candidate artifacts.

---

## Immutable review packet

The coordinator freezes:

- base/candidate commits and ancestry;
- full changed-path manifest grouped by Plan 08 stage;
- owning spec/plan/foundation hashes and reviewed V2-024 Plan 16 head;
- migration all-ref/worktree/untracked/applied audit and checksum;
- schema/RLS/grant/trigger and sqlc twice-clean artifacts;
- unit/race/live concurrency/replay/rollback/recovery results;
- API route inventory, OpenAPI compatibility, generated-client twice-clean
  artifacts, privacy scans, DB lease/cleanup, and worker state.

Any source, migration, generated artifact, or verification-input change
creates a new candidate and invalidates prior verdicts.

## Independent lanes

- `gpt-5.6-luna` at `max`: domain hashes, idempotency, UUID replay rules,
  migration/schema/RLS, transaction/lock order, concurrency, cancellation,
  rollback, apply/recovery, API/privacy, generated artifacts, tests, and
  evidence.
- Terra at `xhigh`: V2-024/V2-025 source authority, V2-004/V2-026/V2-050
  foundation use, V2-033/V2-068 boundaries, migration authority, and absence
  of auto-match/global-dedup/new-foundation behavior.

## Mandatory review matrix

- [ ] Every accepted row has one explicit category/product/listing/stock
  binding; held/rejected rows cannot enter the binding-set hash.
- [ ] Every binding carries the exact approved-row hash as well as the
  decision version; candidate, rename-target, or observation drift fails
  before approval/apply.
- [ ] Existing choices bind exact scope, IDs, relationships, hashes, versions,
  and rename intent. New choices carry distinct V2-024-allocated UUIDv4 IDs.
- [ ] No code/query/request derives or looks up identity from barcode, SKU,
  category hint, staged row, source ordering, display similarity, or Gemini.
- [ ] Replay after commit and ambiguous recovery return durable coordinates
  without allocator invocation. Proven rollback is the only restart path.
- [ ] Pre-approval edits and deactivate/reactivate transitions retain immutable
  allocation evidence; no committed create-new UUID is deleted, replaced, or
  regenerated.
- [ ] Binding mutation and approval are V2-004 idempotent tenant transactions;
  no raw/nested transaction or internal HTTP path exists.
- [ ] The forward migration was globally free/unapplied, is expand-only, uses
  forced RLS/exact FKs/checks/triggers/grants, and changes no applied file.
- [ ] Approval requires a complete current binding set and freezes its hash in
  approval evidence and the pending apply ledger.
- [ ] Apply locks and rechecks frozen identities before V2-024 catalog writes,
  preserves V2-068 order, and binds responses/receipts/recovery evidence.
- [ ] Same-ID concurrent/stale requests serialize safely; independent
  create-new requests never share IDs; every injected failure rolls back.
- [ ] Wrong tenant/store/outlet is concealed and audit/problems contain no
  source rows, provenance values, actor IDs, raw keys, or correlatable inputs.
- [ ] The binding route uses the existing decision capability/guard and V2-004
  stored-response strategy; approval/apply remain protected actions.
- [ ] OpenAPI/generated clients expose exact closed enums/versions/hashes,
  generation is twice clean, and no unowned shared file changed.
- [ ] All required gates selected nonzero tests with zero skips and recorded
  exact commands/exits/artifacts; DB and worker resources were cleaned up.

## Finding confirmation and repair

Every finding includes priority, exact path/line, reproduction or direct
authority proof, violated invariant, and smallest repair. Style preferences
and speculative risks are not findings.

For confirmed P0-P2:

1. route the repair to the sole owning Plan 08 stage;
2. add/run a focused failing reproducer;
3. make one minimum scoped commit;
4. rerun affected worker gates and rebuild the immutable packet;
5. rerun every affected independent lane.

Record P3 without blocking. Do not run a broad review loop for unconfirmed or
non-material observations.

## Verdict

Each reviewer returns exactly:

- `APPROVE_SLICE_SCOPE`; or
- `BLOCK_SLICE_SCOPE`.

Conditional approval is `BLOCK_SLICE_SCOPE`. Plan 04 may resume only after
both lanes approve the final candidate. Terra separately returns
`APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; rollout-only
evidence may block production readiness without invalidating the bounded
review-clean prerequisite.
