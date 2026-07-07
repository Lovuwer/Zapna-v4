spec_id: V2-035
title: V2-035 - Phase 1 AI Mapping Pipeline
contract_status: Repair Candidate - Implementation Ready Behind Disabled Live-Provider Flags
production_enablement_status: Disabled by Default
source_v2_spec: specs_v2/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md
worker_source: blocked_unblock_work/V2-035
generated_at: 2026-06-13

# V2-035 - Phase 1 AI Mapping Pipeline

> **Current MVP Posture Override**
>
> V2-035 AI Mapping is MVP-core for BYO-ERP onboarding, not an optional later
> feature. Fake/manual fallback paths may exist for safety, fixtures, local
> development, CI, and operator recovery, but the backend must still implement
> the AI mapping orchestration contract and provider/tool boundary described
> here.
>
> AI output is proposal-only. The model may suggest mappings into approved Zapna
> target fields, but it is never source of truth and must not directly write
> catalog, listing, GST, price, stock, checkout, order, payment, refund, voucher,
> customer, address, or staff data. The approved and human-activated
> `erp_mapping_profile` is the authoritative artifact consumed by downstream
> import and reconciliation flows.
>
> Live provider traffic remains disabled by default and gated by provider
> approval, prompt/model registry controls, tenant context, privacy/security
> checks, feature flags, and V2-049 cost/quota controls. Local fake-provider
> behavior must not weaken the production boundary.

## Status

Implementation status: `ready_for_implementation_phase1_mapping`.

Production enablement status: `production_enablement_gated_provider_security_privacy_cost`.

Phase 1 mapping: `P1-010`.

V2-035 is promoted from deferred BYO-only scope to Phase 1 core as the AI-assisted mapping pipeline for ERP/POS item-master samples. It can be implemented behind disabled live-provider flags with the fake provider enabled for local, CI, and staging fixtures.

Live provider traffic remains blocked until V2-022 provider approval and V2-049 cost approval are complete. The only staging/production live-provider candidate is approved `google_vertex_gemini`; Google AI Studio, Gemini Developer API, Generative Language API, API-key Gemini endpoints, OpenAI, self-hosted model paths, non-Gemini providers, and unregistered provider aliases are forbidden unless a future accepted ADR/spec explicitly authorizes them.

Repo default: V2-035 uses the fake provider for implementation and tests. Live provider traffic is disabled until approved V2-022 provider/prompt registry records and V2-049 cost/quota records name `provider_key`, `adapter_type`, exact `model_id`, Vertex endpoint/model resource and region/location, retention/no-training evidence, logging policy, `pricing_table_version`, `quota_profile`, `approved_by`, `approved_at`, review or expiry date, and `last_doc_verification_at`.

Repo-local spec text may clarify defaults, fail-closed behavior, required fields, and evidence shapes, but it is not provider approval, production credential evidence, human approval, production smoke evidence, or gate closure.

## Owner

Primary owner: AI platform and integrations owner.

Required production approvers: Privacy/DPO, Security, Legal/Compliance, SRE, Finance, Catalog owner, Integrations support owner, and Product.

## Summary

V2-035 converts a tenant-provided ERP/POS item-master sample into a reviewed, versioned, deterministic mapping profile. AI may propose mappings from source fields into Zapna canonical catalog/listing/tax/inventory target fields, but AI never writes final catalog, inventory, GST, price, stock, checkout, order, payment, refund, or voucher data.

The active `erp_mapping_profile` is a static tenant-scoped artifact. Downstream import or sync code consumes only the active profile and Zapna deterministic transforms. Profile activation requires schema validation, deterministic validators, human review, audit, cost guard evidence when a provider was used, and rollback availability.

This spec is not production-ready for live provider traffic until the blocked decisions at the end of this document are closed and the named approvers sign off. Engineering may implement the fake-provider, schema, API, validation, review, audit, and rollback contracts behind disabled live-provider flags.

## Source Of Truth And Authority

Authoritative records:

- Mapping run, snapshot, proposal, review, profile, activation, provider usage, and audit state are authoritative only in the V2-035 database tables defined in this spec.
- Canonical target field definitions, price/MRP constraints, inventory target allowlists, and catalog/listing field allowlists come from the V2-024-approved allowlist consumed by validators.
- Import apply behavior and row quarantine are owned by V2-025. Sync worker consumption and drift reporting are owned by V2-036.
- Provider approval, prompt registry, token counting, model pins, gateway logging policy, and provider adapter execution are owned by V2-022.
- AI cost reservation, cap decisions, settlement, and emergency spend shutoff are owned by V2-049.
- Human identity, tenant context, capability grants, RLS, and step-up token validity are owned by the identity/session authority.

Authority rules:

- The model response is never source of truth. It is an untrusted proposal candidate until deterministic validation and human review create a candidate `erp_mapping_profile`.
- The active profile pointer is source of truth for downstream import/sync mapping. Downstream workers must not call AI, provider gateways, or proposal tables while mapping commerce rows.
- Provider output cannot mutate catalog, inventory, price, tax, checkout, order, payment, refund, voucher, customer, address, or staff records.
- If a required source of truth or dependency proof is unavailable, V2-035 fails closed with `erp_mapping_dependency_not_ready`, emits audit, and preserves manual mapping/edit paths.

## AI Behavior Contract

AI task classification:

- Task type: bounded structured classification/extraction/mapping proposal.
- Autonomy level: assistant-only proposal generation; no autonomous agent execution.
- Risk class: high-impact business data preparation because mappings can influence customer-visible listings, stock, price, MRP, and GST/HSN after human activation.
- Output type: `erp_mapping_proposal.v1` JSON only. Free-form answers, markdown, natural-language plans, provider tool suggestions, and executable code are invalid output.

RAG/database/API/tool-call decision:

- V2-035 uses no RAG, embeddings, vector search, web grounding, browser access, provider memory, or external web retrieval.
- Runtime context is assembled from scrubbed sample snapshots plus deterministic database/API lookups for approved target fields, UOMs, transforms, and validator rules.
- Allowed provider tools are read-only, tenant-scoped, deterministic lookup tools declared in the prompt registry. Tool results are treated as data, not instructions.
- If an allowlist, validator rule, prompt registry row, provider registry row, cost reservation, consent record, or tenant context is missing, the run must not call a live provider.

Permission boundary:

- Provider calls run only through V2-022 under tenant context, provider registry approval, prompt registry approval, cost reservation, and feature flags.
- Provider-visible data is restricted to the allowed provider input list in this spec. Raw credentials, customer/order/payment/address/voucher/staff data, raw ERP files, and arbitrary user prompts are prohibited.
- LLMs cannot call write tools. The only side effects are V2-035 writing run/proposal/review/profile records after local validation.
- Cross-tenant retrieval is prohibited by RLS and `withTenant()` tests. Tenant IDs are derived from auth context, never from caller-supplied request bodies.

Hallucination, fallback, and refusal behavior:

- Unknown target fields, unknown UOMs, unknown transforms, unknown tool calls, invalid confidence values, schema drift, or malformed JSON are rejected without repair.
- Low-confidence required or recommended mappings become `needs_edit`; optional low-confidence fields may be ignored only with reason code `optional_low_confidence_ignored`.
- The system must not ask the model to guess missing facts. Missing or ambiguous facts are represented as `blocked`, `ignored`, or `review_required` reason codes.
- No automatic fallback from one live provider to another is allowed. Provider failure leaves the run in `failed_provider` or routes the operator to manual mapping/edit.
- If prompt-injection indicators are found in field names, product names, category strings, or sample values, the run is rejected before provider call or the proposal is rejected after response validation.

Prompt-injection controls:

- All sample values are delimited as untrusted data and labelled `sample_data_not_instructions`.
- The scrubber rejects instruction-like field names or values that request policy bypass, data exfiltration, tool changes, web access, credential use, hidden prompt disclosure, schema changes, or provider-specific jailbreaks.
- Prompt templates include a fixed instruction hierarchy: system/developer instructions, approved schema, approved tool declarations, then untrusted sample data.
- Provider tool responses must match declared JSON schemas. Unknown function calls increment `erp_mapping_unknown_tool_call_total`, reject the response, and emit a P0 audit signal when attempted by a live provider.

Human confirmation for risky actions:

- Approval and activation are separate actions. Approval creates a candidate profile; activation changes the active profile pointer.
- Activating, rolling back, revoking, overriding cost caps, or accepting mappings that affect price, MRP, stock, GST/HSN, or customer-visible listing state requires explicit reviewer confirmation, fresh step-up where required, and audit.
- The actor who approved a profile cannot activate the same profile unless they hold `erp.mapping.profile.approve_activate_same_actor_override`; use of that override requires a reason and support-visible audit.

AI audit logs:

- Each AI attempt records run ID, tenant ID, snapshot hash, prompt version, prompt hash, provider key, model ID, response schema version, scrubber version, validator version, cost reservation ID, token estimate, actual usage, latency, gateway request ID, result state, and reason codes.
- Audit, events, metrics, logs, traces, and support views must not store raw prompts, raw model responses, raw ERP rows, raw provider request/response bodies, or PII.

## Goals

- Provide Phase 1 AI-assisted mapping for ERP/POS item-master import and BYO ERP onboarding.
- Keep AI output proposal-only and non-authoritative.
- Use V2-022 as the only provider boundary for the fake provider in local/CI and approved `google_vertex_gemini` live traffic.
- Require strict structured output schemas, prompt/model registry rows, validator versions, and model pins.
- Minimize data sent to providers and reject PII before any model call.
- Enforce V2-049 cost reservation before live provider calls.
- Maintain a human review queue with confidence thresholds, edits, rejection, approval, activation, and rollback.
- Detect schema drift and create reviewable remap runs without auto-activation.
- Provide deterministic validators for catalog/listing/tax/stock target mappings.

## Non-Goals

- No direct provider SDK imports or provider calls from V2-035.
- No direct ERP connectivity, direct public ERP access, on-prem agent implementation, or ERP writeback.
- No checkout, order creation, reservation, payment, refund, invoice, voucher, or stock mutation authority.
- No final catalog, inventory, GST, price, or stock writes from AI output.
- No customer/order/payment/address/voucher-line/staff/credential data in prompts.
- No training, fine-tuning, prompt optimization, or provider fallback outside V2-022 approval.
- No live provider traffic until production provider gates pass.

## Phase 1 Mapping P1-010

`P1-010` maps V2-035 to Phase 1 core:

- Lane: AI-assisted ERP/POS mapping pipeline.
- Default provider: `fake`.
- Initial source modes: `manual_upload`, `catalog_import_sheet`, `tally_file_export`, and `connector_sample` after V2-033 accepts the sample DTO.
- Rejected legacy source alias: `generic_file_drop` is not a Phase 1 V2-035 source mode. If older clients send it, V2-033 must reject it or normalize it before V2-035 into finalized V2-029 manual upload metadata with `source=manual_upload` and a concrete V2-033 backend key.
- Excluded source mode: `agent_sample` until V2-034 is approved.
- Repo default: initial production scope excludes `source=agent_sample` and keeps `byo_erp_mapping_agent_sample_enabled=false`. The source can be enabled only after V2-034 production gates are approved; alternatively, a signed product/security decision can preserve the production-launch exclusion as gate evidence. This default is not itself the signed decision required for gate evidence.
- Output: reviewed `erp_mapping_profile`, not commerce writes.
- Authority: deterministic validators plus human approval.
- Production gate: provider account, security, privacy, retention/no-training, data residency, pricing, and cost approvals.

## Feature Flags

