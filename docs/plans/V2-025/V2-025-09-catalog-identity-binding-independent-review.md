# V2-025 Catalog Identity Binding Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use
> `verification-before-completion` and `zapna-cloud-worker` for focused
> reproductions. Reviewers may reproduce findings but do not edit the
> candidate.

**Goal:** Prove that Plan 08 freezes explicit catalog identities before
approval and carries them through atomic apply/recovery/API evidence without
auto-matching, regeneration, cross-scope access, or partial effects.

**Architecture:** Two separate `gpt-5.6-luna` reviewers at reasoning effort
`max` independently review forensic correctness and source authority/foundation
ownership. Neither implementation owner may review or approve the candidate;
confirmed material findings return to the owning serialized Plan 08 stage.

**Tech Stack:** Git/source review, recorded cloud evidence, focused Go/
PostgreSQL/OpenAPI/client reproductions, and immutable candidate artifacts.

---

## Immutable review packet

The coordinator freezes:

- base/candidate commits and ancestry;
- full changed-path manifest grouped by Plan 08 stage;
- owning spec/plan/foundation hashes and reviewed V2-024 Plan 16 head;
- reviewed V2-024 receipt-migration filename/checksum and SQLC evidence hash;
- migration all-ref/worktree/untracked/applied audit and checksum;
- schema/RLS/grant/trigger and sqlc twice-clean artifacts;
- unit/race/live concurrency/replay/rollback/recovery results;
- API route inventory, OpenAPI compatibility, generated-client twice-clean
  artifacts, privacy scans, DB lease/cleanup, and worker state.

Any source, migration, generated artifact, or verification-input change
creates a new candidate and invalidates prior verdicts.

## Independent lanes

- `gpt-5.6-luna` reviewer A at `max`: domain hashes, idempotency, UUID replay rules,
  migration/schema/RLS, transaction/lock order, concurrency, cancellation,
  rollback, apply/recovery, API/privacy, generated artifacts, tests, and
  evidence.
- `gpt-5.6-luna` reviewer B at `max`: V2-024/V2-025 source authority,
  V2-004/V2-026/V2-050 foundation use, V2-033/V2-068 boundaries, migration
  authority, and absence of auto-match/global-dedup/new-foundation behavior.

## Mandatory review matrix

- [ ] Every accepted row has one explicit category/product/listing/stock
  binding; held/rejected rows cannot enter the binding-set hash.
- [ ] Every binding carries the exact approved-row hash as well as the
  decision version; candidate, rename-target, or observation drift fails
  before approval/apply.
- [ ] Existing choices bind exact scope, IDs, relationships, hashes, versions,
  and rename intent. New choices carry distinct V2-024-allocated UUIDv4 IDs.
- [ ] Scope comes only from the authenticated V2-004 transaction and
  authorized run. Requests cannot inject raw prior allocations or proof
  material; reuse requires a sealed fact derived after locking the exact
  binding and registry row. Stale, malicious, copied, wrong-binding/version/
  kind, and cross-scope cases fail before allocation or catalog mutation.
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
- [ ] Migration ownership is acyclic: reviewed V2-024 Plan 16 exclusively
  owns the receipt hash column/check/insert/immutability/query/evidence; Plan
  08 adds no receipt DDL and owns only V2-025-namespaced schema.
- [ ] One scoped allocation-registry primary key enforces durable UUID
  uniqueness across category/product/listing/stock. There are no four
  kind-isolated escape indexes; barrier collisions yield one winner/one stable
  loser in both orders, no same-attempt regeneration, and a fresh UUIDv4 only
  after proven rollback/new attempt.
- [ ] SQL checks encode absent/optional/required hash presence for all 13 run
  states. Transition tests cover every allowed source/destination and prove
  clearing, preservation, recomputation, frozen immutability, malformed/
  partial rejection, and legacy all-null reapproval gating.
- [ ] Named per-table checks/triggers enforce approval-evidence and apply-ledger
  null-or-version-1 tuples, new-row requirements, immutable hashes, terminal
  transition rejection, legacy one-time approval backfill, receipt prerequisite
  behavior, and cross-table corruption failure.
