spec_id: V2-046
title: Age-Gating, Restricted SKUs, and State-Wise Sale Rules
contract_status: Prevention-only implementation contract; production sale blocked
production_enablement_status: Gated - no restricted SKU sale
source_v2_spec: specs_v2/V2-046-age-gating-restricted-skus-and-state-wise-sale-rules.md
worker_source: blocked_unblock_work/V2-046
generated_at: 2026-06-13

# V2-046 Resolved Spec: Restricted SKU Prevention And Default-Deny Sale Controls

## Status

Implementation status: `ready_for_implementation_prevention_blocking_system`.

Production sale enablement status: `deferred_gated_no_restricted_sku_sale`.

This contract is ready to implement only as a prevention and blocking system. It creates the restricted category registry, default-deny legal-rule model, catalog/search hiding, checkout hard block, picker/rider enforcement hooks, audit, events, metrics, and tests needed to prevent accidental restricted SKU sale.

It does not enable restricted SKU sale. Production sale remains deferred until legal catalogue, operations policy, DPO/privacy approval, store licence policy, support staffing, retention classes, release evidence, and all dependent spec gates are approved.

## Owner

Commerce platform owner owns the technical contract.

Legal/compliance owns category legality, jurisdiction rules, proof requirements, and store licence policy.

Operations owns picker/rider handling, proof review staffing, refusal/RTO/refund/restock/dispose procedures, and training.

The DPO owns proof, prescription, delivery evidence, retention, export, erasure, legal hold, and sensitive access treatment.

## Summary

V2-046 prevents restricted products from behaving like ordinary grocery SKUs. The default behavior is: identify or suspect restricted categories, hide them from customer discovery, block checkout, prevent substitution into restricted categories, deny restricted delivery completion without an approved future snapshot, and record safe audit evidence.

The future sale-enablement model is represented but default-deny. Legal-rule rows can exist as blocked placeholders. Category and tenant/outlet flags can exist as disabled rollout controls. No flag, seed, client state, search projection, or tenant action can authorize sale without an active legal source bundle and approved operations/DPO policy.

## Problem

Without server-authoritative restricted SKU controls, a tenant import, catalog moderation mistake, search projection lag, checkout stale snapshot, picker substitution, or rider delivery action can accidentally sell or deliver a regulated product.

The prior V2-046 hardening correctly blocked production sale, but readiness stayed false because it treated sale enablement and prevention infrastructure as one feature. This resolved spec separates them. The buildable MVP-safe contract is the default-deny guardrail; the legal sale program remains deferred.

## Goals

- Exclude restricted SKU sale from MVP and pilot by default.
- Implement the restricted category registry with canonical category codes and blocked defaults.
- Implement product/listing restricted classification anchors using V2-024 canonical catalog identities.
- Hide restricted products from anonymous/default search, browse, PDP, favourites, and customer-facing recommendations by default.
- Hard block checkout preview and confirm for restricted lines unless a future approved rule snapshot explicitly allows them.
- Prevent unrestricted items from being substituted with restricted items.
- Provide picker and rider enforcement hooks that fail closed if restricted lines appear.
- Model legal source bundles, jurisdiction rules, store licences, proof policies, and rule snapshots as default-deny data.
- Record safe audit, events, metrics, traces, and alerts for hiding and block decisions.
- Keep proof intake, prescription intake, delivery evidence, and production sale enablement gated.

## Non-Goals

- Enabling sale of alcohol, tobacco, nicotine/vape, lottery, Schedule H, Schedule X, sharp blades, age-gated goods, regulated food/colorants, or any other restricted category.
- Making jurisdiction sale claims for any state, union territory, district, local overlay, tenant, outlet, or delivery zone.
- Building live regulator integrations, UIDAI/DigiLocker integrations, pharmacy integrations, lottery integrations, or excise integrations.
- Using OCR, AI, face matching, or biometrics to approve proof.
- Capturing delivery proof images in production.
- Allowing tenant staff to clear restricted classification or downgrade restricted products to `none`.
- Allowing feature flags to bypass legal, privacy, operations, checkout, audit, tenant, proof, licence, or state invariants.

## Users And Personas

| Persona | Needs | Default behavior |
|---|---|---|
| Customer | Avoid unavailable or illegal restricted SKU experiences. | Restricted items are hidden or blocked with safe messages. |
| Store operator | Understand why restricted rows/listings are unavailable. | Safe block summaries only; no legal internals or proof data. |
| Platform catalog moderator | Classify products and review suspected restricted rows. | Can mark restricted; cannot sale-enable without legal gate. |
| Picker | Avoid invalid restricted substitutions and handling mistakes. | Restricted substitution actions are disabled by server policy. |
| Rider | Avoid completing restricted delivery without verified policy. | Restricted delivery completion fails closed by default. |
| Legal/compliance admin | Publish future rule bundles after approval. | Publish workflow is protected and cannot create allow rules without required evidence. |
| DPO/legal/support | Access sensitive proof only when later approved. | Proof/document access routes are disabled or case-bound. |
| Background worker | Keep search, audits, expiry, and block decisions consistent. | Repairs projection lag and alerts on missing audit. |

## Assumptions

- V2-004 provides API envelope, tenant isolation, RLS, idempotency, worker context, request IDs, and migration conventions.
- V2-024 owns `master_product`, `category`, and `store_listing`; V2-046 owns restricted-sale semantics attached to those identities.
- V2-025 quarantines suspected restricted import rows while V2-046 sale enablement is disabled.
- V2-018 owns search indexing and consumes V2-046 visibility decisions as a projection only.
- V2-026 owns protected-action and step-up semantics for sensitive admin/review routes.
- V2-048 owns flag evaluation, but flags cannot create sale authority.
- V2-051 owns event schema registration.
- V2-052 owns retention, legal hold, and privacy export/erasure treatment.
- V2-014 state lookup, V2-015 rider app, V2-016 picker app, V2-029 uploads, V2-038 exceptions, V2-041 localization, V2-043 abuse, and V2-050 client/versioning are required for production sale enablement, not for default-deny implementation.
- Historical legal facts from old specs are evidence only and are not production rules.

## Dependencies

### Implementation Dependencies

| Dependency | Required for prevention implementation | Disposition |
|---|---|---|
| V2-004 | RLS, idempotency, API envelope, service workers, migrations | Required upstream foundation |
| V2-018 | Search projection fields, hiding, reconcile hooks | Required for customer discovery hiding |
| V2-024 | Product/listing/category identity anchors | Required for classification attachment |
| V2-025 | Import quarantine handoff for suspected restricted rows | Optional integration; default block stands without it |
| V2-026 | Protected actions for admin/legal publish and sensitive review | Ready substrate |
| V2-048 | Default-deny flags and invariant-preserving kill switches | Required upstream foundation |
| V2-050 | Route namespace and generated-client compatibility | Required for API contracts |
| V2-051 | Event schemas and fixtures | Required before event producer merge |
| V2-052 | Safe audit classes and retention placeholders | Required before production proof/sale enablement |

### Production Sale Enablement Gates

| Dependency | Gate |
|---|---|
| V2-014 | Authoritative delivery state and local overlay lookup |
| V2-015 | Rider verification and refusal flow |
| V2-016 | Picker restricted handling and substitution UI |
| V2-029 | Proof, prescription, licence, and optional evidence uploads |
| V2-030/V2-013 | Admin/operator queues, publish flows, and staffing |
| V2-038 | Refusal, RTO, refund, restock, and disposal outcomes |
| V2-041 | Localized safe messages |
| V2-043 | Abuse/risk signals |
| V2-059 | Restricted substitution policy when future sale is approved |

## User Journeys

1. Catalog classification: a platform moderator or import validator marks a product/listing as suspected or confirmed restricted. Customer search and browse hide it by default, and checkout hard blocks it.
2. Import quarantine: V2-025 detects a suspected restricted category. The row is quarantined or imported as hidden/blocked only; it never becomes sellable through normal import approval.
3. Customer search: a customer searches for a restricted term. The API returns ordinary visible products only. Restricted results remain hidden unless a future signed policy explicitly allows safe address-gated discovery.
4. Direct PDP link: a customer opens a direct link to a hidden restricted listing. The UI receives a safe unavailable response, not raw category/legal data.
5. Checkout preview/confirm: a cart containing a restricted line receives a stable `restriction.category_disabled` or more specific fail-closed code. Confirm revalidates and blocks inside the checkout transaction boundary.
6. Picker substitution: a picker attempts to substitute an ordinary item with a restricted SKU. The server rejects `restriction.substitution_denied`.
7. Rider delivery: if a restricted order line appears through staging or future fixtures, delivery completion is denied unless an approved future snapshot requires and passes recipient verification. Default production behavior is no restricted order reaches rider.
8. Legal publish attempt: a legal/admin user attempts to publish an allow rule without required legal source, operations policy, DPO approval, retention class, and second approval. The publish is denied and audited.

## Functional Requirements

### Status And Enablement Gates

- FR-001: `restriction.global.enabled` defaults false for sale paths.
- FR-002: `restricted_sku.enforcement_required` defaults enforced after foundation acceptance and cannot be disabled by tenant/admin rollout flags.
- FR-003: Every non-`none` restricted category defaults to hidden and blocked.
- FR-004: A category cannot become sale-eligible without legal source bundle, operations policy, DPO/privacy approval, retention class, customer messaging, and rollout approval.
- FR-005: Seeds must create only `none` as unrestricted and non-`none` categories as `blocked_pending_legal` or `blocked_policy`.
- FR-006: Production migrations and seed data must not contain sale-allowed jurisdiction rules.

### Restricted Category Registry

- FR-010: The registry must include: `none`, `alcohol_beer`, `alcohol_wine`, `alcohol_spirits`, `tobacco`, `nicotine_or_vape`, `lottery`, `medicine_schedule_h`, `medicine_schedule_x`, `sharp_blade`, `age_18_plus_general`, and `regulated_food_or_colorant`.
- FR-011: `none` is the only category that may default to `allow_no_controls`.
- FR-012: Every non-`none` category has `default_visibility = hidden`, `default_checkout_mode = blocked`, and `sale_mode = blocked_pending_legal`.
- FR-013: New category codes require legal approval, event schema registration, search projection support, fixtures, and two-person admin publish.
- FR-014: Product restricted classification is platform-owned. Tenant actors can request review but cannot self-clear or downgrade to `none`.

### Legal Rule Model