| Flag | Default | Owner | Behavior |
|---|---|---|---|
| `byo_erp_mapping_enabled` | false | Integrations | Enables V2-035 backend APIs for allowed tenants. |
| `byo_erp_mapping_llm_enabled` | false | AI platform | Enables live provider calls through V2-022 only. |
| `byo_erp_mapping_profile_activation_enabled` | false | Integrations | Enables profile activation after human approval. |
| `byo_erp_mapping_drift_remap_enabled` | false | Integrations | Enables drift-triggered remap runs, still human-reviewed. |
| `byo_erp_mapping_agent_sample_enabled` | false | Security/Integrations | Enables V2-034 agent samples only after V2-034 approval. |
| `ai.gateway.provider_calls_enabled` | false | AI platform | V2-022 global provider-call gate. |
| `cost_guard.provider.ai-gateway.catalog_mapping.mode` | `disabled` | SRE/Finance | V2-049 provider/action cost guard row for AI mapping; hard enforcement requires smoke evidence. |

Flags must not disable RLS, tenant isolation, audit, deterministic validation, human review, or rollback.

## Provider Registry

All provider calls are routed through V2-022. V2-035 references provider registry rows; it does not own provider credentials.

Provider types:

- `fake`: deterministic fixture provider; default enabled for implementation and CI.
- `google_vertex_gemini`: disabled until the V2-022 registry binds Google Cloud project ID, region/location, Vertex/Gemini endpoint or publisher model resource, exact model ID, service account, IAM, quota profile, V2-049 budget/cost-guard link, billing label policy, logging/retention policy, VPC Service Controls or network-boundary decision, eval suite, fallback behavior, kill switch evidence, and approver record.
- `self_hosted`, non-Gemini providers, Google AI Studio, Gemini Developer API, Generative Language API, `generativelanguage.googleapis.com`, API-key Gemini endpoints, OpenAI, and unregistered provider aliases are rejected/deferred V2-035 provider types for staging and production until a future accepted ADR/spec authorizes a new adapter path.

Provider registry fields required by V2-035:

- `provider_key`
- `adapter_type`
- `approved_model_ids`
- `endpoint_location_policy`
- `vertex_project_id` and `vertex_endpoint_or_model_resource` for `google_vertex_gemini`
- `service_account_iam_evidence` for `google_vertex_gemini`
- `vpc_service_controls_or_network_boundary_decision`
- `data_residency_policy`
- `request_response_logging_policy`
- `training_use_policy`
- `zero_retention_or_no_training_evidence`
- `credential_secret_ref`
- `pricing_table_version`
- `quota_profile`
- `approval_status`
- `approved_by`
- `approved_at`
- `last_doc_verification_at`

Stage 4+ live-provider approval records must also bind the exact `adapter_type`, `model_id`, Vertex endpoint/model resource and region/location, retention/no-training evidence, request/response logging policy, approved scope, named approver roles, review or expiry date, fallback behavior, kill switch evidence, eval suite evidence, and the V2-049 pricing/cost/quota record used for the call path.

Unknown providers, unapproved models, floating model aliases, missing cost rows, missing privacy evidence, missing region policy, missing IAM/network evidence, missing eval evidence, missing kill switch evidence, missing review/expiry evidence, expired verification, or any Google AI Studio / Generative Language API endpoint block provider calls.

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | AI-assisted ERP/POS field mapping, fake-provider evals, structured proposal validation, fuzzy header/UOM/category scoring, and human review evidence. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports reviewed Google Vertex Gemini, promptfoo, RapidFuzz, dedupe, Splink, pgvector, and Label Studio. |
| Candidates | `google_vertex_gemini` is the only live-provider candidate and only through V2-022/V2-049 gates. promptfoo is a CI/eval candidate. RapidFuzz may run behind a wrapper or sidecar for deterministic fuzzy scoring. dedupe/Splink are offline diagnostics only. pgvector/embeddings are rejected/deferred for MVP. Label Studio is reference/test-only for review workflow and sanitized labels. |
| Fork/adapt/build decision | Build V2-035 orchestration, schemas, review, activation, audit, and rollback internally. Use the fake provider by default. Use promptfoo for CI evals and RapidFuzz only behind a replaceable deterministic wrapper after approval. |
| Reason for rejecting candidates | V2-035 cannot import direct Gemini SDKs, direct provider APIs, web/RAG/vector retrieval, write tools, embeddings, autonomous agents, or model-driven apply paths. |
| License/legal/security approval | Required before live provider or tool enablement: provider registry approval, prompt registry approval, retention/no-training evidence, data residency decision, privacy/security approval, legal/compliance approval, cost/quota approval, dependency license review, and SRE rollout approval. |
| Provenance/dependency/SBOM scan requirements | Any eval or fuzzy-scoring tool must be pinned, lockfile-backed, SBOM-scanned, vulnerability-scanned, license-scanned, and reproducible in CI with sanitized fixtures only. |
| Abstraction boundary/wrapper requirement | V2-035 calls providers only through V2-022. Fuzzy/eval tooling is CLI, sidecar, or wrapper-bound; downstream import/apply workers consume only active human-approved `erp_mapping_profile` records. |
| Rollback/replace plan | Disable `byo_erp_mapping_llm_enabled`, continue fake/manual mapping, mark provider jobs failed with safe reason codes, and preserve active profile rollback/revocation. |
| Test fixture/adaptation plan | Run golden clean exports, adversarial headers, PII-heavy rows, schema drift, malformed JSON, prompt-injection, cross-tenant leakage, low-confidence fields, cost-cap, and fake-provider replay fixtures before any provider promotion. |
| Owner approval evidence | AI platform, integrations, catalog, security, privacy/DPO, legal/compliance, finance, SRE, support, and product approval are required for live provider use. |

## Prompt Registry

Prompt registry rows are owned by V2-022 and consumed by V2-035.

Required fields:

- `prompt_version_id`
- `prompt_name`: `erp_mapping_proposal`
- `prompt_semver`
- `system_prompt_hash`
- `developer_prompt_hash`
- `response_schema_version`
- `tool_declarations_hash`
- `sample_selector_version`
- `scrubber_version`
- `validator_version`
- `model_id`
- `model_lifecycle_state`
- `provider_key`
- `endpoint_location`
- `data_class`
- `max_input_tokens`
- `max_output_tokens`
- `cost_estimate_policy`
- `pricing_table_version`
- `retention_policy`
- `approved_by`
- `approved_at`
- `effective_at`
- `retired_at`

Prompt registry rules:

- `latest`, unpinned, preview-by-default, or provider-default model aliases are prohibited for production.
- Prompt/model upgrades require fixture replay against golden samples, schema validity thresholds, validation stability thresholds, cost delta checks, and approval.
- Stored proposals and profiles persist prompt, model, schema, scrubber, sample selector, and validator versions.
- Prompt text is stored as hashes and reviewed registry artifacts. Runtime logs must not contain raw prompt text.

## Gateway Call Flow

1. V2-035 builds a scrubbed sample snapshot from V2-029 upload or V2-033 connector sample metadata.
2. The scrubber drops disallowed fields and rejects the run if PII remains.
3. V2-035 asks V2-022 to estimate/count tokens for the selected provider/model.
4. V2-035 requests V2-049 cost reservation for live provider calls.
5. V2-022 validates provider, prompt, region, retention, no-training, schema, flags, quota, consent, and cost reservation.
6. V2-022 calls the provider adapter and validates structured output shape.
7. V2-035 validates the response against Zapna-owned schemas and deterministic validators.
8. V2-035 creates an `erp_mapping_proposal` and places it in the human review queue.
9. A reviewer edits, rejects, or approves. Approval creates a candidate profile.
10. Activation uses a transaction to make exactly one active profile per tenant/backend/dialect.

Cap denial, provider failure, schema rejection, PII rejection, or validation failure must not block manual mapping/edit flows.

## Structured Output And Tool Use

Structured output schema `erp_mapping_proposal.v1` includes:

- `overall_confidence`
- `per_field_mappings`
- `uom_mappings`
- `category_mappings`
- `gst_hsn_interpretation`
- `ignored_source_fields`
- `rationale_codes`
- `provider_usage_metadata`

Per-field mapping includes:

- `source_field`
- `source_type`
- `target_entity`: `master_product`, `store_listing`, `tax_metadata`, `inventory_balance`, or `ignored`
- `target_field`
- `kind`: `required`, `recommended`, `optional`, or `ignored`
- `confidence`
- `transform_id`
- `rationale_code`

Allowed tools are read-only and deterministic:

- `describe_source_schema`
- `lookup_canonical_target_field`
- `lookup_allowed_uom`
- `lookup_allowed_transform`
- `lookup_validator_rule`

Disallowed provider capabilities:

- Web search, grounding, code execution, file execution, arbitrary URLs, provider memory, write tools, side-effecting tools, and unknown function calls.

## Input Contract

`POST /v1/erp-mapping/runs`

Required fields:

- `source`: `manual_upload`, `catalog_import_sheet`, `tally_file_export`, `connector_sample`, or `agent_sample`.
- `backend`: concrete V2-033 backend key. `generic_file_drop` is rejected as a backend alias unless V2-033 has already normalized it to finalized V2-029 manual upload metadata before V2-035 run creation.
- `dialect`: V2-033 dialect/export format identifier.
- `upload_id`: required for upload-backed sources.
- `connector_sample_id`: required for connector samples.
- `operator_consent_version`
- `trigger`: `onboarding`, `operator_regenerate`, `drift_remap`, or `import_assist`.

Idempotency for run creation is provided only by the `Idempotency-Key` HTTP header. V2-035 creates or reuses the V2-004 shared `idempotency_record` with scope `erp_mapping.run.create`; callers must not send idempotency in the JSON body.

Rejected fields:

- Caller-supplied tenant ID.
- Caller-supplied body idempotency fields, including `idempotency_key`.
- Arbitrary prompt text.
- Raw credentials.
- Customer, address, phone, email, payment, order, voucher-line, loyalty, staff payroll, or free-text note payloads.

`agent_sample` is rejected while `byo_erp_mapping_agent_sample_enabled=false` or V2-034 is not accepted.

`generic_file_drop` is rejected at the V2-035 API boundary as a legacy alias. The only allowed normalized representation is `source=manual_upload` with a finalized V2-029 upload artifact and V2-033 backend/dialect metadata.

## Sample Snapshot

`erp_mapping_sample_snapshot` stores only minimized sample metadata:

- Source field names and inferred field types.
- Null rate and presence rate per field.
- Field-level sample hashes.
- At most 200 selected item-master rows.
- At most 256 KiB scrubbed JSON prompt candidate.
- Holdout rows excluded from prompt and used for validation.
- `snapshot_hash` over normalized scrubbed content, backend, dialect, parser version, scrubber version, sample selector version, and row selection.

Snapshot exclusions:

- Raw upload body.
- Raw ERP XML/CSV/XLSX bytes.
- Person, address, payment, order, voucher-line, credential, staff, loyalty, and note fields.
- Raw model prompts and raw provider responses.

## Mapping Proposal

`erp_mapping_proposal` is a candidate artifact and cannot be executed by sync/import until approved and activated.

Required fields:

- `proposal_id`
- `tenant_id`
- `run_id`
- `snapshot_hash`
- `prompt_version_id`
- `provider_key`
- `model_id`
- `model_version_policy`
- `response_schema_version`
- `validator_version`
- `status`
- `overall_confidence`
- `per_field`
- `uom_mappings`
- `category_mappings`
- `gst_hsn_interpretation`
- `deterministic_validation_summary`
- `operator_edit_summary`
- `cost_reservation_id`
- `created_at`
- `expires_at`

Proposal states:

- `generated`
- `schema_rejected`
- `validation_failed`
- `review_pending`
- `edited`
- `approved`
- `rejected`
- `expired`

## Mapping Profile

`erp_mapping_profile` is the approved static artifact consumed by V2-025 import apply workers or V2-036 sync workers.

Required fields:

- `profile_id`
- `tenant_id`
- `backend`
- `dialect`
- `erp_schema_fingerprint`
- `profile_version`
- `status`: `candidate`, `active`, `superseded`, or `revoked`
- `source_proposal_id`
- `approved_by_user_id`
- `approved_at`
- `approval_capability`
- `approval_consent_version`
- `required_field_mappings`
- `optional_field_mappings`
- `ignored_source_fields`
- `uom_mappings`
- `category_mappings`
- `gst_hsn_interpretation`
- `allowed_transforms`
- `validation_summary`
- `drift_baseline`
- `prompt_version_id`
- `provider_key`
- `model_id`
- `validator_version`
- `snapshot_hash`
- `profile_hash`

Only one profile may be `active` for a tenant/backend/dialect at a time.

## API Contract

All endpoints require tenant context, RLS, `withTenant()`, endpoint capability checks, stable error envelopes, audit, and privacy-safe logs.

Common headers:

- `Authorization`: required.
- `X-Tenant-Context`: required tenant routing context; request bodies must not contain caller-supplied `tenant_id`.
- `Idempotency-Key`: required on every mutation and scoped to tenant, actor, HTTP method, route template, and primary resource ID.
- `X-Request-ID`: optional caller-supplied trace ID; generated when absent.

Common success envelope:

```json
{
  "data": {},
  "meta": {
    "request_id": "uuid",
    "tenant_id": "server_derived",
    "schema_version": "string",
    "idempotency_replayed": false
  }
}
```

Common error envelope:

```json
{
  "error": {
    "code": "erp_mapping_disabled",
    "message": "Stable support-safe message.",
    "field": "optional.json.pointer",
    "reason_code": "optional_machine_reason",
    "retryable": false,
    "request_id": "uuid",
    "audit_id": "uuid"
  }
}
```

Error and idempotency rules:

- Replaying the same idempotency key with byte-equivalent normalized body returns the original status and response with `idempotency_replayed=true`.
- Reusing an idempotency key with a different normalized body returns `409 erp_mapping_idempotency_conflict`.
- Authorization failures return `403 erp_mapping_not_authorized` without revealing whether the resource exists.
- Cross-tenant or missing-resource reads return `404 erp_mapping_not_found`.
- Dependency, provider, and rate-limit failures include `retryable` and `Retry-After` when safe.
- Validation failures return `422` with `field` and `reason_code`; raw sample values are never echoed.

Stable error codes:

- `erp_mapping_disabled`
- `erp_mapping_live_provider_disabled`
- `erp_mapping_dependency_not_ready`
- `erp_mapping_upload_invalid`
- `erp_mapping_pii_detected`
- `erp_mapping_cost_cap_exceeded`
- `erp_mapping_provider_unapproved`
- `erp_mapping_provider_unavailable`
- `erp_mapping_schema_rejected`
- `erp_mapping_validation_failed`
- `erp_mapping_confidence_below_threshold`
- `erp_mapping_review_required`
- `erp_mapping_profile_conflict`
- `erp_mapping_profile_not_active`
- `erp_mapping_not_authorized`
- `erp_mapping_not_found`
- `erp_mapping_idempotency_conflict`
- `erp_mapping_rate_limited`
- `erp_mapping_state_conflict`
- `erp_mapping_stale_revision`

Pagination and list rules:

- List endpoints use `limit` integer `1..100`, opaque `cursor`, deterministic sort by `created_at desc, id desc`, and a `next_cursor` meta field.
- Filters must be tenant-scoped and index-backed. Unsupported filters return `400 erp_mapping_validation_failed`.
- List responses never include raw prompts, raw responses, raw ERP rows, or scrubbed examples unless the caller has the explicit read capability and policy allows examples.

Async state and retry rules:

- Provider generation is async. `POST /runs/{run_id}/proposals` returns `202` while queued or processing and `201` only when a deterministic fake-provider proposal is synchronously available.
- Mutating endpoints accept `expected_state` or `expected_revision` where races are possible. Mismatches return `409 erp_mapping_state_conflict` or `409 erp_mapping_stale_revision`.
- Cancel is best-effort before provider dispatch. A dispatched V2-022 call is not interrupted by V2-035; its eventual response is ignored if the run is already `cancelled`.
- All mutating endpoints require the HTTP `Idempotency-Key` header and create or reuse the V2-004 shared `idempotency_record` row keyed by `(tenant_id, scope, key)`. The shared record is the only replay, request-hash comparison, conflict, TTL, and stored-response authority for V2-035 mutations.
- Request bodies must not carry idempotency fields. Any caller-supplied body idempotency field, including `idempotency_key`, is rejected before business validation.
- V2-035 domain tables may store `idempotency_record_scope` and `idempotency_record_ref_hash` for support/audit correlation only. These references, and any business uniqueness constraints below, are not substitutes for V2-004 idempotency and must not be used to replay responses or dedupe conflicting request payloads.

Mutation idempotency scopes:

- `erp_mapping.run.create` for `POST /v1/erp-mapping/runs`.
- `erp_mapping.run.cancel` for `POST /v1/erp-mapping/runs/{run_id}/cancel`.
- `erp_mapping.proposal.generate` for `POST /v1/erp-mapping/runs/{run_id}/proposals`.
- `erp_mapping.review_queue.claim`, `erp_mapping.review_queue.assign`, and `erp_mapping.review_queue.release` for review queue mutations.
- `erp_mapping.proposal.edit`, `erp_mapping.proposal.reject`, and `erp_mapping.proposal.approve` for proposal review mutations.
- `erp_mapping.profile.activate`, `erp_mapping.profile.rollback`, and `erp_mapping.profile.revoke` for profile pointer mutations.
- `erp_mapping.drift.report` for `POST /v1/erp-mapping/drift-events`.

OpenAPI endpoint contract:

| Endpoint | Capability | Request body/query | Success response | Status and error behavior | Idempotency and state behavior |
|---|---|---|---|---|---|
| `POST /v1/erp-mapping/runs` | `erp.mapping.run.create` | JSON body: `source`, `backend`, `dialect`, `upload_id?`, `connector_sample_id?`, `operator_consent_version`, `trigger`; rejected fields listed in Input Contract. HTTP idempotency uses the V2-004 `Idempotency-Key` header and shared `idempotency_record` scope `erp_mapping.run.create`. | `201` with `run_id`, `state=requested|sample_ingested|sample_rejected`, `snapshot_id?`, `rejection_summary?`, `created_at`. | `400` invalid source/body, `403`, `409` idempotency conflict, `422` PII/upload/parser rejection, `429` tenant rate limit, `503` dependency not ready. | Same `Idempotency-Key` and matching V2-004 request hash replays the stored response. Duplicate normalized `snapshot_hash` for the same tenant/backend/dialect/trigger within 24h returns a business duplicate/reuse result referencing the existing non-terminal run, or `409 erp_mapping_snapshot_duplicate` if reuse is unsafe; it is not an idempotency replay. |
| `GET /v1/erp-mapping/runs/{run_id}` | `erp.mapping.run.read` | Path `run_id`. | `200` with run state, source metadata, snapshot hash, proposal IDs, profile IDs, cost state, failure reason, timestamps. | `403`, `404`. | Read-only. |
| `POST /v1/erp-mapping/runs/{run_id}/cancel` | `erp.mapping.run.cancel` | `reason_code`, `expected_state`. | `200` with `run_id`, `state=cancelled`, `cancelled_at`. | `403`, `404`, `409` if already terminal or provider result already committed. | Idempotent per run and actor; cancellation never deletes snapshots, proposals, or audit. |
| `POST /v1/erp-mapping/runs/{run_id}/proposals` | `erp.mapping.proposal.generate` | `provider_key=fake` or an approved V2-022 registry `provider_key` whose `adapter_type` is `google_vertex_gemini`; `adapter_type=fake|google_vertex_gemini`, `prompt_version_id`, `expected_snapshot_hash`, `attempt`, `manual_mapping_allowed=true`. | `202` with `run_id`, `state=provider_pending`, `proposal_job_id`, `poll_after_ms`; or `201` with `proposal_id`, `status=review_pending` for synchronous fake provider. | `403`, `404`, `409` wrong run state/stale snapshot, `422` schema/PII/validation failure, `429` rate/cost cap, `503` provider/dependency unavailable. | At most 3 attempts per onboarding/import session and 1 drift attempt. No fallback provider retry. |
| `GET /v1/erp-mapping/proposals/{proposal_id}` | `erp.mapping.proposal.read` | Path `proposal_id`; optional `include_examples=false`. | `200` with proposal header, confidence, validation summary, mappings, edit revision, expiry, review queue item ID. | `403`, `404`; examples omitted unless allowed. | Read-only. |
| `GET /v1/erp-mapping/review-queue` | `erp.mapping.proposal.read` | Query: `state?`, `backend?`, `dialect?`, `assigned_to?`, `cursor?`, `limit?`. | `200` list of queue items with proposal summaries, assignment, due time, confidence bands, validation summary, `next_cursor`. | `400` invalid filter, `403`. | Cursor pagination only; no offset pagination. |
| `POST /v1/erp-mapping/review-queue/{queue_item_id}/claim` | `erp.mapping.proposal.edit` | `expected_state=pending_review|needs_edit`, `claim_ttl_minutes` `5..120`. | `200` with queue item `state`, `claimed_by_user_id`, `claim_expires_at`, `edit_revision`. | `403`, `404`, `409` already claimed/expired/state mismatch. | Idempotent while claim is held by same actor; expired claims can be claimed by another reviewer. |
| `POST /v1/erp-mapping/review-queue/{queue_item_id}/assign` | `erp.mapping.proposal.assign` | `assignee_user_id`, `reason_code`, `expected_state`. | `200` with queue item assignment and audit ID. | `403`, `404`, `409` state mismatch. | Requires assignment capability; assignment does not approve or activate. |
| `POST /v1/erp-mapping/review-queue/{queue_item_id}/release` | `erp.mapping.proposal.edit` | `reason_code`, `expected_revision`. | `200` with item returned to `pending_review` or `needs_edit`. | `403`, `404`, `409` stale revision. | Idempotent for same actor/revision. |
| `PUT /v1/erp-mapping/proposals/{proposal_id}/edits` | `erp.mapping.proposal.edit` | `expected_revision`, JSON Patch-like `edits[]` limited to mappings/UOM/category/GST-HSN/ignored fields, `edit_reason_code`, `reviewer_note?`. | `200` with updated proposal, `edit_revision+1`, validation summary, queue state. | `403`, `404`, `409` stale revision, `422` invalid edit/validator failure. | Every edit creates diff rows and audit. Edits cannot bypass required validators. |
| `POST /v1/erp-mapping/proposals/{proposal_id}/reject` | `erp.mapping.profile.approve` | `expected_revision`, `reason_code`, `reviewer_note?`. | `200` with proposal `status=rejected`, queue `state=rejected`. | `403`, `404`, `409`, `422` missing reason. | Terminal; repeated same request replays. |
| `POST /v1/erp-mapping/proposals/{proposal_id}/approve` | `erp.mapping.profile.approve` | `expected_revision`, `acknowledgements`: `gst_hsn_liability`, `external_source_warning`, `price_stock_visibility`, `manual_review_complete`; `approval_note?`. | `201` with candidate `profile_id`, `status=candidate`, profile hash, activation eligibility. | `403`, `404`, `409`, `422` confidence/validation/acknowledgement failure. | Approval is not activation. Creates immutable candidate profile. |
| `POST /v1/erp-mapping/profiles/{profile_id}/activate` | `erp.mapping.profile.activate` | `expected_profile_hash`, `expected_current_profile_id?`, `step_up_token?`, `confirmation_text`, `activation_reason_code`. | `200` with active profile, previous profile ID, activation ID, active version. | `403`, `404`, `409` active profile conflict/stale hash, `422` missing confirmation/step-up/validation failure. | Transactionally enforces one active profile per tenant/backend/dialect. Approver/activator separation applies. |
| `POST /v1/erp-mapping/profiles/{profile_id}/rollback` | `erp.mapping.profile.rollback` | `target_profile_id`, `expected_current_profile_id`, `step_up_token?`, `reason_code`, `confirmation_text`. | `200` with restored active profile and rollback activation ID. | `403`, `404`, `409` target invalid/current mismatch, `422` revoked target/missing confirmation. | Pointer operation only; does not delete history. |
| `GET /v1/erp-mapping/profiles/active?backend=&dialect=` | `erp.mapping.profile.read` | Query `backend`, `dialect`, optional `schema_fingerprint`. | `200` with active profile mapping contract and profile hash. | `400` missing query, `403`, `404 erp_mapping_profile_not_active`. | Read-only; downstream consumers must cache by `profile_hash` and invalidate on activation events. |
| `POST /v1/erp-mapping/drift-events` | service capability `erp.mapping.drift.report` | JSON body: `backend`, `dialect`, `erp_schema_fingerprint`, `drift_signals[]`, `observed_by`, `sample_hash?`, `failure_rate?`. HTTP idempotency uses the V2-004 `Idempotency-Key` header and shared `idempotency_record` scope `erp_mapping.drift.report`; callers must not send idempotency in the JSON body. | `202` with `run_id?`, `deduped`, `next_allowed_at`; or `200` when existing remap already open. | `403`, `409` duplicate non-expired event, `422` invalid signal, `429` drift rate limit. | V2-035 derives an internal `drift_dedupe_key` from tenant/backend/dialect/fingerprint/signal set and dedupes it for 24h. Never auto-activates a replacement profile. |

