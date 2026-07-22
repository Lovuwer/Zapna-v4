# V2-068 Plan-Set Review Evidence

This file records review evidence for the executable planning-only deliverable. It does not claim that V2-068 is implemented, deployable, or production ready.

## 2026-07-22 Controlling All-Tenant Backfill Amendment

The 2026-07-21 plan verdicts below are historical and superseded for Plans 03/04. A fresh PostgreSQL 16.8 reproduction proved that the current fixture first fails with SQLSTATE `42501` when it seeds forced-RLS V2-024 rows without `app.tenant_id`; after a tenant-scoped seed commits, Goose starts a different transaction without tenant context and the unscoped migration `SELECT` sees zero rows. The prior cached-worker review cannot prove a fresh all-tenant backfill.

Current reviewed planning surface is limited to:

- `docs/plans/V2-004/V2-004-00-plan-index.md`
- `docs/plans/V2-004/V2-004-08-dedicated-migration-authority.md`
- `docs/plans/V2-004/V2-004-09-dedicated-migration-authority-review.md`
- `docs/plans/V2-068/V2-068-00-plan-index.md`
- `docs/plans/V2-068/V2-068-03-schema-rls-and-commercial-revisions.md`
- `docs/plans/V2-068/V2-068-04-schema-review.md`
- this evidence file

The external authoritative V2-068 specification remains unchanged at SHA-256 `B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B`. Its owner must accept/synchronize the new foundation dependency before implementation; repository plans do not create product-spec authority. The external dependency-wave router was read-only and requires an owner update only after the V2-004 follow-up is reviewed and merged.

### Selected Architecture And Rejected Alternatives

V2-004 owns a split authority: `zapna_core_owner` is `NOLOGIN NOBYPASSRLS` and owns ordinary DDL/security-definer objects; `zapna_core_migrator` is `LOGIN NOINHERIT BYPASSRLS`, has only SET-not-INHERIT membership in the owner, is isolated behind `ZAPNA_MIGRATOR_DATABASE_URL`, and is absent from runtime. Cluster authentication admits that cluster-global bypass login to exactly the target database and must deny a sibling even when it retains `PUBLIC CONNECT`; on target `public`, migrator and runtime receive `USAGE` but never `CREATE`, while `PUBLIC` receives neither. An admin-only transactional cutover handles the existing database/schema/Goose/V2-024 owner and exact runtime ACLs. `core-migrate` proves `session_user=current_user=migrator`, locks, switches to owner for Goose, and permits only a locked migration-local return to migrator with temporary exact table ACLs. Plan 08 accepts against a foundation-owned synthetic two-tenant fixture, without requiring any V2-068/V2-012/V2-071 bytes. After it merges, V2-068 owns the real bounded consumer block: source lock, deterministic all-tenant fill of the newly created empty target, hard source/insert/target parity, owner restoration/table-ACL revocation, and a caller-authority `AFTER INSERT` seed trigger installed before the lock can release. DDL, ACLs, data, trigger, coverage, and Goose version remain one transaction; the advisory lock serializes runners.

Rejected alternatives are: runtime/application `BYPASSRLS`; RLS disablement or policy relaxation; a generic security-definer maintenance function; a V2-068-owned migration role; a second stock authority; a single fixture tenant; and a caller-supplied tenant manifest. No accepted complete tenant registry exists, so a manifest cannot prove every tenant and would add a second execution/completion protocol without removing the authority gap.

### Migration-History Decision

`202607200068` appears in eight registered worktrees, all with the same SHA-256 `2A5FDE9969A1990CBE12FF34582B33A21358220969B5E70B0423CC036942C233`, and no competing owner/path was found. `git merge-base --is-ancestor 771eb4a codex/phase1-reconciled-trunk` exits `1`, and the accepted trunk contains no `202607200068` file. The historical cached-worker application is test evidence, not persistent/shared deployment evidence. Therefore local candidate ancestry alone does not force a repair migration: final bytes may be amended in a new commit only after a fresh ref scan and authoritative environment audit still prove absence from the accepted baseline and every persistent/shared/deployable database. Accepted merge or verified persistent/shared/deployable application makes the migration immutable and requires a fresh collision-free forward repair.

### 2026-07-22 Independent Planning Verdicts

