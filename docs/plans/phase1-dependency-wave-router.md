# Phase 1 Dependency-Wave Execution Router

**Purpose:** Tell an implementation agent which spec and plan range to execute
now, when to pause it, which prerequisite to execute next, and exactly where to
resume.

**Execution mode:** One implementation owner works inline. Independent reviewers
remain read-only. Do not start a second implementation lane.

**Updated:** 2026-07-21

## Read This First

Use this loop:

1. Start at the first unfinished wave below.
2. Execute the named implementation plan and its paired review.
3. Stop at the stated pause point.
4. If the next plan is blocked, execute the named prerequisite row.
5. Return to the recorded resume point.
6. Merge verified work into the reconciled trunk before another spec consumes
   it. An unmerged worktree is evidence, not a dependency.

Plan `00` is the spec's index and routing contract. Read it; do not treat it as
an implementation slice.

This file owns cross-spec execution order. Each spec's accepted Plan `00` owns
the order inside that spec. If they conflict, stop and amend one of them before
implementation; do not guess.

## Status Vocabulary

| Status | Meaning |
| --- | --- |
| `MERGED_VERIFIED` | Implementation, fresh verification, and required review are on the reconciled trunk. |
| `COMMITTED_UNMERGED` | Work is preserved in Git but must be reconciled and verified before consumption. |
| `ACTIVE` | The single inline implementation currently being executed. |
| `PAUSED` | The next plan has a named unmet dependency and a recorded resume point. |
| `READY` | Every named dependency is `MERGED_VERIFIED`. |
| `PLAN_REQUIRED` | The active spec exists but an executable plan set or focused amendment must be written and reviewed first. |
| `BLOCKED_EXTERNAL` | Code is complete for the slice but credentials, staging, provider, approval, or operational evidence is missing. |
| `DEFERRED` | Not part of the Phase 1 execution route. |

Never translate `COMMITTED_UNMERGED`, `PAUSED`, or `BLOCKED_EXTERNAL` into
"complete."

## Preserved Checkpoints

These are preservation facts, not permission to consume unmerged code.

| Spec/slice | Recorded state | Preserved ref | Resume point |
| --- | --- | --- | --- |
| V2-001, V2-004, V2-026, V2-050 foundations | User reports complete; reconcile with remote trunk before reuse | Local and remote trunk histories | Foundation follow-ups only when a consuming plan names one |
| V2-003 Plans 01-11 | Completed lifecycle rule slice on local `main` | `94b2167` | Runtime composition is owned by V2-068 |
| V2-071 Plans 01-06 | Completed policy, schema/store, and advisory/configuration slices | `18a35b0` | Resume at Plan 07 in Wave 4 |
| V2-012 Plans 01-02 | Completed payment persistence and Razorpay adapter primitives | `645e6b9`, `1119b00` | Resume at Plan 03 in Wave 6 |
| V2-016 Plans 01-04 | Git history records reviewed policy and schema slices; verify during reconciliation | `cd6150d` branch head | Resume at Plan 05 in Wave 7 |
| V2-038 Plan set | Plans exist; no implementation completion is recorded | `9a1be25` | Execute Plan 01 in Wave 2 |
| V2-068 Plan set | Plan set preserved; implementation state must be read from the active worker before resuming | `6fc7282` planning commit | Start/resume at the first unverified plan in Wave 1 |

## Resume Stack

This is the short version of the entire router.

```text
V2-068: execute 01-04, then pause
  -> execute prerequisite Wave 2
  -> resume V2-068 at 05-08
  -> compose V2-068 09 with V2-071 07 and V2-038 02

V2-071: 01-06 preserved, pause
  -> resume 07-08 during V2-068 atomic composition
  -> resume 09-13 after the V2-068 selection/transaction interface exists

V2-012: 01-02 preserved, pause
  -> resume 03-09 after V2-068 publishes its payment fact interface

V2-016: 01-04 observed on its branch, pause
  -> resume 05-12 after reconciliation
  -> resume 13-17 after V2-068/V2-028 contracts merge
```

## Dependency-Wave Route

Execute the rows from top to bottom. A row may be skipped only when its exact
completion commit and review evidence are already on the reconciled trunk.

### Wave 0 - Reconcile The Baseline

