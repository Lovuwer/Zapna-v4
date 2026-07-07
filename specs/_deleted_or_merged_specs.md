# Deleted or Merged Specs

Updated: 2026-06-23.

## Current Non-Destructive Disposition

This cleanup is a merge, not a file deletion pass. Numbered specs remain in the
repository as historical references unless a human later chooses to physically
archive them. Active implementation follows `specs/_mvp_merged_spec_set.md` and
the current lean section of `specs/_implementation_order.md`.

The legacy GATE-022 prose below is retained as historical context only. It is
not an MVP product gate and must not block the lean BYO/import/AI-mapping/
catalog/discovery/QR implementation path.

| Spec or doc | Current action | Destination | Reason |
|---|---|---|---|
| V2-006 | MERGE | V2-017 / `_mvp_merged_spec_set.md` | Keep only lightweight onboarding readiness. |
| V2-007 | MERGE | V2-023 | Keep thin smoke/fixture path; drop all-spec harness pressure. |
| V2-011 | MERGE | Auth/support MVP docs | Keep stubs/OTP/pending feed; defer provider matrix. |
| V2-021 | MERGE | V2-017 / V2-030 | Keep tenant seed and handoff only. |
| V2-022 | SPLIT | V2-035 plus future Magic List | AI provider boundary supports mapping; customer Magic List deferred. |
| V2-030 | MERGE | V2-013 / V2-026 | Keep minimal admin controls, not platform console sprawl. |
| V2-036 | MERGE | BYO lane | Keep report-only reconciliation; no broad sync engine. |
| V2-041 | MERGE | Customer/app text baseline | Keep en-IN strings and future-locale hooks only. |
| V2-042 | MERGE | Support MVP docs | Keep local tickets; defer Freshdesk/provider sync. |
| V2-043 | MERGE | Auth/QR/BYO risk hooks | Keep shadow/rate hooks only. |
| V2-046 | MERGE | Catalog guardrails | Keep prevention-only defaults; restricted sale deferred. |
| V2-049 | MERGE | Platform/provider caps | Keep simple caps for AI/SMS/maps; no metering platform. |
| V2-054 | SPLIT | V2-023 | Backup/restore proof only; warm standby deferred. |
| V2-055 | MERGE/DEFER | Auth hardening | Keep later account-safety note; not MVP blocker. |
| V2-057 | MERGE | Catalog/admin | Keep spot count/approved adjustment only. |
| V2-059 | MERGE/DEFER | Future ordering | Ambient substitution note later; cold-chain deferred. |
| V2-061 | MERGE/DEFER | Admin/compliance note | Standard tenant export later; full export deferred. |
| V2-062 | MERGE/DEFER | Catalog foundation | Preserve `outlet_id`; live multi-outlet routing deferred. |
| V2-002 | DEFER | Future ERP | Native bridge is not MVP. |
| V2-003 | DEFER | Phase 2 commerce | Ordering/reservation later. |
| V2-005 | DEFER | Future realtime | Polling first. |
| V2-008 | ARCHIVE | Future POS | POSNext runtime is not active. |
| V2-009 | DEFER | Future hardware | Store-edge/hardware gateway later. |
| V2-012 | REACTIVATED/GATED | Commerce payments | Razorpay payment contract is active only behind dependency and production evidence gates. |
| V2-015 | DEFER | Future logistics | Rider app later. |
| V2-016 | DEFER | Future fulfillment | Picker/WMS flow later. |
| V2-019 | DEFER | Future logistics | 3PL later. |
| V2-020 | MERGE TOMBSTONE | V2-011 | Standalone Mailgun remains closed. |
| V2-027 | DEFER | Future compliance | Production erasure/export later. |
| V2-028 | DEFER | Future logistics | Delivery promises/dispatch later. |
| V2-031 | ARCHIVE | Future ONDC | ONDC not MVP. |
| V2-034 | DEFER | Future ERP | Local ERP/POS agent later. |
| V2-038 | DEFER | Phase 2 commerce | Returns/RTO later. |
| V2-039 | DEFER | Phase 2 commerce | Promotions/coupons later. |
| V2-040 | DEFER | Phase 2 tax | GST invoice/IRP later. |
| V2-044 | DEFER | Future finance | Wallet/loyalty later. |
| V2-045 | DEFER | Future commerce | Subscriptions later. |
| V2-047 | DEFER | Future analytics | Reorder hints later. |
| V2-053 | DEFER | Future compliance | Customer export later. |
| V2-056 | DEFER | Future tax | GST migration automation later. |
| V2-058 | DEFER | Future logistics | Rider tipping later. |
| V2-060 | DEFER/ARCHIVE | Future pricing | Surge pricing not MVP. |
| V2-063 | DEFER | Future fulfillment | Overnight prep/cold staging later. |
| V2-065 | DEFER | Future ERP writeback | Tally writeback exception only if reopened. |
| `_v2_readiness_review_checklist.md` | MERGE/RETIRE AS GATE | `_mvp_merged_spec_set.md` | Generated all-spec readiness is not an MVP blocker. |
| `operator_dashboard_remaining_gates.md` | DEFER | Future V2-013 rewrite | Heavy live-ops gates are not needed for the lean operator view. |