- FR-020: Legal-rule tables support all India states and union territories, optional district/local overlays, optional polygon references, validity windows, sale mode, proof policy, licence policy, delivery window, quantity cap, and legal source bundle reference.
- FR-021: Missing, placeholder, stale, pending, rejected, expired, or unsigned legal source blocks checkout.
- FR-022: Unknown, ambiguous, stale, or unavailable delivery jurisdiction blocks with `restriction.state_undetermined`.
- FR-023: Local overlays can only make a rule more restrictive unless a future approved legal source explicitly permits otherwise.
- FR-024: Rule snapshots are stored for decisions and future order lines, but no completed history is recomputed silently.
- FR-025: Test/staging allow fixtures must be marked `synthetic_non_production = true` and blocked from production promotion.

### Catalog, Search, PDP, Cart, And Checkout

- FR-030: V2-024 product/listing records carry or join to V2-046 restricted classification.
- FR-031: Search documents include safe restriction visibility fields and projection version but never authorize checkout.
- FR-032: Anonymous/default search and browse hide restricted products unless a future approved policy allows discovery.
- FR-033: Direct PDP links for hidden restricted SKUs return safe unavailable states and no legal internals.
- FR-034: Cart preview evaluates authoritative DB restriction state and returns stable per-line block codes.
- FR-035: Checkout confirm revalidates restriction, product/listing version, state, legal source, proof, licence, delivery window, quantity cap, price, tax, and inventory inside the server-owned commit boundary.
- FR-036: If any restricted line is blocked, the order cannot continue with that line. The customer may remove it and re-preview.
- FR-037: Search projection lag hides affected categories or keeps checkout blocked and emits an alert.

### Picker, Rider, And Substitution Enforcement

- FR-040: Picker assignment payloads include `restricted_category_code`, `restricted_line = true`, `no_substitution = true`, and safe handling text only when a restricted line exists.
- FR-041: Picker APIs reject unrestricted-to-restricted substitution.
- FR-042: Picker APIs reject restricted-to-different-restricted-category substitution.
- FR-043: Restricted categories default to no auto-substitution.
- FR-044: Future allowed restricted substitution requires V2-059 policy, customer consent where required, equal-or-stricter controls, and fresh checkout revalidation.
- FR-045: Rider delivery completion is denied for restricted order snapshots unless future approved recipient verification is required and passed.
- FR-046: Failed or unavailable recipient verification routes to V2-038 refusal/RTO/refund/restock/dispose flow when future sale is approved.
- FR-047: Delivery proof image capture stays disabled unless legal and DPO approve it.

### Proof, Licence, And Evidence

- FR-050: Proof upload, prescription upload, and delivery evidence upload flags default false.
- FR-051: Store licence rows can be implemented, but missing, pending, scan-failed, expired, revoked, or unreviewed licence blocks.
- FR-052: Customer date of birth, document numbers, prescriptions, OCR output, and image references must not be logged or emitted in events.
- FR-053: OCR/AI can never approve, reject, or bypass human review.
- FR-054: Staff cannot approve their own proof, prescription, licence, classification, publish request, or delivery override.

### Audit And Abuse

- FR-060: Every checkout restriction evaluation writes or queues a safe `restriction_decision` row.
- FR-061: Any future restricted order line must have a `restricted_sale_audit` row before fulfillment visibility.
- FR-062: Audit rows include IDs, category, rule version, decision, safe reason code, actor, request ID, and projection version.
- FR-063: Audit rows must not include raw DOB, raw document number, raw prescription number, full proof URL, OCR text, image URLs, provider secrets, or raw legal documents.
- FR-064: Emit abuse signals for underage attempts, repeated rejected proof, document hash reuse, jurisdiction probing, staff anomaly, rider bypass, and misclassification once V2-043 consumes schemas.

## Non-Functional Requirements

- Restriction lookup for checkout preview p95 <= 150 ms for carts up to 100 lines, excluding uploads/OCR.
- Search projection changes for classification updates normally propagate within 60 seconds and alert above 120 seconds.
- Checkout confirm fails closed on rule service error, search mismatch, state lookup failure, licence/proof lookup failure, audit failure, or stale source.
- Operator/admin routes use cursor pagination and avoid exposing raw proof or legal source text in default views.
- All logs, traces, metrics, events, and audits use safe identifiers and redacted fields.
- Generated clients expose typed restriction block codes and no raw proof fields to customer surfaces.

## Domain Invariants

- Restricted SKU sale is disabled unless legal, operations, DPO/privacy, support, release, and dependency gates have all passed.
- Server-side rule evaluation is authoritative.
- Search, client cache, picker payloads, rider cards, and flags are not legal authority.
- Unknown jurisdiction blocks.
- Missing or stale legal source blocks.
- Missing, inactive, pending, rejected, expired, or unavailable proof blocks when proof is required.
- Missing, inactive, pending, revoked, expired, or unavailable licence blocks when licence is required.
- No ordinary feature flag can disable category blocking, tenant isolation, RLS, audit, proof requirements, licence requirements, or checkout revalidation.
- Product restricted classification is platform-owned.
- Restricted substitution is denied by default.

## Data Model

All tenant-scoped tables have RLS. All mutable rows have `created_at`, `updated_at`, `source_version`, actor, reason, and audit references where applicable.

| Table | Scope | Purpose | Key fields and constraints |
|---|---|---|---|
| `restriction_category` | Platform | Canonical category registry. | `category_code`, `status`, `default_sale_mode`, `default_visibility`, proof/licence/substitution flags; only `none` may default unrestricted. |
| `product_restriction_classification` | Platform plus listing reference | Product/listing restriction class. | `master_product_id`, optional `store_listing_id`, `category_code`, `classification_status`, `confidence`, `source`, `reviewer_id`, `effective_from`; tenant cannot self-clear. |
| `restriction_legal_source_bundle` | Platform legal | Future legal source metadata. | `bundle_id`, `category_code`, `jurisdiction_scope`, `source_name`, `counsel_memo_id`, `approval_status`, `effective_from`, `expires_at`, `synthetic_non_production`; production allow requires approved. |
| `restriction_jurisdiction_rule` | Platform legal | Default-deny jurisdiction rules. | `category_code`, state/territory code, optional district/local overlay, polygon ref, sale mode, proof policy, licence policy, delivery window, quantity cap, source bundle; placeholders block. |
| `restriction_visibility_projection` | Tenant/outlet/search | Search/PDP visibility decisions. | `store_listing_id`, `category_code`, `visibility_mode`, `projection_version`, `source_version`, `reason_code`, `last_projected_at`. |
| `restriction_decision` | Tenant/outlet/customer context | Checkout/search/picker/rider decision ledger. | `tenant_id`, `outlet_id`, actor/customer/cart/order refs, listing/product refs, category, decision, block code, rule version, request id; safe fields only. |
| `restricted_sale_audit` | Tenant/outlet/order | Future sale audit row. | Required before future fulfillment; absent audit fails closed. |
| `restriction_store_licence` | Tenant/outlet | Future store licence evidence. | Tenant/outlet/category/licence type/jurisdiction/validity/upload id/status; inactive states block. |
| `restriction_proof_policy` | Platform legal/DPO | Future proof policy config. | Category/jurisdiction/proof type/retention class/reviewer policy/status; default disabled. |
| `restriction_delivery_check` | Tenant/outlet/order | Future rider verification state. | Order, rider, snapshot, status, refusal reason, supervisor review; image refs disabled by default. |

## API Contract

All routes use V2-004 error envelopes, idempotency for mutations, V2-050 generated clients, and stable problem codes.

| Route | Actor | Purpose | Default behavior |
|---|---|---|---|
| `GET /v1/catalog/restrictions/categories` | Platform/admin/operator read where allowed | Read safe category registry. | Returns non-sensitive status; no legal internals to customers. |
| `POST /v1/admin/restrictions/categories/{code}/classify-product` | Platform catalog moderator | Set or review product restricted classification. | Requires capability, reason, audit, step-up for high impact. |
| `GET /v1/admin/restrictions/rules` | Legal/admin | Read rule bundles and blockers. | Shows blocked placeholders and missing gate reasons. |
| `POST /v1/admin/restrictions/rules/publish` | Legal/admin | Future publish workflow. | Denies allow rules unless all legal/ops/DPO gates and second approval pass. |
| `POST /v1/internal/restrictions/evaluate-cart` | Checkout service | Authoritative cart restriction evaluation. | Blocks restricted lines by default. |
| `POST /v1/internal/restrictions/search-project` | Worker/search service | Project safe visibility fields to V2-018. | Hidden by default for restricted categories. |
| `POST /v1/internal/restrictions/picker-substitution-check` | Picker service | Validate substitution action. | Denies restricted substitution by default. |
| `POST /v1/internal/restrictions/rider-delivery-check` | Rider service | Validate restricted delivery completion. | Denies completion unless future approved snapshot passes. |
| `GET /v1/operator/restrictions/blocked-orders` | Operator/support | Read safe blocked-order summaries. | No raw proof or legal details. |

Stable problem codes include `restriction.category_disabled`, `restriction.legal_source_missing`, `restriction.legal_source_stale`, `restriction.state_undetermined`, `restriction.proof_required_disabled`, `restriction.proof_pending`, `restriction.licence_inactive`, `restriction.delivery_window_closed`, `restriction.quantity_cap_exceeded`, `restriction.rule_changed`, `restriction.search_projection_stale`, `restriction.substitution_denied`, `restriction.delivery_verification_required`, and `restriction.audit_required`.

## State Machines

### Category Enablement

| State | Allowed transitions | Guard |
|---|---|---|
| `blocked_pending_legal` | `blocked_policy`, `ready_for_internal_test` | Legal source bundle exists; still no production sale. |
| `blocked_policy` | `ready_for_internal_test` | Ops, DPO, retention, support, and release blockers resolved for test only. |
| `ready_for_internal_test` | `sale_enabled_limited`, `blocked_policy` | Synthetic/staging evidence or signed production approval; two-person publish. |
| `sale_enabled_limited` | `blocked_policy`, `suspended` | Future only; category/jurisdiction/tenant/outlet scoped. |
| `suspended` | `blocked_policy` | Legal/admin rollback review. |

Default production state for every non-`none` category is `blocked_pending_legal`.

### Checkout Decision

