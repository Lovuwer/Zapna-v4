# Open Questions And Production Gates

> **Current status: lean MVP gate tracker.**
>
> After the 2026-06-23 merge, this file should track only gates that materially
> affect the lean MVP: tenant isolation/RLS, upload safety, AI Mapping live
> provider approval, AI Mapping cost caps, PII/prompt scrubbing, basic support
> coverage, release/rollback evidence, and app/account ownership when mobile
> release is in scope.
>
> Deferred product gates for paid checkout, Razorpay live production traffic, tax
> invoice/IRP, wallet, subscriptions, tipping, surge, ONDC, 3PL, delivery,
> picker/rider apps, cold-chain, multi-outlet routing, and Tally writeback are
> parking-lot gates. They must not block the lean BYO/import/AI-mapping/catalog/
> discovery/QR MVP unless a later accepted spec explicitly reopens them.

Generated: 2026-06-13 by autonomous unblock pass.

This is a support checklist for open-question and production-gate tracking only. It does not mark any numbered implementation spec production-ready, authorize engineering start, or resolve gate ownership/evidence requirements outside the owning specs.

Most previous support-level open questions listed here are no longer standalone implementation blockers. They have been converted into production enablement gates, while blocker-level gaps in numbered implementation specs and shared foundations remain blocking until closed by their owners.

## True Production Gates

Each row below is an external production gate. This support checklist names the owner role and closure evidence required to unblock production enablement, but it does not supply named owners, approval artifacts, credentials, contracts, rosters, or production evidence.

| Gate | Required owner role | Required decision/evidence to close |
| --- | --- | --- |
| Live tax, invoice, credit-note, wallet, tipping, surge, and restricted-SKU behavior | Legal, finance, GST, and CA approval authority | Signed approval record or tracked decision naming launch scope, tax/invoice/credit-note treatment, wallet/tipping/surge rules, restricted-SKU policy, and effective date. |
| Customer access/export, erasure, tenant export, audit retention, and real-data production workflows | DPO, privacy, or compliance owner | Approved DPDP workflow, retention and legal-hold policy, audit/export/erasure procedure, and production readiness signoff. |
| Razorpay and other provider credentials, contracts, merchant-account setup, webhook secrets, Route/settlement/reconciliation, and `razorpay_production_evidence_manifest` | Payments/provider operations owner plus finance/reconciliation owner | Active provider contracts or merchant accounts, credential custody decision, webhook secret management record, settlement mapping, reconciliation signoff, and validated production evidence manifest. |
| Apple/Google app-store account ownership, privacy labels/data safety forms, closed testing, review, and release approval | Mobile release owner plus privacy/legal approver | Account ownership confirmation, completed privacy labels/data safety forms, closed-test evidence, review result, and release approval. |
| Support staffing, escalation authority, paid-order recovery authority, and operating-hours decision | Support operations owner | Staffing roster, escalation policy, paid-order recovery authority, and operating-hours decision. |
| Merchant hardware/device availability and outlet SOP approval | Merchant operations owner | Hardware/device availability checklist and approved outlet SOP. |
| TallyConnector local-agent writeback lane | Product, Integrations, Security, Finance/GST/Legal, SRE, Support, and Notifications owners | Fork license/provenance/security review, signed installer/SBOM/checksum/rollback MSI, tenant consent, loopback-only proof, exact transaction type approval, duplicate-write tests, notification template approval, dashboard/alert/DLQ/manual-reconciliation runbook, and kill-switch drill evidence. |

## GATE-023 Production Evidence Docket Requirements

The production gates stay missing_evidence until each owner workstream supplies a source artifact or approved source-system link. Each docket entry must include owner_role, named_owner, decision_required, acceptable_evidence, artifact_path_or_link, approval_scope, effective_date_or_approval_date, expiry_or_review_date, and verification_command. A shared dossier can support more than one production gate only when it has gate-labeled subsections, per-production-gate applicability, and source-artifact verification. Public legal, IAM, or production-readiness guidance may provide context, but it cannot substitute for internal product, privacy, compliance, finance, support, merchant-operations, release, or production-readiness approvals.

