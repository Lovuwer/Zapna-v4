# Zapna Phase 1 Execution Program

- **Status:** Coordinator program; reviewed implementation routing, not an implementation or production-readiness claim
- **Audited baseline:** local `main` at `a507270071695e55d5a95200d35f02c1e519c106`
- **Audit date:** 2026-07-23
- **Program branch:** `codex/phase1-execution-program`
- **Program worktree:** `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\phase1-execution-program`

## 1. Purpose

This document is the coordinator's durable execution map for the active
one-supermarket Phase 1.

It answers:

- what is already implemented on the audited local baseline;
- what exists only in another branch or worktree;
- what has a usable plan, a stale plan, or no plan;
- what must be repaired before implementation can safely continue;
- which bounded slices may run in parallel;
- which shared integration work must remain serialized;
- what must merge, and in what order; and
- which specifications are deferred or forbidden for Phase 1.

This program replaces the routing conclusions in the untracked
`docs/plans/phase1-dependency-wave-router.md`. It does not edit or delete that
user-authored file. This program becomes coordinator authority only after it is
reviewed, accepted, and merged.

No specification is declared fully implemented or production ready by this
document.

## 2. Authority and audited reality

When sources conflict, use this order:

1. current repository `AGENTS.md`;
2. `docs/specs/00-phase1-workflow-map.md`;
3. the matching specification under `docs/specs`;
4. `docs/agent-guides/v2-foundation-spec-usage.md`;
5. a current, independently reviewed per-spec implementation plan;
6. current code, migrations, tests, Git history, worktrees, and durable review
   evidence;
7. older reset packets, checklists, root-level `specs`, and historical plans.

Important baseline facts:

- Local `main` is `a507270071695e55d5a95200d35f02c1e519c106`.
- The existing `origin/main` tracking ref is
  `b528df5002b4acf5c11c7e0cd0e44734b8225541`; local `main` is 106 commits ahead.
  No fetch was performed during the audit. Therefore local `main` is the
  audited integration baseline, but not yet a remotely reconciled trunk.
- `codex/phase1-reconciled-trunk` is 23 commits behind local `main` and is not
  the current integration tip.
- The root-level `specs/V2-*.md` files are older or broader duplicates.
  `docs/specs` is the active specification authority.
- Plan checkboxes and branch names are not proof of implementation or review.
  Code, ancestry, immutable evidence, and current review policy control.
- The active foundations are V2-001, V2-004, V2-026, and V2-050.
- V2-048 is not an active Phase 1 foundation or dependency.
- No current durable evidence supports an unconditional production-ready
  verdict for the whole Phase 1 system.

Older packets that retain V2-048 dependencies, call V2-033 unmerged, prescribe
manual rider assignment, use PhonePe as the active provider, or broaden Phase 1
into live ERP/POS integration are historical and must not drive execution.

## 3. Status vocabulary

| Status | Meaning |
|---|---|
| `MERGED_SLICE` | Bounded implementation is on the audited local baseline and may be consumed within its approved scope. |
| `MERGED_PARTIAL` | Material implementation is on the baseline, but the current specification still has missing behavior or a required repair. |
| `BRANCH_ONLY` | Valuable commits exist outside the baseline. They must be reconciled and freshly reviewed; they must not be restarted or merged wholesale. |
| `PLAN_ONLY_REVIEWED` | An executable, independently reviewed plan exists, but implementation has not started. |
| `PLAN_ONLY_BLOCKED` | A plan exists, but it is stale, unreviewed, review-blocked, or conflicts with current authority. |
| `PLAN_REQUIRED` | No current executable plan exists. Planning must precede implementation. |
| `EXTERNAL_BLOCK` | Named owner, provider, staging, legal, security, or operational evidence is required and cannot be invented by an agent. |
| `DEFERRED` | Deliberately outside active Phase 1. Absence is correct. |
| `REFERENCE_ONLY` | The specification supplies rules or guardrails but does not own a new runtime product lane. |
| `BLOCK_NOT_PRODUCTION_READY` | Work may be mergeable for a bounded slice but cannot be enabled or described as production ready. |

`MERGED_SLICE`, passing unit tests, or a branch named `completion` never imply
production readiness.

## 4. Canonical ownership and dependency spine

```mermaid
flowchart TD
  F["V2-001 / V2-004 / V2-026 / V2-050<br/>release, runtime, auth, contracts"]
  U["V2-029 upload"]
  P["V2-033 parser and staging"]
  M["V2-035 mapping suggestions"]
  A["V2-025 approval and apply"]
  C["V2-024 published catalog and read stock"]
  D["V2-014 serviceability"]
  X["V2-067 customer and addresses"]
  G["V2-039 commercial facts"]
  W["V2-071 windows and capacity"]
  L["V2-003 lifecycle policy"]
  K["V2-016 picker facts"]
  R["V2-038 refund policy"]
  O["V2-068 order root<br/>atomic order, stock, and capacity admission"]
  PAY["V2-012 Razorpay execution"]
  DEL["V2-028 delivery tasks"]
  INV["V2-040 invoices"]
  OPS["V2-013 operator adapters"]

  F --> U --> P --> M --> A --> C
  F --> D
  F --> X
  F --> G
  F --> W
  C --> O
  D --> O
  X --> O
  G --> O
  W --> O
  L --> O
  K --> O
  R --> O
  O --> PAY
  O --> DEL
  O --> INV
  O --> OPS
```