| Review focus | Independent reviewer | Final verdict | Material result |
| --- | --- | --- | --- |
| Architecture, source authority, dependency direction, and ownership | GPT-5.6 Terra, `xhigh` | `APPROVE_PLAN_ARCHITECTURE` | No remaining P0-P2. |
| Executable files, commands, harness callers, evidence ownership, and commit order | GPT-5.6 Luna, `xhigh` | `APPROVE_PLAN_EXECUTABILITY` | No remaining P0-P2. |
| Transaction, forced RLS, lock/failure/retry, and tenant coverage | GPT-5.6 Luna, `xhigh` | `APPROVE_PLAN_TX_SECURITY` | No remaining P0-P2. |
| Role/credential/cluster/schema privilege boundaries and consumer scope | GPT-5.6 Luna, `xhigh` | `APPROVE_PLAN_SCOPE_SECURITY` | No remaining P0-P2. |

The repair loops closed the material findings by adding: an admin-owned existing-database cutover with exact legacy-owner preservation; non-bypass object ownership separated from the only deployment bypass login; target-database-only authentication for that cluster-global login; exact `public` schema ACLs; hostile role/search-path/security-definer preflight; a foundation-only synthetic acceptance fixture so V2-004 does not depend on V2-068/V2-012/V2-071; deterministic discovery and conversion of direct full-head Goose test callers; candidate/evidence/review commit ordering without self-referential hashes; exact review-artifact ownership; source-write fencing; and separate publisher-versus-migration failure behavior. Only material P0-P2 findings restarted review; the final pass was clean.

These are planning-quality verdicts only. They do not approve either implementation slice or production readiness.

### Current Blockers

- The V2-004 spec owner must first accept the owner/migrator/cutover contract; Plans 08/09 are planning only and must then be independently reviewed, implemented, verified, and merged.
- The authoritative V2-068 spec owner must accept/synchronize the dependency and security/coverage contract.
- Plan 03 must pass fresh two-tenant hostile-role, source-publish race, rollback/retry, and unchanged-source-RLS evidence before a new Plan 04 review.
- Historical Plan 04 approval is invalid for this defect; downstream Plans 07/09/15/16/17 cannot consume it.
- V2-068 remains `BLOCK_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY` for implementation while these prerequisites remain.

## Historical Reviewed Scope (2026-07-21)

- Active specification: `docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md`, SHA-256 `B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B`.
- Reviewed plans: the 18 numbered files `V2-068-00` through `V2-068-17` in this directory.
- Planning branch/worktree at review: `codex/v2-068-plans`, `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-068`.
- Reviewed planning base: `94b2167779dbf63eb20602caab4c892a73d9a47a`.

## Historical Material Finding Classes And Resolutions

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

## Superseded Independent Planning Verdicts

| Review focus | Final verdict | Reviewed result |
| --- | --- | --- |
| Specification, architecture, module ownership, missing/invented scope | `APPROVE_PLAN_ARCHITECTURE` | No current P0-P2 finding. |
| Files, commands, dependencies, worktree collisions, evidence sequencing | `APPROVE_PLAN_EXECUTABILITY` | No current P0-P2 finding. |
| Transactions, RLS, security, privacy, retry, failure, and rollback | `APPROVE_PLAN_TX_SECURITY` | No current P0-P2 finding. |

These are plan-quality verdicts only. They are not slice implementation approvals or production-readiness verdicts.

All three reviewers reconfirmed these exact verdicts after the terminology clarification that records V2-003/V2-004/V2-033 as already merged, distinguishes Git-history reconciliation, and names the new idempotency follow-up to merged V2-004.

## Historical Migration Collision Scan

The fresh 2026-07-21 scan enumerated every path from `git worktree list --porcelain`, inspected `services/core/migrations` in each existing worktree, and inspected the migration tree of every Git ref for versions `202607200068`, `202607210068`, `202607220068`, `202607230068`, and `202607240068`.

- Command exit: `0`.
- Existing migration files in worktrees: none.
- Existing migration files in refs: none.
- Documentation references: reservation/history text only. `202607210068_v2_068_refund_obligations.sql` remains deliberately assigned to the amended V2-038 Plan 02 owner; the other four versions remain assigned exactly as Plan 00 records.
- Execution rule remains: rerun the global file/ref and dirty-worktree collision checks after baseline reconciliation and immediately before each migration is created or integrated.

## Historical Planning Verification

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
