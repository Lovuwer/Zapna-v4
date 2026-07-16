spec_id: V2-040
title: Customer Receipts, GST Invoices, And Credit Notes
status: Rich-commerce follow-on contract; tax-document production blocked pending approved legal/tax policy
delivery_status: PLANNED_NON_LAUNCH_FOLLOW_ON
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; GST invoice and credit-note issuance disabled until named approvals and evidence exist
updated_for: single-supermarket rich-commerce follow-on
updated_at: 2026-07-13

# V2-040: Customer Receipts, GST Invoices, And Credit Notes

## Status

V2-040 replaces the legacy IRP/e-invoice platform scope with a one-store
document boundary. A plain payment/order receipt may be implemented as a
customer convenience document. Any document labelled tax invoice, GST invoice,
or credit note remains production-disabled until the supermarket's legal
entity, registrations, numbering, tax treatment, fields, retention, and signing
policy are approved by qualified finance/tax/legal owners.

This spec makes no independent tax or legal conclusion.

## Purpose

Give customers immutable order/payment receipts and, only after approval,
correct invoice and credit-note documents derived from frozen order, promotion,
payment, return, and substitution facts.

## Follow-On Scope

- Customer-readable order/payment receipt with explicit `not_a_tax_invoice`
  classification while tax issuance is disabled.
- Versioned tax-document policy and outlet/legal-entity registration snapshot.
- Immutable invoice and credit-note intents, issuance attempts, document
  artifacts, numbering facts, and customer timeline.
- Line-level paise allocations consumed from frozen V2-003/V2-039 snapshots.
- Credit-note requests from V2-038 refunds and lower-price/removal adjustments.
- Private authenticated document download and operator reconciliation.

## Out Of Scope

- Engineering determination of GST rate, HSN/SAC, place of supply, invoice
  wording, numbering series, signature requirements, IRP/e-invoice/e-way-bill
  applicability, tax filing, accounting ledger, Tally/POS writeback, supplier
  invoices, marketplace settlement, or standalone finance administration.
- Public document URLs, editable issued documents, or customer-provided tax
  identity without an approved collection/validation policy.

## Dependencies And Authority

- V2-003 owns frozen order, line, fee, customer-safe billing, delivery, and
  payment-mode snapshots.
- V2-039 owns frozen promotion/discount allocation.
- V2-038 owns approved return/refund allocation and requests credit-note review.
- V2-059 owns accepted substitution lineage and price-adjustment facts.
- V2-012 owns verified captured/refunded payment facts, not tax documents.
- V2-013 exposes operator reconciliation; V2-011 emits safe availability hints.
- V2-004 owns RLS/idempotency/jobs; V2-026 owns step-up/capabilities/audit;
  V2-050 owns routes/OpenAPI/generated clients.

## Module Design

The `customerdocuments` module presents one interface: read document state,
request a document from frozen facts, apply a policy-allowed operator command,
and render or reconcile accepted work. HTTP handlers, domain-fact consumers,
render workers, and authenticated download handlers are adapters over that
interface. Tax classification, numbering, correction, immutability, and artifact
state are not duplicated in callers.

Postgres and the local artifact-store stand-in are local-substitutable. A real
artifact store or approved renderer is an adapter at an internal seam only when
a production and test implementation both exist. V2-003, V2-038, V2-039,
V2-059, and V2-012 supply typed frozen facts; they cannot call rendering
implementation details. Tests cross the module interface and assert document
state, immutable artifacts, download authorization, retries, and outbox facts.

## Mandatory Approval Gate

Before `tax_documents.issue.enabled` can be on, an accepted versioned policy
artifact must provide all of the following without engineering inference:

- seller legal name/address and applicable registrations per outlet;
- document types and applicability, numbering series and reset/void rules;
- required customer fields and when collection is lawful;
- item/fee/discount/return/substitution tax classification source;
- place-of-supply and tax split rules;
- rounding/allocation method and amendment/credit-note rules;
- signature, PDF contents, retention, deletion, access, and support policy;
- whether IRP/e-invoice/e-way-bill integration applies and its approved owner;
- finance/tax/legal approvers, effective date, rollback/reconciliation owner,
  and approved fixtures.

Missing, expired, or mismatched policy fails closed to `tax_review_required`.

## Core Data Model

| Record | Purpose |
| --- | --- |
| `document_policy_version` | Approved legal/tax policy metadata, effective interval, approvers, and ruleset hash. |
| `seller_registration_snapshot` | Immutable seller/outlet identity and registration fields from the approved policy. |
| `customer_receipt` | Non-tax customer convenience receipt tied to frozen order/payment facts. |
| `tax_document_intent` | Invoice/credit-note request with source facts, policy version, state, and idempotency lineage. |
| `tax_document_line` | Frozen quantity and integer paise gross/discount/tax allocation plus source line revision. |
| `tax_document_artifact` | Immutable private rendered document hash, storage reference, MIME, issue/void facts, and renderer version. |
| `document_status_event` | Append-only issue, failure, correction, void, delivery, and reconciliation timeline. |