Ownership rules:

- V2-024 owns published listing, price, and stock-read authority.
- V2-025 owns approved import application into V2-024's existing authorities.
- V2-068 alone owns transactional availability and atomic order admission.
- V2-071 owns window/capacity policy and configuration; V2-068 owns
  order-bound booking writes inside the order transaction.
- V2-003 owns lifecycle decisions, not order persistence.
- V2-016 owns picker task facts and policy, not the order transaction.
- V2-038 owns refund eligibility and allocation policy; V2-068 owns atomic
  obligation persistence; V2-012 owns provider refund execution.
- V2-012 alone owns Razorpay calls, signatures, receipts, webhook claims, and
  provider-attempt state. Provider I/O never occurs inside a database
  transaction.
- V2-039 alone owns the three commercial configuration facts and their
  persistence. V2-068 snapshots and consumes them.
- V2-050 owns public route lifecycle, OpenAPI, compatibility, and generated
  clients.

## 5. Complete specification inventory

### 5.1 Foundations and reference surfaces

| Spec | Audited state | Current decision and exact next action |
|---|---|---|
| V2-001 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Repo, app, CI, and release foundations exist. Live CI trust, immutable release, observability, smoke, rollback, and ownership evidence remain blocked. The dirty, divergent `codex/v2-001-repair` worktree is not consumable wholesale. Reuse main's conventions; reopen only for a named defect or final release-evidence tranche. |
| V2-004 | `MERGED_PARTIAL`, `EXTERNAL_BLOCK`, `BLOCK_NOT_PRODUCTION_READY` | Runtime, RLS, tenant context, envelopes, idempotency, workers, webhooks, audit, and migration-authority code exist. The old migration-authority approval is inactive. Execute the focused repairs in Section 6 and create a reviewed idempotency retry/restart plan. Trusted-staging and rollback evidence remain separate production gates. |
| V2-026 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Substantial identity adapter, capability, step-up, protected-action, and audit implementation exists. Consume it; do not create parallel auth. Production enablement needs trusted-staging auth, capacity, outage, and rollback evidence. |
| V2-048 | `DEFERRED` | Not a Phase 1 foundation. Do not add feature-flag SDKs, experiments, rollout APIs, or a flag-platform dependency. |
| V2-050 | `MERGED_SLICE`, `BLOCK_NOT_PRODUCTION_READY` | Route, OpenAPI, generated-client, compatibility, and mobile long-tail foundations exist. Historical approval is conditional/stale under current policy. Consume the foundation, but serialize every contract change through a later integration worktree. |
| V2-051 | `DEFERRED` | No active event/outbox runtime. Existing plans are unchecked and depend on V2-048. Do not create generic ownerless events for Phase 1. |
| V2-052 | `DEFERRED` | No retention runtime. Existing plans are blocked and assume V2-048. Do not implement destructive retention, legal holds, WORM, or compliance export in Phase 1. |

### 5.2 Import, catalog, and stock-source path