## Historical Tombstone Text

Metadata status: generation date, reviewer, and approval authority for these delete, merge, and defer decisions are BLOCKED DECISION items. Required owner role: spec governance or release approval authority, with a delegated reviewer where the approval process requires one. Required evidence to close: dated generation artifact or changelog entry, reviewer identity or role, and approval record naming the authority for each delete, merge, or defer decision. These values are not present in this tombstone or its repair packet. This file is a tombstone index only and is not approval to implement, delete, or defer work outside the owning approval process.

GATE-022 evidence docket policy: no generation date, reviewer, approval authority, or row approval scope may be inferred from this file. A closing evidence docket must use the canonical governance evidence fields: owner_role, named_owner, decision_required, acceptable_evidence, artifact_path_or_link, approval_scope, expiry_or_review_date, and verification_command. Until a dated source artifact or approved source-system link supplies those values, each field remains missing_evidence and this tombstone remains blocked. Public legal, IAM, or production-readiness guidance may provide context, but it cannot substitute for internal spec-governance or release approval evidence.

Shared governance dossiers may support this tombstone only when they include a GATE-022-labeled subsection, row-level applicability for every delete, merge, or defer row, explicit source-artifact verification, and the approval scope for each row. Rows overlapping wallet, restricted-SKU, surge, or tenant-export launch scope require an independent spec-governance approval rationale or a mapped reference to the relevant GATE-023 production owner decision. A production approval can support launch readiness, but it does not replace row-level tombstone approval.

| Old Spec | Action | New Destination | Reason |
|---|---|---|---|
| `specs/00-INDEX.md` | DELETE | `None` | Old index replaced by report/matrix/implementation order. |
| `specs/20-mailgun-email.md` | MERGE | `specs/V2-020-mailgun-email-channel-merged-into-notifications.md` | Merged into production rewrite system; no standalone implementation. |
| `specs/go-core-rollout-evidence-matrix.md` | MERGE | `specs/_implementation_order.md` | Merged into production rewrite system; no standalone implementation. |
| `specs/31-ondc-seller-app.md` | FULL_REWRITE + DEFER | `specs/V2-031-ondc-seller-app-np-msn.md` | Not pilot-essential or legally/commercially gated. |
| `specs/34-erp-connector-agent-on-prem.md` | FULL_REWRITE + DEFER | `specs/V2-034-erp-connector-agent-on-prem-byo-erp-sub-project-c-deferred-past-v1.md` | Not pilot-essential or legally/commercially gated. |
| `specs/44-wallet-and-loyalty-credits.md` | FULL_REWRITE + DEFER | `specs/V2-044-customer-wallet-loyalty-credits-and-refund-to-wallet.md` | Not pilot-essential or legally/commercially gated. |
| `specs/45-subscription-recurring-orders.md` | FULL_REWRITE + DEFER | `specs/V2-045-subscription-orders-daily-milk-weekly-basket-monthly-pantry.md` | Not pilot-essential or legally/commercially gated. |
| `specs/46-age-gating-and-restricted-skus.md` | FULL_REWRITE + DEFER | `specs/V2-046-age-gating-restricted-skus-and-state-wise-sale-rules.md` | Not pilot-essential or legally/commercially gated. |
| `specs/54-multi-region-disaster-recovery.md` | FULL_REWRITE + DEFER | `specs/V2-054-multi-region-disaster-recovery-mumbai-primary-hyderabad-warm-standby.md` | Not pilot-essential or legally/commercially gated. |
| `specs/60-surge-pricing-engine.md` | FULL_REWRITE + DEFER | `specs/V2-060-surge-pricing-engine.md` | Not pilot-essential or legally/commercially gated. |
| `specs/61-tenant-data-export-portability.md` | FULL_REWRITE + DEFER | `specs/V2-061-tenant-data-export-and-portability.md` | Not pilot-essential or legally/commercially gated. |
| `specs/63-overnight-prep-and-cold-staging.md` | FULL_REWRITE + DEFER | `specs/V2-063-overnight-prep-and-cold-staging.md` | Not pilot-essential or legally/commercially gated. |