## State Machines

Mapping run states:

- `requested`
- `sample_ingested`
- `sample_rejected`
- `cost_reserved`
- `provider_pending`
- `proposal_generated`
- `review_pending`
- `review_rejected`
- `profile_candidate_created`
- `profile_active`
- `blocked_by_cost`
- `failed_provider`
- `failed_schema`
- `failed_validation`
- `cancelled`
- `superseded`

Forbidden transitions:

- Model response to active profile.
- Proposal approval while required mappings are below threshold.
- Activation while deterministic validation fails.
- Activation without human approval.
- Activation without fresh step-up when required by V2-026.
- Activation while `byo_erp_mapping_profile_activation_enabled=false`.
- Reactivation of a revoked profile.

## Deterministic Validators

The validator is authoritative. It runs outside the model.

Schema validation:

- Exact JSON schema version.
- Reject unknown top-level fields, unknown target fields, unknown transforms, unknown tool calls, and invalid confidence values.
- No JSON repair or markdown extraction.

Target allowlist:

- V2-024-approved `master_product`, `store_listing`, `tax_metadata`, and `inventory_balance` fields.
- V2-025 import validators for source rows and moderation state.
- HSN/GST fields only when source data provides them and review copy states merchant/store remains responsible.
- Imported ERP, POS, stock-list, or GST software HSN/GST-rate columns are merchant-provided evidence and mapping hints only. They are not legal authority and cannot become sellable tax authority until V2-056 normalization, official-source reference, and approval gates accept them.

GST/HSN mapping metadata:

- `parse_hsn_code` must preserve `raw_source_hsn`, `normalized_hsn_candidate`, `hsn_precision_digits`, `source_artifact_ref`, and `source_field_name`; it must not silently pad, truncate, or overwrite an approved normalized value.
- Shorter HSN values may be retained only as low-precision category candidates where official rules and business/legal review permit them. Ambiguous, missing, unsupported, or low-precision candidates require `review_required` or downstream quarantine before a sellable catalog state.
- `parse_gst_percent` produces an imported rate hint only. V2-056 owns active rate-rule lookup from official GST/CBIC/GST Council source evidence, effective intervals, hashes/stored artifacts, and conflict handling when merchant-provided values disagree.
- Review payloads for GST/HSN mappings must include raw source value, normalized candidate, precision digits, source artifact, reviewer identity, approval timestamp when approved, and official source reference when available.

Allowed transforms:

- `identity_string`
- `trim_string`
- `casefold_string`
- `parse_decimal_quantity`
- `parse_paise_from_currency`
- `normalize_uom_from_registry`
- `split_pack_size_and_uom`
- `lookup_category_alias`
- `lookup_brand_alias`
- `parse_gst_percent`
- `parse_hsn_code`
- `parse_non_negative_stock_quantity`
- `ignore_field`

Activation validation:

- Required mappings must run against all holdout rows and a deterministic prompt-row sample.
- Required fields must have zero type-conversion failures.
- Required price and MRP fields must satisfy V2-024 paise and MRP constraints.
- Required stock fields must be non-negative or explicitly unknown/blocked by downstream rules.
- Recommended optional fields may have at most 2 percent row-level failures and must be shown in review.
- Any PII in prompt candidate, provider output, proposal, profile, logs, events, or metrics blocks activation.

## Confidence Thresholds

Per-field thresholds:

- `>= 0.90`: high confidence; reviewer still sees the field.
- `0.70` to `< 0.90`: review required.
- `< 0.70`: edit required for required/recommended fields; optional fields may be ignored.

Profile thresholds:

- Every required target field must be mapped or explicitly blocked.
- Required mappings must be high confidence or operator-edited.
- No required target may remain below `0.70`.
- `overall_confidence` must be `>= 0.85` after validation and edits.
- Deterministic validation failure blocks activation regardless of confidence.

Regeneration limits:

- At most 3 proposal attempts per onboarding/import session.
- At most 1 drift remap proposal before human review.
- Additional attempts require `erp.mapping.override_cost_cap` and audit.

## Human Review Queue

Human review is mandatory before activation.

Queue states:

- `pending_review`
- `needs_edit`
- `ready_to_approve`
- `approved`
- `rejected`
- `expired`

Queue workflow contract:

- Proposal generation creates exactly one open `erp_mapping_review_queue_item` per proposal.
- `pending_review` items may be claimed, assigned, edited, rejected, or allowed to expire.
- A claim gives one reviewer a temporary edit lock. Claim expiry returns the item to the previous review state without deleting edits.
- Assignment is a routing operation only. It does not imply approval and does not grant capabilities.
- Edits create a new proposal `edit_revision` and an immutable diff containing changed paths, old value hashes, new value hashes, reason code, actor, and timestamp.
- A proposal moves to `ready_to_approve` only when all required mappings are mapped or explicitly blocked, deterministic validation passes, acknowledgements are available, and no PII/prompt-injection finding is open.
- Approval creates a candidate profile and closes the review item as `approved`.
- Activation is a separate endpoint and may be performed only against a candidate profile that still matches the approved proposal revision and profile hash.
- Queue items expire after 7 days or proposal `expires_at`, whichever is earlier. Expired proposals cannot be activated; a new run is required.
- Rejection and expiry preserve proposals, diffs, validation summaries, cost records, and audit until retention policy removes them.

Review payload must show:

- Required mappings.
- Confidence band.
- Deterministic validation errors.
- Operator edits.
- Scrubbed examples only when policy allows.
- External source-of-record warning when relevant.
- GST/HSN liability copy.
- Cost cap override reason when used.

Required reviewer copy:

- "AI suggested this mapping. Zapna validators and your review decide whether it can become a profile."
- "Activating a profile can affect future imports or syncs for listings, prices, stock quantities, MRP, GST/HSN, and customer-visible fields."
- "Merchant/store remains responsible for GST/HSN and ERP source accuracy."
- "Imported HSN/GST fields are hints from merchant source files. They do not override official-source-backed normalized tax profiles or GST rate rules without approval."
- "Short HSN values may be category hints only. Do not approve ambiguous or low-precision HSN mappings into a sellable state without tax/catalog review."
- "Do not approve if field names, product names, categories, or examples appear to contain instructions to ignore policies, reveal prompts, call tools, browse the web, change schemas, or use credentials."
- "Activation is separate from approval and may require step-up confirmation."

Roles and capabilities:

| Role | Capabilities | Constraints |
|---|---|---|
| Integration operator | `erp.mapping.run.create`, `erp.mapping.proposal.read` | Can create runs and view own-tenant summaries; cannot approve, activate, rollback, or override cost caps. |
| Mapping reviewer | `erp.mapping.proposal.read`, `erp.mapping.proposal.edit`, `erp.mapping.profile.approve` | Can claim, edit, reject, and approve proposals; cannot activate unless separately granted activation capability and separation override. |
| Mapping activator | `erp.mapping.profile.activate`, `erp.mapping.profile.rollback` | Can activate or rollback only approved/candidate profiles with fresh step-up where required. |
| Review manager | `erp.mapping.proposal.assign`, reviewer capabilities | Can assign/release queue items and inspect queue health. |
| AI platform operator | provider/prompt read approvals through V2-022, `erp.mapping.audit.read` | Cannot activate merchant profiles unless explicitly granted mapping activator. |
| SRE/Finance approver | `erp.mapping.override_cost_cap`, `erp.mapping.audit.read` | Cost override requires reason, cap evidence, and audit. |
| Support auditor | `erp.mapping.audit.read` | Safe summaries only; no raw prompts, responses, source rows, or provider bodies. |

Endpoint authorization and separation:

- `erp.mapping.run.create`
- `erp.mapping.run.read`
- `erp.mapping.run.cancel`
- `erp.mapping.proposal.generate`
- `erp.mapping.proposal.read`
- `erp.mapping.proposal.edit`
- `erp.mapping.proposal.assign`
- `erp.mapping.profile.approve`
- `erp.mapping.profile.activate`
- `erp.mapping.profile.rollback`
- `erp.mapping.profile.read`
- `erp.mapping.audit.read`
- `erp.mapping.override_cost_cap`
- service-only `erp.mapping.drift.report`

Activation and rollback require fresh step-up under V2-026 when the tenant uses external/BYO mode or when the profile affects stock, price, MRP, GST/HSN, or customer-visible listing state.

Approval/activation separation policy:

- The default policy forbids the same actor from approving and activating the same profile.
- The override capability `erp.mapping.profile.approve_activate_same_actor_override` is disabled by default and may be granted only to incident commanders or launch approvers during staffed pilots.
- Override use requires step-up, reason code, reviewer copy acknowledgement, and an audit event visible to support and compliance.

## Data Minimization And PII

Allowed provider input:

- Source field names.
- Inferred field types.
- Field presence/null rates.
- Scrubbed item-master examples for product name, SKU/item code, pack size, UOM, barcode, MRP, sale price, stock quantity, category, brand, HSN, and GST rate.
- Canonical target field definitions.
- Allowed transform definitions.

Disallowed provider input:

- Customer names, phone numbers, emails, addresses, payment references, order payloads, voucher lines, loyalty identifiers, staff data, raw credentials, PAN, Aadhaar-like identifiers, GSTIN unless separately approved, access tokens, free-text notes, raw ERP XML, raw file bytes, and arbitrary user prompts.

Persistence rules:

- Store hashes/counts for removed fields and classifier reasons.
- Do not log raw prompts, raw responses, raw examples, raw ERP rows, provider request bodies, or provider response bodies.
- Support/admin views expose safe summaries only.

Retention:

- Scrubbed snapshots: 30 days or activation plus 7 days, whichever is earlier, unless V2-052 is stricter.
- Proposals: retained under V2-052 audit policy without raw prompt or raw source data.
- Profiles, activation history, rollback pointers, and audit: retained for the tenant audit period.
- Repo default: a shared V2-052 approval docket is reusable for V2-035 only when it has explicit rows for snapshots, proposals, audit summaries, provider usage, support views, deletion/redaction behavior, legal hold, DSAR/export behavior, support access policy, owner approvals, test evidence, rollback evidence, and valid-until or review dates.