| Spec | Audited state | Current decision and exact next action |
|---|---|---|
| V2-024 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Catalog schema, domain, routes, OpenAPI, and client exist. Current spec additionally requires `catalog_kind=packaged\|fresh_produce` and `primary_image_state=pending\|ready\|blocked`; these are absent. Create a focused additive compatibility plan and later implement it without creating another catalog or stock authority. |
| V2-025 | `PLAN_REQUIRED` | Import approval/apply authority is absent. The spec already owns `source_observed_at` and provenance; do not amend the spec merely to add them. First plan the provenance, whole-pack `N.000` conversion, stable listing lock order, and typed V2-068 rebase contract. Plan the full apply pipeline after V2-035. |
| V2-029 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Upload, recovery, migrations, contracts, and generated client are merged. Current spec adds `fresh_produce_sheet`, its route, guard, and idempotency scope; code supports only stock sheets and product images. Create a compatibility plan split into product-owned and serialized contract-integration slices. Complete V2-004 Plan 13 ownership adjudication. |
| V2-032 | `REFERENCE_ONLY`, `MERGED_SLICE` | Source-truth guardrail/diagnostic implementation exists. It is not a second mutation authority or a required product workflow service. Remove stale V2-048 assumptions from plans when touched. Its old GPT-5.4/dirty-checkout production verdict is not current evidence. No implementation lane is needed unless readiness is explicitly recertified. |
| V2-033 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Parser, staging, jobs, migrations, routes, contracts, and client are merged. Current spec requires immutable `import_kind=stock_sheet\|fresh_produce_sheet` and kind-specific validation; these are absent. Create a focused compatibility plan, preserving existing parser/staging authority. |
| V2-034 | `DEFERRED` | Do not build a local POS/ERP agent. |
| V2-035 | `PLAN_REQUIRED` | Mapping suggestions are absent. The historical plan depends on V2-048 and is not executable. Create a current plan for deterministic suggestions over scrubbed V2-033 samples, separate profiles by import kind, a fake provider, and operator approval through V2-025. |
| V2-036 | `DEFERRED` | Do not add automatic reconciliation. |
| V2-037 | `REFERENCE_ONLY` | This is the onboarding step that consumes V2-029 → V2-033 → V2-035 → V2-025 → V2-024. Do not build a standalone connector or service. Verify this chain later in V2-017. |
| V2-057 | `DEFERRED` | Physical reconciliation is outside active Phase 1. |
| V2-065 | `DEFERRED` | Do not add Tally/local-agent writeback. |
| V2-066 | `PLAN_REQUIRED` | The current narrow image workflow is absent and the old autonomous design is stale. Plan exactly one primary image, conservative allowlisted generation for generic produce, operator source material for specific or uncertain appearance, and reuse of V2-029 upload safety. Start after V2-024 identity/state and V2-025 approved listing identity exist. |

The currently merged import path cannot satisfy the current fresh-produce
workflow. The required compatibility sequence is:

1. V2-029 accepts and protects `fresh_produce_sheet`.
2. V2-033 persists and validates immutable `import_kind`.
3. V2-024 adds catalog kind and primary-image state.
4. V2-025 publishes provenance and the stock-rebase contract.
5. V2-035 produces non-authoritative mapping suggestions.
6. V2-025 applies an approved import to V2-024.
7. V2-066 supplies the single primary image.
8. V2-018 indexes the publishable result.
9. V2-069 presents the typed storefront experience.

### 5.3 Commerce, order, payment, and capacity

| Spec | Audited state | Current decision and exact next action |
|---|---|---|
| V2-003 | `MERGED_SLICE`, product partial | The pure lifecycle decision module is implemented and independently slice-approved. Do not add another V2-003 persistence lane. Consume it inside V2-068's order transaction. |
| V2-012 Razorpay | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Plans 01–02 delivered forced-RLS payment persistence and Razorpay adapter primitives. Exact-head Postgres tests contain unconditional repair-target skips, and intermediate evidence incorrectly claims production approval. Execute V2-004 Plan 12, correct evidence, and amend/review the event-driven V2-068 bridge before later routes, webhooks, authorization, and refunds. |
| V2-012 PhonePe | `DEFERRED` tombstone | PhonePe is retired. Preserve absence; Razorpay is the active provider. |
| V2-038 | `PLAN_ONLY_BLOCKED` | Plan-only branch `9a1be2586c0014903eefe54edd8f442c8d2d6135` is stale and unreviewed. First merge the workflow-map correction that reconciles its stale count with the detailed V2-038/V2-012 specs. Then rebaseline and review it. Plan 01 is a pure policy slice. Plan 02 must follow reconciled V2-016 facts and join V2-068's atomic integration history. The resulting set has four refund reasons, including `late_capture_after_closed_order`. |
| V2-039 | `PLAN_ONLY_BLOCKED` | Plan branch `23bcde6e3ce76e1c5745bf7043887fd696750e26` was Terra-reviewed but not independently review-clean. Review and merge the repaired plan set. It alone owns the three outlet commercial facts and migration `202607230039_v2_039_commercial_configuration.sql`. Remove the duplicate table/lock ownership from V2-068. |
| V2-040 | `PLAN_REQUIRED` | Invoice/receipt/credit-note behavior is absent. Plan only after stable V2-068 completion, V2-012/V2-038 payment/refund facts, and V2-039 configuration. |
| V2-045 | `DEFERRED` | No recurring orders. Explicit reorder only. |
| V2-059 | `DEFERRED` | No substitution model, routes, or UI. Picker outcomes remain Picked or Unavailable. |
| V2-068 | `BRANCH_ONLY`, `PLAN_ONLY_BLOCKED`, `BLOCK_NOT_PRODUCTION_READY` | Main has no `orderroot`. Reviewed Plans 01–04 exist only on stale branch history at `5acb6bd7460441831fc7976d849dd430417d4ae3`; sibling tips `e6484422150c83d2240ed4121a4f2aafa3f508c1` and `c4f21a0c076ad27b2cadfc3b3eb1304d5769e99b` diverge. The current spec changed, applied migration state is unknown, and Plan 03 duplicates V2-039 persistence. Create a clean reconciliation/extraction plan, audit applied state, resolve quote TTL and payment bridge contracts, remove duplicate authority, and freshly review Plans 01–04. Do not resume at Plan 05. |
| V2-071 | `MERGED_PARTIAL`, `BLOCK_NOT_PRODUCTION_READY` | Plans 01–06 delivered window/capacity policy, schema/store, and advisory configuration. Execute V2-004 Plan 14 and independently review the later `7d71c186` behavior. Order-bound booking, contract, runtime, and final evidence wait for V2-068. |

