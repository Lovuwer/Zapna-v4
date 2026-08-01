# V2-025 Durable Apply-Outcome Read Handoff Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use
> `verification-before-completion` and `zapna-cloud-worker`. Review is
> read-only; reviewers do not edit the candidate or declare V2-024 confirmation.

**Goal:** Independently prove that Plan 10 is an exact, tenant-scoped,
side-effect-free durable handoff for V2-024 confirmation and does not create a
second transaction, receipt, projection, recovery path, or transport namespace.

**Reviewer:** A separate `gpt-5.6-luna` reviewer at reasoning effort `max`
reviews the immutable Plan 10 candidate, focused cloud-worker evidence, V2-025
Plans 00-10, V2-024 Plans 16-17, V2-013 Plan 04, and V2-004/V2-026/V2-050
ownership.

## Immutable packet

Freeze base/candidate SHA and ancestry, spec/plan/foundation hashes, changed
paths, reviewed V2-024 receipt/input-hash authority, V2-025 generated query
surface, worker job IDs/commands/exits/test counts/zero skips/artifacts, SQLC
second-run hash, local `git diff --check`, and final worktree status. Any
source/query/generated-artifact change creates a new candidate.

## Mandatory checks

- [ ] Every query uses exact tenant/store/outlet/run predicates under V2-004
  RLS; missing and wrong-scope runs are concealed identically.
- [ ] `catalog.import.run.read` is checked before lookup; emergency pause
  preserves reads; no idempotency, audit mutation, lock, apply, repair,
  provider, or external HTTP path is reachable.
- [ ] Standalone read uses one tenant transaction; V2-024 composition uses an
  opaque caller-owned session with no nested `WithTenant`, exported `pgx.Tx`,
  second scope, or query escape.
- [ ] IDs, states, versions, approved/update/exception counts, identity-set
  hash, the selected approval-evidence catalog publish-row hash,
  catalog-publish input hash, ledger/receipt before and after hashes, and
  receipt classification are copied from durable rows, never synthesized from
  transport success, response bytes, timestamps, or IDs.
- [ ] The complete presence matrix rejects required-null, forbidden-present,
  malformed, duplicate, wrong-run, wrong-ledger, wrong-scope, negative-count,
  and one-field agreement mismatches with safe dependency-unready behavior.
- [ ] The selected apply generation follows the scoped approval evidence's
  immutable `v2_025_apply_ledger_id`, never run ID alone. Active/terminal
  states use the unique approved evidence; `approval_revoked` uses the latest
  revoked evidence and exposes its exact revoked ledger without a receipt.
  Older revoked/superseded generations remain valid ignored history.
- [ ] Pending/applying has no receipt; applied/rolled-forward requires one
  exact linked receipt and matching hashes/counts; failed/repair-required
  never becomes confirmed or invokes recovery.
- [ ] Hash checks prove `IS NOT NULL` before regex; uppercase, unprefixed,
  wrong-length, non-hex, whitespace, and empty-present values fail closed.
- [ ] SQLC is read-only and twice clean. No V2-024 receipt schema/query
  authority, V2-068 writer, migration, or projection is duplicated.
- [ ] Receipt cardinality is explicit: the aggregate query reports the exact
  linked count and rejects any state-required count other than zero or one.
  Counts use the frozen product-created, listing-updated-plus-fanout, and
  stock-created-plus-updated formulas, with each component tested.
- [ ] No shared route/API/client/runtime/UI path changed. The only frozen
  transport handoff is exactly
  `GET /v1/operator/imports/{import_run_id}/published-confirmation`,
  operation `getOperatorImportPublishedConfirmation`, capability
  `catalog.import.run.read`, deferred to a later accepted serialized V2-050
  integration plan extending Plans 02-03; there is no `/v1/catalog` route or
  new namespace.
- [ ] The handoff is sufficient for a later V2-024 consumer to compare durable
  agreement with published catalog/stock authority; Plan 11 does not depend on
  or approve that later consumer. No `confirmation_state`, generic
  `projection_hash`, ownerless
  V2-013 type, raw source/provenance, actor, or idempotency material appears.
- [ ] Cloud-worker selections are nonzero with zero skips and resources are
  cleaned up.

## Findings, rerun, and verdict

Each P0-P2 finding records priority, exact path/line, reproducer or authority
proof, violated invariant, and smallest Plan 10-owned repair. Confirmed
material findings return to Plan 10; rerun affected worker checks and this
review against a new immutable candidate. Record P3 observations without
blocking.

The reviewer returns exactly `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`,
classifying blockers as slice-owned, inherited-global, external-evidence, or
future-full-spec-gate. This plan does not issue `APPROVE_PRODUCTION_READY`;
V2-024 Plans 18-19, the later accepted serialized V2-050 integration plan,
and their readiness owners decide
confirmation, transport, rollout, and production state.