| Workstream | owner_role | named_owner | artifact_path_or_link | approval_scope | expiry_or_review_date | verification_command |
| --- | --- | --- | --- | --- | --- | --- |
| Tax, invoice, credit-note, wallet, tipping, surge, and restricted SKU | Legal, finance, GST, and CA approval authority | missing_evidence | missing_evidence | Launch scope, tax/invoice/credit-note treatment, wallet/tipping/surge rules, restricted-SKU policy, and effective date remain missing_evidence. | missing_evidence | Verify the signed approval record or tracked decision exists and names owner, scope, effective date, and review or expiry date. |
| Customer access/export, erasure, tenant export, audit retention, legal hold, and real-data workflows | DPO, privacy, or compliance owner | missing_evidence | missing_evidence | Approved DPDP workflow, retention/legal-hold policy, audit/export/erasure procedure, and production readiness signoff remain missing_evidence. | missing_evidence | Verify approved privacy/compliance workflow and production signoff artifacts exist and cover launch scope. |
| Provider credentials, contracts, linked accounts, webhooks, settlement, and reconciliation | Payments/provider operations owner plus finance/reconciliation owner | missing_evidence | missing_evidence | Provider contracts or merchant accounts, credential custody, webhook-secret management, settlement mapping, and reconciliation readiness remain missing_evidence. | missing_evidence | Verify provider account/contract evidence, custody records, webhook-secret management records, settlement mapping, and reconciliation signoff exist without copied secret values. |
| App-store account ownership, privacy labels/data safety, closed testing, review, and release | Mobile release owner plus privacy/legal approver | missing_evidence | missing_evidence | Apple/Google account ownership, privacy labels or data-safety forms, closed testing, review result, and release approval remain missing_evidence. | missing_evidence | Verify app-store account evidence, completed privacy/data-safety records, closed-test evidence, review result, and release approval exist. |
| Support staffing, escalation, paid-order recovery, and operating hours | Support operations owner | missing_evidence | missing_evidence | Staffing roster, escalation authority, paid-order recovery authority, and operating-hours decision remain missing_evidence. | missing_evidence | Verify roster, escalation authority, paid-order recovery authorization, and operating-hours decision artifacts exist. |
| Merchant hardware/device availability and outlet SOP readiness | Merchant operations owner | missing_evidence | missing_evidence | Hardware/device availability checklist and outlet SOP approval remain missing_evidence. | missing_evidence | Verify hardware/device availability and outlet SOP approval artifacts exist and name scope, owner, date, and review date. |
| TallyConnector local-agent writeback | Product, Integrations, Security, Finance/GST/Legal, SRE, Support, and Notifications owners | missing_evidence | missing_evidence | Fork review, signed installer, tenant consent, loopback proof, exact transaction type approval, duplicate-write recovery, V2-011 templates, dashboard/alerts, support runbook, rollback MSI, and kill-switch drill evidence remain missing_evidence. | missing_evidence | Verify approved artifacts exist and show default-off flags, tenant scope, loopback-only access, idempotent command ledger, safe notifications, manual reconciliation, and emergency pause drill output. |

Credential, provider, and webhook evidence must record custody, account, contract, and secret-management artifacts without copying secret values into specs, dockets, or result files. Provider contracts, merchant accounts, settlement mapping, and reconciliation signoff are separate required artifacts.

## Resolved For Implementation

BYO-ERP is Phase 1 core under assisted import, AI proposal mapping, deterministic validation, human review, canonical Zapna backend, and read-only reconciliation. Direct public ERP access, live ERP checkout authority, and writeback are forbidden.

V2-065 records an accepted local/default-off narrow Tally local-agent writeback lane only. It does not resolve or close the Phase 1 BYO-ERP forbiddances in V2-032 through V2-037, and production writeback remains blocked until the V2-065 gate row above has approved evidence.