V2-068's final transaction must atomically commit the order root, all stock
commitments, exactly one capacity booking, the successful idempotency result
and digest, audit, and required outbox facts—or commit none of them.

Required lock order:

1. V2-004 idempotency record;
2. quote or existing order root;
3. fulfilment window slot;
4. listing-stock accounts in ascending `listing_id`;
5. order, booking, and commitment child rows.

After those locks are held, V2-068 rechecks server time and every expected
version before it writes.

### 5.4 Customer, staff, delivery, and operations

| Spec | Audited state | Current decision and exact next action |
|---|---|---|
| V2-010 | `PLAN_REQUIRED` | `apps/customer-app` is a null product scaffold with accepted auth/runtime primitives. Plan after stable generated contracts. Do not invent screen-local domain authorities. |
| V2-011 | `PLAN_REQUIRED` | Existing OTP routes are V2-026 foundation. A production MSG91 transport/provider, runtime configuration, and DLT evidence are absent. Plan the smallest transport adapter; do not create a general notification platform. |
| V2-013 | `PLAN_REQUIRED` | `apps/operator-dashboard` is scaffolding. Plan a thin adapter over V2-024, V2-039, V2-071, and other owning modules; do not add product persistence. The earliest bounded adapter follows merged V2-039 activation. |
| V2-014 | `PLAN_ONLY_BLOCKED` | Plan-only branch `4eb7119e62e527696b549546ef0d42e80b89f872` has no implementation and lacks required independent plan review. Reconcile and review it, then execute its persistence-free contract. Persistence waits for V2-004 migration authority. |
| V2-015 | `PLAN_REQUIRED` | `apps/rider-app` is a null product scaffold. Plan after V2-028 task fixtures and generated client are stable. |
| V2-016 | `BRANCH_ONLY`, `BLOCK_NOT_PRODUCTION_READY` | Branch `cd6150d2083ee8065f5cb534de4ad80b4139df5f` contains reviewed picker policy/schema Plans 01–04 plus an unreviewed V2-026 picker-membership follow-up. Reconcile only the owned commits onto a clean current base, rerun RLS/migration checks, and review the membership slice. Plan 05 remains blocked on the V2-011/V2-026 native-session condition. The picker app itself remains a null scaffold. |
| V2-017 | `PLAN_REQUIRED`, final gate | Owns final onboarding/readiness proof, not runtime. Plan and run only after all active scopes have final reviews, rollback/recovery evidence, real actors/devices/providers, and merged integration. |
| V2-018 | `PLAN_REQUIRED` | PostgreSQL catalog search is absent. Plan alias/ranking ownership first, then a focused query/index slice after V2-025 and V2-066. Do not introduce Meilisearch. |
| V2-028 | `PLAN_REQUIRED` | Delivery-task authority, schema, atomic self-claim, routes, and clients are absent. Plan a data-only task/state/claim contract first. Use automatic pool release and rider self-claim, not manual assignment. Persistence waits for V2-004 remediation. |
| V2-030 | `DEFERRED` | Retired into V2-013. Do not revive standalone platform admin. |
| V2-067 | `PLAN_ONLY_BLOCKED` | Plan-only branch `4e6d7669a655cbb9e086c9b4de9ab580dd1edbfc` has no durable independent review and no implementation. Review/reconcile it, then execute the persistence-free facts/validation slice. Persistence waits for V2-004. |
| V2-069 | `PLAN_REQUIRED` | Typed storefront presentation is absent. Plan after V2-018 search and V2-066 primary-image facts are stable. Consume V2-024; do not create another catalog. |
| V2-070 | `PLAN_REQUIRED` | Customer location flow is absent. Plan after V2-014 serviceability and V2-067 confirmed-address interfaces merge. |
| V2-072 | `DEFERRED` | No live rider tracking. Phase 1 uses bounded status polling. |
| V2-073 | `DEFERRED` | No membership/support purchase or entitlement flow. V2-012 remains grocery-payment-only. |

## 6. Repairs required before ordinary execution

### 6.1 V2-004 migration-authority remediation

Plans 10–15 are merged as planning documents at the audited baseline, but their
implementation is open.

The user accepted amendment commit `9989debf` for coordination, and it is
reachable from local main. That acceptance does not by itself create the
durable Commerce, Security, and SRE acceptance artifact required by Plans
10/15. The specification still says
`proposal_pending_explicit_owner_acceptance`, and
`docs/specs/V2-004-dedicated-migration-authority-acceptance.json` is absent.
Agents must not fabricate those owners or signatures.