| Execute | Stop when | Then |
| --- | --- | --- |
| Reconcile `origin/main`, local `main`/V2-003, V2-071 through Plan 06, and V2-012 through Plan 02 without deleting or rewriting their source branches | One reviewed trunk contains all preserved commits and fresh collision/gate results | Continue to Wave 1 |

Do not touch or clean a dirty worktree. The existing V2-068 worktree currently
contains staged V2-033 paths; its owner must checkpoint those paths on their
own correct branch before that worktree can participate in reconciliation.

### Wave 1 - Publish The V2-068 Deep Interface

| Execute | Pause after | Blocked by | Resume |
| --- | --- | --- | --- |
| V2-068 Plans 01-02 | Plan 02 approval | Reconciled baseline | V2-068 Plan 03 |
| V2-068 Plans 03-04 | Plan 04 approval | V2-068 Plan 02 | Wave 2, then V2-068 Plan 05 |

If the active V2-068 worker already completed one of these pairs, review its
commit and evidence. Do not rerun or overwrite it.

### Wave 2 - Build The Missing Inputs Needed By V2-068

Execute this wave inline in the listed order. These specs are peer modules, not
implementations inside `orderroot`.

| Order | Execute | Current state | Completion condition that unblocks V2-068 |
| --- | --- | --- | --- |
| 2.1 | V2-004 retryable-abort/restart and stored-response digest follow-up named by V2-068 Plan 00 | `PLAN_REQUIRED` focused foundation follow-up | Reviewed implementation is merged; retryable transaction failures cannot become stored successes |
| 2.2 | V2-014 serviceability core | `PLAN_REQUIRED` | Reviewed `decide_delivery` interface, versioned decision facts, radius/override rules, provider adapter, persistence, RLS, and tests are merged; quote/order integration remains a later adapter |
| 2.3 | V2-067 customer/address core | `PLAN_REQUIRED` | Reviewed authenticated customer, confirmed address version, selected address, and receiver snapshot facts/persistence are merged; live MSG91 and downstream reveal remain later adapters |
| 2.4 | V2-039 three-value commercial configuration | `PLAN_REQUIRED` | Reviewed immutable minimum-subtotal, delivery-fee, and free-delivery-threshold facts are merged; V2-013 remains the mutation adapter |
| 2.5 | V2-038 Plan 01 | `READY` after baseline | Pure refund eligibility/amount interface and fixture are reviewed and merged |
| 2.6 | V2-025 observation/provenance amendment | `PLAN_REQUIRED` focused amendment | Reviewed `source_observed_at`, provenance, whole-pack conversion, and stable publish ordering contract is merged |
| 2.7 | V2-012 event-driven authorization/fact-delivery spec and plan amendment named by V2-068 Plan 00 | `PLAN_REQUIRED` amendment; do not redo Plans 01-02 | Circular direct V2-068 commands are removed and the reviewed event/DTO seam is accepted |
| 2.8 | V2-068 quote lifetime amendment | `PLAN_REQUIRED` exact spec decision | The quote TTL is a reviewed exact value in the active spec; it is not guessed in code |

When all rows are merged, return to V2-068 Plan 05.

### Wave 3 - Complete V2-068 Commerce And Stock Slices

| Execute | Pause after | Dependency | Resume |
| --- | --- | --- | --- |
| V2-068 Plans 05-06 | Plan 06 approval | Wave 2 address, serviceability, commercial facts, quote TTL; V2-071 Plan 06 | V2-068 Plan 07 |
| V2-068 Plans 07-08 | Plan 08 approval | Wave 2 V2-025 provenance amendment and V2-024 foundation | Wave 4 |

### Wave 4 - Compose Order, Capacity, And Refunds Once

This is one coordinated inline slice because V2-068 owns the transaction.
V2-071 and V2-038 contribute their rules and acceptance evidence; they do not
open a second transaction or duplicate persistence.

| Execute in order | Why |
| --- | --- |
| V2-068 Plan 09 plus V2-071 Plan 07 acceptance scope | Add atomic order admission, stock commitment, and capacity booking through the one deep `orderroot` interface |
| V2-038 Plan 02 on the same non-deployable integration history | Add refund obligations through the V2-038-owned additive extension point |
| V2-068 Plan 10 and V2-071 Plan 08 | Independently review the combined transaction, concurrency, RLS, idempotency, release, and refund behavior |