| State | Allowed transitions | Guard |
|---|---|---|
| `not_evaluated` | `blocked`, `action_required`, `allowed_snapshot` | Server evaluation only. |
| `blocked` | terminal for cart version | Customer removes line or changes address. |
| `action_required` | `blocked`, `allowed_snapshot` | Future proof/licence/policy only; default disabled. |
| `allowed_snapshot` | `blocked`, `confirmed`, `stale` | Future approved rule only; confirm revalidates. |
| `stale` | `blocked`, `allowed_snapshot` | Re-preview required. |
| `confirmed` | terminal | Future sale audit row exists. |

### Proof And Licence

Proof and licence states may be implemented, but production intake stays disabled.

| State | Allowed transitions | Guard |
|---|---|---|
| `disabled` | `submitted` | Only after legal/DPO/ops gates pass. |
| `submitted` | `scan_pending`, `rejected` | Upload ownership and policy. |
| `scan_pending` | `review_required`, `scan_failed` | V2-029 scan result. |
| `review_required` | `approved`, `rejected` | Capability, no self-review, step-up, second approver where configured. |
| `approved` | `expired`, `revoked` | Expiry, fraud, or legal action. |
| `rejected` | terminal except new submission | Customer resubmits if enabled. |

### Delivery Check

| State | Allowed transitions | Guard |
|---|---|---|
| `not_required` | terminal | Default no-sale path. |
| `required` | `passed`, `failed`, `recipient_unavailable`, `supervisor_review_requested` | Future approved snapshot only. |
| `passed` | `synced` | Assigned rider and no disabled evidence path. |
| `failed` | `refusal_exception_created` | V2-038 handoff. |
| `supervisor_review_requested` | `passed`, `failed` | Supervisor capability, step-up, audit. |

## Background Jobs And Async Work

| Job | Trigger | Behavior | Failure handling |
|---|---|---|---|
| `restriction.category_seed_verify` | deploy/migration | Verifies only `none` is unrestricted and all non-`none` categories are blocked. | Fail migration/deploy. |
| `restriction.search_projection_sync` | classification/rule/listing changes | Sends hidden/default-deny projection to V2-018. | Retry, DLQ, keep checkout blocked. |
| `restriction.search_reconcile` | hourly | Compares DB classification to search visibility. | Repair and alert if lag > 120 seconds. |
| `restriction.checkout_decision_reconcile` | every 15 minutes | Finds restricted checkout/order facts missing decisions/audit. | P0 alert and emergency block affected category. |
| `restriction.legal_source_staleness_check` | daily | Marks expired or stale bundles blocked. | Fail closed and page legal owner. |
| `restriction.licence_expiry_monitor` | daily | Warns and blocks expired future licences. | Owner/operator notification; no sale. |
| `restriction.retention_purge` | daily | Purges proof/evidence only after V2-052 policy exists. | Dry-run/no-op until approved; DPO alert on failures. |

## Permissions Matrix

| Action | Capability | Allowed actors | Explicit denials | Controls |
|---|---|---|---|---|
| Read safe category registry | `restriction.category.read` | Platform/admin/operator where scoped | Customer access to internals | No legal memo text; safe fields only. |
| Classify product restricted | `catalog.restriction.write` | Platform catalog moderator | Tenant staff clearing restriction, automation auto-clear | Reason, expected version, audit. |
| Publish legal rule | `restriction.rule.publish` | Platform legal/admin | Tenant owner, operator, support-only actor, single approver for allow rules | Step-up, two-person, legal bundle, ops/DPO gates. |
| Read blocked-order summary | `restriction.audit.read` | Operator/support with case or tenant scope | Cross-tenant actor, customer for others | Redacted safe reason codes. |
| Submit store licence | `restriction.licence.submit` | Store owner if future gate opens | Customer, picker, rider | Upload scan, outlet ownership, disabled by default. |
| Review proof/licence | `restriction.proof.review`, `restriction.licence.review` | Authorized reviewer if future gate opens | Self-review, wrong tenant, missing case | Step-up, no self-approval, audit. |
| Picker substitution check | service/assigned picker route | Assigned picker through service | Customer, unassigned picker | Server target loading, stable denial. |
| Rider delivery check | service/assigned rider route | Assigned rider through service | Customer, picker, unassigned rider | Assignment check, no image by default. |
| Sensitive proof document read | `restriction.proof.document.read` | DPO/legal/support with approved case if future gate opens | Platform admin without case, tenant staff without relation | Step-up, short URL TTL, immutable audit; disabled by default. |

## Security And Privacy

- RLS is required on tenant-scoped tables.
- Interactive admin paths must not use broad RLS bypass.
- Product classification changes are audited and cannot be tenant-self-cleared.
- Proof, prescription, licence, and delivery evidence uploads remain disabled until legal/DPO gates pass.
- Raw DOB, document numbers, prescription numbers, OCR text, image URLs, object keys, legal memo text, provider metadata, phone numbers, and addresses are not logged or emitted.
- Admin publish routes require explicit capability, target object predicate, fresh step-up, reason, and two-person approval for allow-mode changes.
- Customer and support responses use safe reason codes and localized copy from V2-041.
- Feature flags may disable sale paths but cannot disable enforcement.

## Failure Modes

| Failure | Required behavior | Recovery and test |
|---|---|---|
| Legal bundle missing | Block category. | Seed/default-deny test. |
| Legal bundle stale or expired | Block category and alert. | Staleness job test. |
| State lookup unknown/unavailable | Block with `restriction.state_undetermined`. | Unknown-state integration test. |
| Search projection stale | Hide category or keep checkout blocked; alert. | Projection reconciliation test. |
| Category flag accidentally enabled | Still block without approved legal source bundle. | Flag cannot authorize sale test. |
| Restricted line reaches checkout | Preview and confirm block. | Checkout hard-block test. |
| Restricted line reaches picker | Substitution denied; handling payload safe. | Picker API denial test. |
| Restricted line reaches rider | Delivery completion denied by default. | Rider completion denial test. |
| Audit write fails | Business action fails closed or category emergency-blocks. | Audit failure test. |
| Staff self-approval | Deny and audit. | Permission negative test. |

## Edge Cases

- Product classification changes while item is in cart, favourites, or search cache.
- Tenant import suggests restricted category but category confidence is low.
- Master product is restricted but one tenant listing tries to clear the marker.
- Search index has stale visible document after classification update.
- Customer has no delivery address or address state is unknown.
- Multi-outlet tenant has one outlet with a future licence and one without.
- Synthetic staging allow fixture accidentally targeted at production.
- Picker scans a restricted product as substitute for an unrestricted line.
- Rider tries to complete delivery while offline.
- Support case requests raw proof before DPO policy exists.

## UI/UX Requirements

### Customer Surfaces

- Hidden restricted SKUs do not appear in default search, browse, recommendations, or favourites lists.
- Direct links show safe unavailable or verification-required states without raw legal details.
- Cart and checkout show safe block states: remove required, unavailable for this address, verification unavailable, state undetermined, category disabled, licence unavailable, and rule changed.
- Customer-facing strings are localization keys, not hardcoded legal explanations.

### Operator Dashboard

- Blocked-order and restricted-listing summaries show counts, safe reason codes, category code, tenant/outlet, and next operational action.
- No raw proof, prescription, delivery evidence, legal memo, or document details appear in default views.
- Future proof/licence queues remain disabled or empty until DPO/legal/ops gates pass.

### Admin Dashboard

- Category registry shows default blocked status, flags, owner, risk tier, publish blockers, and audit history.
- Rule publish UI shows missing legal source, operations policy, DPO approval, retention class, event schema, and rollback blockers.
- Attempting allow-mode publish without gates returns typed denial and preserves draft evidence.

### Picker And Rider Apps

- Picker substitution controls are disabled for restricted target SKUs by server policy.
- Rider delivery completion is blocked for restricted snapshots unless future approved policy returns a required check and pass state.
- Offline clients cannot queue restricted substitution or restricted delivery completion without fresh server authorization.

## Observability

### Metrics

- `restriction_category_seed_invalid_total{category_code,reason}`
- `restriction_search_hidden_total{category_code,reason}`
- `restriction_search_projection_lag_seconds{category_code}`
- `restriction_checkout_block_total{category_code,block_code,state_code}`
- `restriction_rule_eval_total{category_code,decision,block_code}`
- `restriction_substitution_denied_total{category_code,reason}`
- `restriction_delivery_completion_denied_total{category_code,reason}`
- `restriction_audit_write_failure_total{operation}`
- `restriction_legal_source_stale_total{category_code,state_code}`
- `restriction_flag_bypass_attempt_total{flag,category_code}`

### Logs And Traces

Logs include request id, tenant id hash, outlet id hash, actor type, actor id hash, listing id, category code, rule version, projection version, decision id, result, and safe reason code.

Required spans: `restriction.category.lookup`, `restriction.search.project`, `restriction.search.reconcile`, `restriction.checkout.evaluate`, `restriction.checkout.audit`, `restriction.picker.substitution_check`, `restriction.rider.delivery_check`, `restriction.rule.publish_guard`, and `restriction.legal_source.staleness_check`.

### Alerts

| Alert | Severity | Threshold |
|---|---|---|
| `RestrictedCheckoutAllowedWhileDisabled` | P0 | Any occurrence. |
| `RestrictedOrderLineMissingAudit` | P0 | Any occurrence. |
| `RestrictionAuditWriteFailure` | P0 | Any increase for checkout or publish operation. |
| `RestrictionSearchProjectionLag` | P1 | Lag > 120 seconds for 5 minutes. |
| `RestrictionFlagBypassAttempt` | P1 | Any allow attempt without legal source. |
| `RestrictedCandidateImportSpike` | P2 | Restricted quarantine count doubles baseline. |

## Testing Plan

### Unit Tests

- Category registry constraints and `none` special case.
- Default-deny sale mode for every non-`none` category.
- Legal source missing/stale/placeholder rule evaluation.
- Rule precedence and safe block-code mapping.
- Feature flag cannot authorize sale without legal bundle.
- Safe log/event redaction.
- Picker substitution denied predicates.
- Rider delivery completion denied predicates.

### Integration Tests

- V2-024 classification join hides restricted listings.
- V2-018 search projection hides restricted docs and reconcile repairs stale docs.
- Checkout preview and confirm block restricted lines in transaction.
- V2-025 restricted import candidate quarantines or hidden/blocked import path.
- V2-026 protected action guard denies legal publish without step-up/two-person gates.
- RLS denies cross-tenant reads for decisions, visibility projections, and licence/proof scaffolding.
- Audit failure aborts checkout or publish path.

### E2E Tests