All money is integer `*_paise`. Issued document numbers are unique within the
approved series and cannot be reused or edited.

## HTTP Adapter Contract

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/v1/customer/orders/{order_id}/documents` | Customer-safe list of available receipt/invoice/credit-note states. |
| `GET` | `/v1/customer/documents/{document_id}` | Metadata and short-lived authenticated download response for an owned document. |
| `POST` | `/v1/internal/orders/{order_id}/receipt-intents` | Create/replay a convenience receipt from frozen facts. |
| `POST` | `/v1/internal/orders/{order_id}/tax-document-intents` | Request invoice issuance under an accepted policy. |
| `POST` | `/v1/internal/returns/{return_id}/credit-note-intents` | Request credit-note decision/issuance from approved refund allocation. |
| `GET` | `/v1/operator/documents` | Outlet reconciliation and failed/blocked document queue. |
| `POST` | `/v1/operator/documents/{document_id}/actions` | Retry, acknowledge review, or void/correct only as approved policy permits. |

Every mutation requires V2-004 idempotency. Operator tax actions require
specific V2-026 capability, step-up, expected version, reason, and audit.

## Roles And Capabilities

Customers read documents for their own orders. Document workers render only
persisted accepted intents. Finance/tax-authorized operators review outlet
exceptions and perform only policy-allowed retry/void/correction actions under
step-up. Support has case-scoped masked read only. No role can edit an issued
artifact or invent missing tax policy.

## State Machines

Receipt:

```text
requested -> rendered -> available
requested -> render_failed
```

Tax document:

```text
requested -> tax_review_required -> approved_for_issue
approved_for_issue -> issued -> available
approved_for_issue -> issue_failed -> reconciliation_required
issued -> corrected_by_credit_note
```

An issued artifact is immutable. Corrections create linked documents according
to the accepted policy; they never overwrite the original.

## Domain Guards

`documents.receipt.enabled` may be enabled independently after receipt wording
review. `tax_documents.intent.enabled`, `tax_documents.issue.enabled`, and
`tax_documents.credit_note.enabled` default off and require the mandatory
approval artifact. Disabling issuance preserves existing downloads, provider
facts if any, reconciliation, and audit. These are domain-local controls, not
V2-048 dependencies.

## Privacy, Security, And Failure Rules

- Document access is authenticated, owner/outlet scoped, short-lived, and
  access-logged; storage references are never returned directly.
- Logs/analytics exclude full address, phone, email, GST identity, document
  body, signed URL, payment credentials, and raw provider payloads.
- Renderer retries use the same intent and deterministic source hash.
- A source hash or policy mismatch blocks issuance rather than regenerating
  from current catalog or tax configuration.
- Notification payloads contain only document id/type/state and route hint.

## Thought Experiments

| Scenario | Required answer |
| --- | --- |
| Tax policy has not been approved. | Plain receipt may say `not_a_tax_invoice`; GST invoice/credit-note issuance remains disabled. |
| Product tax metadata changes after delivery. | Frozen order/document source and approved policy version win; current catalog cannot rewrite history. |
| Partial refund is approved. | Credit-note intent uses V2-038's frozen line allocation and cannot exceed the original document allocation. |
| Render retry occurs after a timeout. | Same intent/source hash is replayed; no duplicate document number is allocated. |
| Customer forwards a stale download link. | Expired bearer access fails; authenticated metadata can request a new short-lived response. |

## Verification Evidence Required

- Exact gate test proving tax issuance cannot enable without every approved
  policy field and matching environment/outlet.
- Paise and line-allocation tests for discount, fee, substitution, partial
  return, prior credit note, rounding, and no-over-credit invariant.
- Number concurrency/idempotency tests and immutable artifact/hash tests.
- RLS/capability/step-up/privacy/download-expiry/generated-client tests.
- Renderer failure/retry, rollback, reconciliation, and retention evidence.

## Foundation Usage Evidence

- Owning product/spec slice: V2-040 receipt and approved tax-document boundary.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050 usage guide; V2-003, V2-012, V2-038, V2-039, V2-059 and legacy V2-040.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Forbidden or deferred specs considered: V2-048, PhonePe, POS/Tally, accounting platform, unsupported IRP/e-invoice assumptions.
- Existing files/routes/gates extended: V2-003 order snapshot, V2-038 credit-note request, V2-013 reconciliation, V2-011 feed.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable.

## Definition Of Done

- One `customerdocuments` module interface is the caller and test surface; HTTP, worker, and storage adapters contain no tax/document decisions.
- Convenience receipts and tax documents are visibly distinct.
- Every artifact is reproducible from frozen source facts, policy version, and
  renderer hash; issued documents are immutable.
- GST invoice and credit-note production remains fail-closed until the complete
  qualified approval artifact and independent readiness evidence are accepted.
