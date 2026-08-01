# V2-024 Catalog Identity Seam Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use
> `verification-before-completion` and `zapna-cloud-worker` for focused
> reproductions. This is read-only review; reviewers do not edit, repair, or
> approve their own implementation.

**Goal:** Independently prove that Plan 16 supplies the missing explicit
catalog identity authority without adding auto-match behavior, publication
effects, or a second transaction owner.

**Architecture:** Luna performs forensic code/evidence review; Terra checks
source authority and V2-024/V2-025 ownership. Confirmed P0-P2 findings return
to the Plan 16 implementation owner for a minimal repair and fresh affected
verification.

**Tech Stack:** Read-only Git/source inspection, focused Go/PostgreSQL
reproduction through `zapna-cloud-worker`, and recorded Plan 16 evidence.

---

## Immutable review packet

The coordinator supplies:

- exact base and candidate commit;
- complete changed-path manifest;
- Plan 16 and owning spec/foundation hashes;
- unit, race, vet, SQLC twice-clean, integration, RLS, concurrency, rollback,
  worker, database-lease, and cleanup evidence;
- a proof that no applied migration, route, OpenAPI, generated client, V2-025,
  V2-068, or central runtime file changed, plus the exact Plan 08 forward
  migration prerequisite for the new catalog receipt column.

Any candidate-source change invalidates the verdict.

## Review lanes

- `gpt-5.6-luna` at `max`: validation, hash construction, UUIDv4 allocation,
  lock order, same-ID serialization, distinct-create concurrency, RLS,
  cancellation, rollback, defensive copies, query generation, tests, and
  evidence completeness.
- Terra at `xhigh`: V2-024 catalog identity ownership, V2-025 persistence/
  approval boundary, V2-004 transaction ownership, V2-033/V2-068/V2-050
  boundaries, and absence of a new matching/dedup foundation.

## Mandatory checks

- [ ] Every accepted row requires explicit `existing` or `create_new` choices
  for category, product, listing, and stock.
- [ ] Existing selection binds exact UUID, scope, relationship, expected
  state hash, expected listing/stock version, and explicit rename intent.
- [ ] Create-new allocation uses distinct valid UUIDv4 values, occurs only
  after all validation/locks, and cannot be replayed after a durable result.
- [ ] Scope is an immutable trusted binder value; JSON/service requests cannot
  supply scope, allocation IDs, or proof bytes. Prior allocation reuse requires
  a sealed proof matching locked scope, binding ID/hash/version, kind, and ID;
  malicious, stale, copied, cross-kind, and cross-scope proofs fail closed.
- [ ] Barcode, SKU, category hint, source coordinate, display similarity, and
  AI output are absent from lookup predicates and resolver APIs.
- [ ] Lock order is scope, category, product, listing, stock; same-ID
  validations serialize, unchanged read-only validations agree, and requests
  stale behind catalog writers fail without effects.
- [ ] The seam starts/commits/rolls back no transaction, exposes no raw
  transaction/query capability, and writes no catalog/import row.
- [ ] Plan 14 publication has an executable typed sequence:
  `Prepare` -> `RecheckFrozenIdentities` -> token-requiring `ApplyCatalog`.
  The recheck locks and compares binding IDs/hashes/versions, approved-row
  hashes, all identities/relationships/state hashes/versions/rename intents,
  create-new absence, and the complete binding-set hash before any upsert.
- [ ] The verification token is opaque, transaction/prepared-command bound,
  and single-use; nil, foreign, stale, or reused tokens cannot publish.
- [ ] `IdentityBindingSetHash` is carried unchanged through command, canonical
  input hash, prepared publish, insert params, final/recovered receipt, and
  response. Missing/mismatched apply-ledger or receipt agreement fails closed;
  legacy empty/empty commands preserve their old hash bytes.
- [ ] Cross-tenant/store/outlet lookup is concealed by exact predicates and
  forced RLS.
- [ ] Cancellation, query error, invalid allocator output, and rollback
  suppress all returned/durable identity effects.
- [ ] The exact
  `corepack pnpm db:v2-024:sqlc:verify -- --evidence` command is recorded with
  candidate `V2024_SOURCE_HEAD`, source/evidence hashes, pinned image digest,
  exact three-file generated inventory, sole adapter, and second-run zero
  diff; no handwritten duplicate query exists.
- [ ] Plan 16 cloud gates selected nonzero tests with zero skips; database
  resources and lease were cleaned up.

## Finding and repair protocol

Each finding records priority, exact file/line, reproduction or authoritative
proof, violated invariant, and minimum repair. Speculation and style are not
findings. Reproduce P0-P2 before repair.

The Plan 16 owner:

1. adds or identifies the focused failing test;
2. makes the smallest repair in Plan 16 owned files;
3. reruns affected worker gates and updates the immutable candidate;
4. requests fresh review from every affected lane.

P3 findings are recorded and do not block this bounded prerequisite.

## Verdict and handoff

Both reviewers return exactly:

- `APPROVE_SLICE_SCOPE`; or
- `BLOCK_SLICE_SCOPE`.

Conditional approval is blocking. Only dual `APPROVE_SLICE_SCOPE` permits
V2-025 Plan 08 to begin. Production readiness is outside this prerequisite;
Terra may separately return `BLOCK_NOT_PRODUCTION_READY` without invalidating
an approved bounded seam.