- Restricted SKU hidden from anonymous/default search.
- Direct PDP link returns safe unavailable state.
- Cart with restricted SKU blocks at preview and confirm.
- Picker cannot substitute unrestricted line with restricted SKU.
- Rider cannot mark restricted snapshot delivered in default no-sale mode.
- Admin allow-rule publish without legal/ops/DPO gates is denied and audited.

### Contract And Permission Tests

- OpenAPI fixtures cover all routes, responses, and problem codes.
- V2-051 event fixtures use safe payloads only.
- Generated TypeScript clients expose typed block codes and no raw proof fields.
- Permission matrix has allow and deny tests for missing capability, cross-tenant access, stale version, missing step-up, same-actor approval, and spoofed target.

### Migration And Rollback Tests

- Migrations seed blocked categories only.
- Production seed scan fails if any non-`none` category is sale-allowed.
- Search rebuild after classification change keeps restricted docs hidden.
- Rollback disables sale flags, forces hidden projection, blocks checkout, and preserves audit.

## Acceptance Criteria

- [ ] Implementation status and production sale enablement status are tracked separately.
- [ ] Restricted SKUs are excluded from MVP and pilot sale by default.
- [ ] Category registry exists with blocked defaults for all non-`none` categories.
- [ ] Legal-rule model supports future jurisdictions but seeds only default-deny placeholders.
- [ ] Catalog/search hides restricted SKUs by default and search never authorizes checkout.
- [ ] Checkout preview and confirm hard block restricted lines by server authority.
- [ ] Picker substitution into restricted SKUs is denied.
- [ ] Rider delivery completion for restricted snapshots is denied by default.
- [ ] Proof, prescription, and delivery evidence upload remain disabled until legal/DPO gates pass.
- [ ] Audit, metrics, traces, alerts, and tests prove fail-closed behavior.
- [ ] No sale-allowed production legal rules exist without signed legal, operations, DPO, retention, support, and release gates.

## Rollout Plan

1. Add migrations for category registry, classification, legal source placeholder, rule placeholder, visibility projection, decisions, audit, and disabled proof/licence scaffolding.
2. Seed `none` unrestricted and all other categories `blocked_pending_legal`.
3. Add V2-048 default-deny flags and invariant tests locally or through registry-owned changes.
4. Implement search projection hiding and reconcile jobs.
5. Implement checkout hard-block evaluation and audit.
6. Implement picker substitution and rider completion enforcement hooks.
7. Enable staging tests with synthetic non-production fixtures only.
8. Production rollout for prevention only: deploy hidden/blocking behavior with sale flags disabled.
9. Future sale enablement requires a separate legal/ops/DPO/release approval package by category, jurisdiction, tenant, and outlet.

Rollback:

1. Disable all V2-046 sale and proof/evidence flags.
2. Force category visibility to hidden for all non-`none` categories.
3. Force checkout evaluator to block all non-`none` categories.
4. Pause proof/licence/evidence intake.
5. Preserve decision and audit rows.
6. Rebuild V2-018 search projections for affected tenants/outlets.

## Implementation Notes

- Treat this as prevention infrastructure, not a sale feature.
- Do not import old legal examples as production rules.
- Use generated enum/check constraints for category codes and statuses.
- Use authoritative DB evaluation for checkout, not search.
- Use structured parsers and typed rule evaluation, not ad hoc string matching.
- Keep proof/document upload paths disabled until DPO/legal approval.
- Use capability names and protected action registry rows, not role strings.
- Never expose raw proof, legal source, or document details in customer APIs.

## Deterministic Repair Contract

This section is normative for implementation. If a broader section above is less specific, this section wins. The scope is prevention-only: every default path hides or blocks restricted SKUs, and production sale enablement remains blocked until the blocked decisions at the end of this spec are resolved and signed.

### Source Of Truth And Legal Ownership

| Domain fact | Source of truth | Owner | Read paths | Write paths | Fail-closed rule |
|---|---|---|---|---|---|
| Restricted category code, default visibility, default checkout mode | `restriction_category` | Commerce platform owner with legal approval for code additions | Catalog, search projection, checkout, admin | Seed migration and `restriction.rule.publish` guarded admin path | Missing category or non-`none` category without blocked defaults blocks checkout and hides discovery. |
| Product/listing restricted classification | `product_restriction_classification` joined to V2-024 product/listing IDs | Platform catalog moderation | Search projection, cart, checkout, picker, support | `POST /v1/admin/restrictions/categories/{code}/classify-product` | Tenant/user/client/search cannot clear or downgrade a classification. |
| Legal source bundle and jurisdiction rule | `restriction_legal_source_bundle`, `restriction_jurisdiction_rule` | Legal/compliance | Checkout evaluator, admin, audit, support summary | `POST /v1/admin/restrictions/rules/publish` with legal/DPO/ops gates | Missing, unsigned, stale, expired, rejected, synthetic-in-production, or placeholder source blocks. |
| Store licence state | `restriction_store_licence` | Legal/compliance and operations | Checkout evaluator, admin, operator summary | Future licence submit/review path only after gates | Missing, pending, expired, revoked, unreviewed, or scan-failed licence blocks. |
| Proof and age-verification policy | `restriction_proof_policy` | DPO with legal approval | Checkout evaluator and future review queue | Disabled until blocked decisions are resolved | Required proof with disabled intake blocks as `restriction.proof_required_disabled`. |
| Search/PDP visibility | `restriction_visibility_projection` | V2-046 producer; V2-018 consumer | Search, browse, PDP | Projection worker only | Projection is never legal authority; stale projection hides or checkout blocks. |
| Checkout, picker, rider decision | `restriction_decision` | Commerce platform owner | Checkout/order, support, audit, analytics | Evaluator writes before returning or queues safe retry where allowed | Missing decision for a state-changing restriction action aborts or emergency-blocks. |
| Future restricted order audit | `restricted_sale_audit` | Compliance/audit owner | Fulfillment, support, legal audit | Future sale path only after gates | Any future restricted order line without audit is invisible to fulfillment and alerts P0. |

Rule ownership is separated from implementation ownership. Engineering may implement the evaluator, persistence, APIs, events, and tests. Engineering may not decide a category, jurisdiction, proof type, licence type, delivery proof field, retention class, or recipient-verification rule is legally valid. Legal/compliance owns legal content, the DPO owns privacy and retention treatment, operations owns rider/picker/support procedures, and release management owns production rollout evidence.

### Executable DDL, RLS, Index, And Tamper Requirements

The implementation must ship PostgreSQL migrations, or generated migrations with identical constraints, for these tables. Required enum values may be implemented as database enums or `CHECK` constraints. Additional columns are allowed only if they do not weaken these constraints or expose banned sensitive fields.

