spec_id: V2-035
title: V2-035: Phase 1 Gemini-Assisted Mapping Suggestions
status: Multi-supermarket taxonomy amendment pending implementation
updated_at: 2026-08-03

# V2-035: Phase 1 Gemini-Assisted Mapping Suggestions

## Status

This is the Phase 1 mapping-suggestion contract for independent supermarket
tenants, each with exactly one outlet. It narrows AI mapping to advisory
suggestions over V2-033 staged stock-sheet samples.

Gemini output is never source of truth. Operator/backend approval through V2-025 is the only path to publish catalog, price, or stock changes.

## Purpose

Help operators map messy stock-sheet columns and product text into Zapna fields faster:

```text
staged source columns and sample rows
-> deterministic suggestions
-> optional Gemini structured suggestions
-> operator edit/approval
-> V2-025 validated publish
```

V2-035 stores suggestions, confidence, reasons, and review state. It does not apply changes to V2-024 and does not call AI from checkout, catalog reads, order creation, picker, rider, or customer flows.

## Phase 1 Scope

- Suggest source-column mappings for product name, SKU/item code, optional
  barcode/PLU, brand, category, fixed pack, UOM, MRP, selling price, integer
  pack stock, tax hints, active marker, and image reference.
- Use distinct approved mapping profiles for ordinary-stock and fresh-produce
  templates. Fresh-produce MRP may be absent; selling price and fixed pack may
  not.
- Suggest normalized display names, categories, UOM/pack extraction, and suspicious-row flags.
- Run deterministic rules first; call Gemini only when the mapping provider
  guard and provider boundary allow it.
- Use structured JSON output and reject malformed, free-form, schema-drifted, prompt-injected, or unknown-field responses.
- Store every suggestion as editable proposal data linked to `parse_run_id` and `staged_row_id`/column refs.
- Require operator/backend approval before a mapping profile or row decision can publish.

## Out Of Scope

- AI direct publish, autonomous agent execution, RAG/web browsing, vector search, provider tool writes, direct provider calls outside the approved backend boundary, catalog writes, stock writes, checkout authority, payment/order/refund behavior, POS writeback, connector marketplace, Frappe, ERPNext, POSNext, generic BYO ERP platform, live Tally, ODBC, or local-agent integration.
- Heavy eval platform, provider marketplace, drift/remap platform, or broad AI governance beyond this pilot boundary.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-033 | Provides scrubbed sample snapshots and staged row refs. |
| V2-025 | Owns operator approval and publish pipeline. |
| V2-024 | Provides allowed target fields and canonical constraints. |
| V2-004 | Jobs, idempotency, API envelope, tenant/outlet context. |
| V2-026 | Capabilities for suggestion generation, review, approval, rollback. |
| V2-050 | OpenAPI and generated clients. |
| Domain guards | Mapping/Gemini provider enablement and emergency stop are owned by V2-035/import flow. |

External docs checked on 2026-07-04:

- Gemini structured output docs: https://ai.google.dev/gemini-api/docs/structured-output

## Core Data Model

### `mapping_run`

| Field | Notes |
|---|---|
| `mapping_run_id` | Stable id. |
| `store_id`, `outlet_id` | Required scope. |
| `parse_run_id` | V2-033 source. |
| `state` | State machine below. |
| `input_snapshot_hash` | Hash of scrubbed sample input. |
| `deterministic_rules_version` | Version used before AI. |
| `provider_kind` | `none`, `fake`, `gemini_api`, or `vertex_gemini`; never a credential value. |
| `model_id` | Present only when Gemini is used. |
| `response_schema_version` | Expected structured output schema. |
| `created_by_actor_id` | Operator or backend worker. |

### `mapping_suggestion`

