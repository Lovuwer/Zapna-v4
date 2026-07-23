# V2-067 Explicit Later Integration Plan

> **Status:** Deferred integration map. None of these tasks may execute as part
> of Plans 01-06. Every lane requires a fresh accepted implementation plan,
> current source inspection, exact migration reservations when applicable,
> and independent review under the model-orchestration guide.

**Goal:** Reserve ownership and ordering for the surfaces intentionally absent
from the bounded customer/address core so later work extends the accepted
module rather than reading its tables or creating parallel authorities.

## Shared Entry Conditions

Every lane requires V2-067 Plan 06 `APPROVE_BOUNDED_CORE`, merged core commits,
and the lane-specific router checkpoint below. Core approval alone never
authorizes an adapter. Consumers use the V2-067 `Module` facts; no consumer
receives direct table access or raw receiver fields. Migrations and shared
generated/runtime paths require a new collision scan and the router's
serialized owner.

## Lane C: HTTP, OpenAPI, And Generated Clients

**Owners:** V2-067 endpoint semantics with V2-050 release/generated-client
authority and the accepted V2-004 API/runtime foundation.

**Router checkpoint:** no earlier than Wave 9.7. Wave 5's serialized V2-068
Plans 11-12, V2-071 Plans 09-10, and V2-068 Plans 13-14 must be merged and
verified first; the V2-050 owner must then hand V2-067 a collision-free shared
contract slot.

Required skills for the future implementation plan: `writing-plans`,
`using-git-worktrees`, Ponytail full, `codebase-design`, `golang-security`,
`golang-testing`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`,
`zapna-cloud-worker`, and `verification-before-completion`.

**Additional prerequisites:** accepted endpoint/resource shapes; current
V2-050 generation commands; no concurrent edits to shared schemas or generated
trees.

**Reserved surfaces, edited serially in one integration change:**

- customer-context HTTP adapter under the established
  `services/core/internal/api`/`internal/httpserver` convention found at that
  future base;
- the canonical OpenAPI source owned by V2-050;
- only generator-produced clients in the established generated directories;
- adapter tests proving V2-026 auth-context binding, stable problem mapping,
  idempotency header handling, and non-echoing responses.

Expose profile, confirmed-address, selection, and opaque receiver-snapshot
create facts only. Do not expose receiver lookup/reveal, raw tables, OTP,
serviceability, cart/quote/order behavior, or deletion. Run the then-current
OpenAPI/generated drift gates on `zapna-cloud-worker`; never hand-edit generated
output.

## Lane B: Central Runtime Wiring

**Owner:** V2-068's Wave 8 core-runtime convergence with the accepted
V2-004/V2-050 runtime foundation.

**Router checkpoint:** start only after V2-068 Plans 15-16 in Wave 8.1 are
merged and verified, or within a replacement coordinator-approved V2-068-owned
runtime integration plan. It never precedes V2-068 consumption or claims an
independent runtime slot.

Required skills for the future implementation plan: `writing-plans`,
`using-git-worktrees`, Ponytail full, `codebase-design`, `golang-security`,
`golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
`zapna-cloud-worker`, and `verification-before-completion`.

Wire one customer-context module instance using existing database,
idempotency, audit, clock, telemetry, and V2-026 auth adapters. Do not add a
second database pool, normalizer, session client, audit writer, or
idempotency repository. Add startup failure tests and route registration tests
in the established central-runtime paths. Deployment rollback disables the
new adapter while preserving additive tables and records.

## Lane A: V2-068 Cart, Quote, And Order Consumption

**Owner:** V2-068.

**Router checkpoint:** Wave 3, beginning with V2-068 Plan 05 after every Wave 2
input is merged. This is the first downstream consumption of V2-067; no
V2-067 HTTP, generated, or central-runtime work precedes it.

Required skills for the V2-068-owned integration plan: its accepted plan
skills plus Ponytail full, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, `zapna-with-tenant`,
`zapna-idempotency-pattern`, and `verification-before-completion`.

**Additional prerequisites:** accepted V2-068 cart/quote/order schema and
V2-014 serviceability interface.

V2-068 consumes a selected immutable address-version fact and selection
version through the module, rejects stale/missing selection with V2-068-owned
problems, and snapshots only the minimum approved order-delivery facts.
V2-068 does not query V2-067 tables, reinterpret Google/provider data, mutate
profiles/addresses, or own receiver identity. Its idempotency hash includes
the consumed opaque versions. Selection drift before quote/order commit
returns a deterministic conflict rather than silently changing destination.

## Lane D: Assigned-Rider Receiver Reveal And Cache Purge