```sql
-- Required category constants:
-- none, alcohol_beer, alcohol_wine, alcohol_spirits, tobacco,
-- nicotine_or_vape, lottery, medicine_schedule_h, medicine_schedule_x,
-- sharp_blade, age_18_plus_general, regulated_food_or_colorant

CREATE TABLE restriction_category (
  category_code text PRIMARY KEY,
  status text NOT NULL CHECK (status IN ('active','deprecated')),
  default_sale_mode text NOT NULL CHECK (default_sale_mode IN (
    'allow_no_controls','blocked_pending_legal','blocked_policy',
    'ready_for_internal_test','sale_enabled_limited','suspended'
  )),
  default_visibility text NOT NULL CHECK (default_visibility IN ('visible','hidden')),
  default_checkout_mode text NOT NULL CHECK (default_checkout_mode IN ('allowed','blocked')),
  proof_required_default boolean NOT NULL DEFAULT false,
  licence_required_default boolean NOT NULL DEFAULT false,
  no_substitution_default boolean NOT NULL DEFAULT true,
  source_version bigint NOT NULL DEFAULT 1 CHECK (source_version > 0),
  owner_team text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  created_by uuid NOT NULL,
  updated_by uuid NOT NULL,
  reason text NOT NULL CHECK (length(reason) BETWEEN 8 AND 500),
  CHECK (
    (category_code = 'none' AND default_sale_mode = 'allow_no_controls' AND default_visibility = 'visible' AND default_checkout_mode = 'allowed')
    OR
    (category_code <> 'none' AND default_sale_mode IN ('blocked_pending_legal','blocked_policy','suspended') AND default_visibility = 'hidden' AND default_checkout_mode = 'blocked')
  )
);

CREATE TABLE product_restriction_classification (
  classification_id uuid PRIMARY KEY,
  master_product_id uuid NOT NULL,
  store_listing_id uuid NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  classification_status text NOT NULL CHECK (classification_status IN ('suspected','confirmed','cleared_none','rejected')),
  confidence numeric(5,4) NOT NULL CHECK (confidence >= 0 AND confidence <= 1),
  source text NOT NULL CHECK (source IN ('import_rule','moderator','legal','appeal_review','system_reconcile')),
  actor_type text NOT NULL CHECK (actor_type IN ('platform_catalog_moderator','legal_admin','system_worker')),
  reviewer_id uuid NULL,
  effective_from timestamptz NOT NULL DEFAULT now(),
  effective_to timestamptz NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  reason text NOT NULL CHECK (length(reason) BETWEEN 8 AND 500),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK ((category_code = 'none') = (classification_status = 'cleared_none')),
  CHECK (category_code <> 'none' OR actor_type = 'platform_catalog_moderator')
);

CREATE UNIQUE INDEX product_restriction_active_listing_ux
  ON product_restriction_classification(master_product_id, COALESCE(store_listing_id, '00000000-0000-0000-0000-000000000000'::uuid))
  WHERE effective_to IS NULL;

CREATE TABLE restriction_legal_source_bundle (
  bundle_id uuid PRIMARY KEY,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  jurisdiction_scope jsonb NOT NULL,
  source_name text NOT NULL,
  counsel_memo_ref text NULL,
  approval_status text NOT NULL CHECK (approval_status IN ('draft','pending_legal','approved','rejected','expired','revoked')),
  environment text NOT NULL CHECK (environment IN ('local','test','staging','production')),
  synthetic_non_production boolean NOT NULL DEFAULT false,
  signed_by_legal_id uuid NULL,
  signed_at timestamptz NULL,
  effective_from timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  source_hash text NOT NULL CHECK (length(source_hash) >= 32),
  source_version bigint NOT NULL CHECK (source_version > 0),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (expires_at > effective_from),
  CHECK (approval_status <> 'approved' OR (signed_by_legal_id IS NOT NULL AND signed_at IS NOT NULL)),
  CHECK (NOT (environment = 'production' AND synthetic_non_production = true))
);

CREATE TABLE restriction_proof_policy (
  proof_policy_id uuid PRIMARY KEY,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  state_code text NULL,
  local_overlay_code text NULL,
  status text NOT NULL CHECK (status IN ('disabled','draft','approved','revoked','expired')),
  minimum_age_years integer NULL CHECK (minimum_age_years IS NULL OR minimum_age_years BETWEEN 0 AND 120),
  accepted_proof_types jsonb NOT NULL DEFAULT '[]'::jsonb,
  retained_fields jsonb NOT NULL DEFAULT '[]'::jsonb,
  retention_class text NULL,
  dpo_approval_ref text NULL,
  legal_approval_ref text NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  CHECK (status <> 'approved' OR (dpo_approval_ref IS NOT NULL AND legal_approval_ref IS NOT NULL AND retention_class IS NOT NULL))
);

CREATE TABLE restriction_jurisdiction_rule (
  rule_id uuid PRIMARY KEY,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  state_code text NOT NULL,
  district_code text NULL,
  local_overlay_code text NULL,
  polygon_ref text NULL,
  precedence_rank integer NOT NULL CHECK (precedence_rank BETWEEN 0 AND 1000),
  sale_mode text NOT NULL CHECK (sale_mode IN ('blocked_pending_legal','blocked_policy','ready_for_internal_test','sale_enabled_limited','suspended')),
  rule_status text NOT NULL CHECK (rule_status IN ('draft','published','expired','revoked')),
  proof_policy_id uuid NULL REFERENCES restriction_proof_policy(proof_policy_id),
  licence_required boolean NOT NULL DEFAULT false,
  delivery_window jsonb NULL,
  quantity_cap integer NULL CHECK (quantity_cap IS NULL OR quantity_cap > 0),
  source_bundle_id uuid NOT NULL REFERENCES restriction_legal_source_bundle(bundle_id),
  valid_from timestamptz NOT NULL,
  valid_to timestamptz NOT NULL,
  rule_version text NOT NULL CHECK (length(rule_version) >= 12),
  source_hash text NOT NULL CHECK (length(source_hash) >= 32),
  immutable_after_publish boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (valid_to > valid_from)
);

CREATE INDEX restriction_jurisdiction_rule_lookup_ix
  ON restriction_jurisdiction_rule(category_code, state_code, COALESCE(district_code,''), COALESCE(local_overlay_code,''), rule_status, valid_from, valid_to);

CREATE TABLE restriction_visibility_projection (
  tenant_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  store_listing_id uuid NOT NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  visibility_mode text NOT NULL CHECK (visibility_mode IN ('hidden','unavailable','visible_future_allowed')),
  projection_version bigint NOT NULL CHECK (projection_version > 0),
  source_version bigint NOT NULL CHECK (source_version > 0),
  reason_code text NOT NULL,
  last_projected_at timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, outlet_id, store_listing_id)
);

CREATE TABLE restriction_decision (
  decision_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  outlet_id uuid NULL,
  actor_type text NOT NULL CHECK (actor_type IN ('customer','platform_admin','operator','picker','rider','service_worker','support')),
  actor_id_hash text NULL,
  customer_id_hash text NULL,
  operation text NOT NULL CHECK (operation IN ('search_project','pdp_read','cart_preview','checkout_confirm','picker_substitution','rider_delivery','rule_publish','appeal_review')),
  cart_id uuid NULL,
  order_id uuid NULL,
  order_line_id uuid NULL,
  master_product_id uuid NULL,
  store_listing_id uuid NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  decision text NOT NULL CHECK (decision IN ('hidden','blocked','action_required','allowed_snapshot','denied','audit_failed')),
  block_code text NOT NULL,
  state_code text NULL,
  local_overlay_code text NULL,
  rule_version text NULL,
  source_bundle_id uuid NULL,
  projection_version bigint NULL,
  request_id text NOT NULL,
  idempotency_record_scope text NULL,
  idempotency_record_ref_hash text NULL,
  redacted_context jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now(),
  CHECK (NOT (redacted_context ?| ARRAY['raw_dob','document_number','prescription_number','ocr_text','image_url','object_key','phone','address']))
);

CREATE INDEX restriction_decision_lookup_ix ON restriction_decision(tenant_id, operation, category_code, block_code, created_at DESC);
CREATE INDEX restriction_decision_idempotency_record_ref_ix ON restriction_decision(tenant_id, idempotency_record_ref_hash) WHERE idempotency_record_ref_hash IS NOT NULL;

CREATE TABLE restricted_sale_audit (
  audit_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  order_id uuid NOT NULL,
  order_line_id uuid NOT NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  decision_id uuid NOT NULL REFERENCES restriction_decision(decision_id),
  allowed_snapshot_id uuid NOT NULL,
  rule_version text NOT NULL,
  fulfillment_visible_after timestamptz NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, order_line_id)
);

CREATE TABLE restriction_store_licence (
  licence_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  jurisdiction_scope jsonb NOT NULL,
  status text NOT NULL CHECK (status IN ('disabled','submitted','scan_failed','pending_review','approved','expired','revoked','rejected')),
  valid_from timestamptz NULL,
  valid_to timestamptz NULL,
  upload_ref text NULL,
  reviewer_id uuid NULL,
  source_version bigint NOT NULL CHECK (source_version > 0),
  CHECK (status <> 'approved' OR (valid_from IS NOT NULL AND valid_to IS NOT NULL AND valid_to > valid_from))
);

CREATE TABLE restriction_delivery_check (
  delivery_check_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  order_id uuid NOT NULL,
  order_line_id uuid NOT NULL,
  rider_id uuid NOT NULL,
  category_code text NOT NULL REFERENCES restriction_category(category_code),
  status text NOT NULL CHECK (status IN ('not_required','required','passed','failed','recipient_unavailable','supervisor_review_requested','refusal_exception_created','synced')),
  decision_id uuid NULL REFERENCES restriction_decision(decision_id),
  refusal_reason_code text NULL,
  image_ref text NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CHECK (image_ref IS NULL)
);
```

RLS is mandatory on `restriction_visibility_projection`, `restriction_decision`, `restricted_sale_audit`, `restriction_store_licence`, and `restriction_delivery_check`. Policies must enforce `tenant_id = current_setting('app.tenant_id')::uuid` for tenant-scoped actors, assignment predicates for picker/rider routes, support-case predicates for support reads, and service-worker predicates for internal jobs. Platform/legal tables may be platform-scoped but require capability checks and immutable audit; interactive admin routes must not use blanket RLS bypass. Published legal-source bundles, published jurisdiction rules, and decision/audit rows are append-only: corrections require a new version and an audit-linked supersession row, never in-place mutation of the original legal or order decision evidence.

### Legal Rule Precedence And State Fixture Matrix

The evaluator must use this deterministic order for every cart, checkout, picker, rider, and publish decision:

1. Load V2-024 product/listing identity and active V2-046 classification from the database.
2. If category is `none`, return unrestricted for this spec and continue other commerce checks outside V2-046.
3. If category is non-`none`, load category defaults. Missing category, hidden default mismatch, or blocked default mismatch returns `restriction.category_disabled`.
4. Resolve delivery jurisdiction from the canonical address/state owner. If state, district, or overlay is missing, ambiguous, stale, or unavailable, return `restriction.state_undetermined`.
5. Load all active rules for category plus state, district, local overlay, and polygon. Choose the most restrictive result by sale mode, then proof/licence strictness, then lowest quantity cap, then most specific overlay. Local overlays may only be less restrictive when a signed approved source bundle explicitly names that less-restrictive overlay.
6. Validate source bundle: approved, signed, not expired, not revoked, current hash, not synthetic in production, and environment-appropriate. Failure returns `restriction.legal_source_missing`, `restriction.legal_source_stale`, or `restriction.synthetic_fixture_promotion_denied`.
7. Validate proof policy, store licence, delivery window, quantity cap, and audit write. Because production sale is disabled, any required proof returns `restriction.proof_required_disabled`, any licence gap returns `restriction.licence_inactive`, and any audit gap returns `restriction.audit_required`.
8. Only a future signed production package may return `allowed_snapshot`; prevention rollout must return hidden or blocked for every non-`none` category.

The canonical state/territory fixture set for prevention tests is: `AN`, `AP`, `AR`, `AS`, `BR`, `CH`, `CT`, `DH`, `DL`, `GA`, `GJ`, `HP`, `HR`, `JH`, `JK`, `KA`, `KL`, `LA`, `LD`, `MH`, `ML`, `MN`, `MP`, `MZ`, `NL`, `OD`, `PB`, `PY`, `RJ`, `SK`, `TN`, `TG`, `TR`, `UK`, `UP`, `WB`. The fixture asserts that every code blocks all non-`none` categories by default. If the canonical state owner later changes the code set, the V2-046 fixture must be regenerated from that owner before production sale enablement; prevention remains fail-closed meanwhile.

| Fixture | Input | Expected decision |
|---|---|---|
| `jurisdiction_all_codes_default_block` | Each state/territory code plus category `alcohol_beer` and no approved source | `blocked`, `restriction.legal_source_missing`; no order created. |
| `jurisdiction_unknown_state` | `state_code = null` or unsupported code | `blocked`, `restriction.state_undetermined`; no source lookup bypass. |
| `local_overlay_more_restrictive` | State rule `ready_for_internal_test`, district overlay `blocked_policy` | `blocked`, `restriction.category_disabled` or overlay-specific blocked reason; overlay wins. |
| `local_overlay_less_restrictive_without_source` | State rule `blocked_policy`, local overlay `sale_enabled_limited`, no explicit signed bundle | `blocked`, `restriction.legal_source_missing`; less-restrictive overlay ignored. |
| `source_expired` | Approved source bundle where `expires_at < now()` | `blocked`, `restriction.legal_source_stale`; staleness event emitted. |
| `synthetic_fixture_in_production` | `environment = production`, `synthetic_non_production = true` | Migration/API denied with `restriction.synthetic_fixture_promotion_denied`; no rule published. |

### Route-Level API Contract

All APIs use V2-004 envelope fields `data`, `error`, and `meta.request_id`. All mutation routes require `Idempotency-Key`, `If-Match` or `expected_source_version`, authenticated actor ID, capability check, target-object predicate, reason, and audit write. V2-004 `idempotency_record (tenant_id, scope, key)` is the only replay, fingerprint, and stored-response authority; restriction tables may store only non-authoritative `idempotency_record_scope` and `idempotency_record_ref_hash` audit refs. Version and source-bundle constraints remain business concurrency controls and are not idempotency substitutes. Retryable failures return `503` with `Retry-After`; non-retryable business blocks return `200` with `decision = blocked` for internal evaluators or `422` problem responses for admin mutation attempts. Generated client model names are normative.

