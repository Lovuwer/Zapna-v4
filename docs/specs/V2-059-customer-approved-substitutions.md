spec_id: V2-059
title: Customer-Approved Equal-Or-Lower Substitutions
status: Rich-commerce follow-on contract
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; production substitutions require picker/customer/operator and financial recovery evidence
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-059: Customer-Approved Equal-Or-Lower Substitutions

## Status

V2-059 replaces the legacy policy/cold-chain platform with a narrow one-store
substitution flow. Only an online, explicit customer decision for a
server-proposed equal-or-lower payable replacement is allowed. Silence, picker
choice, operator choice, saved preference, or notification delivery is never
consent.

## Purpose

When a picker cannot find an ordered item, propose safe in-stock alternatives,
obtain an auditable customer accept/reject decision, and ask V2-003 to apply the
accepted line replacement without letting picker/customer clients mutate order,
price, stock, refund, or tax state.

## Follow-On Scope

- Per-order-line substitution preference snapshot: `contact_me` or
  `remove_if_unavailable`; neither authorizes a replacement.
- Server-ranked candidates from current published related products/variants.
- Picker selects only from the returned allowlist and submits a proposal.
- Customer-safe proposal detail with original/candidate facts, quantity,
  payable delta, expiry, and accept/reject actions.
- Explicit online acceptance with fresh price, stock, restriction, order, and
  proposal-version checks.
- Equal or lower total customer payable only; lower outcomes create frozen
  adjustment/refund/credit-note facts through owning specs.
- Operator recovery for expiry, rejection, candidate race, or downstream failure.

## Out Of Scope

- Auto-substitution, picker-decides substitution, operator consent on behalf of
  customer, payable increase, extra charge, restricted/regulated product
  substitution, cold-chain/temperature-sensitive substitution, manual SKU entry,
  AI authority, offline accept/reject queue, inventory adjustment, POS
  writeback, or a general preference/policy platform.

## Dependencies And Authority

- V2-003 coordinates the order/line revision and legal replacement/removal
  command; V2-068 owns the original and candidate stock commitments and their
  atomic transfer.
- V2-024 owns current published listing, price/MRP, stock, and orderability;
  V2-069 owns variant/related-product presentation and relationships but cannot
  bypass V2-024 checkout authority.
- V2-039 evaluates current/frozen promotion effects and returns the authoritative
  payable delta; V2-059 never calculates price locally.
- V2-016 consumes picker candidates/proposal actions; V2-010 consumes customer
  decisions; V2-013 consumes operator recovery.
- V2-012 executes an accepted original-method downward-adjustment refund;
  V2-040 owns any required credit-note consequence. V2-038 consumes frozen
  substitution allocations only if a later post-delivery return is requested.
  V2-011 owns safe hints.
- V2-004 owns RLS/idempotency/jobs; V2-026 owns capabilities; V2-050 owns API
  lifecycle/generated clients.

## Module Design

The `substitutions` module presents one interface: find an authorized candidate
set, open a proposal, apply the owning customer's decision, apply one constrained
recovery command, and read proposal state. Picker/customer/operator HTTP
handlers and pending-feed consumers are adapters. Candidate eligibility uses
current V2-024 list-price facts inside the module; V2-039 remains authority for
promotion allocation and the payable delta. Consent, expiry, and transition
rules remain inside the module.

Postgres is local-substitutable. Acceptance returns a typed decision plan to the
V2-003 coordinator. Inside the owning transaction and global lock order, V2-003
invokes V2-039 in-process to freeze the promotion/payable-delta result before it
invokes the V2-068 commitment transfer; no HTTP adapter participates while locks
are held. V2-012 receives a durable post-commit adjustment fact through an
outbox adapter. Tests cross the module interface and assert proposals, legal
actions, atomic outcomes, durable adjustment facts, and recovery states without
testing helper packages directly.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `order_line_substitution_snapshot` | Frozen preference, original line revision, restriction/temperature classification, and policy version. |
| `substitution_candidate_set` | Server-generated allowlist, source versions, quote references, expiry, and hash. |
| `substitution_proposal` | One active proposal per order line with selected candidate, quantities, payable delta, expiry, state, and version. |
| `substitution_decision` | Customer accept/reject, proposal version/hash, session actor, decided time, and idempotency lineage. |
| `substitution_commit_fact` | V2-003 accepted/rejected replacement/removal fact and resulting order/line version. |
| `substitution_financial_adjustment_intent` | Unique order-line-revision outbox fact with frozen downward amount, promotion/tax allocation, V2-012 refund purpose, and V2-040 credit-note requirement. |
| `substitution_status_event` | Append-only proposal, notification, decision, commit, adjustment, and recovery timeline. |

All money/delta fields are integer `*_paise`; quantities use fixed-scale strings
with the order line's UOM. Candidate display snapshots are not stock authority.

## Eligibility And Consent Invariants

- Original line is unavailable and still eligible for picker action.
- Candidate is published, orderable, in stock for quantity, same outlet,
  unrestricted, ambient/non-temperature-sensitive, and allowed by configured
  relationship/category rules.
- Authoritative candidate payable after promotion allocation is less than or
  equal to the original unresolved line allocation. A higher or unknown delta
  is not proposal-eligible.
- There is at most one active proposal per order line.
- Proposal expires by server time and acceptance requires exact current
  proposal/order/candidate/price/stock versions.
- Only the authenticated customer owning the order can accept or reject.
- Notification delivery, deep-link open, timeout, silence, global preference,
  picker, support, and operator actions cannot create acceptance.