Required skills for the future implementation plan: `writing-plans`,
`using-git-worktrees`, Ponytail full, `codebase-design`, `domain-modeling`,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-with-tenant`, `zapna-pii-scrubber-india`,
`zapna-cloud-worker`, and `verification-before-completion`.

**Router checkpoint:** design against V2-028's reviewed Wave 7.3 facts, but do
not execute V2-067 reveal integration before Wave 9.7.

**Owners:** the accepted order/assignment/delivery spec (including V2-028
facts) plus V2-067 privacy contract.

**Prerequisites:** authoritative order-to-snapshot reference, assigned-rider
identity, pickup-complete timestamp, terminal delivered/failed/cancelled
timestamps, protected-read audit, and an explicit cache owner.

Add a narrow authorized reveal adapter; do not broaden customer-table RLS.
It may return raw receiver name/phone/address only when all conditions hold:

1. the caller is the exact currently assigned rider for the order;
2. pickup is complete;
3. no terminal delivered, failed, or cancelled state has occurred; and
4. the snapshot is the immutable one attached to that order.

Every successful and denied reveal writes a PII-free protected-read audit.
Cache keys and values never enter logs/metrics/traces. Terminal transition
purges the reveal cache and prevents refill. Tests cover reassignment, clock
boundaries, terminal races, cache failure, audit failure, enumeration, and
same-tenant wrong rider. No reveal endpoint is added before these facts exist.

## Lane E: Account Deletion And Retention Minimization

Required skills for the future implementation plan: `writing-plans`,
`using-git-worktrees`, Ponytail full, `codebase-design`, `domain-modeling`,
`golang-database`, `golang-security`, `golang-testing`,
`zapna-with-tenant`, `zapna-pii-scrubber-india`,
`zapna-cloud-worker`, and `verification-before-completion`.

**Router checkpoint:** Wave 9.7, after completed V2-068 order/delivery
retention decisions and the deletion owner are merged and verified.

**Owners:** an accepted account-deletion spec, V2-026 protected action/session
revocation, and the completed V2-068/order-delivery retention policy.

**Prerequisites:** exact legal/business retention matrix for completed,
in-flight, cancelled, failed, refunded, and disputed orders; step-up
authentication; session revocation; order-owned reference inventory; rollback
and audit policy.

The deletion workflow first blocks or schedules around retained/in-flight
orders, revokes sessions through V2-026, then minimizes V2-067 profile,
address-version, and receiver direct identifiers transactionally according to
the accepted matrix. Preserve only opaque IDs/versions/timestamps explicitly
required by retention. Do not reuse ordinary edit grants; add a dedicated,
reviewed service capability and migration if needed. Prove retries,
partial-failure recovery, audit behavior, and zero raw PII in deletion
evidence. Plans 01-06 provide schema compatibility only and claim no deletion.

## Lane F: Customer UI And Place Provider Composition

Required skills for the future implementation plans: `writing-plans`,
`using-git-worktrees`, Ponytail full, `codebase-design`, `domain-modeling`,
`golang-security`, `golang-testing`, `zapna-pii-scrubber-india`,
`zapna-cloud-worker`, and `verification-before-completion`.

**Router checkpoints:** V2-070 provider/address composition is Wave 7.2. The
V2-010 customer UI is Wave 9.8 and starts only after Lane C generated contracts
are merged.

**Owners:** V2-010 customer Android UI; V2-014 serviceability; V2-070 Google
place-search/provider normalization.

The UI may collect/edit candidate English address fields and alternate
receiver input, but it submits through the future HTTP adapter and never stores
or logs receiver/address PII in analytics, crash metadata, screenshots, test
fixtures, or notification payloads. Google/provider responses are normalized
by V2-014/V2-070 before V2-067 receives confirmed structured facts; V2-067
never calls Google or decides serviceability.

## Collision And Merge Order

1. Merge Plans 01-06 as Wave 2.3 bounded core.
2. Let V2-068 consume the module in Lane A during Wave 3; V2-067 adds no
   route/runtime priority.
3. Complete the router's V2-068/V2-071 shared contracts in Wave 5.
4. Execute V2-070 provider/address composition in Wave 7.2 and publish V2-028
   assignment/delivery inputs in Wave 7.3.
5. Complete V2-068-owned core runtime convergence in Wave 8.1, then execute
   Lane B only in its coordinator-approved slot.
6. Execute Lanes C, D, and E in Wave 9.7 after their exact prerequisites and
   serialized V2-050/shared-file handoff.
7. Execute the V2-010 UI portion of Lane F in Wave 9.8 against merged generated
   contracts.

Planning may overlap only for lanes whose source contracts are already stable.
Shared OpenAPI, generated, runtime, and migration files remain serialized. No
lane consumes an unmerged worktree, reuses migration `202607200068`, or edits
another spec's authority without an explicit integration plan.