| Route | Auth and client model | Request | Success response | Error/problem behavior |
|---|---|---|---|---|
| `GET /v1/catalog/restrictions/categories` | `restriction.category.read`; `RestrictionCategoryListResponse` | Query: `cursor`, `limit <= 100`, `include_inactive=false` | `200 {"data":{"categories":[{"category_code":"alcohol_beer","status":"active","default_sale_mode":"blocked_pending_legal","default_visibility":"hidden","default_checkout_mode":"blocked","source_version":1}],"next_cursor":null},"meta":{"request_id":"req_123"}}` | `401`, `403`, `429`; never returns legal memo text. |
| `POST /v1/admin/restrictions/categories/{code}/classify-product` | `catalog.restriction.write`; `RestrictionClassificationRequest`, `RestrictionClassificationResponse` | Body: `master_product_id`, optional `store_listing_id`, `classification_status`, `expected_source_version`, `reason`. Path `code` must match body category unless clearing to `none`. | `200` with classification ID, category, status, source version, and `audit_id`; emits `restriction.category_classified.v1`. | `400 restriction.validation_failed`, `403 restriction.permission_denied`, `409 restriction.version_conflict`, `422 restriction.tenant_clearance_denied`. |
| `GET /v1/admin/restrictions/rules` | `restriction.rule.read`; `RestrictionRuleListResponse` | Query: `category_code`, `state_code`, `status`, `cursor`, `limit <= 100` | `200` with safe rule summaries, blockers, rule version, source bundle status, no raw legal source text. | `403` for missing capability; `400` invalid filters. |
| `POST /v1/admin/restrictions/rules/publish` | `restriction.rule.publish`; `RestrictionRulePublishRequest`, `RestrictionRulePublishResponse` | Body: `draft_rule_id`, `target_sale_mode`, `source_bundle_id`, `environment`, `approval_artifact_refs`, `second_approver_id`, `expected_source_version`, `reason`. | `200` only for blocked/default-deny publish or future fully approved package; returns `published_rule_id`, `rule_version`, `sale_mode`, `audit_id`. | `422 restriction.legal_source_missing`, `restriction.proof_required_disabled`, `restriction.synthetic_fixture_promotion_denied`, or `restriction.production_sale_blocked`; emits denial event. |
| `POST /v1/internal/restrictions/evaluate-cart` | Service-to-service checkout scope; `RestrictionCartEvaluationRequest`, `RestrictionCartEvaluationResponse` | Body: `tenant_id`, `outlet_id`, `cart_id`, `operation=cart_preview|checkout_confirm`, optional `state_code`, `lines[{cart_line_id,master_product_id,store_listing_id,quantity,source_version}]`. | `200 {"data":{"decision":"blocked","cart_id":"...","lines":[{"cart_line_id":"...","category_code":"alcohol_beer","decision":"blocked","block_code":"restriction.category_disabled","remove_required":true}],"decision_id":"..."},"meta":{"request_id":"req_123"}}`; checkout confirm must not create an order when blocked. | `503 restriction.audit_required` when decision/audit cannot be written; fail closed. |
| `POST /v1/internal/restrictions/search-project` | Service-to-service search worker; `RestrictionSearchProjectionRequest`, `RestrictionSearchProjectionResponse` | Body: `tenant_id`, `outlet_id`, `store_listing_id`, `master_product_id`, `source_version`, `projection_version`. | `200` with `visibility_mode=hidden` for non-`none`, reason code, projection version; emits projection event. | Retry `503` on storage/search outage; checkout remains authoritative and blocked. |
| `POST /v1/internal/restrictions/picker-substitution-check` | Assigned picker through picker service; `RestrictionPickerSubstitutionRequest`, `RestrictionPickerSubstitutionResponse` | Body: `tenant_id`, `assignment_id`, `order_line_id`, `original_store_listing_id`, `target_store_listing_id`, `picker_id`, `server_observed_at`, `offline_attempt=false`. | `200` with `decision=denied`, `block_code=restriction.substitution_denied`, `queue_allowed=false` for any restricted target or restricted-to-different-category target. | `403` unassigned picker; `409 restriction.fresh_server_authorization_required` when offline/stale request attempts queueing. |
| `POST /v1/internal/restrictions/rider-delivery-check` | Assigned rider through rider service; `RestrictionRiderDeliveryRequest`, `RestrictionRiderDeliveryResponse` | Body: `tenant_id`, `order_id`, `order_line_ids`, `rider_id`, `delivery_snapshot_id`, `server_observed_at`, `offline_attempt=false`. | Prevention response is `200` with `decision=denied`, `block_code=restriction.delivery_verification_required` or `restriction.category_disabled`, `queue_allowed=false`. | `403` unassigned rider; `409 restriction.fresh_server_authorization_required` for offline completion queue. |
| `GET /v1/operator/restrictions/blocked-orders` | `restriction.audit.read` with tenant/case predicate; `RestrictionBlockedOrderListResponse` | Query: `tenant_id`, optional `outlet_id`, `category_code`, `block_code`, `created_after`, `cursor`, `limit <= 100` | `200` with safe summaries: order/cart refs, category, block code, next action, created time. | No raw proof, legal memo, address, phone, DOB, document, prescription, or image fields; `403` cross-tenant/caseless support access. |

Stable problem codes are: `restriction.category_disabled`, `restriction.legal_source_missing`, `restriction.legal_source_stale`, `restriction.state_undetermined`, `restriction.proof_required_disabled`, `restriction.proof_pending`, `restriction.licence_inactive`, `restriction.delivery_window_closed`, `restriction.quantity_cap_exceeded`, `restriction.rule_changed`, `restriction.search_projection_stale`, `restriction.substitution_denied`, `restriction.delivery_verification_required`, `restriction.audit_required`, `restriction.synthetic_fixture_promotion_denied`, `restriction.production_sale_blocked`, `restriction.permission_denied`, `restriction.validation_failed`, `restriction.version_conflict`, `restriction.tenant_clearance_denied`, `restriction.fresh_server_authorization_required`, and `restriction.rate_limited`.

Problem responses use this shape:

```json
{
  "error": {
    "code": "restriction.synthetic_fixture_promotion_denied",
    "message_key": "restriction.error.synthetic_fixture_promotion_denied",
    "retryable": false,
    "details": {
      "category_code": "alcohol_beer",
      "environment": "production"
    }
  },
  "meta": {
    "request_id": "req_123"
  }
}
```

### Versioned Events And Payload Examples

Every event is registered through V2-051 before producer merge. Events must not include raw DOB, document numbers, prescription numbers, OCR text, proof URLs, object keys, legal memo text, phone numbers, full address, or image URLs. Consumers must treat events as analytics/audit signals only; checkout and fulfillment re-read the database source of truth.

| Event | Producer | Consumers | Required payload example |
|---|---|---|---|
| `restriction.category_classified.v1` | Admin API | Search projection worker, audit, analytics | `{"event_id":"evt_1","occurred_at":"2026-06-15T00:00:00Z","actor_type":"platform_catalog_moderator","master_product_id":"00000000-0000-0000-0000-000000000001","store_listing_id":null,"category_code":"tobacco","classification_status":"confirmed","source_version":3,"request_id":"req_1"}` |
| `restriction.rule_publish_denied.v1` | Admin API | Compliance dashboard, audit, alerting | `{"event_id":"evt_2","category_code":"alcohol_beer","target_sale_mode":"sale_enabled_limited","block_code":"restriction.production_sale_blocked","source_bundle_id":"00000000-0000-0000-0000-000000000002","request_id":"req_2"}` |
| `restriction.rule_published_blocked.v1` | Admin API | Checkout evaluator cache, analytics | `{"event_id":"evt_3","category_code":"medicine_schedule_h","state_code":"MH","sale_mode":"blocked_policy","rule_version":"rule_mh_0001","source_bundle_status":"approved","request_id":"req_3"}` |
| `restriction.visibility_projected.v1` | Search projection worker | V2-018, observability | `{"event_id":"evt_4","tenant_id":"00000000-0000-0000-0000-000000000010","outlet_id":"00000000-0000-0000-0000-000000000011","store_listing_id":"00000000-0000-0000-0000-000000000012","category_code":"alcohol_beer","visibility_mode":"hidden","projection_version":44,"reason_code":"restriction.category_disabled"}` |
| `restriction.cart_evaluated.v1` | Checkout evaluator | Audit, analytics, abuse | `{"event_id":"evt_5","tenant_id":"00000000-0000-0000-0000-000000000010","cart_id":"00000000-0000-0000-0000-000000000020","operation":"cart_preview","decision":"blocked","blocked_line_count":1,"block_codes":["restriction.category_disabled"],"decision_id":"00000000-0000-0000-0000-000000000030"}` |
| `restriction.checkout_blocked.v1` | Checkout confirm | Audit, support, analytics | `{"event_id":"evt_6","tenant_id":"00000000-0000-0000-0000-000000000010","cart_id":"00000000-0000-0000-0000-000000000020","category_codes":["alcohol_beer"],"block_code":"restriction.category_disabled","order_created":false,"decision_id":"00000000-0000-0000-0000-000000000030"}` |
| `restriction.substitution_denied.v1` | Picker service | Ops dashboard, abuse | `{"event_id":"evt_7","tenant_id":"00000000-0000-0000-0000-000000000010","assignment_id":"00000000-0000-0000-0000-000000000040","order_line_id":"00000000-0000-0000-0000-000000000041","target_category_code":"tobacco","block_code":"restriction.substitution_denied","queue_allowed":false}` |
| `restriction.delivery_completion_denied.v1` | Rider service | Ops dashboard, abuse, support | `{"event_id":"evt_8","tenant_id":"00000000-0000-0000-0000-000000000010","order_id":"00000000-0000-0000-0000-000000000050","category_codes":["medicine_schedule_h"],"block_code":"restriction.delivery_verification_required","queue_allowed":false}` |
| `restriction.audit_write_failed.v1` | Any evaluator | P0 alerting, SRE | `{"event_id":"evt_9","operation":"checkout_confirm","tenant_id":"00000000-0000-0000-0000-000000000010","category_code":"alcohol_beer","failure_stage":"decision_insert","business_action_aborted":true,"request_id":"req_9"}` |
| `restriction.abuse_signal_raised.v1` | Evaluator, support, admin | V2-043, trust/safety, support | `{"event_id":"evt_10","signal_type":"jurisdiction_probing","actor_type":"customer","actor_id_hash":"hash_abc","tenant_id":"00000000-0000-0000-0000-000000000010","category_code":"alcohol_beer","count":11,"window_seconds":3600,"action":"rate_limited"}` |
| `restriction.synthetic_fixture_promotion_denied.v1` | Migration/CI guard | Release, compliance, audit | `{"event_id":"evt_11","environment":"production","category_code":"alcohol_beer","source_bundle_id":"00000000-0000-0000-0000-000000000002","block_code":"restriction.synthetic_fixture_promotion_denied","deploy_aborted":true}` |