Required before this wave: V2-003, V2-014, V2-067, V2-071 Plans 01-06,
V2-038 Plan 01, V2-068 Plans 01-08, and the V2-004 follow-up are all
`MERGED_VERIFIED`.

### Wave 5 - Publish HTTP And Generated Contracts Serially

Shared route/OpenAPI/generated files have one inline owner at a time.

| Order | Execute | Starts after |
| --- | --- | --- |
| 5.1 | V2-068 Plans 11-12 | Wave 4 approvals |
| 5.2 | V2-071 Plans 09-10 | V2-068 stable selection DTO and V2-071 Plan 08 |
| 5.3 | V2-068 Plans 13-14 | V2-068 Plan 12 and serialized completion of V2-071 contract files |

### Wave 6 - Resume Payments And Refund Execution

| Order | Execute | Starts after |
| --- | --- | --- |
| 6.1 | V2-012 Plans 03-04 | V2-012 amendment plus V2-068 reviewed authorization/fact contracts |
| 6.2 | V2-038 Plan 03 acceptance gate | V2-038 Plans 01-02 and V2-012 Plan 04 |
| 6.3 | V2-012 Plan 05 | V2-038 obligation persistence and V2-012 Plan 04 fact/outbox store |
| 6.4 | V2-012 Plans 06-07 | V2-012 Plans 03-05 and serialized shared-contract ownership |

Pause V2-012 after Plan 07. Operations resume in Wave 8 and final readiness
resumes in Wave 10.

### Wave 7 - Publish Fulfilment And Runtime Input Contracts

| Order | Execute | Current plan state | Purpose |
| --- | --- | --- | --- |
| 7.1 | Reconcile/verify V2-016 Plans 01-04, then execute Plans 05-12 | Plan set exists; 01-04 observed on `cd6150d` | Publish picker contracts and app behavior without runtime/orderroot wiring |
| 7.2 | V2-070 customer location flow | `PLAN_REQUIRED` | Join V2-014 provider/serviceability and V2-067 confirmed-address interfaces |
| 7.3 | V2-028 delivery-task core through its reviewed data/task contract | `PLAN_REQUIRED` | Publish packed-task, rider-claim, receiver-reveal, COD, and delivery facts consumed by V2-068/V2-016 |
| 7.4 | V2-013 commercial activation writer | `PLAN_REQUIRED` focused tranche | Mutate V2-039 revisions only while holding the V2-068 commercial advisory lock |
| 7.5 | V2-016 Plans 13-14 | Existing plan set | Wire reviewed picker facts to merged V2-068/V2-028 contracts |

Do not wait for the complete customer, rider, picker, or operator UI before
publishing their stable data-only facts. Do not enable UI/runtime paths until
their owning integration plans are reviewed.

### Wave 8 - Converge The Core Runtime

| Order | Execute | Starts after |
| --- | --- | --- |
| 8.1 | V2-068 Plans 15-16 | Waves 4-7 plus reviewed V2-025, V2-071, V2-067, V2-014, V2-038, V2-016, V2-028, V2-012, and V2-013 contracts |
| 8.2 | V2-071 Plans 11-12 | V2-071 Plans 07-10 and V2-068 runtime composition |
| 8.3 | V2-012 Plan 08 | V2-012 Plan 07 runtime integration |
| 8.4 | V2-038 Plan 04 | Corrected V2-012 execution plus lifecycle/picker/delivery contracts |
| 8.5 | V2-016 Plans 15-16 | V2-016 Plans 09-14 plus Android/staging evidence |

Each row can end as `BLOCKED_EXTERNAL` when its implementation is complete but
real credentials, staging, device, dashboard, alert, or rollback evidence is
missing. Continue only with work that does not falsely consume that evidence.

### Wave 9 - Finish The Remaining Phase 1 Product Lanes

Specs without plan sets must receive an executable Plan `00` and paired
implementation/review plans before code. Execute in this order because each row
feeds the next customer-visible module.

