# V2-068 Plan-Set Review Evidence

This file records review evidence for the executable planning-only deliverable. It does not claim that V2-068 is implemented, deployable, or production ready.

## Reviewed Scope

- Active specification: `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`, SHA-256 `B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B`.
- Reviewed plans: the 18 numbered files `V2-068-00` through `V2-068-17` in this directory.
- Planning branch/worktree at review: `codex/v2-068-plans`, `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-068`.
- Reviewed planning base: `94b2167779dbf63eb20602caab4c892a73d9a47a`.

## Material Finding Classes And Resolutions

| Failure class | Resolution present in the reviewed plan set |
| --- | --- |
| Baseline and ownership drift | Plan 00 records V2-003, V2-004, and V2-033 as already merged, and requires only Git-history reconciliation into a reviewed base containing the local V2-003 anchor `94b2167...` and GitHub-merged V2-033 anchor `b528df5...`. It forbids reimplementation or file-by-file copying, reserves disjoint product/shared lanes, and makes changed-path intersection a precondition. |
| Lock ordering, atomicity, RLS, and immutability | Plans 03/05/07/09 define idempotency-first ordering, quote/order/window/account locks, forced RLS, scoped composite keys, immutable snapshots, exact-once release, rollback injection, and no provider/internal HTTP calls in transactions. |
| Commitment, ledger, and stock-rebase integrity | Plans 03/07 use producer-qualified fact identity, full-scope constraints, the new-observation-relative ledger sum, zero/unknown legacy backfill, checked whole packs, deterministic listing order, suppression persistence, and live import/admission/consumption races. |
| Quote uniqueness and lifecycle problem mappings | Plans 05/09 use one current quote per cart, deferred replacement integrity, single-use consumption, byte-identical replay, and exact V2-003/V2-004 problem code/status/retryability reuse. |
| Fact metadata, cancellation identity, outbox bytes/hash/fencing, and refund ownership | Plans 01/03/09 bind authoritative nested metadata, deterministic execution digests, producer/source/effect coordinates, canonical sealed bytes and hashes, fenced claims, and the sole V2-038 durable refund-obligation owner. |
| Authorization, producer impersonation, ownership, and privacy | Plans 11/13/15 reuse V2-026 predicates, derive producer-specific capabilities after strict bounded decode, reauthorize completed replays, set customer `OwnerActorID` only from trusted `Actor.ID` after a customer-scoped ownership read, and keep PII/raw keys/provider payloads out of response/log/safe audit data. |
| Runtime evidence staging and circularity | Plans 15/16/17 separate immutable `implementation` and `paired` ledgers, bind per-plan and plan-set hashes, enumerate eleven exact staging smokes, keep pack commands outside the runner, and sequence paired refreshes before paired pack and final reviews. |
| Commercial activation versus preview TOCTOU | Plan 05 now takes `orderroot_lock_commercial_revision` after quote/cart serialization and before commercial reads, with exact `TestPostgresQuoteCommercialActivationVersusPreview`; Plan 06 requires evidence that the named test ran. |
| Missing cart reconciliation baseline | Plans 01/03/05 now define one private canonical 32-byte facts digest over sorted listing/addability/price/MRP/catalog-version/stock-version/quantity inputs, constrain and version-bind it in Postgres, refresh it on mutation/reconcile, signal drift on reads without mutation, and reject preview drift. |
| Missing internal fact-route version contract | Plans 00/11/13/15 now require the existing closed `X-Internal-API-Version: 1` header on both internal fact routes, publish route-only `api.internal_version_unsupported`/`426` metadata, and fail before authorization or idempotency. |
| Verifier selection and executable snippets | The commercial race has an exact test name selected by Plan 05/06 commands, and Plan 01 keeps reconciliation prose outside its executable Go fences. |

## Final Independent Planning Verdicts

| Review focus | Final verdict | Reviewed result |
| --- | --- | --- |
| Specification, architecture, module ownership, missing/invented scope | `APPROVE_PLAN_ARCHITECTURE` | No current P0-P2 finding. |
| Files, commands, dependencies, worktree collisions, evidence sequencing | `APPROVE_PLAN_EXECUTABILITY` | No current P0-P2 finding. |
| Transactions, RLS, security, privacy, retry, failure, and rollback | `APPROVE_PLAN_TX_SECURITY` | No current P0-P2 finding. |

These are plan-quality verdicts only. They are not slice implementation approvals or production-readiness verdicts.

All three reviewers reconfirmed these exact verdicts after the terminology clarification that records V2-003/V2-004/V2-033 as already merged, distinguishes Git-history reconciliation, and names the new idempotency follow-up to merged V2-004.

## Migration Collision Scan

The fresh 2026-07-21 scan enumerated every path from `git worktree list --porcelain`, inspected `services/core/migrations` in each existing worktree, and inspected the migration tree of every Git ref for versions `202607200068`, `202607210068`, `202607220068`, `202607230068`, and `202607240068`.

- Command exit: `0`.
- Existing migration files in worktrees: none.
- Existing migration files in refs: none.
- Documentation references: reservation/history text only. `202607210068_v2_068_refund_obligations.sql` remains deliberately assigned to the amended V2-038 Plan 02 owner; the other four versions remain assigned exactly as Plan 00 records.
- Execution rule remains: rerun the global file/ref and dirty-worktree collision checks after baseline reconciliation and immediately before each migration is created or integrated.

## Fresh Planning Verification

| Command/check | Exit | Result |
| --- | ---: | --- |
| `corepack pnpm repo:spec` | 0 | Gate status `pass`; one check passed, zero failed/warnings. |
| `corepack pnpm repo:docs` | 0 | Gate status `pass`; one check passed, zero failed/warnings. |
| `git diff --check` | 0 | No tracked whitespace error. |
| Manual trailing-whitespace and conflict-marker scan over `docs/plans/V2-068` | 0 | Zero matches. |
| Placeholder-vocabulary scan over `docs/plans/V2-068` | 0 | Zero matches. |
| Targeted stale-vocabulary allowlist scan | 0 | Refund-request, removed direct-payment command, and catalog freshness terms occur only in explicit negative/amendment text. |
| Numbered-plan structure check | 0 | Exactly 18 numbered plans; every plan contains Goal, Architecture, Tech Stack, required-skill, and verification content. |
| Cross-worktree/ref migration collision scan | 0 | No reserved-version migration file exists. |

The V2-033 ancestry probe does not mean V2-033 is unmerged: it is merged on `origin/main`, while this planning worktree is rooted in the divergent local history containing V2-003. `git merge-base --is-ancestor b528df5002b4acf5c11c7e0cd0e44734b8225541 HEAD` exits `1`, and `git rev-list --left-right --count HEAD...origin/main` reports `44 105`. The absence of one reviewed integration base containing both completed histories remains an execution blocker, so the plan set remains `BLOCKED_PENDING_RECONCILED_BASELINE_AND_PUBLISHED_DEPENDENCIES` for execution.