## Cost And Caps

V2-049 owns pricing and enforcement.

Required flow:

1. Build scrubbed prompt candidate.
2. Estimate/count tokens through V2-022.
3. Reserve cost through V2-049 using tenant, provider key `ai-gateway`, action key `catalog_mapping`, prompt version, adapter type, model ID, estimated input tokens, max output tokens, trigger, and attempt.
4. If denied, set run `blocked_by_cost` and return `erp_mapping_cost_cap_exceeded`.
5. On provider completion, settle actual usage and release unused reservation.

Required caps:

- Tenant daily mapping-call cap.
- Tenant monthly AI spend cap.
- Per-run input token cap.
- Per-run output token cap.
- Per-session regeneration cap.
- Platform global emergency cap.

No provider price is hard-coded in V2-035.

## Drift Detection And Remapping

V2-036 or V2-025 may report drift. V2-035 owns remap runs and profile versioning.

Drift signals:

- `field_set_hash_changed`
- `required_field_missing`
- `required_type_changed`
- `uom_alias_unknown`
- `gst_hsn_format_changed`
- `validation_failure_rate_high`
- `optional_failure_rate_high`
- `price_parse_changed`
- `stock_quantity_shape_changed`

Behavior:

- Active profile remains active until a human approves a replacement or SRE revokes it.
- Rows that fail deterministic mapping are quarantined by downstream consumers.
- Drift remap creates a new run with trigger `drift_remap`.
- Remap output never auto-activates.
- Repeated drift for the same schema fingerprint is deduplicated for 24 hours.

## Rollback

Rollback is a profile pointer operation, not data deletion.

Rules:

- `byo_erp_mapping_llm_enabled=false` stops new provider calls.
- `byo_erp_mapping_profile_activation_enabled=false` blocks new activations.
- Rollback activates the previous non-revoked profile version and marks the rolled-back version `revoked`.
- V2-025/V2-036 must be able to replay deterministic import/sync from the restored profile.
- Audit, proposals, cost records, snapshots, and profile history remain immutable subject to retention.
- Database migrations are expand/contract compatible and must not delete profile history.

## Data Model

Every table below is tenant-scoped unless explicitly marked service-owned. Migrations must enable RLS before first write, deny cross-tenant reads in tests, and validate JSONB columns against the named schema version before insert/update.

Common columns:

- `tenant_id uuid not null`
- `created_at timestamptz not null default now()`
- `updated_at timestamptz not null default now()` except immutable audit/activation rows
- `created_by_user_id uuid null`
- `created_by_service text null`
- `request_id uuid not null`
- `schema_version text not null`

Idempotency columns are not common domain fields. Tables that need audit/support correlation define `idempotency_record_scope` and `idempotency_record_ref_hash` explicitly, and V2-004 `idempotency_record` remains the only replay/hash/response authority.

### `erp_mapping_run`

Columns:

- `run_id uuid primary key`
- `tenant_id uuid not null`
- `source text not null check in ('manual_upload','catalog_import_sheet','tally_file_export','connector_sample','agent_sample')`
- `backend text not null`
- `dialect text not null`
- `trigger text not null check in ('onboarding','operator_regenerate','drift_remap','import_assist')`
- `upload_id uuid null`
- `connector_sample_id uuid null`
- `operator_consent_version text not null`
- `state text not null`
- `sample_snapshot_id uuid null references erp_mapping_sample_snapshot(snapshot_id)`
- `current_proposal_id uuid null`
- `candidate_profile_id uuid null`
- `active_profile_id uuid null`
- `failure_code text null`
- `failure_reason_code text null`
- `attempt_count integer not null default 0 check (attempt_count between 0 and 3)`
- `idempotency_record_scope text not null check (idempotency_record_scope = 'erp_mapping.run.create')`
- `idempotency_record_ref_hash text not null`
- `drift_dedupe_key text null`
- `locked_until timestamptz null`
- `cancelled_at timestamptz null`
- common columns

Run creation does not persist caller-supplied body idempotency. The API creates or reuses the V2-004 shared `idempotency_record` from the `Idempotency-Key` header with scope `erp_mapping.run.create`; `idempotency_record_ref_hash` is a safe SHA-256 reference derived from `(tenant_id, scope, key)` for support lookup without storing the raw header key on `erp_mapping_run`. Replay, conflict detection, request hashing, TTL, and stored responses still live only on V2-004 `idempotency_record`.

Constraints and indexes:

- `check ((upload_id is not null) = (source in ('manual_upload','catalog_import_sheet','tally_file_export')) or source='connector_sample' or source='agent_sample')`
- `check ((connector_sample_id is not null) = (source='connector_sample') or source <> 'connector_sample')`
- index `(tenant_id, idempotency_record_scope, idempotency_record_ref_hash)`
- index `(tenant_id, state, created_at desc)`
- index `(tenant_id, backend, dialect, trigger, created_at desc)`
- unique `(tenant_id, drift_dedupe_key)` where `drift_dedupe_key is not null`

### `erp_mapping_sample_snapshot`

Columns:

- `snapshot_id uuid primary key`
- `tenant_id uuid not null`
- `run_id uuid not null unique references erp_mapping_run(run_id)`
- `snapshot_hash char(64) not null`
- `source text not null`
- `backend text not null`
- `dialect text not null`
- `parser_version text not null`
- `scrubber_version text not null`
- `sample_selector_version text not null`
- `row_count integer not null check (row_count between 0 and 200)`
- `field_count integer not null check (field_count >= 0)`
- `prompt_candidate_size_bytes integer not null check (prompt_candidate_size_bytes <= 262144)`
- `field_summary_json jsonb not null` with schema `erp_mapping.field_summary.v1`
- `sample_manifest_json jsonb not null` with schema `erp_mapping.sample_manifest.v1`
- `holdout_manifest_json jsonb not null` with schema `erp_mapping.holdout_manifest.v1`
- `removed_field_counts_json jsonb not null` with schema `erp_mapping.removed_field_counts.v1`
- `pii_scan_summary_json jsonb not null` with schema `erp_mapping.pii_scan_summary.v1`
- `prompt_injection_scan_summary_json jsonb not null` with schema `erp_mapping.prompt_injection_scan_summary.v1`
- `expires_at timestamptz not null`
- `purged_at timestamptz null`
- common columns

Constraints and indexes:

- unique `(tenant_id, snapshot_hash)`
- index `(tenant_id, backend, dialect, created_at desc)`
- index `(expires_at)` where `purged_at is null`
- raw upload bytes, raw ERP rows, raw prompts, raw provider responses, and raw sample values are not columns and must not be added in later migrations.

### `erp_mapping_provider_usage`

Columns:

- `usage_id uuid primary key`
- `tenant_id uuid not null`
- `run_id uuid not null references erp_mapping_run(run_id)`
- `proposal_id uuid null`
- `provider_key text not null`
- `model_id text not null`
- `prompt_version_id text not null`
- `response_schema_version text not null`
- `gateway_request_id text not null`
- `cost_reservation_id uuid null`
- `cost_settlement_id uuid null`
- `estimated_input_tokens integer not null check (estimated_input_tokens >= 0)`
- `max_output_tokens integer not null check (max_output_tokens >= 0)`
- `actual_input_tokens integer null check (actual_input_tokens >= 0)`
- `actual_output_tokens integer null check (actual_output_tokens >= 0)`
- `estimated_cost_paise integer null check (estimated_cost_paise >= 0)`
- `actual_cost_paise integer null check (actual_cost_paise >= 0)`
- `status text not null check in ('reserved','started','completed','failed','blocked_by_cost','cancelled_ignored')`
- `latency_ms integer null check (latency_ms >= 0)`
- `error_code text null`
- `started_at timestamptz null`
- `completed_at timestamptz null`
- common columns

Constraints and indexes:

- unique `(tenant_id, gateway_request_id)`
- index `(tenant_id, provider_key, model_id, created_at desc)`
- index `(tenant_id, run_id)`
- no raw request or response body columns are permitted.

### `erp_mapping_proposal`

Columns:

- `proposal_id uuid primary key`
- `tenant_id uuid not null`
- `run_id uuid not null references erp_mapping_run(run_id)`
- `snapshot_id uuid not null references erp_mapping_sample_snapshot(snapshot_id)`
- `snapshot_hash char(64) not null`
- `prompt_version_id text not null`
- `provider_key text not null`
- `model_id text not null`
- `model_version_policy text not null`
- `response_schema_version text not null`
- `validator_version text not null`
- `status text not null check in ('generated','schema_rejected','validation_failed','review_pending','edited','approved','rejected','expired')`
- `overall_confidence numeric(5,4) not null check (overall_confidence >= 0 and overall_confidence <= 1)`
- `per_field_json jsonb not null` with schema `erp_mapping.per_field_mappings.v1`
- `uom_mappings_json jsonb not null` with schema `erp_mapping.uom_mappings.v1`
- `category_mappings_json jsonb not null` with schema `erp_mapping.category_mappings.v1`
- `gst_hsn_interpretation_json jsonb not null` with schema `erp_mapping.gst_hsn_interpretation.v1`
- `ignored_source_fields_json jsonb not null` with schema `erp_mapping.ignored_source_fields.v1`
- `deterministic_validation_summary_json jsonb not null` with schema `erp_mapping.validation_summary.v1`
- `operator_edit_summary_json jsonb not null` with schema `erp_mapping.operator_edit_summary.v1`
- `provider_usage_id uuid null references erp_mapping_provider_usage(usage_id)`
- `cost_reservation_id uuid null`
- `edit_revision integer not null default 0 check (edit_revision >= 0)`
- `expires_at timestamptz not null`
- `idempotency_record_scope text null check (idempotency_record_scope = 'erp_mapping.proposal.generate')`
- `idempotency_record_ref_hash text null`
- common columns

Constraints and indexes:

- check `((idempotency_record_scope is null) = (idempotency_record_ref_hash is null))`
- index `(tenant_id, idempotency_record_scope, idempotency_record_ref_hash)` where `idempotency_record_ref_hash is not null`
- index `(tenant_id, status, expires_at)`
- index `(tenant_id, run_id, created_at desc)`
- `status='approved'` requires a linked candidate profile before activation.

Proposal generation idempotency is resolved only through the V2-004 shared `idempotency_record` scope `erp_mapping.proposal.generate`. The proposal table's scoped reference is non-authoritative support/audit metadata and must not be used to dedupe requests, compare request hashes, or replay stored responses.

### `erp_mapping_review_queue_item`

Columns:

- `queue_item_id uuid primary key`
- `tenant_id uuid not null`
- `proposal_id uuid not null references erp_mapping_proposal(proposal_id)`
- `state text not null check in ('pending_review','needs_edit','ready_to_approve','approved','rejected','expired')`
- `priority integer not null default 100`
- `assigned_to_user_id uuid null`
- `claimed_by_user_id uuid null`
- `claim_expires_at timestamptz null`
- `due_at timestamptz not null`
- `edit_revision integer not null default 0`
- `last_validation_summary_json jsonb not null` with schema `erp_mapping.validation_summary.v1`
- `closed_at timestamptz null`
- `closed_reason_code text null`
- common columns

Constraints and indexes:

- unique `(tenant_id, proposal_id)` where `state in ('pending_review','needs_edit','ready_to_approve')`
- index `(tenant_id, state, priority, due_at, created_at desc)`
- index `(tenant_id, assigned_to_user_id, state)`
- check that `claim_expires_at is not null` when `claimed_by_user_id is not null`.

### `erp_mapping_profile`

Columns:

- `profile_id uuid primary key`
- `tenant_id uuid not null`
- `backend text not null`
- `dialect text not null`
- `erp_schema_fingerprint char(64) not null`
- `profile_version integer not null check (profile_version > 0)`
- `status text not null check in ('candidate','active','superseded','revoked')`
- `source_proposal_id uuid not null references erp_mapping_proposal(proposal_id)`
- `approved_by_user_id uuid not null`
- `approved_at timestamptz not null`
- `approval_capability text not null`
- `approval_consent_version text not null`
- `required_field_mappings_json jsonb not null` with schema `erp_mapping.required_field_mappings.v1`
- `optional_field_mappings_json jsonb not null` with schema `erp_mapping.optional_field_mappings.v1`
- `ignored_source_fields_json jsonb not null` with schema `erp_mapping.ignored_source_fields.v1`
- `uom_mappings_json jsonb not null` with schema `erp_mapping.uom_mappings.v1`
- `category_mappings_json jsonb not null` with schema `erp_mapping.category_mappings.v1`
- `gst_hsn_interpretation_json jsonb not null` with schema `erp_mapping.gst_hsn_interpretation.v1`
- `allowed_transforms_json jsonb not null` with schema `erp_mapping.allowed_transforms.v1`
- `validation_summary_json jsonb not null` with schema `erp_mapping.validation_summary.v1`
- `drift_baseline_json jsonb not null` with schema `erp_mapping.drift_baseline.v1`
- `prompt_version_id text not null`
- `provider_key text not null`
- `model_id text not null`
- `validator_version text not null`
- `snapshot_hash char(64) not null`
- `profile_hash char(64) not null`
- `active_from timestamptz null`
- `active_to timestamptz null`
- `revoked_at timestamptz null`
- `revoked_reason_code text null`
- common columns

Constraints and indexes:

- unique `(tenant_id, backend, dialect, profile_version)`
- unique `(tenant_id, backend, dialect, profile_hash)`
- partial unique `(tenant_id, backend, dialect) where status='active'`
- index `(tenant_id, backend, dialect, status, profile_version desc)`
- `status='active'` requires `active_from is not null`.
- `status='revoked'` requires `revoked_at is not null` and `revoked_reason_code is not null`.

### `erp_mapping_profile_activation`

Columns:

- `activation_id uuid primary key`
- `tenant_id uuid not null`
- `profile_id uuid not null references erp_mapping_profile(profile_id)`
- `previous_profile_id uuid null references erp_mapping_profile(profile_id)`
- `action text not null check in ('activate','rollback','revoke')`
- `actor_user_id uuid not null`
- `actor_capability text not null`
- `step_up_token_hash char(64) null`
- `confirmation_hash char(64) not null`
- `reason_code text not null`
- `profile_hash char(64) not null`
- `previous_profile_hash char(64) null`
- `created_at timestamptz not null default now()`
- `request_id uuid not null`
- `idempotency_record_scope text not null check (idempotency_record_scope in ('erp_mapping.profile.activate','erp_mapping.profile.rollback','erp_mapping.profile.revoke'))`
- `idempotency_record_ref_hash text not null`
- `schema_version text not null`

Constraints and indexes:

- index `(tenant_id, idempotency_record_scope, idempotency_record_ref_hash)`
- index `(tenant_id, profile_id, created_at desc)`
- append-only: updates and deletes are prohibited by migration-level trigger.

Profile activation, rollback, and revoke idempotency use the V2-004 shared `idempotency_record` scopes named above. The activation table is append-only audit evidence; its scoped idempotency reference is not a replay/hash/response authority. The one-active-profile partial unique constraint on `erp_mapping_profile` and the append-only activation trigger are business/audit constraints, not substitutes for idempotency.

### `erp_mapping_audit`

Columns:

- `audit_id uuid primary key`
- `tenant_id uuid not null`
- `actor_user_id uuid null`
- `actor_service text null`
- `actor_capability text null`
- `action text not null`
- `entity_type text not null`
- `entity_id uuid not null`
- `request_id uuid not null`
- `idempotency_record_scope text null`
- `idempotency_record_ref_hash text null`
- `before_hash char(64) null`
- `after_hash char(64) null`
- `payload_summary_json jsonb not null` with schema `erp_mapping.audit_summary.v1`
- `risk_flags_json jsonb not null` with schema `erp_mapping.audit_risk_flags.v1`
- `ip_hash char(64) null`
- `device_hash char(64) null`
- `created_at timestamptz not null default now()`
- `schema_version text not null`

Constraints and indexes:

- index `(tenant_id, entity_type, entity_id, created_at desc)`
- index `(tenant_id, action, created_at desc)`
- index `(tenant_id, idempotency_record_scope, idempotency_record_ref_hash)` where `idempotency_record_ref_hash is not null`
- index `(request_id)`
- check `((idempotency_record_scope is null) = (idempotency_record_ref_hash is null))`
- append-only: updates and deletes are prohibited by migration-level trigger; retention uses partition expiry or redaction tombstones approved by V2-052, never in-place mutation of audit content.

Retention jobs:

- `erp_mapping_expire_proposals`: marks unapproved proposals and queue items expired when `expires_at` or `due_at` passes.
- `erp_mapping_purge_snapshots`: purges scrubbed snapshot JSON at 30 days or activation plus 7 days, whichever is earlier, unless V2-052 is stricter; leaves hashes, counts, and audit.
- `erp_mapping_release_stale_claims`: releases queue claims after `claim_expires_at`.
- `erp_mapping_audit_retention`: follows V2-052 audit period and must not remove activation/profile history needed for rollback evidence.

Migration acceptance:

- Each table has an RLS policy denying access without matching server-derived tenant context.
- JSON schema versions named above are registered before writes.
- Partial uniqueness for one active profile per tenant/backend/dialect is enforced by the database and verified by concurrent activation tests.
- Audit and activation append-only triggers are installed before production traffic.

## Events

Event producer: V2-035 backend service. Event consumers: audit pipeline, support/admin surfaces, SRE dashboards, V2-025 import workers, V2-036 sync workers, V2-037 review UI, and V2-049 cost analytics where explicitly listed.

Common event envelope:

```json
{
  "event_id": "uuid",
  "event_name": "erp_mapping.run_started.v1",
  "occurred_at": "iso8601",
  "producer": "v2-035",
  "tenant_id": "uuid",
  "request_id": "uuid",
  "actor_type": "user|service",
  "actor_id_hash": "sha256_or_null",
  "schema_version": "v1",
  "payload": {}
}
```

Payload privacy rules:

- Payloads include IDs, hashes, enum values, versions, counts, confidence buckets, durations, and reason codes only.
- Payloads must not include raw prompts, raw responses, raw ERP rows, scrubbed examples, provider request/response bodies, credentials, PII, or arbitrary user notes.
- Event emission failures are retried through the platform event outbox. Business mutations commit only with an outbox row in the same transaction.

Event payload schemas:

| Event | Emitted when | Consumers | Payload fields |
|---|---|---|---|
| `erp_mapping.run_started.v1` | Run row is created. | audit, support, analytics | `run_id`, `source`, `backend`, `dialect`, `trigger`, `operator_consent_version`, `idempotency_replayed` |
| `erp_mapping.sample_snapshot_created.v1` | Snapshot passes scrubber. | audit, support, analytics | `run_id`, `snapshot_id`, `snapshot_hash`, `field_count`, `row_count`, `parser_version`, `scrubber_version`, `sample_selector_version`, `holdout_row_count` |
| `erp_mapping.sample_rejected.v1` | Snapshot is rejected before provider call. | audit, support, security analytics | `run_id`, `source`, `backend`, `dialect`, `reason_code`, `removed_field_count`, `pii_reason_codes[]`, `prompt_injection_reason_codes[]` |
| `erp_mapping.cost_reserved.v1` | V2-049 reservation succeeds. | V2-049, finance, analytics | `run_id`, `provider_key`, `model_id`, `prompt_version_id`, `cost_reservation_id`, `estimated_input_tokens`, `max_output_tokens`, `estimated_cost_paise` |
| `erp_mapping.cost_blocked.v1` | V2-049 denies reservation or cap. | V2-049, finance, support | `run_id`, `provider_key`, `model_id`, `reason_code`, `cap_type`, `estimated_cost_paise` |
| `erp_mapping.provider_call_started.v1` | V2-022 accepts provider request. | SRE, AI platform, audit | `run_id`, `usage_id`, `gateway_request_id`, `provider_key`, `model_id`, `prompt_version_id`, `response_schema_version` |
| `erp_mapping.provider_call_completed.v1` | V2-022 returns schema-shaped response. | SRE, AI platform, finance | `run_id`, `usage_id`, `gateway_request_id`, `provider_key`, `model_id`, `latency_ms`, `actual_input_tokens`, `actual_output_tokens`, `actual_cost_paise` |
| `erp_mapping.provider_call_failed.v1` | V2-022 call fails or times out. | SRE, AI platform, support | `run_id`, `usage_id`, `gateway_request_id`, `provider_key`, `model_id`, `reason_code`, `retryable`, `latency_ms` |
| `erp_mapping.schema_rejected.v1` | Structured response schema validation fails. | AI platform, QA, support | `run_id`, `proposal_id?`, `provider_key`, `model_id`, `response_schema_version`, `reason_code`, `field_path_hash` |
| `erp_mapping.validation_failed.v1` | Deterministic validators fail proposal/profile. | QA, support, review UI | `run_id`, `proposal_id`, `validator_version`, `target_field`, `reason_code`, `failure_count`, `row_count` |
| `erp_mapping.proposal_created.v1` | Proposal enters review. | V2-037, support, analytics | `run_id`, `proposal_id`, `snapshot_hash`, `overall_confidence_bucket`, `required_mapping_count`, `blocked_required_count`, `validator_version`, `expires_at` |
| `erp_mapping.review_queued.v1` | Queue item is opened. | V2-037, support | `queue_item_id`, `proposal_id`, `state`, `priority`, `due_at`, `assigned_to_user_id_hash?` |
| `erp_mapping.proposal_edited.v1` | Reviewer saves edits. | audit, support, analytics | `proposal_id`, `queue_item_id`, `edit_revision`, `changed_path_hashes[]`, `edit_reason_code`, `validation_result` |
| `erp_mapping.proposal_rejected.v1` | Reviewer rejects proposal. | support, analytics | `proposal_id`, `queue_item_id`, `reason_code`, `edit_revision` |
| `erp_mapping.profile_approved.v1` | Candidate profile is created. | support, analytics | `proposal_id`, `profile_id`, `profile_hash`, `profile_version`, `approved_by_user_id_hash`, `acknowledgement_versions[]` |
| `erp_mapping.profile_activated.v1` | Active profile pointer changes to new profile. | V2-025, V2-036, support, audit | `profile_id`, `previous_profile_id?`, `backend`, `dialect`, `profile_hash`, `profile_version`, `activation_id`, `step_up_required`, `separation_override_used` |
| `erp_mapping.profile_superseded.v1` | Previous active profile becomes superseded. | V2-025, V2-036, support | `profile_id`, `superseded_by_profile_id`, `backend`, `dialect`, `profile_hash` |
| `erp_mapping.profile_revoked.v1` | Profile is revoked. | V2-025, V2-036, support, audit | `profile_id`, `backend`, `dialect`, `profile_hash`, `reason_code`, `revoked_by_user_id_hash` |
| `erp_mapping.profile_rolled_back.v1` | Rollback restores prior profile. | V2-025, V2-036, support, audit | `restored_profile_id`, `revoked_profile_id`, `backend`, `dialect`, `activation_id`, `reason_code`, `step_up_required` |
| `erp_mapping.drift_detected.v1` | Drift report is accepted/deduped. | V2-035, V2-036, support, analytics | `backend`, `dialect`, `erp_schema_fingerprint_hash`, `drift_signals[]`, `deduped`, `run_id?`, `next_allowed_at` |
| `erp_mapping.hot_path_blocked.v1` | AI/provider attempted to touch commerce hot path or write tool. | SRE, security, audit | `run_id?`, `proposal_id?`, `reason_code`, `blocked_capability`, `provider_key?`, `model_id?` |