| Order | Spec route | Plan state | Dependency outcome |
| --- | --- | --- | --- |
| 9.1 | V2-035 mapping suggestions | `PLAN_REQUIRED` | Consume V2-033 staged/scrubbed rows; publish suggestions only |
| 9.2 | V2-025 full validate/preview/approve/apply pipeline | `PLAN_REQUIRED` beyond the Wave 2 amendment | Publish approved catalog/stock through V2-024 and V2-068 stock locks |
| 9.3 | V2-066 primary-image sourcing/regeneration | `PLAN_REQUIRED` | Consume approved listing identity; never publish structured facts |
| 9.4 | V2-018 PostgreSQL catalog search | `PLAN_REQUIRED` | Consume V2-024 published listings |
| 9.5 | V2-069 typed storefront product experience | `PLAN_REQUIRED` | Consume catalog/search/image facts |
| 9.6 | V2-011 live MSG91 OTP transport | `PLAN_REQUIRED` | Supply transport only; V2-026/V2-067 retain auth policy |
| 9.7 | Finish V2-067 receiver disclosure and account deletion integrations | Extend the Wave 2 plan set, do not create a second plan set | Consume order/delivery retention and reveal contracts |
| 9.8 | V2-010 customer Android app | `PLAN_REQUIRED` | Consume generated clients for auth, location, storefront, cart, payment, windows, and orders |
| 9.9 | Finish V2-028 delivery runtime/operations | Extend its Wave 7 plan set | Consume packed orders, payment facts, windows, receiver facts, and rider capability |
| 9.10 | V2-015 rider Android app | `PLAN_REQUIRED` | Consume V2-028 generated client and external Google Maps intent |
| 9.11 | Finish V2-013 operator dashboard | Extend its Wave 7 plan set | Consume import, configuration, order, payment, window, and delivery recovery interfaces |
| 9.12 | V2-040 supermarket invoice | `PLAN_REQUIRED` | Consume completed immutable order/payment/refund facts |

V2-029, V2-033, V2-024, and V2-032 already have substantial implementation
histories. Reconcile and verify their accepted commits; do not recreate them.

### Wave 10 - Final Reviews And Pilot Readiness

Run final reviews only after their complete declared scope and real evidence are
present.

| Order | Execute |
| --- | --- |
| 10.1 | V2-068 Plan 17 |
| 10.2 | V2-071 Plan 13 |
| 10.3 | V2-012 Plan 09 |
| 10.4 | V2-038 Plan 05 |
| 10.5 | V2-016 Plan 17 |
| 10.6 | Final independent reviews from every Plan `00` created in Waves 2, 7, and 9 |
| 10.7 | V2-017 one-supermarket readiness gate |

An implementation agent cannot emit production approval. The independent
reviewer may return only `APPROVE_PRODUCTION_READY` or
`BLOCK_NOT_PRODUCTION_READY`; conditional approval is blocking.

## Plan-Required Tranche Rule

When this router says `PLAN_REQUIRED`, write only the plan tranche needed by
the next consumer:

1. Publish the module's smallest stable interface and fixtures.
2. Add its owned persistence/RLS only when required.
3. Add adapters after the interface is reviewed.
4. Serialize shared route/OpenAPI/runtime work after product files.
5. Add operations and final readiness last.

The interface is the test surface. A consumer imports merged facts and
decisions; it never imports another worktree, reaches into another module's
tables, or copies the other module's rules.

## Deferred Or Forbidden Route

Do not create execution waves for these Phase 1 exclusions:

- V2-012 PhonePe, V2-030 standalone platform admin, V2-034 local agent,
  V2-036 automatic reconciliation, V2-037 live ERP onboarding, V2-045 recurring
  orders, V2-057 physical reconciliation platform, V2-059 substitutions,
  V2-065 writeback, V2-072 live rider tracking, and V2-073 membership.
- V2-048 feature-flag/experiment dependencies for active product work.
- MapmyIndia/Mappls, OSRM, polygons, route optimization, 3PL, Meilisearch,
  Frappe, ERPNext, POSNext, live POS/ERP checkout authority, or offline
  mutations.

## Updating This Router

After every reviewed merge, change only these facts:

1. The checkpoint row's status and exact commit.
2. The current wave and resume point.
3. Any newly discovered hard dependency, with its owning spec and exact unblock
   condition.

Never mark a plan complete from chat, unchecked/checked Markdown alone, or a
worktree path. Require the commit, fresh command evidence, paired review, and
presence on the reconciled trunk.
