# V2-037: Connect Existing Stock Source For One-Store Setup

## Status

| Field | Value |
|---|---|
| Spec id | V2-037 |
| Reset status | Rewritten for the single-supermarket Phase 1 reset |
| Phase 1 disposition | Active only as the existing-stock-source step inside one-store setup |
| Delivery status | `MERGED_INTO_V2_017`; no standalone worktree under `docs/specs/00-phase1-workflow-map.md#worktree-execution-contract` |
| Production readiness | Not self-approved; requires independent review before merge/use |
| Relationship to V2-017 | Conceptually merged with V2-017 setup/onboarding readiness |

## Purpose

V2-037 describes how the first supermarket connects its existing stock data to
Zapna during setup. In Phase 1, "connect existing ERP" means selecting the
store's actual CSV/XLSX stock-sheet source, uploading it, mapping it, reviewing
it, approving it, and publishing accepted rows into Zapna canonical catalog and
stock.

This spec does not create a generic BYO ERP platform. The store may continue
using its old POS or accounting system in-store, but Zapna published data owns
the online customer ordering path after approval.

## Phase 1 Disposition

Phase 1 keeps only this one-store flow:

1. The owner/operator chooses the stock-sheet source used for the pilot.
2. The operator uploads the actual CSV/XLSX file through the approved upload
   flow.
3. The backend records upload metadata, checksum, parser version, scan status,
   row count, and source column names.
4. Parser/staging creates safe rows with row numbers, raw values, parse errors,
   and source evidence references.
5. Deterministic rules and Gemini-assisted mapping propose field mappings,
   names, categories, pack sizes, and suspicious-row flags.
6. Operator review accepts, edits, or rejects suggestions.
7. Approved rows publish to Zapna canonical product, category, listing, price,
   and stock records.
8. Ordering readiness continues through V2-017: customer storefront, payment or
   manual payment mode, picker flow, rider flow, and operator order board.

There is no Phase 1 dry-run gate that blocks ordering on POS reconciliation.
There is no live ERP/POS connection, credential capture, local-agent handoff,
ERP writeback, voucher push, or generic adapter marketplace.

## Future Scope

Phase 2 may add one old POS adapter lane for source snapshots and order mirror
writeback if an accepted future spec explicitly reopens it. Future work may
reuse the same source evidence ideas: source id, snapshot id, dialect id,
checksum, mapping profile, source-generated timestamp, and safe reconciliation
status.

Any future connector work must remain store-specific and explicitly approved.
It cannot silently become checkout authority, mutate Zapna canonical state, or
block Phase 1 ordering.

## Out Of Scope

- Generic BYO ERP onboarding.
- Direct ERP HTTP/API, OAuth, API-key capture, webhook setup, or credential
  storage.
- Local-agent installer, route, worker, queue, mock target, or scaffold.
- POS writeback, Tally sales voucher creation, ledger mutation, stock journal
  push, tax document push, or generated mutation files.
- Live ERP/POS lookup for cart, checkout, payment, picker, rider, delivery, or
  support decisions.
- ERPNext, Frappe, POSNext, Odoo, connector marketplace, vendor app store, or
  third-party connector install flows.
- AI direct writes to mapping profiles or canonical catalog/stock.
- Making missing POS/Tally stock a blocker for storefront launch when approved
  Zapna stock is available.

## Dependencies And Foundation

V2-037 consumes:

- V2-017 for the setup checklist and readiness summary.
- V2-029-style upload safety for stock sheet upload, file metadata, checksums,
  scan status, and evidence references.
- Parser/staging specs for CSV/XLSX row preservation and parse errors.
- V2-035-style mapping boundaries: Gemini suggests, operator/backend approves.
- Catalog/import/publish specs for canonical product, listing, price, and stock
  apply.
- V2-004, V2-026, and V2-050 foundations for tenancy, auth, idempotency, route
  contracts, and generated clients.
- Domain-owned upload/import/publish pause controls.

V2-034, V2-036, V2-057, and V2-065 are not dependencies for the Phase 1 launch
path. They are future/reference or later operational lanes.

## Thought Experiments

### Store source is just an Excel sheet

The operator uploads the sheet. That is enough for Phase 1 when staging,
mapping, review, and approved publish succeed. The absence of a live ERP
connector does not block ordering.

### Sheet has odd columns

Columns named `Rate`, `Bal`, and `ItemDesc` are preserved in staging. Mapping
suggestions may infer selling price, stock balance, and display name, but the
operator must approve before publish.

### Source-specific POS template is requested

The UI may record interest or route the operator to generic upload. It must not
show unsupported connector install, credential, OAuth, local-agent, or
marketplace flows as Phase 1 actions.

### Gemini proposes wrong stock

The suggestion is rejected or edited. It does not publish, alter checkout stock,
or create an orderability decision on its own.

### Operator rejects many rows

Only accepted rows publish. Rejected rows stay as evidence for review and do not
appear on the storefront.

### Pending import while customers shop

Customers continue seeing the last published Zapna catalog and stock. Pending
source rows do not affect cart validation or checkout.

### Old POS stock differs after publish

The difference may be handled manually or later by V2-036 report-only
reconciliation. It is not a Phase 1 launch blocker and does not auto-mutate
Zapna records.

### POS writeback is requested

The answer is Phase 2/later. Zapna can accept, pay, pick, and deliver an order
without writing it back to the old POS during Phase 1.

### Feature flag disables import

New uploads and publish actions stop. Existing storefront, order board, orders,
picker tasks, rider tasks, and audit visibility remain available to authorized
users.

## Verification Evidence

Before this spec is treated as ready for implementation planning, collect:

- Source selection evidence showing the pilot source is upload-backed CSV/XLSX.
- Upload evidence with checksum, scan-clean state, parser version, file name,
  row count, and parse error count.
- Staging evidence with row numbers, source columns, raw values, and source
  checksum references.
- Mapping evidence with deterministic suggestions, Gemini suggestions where
  enabled, operator edits, approvals, and rejects.
- Publish evidence showing accepted rows create or update only Zapna canonical
  records through the approved import/publish workflow.
- Storefront evidence proving customers read published Zapna data, not pending
  source rows.
- Deferral evidence proving no ERP credential, live POS lookup, local agent,
  connector marketplace, or writeback lane is required for Phase 1.

## Definition Of Done

V2-037 is done for the reset when it is a small existing-stock-source step in
the one-store setup flow, makes CSV/XLSX upload the active Phase 1 transport,
requires mapping review and approved publish, preserves future POS adapter ideas
only as later scope, and removes broad BYO ERP onboarding from the Phase 1
critical path.