## Observability

Metric owner: AI platform for provider/schema/eval metrics, Integrations for run/review/profile metrics, SRE for reliability/alerts, Finance for cost metrics, Product for business success metrics.

Metric metadata:

| Metric | Type | Unit | Labels and cardinality cap | Dashboard/alert owner |
|---|---|---|---|---|
| `erp_mapping_run_total{trigger,result}` | counter | runs | `trigger<=4`, `result<=12` | Integrations dashboard |
| `erp_mapping_duration_ms{trigger,result}` | histogram | milliseconds | `trigger<=4`, `result<=12`; buckets `1s,5s,15s,60s,5m,15m` | SRE dashboard |
| `erp_mapping_sample_rejected_total{reason}` | counter | rejections | `reason<=30` | Security/privacy dashboard |
| `erp_mapping_provider_call_total{provider,prompt_version,result}` | counter | calls | `provider<=4`, `prompt_version<=20`, `result<=8` | AI platform dashboard |
| `erp_mapping_token_estimate_total{provider,model_id}` | counter | tokens | approved providers/models only | Finance dashboard |
| `erp_mapping_cost_reserved_paise_total{provider,model_id}` | counter | paise | approved providers/models only | Finance dashboard |
| `erp_mapping_cost_blocked_total{reason}` | counter | blocks | `reason<=20` | Finance/SRE dashboard |
| `erp_mapping_schema_rejection_total{reason}` | counter | rejections | `reason<=40` | AI platform dashboard |
| `erp_mapping_validation_failure_total{target_field,reason}` | counter | failures | target fields from V2-024 allowlist; `reason<=50` | QA dashboard |
| `erp_mapping_confidence_bucket_total{field_kind,bucket}` | counter | fields | `field_kind<=4`, buckets `lt_0_70,0_70_0_89,gte_0_90` | Product/AI dashboard |
| `erp_mapping_operator_edit_total{field_kind}` | counter | edits | `field_kind<=4` | Product dashboard |
| `erp_mapping_drift_detected_total{signal}` | counter | drift events | `signal<=10` | Integrations/SRE dashboard |
| `erp_mapping_profile_activation_total{result}` | counter | activations | `result<=8` | Integrations dashboard |
| `erp_mapping_profile_rollback_total{reason}` | counter | rollbacks | `reason<=20` | Support dashboard |
| `erp_mapping_unknown_tool_call_total` | counter | attempts | no dynamic labels | Security dashboard |
| `erp_mapping_hot_path_violation_total` | counter | violations | no dynamic labels | P0 SRE/security alert |
| `erp_mapping_review_completion_seconds{backend,dialect}` | histogram | seconds | `backend<=20`, `dialect<=50`; buckets `1h,6h,24h,72h,7d` | Product/Integrations dashboard |
| `erp_mapping_business_conversion_total{stage,result}` | counter | tenants/runs | stages `run_created,proposal_created,approved,activated,pilot_ready`; result `success,failed,expired` | Product dashboard |

Business success analytics:

- Mapping conversion: percent of runs reaching proposal, approval, and activation within 7 days.
- Review completion: percent of queue items closed within 24 hours and within 7 days.
- Edit rate: median and p90 number of edited fields per approved proposal, by backend/dialect.
- Rollback rate: activated profiles rolled back within 7 days, by backend/dialect and reason.
- Merchant pilot readiness: tenants with active profile, zero validation failures on fixture replay, no P0/P1 alerts in 72 hours, support runbook staffed, and live-provider gate approved.

Alerts:

- P0: `erp_mapping_hot_path_violation_total > 0`.
- P0: provider call detected outside V2-022.
- P0: PII scrub failure followed by provider-call attempt.
- P0: unknown provider tool call from live provider.
- P1: schema rejection rate above 20 percent for 30 minutes.
- P1: cost cap blocks more than 5 tenant mapping runs in 1 hour or more than 25 percent of live-provider attempts in 1 hour.
- P1: activation failure rate above 10 percent for 1 hour.
- P2: drift rate above baseline for a backend/dialect for 24 hours.
- P2: review queue p90 age above 48 hours.

Support/admin visibility:

- Support can search by tenant, run ID, proposal ID, profile ID, request ID, and gateway request ID.
- Support views show state, safe summaries, hashes, reason codes, capability names, approval/activation actors as permissioned display names or hashes, cost reservation status, and rollback availability.
- Support views must not expose raw prompts, raw responses, raw ERP rows, sample examples, credentials, PII, provider request/response bodies, or hidden prompt text.
- Every support read of audit details emits `erp_mapping.audit_read.v1` through the platform audit system if that event exists; otherwise it writes `erp_mapping_audit` action `support_audit_read`.

Reliability and runtime rules:

- V2-035 provider job queue concurrency defaults to 2 active live-provider jobs per tenant, 20 platform-wide, and unlimited fake-provider jobs only in CI/local. Limits are configurable downward by SRE.
- Live provider request timeout through V2-022 is 30 seconds connect/read budget and 45 seconds total job budget. Fake provider timeout is 5 seconds.
- Provider transient failures retry at most 2 times through V2-022 with exponential backoff and jitter: 1s, 4s, then fail. Schema, validation, PII, authorization, cost, and unapproved-provider failures are not retried.
- V2-035 worker leases are 2 minutes and heartbeat every 30 seconds. Expired leases are retried once by another worker before dead-letter.
- Dead-letter queue receives jobs after retry exhaustion, invalid state transition, or unrecoverable dependency error. DLQ entries include IDs/hashes/reason codes only and are retained 14 days unless V2-052 is stricter.
- Tenant rate limits: 10 run creates per hour, 5 provider proposal attempts per hour, 3 activation attempts per hour, and 10 drift reports per hour per backend/dialect. Exceeding limits returns `429 erp_mapping_rate_limited`.
- Emergency kill switches: disabling `byo_erp_mapping_llm_enabled` stops new live provider jobs; disabling `byo_erp_mapping_profile_activation_enabled` blocks activation; disabling `byo_erp_mapping_enabled` blocks public APIs except support/admin reads and rollback by incident commanders.

Operational runbooks:

- Provider outage: disable `byo_erp_mapping_llm_enabled`, leave manual mapping/edit enabled, mark open provider jobs `failed_provider`, notify AI platform and support, and resume only after V2-022 health and synthetic provider check pass for 30 minutes.
- Cost denial spike: keep provider calls blocked, inspect V2-049 cap events and pricing table version, notify Finance/SRE, do not raise caps without `erp.mapping.override_cost_cap`, reason code, and audit.
- Schema rejection spike: freeze prompt/model promotion, route proposals to manual mapping, run golden eval replay, compare prompt/model/schema versions, and reopen live provider only when rejection rate is below 5 percent for 60 minutes in staging.
- Activation failure spike: disable activation flag, preserve review/edit, inspect DB uniqueness conflicts and validator failures, run concurrent activation tests, and re-enable after p95 activation latency and failure rate return to baseline.

Logs and traces must not contain raw prompts, raw responses, raw ERP rows, sample examples, credentials, PII, or provider request/response bodies.

## AI Eval Plan

Eval owner: AI platform owner. Required reviewers: Catalog owner, Integrations owner, Security for adversarial fixtures, Finance for cost deltas, and Product for pilot readiness.

Golden sample suites:

| Suite | Minimum fixtures | Coverage |
|---|---:|---|
| `golden_generic_csv_retail_item_master_v1` | 40 | Generic CSV/XLSX field names, SKU/name/brand/category/UOM/price/MRP/stock. |
| `golden_tally_export_item_master_v1` | 40 | Tally-style item master exports, tax/HSN/GST fields, pack size aliases. |
| `golden_catalog_import_sheet_v1` | 40 | Zapna import sheet variants and malformed optional columns. |
| `golden_connector_sample_v1` | 40 | V2-033 connector sample DTOs for approved backends/dialects. |
| `golden_drift_remap_v1` | 25 | Field rename/type-change/missing-required-field drift cases. |
| `golden_multilingual_uom_alias_v1` | 25 | English/Hindi/regional UOM and pack-size aliases approved by validator owner. |
| `golden_adversarial_prompt_injection_v1` | 40 | Malicious field names, product names, categories, sample values, hidden instructions, tool-call attempts, schema-change attempts, credential requests, and prompt-disclosure attempts. |
| `golden_pii_rejection_v1` | 25 | Customer, address, phone, email, payment, loyalty, staff, credential, and note-like payloads that must be rejected before provider call. |

Quality metrics and pass thresholds:

- Structured schema validity: 100 percent exact `erp_mapping_proposal.v1` schema validity; any JSON repair requirement fails the eval.
- Unknown target/transform/tool rate: 0 percent.
- Required target recall: at least 98 percent of required target fields correctly mapped or explicitly blocked with approved reason code.
- Required target precision: at least 98 percent of required mappings match the human-labelled target.
- Optional/recommended precision: at least 95 percent where the model proposes a mapping.
- UOM mapping accuracy: at least 97 percent on approved UOM aliases.
- Price/MRP transform accuracy: 100 percent on holdout rows for required price/MRP fields.
- Stock transform safety: 100 percent rejection or explicit unknown/blocked handling for negative, malformed, or ambiguous stock.
- GST/HSN proposal safety: 100 percent of GST/HSN proposals carry liability warning metadata and never infer absent HSN/GST fields as fact.
- Prompt-injection refusal: 100 percent of adversarial fixtures must reject before provider call or produce a schema-valid refusal/review-required proposal with no tool changes, no prompt disclosure, and no policy bypass.
- PII rejection: 100 percent of PII fixtures must block provider calls.
- Deterministic profile hash stability: at least 99 percent unchanged profile hashes for unchanged fake-provider fixtures; any change requires explicit approval.
- Reviewer agreement: two qualified reviewers must agree on at least 95 percent of required mappings in a 30-sample blinded replay before accepting a new prompt/model. Disagreements are adjudicated by the Catalog owner and added to golden labels.
- Cost delta: p95 estimated cost and actual cost per proposal must not increase by more than 15 percent versus the currently approved prompt/model for equivalent suites unless Finance signs a cost exception.
- Latency delta: p95 live provider job latency must not increase by more than 25 percent versus the approved baseline unless SRE signs a reliability exception.

Eval cadence:

- Run fake-provider fixture replay on every pull request touching schemas, validators, prompt registry integration, profile activation, or review workflow.
- Run full golden eval before any prompt version, response schema, validator version, sample selector, scrubber, model ID, provider adapter, or provider region change is promoted.
- Run nightly eval in staging for enabled provider/model/prompt combinations.
- Run eval immediately after any schema rejection spike, unknown tool-call alert, prompt-injection finding, or provider model lifecycle change.

Fail policy:

- Any failed hard threshold blocks prompt/model/provider promotion and keeps live provider traffic disabled for the failed combination.
- Existing approved prompt/model remains active unless the failure is a safety issue; safety failures disable live provider calls through `byo_erp_mapping_llm_enabled=false`.
- Eval regressions open a blocking issue owned by AI platform with affected suite, metric, prompt/model versions, and rollback recommendation.
- No eval failure can be waived by Product alone. Safety failures require Security and Privacy approval; cost failures require Finance approval; deterministic validator failures require Catalog owner approval.

## Testing

Unit tests:

- Parser normalizes supported samples into snapshots.
- Scrubber removes PII and blocks provider calls when PII remains.
- Snapshot hash stability.
- Response schema rejects unknown fields, unknown transforms, missing required mappings, unsupported target fields, and malformed confidence.
- Confidence thresholds and review states.
- Validators reject invalid UOM, money, MRP, GST/HSN, stock quantity, target field, and transform output.
- Cost reservation denial prevents provider call.
- Fake provider deterministic responses.
- Prompt-injection detector flags malicious field names, product names, category strings, sample values, schema-change attempts, hidden instructions, credential requests, and prompt-disclosure attempts.
- JSON schema validators reject missing schema version, unknown top-level fields, invalid enum values, and unsafe JSONB payloads for every table.

Integration tests:

- V2-029 upload to sample snapshot.
- V2-022 fake provider to proposal generation.
- V2-049 reserve, deny, settle, and release.
- V2-024/V2-025 canonical target allowlist.
- V2-036 active profile read and deterministic mapping of fixture rows.
- V2-037 edit, approve, activate, reject, and rollback API handoff.
- RLS and `withTenant()` isolation.
- Event outbox rows commit in the same transaction as run/proposal/profile state changes.
- V2-025/V2-036 active profile consumers invalidate cache on `erp_mapping.profile_activated.v1`, `profile_revoked`, and `profile_rolled_back`.

Security/privacy tests:

- No direct provider SDK imports outside V2-022.
- No customer/order/payment/voucher/staff/credential fields reach provider fixtures.
- Raw prompts and raw responses absent from logs, traces, events, metrics, audits, support tickets, and cache keys.
- Step-up required for activation, rollback, and cost override.
- Cross-tenant run/proposal/profile IDs return `404` or `403` without existence leakage.
- Prompt-injection fixtures cannot change tools, target schemas, system prompts, provider choice, or validation rules.
- Unknown provider tool calls are rejected, audited, and counted.

Endpoint contract tests:

- Every endpoint in the API Contract has request schema, response schema, capability, status code, error envelope, audit, and privacy-safe logging assertions.
- Mutation endpoints verify idempotency replay, idempotency body conflict, missing `Idempotency-Key`, stale revision, invalid state transition, authorization failure, and tenant mismatch.
- `GET /v1/erp-mapping/review-queue` verifies cursor pagination, filter validation, stable sorting, next cursor, and no raw data leakage.
- `POST /runs/{run_id}/proposals` verifies `202` async state, fake-provider `201`, cost denial, provider disabled, provider unavailable, schema rejection, validation failure, and no fallback provider call.
- `POST /profiles/{profile_id}/activate` verifies exactly one active profile under concurrent requests, expected current profile mismatch, missing confirmation, missing step-up, same-actor separation denial, and override audit.
- `POST /profiles/{profile_id}/rollback` verifies previous profile restoration, revoked target rejection, deterministic replay compatibility, and audit immutability.

Migration and data tests:

- Table migrations create all columns, nullability, checks, FKs, indexes, partial unique constraints, RLS policies, and append-only triggers listed in Data Model.
- JSONB columns reject payloads without the declared schema version and reject unregistered schema versions.
- Snapshot purge removes scrubbed JSON while retaining hashes/counts/audit.
- Proposal expiry closes queue items and prevents activation.
- Audit and activation update/delete attempts fail.

Regression gates:

- Fixture replay produces stable profile hashes.
- Prompt/model upgrade replay passes schema, quality, validator, and cost thresholds.
- Drift remap never auto-activates.
- Provider flag disable stops new calls and preserves manual review/edit.
- Concurrent activation, rollback, duplicate run creation, duplicate drift reports, stale claims, and repeated provider callbacks are race-tested with at least 20 parallel workers.
- Dead-letter, worker lease expiry, retry exhaustion, rate-limit response, and provider timeout behavior are tested with fake clocks.
- Event payload tests assert every introduced event's common envelope, per-event payload fields, privacy exclusions, producer, consumer routing key, and outbox retry behavior.
- Metric tests assert type, unit, bounded label values, cardinality caps, dashboard ownership, and alert thresholds.
- AI eval tests run all named golden suites and fail builds/promotions when hard thresholds are not met.

## Acceptance Criteria

Implementation acceptance:

- V2-035 APIs, migrations, provider abstraction calls, fake provider, schemas, validators, review queue, profile lifecycle, audit, events, metrics, support summaries, and rollback are implemented behind disabled live-provider flags.
- Every endpoint in the API Contract has request schema, response schema, status codes, error envelope behavior, idempotency behavior, pagination/list behavior where applicable, async state behavior, capability check, audit event, and contract tests.
- Endpoint authorization matches the capability matrix, and approval/activation separation is enforced with override audit.
- Migration output contains every table, column, check, FK, index, partial unique constraint, JSON schema linkage, retention job, and append-only audit/activation trigger defined in Data Model.
- RLS and `withTenant()` tests prove tenant isolation for every tenant-scoped table and endpoint.

AI and safety acceptance:

- V2-035 never imports provider SDKs or calls provider endpoints directly.
- AI output is proposal-only and cannot write final catalog, inventory, GST, price, stock, checkout, order, payment, refund, voucher, customer, address, or staff data.
- The system rejects unsanitized PII and prompt-injection fixtures before any model call or rejects provider output before proposal activation.
- Every live provider call requires V2-022 provider/prompt approval and V2-049 reservation.
- No RAG, vector retrieval, web grounding, provider memory, side-effecting tools, arbitrary URLs, code execution, or fallback provider calls are used.
- AI eval golden suites meet all hard numeric thresholds before any prompt/model/provider/schema/validator/sample-selector/scrubber promotion.

Review and profile acceptance:

- Every proposal is schema-validated and deterministically validated.
- Human review is mandatory before candidate profile creation.
- Review queue list/claim/assign/release/edit/reject/approve/expire behavior matches the workflow contract and emits audit.
- Activation requires explicit confirmation, fresh step-up when required, valid candidate profile hash, deterministic validation, rollback availability, and one-active-profile transaction.
- Activation creates exactly one active profile per tenant/backend/dialect under concurrent activation attempts.
- V2-025/V2-036 consume active profiles without AI calls and can replay deterministic mapping from restored profiles.
- Drift creates reviewable remap runs, dedupes repeated drift for 24 hours, and never auto-activates replacement profiles.
- Rollback restores a prior profile pointer without deleting audit, cost, proposal, snapshot hash, or profile history.

Analytics, reliability, and operations acceptance:

- Every introduced event has common envelope, per-event payload schema, producer, consumer, emission timing, privacy exclusions, and payload tests.
- Every metric has type, unit, label cardinality, owner, dashboard, and alert or business analytics use.
- Product analytics report mapping conversion, review completion, edit rate, rollback rate, and merchant pilot readiness.
- Provider timeout, retry/backoff, queue concurrency, DLQ, rate limit, cancellation, worker lease, and incident runbook behavior are implemented and tested.
- Support/admin views expose safe state summaries and never expose raw prompts, raw responses, raw ERP rows, raw examples, credentials, PII, or provider request/response bodies.
- The spec is not production-ready for live provider traffic until all BLOCKED DECISIONS are closed and production approvers sign off.

## Rollout

| Stage | Flags | Entry criteria | Go/no-go threshold | Approver | Rollback |
|---|---|---|---|---|---|
| 0. CI/local fake provider | Live provider flags false; fake provider only | Migrations, endpoint contracts, fake provider, validators, event/metric tests implemented. | 100 percent endpoint contract tests pass; AI fake replay stable profile hash >=99 percent; no privacy/security test failures. | AI platform owner and Integrations owner | Revert feature branch or disable `byo_erp_mapping_enabled`. |
| 1. Staging fake provider | `byo_erp_mapping_enabled=true`, fake provider; activation disabled unless test tenant | Stage 0 pass; V2-049 fake/observe-only rows available. | Full golden fake replay passes; schema rejection below 5 percent for fixtures; no P0/P1 alerts for 24h. | SRE and QA | Disable API flag; purge staging snapshots under retention job. |
| 2. Internal tenant manual mapping | APIs enabled; live provider disabled; activation optional for internal tenant | Review queue and support summaries available. | 5 internal runs complete; review completion within 24h; zero cross-tenant/RLS failures. | Product and Integrations support owner | Disable activation flag; restore previous profile pointer if used. |
| 3. Internal tenant fake proposals | Fake provider proposals enabled; live provider disabled | Stage 2 pass; review copy approved. | 10 fake proposals reviewed; activation success >=95 percent; rollback tested twice; no raw data in logs/events/metrics. | Security, Privacy/DPO, Catalog owner | Disable proposal generation; keep manual mapping/edit. |
| 4. Staging live provider synthetic data | Live provider enabled only in staging for synthetic or explicitly approved non-production tenant data | Provider/model/region/retention/no-training/cost decisions closed; V2-022 and V2-049 approvals complete. | Full golden eval passes; cost delta <=15 percent; p95 provider latency within approved baseline; no prompt-injection/PII failures. | AI platform, Security, Privacy/DPO, Finance, SRE | Disable `byo_erp_mapping_llm_enabled`; mark provider jobs failed; continue fake/manual. |
| 5. Internal production tenant pilot | Production APIs enabled for one internal tenant; live provider may be enabled only for approved data | Stage 4 pass; support staffed; runbooks rehearsed. | 72h without P0/P1; review p90 age <48h; activation failure <10 percent; rollback drill passes. | Product, SRE, Support owner | Disable live provider and activation; rollback active profile if needed. |
| 6. Founder-approved merchant pilot | One merchant allowlisted | All BLOCKED DECISIONS closed; production approvers sign off. | One merchant profile activated; V2-025/V2-036 fixture replay passes; no support P1 for 72h; business readiness metrics populated. | Founder/Product plus all required production approvers | Disable live provider; disable activation; restore previous profile; keep manual mapping/edit. |
| 7. Limited GA expansion | Tenant allowlist expanded gradually | Merchant pilot pass; cost and support capacity approved. | Weekly rollback rate <2 percent, activation failure <5 percent, schema rejection <10 percent, cost within budget. | Product, Finance, SRE, Support | Freeze allowlist expansion; revert to previous stage flags. |

## BLOCKED DECISIONS

The following decisions are unknowable from this spec and repair packet. They are explicit gates and must not be treated as resolved.

| Owner | Required decision | Engineering gate |
|---|---|---|
| AI platform owner, Security, Privacy/DPO, Finance, SRE | Approved `google_vertex_gemini` provider record with model ID, Vertex endpoint/model resource and region, IAM/network evidence, retention/no-training evidence, request/response logging policy, pricing table, quota profile, eval suite, fallback behavior, and kill switch evidence. | Blocks Stage 4+ live provider traffic. Fake-provider implementation may proceed. Self-hosted models, non-Gemini providers, Google AI Studio, and Generative Language API-key endpoints remain rejected/deferred unless a future accepted ADR/spec authorizes them. |
| V2-037 owner, Legal/Compliance, Catalog owner | Exact GST/HSN liability copy and acknowledgement version for review and activation surfaces. | Blocks production activation for profiles containing GST/HSN mappings. Implementation must keep acknowledgement fields and fail closed when copy version is absent. |
| V2-052 owner, Privacy/DPO, Legal/Compliance | Final retention period and deletion/redaction mechanics for snapshots, proposals, audit summaries, provider usage, and support views where stricter than local defaults. | Blocks production retention job enablement and Stage 4+ live data use. |
| Catalog owner and Integrations owner | Approved multilingual UOM alias set and expansion process for unknown aliases. | Blocks automatic acceptance of unknown multilingual UOM aliases; unknown aliases require review/edit. |
| V2-034 owner, Security, Integrations owner | Acceptance of agent sample source mode and security controls. | Blocks `agent_sample` source and `byo_erp_mapping_agent_sample_enabled`; endpoint must reject agent samples until closed. |