Safe parallel work from exact base
`56768a6d9f083856ebf7c8268f8af26c46a4cd1b`:

| Lane | Worktree | Branch | Scope |
|---|---|---|---|
| Plan 12 | `V2-012-exact-head-fixture` | `codex/v2-012-exact-head-fixture-remediation` | Repair only the V2-012 private exact-head fixture and its owned evidence. |
| Plan 13 | `V2-029-preflight-owner` | `codex/v2-029-preflight-owner-review` | Make the bounded V2-029 ownership decision; no product-code expansion without a proven defect. |
| Plan 14 | `V2-071-bounded-fixture-owner` | `codex/v2-071-bounded-fixture-owner-review` | Repair only the V2-071 private bounded fixture and its owned evidence. |

In parallel, create the fixed final-integration lane from the same exact base:

- worktree `V2-004-forward-integration`;
- branch `codex/v2-004-forward-integration`.

Run only Plan 15 Tasks 1–2 there: record real three-owner acceptance for the
old hash, make the minimal amendment, record real three-owner acceptance for
the new hash, invalidate the old chain, and commit that authority contract.
That commit is `AUTHORITY_CONTRACT_SHA`.

Plan 11 starts only from `AUTHORITY_CONTRACT_SHA` in:

- worktree `V2-004-authority-boundary`;
- branch `codex/v2-004-authority-boundary-remediation`.

It may then repair namespace, temporary-schema ordering/shadowing, role
reachability, and ownership enforcement while Plans 12–14 continue.

Do not merge the evidence branches wholesale into main. Preserve reviewed
source/evidence commits and feed them to the final integration lane in this
order:

1. Plan 13;
2. Plan 14;
3. Plan 12;
4. Plan 11 after its external gate;
5. resume Plan 15 Tasks 3–9 in `codex/v2-004-forward-integration` for final
   integration, replacement evidence, and independent review.

Until Plan 15 closes, new product migrations remain blocked.

### 6.2 V2-004 idempotency follow-up

The code has a `failed_retryable` state, but the audited baseline lacks the
planned safe restart and stored-response digest interfaces. First create and
review a focused plan for:

- retryable abort/restart;
- prepared-commit failure recovery;
- stored-response execution digest propagation; and
- focused concurrency and Postgres evidence.

The plan should remain bounded to the established
`services/core/internal/idempotency` authority. It must not create a second
transaction or request-deduplication authority.

### 6.3 Plan-set and branch reconciliation

These may be researched and repaired in parallel because they own different
documentation paths:

- V2-014: finish independent forensic plan review and correct valid findings.
- V2-039: finish independent forensic plan review and remove any assumption
  that V2-068 owns its table or lock.
- V2-067: perform a durable independent plan review.
- V2-038: after the workflow-map wording correction in Section 6.4 merges,
  rebaseline the stale plan set and review it against four refund reasons and
  current V2-016/V2-068 ownership.
- V2-016: create a clean extraction/reconciliation plan for the reviewed policy
  and schema commits plus the separately unreviewed V2-026 membership commit.
- V2-068: reconcile divergent branches, current spec hash, migration applied
  state, V2-039 ownership, quote TTL, idempotency, provenance, and payment
  bridge before deciding which commits may be replayed.

Do not cherry-pick an entire stale or mixed branch.

### 6.4 Current-spec compatibility repairs

Create independently executable, split plans for:

- V2-024 catalog kind and primary-image state;
- V2-029 fresh-produce upload kind;
- V2-033 immutable import kind and kind-specific validation;
- V2-025 provenance, whole-pack conversion, lock order, and rebase interface;
- V2-012 committed event/payment-fact bridge to V2-068; and
- `docs/specs/00-phase1-workflow-map.md` wording from three to four refund
  reasons. Merge and review this correction before approving or merging the
  V2-038 rebaseline.

Shared route, OpenAPI, generated-client, runtime, and migration integration
must be later explicit slices, not hidden inside product-domain worktrees.

## 7. Corrected dependency waves

Each wave is a gate. Work may start within a wave only when its listed
prerequisites are true. The coordinator merges one completed, reviewed wave at
a time.

### Wave 0 — adopt the program and establish one baseline

**Serial coordinator work**

1. Independently review and accept this program.
2. Decide whether local `main@a507270` will be published as the integration
   baseline or reconciled to a freshly fetched remote ref.
3. Record the exact baseline SHA.
4. Rescan branches, worktrees, migration identifiers, dirty paths, and shared
   integration reservations.
5. Never use `codex/phase1-reconciled-trunk@4d29f1b` as the current tip.

**Exit:** one clean, named, portable baseline from which all new worktrees are
created.

### Wave 1 — planning, forensic review, and safe existing repairs

The following lanes may run concurrently:

| Lane | Worktree/branch convention | Output |
|---|---|---|
| V2-004 Plans 12, 13, 14 | Exact names in Section 6.1 | Reviewed repair commits held for Plan 15 |
| V2-004 Plan 15 Tasks 1–2 | `V2-004-forward-integration` / `codex/v2-004-forward-integration` | Real accepted `AUTHORITY_CONTRACT_SHA`, or a durable external block |
| V2-004 idempotency | `V2-004-idempotency-followup` / `codex/v2-004-idempotency-followup-plan` | Reviewed executable plan |
| V2-014 plan review | `V2-014-plan-review-current` / `codex/v2-014-plan-review-current` | Current reviewed plan set |
| V2-039 plan review | `V2-039-plan-review-current` / `codex/v2-039-plan-review-current` | Current reviewed plan set |
| V2-067 plan review | `V2-067-plan-review-current` / `codex/v2-067-plan-review-current` | Current reviewed plan set |
| V2-038 plan refresh | `V2-038-plan-refresh` / `codex/v2-038-plan-refresh` | Rebased reviewed plan set |
| V2-016 reconciliation planning | `V2-016-reconciliation-plan` / `codex/v2-016-reconciliation-plan` | Commit-by-commit extraction and review plan |
| V2-068 reconciliation planning | `V2-068-reconciliation-plan` / `codex/v2-068-reconciliation-plan` | Current plan set and branch disposition |
| V2-012 bridge amendment | `V2-012-orderroot-bridge-plan` / `codex/v2-012-orderroot-bridge-plan` | Reviewed bridge amendment/plan |
| Import compatibility planning | One worktree each for V2-024, V2-029, V2-033, V2-025 | Four disjoint reviewed plan sets |

Plan 11 remains waiting until the Plan 15 lane produces
`AUTHORITY_CONTRACT_SHA`; it then starts from that commit in the exact
worktree/branch named in Section 6.1.

**Merge order:** review-only/spec corrections first; then plan-only branches.
Inside the V2-004 lane, Plan 15 Tasks 1–2 precede Plan 11, after which the exact
integration order is Plan 13 → Plan 14 → Plan 12 → Plan 11 → Plan 15 Tasks
3–9. No production code from V2-016 or V2-068 merges in this wave.

**Exit:** every Wave 2 implementation target has a current, independently
reviewed, executable plan with exact ownership and verification commands.

### Wave 2 — persistence-free contracts and foundation behavior

After Wave 1 plans merge, these product-owned slices may execute concurrently
in separate worktrees:

- V2-004 idempotency retry/restart and stored-response digest;
- V2-014 pure serviceability facts/decision contract;
- V2-067 pure customer/address facts and validation;
- V2-039 pure commercial facts and validation;
- V2-038 Plan 01 pure refund policy;
- the reviewed V2-016 policy slice, replayed only if reconciliation confirms
  its exact bytes remain valid;
- V2-025 provenance/rebase interfaces without persistence;
- persistence-free V2-024/V2-029/V2-033 type/fixture compatibility where the
  accepted plans make it independently testable.

Each branch owns only its deep module, tests, and fixtures. It must not edit
shared routes, OpenAPI, generated clients, runtime wiring, jobs, SQLC output, or
release evidence.

**Wait:** all new product migrations, V2-068 schema replay, public routes, and
app work.

**Merge order:** V2-004 idempotency first; then disjoint fact/contract slices
in any reviewed order. Rebase and rerun focused cloud verification immediately
before each merge.

**Exit:** stable, merged domain facts and retry behavior, with no duplicate
authority.

### Wave 3 — migration authority and disjoint persistence

This wave opens only after V2-004 Plan 15 closes and migration authority is
genuinely accepted, implemented, verified, and independently reviewed.

Disjoint persistence slices may then run concurrently if their plans reserve
unique migration identifiers and paths:

- V2-014 serviceability store/RLS;
- V2-067 customer/address store/RLS;
- V2-039 commercial configuration store/RLS at `202607230039`;
- V2-024 catalog compatibility migration;
- V2-029 fresh-produce upload compatibility migration;
- V2-033 import-kind compatibility migration;
- V2-025 provenance/apply foundation;
- reconciled V2-016 picker schema and separately reviewed V2-026 membership.

Before creating any worktree, run a fresh global migration-ID and applied-state
scan. A dependency available only in an unmerged worktree is forbidden.

**Merge order:** foundations and owner contracts first; then disjoint
persistence branches; then fresh combined migration/RLS review. V2-039 must
merge before V2-068 schema reconciliation.

**Exit:** all facts needed by V2-068 are consumable from the integration
baseline.

### Wave 4 — reconcile V2-068 Plans 01–04

This is a serial, nondeployable reconciliation lane:

1. audit whether any V2-068 migration was applied outside Git;
2. adjudicate `5acb6bd`, `e648442`, and `c4f21a0` commit by commit;
3. replay only owned, current-spec-compatible commits;
4. remove V2-039 table, migration, and advisory-lock ownership;
5. bind the accepted V2-004 migration and idempotency contracts;
6. record the dependency-router owner decision required by the current V2-068
   specification and obtain explicit V2-068 owner acceptance of the exact
   migration-authority proposal/hash;
7. bind V2-025 provenance/rebase interfaces;
8. record the exact quote TTL decision;
9. bind the corrected V2-012 event/payment-fact bridge;
10. rerun all plan-required cloud verification; and
11. independently review the reconciled contract and schema.

Reserve the V2-068 migration sequence only after the global scan. Do not
partially deploy this history.

**Exit:** a clean, reviewed orderroot base on the integration baseline.

### Wave 5 — V2-068 quote and stock behavior

Execute the current equivalents of V2-068 Plans 05–08 only after current
V2-014, V2-067, V2-039, V2-071, V2-024, and V2-025 facts are merged.

Product-owned quote and stock-rebase slices may be split into parallel
worktrees only when their owned paths and migrations are disjoint. They must
rejoin through a dedicated V2-068 integration worktree before review.

**Exit:** quote, price snapshot, serviceability, address version, capacity
advice, provenance, and stock-rebase contracts are current and reviewed.

### Wave 6 — atomic order, capacity, picking, and refund obligations

This is one coordinated integration history:

- V2-068 order admission/transaction;
- V2-071 order-bound booking and exact-once release;
- V2-038 refund-obligation persistence;
- V2-003 lifecycle decisions; and
- reconciled V2-016 picker facts.

Pure owner modules may prepare disjoint commits, but the transaction seam,
migrations, lock order, failure behavior, and combined review are serial.

**Exit:** one reviewed transaction proves all-or-nothing order, stock,
capacity, idempotency, audit, and outbox behavior.

### Wave 7 — serialized public contracts and runtime wiring

Only one integration worktree at a time may edit shared contract/runtime
surfaces. Recommended serial order:

1. V2-068 order/cart contract;
2. V2-071 window contract;
3. V2-068 context/runtime composition;
4. V2-014/V2-067 customer-facing contract additions;
5. V2-016 staff contract;
6. V2-012 payment contract.

Run V2-050 compatibility and generated-client gates after each accepted
contract tranche. Never allow product worktrees to regenerate shared snapshots.

**Exit:** one coherent OpenAPI/client/runtime state on the integration baseline.

### Wave 8 — Razorpay and refund execution

After the corrected bridge and orderroot facts merge:

- execute V2-012 authorization, webhook, reconciliation, and receipt slices;
- execute V2-038 provider-refund acceptance and orchestration;
- keep provider calls outside database transactions;
- persist unknown outcomes and reconcile them; and
- preserve V2-012 as the sole provider-attempt owner.

V2-012 final readiness remains blocked until real provider/staging evidence
exists.

### Wave 9 — fulfilment, delivery, operators, and apps

Plan creation may begin earlier, but implementation consumes only merged
contracts:

1. finish V2-016 picker workflow and picker app;
2. implement V2-028 delivery-task policy, persistence, self-claim, contract,
   and runtime;
3. implement V2-070 location flow after V2-014/V2-067;
4. implement V2-013 operator adapters without new domain authorities;
5. implement V2-011 MSG91 transport;
6. implement V2-010 customer app against generated fixtures/clients;
7. implement V2-015 rider app against V2-028; and
8. plan and implement V2-040 after completion/refund facts stabilize.

App screen work may fan out only after fixtures and generated clients merge.

### Wave 10 — import/catalog customer-visible completion

This track may run in parallel with Waves 4–9 when its own prerequisites are
merged and it does not touch reserved shared files:

1. V2-029 fresh-produce compatibility;
2. V2-033 import-kind compatibility;
3. V2-024 catalog/image-state compatibility;
4. V2-025 provenance contract;
5. V2-035 mapping suggestions;
6. V2-025 full approval/apply;
7. V2-066 primary image;
8. V2-018 PostgreSQL search;
9. V2-069 typed storefront.

Contract and runtime portions rejoin the serialized Wave 7 lane.

### Wave 11 — onboarding and production-readiness gate

V2-017 is last.

It verifies the actual one-store upload → parse → map → approve → publish →
shop → reserve → pay → pick → handoff → deliver/collect → refund/invoice flow,
including rollback, recovery, observability, real actors/devices/providers,
security/privacy, and owner acceptance.

Only an independent GPT-5.6 Terra production-readiness reviewer may emit:

- `APPROVE_PRODUCTION_READY`; or
- `BLOCK_NOT_PRODUCTION_READY`.

Conditional approval is a block.

## 8. Shared and generated-file reservations

Product-domain worktrees must not independently edit:

- `services/core/internal/api/openapi.go`;
- `services/core/internal/api/openapi_test.go`;
- `services/core/internal/api/problem.go`;
- `services/core/internal/api/route_record.go`;
- `services/core/internal/api/route_record_test.go`;
- `services/core/internal/apiversioning/**`;
- `services/core/internal/authz/capability.go`;
- `services/core/internal/httpserver/**`;
- `services/core/cmd/core/**`;
- `services/core/internal/jobs/**` and shared job registration;
- `services/core/internal/observability/**`;
- `services/core/internal/db/queries/**`, SQL query sources, and SQLC
  configuration/output;
- global route-registry migrations;
- `packages/api-contracts/openapi/**`;
- `packages/api-contracts/fixtures/**`;
- OpenAPI compatibility baselines and aliases;
- `packages/api-client-ts/src/generated/core.ts`;
- the generated-client manifest and other generated clients/manifests;
- repository-wide release/readiness evidence; or
- another specification's owned migration, store, table, lock, fixture, or
  transaction.

Those files belong to an explicit later contract or runtime-integration
worktree. Integration plans may wire already-complete behavior; they may not
hide unfinished product logic.

Every migration-owning plan must reserve an identifier and rescan the complete
integration baseline immediately before implementation and merge.

## 9. Worktree, review, verification, and merge protocol

For every coordinator-issued task:

1. inspect current Git, worktrees, spec, plan, implementation, and durable
   evidence;
2. choose a plan-creation prompt when the plan is absent, stale, unreviewed, or
   mismatched; otherwise issue a plan-execution prompt adapted to the exact
   slice;
3. acknowledge and follow
   `docs/agent-guides/model-orchestration.md`, repository `AGENTS.md`, and the
   assigned Ponytail/Superpowers and technology skills;
4. create a clean isolated worktree from the coordinator-recorded baseline
   using `codex/<canonical-slice>` naming;
5. preserve all user-authored and unrelated changes;
6. implement only the assigned owned paths and migration identifiers;
7. treat contracts available only in unmerged worktrees as forbidden;
8. use the Zapna cloud worker for builds, tests, lint, generation, migrations,
   and diagnostics; local work is limited to source/docs/Git inspection and
   edits;
9. run only the exact plan-required commands, with command, exit code, summary,
   and artifact paths recorded;
10. terminate the shared cloud worker after each serialized verification
    session, except that V2-004 Plans 11–15 follow Plan 10's stricter shared
    lifecycle: individual lanes neither start nor stop the worker, the named
    verification coordinator queues all remote commands, and that coordinator
    performs the final termination;
11. obtain independent model review for every implementation, using separable
    reviewers for security/RLS, transactions/failures, and contracts when
    warranted;
12. correct valid P0–P2 findings, rerun focused verification, and repeat review
    until no material finding remains;
13. merge reviewed commits, not dirty worktrees or entire mixed branches;
14. rebase/reconcile and rerun focused verification immediately before merge;
15. update this program after each accepted merge; and
16. advance only one dependency wave at a time.

If an independent GPT-5.6 Sol review is accidentally used where Luna was
requested, accept the valid independent review and do not repeat it solely for
the label. Do not substitute weaker prohibited review evidence.

## 10. Dirty and stale worktree quarantine

Preserve and do not use these as integration bases:

- local main's untracked `docs/plans/phase1-dependency-wave-router.md`;
- dirty, highly divergent `codex/v2-001-repair`;
- `codex/v2-024-pr` with a modified
  `services/core/internal/db/tenant_context.go`;
- dirty `codex/spec-worktree-orchestration`;
- detached V2-004 worktrees containing untracked evidence;
- detached/alternate V2-024 reviewer histories;
- disconnected `codex/execute-v2-*` snapshot branches; and
- stale mixed V2-016/V2-068 branches before commit-level reconciliation.

No cleanup, reset, deletion, or overwrite is authorized by this program.

## 11. Immediate coordinator action

Do not begin a broad specification implementation yet.

The immediate safe wave is:

1. review and accept this program;
2. establish and publish/reconcile one integration baseline;
3. start V2-004 Plans 12, 13, and 14 in parallel from their exact base, and
   start the fixed Plan 15 integration lane for Tasks 1–2 and real owner
   acceptance;
4. create/review the V2-004 idempotency follow-up plan;
5. independently repair/review the V2-014, V2-039, V2-067, and V2-038 plan
   sets;
6. create commit-level reconciliation plans for V2-016 and V2-068;
7. create the V2-012 bridge and V2-024/V2-029/V2-033/V2-025 compatibility
   plans; and
8. keep V2-004 Plan 11 and all new product migrations blocked until Plan 15
   Tasks 1–2 produce the named, durable `AUTHORITY_CONTRACT_SHA`.

After those outputs are independently reviewed and merged, the coordinator
will issue bounded execution prompts for Wave 2 and identify the exact
concurrent worktrees and merge order from the then-current baseline.

This document intentionally contains no agent prompts.