### Analytics, Metrics, Dashboards, And Cardinality

| Metric | Owner | Dashboard | Labels and cardinality budget | Alert or product use |
|---|---|---|---|---|
| `restriction_category_seed_invalid_total` | Commerce platform owner | Restricted Prevention Health | `category_code <= 12`, `reason <= 10` | Any production increase aborts deploy. |
| `restriction_search_hidden_total` | Search owner and commerce owner | Search Restriction Projection | `category_code <= 12`, `reason <= 10`, no query text | Tracks hidden projection coverage. |
| `restriction_search_projection_lag_seconds` | Search owner | Search Restriction Projection | `category_code <= 12`; no tenant label in high-cardinality stream | P1 above 120 seconds for 5 minutes. |
| `restriction_checkout_block_total` | Checkout owner | Restricted Prevention Health | `category_code <= 12`, `block_code <= 32`, `state_code <= 40` | Prevention effectiveness and false-positive triage. |
| `restriction_rule_eval_total` | Commerce platform owner | Legal Rule Evaluation | `category_code`, `decision`, `block_code`; no customer ID | Detects unexpected allow decisions. |
| `restriction_substitution_denied_total` | Ops owner | Picker/Rider Restriction Ops | `category_code`, `reason`; no picker ID label | Detects picker workflow pressure. |
| `restriction_delivery_completion_denied_total` | Ops owner | Picker/Rider Restriction Ops | `category_code`, `reason`; no rider ID label | Detects impossible restricted delivery states. |
| `restriction_audit_write_failure_total` | SRE and compliance | Restricted Prevention Health | `operation <= 10` | P0 on any checkout/publish failure. |
| `restriction_legal_source_stale_total` | Legal/compliance | Legal Rule Evaluation | `category_code`, `state_code <= 40` | Legal owner daily review. |
| `restriction_flag_bypass_attempt_total` | Release owner | Release Guardrails | `flag <= 30`, `category_code <= 12` | P1 on any allow attempt without legal source. |
| `restriction_false_positive_appeal_total` | Support and catalog moderation | False Positive And Appeals | `category_code`, `appeal_status <= 8`, no merchant free text | Measures merchant burden and catalog errors. |

Business analytics definitions:

- Prevention effectiveness: `checkout_blocked_non_none_count + substitution_denied_count + delivery_denied_count`; success requires zero `RestrictedCheckoutAllowedWhileDisabled` alerts and zero created orders from blocked cart fixtures.
- False-positive burden: merchant/customer support cases where final state is `approved_classification_change` divided by total classification appeals in the same 7-day window; if above 20% for a category, freeze new classifications for that category pending catalog/legal review.
- Customer friction: unique customer hashes with `restriction.category_disabled` cart blocks per 1,000 checkout previews; if above pilot threshold set by release review, pause rollout cohort and inspect top categories.
- Support burden: open restriction support cases older than SLA divided by open cases; if above 5%, rollout cannot advance.

### Verification, Consent, Privacy, And User State Machine

Production proof intake and age verification are disabled in this spec. The state machine exists only so future sale enablement cannot be invented inconsistently.

| State | Entry condition | Allowed transitions | Required consent/privacy control |
|---|---|---|---|
| `not_required_no_sale` | Prevention-only default for non-sale paths | terminal | No proof fields requested. |
| `needed_but_disabled` | Rule says proof would be required but proof intake flag is false | `blocked` | Customer sees safe unavailable copy; no DOB/document upload prompt. |
| `consent_required` | Future proof intake enabled by signed package | `submitted`, `cancelled` | Explicit purpose, retention class, data fields, deletion/export notice, and user confirmation required before upload. |
| `submitted` | User submits approved proof type | `scan_pending`, `review_required`, `cancelled` | Store only upload reference and hashes permitted by DPO; no raw fields in logs/events. |
| `review_required` | Automated scan cannot approve | `approved`, `rejected`, `revoked` | Human reviewer with capability, step-up, no self-review, case-bound access. |
| `approved` | Human approval under signed policy | `expired`, `revoked` | Snapshot stores policy version and minimized proof result, not raw document. |
| `rejected` | Human rejection or policy failure | terminal except new submission | Safe reason only; appeal route if future support staffing exists. |
| `expired` or `revoked` | Time, fraud, user request, legal action | `blocked` | Future orders re-evaluate; no silent reuse. |

Consent is not bundled with checkout terms. If future proof intake opens, the consent record must name category, jurisdiction, proof type, purpose, retention class, export/deletion path, and whether recipient verification differs from ordering-customer verification. Until those decisions are signed, checkout returns `restriction.proof_required_disabled`.

### Fraud, Abuse, Merchant Appeal, And False-Positive Controls

| Signal | Threshold | Action | Owner |
|---|---|---|---|
| Jurisdiction probing | More than 10 state/address changes against carts containing a non-`none` category within 1 hour for the same account/device hash | Rate-limit restriction evaluations for that actor for 15 minutes, emit abuse signal, keep checkout blocked | Trust/safety with checkout owner |
| Repeated restricted checkout attempts | More than 5 blocked checkout confirms for the same customer hash/category in 1 hour | Return same block code, suppress repeated support prompts, emit abuse signal | Checkout owner |
| SKU relisting/category gaming | Merchant submits 3 rejected appeals or relists same product fingerprint into a non-restricted category within 30 days | Lock merchant listing edits for that product fingerprint pending platform catalog review | Catalog moderation |
| Staff anomaly | Same actor attempts self-review, second approval, or more than 5 high-risk classification/publish changes in 1 hour | Deny action, step-up, alert compliance, require second reviewer | Compliance admin |
| Future document hash reuse | Same proof hash appears across more than 2 unrelated customer hashes in 30 days | Revoke pending approvals, route to trust/safety, no automatic customer accusation | DPO and trust/safety |
| Rider bypass | Offline or stale delivery completion attempt for restricted snapshot | Deny queue, emit `restriction.delivery_completion_denied.v1`, require supervisor case | Operations |

Merchant appeal workflow for false positives:

| State | Actor | Transition and SLA | Safe fields |
|---|---|---|---|
| `submitted` | Merchant/operator | Created from restricted listing summary with reason and product evidence; acknowledged immediately | Listing ID, category, safe reason, evidence refs. |
| `triage` | Support/catalog | Triage within 1 business day; route to catalog or legal | No raw legal memo or customer proof. |
| `more_info_requested` | Support/catalog | Merchant may attach product evidence; no sale while pending | Safe upload refs only. |
| `catalog_review` | Platform moderator | Decide classification correction or legal escalation within 3 business days | Product/category facts only. |
| `legal_escalation` | Legal/compliance | Required for any category downgrade involving regulated category ambiguity | Safe memo ref, no raw legal text in operator view. |
| `approved_classification_change` | Platform moderator | Emits classification event and projection rebuild; checkout remains blocked until projection/evaluator agree | Audit ID and source version. |
| `rejected` | Platform moderator/legal | Merchant sees safe reason and next allowed action; repeated rejects count toward abuse controls | Safe reason only. |

### Checkout, Order, Picker, And Rider Interaction Contract

- Cart preview and checkout confirm must evaluate V2-046 after loading canonical product/listing identity and before payment authorization, stock reservation finalization, fulfillment visibility, substitution eligibility, or rider assignment.
- A blocked V2-046 line cannot be converted into an order line. The customer may remove the line and re-preview; the server does not silently drop restricted items during confirm.
- Checkout confirm must revalidate category, classification source version, state, legal source bundle, proof policy, store licence, delivery window, quantity cap, price/tax/inventory snapshot, and audit write in one server-owned transaction or saga step. Any mismatch returns `restriction.rule_changed` or a more specific fail-closed code.
- Search, PDP, cart cache, feature flags, picker payloads, rider cards, or client state cannot authorize sale. They may only display safe hidden/blocked state from the last server decision.
- Future restricted order snapshots must include category code, rule version, source bundle ID, proof policy ID if any, licence ID if any, consent ID if any, delivery check state if any, `restriction_decision.decision_id`, and `restricted_sale_audit.audit_id` before fulfillment visibility.
- Picker offline clients must not enqueue restricted substitutions. Rider offline clients must not enqueue restricted delivery completion. The server response for stale/offline attempts is `409 restriction.fresh_server_authorization_required` with `queue_allowed=false`.

### Support, Admin, Runbooks, And Safe Debug Fields

Support and operator views are for explanation and recovery, not legal override.

| Workflow | States | Owner | SLA and escalation | Allowed debug fields |
|---|---|---|---|---|
| Customer checkout blocked inquiry | `opened`, `explained`, `escalated_catalog`, `closed` | Support lead | First response within 1 business day; escalate to catalog if product appears incorrectly classified | Request ID, cart ID, category code, block code, state code, projection version, decision ID. |
| Merchant false-positive appeal | Listed in appeal workflow above | Catalog moderation | Triage within 1 business day; catalog decision within 3 business days; legal escalation as needed | Listing/product IDs, category, source version, safe reason, appeal refs. |
| Legal rule publish denial | `draft_denied`, `legal_missing`, `dpo_missing`, `ops_missing`, `release_missing`, `closed` | Legal/compliance | Same business day for production-blocking publish attempts | Rule ID, category, state, block code, missing gate list, source bundle status. |
| Audit write failure | `detected`, `emergency_blocked`, `repairing`, `verified`, `closed` | SRE and compliance | P0 immediate page; keep affected category blocked until verification command passes | Operation, tenant hash, category, failure stage, request ID, no raw payload. |
| Search projection lag | `detected`, `rebuild_started`, `verified`, `closed` | Search owner | P1 page if >120 seconds for 5 minutes | Listing ID, category, source version, projection version, lag seconds. |

Runbooks:

| Alert | First action | Required verification | Abort/rollback condition |
|---|---|---|---|
| `RestrictedCheckoutAllowedWhileDisabled` | Disable sale/proof flags, emergency-block all non-`none` categories, page checkout/legal/SRE | `restrictionctl checkout smoke --fixture restricted_cart_default_block` returns `order_created=false blocked_lines=1` | Any confirmed order containing non-`none` category while sale disabled. |
| `RestrictedOrderLineMissingAudit` | Hide affected order from fulfillment, create compliance incident | `restrictionctl audit verify --order <order_id>` returns `missing_sale_audit_count=0` after repair | Missing audit cannot be reconstructed from immutable decision snapshot. |
| `RestrictionAuditWriteFailure` | Stop checkout confirm for affected category/tenant, keep cart preview blocked | `restrictionctl audit verify --since <timestamp>` returns `missing_decision_count=0` | Any ongoing write failure after 5 minutes. |
| `RestrictionSearchProjectionLag` | Rebuild affected projections and force hidden fallback | `restrictionctl projections verify --category <code>` returns `visible_non_none_count=0` | Lag persists above 120 seconds for 15 minutes. |
| `RestrictionFlagBypassAttempt` | Reset flag, audit actor, notify release owner | `restrictionctl flags verify --invariants restricted_sku` returns `bypass_count=0` | Repeated attempt by same actor or automation. |

### Rollout, Canary, Synthetic Guards, And Rollback Evidence

Prevention rollout requires signed evidence from these approver roles: commerce platform owner, legal/compliance owner, DPO, operations owner, support lead, SRE/on-call owner, QA lead, and release manager. Evidence artifacts are: migration dry-run output, seed scan output, OpenAPI fixture results, event schema registration proof, RLS negative-test output, canary dashboard link, rollback drill output, support runbook acknowledgement, and production flag snapshot.

Rollout stages:

1. `stage_0_ci`: schema, seed, synthetic-promotion, OpenAPI, event, and RLS tests pass in CI.
2. `stage_1_staging`: synthetic non-production allow fixtures are allowed only in staging and must prove production-promotion denial.
3. `stage_2_shadow`: production evaluator runs in shadow for selected tenants with no customer exposure; every non-`none` decision must be hidden/blocked.
4. `stage_3_canary`: enable prevention behavior for one pilot tenant/outlet or 5% of eligible traffic, whichever is smaller, with sale flags disabled.
5. `stage_4_general_prevention`: expand only after 24 hours with zero P0 alerts, zero synthetic promotion violations, p95 evaluator latency <= 150 ms, projection lag under 120 seconds, and support SLA breach rate <= 5%.

Abort thresholds: any restricted checkout allowed while disabled, any created order from a blocked fixture, any synthetic fixture in production, any audit write failure on checkout/publish, projection lag above 120 seconds for 15 minutes, or false-positive approved appeal rate above 20% for a category during canary.

Required guard commands are implementation deliverables:

```text
restrictionctl seed-scan --environment production --deny-synthetic --deny-sale-allowed
expected: exit=0 synthetic_non_production_count=0 sale_allowed_non_none_count=0 invalid_default_count=0

restrictionctl flags verify --invariants restricted_sku
expected: exit=0 sale_flags_disabled=true proof_flags_disabled=true enforcement_required=true bypass_count=0

restrictionctl checkout smoke --fixture restricted_cart_default_block
expected: exit=0 order_created=false blocked_lines=1 block_code=restriction.category_disabled

restrictionctl projections verify --all-non-none
expected: exit=0 visible_non_none_count=0 stale_projection_count=0

restrictionctl rollback drill --scope restricted_sku_prevention
expected: exit=0 sale_flags_disabled=true hidden_projection_forced=true checkout_blocks_non_none=true audit_preserved=true
```

Rollback steps must store evidence in the release record: command, timestamp, actor, request ID, exit code, summarized counts, and dashboard snapshot. Rollback never deletes `restriction_decision` or `restricted_sale_audit`; it disables sale/proof/evidence flags, forces hidden projections, blocks checkout for non-`none`, pauses proof/licence/evidence intake, rebuilds search projections, and verifies no restricted order is fulfillment-visible.

### Deterministic Tests And Acceptance Criteria

The old checklist remains descriptive; these acceptance criteria are the pass/fail contract.

| ID | Fixture or test | Expected result |
|---|---|---|
| AC-001 | Run category seed migration with required category list | Only `none` has `allow_no_controls`, visible, allowed; all other categories are hidden and blocked. |
| AC-002 | Attempt production seed with `synthetic_non_production=true` | Migration fails and emits `restriction.synthetic_fixture_promotion_denied.v1`. |
| AC-003 | Attempt non-`none` sale-enabled production jurisdiction rule without signed legal/DPO/ops/release gates | `POST /rules/publish` returns `422 restriction.production_sale_blocked`; no rule published. |
| AC-004 | Evaluate `restricted_cart_default_block` with one `alcohol_beer` line | `200 decision=blocked`, line block `restriction.category_disabled`, `order_created=false`, decision row written. |
| AC-005 | Simulate audit write failure during checkout confirm | API returns `503 restriction.audit_required`; no payment capture, order, reservation finalization, or fulfillment visibility. |
| AC-006 | Iterate all state/territory fixture codes with non-`none` category and no source bundle | Every evaluation blocks with legal-source/category-disabled code; no allow snapshot. |
| AC-007 | Unknown or stale state lookup | `restriction.state_undetermined`; no legal-rule fallback to allow. |
| AC-008 | Local overlay more restrictive than state rule | More restrictive result wins. |
| AC-009 | Local overlay less restrictive without explicit signed bundle | Less restrictive result is ignored; evaluation blocks. |
| AC-010 | Direct PDP for hidden restricted listing | Safe unavailable response; no legal internals, proof fields, or raw category explanation. |
| AC-011 | Search projection for restricted listing | Projection writes `visibility_mode=hidden`; V2-018 visible non-`none` count remains zero. |
| AC-012 | Picker unrestricted-to-restricted substitution | `decision=denied`, `block_code=restriction.substitution_denied`, `queue_allowed=false`, event emitted. |
| AC-013 | Picker offline restricted substitution queue attempt | `409 restriction.fresh_server_authorization_required`, no queued action. |
| AC-014 | Rider restricted delivery completion in prevention mode | `decision=denied`, `queue_allowed=false`, event emitted, no delivered state. |
| AC-015 | Rider offline restricted completion queue attempt | `409 restriction.fresh_server_authorization_required`, no queued action. |
| AC-016 | Tenant actor attempts to clear restricted classification to `none` | `422 restriction.tenant_clearance_denied`; audit row written. |
| AC-017 | Cross-tenant support read of blocked-order summary | `403 restriction.permission_denied`; no row data returned. |
| AC-018 | Generated client contract test for every route above | Request/response fixtures compile and match exact status, schema, and problem code. |
| AC-019 | Event schema test for each listed event | V2-051 schema validation passes and banned sensitive fields are rejected. |
| AC-020 | Alert drill for each P0/P1 alert | Runbook verification command returns expected output and evidence artifact is stored. |
| AC-021 | Canary abort simulation for synthetic promotion, audit failure, and projection lag | Release automation aborts and rollback evidence is recorded. |
| AC-022 | Merchant appeal approved classification change | Emits classification event, increments source version, rebuilds projection, and does not enable sale. |

### BLOCKED DECISIONS

These decisions block production restricted-SKU sale enablement. They do not block implementation of the prevention-only default-deny system above.

| Owner | Required decision | Engineering gate |
|---|---|---|
| Founder/legal/product | Which restricted categories, if any, may ever be sold by Zapna, and in which rollout order | No `sale_enabled_limited` production rule, proof prompt, or customer verification path may ship. |
| Legal/compliance | Current legal source bundle for each category, state/territory, district/local overlay, licence type, delivery window, and quantity cap | Rule publish API must continue denying allow rules with `restriction.legal_source_missing` or `restriction.production_sale_blocked`. |
| DPO/legal | Exact proof fields, accepted proof types, consent copy, retention class, export/erasure/legal-hold handling, and case-bound access model | Proof intake, prescription intake, delivery evidence upload, OCR, and document review remain disabled. |
| Operations/support | Staffing model, support queue ownership, proof/licence review SLA, rider refusal/RTO/restock/disposal SOP, and training signoff for live restricted sale | Restricted order fulfillment visibility and rider verification remain disabled. |
| Legal/DPO/operations | Whether delivery recipient may differ from ordering customer and whether rider may capture any proof image | Delivery proof image ref remains prohibited and rider completion remains fail-closed. |
| Geodata/platform owner | Canonical jurisdiction code table and local overlay source used by production checkout | Production sale enablement cannot rely on the fixture code set alone; unknown jurisdiction continues to block. |
| Release manager/SRE/QA | Production rollout cohort, abort thresholds, rollback ownership, evidence retention path, and go/no-go checklist for a future sale package | Prevention can roll out only with sale disabled; production sale remains gated. |

## Open Questions

Open questions below block production sale enablement only. They do not block implementation of the default-deny prevention system.

| Question | Owner | Default |
|---|---|---|
| Which restricted categories, if any, are approved for sale? | Founder/legal/product | None. Sale disabled. |
| Which jurisdictions and local overlays are approved? | Legal/operations | None. Rules block. |
| What current legal sources support each rule? | Legal | No legal source bundle. Rules block. |
| What proof types and fields may be accepted? | Legal/DPO | Proof intake disabled. |
| May recipient differ from ordering customer? | Legal/operations | Restricted delivery disabled. |
| May rider capture proof image? | Legal/DPO/operations | Image capture disabled. |
| What retention class applies? | DPO/legal | Production proof/sale gated. |
| Who staffs review and support? | Ops/support | Proof review and sale disabled. |

## Definition Of Done

- Migrations, APIs, jobs, event fixtures, generated clients, permissions, tests, metrics, alerts, dashboards, and rollback scripts for the prevention/blocking scope are implemented.
- Unit, integration, E2E, contract, permission, migration, observability, and rollback tests pass for default-deny behavior.
- Staging verifies search hiding, direct PDP unavailable state, checkout hard block, picker substitution denial, rider completion denial, admin publish denial, audit, and rollback.
- Production prevention rollout has evidence that restricted sale flags are disabled, non-`none` categories are hidden and blocked, and no sale-allowed legal source bundles exist.
- Production sale enablement remains deferred until separate signed legal, operations, DPO/privacy, retention, support, SRE, QA, and release evidence exists.
