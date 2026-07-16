spec_id: V2-032
title: V2-032: Phase 1 Source-Of-Truth Guardrail Reference
status: Rewritten for one-supermarket Phase 1 reset
delivery_status: IMPLEMENTED_MERGED_REVIEW_REFRESH_REQUIRED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
updated_at: 2026-07-04

# V2-032: Phase 1 Source-Of-Truth Guardrail Reference

## Status

This is a guardrail/reference spec for the one-supermarket Phase 1 reset. It is not a generic BYO ERP platform, connector registry, adapter certification system, or live integration foundation.

The legacy filename includes external-system-of-record language. Phase 1 must not implement that behavior. In Phase 1, uploaded stock data is import evidence. After approval and publish, Zapna is the online source of truth.

## Purpose

Define the authority boundary across the stock-import-to-publish lane:

```text
stock sheet evidence
-> staged rows
-> Gemini/deterministic suggestions
-> operator/backend approval
-> Zapna published catalog and stock
-> customer checkout
```

This spec prevents old platform scope from leaking back into Phase 1.

## Phase 1 Scope

- Document source-of-truth rules for V2-029, V2-033, V2-035, V2-025, and V2-024.
- Require checkout to use Zapna published catalog and stock only.
- Require Gemini suggestions to remain proposal-only.
- Require source files and staged rows to remain evidence until approved apply.
- Define safe guardrail states and failure behavior for pending imports, paused imports, and published records.
- Provide reference checks for reviewers and implementation agents.

## Out Of Scope

- Generic BYO ERP platform, connector marketplace, adapter registry, source certification platform, live POS/ERP transport, live Tally, ODBC, local-agent integration, public ERP endpoints, POS writeback, voucher push, ERP stock mutation, Frappe, ERPNext, POSNext, customer checkout dependency on POS data, AI direct publish, or Phase 2 POS adapter implementation.

## Dependencies And Foundation

| Dependency | Guardrail |
|---|---|
| V2-029 | Uploads are file evidence only until clean and consumed by parser. |
| V2-033 | Parser stages rows only; no external system becomes authoritative. |
| V2-035 | Gemini/deterministic suggestions are advisory only. |
| V2-025 | Approval and apply are the publish gate. |
| V2-024 | Published Zapna catalog/stock is online commerce authority. |
| V2-004 | Tenant/outlet context, idempotency, audit, API envelope. |
| V2-026 | Role/capability enforcement. |
| V2-050 | Stable route contracts and generated clients. |
| Domain guards | Import/publish pause controls stop new unsafe actions without weakening security or hiding recovery views. |

## Core Data Model

V2-032 owns no heavy product tables. It may define tiny reference/audit records if implementation needs a guardrail check.

### `source_truth_guardrail_event`

| Field | Notes |
|---|---|
| `event_id` | Stable id. |
| `store_id`, `outlet_id` | Required scope. |
| `source_spec` | V2-029, V2-033, V2-035, V2-025, or V2-024. |
| `guardrail_code` | Stable code, such as `checkout_uses_published_catalog`. |
| `result` | `passed`, `blocked`, `warned`. |
| `safe_ref` | Import/upload/listing/order reference without raw data. |
| `created_at` | Timestamp. |

### Authority States

| State | Meaning |
|---|---|
| `source_evidence_uploaded` | V2-029 has a stock sheet, but it is not parsed authority. |
| `source_evidence_staged` | V2-033 staged rows exist, but they are not customer-visible. |
| `mapping_suggested` | V2-035 suggestions exist, but they are not publish authority. |
| `publish_review_pending` | V2-025 has preview/row decisions in progress. |
| `publish_approved_not_applied` | Approval exists, but customer-visible catalog is unchanged. |
| `zapna_published_authority` | V2-024 records are published and used for checkout. |
| `import_paused` | New import actions are stopped; existing published records remain readable. |

## API Or Route Contract

V2-032 should not add product workflow APIs unless implementation needs a diagnostics endpoint. If added, keep it read-only.