| Field | Notes |
|---|---|
| `suggestion_id` | Stable id. |
| `mapping_run_id` | Parent run. |
| `suggestion_type` | `column_mapping`, `row_warning`, `display_name`, `category`, `pack_uom`. |
| `source_ref` | Source column or staged-row ref. |
| `target_field` | One allowed V2-024/V2-025 target field. |
| `suggested_value` | Suggested normalized value or transform id. |
| `confidence` | 0-100 integer. |
| `reason_code` | Stable safe reason. |
| `status` | `suggested`, `accepted`, `edited`, `rejected`, `expired`. |
| `reviewed_by_actor_id` | Required for accepted/edited/rejected. |

### `mapping_profile`

| Field | Notes |
|---|---|
| `mapping_profile_id` | Approved profile id. |
| `store_id`, `outlet_id` | Required scope. |
| `parse_run_id` | Source run. |
| `profile_version` | Incrementing version. |
| `field_map_json` | Approved field-to-target mapping. |
| `created_from_run_id` | Mapping run evidence. |
| `approved_by_actor_id` | Authenticated human operator; backend validation is not approval. |
| `state` | `candidate`, `approved`, `active`, `superseded`, `revoked`. |

## API Contract

All mutating APIs require `Idempotency-Key`.

| Route | Method | Purpose |
|---|---|---|
| `/v1/mapping/runs` | `POST` | Create deterministic and optional Gemini mapping run under `mapping.run.create`. |
| `/v1/mapping/runs/{mapping_run_id}` | `GET` | Fetch scoped run summary and state under `mapping.run.read`. |
| `/v1/mapping/runs/{mapping_run_id}/suggestions` | `GET` | Page safe suggestions under `mapping.run.read`. |
| `/v1/mapping/suggestions/{suggestion_id}/decision` | `POST` | Accept, edit, or reject one suggestion under `mapping.suggestion.review`. |
| `/v1/mapping/runs/{mapping_run_id}/profiles` | `POST` | Create approved candidate profile under `mapping.profile.create`. |
| `/v1/mapping/profiles/{mapping_profile_id}/activate` | `POST` | Activate a reviewed profile under the V2-026 `mapping_profile_activate` protected action and `mapping.profile.activate`. |
| `/v1/mapping/profiles/{mapping_profile_id}/revoke` | `POST` | Revoke an active profile under the V2-026 `mapping_profile_revoke` protected action and `mapping.profile.revoke`. |
| `/v1/internal/mapping/profiles/{mapping_profile_id}` | `GET` | V2-025 service identity reads approved active profile under `mapping.profile.read`. |

### Stable Problem Codes