- V2-003 coordinates one database transaction that follows the V2-068 global
  lock order, locks original and candidate stock accounts in ascending
  `listing_id`, acquires the full candidate commitment before releasing the
  original, revises the order line, refreshes V2-024 stock projections, freezes
  promotion/tax allocation, and persists the unique downward-adjustment outbox
  fact. Any failure rolls back every change; V2-059 never partially mutates
  order, commitment, stock, refund, or document state.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/picker/orders/{order_id}/lines/{line_id}/substitution-candidates` | Current server-authorized candidate set. |
| `POST` | `/v1/picker/orders/{order_id}/lines/{line_id}/substitution-proposals` | Propose one candidate from the returned set. |
| `GET` | `/v1/customer/orders/{order_id}/substitution-proposals/{proposal_id}` | Refetch current customer-safe proposal and actions. |
| `POST` | `/v1/customer/orders/{order_id}/substitution-proposals/{proposal_id}/accept` | Explicit online acceptance and atomic V2-003/V2-068 transfer request. |
| `POST` | `/v1/customer/orders/{order_id}/substitution-proposals/{proposal_id}/reject` | Explicit rejection and removal/recovery request. |
| `GET` | `/v1/operator/substitution-proposals` | Outlet recovery queue for pending/failed/expired cases. |
| `POST` | `/v1/operator/substitution-proposals/{proposal_id}/actions` | Retry safe downstream handoff or choose removal/cancel recovery; never accept for customer. |

Every mutation requires V2-004 idempotency, expected order/proposal version,
server-derived actor/scope, and request fingerprint replay. Customer decisions
cannot be queued offline; stale/deep-link entry must refetch first.

## Roles And Capabilities

The assigned picker views candidates and proposes one allowlisted candidate.
The owning customer alone accepts or rejects. Operators can retry safe handoffs
or choose server-offered removal/cancellation recovery, never accept on behalf
of the customer. Support has case-scoped masked read and no consent mutation.
Service identities apply constrained V2-003/financial facts only.

## State Machines

```text
candidate_set_ready -> pending_customer
pending_customer -> accepted -> commit_pending -> committed
pending_customer -> rejected -> removal_pending -> removed
pending_customer -> expired -> removal_pending|operator_review
commit_pending|removal_pending -> operator_review|failed
```

Packing and handoff remain blocked while a line is in any non-terminal proposal,
commit, removal, or operator-review state.

## Domain Guards

`substitutions.candidates.enabled`, `substitutions.picker_proposal.enabled`, and
`substitutions.customer_decision.enabled` default off. Disabling new proposals
does not abandon active customer decisions; the backend drains them to explicit
expiry/removal/operator-review outcomes and preserves reads/audit. Domain-local
controls do not depend on V2-048.

## Failure, Privacy, And Notification Rules

- Stock/price/order race returns stale/candidate-unavailable and refetches;
  neither client retries with invented data.
- V2-003 commit timeout reconciles the same command id before any second request.
- A persisted downward-adjustment outbox fact is dispatched idempotently to
  V2-012/V2-040 after the atomic order/commitment transaction; dispatch failure
  leaves a visible recovery item and cannot lose or duplicate the adjustment.
- Pending-feed payload has order/proposal ids, route hint, expiry, and safe state
  only; no item names, address, phone, or price details.
- Candidate/proposal logs exclude customer PII and free-form picker/customer
  notes. Picker cannot enter a candidate manually.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Customer does nothing. | Proposal expires; silence is not consent and removal/operator recovery follows. |
| Candidate price rises before acceptance. | Fresh evaluation fails the proposal; no replacement or charge occurs. |
| Two pickers propose for one line. | One active-proposal constraint wins; loser receives current state. |
| Accept races the expiry job. | One compare-and-swap terminal transition wins; commit occurs at most once. |
| Accepted substitute is cheaper. | The atomic commit freezes one uniquely keyed downward-adjustment intent; V2-012/V2-040 process it idempotently even after a dispatcher crash. |
| Candidate stock disappears during acceptance. | Candidate commitment acquisition fails, so original order line and commitment remain unchanged. |

## Verification Evidence Required

- Candidate eligibility tests for price, stock, outlet, relationship, restricted,
  temperature-sensitive, unknown, stale, and conflicting classifications.
- Consent tests for authenticated owner, explicit accept/reject, silence,
  notification, deep link, offline, expired, picker/operator/support attempts.
- Concurrency/idempotency tests for two pickers, accept-vs-expiry,
  accept-vs-stock/price change, duplicate accept, and commit timeout.
- Integration tests proving V2-003 coordination, V2-068 acquire-before-release
  atomicity/global lock order, candidate race rollback, V2-039 payable delta,
  durable outbox crash/replay, V2-012 downward-refund execution, V2-038
  later-return allocation, V2-040 credit-note handoff, and V2-016 pack/handoff
  block.
- RLS/privacy/generated-client/rollback tests.

## Foundation Usage Evidence

- Owning product/spec slice: V2-059 customer-approved substitutions.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-003, V2-011, V2-013, V2-016, V2-024, V2-068 and legacy V2-059.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, auto/picker-decides, payable increase, cold-chain, restricted items, POS.
- Existing files/routes/gates extended: V2-003 line replacement, V2-016 picker flow, V2-010 customer flow, V2-013 recovery, V2-011 feed.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `substitutions` module interface is the caller and test surface; HTTP and pending-feed adapters contain no eligibility or consent decisions.
- Only a current, customer-owned explicit acceptance can authorize an eligible
  equal-or-lower replacement.
- V2-003 remains order-transition authority and V2-068 remains commitment
  authority; their shared transaction prevents partial replacement or lost
  financial adjustment.
- Every unresolved line blocks packing and has a deterministic expiry/recovery
  path with private, replay-safe evidence.