| Route | Method | Purpose |
|---|---|---|
| `/v1/internal/source-truth/guardrails/check` | `POST` | Internal assertion endpoint for tests/workers to verify a proposed action respects authority rules. |
| `/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}` | `GET` | Case-bound safe diagnostic summary. |

### Stable Guardrail Codes

- `guardrail.source_file_not_checkout_authority`
- `guardrail.staged_row_not_checkout_authority`
- `guardrail.ai_not_publish_authority`
- `guardrail.approval_required_before_apply`
- `guardrail.published_catalog_required_for_checkout`
- `guardrail.pending_import_invisible_to_customer`
- `guardrail.phase2_pos_not_phase1_blocker`
- `guardrail.domain_guard_cannot_weaken_security`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Implementation worker | Use guardrail checks in tests and unsafe-action assertions. |
| Reviewer | Use this spec to block scope leaks in rewritten specs. |
| Operator | Sees safe import/publish state, not raw guardrail internals. |
| Support | Reads case-bound safe diagnostics. |
| Security/admin | Reviews guardrail violations and emergency pause events. |

## Source-Truth Guards

| Guard | Default | Effect |
|---|---|---|
| `source_truth.guardrail_checks.enabled` | On in tests/staging | Enables explicit guardrail assertion checks. |
| `source_truth.import_emergency_pause` | Off | Stops new upload/parse/map/approve/apply actions through downstream guards. |
| `source_truth.diagnostics.enabled` | Off | Enables case-bound safe diagnostics. |

Domain guards cannot enable live POS authority, AI publish authority, POS
writeback, direct ERP access, or bypass auth/RLS/audit/idempotency.

## State Machine

```text
source_evidence_uploaded
-> source_evidence_staged
-> mapping_suggested
-> publish_review_pending
-> publish_approved_not_applied
-> zapna_published_authority
```

Overlay state:

```text
import_paused
```

`import_paused` blocks new import actions but does not hide already published catalog, existing orders, audit, support diagnostics, or repair paths.

## Thought Experiments

- Customer places an order while a new stock import is reviewed: checkout reads the last `zapna_published_authority` catalog/stock, not pending staged rows.
- Gemini maps a product wrong: suggestion remains `mapping_suggested`; no publish occurs until V2-025 approval and V2-024 apply.
- Operator rejects half the rows: rejected evidence never reaches `zapna_published_authority`.
- Published stock says four units, customer orders five: V2-024/V2-003 reject or cap from Zapna stock; POS data is not queried.
- Search returns stale data: checkout revalidates V2-024 published records and rejects hidden/out-of-stock/stale listings.
- Phase 2 POS writeback fails after Zapna order succeeds: Phase 1 order and catalog authority remain Zapna; POS failure is not a Phase 1 blocker.
- A spec reintroduces live POS checkout, connector marketplace, or local-agent work: reviewer blocks it as outside Phase 1.
- Feature flag disabled during incident: new unsafe import/publish/order actions stop, but existing orders and support recovery remain visible.

## Verification Evidence

Implementation and review must record:

- Commands and exit codes for guardrail tests or spec checks.
- Evidence that checkout/order creation uses V2-024 published records only.
- Evidence that V2-029/V2-033/V2-035 records cannot publish without V2-025.
- Evidence that emergency pause blocks new unsafe actions while preserving reads, audit, support, and repair paths.
- Reviewer checklist confirming no forbidden Phase 1 scope appears in rewritten specs.

## Definition Of Done

- The stock-import-to-publish specs clearly state the authority progression.
- V2-032 does not define a generic BYO ERP platform, live POS integration, local-agent path, adapter marketplace, or writeback behavior.
- Pending uploads, staged rows, and AI suggestions are never customer checkout authority.
- V2-025 approval and V2-024 apply are required before online catalog/stock changes.
- Phase 2 POS adapter/writeback remains deferred and cannot block Phase 1 customer ordering.