- `mapping.parse_run_not_staged`
- `mapping.provider_disabled`
- `mapping.provider_unavailable`
- `mapping.structured_output_invalid`
- `mapping.prompt_injection_detected`
- `mapping.target_field_not_allowed`
- `mapping.required_field_missing`
- `mapping.approval_required`
- `mapping.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Owner | Generate suggestions, review, approve, activate, revoke. |
| Operator | Generate suggestions, edit/accept/reject, propose profile. |
| Backend validator | Reject unsafe output and create deterministic warnings. |
| AI mapping worker | Calls approved Gemini boundary only when enabled. |
| Import publish worker | Reads active approved profile; never calls AI. |

Every route uses server-loaded tenant/store/outlet/run/profile ownership,
expected version for mutations, V2-004 idempotency, and immutable audit. The
routine create/review/profile-candidate routes use a current paired staff
session and their exact capabilities. Activate/revoke are the registered
high-risk V2-026 actions with target-bound fresh staff proof. Cross-tenant,
service-actor mutation, stale profile/snapshot, provider worker, and AI-direct
activation fail closed.

## Mapping Guards

| Guard | Default | Effect |
|---|---|---|
| `mapping.suggestions.enabled` | Off | Enables mapping run creation. |
| `mapping.gemini.enabled` | Off | Enables Gemini calls through approved backend boundary. |
| `mapping.profile.activation.enabled` | Off | Enables active mapping profile creation. |
| `mapping.emergency_stop` | Off | Stops new runs and activation while preserving review reads and rollback. |

Mapping guards must not bypass schema validation, prompt-injection checks,
tenant/outlet scope, human approval, audit, or V2-025 validation.

## State Machine

### Mapping Run

```text
created
-> deterministic_suggested
-> provider_pending
-> provider_suggested
-> review_ready
```

Terminal states:

```text
failed_schema
failed_provider
rejected_suspicious
cancelled
expired
```

### Mapping Profile

```text
candidate
-> approved
-> active
-> superseded
```

Exception states:

```text
revoked
expired
```

No state writes canonical catalog or stock records.

## Thought Experiments

- Gemini maps MRP as selling price: deterministic validators flag MRP/selling-price ambiguity; operator must edit or reject before profile activation.
- Gemini maps `Dove 100g` to wrong unit or category: suggestion remains editable; V2-025 validates accepted values and can block the row.
- Prompt-injection appears in a column name or item name: provider call is blocked or response rejected; run state becomes `rejected_suspicious`.
- Operator rejects half the suggestions: rejected suggestions stay out of the active profile; V2-025 validates only approved mappings and rows.
- Gemini returns prose instead of JSON: response is rejected with `mapping.structured_output_invalid`; no suggestion is accepted from it.
- Mapping guard disables Gemini during incident: deterministic suggestions and manual review can continue if `mapping.suggestions.enabled` remains on; no live provider calls occur.
- Customer orders while mapping is under review: checkout uses already published V2-024 data; pending suggestions are invisible.

## Verification Evidence

Implementation must record:

- Exact commands and exit codes for schema validation, fake provider, Gemini-disabled, prompt-injection, malformed JSON, unknown target field, low confidence, and profile activation tests.
- Golden input snapshot hashes, response schema version, deterministic rules version, and suggestion counts.
- Negative tests proving AI cannot publish, cannot call write tools, cannot access raw uploads or customer/order/payment/staff data, and cannot bypass V2-025 approval.
- RLS/cross-tenant denial tests and idempotency replay tests for run creation, suggestion decisions, and profile activation.
- Safe logging evidence: no raw prompts, raw provider responses, raw source rows, PII, object keys, or signed URLs.

## Definition Of Done

- Deterministic and optional Gemini suggestions are stored as proposal data only.
- Active mapping profiles require operator/backend approval, schema validation, and audit.
- V2-025 consumes approved profiles without AI calls.
- AI output cannot write catalog, price, stock, checkout, order, payment, or fulfillment records.
- Mapping guards can stop new provider calls and activation without hiding existing review evidence or recovery paths.

## V2-074 Versioned Master-Taxonomy Amendment

Every mapping run records V2-024's `taxonomy_version` and `taxonomy_sha256`.
Deterministic rules and Gemini receive only the `mapping_active=true`
categories from that immutable two-level snapshot and may return only their
canonical IDs; free-form category names are advisory text and cannot be
accepted as IDs. The provider receives that active subset and scrubbed samples
only, never tenant data outside the run.

V2-025 approval revalidates the snapshot hash and current active IDs under the
same tenant transaction. A changed, stale, inactive, unknown, or level-invalid
category fails closed with `mapping.taxonomy_snapshot_stale`. No mapping path
creates or mutates master categories. Implementation is pending; E2E evidence
must include deterministic/Gemini output, stale-snapshot rejection, idempotency,
RLS, prompt-injection rejection, PII-redacted observability, and V2-050 receipt.

High-confidence suggestions may be bulk-selected for review, but one
authenticated operator approval is still required before V2-025 apply. Provider
credentials are obtained at execution time through the approved Google Cloud
CLI/secret path (API key or Vertex ADC as supported by the implemented
provider), never committed, printed, copied into evidence, or exposed to the
dashboard. A contract-faithful fake proves repository behavior when credentials
are unavailable; the real Gemini smoke remains an external/milestone gate and
may report `EXTERNAL_E2E_BLOCKED` without reopening repository-complete code.