- [ ] Every required/version-1 canonical-hash branch explicitly proves
  `IS NOT NULL` before regex evaluation. Live cases reject NULL for each
  required run state, version-1 evidence, version-1/pending-terminal ledger,
  and apply-linked receipt.
- [ ] `approval_revoked -> review_in_progress` can occur only through
  `RecordDecision` with `ReopenRevokedApproval=true`, after both existing
  decision and approval capabilities/guards, calling
  `ReopenRevokedCatalogIdentityBindingsForReview`; call-site/query/trigger
  tests prove exact predicates, one version advance, UUID preservation,
  historical evidence/ledger preservation, new-ledger reapproval, replay,
  concurrency, bypass rejection, and rollback.
- [ ] The reopen function is the sole V2-025 `SECURITY DEFINER` marker writer,
  is owned by existing `zapna_core_owner` (`NOLOGIN NOBYPASSRLS`), fixes
  search path/row security, verifies runtime session and exact tenant/request
  context, revokes PUBLIC/migrator execution, and grants runtime only EXECUTE.
  Security-invoker triggers require owner plus exact marker; direct equivalent
  runtime DML with absent/forged marker fails live while function calls remain
  atomic, RLS-scoped, cancellable, and concurrency-safe.
- [ ] Reopen completeness covers exactly one frozen binding per current
  `accept`/`edit_accept` decision and only frozen allocation rows referenced by
  accepted `create_new` dispositions. Live tests prove all-existing succeeds
  with zero allocations, rejected/held inactive bindings and
  disposition-changed unreferenced allocations are retained without blocking
  or mutation, while a missing/non-frozen accepted binding or referenced
  allocation fails before the marker with no partial state.
- [ ] Approval requires a complete current binding set and freezes its hash in
  approval evidence and the pending apply ledger.
- [ ] Apply locks and rechecks frozen identities before V2-024 catalog writes,
  preserves V2-068 order, and binds responses/receipts/recovery evidence.
- [ ] The typed apply path is
  `Prepare` -> `RecheckFrozenIdentities` -> token-requiring `ApplyCatalog`;
  no Plan 04 upsert bypass exists. Frozen binding ID/hash/version,
  approved-row hash, IDs/relationships/state hashes/versions/rename intent,
  create-new absence, and set hash are all rechecked under locks.
- [ ] The identical `IdentityBindingSetHash` appears in approval evidence,
  pending/terminal apply ledger, canonical request hash, V2-024 command/input
  hash/prepared value, catalog receipt, stored response, recovery digest, and
  run detail. Every missing/mismatch permutation yields repair-required
  without republish.
- [ ] The exact `ApplyLedgerID` is included in the apply canonical request
  hash, stored-response hash, recovery-fact digest, and typed agreement.
  Missing, malformed, wrong-run/scope/receipt, or single-field drift never
  replays or recovers successfully.
- [ ] Same-ID concurrent/stale requests serialize safely; independent
  create-new requests never share IDs; every injected failure rolls back.
- [ ] Wrong tenant/store/outlet is concealed and audit/problems contain no
  source rows, provenance values, actor IDs, raw keys, or correlatable inputs.
- [ ] The binding route uses the existing decision capability/guard and V2-004
  stored-response strategy; approval/apply remain protected actions.
- [ ] OpenAPI/generated clients expose exact closed enums/versions/hashes,
  generation is twice clean, and no unowned shared file changed.
- [ ] Plan 07 read ownership was concretely extended: both Go response types,
  store adapter, service mapping, handler/OpenAPI, and tests distinguish SQL
  `NULL` from canonical presence. The complete state/presence/corruption
  matrix maps forbidden/required/malformed persisted facts safely.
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
both independent Luna-max lanes approve the final candidate. A separate
`gpt-5.6-luna` reviewer at `max` returns `APPROVE_PRODUCTION_READY` or
`BLOCK_NOT_PRODUCTION_READY`; rollout-only evidence may block production
readiness without invalidating the bounded review-clean prerequisite. If any
required Luna-max reviewer is unavailable, the slice is blocked and no model
substitution is permitted.
