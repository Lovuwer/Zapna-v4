# V2-065: Later Old POS Or Tally Writeback Lane

## Status

| Field | Value |
|---|---|
| Spec id | V2-065 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Deferred; not a Phase 1 blocker |
| Delivery status | `DEFERRED`; do not dispatch under `docs/specs/00-phase1-workflow-map.md#worktree-execution-contract` |
| Later disposition | Phase 2/later writeback lane only if explicitly reopened |
| Current implementation authority | None |
| Production readiness | Not self-approved; requires independent review if reopened |

## Purpose

V2-065 preserves a possible future lane for mirroring accepted Zapna orders back
to the supermarket's old POS. If the actual POS is Tally, a later reopened spec
may define a narrow Tally writeback adapter. If the actual POS is not Tally,
future work should describe the store's real POS instead of forcing a Tally
shape.

Phase 1 does not need writeback. Zapna can publish catalog and stock, accept a
customer order, handle manual/Razorpay payment, pick, pack, deliver, and show the
operator order board without writing to the old POS.

## Phase 1 Disposition

V2-065 is not in the Phase 1 critical path.

No TallyConnector fork, local agent, pairing route, poll route, result route,
sales voucher command, writeback event, writeback metric, writeback capability,
installer, dashboard, runbook, or production gate is required or authorized for
Phase 1.

Phase 1 order state remains Zapna-owned. If the store needs the order entered in
the old POS, staff may do that manually outside Zapna until a later accepted
writeback lane exists.

## Future Scope

A later accepted Phase 2 spec may define:

- The exact old POS product and version used by the pilot store.
- The trigger for order mirror: after operator acceptance, after payment, or
  after delivery.
- An idempotent `OldPosOrderWriteCommandV1` with Zapna order id, outlet id,
  deterministic command id, frozen line items, quantities, prices, payment mode
  summary, and safe order reference.
- An `OldPosOrderWriteResultV1` with command id, state, POS receipt/voucher
  reference, safe error code, timestamps, and retry count.
- Result states such as pending, sent, succeeded, retryable failed, terminal
  failed, unknown, and manual reconciliation required.
- Manual reconciliation tasks for ambiguous, rejected, or duplicate results.

Future writeback must be a mirror of a Zapna order. It cannot become checkout,
payment, stock, refund, fulfillment, or order authority.

## Out Of Scope

- Phase 1 launch gating.
- Generic BYO ERP writeback.
- Public Tally/POS endpoint, direct cloud-to-store access, connector
  marketplace, vendor app store, or ERPNext/Frappe/POSNext/Odoo runtime.
- Live POS lookup during browse, cart, checkout, payment, picker, rider,
  serviceability, or support decisions.
- POS-driven payment, refund, invoice, delivery, or stock authority.
- Automatic mutation of Zapna orders to satisfy POS failures.
- Arbitrary XML/import/execute operations, stock journals, ledger mutation, tax
  document push, TDL deployment, or generated mutation files unless a future
  accepted writeback spec explicitly narrows and approves them.
- Requiring V2-034 local-agent transport for Phase 1.

## Dependencies And Foundation

If reopened later, V2-065 depends on:

- Completed Phase 1 order, payment/manual payment, picker, rider, and operator
  order board behavior.
- V2-004 tenancy, idempotency, API, RLS, audit, and worker rules.
- V2-026 capabilities and protected actions for pairing, pause, retry, support,
  and manual reconciliation.
- V2-050 stable API contracts and generated clients where operator surfaces are
  involved.
- Writeback-owned pause controls that stop new commands while preserving result
  ingestion and support visibility if this deferred lane is reopened.
- V2-034 only if a future accepted plan chooses a merchant-local transport.
- V2-036 only as optional report/manual reconciliation context, not as mutation
  authority.

## Thought Experiments

### Store asks for POS writeback before launch

Phase 1 proceeds without it. Staff may manually enter orders into the POS. The
absence of writeback cannot block stock upload, storefront, checkout, picker,
rider, or operator order board.

### Zapna order succeeds and POS writeback fails later

The Zapna order remains canonical. The writeback job enters failed, unknown, or
manual reconciliation state. It does not unpay, uncommit, cancel, or mutate the
Zapna order.

### Duplicate write command is retried

Future writeback must use a deterministic command id so retries return the same
result or safely detect duplicate/unknown status. Duplicate prevention is a
writeback requirement, not a Phase 1 launch requirement.

### POS accepts writeback but response times out

Future writeback records unknown state and routes to retry/manual
reconciliation. It must not create a second sale without idempotency proof.

### POS rejects an item code

Future writeback marks the command failed or manual reconciliation required.
Staff handle the POS-side correction. Zapna online order history remains intact.

### Feature flag pauses writeback

Future pause stops new write commands while keeping result ingestion, order
status, support visibility, and manual reconciliation readable.

### Actual store POS is not Tally

The reopened spec must target the real POS or stay generic as old POS writeback.
It must not force Tally-specific routes, names, or assumptions into Phase 1.

## Verification Evidence

For the current reset, evidence is negative:

- No Phase 1 spec depends on TallyConnector, Tally writeback, POS voucher push,
  local agent pairing, or writeback runbooks.
- Order, payment/manual payment, picker, rider, and operator order board specs
  remain usable without POS writeback.
- Forbidden-path review finds no active Tally write command, public POS endpoint,
  local-agent implementation, generic BYO ERP writeback, or live POS checkout
  authority.

If reopened later, collect:

- POS product/version/dialect evidence.
- Tenant consent and support runbook evidence.
- Idempotent command/result fixtures.
- Duplicate, timeout-after-success, POS unavailable, ambiguous result, terminal
  failure, and manual reconciliation evidence.
- Redaction evidence proving raw POS payloads, customer PII, payment data,
  local paths, hostnames, IPs, secrets, and voucher bodies are not leaked.
- Emergency pause and rollback drill evidence.

## Definition Of Done

V2-065 is done for the reset when it clearly defers old POS/Tally writeback to
Phase 2/later, removes current implementation authority, keeps Zapna as the
Phase 1 order and online commerce authority, and prevents writeback from
blocking the one-supermarket Phase 1 launch.
