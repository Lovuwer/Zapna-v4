# V2-034: Future Local-Agent Transport Reference

## Status

| Field | Value |
|---|---|
| Spec id | V2-034 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Future reference only; not a Phase 1 blocker |
| Delivery status | `DEFERRED`; do not dispatch under `docs/specs/00-phase1-workflow-map.md#worktree-execution-contract` |
| Current implementation authority | None |
| Production readiness | Not self-approved; requires independent review if reopened |

## Purpose

V2-034 is a reserved reference for a possible future merchant-local transport
when a store's old POS can only be read from the local network. It exists to
preserve safety constraints, not to authorize implementation now.

Phase 1 uses stock-sheet upload, mapping review, approved publish, customer
ordering, picker packing, rider delivery, and operator recovery. It must not
wait for a local agent.

## Phase 1 Disposition

No V2-034 route, worker, installer, queue, mock local target, runtime control,
event, capability, migration, dashboard, support workflow, or pairing UX is
authorized for Phase 1.

Manual CSV/XLSX upload remains the Phase 1 transport. Any code or docs that make
local-agent setup required for upload, mapping, publish, checkout, payment,
picker, rider, or operator order board contradict the reset.

## Future Scope

A later accepted spec may reopen V2-034 only as a transport layer for approved,
read-only, store-local source snapshots. Future scope may include:

- Outbound-only agent polling from the store machine.
- Tenant/outlet-bound pairing and revocation.
- Signed work units and signed allowlists.
- Local-only target checks.
- Scrubbed response envelopes.
- Support-safe health/status projection.
- Update, rollback, audit, and incident controls.

Future V2-034 still must not become checkout authority. It may transport source
evidence for a later report/import lane, but approved Zapna publish and order
state remain canonical for online commerce.

## Out Of Scope

- Any Phase 1 implementation.
- Public ERP/POS endpoint, inbound tunnel, port forward, reverse tunnel, or
  cloud-to-store socket.
- Direct ERP HTTP/API, OAuth, API-key capture, vendor webhook receiver, or
  connector marketplace.
- ERPNext, Frappe, POSNext, Odoo, vendor app store, or third-party connector
  install path.
- Arbitrary shell commands, scripts, database connections, plugin execution, or
  generic adapter runtime.
- ERP/POS writeback, voucher push, stock mutation, ledger mutation, tax document
  push, or Tally writeback.
- Live POS lookup during browse, cart, checkout, payment, fulfillment, delivery,
  or support mutations.
- Mock local-target scaffold or disabled implementation that looks launch-ready.

## Dependencies And Foundation

If reopened later, V2-034 depends on:

- V2-001 for packaging, release, SBOM, and rollback evidence.
- V2-004 for tenant context, API envelope, RLS, idempotency, and stable errors.
- V2-026 for protected pairing, revocation, support, and admin actions.
- V2-050 for versioned routes and generated-client compatibility.
- Future transport-owned pause controls that do not hide evidence.
- Audit/retention/redaction decisions before any support diagnostic export.
- A future accepted source snapshot or adapter certification spec that defines
  the exact read-only operation vocabulary.

V2-036 and V2-037 must continue to work through manual upload/export without
V2-034. V2-065 writeback, if ever reopened, is a separate lane and cannot be
authorized by this transport reference.

## Thought Experiments

### Store asks for a local agent during Phase 1

The answer is not now. The operator uses manual CSV/XLSX upload. Phase 1 launch
continues without pairing, installer, polling, or local-target tests.

### Developer adds disabled agent routes

That contradicts this reset. V2-034 authorizes no current route, worker, queue,
flag, capability, installer, mock local target, or event.

### Future local agent reads POS stock

The read becomes source evidence only. It can feed a later report or import
review lane, but it cannot become live checkout stock or mutate Zapna stock.

### Agent response contains customer or voucher data

Future implementation must reject or scrub unsupported fields before egress,
logs, events, reports, support exports, or metrics. Phase 1 has no agent path,
so no such data should be collected.

### Cloud cannot reach the agent

In a future phase, that would pause source snapshot refresh. It must not block
existing Zapna orders, published storefront data, picker tasks, rider tasks, or
operator recovery views.

### POS writeback is requested through the transport

V2-034 cannot authorize it. Writeback requires a separate future accepted spec
with its own scope, gates, and failure behavior.

## Verification Evidence

For the current reset, evidence is negative:

- No current V2-034 routes, workers, queues, installers, mock targets, feature
  flags, capabilities, migrations, events, or dashboards are required.
- Manual upload/export setup works without local-agent references.
- Phase 1 specs do not require local-agent health, pairing, install, polling, or
  production-gate records.
- Forbidden-path review finds no public ERP endpoint, direct cloud-to-store
  path, live checkout authority, writeback path, or mock implementation.

If reopened later, verification must include installer/signing evidence,
tenant-bound pairing, outbound-only polling, allowlist enforcement, redaction,
audit, support-safe diagnostics, update/rollback drills, and explicit proof that
the agent is transport-only.

## Definition Of Done

V2-034 is done for the reset when it is a future local-agent transport reference
only, no Phase 1 implementation is authorized, manual stock-sheet upload remains
the active transport, and no local-agent concept blocks the one-supermarket
Phase 1 launch.
