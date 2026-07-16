spec_id: V2-022
title: V2-022 Resolved Spec: AI Gateway and Magic List
contract_status: Scoped Implementation Behind Disabled Flags Only
delivery_status: PLANNED_DISABLED_FOUNDATION_ONLY
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: Blocked - Disabled by Default
source_v2_spec: specs_v2/V2-022-ai-gateway-magic-list.md
worker_source: blocked_unblock_work/V2-022
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-022 Resolved Spec: AI Gateway and Magic List

Generated: 2026-06-13

Repaired: 2026-06-15

## Status

Implementation status: ready only for the disabled-flag foundation described in this spec. This does not authorize live provider traffic, production customer Magic List processing, or any commerce mutation from AI output.

Minimum ready version: provider and prompt registry migrations, fake provider, PII scrubber, static provider SDK denylist, cost-guard interface, privacy-safe audit and metric schemas, cache interface disabled by default, Magic List fake-provider state machine to `needs_review` using fixtures, and tests proving no live provider calls, no production customer image processing, no raw logging, and no commerce mutation.

Production status: blocked. Production live provider traffic and production Magic List remain blocked until every production gate and every `BLOCKED DECISION` in this spec is closed with evidence.

Allowed now:

1. AI Gateway interfaces, migrations, prompt registry, provider registry, fake provider adapter, PII scrubber, cost-guard client interface, cache interface, audit/event schemas, static import denylist, Magic List job state machine, fake-provider workers, and tests.
2. Non-production integration with V2-029/V2-018/V2-024/V2-049 fixtures.
3. UI integration stubs behind disabled flags where no live provider call or customer image processing occurs.
4. Proposal-only internal integrations that consume the gateway contract but cannot activate business-registration or ERP mappings.

Prohibited until production gates close:

1. Live provider calls with customer or tenant data.
2. Customer Magic List image processing by a live model.
3. Production safety/CSAM evidence handling without Trust and Safety ownership and evidence-locker approval.
4. Retention of customer content for training, prompt improvement, or eval sets.
5. AI writes to catalog, listing, inventory, GST, price, MRP, stock, cart,
checkout, order, refund, ERP sync, compliance, identity, preference,
attribution, or support authority, except the V2-066 image-only lane described
below. V2-066 may attach one technically ready generated primary-image
reference to an existing/current listing; it cannot change a structured
catalog or commerce fact.
6. Model-initiated tool calls, web browsing, grounding, code execution, provider side-effect tools, or direct provider SDK imports outside approved gateway adapters and fixtures.

## Owner

Primary owner: AI platform owner.

Implementation approvers for disabled-flag work: AI platform owner, backend lead, QA lead, and SRE for cost/queue interfaces.

Production approvers before live provider enablement: Privacy/DPO, Security, Legal, SRE, Trust and Safety, Storefront Product owner, and any affected commerce/catalog owner.

Support ownership: Support operations owns customer-visible case handling; Trust and Safety owns safety cases and evidence escalation; AI platform owns gateway incidents; SRE owns rollback, alerting, queue health, and provider disablement drills.

## Summary

V2-022 defines Zapna's mandatory AI Gateway. All LLM, OCR, vision, classifier, structured-output, function-calling, and self-hosted/open-weight model usage must pass through this gateway. Product modules must not import provider SDKs, store provider credentials, build arbitrary prompts, bypass PII minimization, or call providers directly.

Magic List is a deferred customer feature that converts a customer-uploaded grocery-list image into reviewable suggestions. It never creates orders, never reserves inventory, never asserts price/stock/MRP/GST/tax/eligibility, and never adds items to cart without explicit customer review and downstream cart/catalog validation.

## Goals

1. Build a provider-gated gateway with adapter types `fake` and approved `google_vertex_gemini`; self-hosted/open-weight adapters are rejected/deferred for staging and production until a future accepted ADR/spec revises this boundary.
2. Make `fake` the default implementation for tests, local development, CI, and disabled-flag integration.
3. Require prompt registry, provider registry, exact model pins, strict schemas, PII minimization, cost reservation, audit, metrics, and feature flags for every call.
4. Allow AI to propose only reviewable candidates; deterministic validation
and human/customer review decide whether structured output can affect commerce.
V2-066 is the sole exception for autonomous image media attachment and remains
subject to registered prompt/model/provider, upload, cost, and listing-version
guards.
5. Preserve manual ordering, manual onboarding, and deterministic ERP sync as non-AI paths.

## Non-Goals

1. No arbitrary prompt API.
2. No direct provider integration outside gateway adapters and test fixtures.
3. No automatic catalog, inventory, GST, price, stock, cart, checkout, order,
refund, ERP sync, or compliance mutation from AI output. V2-066 may mutate only
the primary image reference of an existing/current listing.
4. No provider account approval, DPO approval, or production Trust and Safety approval by this spec text alone.
5. No production use of customer content for training, model improvement, prompt improvement, or evaluation unless separately approved.
6. No RAG over live catalog, pricing, inventory, account state, permissions, transactional state, or ERP mapping truth.
7. No Google AI Studio, Gemini Developer API, Generative Language API, `generativelanguage.googleapis.com`, API-key Gemini endpoints, or client-side Google AI SDK calls in staging or production.

## Release Scope Split

| Lane | Scope | Owner | Status | Production rule |
| --- | --- | --- | --- | --- |
| A. AI Gateway foundation | Registries, fake provider, scrubber, audit, metrics, cache interface disabled by default, static SDK denylist, cost guard interface | AI platform | Implementable behind disabled flags | Cannot call live provider until provider, privacy, security, cost, and eval gates close |
| B. Magic List customer feature | Upload fixture to fake-provider processing through `needs_review`, candidate/review storage, disabled UI stubs | Storefront Product with AI platform | Implementable only with fixtures/fake provider | Production customer images and cart apply blocked until upload, catalog, cost, UX, eval, and support gates close |
| C. Business-registration extraction | Optional internal proposal endpoint for onboarding | Onboarding owner | Out of production scope for this spec | Proposal-only; no merchant/account activation |
| D. ERP mapping assistance | V2-035 proposal-only mapping suggestions | ERP owner | Out of production scope for this spec | Proposal-only; no active mapping profile |

## Source Of Truth And AI Boundaries

AI outputs are proposal-only for structured data and commerce decisions. Active
mapping profiles, deterministic validators, human approvals, canonical
catalog/inventory/pricing/order services, and domain source tables remain the
source of truth. V2-066 may autonomously attach an image artifact only after it
revalidates the existing listing and V2-029 technical readiness.

| Object or fact | Source of truth | AI/RAG/tool decision | Permission boundary | Required fallback/refusal |
| --- | --- | --- | --- | --- |
| Provider/model eligibility | `ai_provider_registry` plus feature flags | Database lookup only; no RAG | AI admin writes with approval; gateway reads | Refuse with `AI_PROVIDER_NOT_APPROVED`, `AI_PROVIDER_DISABLED`, or `AI_REGION_BLOCKED` |
| Prompt eligibility | `ai_prompt_registry` plus feature flags | Database lookup only; no RAG | AI admin writes with approval; gateway reads | Refuse with `AI_PROMPT_NOT_ACTIVE` |
| Customer upload ownership and image lifecycle | V2-029 upload purpose and evidence locker APIs | API lookup only; model sees image only after gates and consent | Customer self, support read only with case | `MAGIC_LIST_UPLOAD_INVALID` or manual fallback |
| Magic List extracted lines | `magic_list_candidate` candidate rows | OCR/vision extraction from user-provided image; no RAG | Customer owns job; support sees redacted rows only | Low confidence or unsafe content returns manual fallback |
| Catalog/listing identity | V2-018/V2-024 catalog/search APIs and database | Deterministic API/database search; no live catalog RAG | Catalog/search service authorizes by tenant/market | No listing assertion if API unavailable or confidence below threshold |
| Price, MRP, stock, GST/tax, expiry, seller, delivery ETA, refund eligibility | Canonical commerce services | AI cannot infer or output authoritative values | Downstream service only | Any model output containing these facts is discarded and logged as schema/safety failure |
| Cart mutation | Cart/catalog validation service | No AI tool call; API request only after customer confirmation | Customer self only; service account must carry customer confirmation proof | Cart apply fails closed; job remains reviewable/manual |
| Cost reservation and settlement | V2-049 cost reservation | API call by gateway only | Gateway service account | Refuse before provider call on denial |
| Audit, retention, erasure, legal hold | Audit/retention foundation and V2-052 gates | No RAG | Platform audit service; support sees safe fields only | Production blocked until retention classes are approved |

## AI Task Classification

| Task | AI task type | Allowed input | Allowed output | Source of truth | RAG/API/tool-call rule | Human confirmation |
| --- | --- | --- | --- | --- | --- | --- |
| Magic List OCR | Vision OCR/transcription | Customer image from approved upload ref, consent proof, tenant and purpose metadata | Redacted line candidates with confidence and source trace | Uploaded image and review table | Live provider blocked; fake provider allowed. No RAG and no provider tools | Customer reviews before any commerce effect |
| Magic List extraction | Structured extraction | OCR text or fixture text, already scrubbed where possible | Grocery-line candidates, quantities, units, ambiguity flags | Candidate table and customer review | No RAG; strict output schema | Customer accepts/edits/rejects item |
| Magic List matching | Candidate ranking | Extracted line and deterministic catalog/search results | Match suggestions with confidence and trace | V2-018/V2-024 catalog/search; downstream cart validation | Catalog/search API/database only; no live catalog RAG | Customer chooses item; cart validates again |
| Safety screening | Classifier | Upload metadata, content hash, safe derived features, approved evidence ref | Safety status and reason code | Trust and Safety case workflow | No RAG; provider safety tools only if registry approved | Trust and Safety confirms false positives and legal hold actions |
| Schema repair | Structured-output repair | Previous redacted output and schema error | One repaired typed payload | Prompt registry and validation code | One registered repair prompt only; no free-form repair loop | Not applicable; failure after one retry |
| Business-registration extraction | Structured extraction | Approved business-registration document ref or fixture | Proposal-only field suggestions | Onboarding service and operator approval | Gateway only; no production live provider without separate owner approval | Operator confirms before any account/profile update |
| ERP mapping assistance | Structured classification/mapping suggestion | ERP source rows approved for mapping | Proposal-only mapping suggestions | V2-035 active mapping profile and operator activation | No RAG for canonical ERP truth | Operator confirms before profile activation |
| Catalog primary-image regeneration | Image-to-image editing | One V2-029 ready/clean source image plus V2-066 safe identity refs | One generated image artifact ref; no structured product facts | V2-066 generation/application lineage and existing V2-024 listing | Gateway only; one registered preservation prompt, exact model pin, no tools/RAG | No image approval; V2-066 autonomously attaches after technical/listing guards |

Hallucination policy: any structured AI output that invents a listing ID, brand
assertion, pack size, price, MRP, stock, GST/tax, expiry, seller, delivery ETA,
refund eligibility, compliance status, customer identity, tenant identity, or
permission state is invalid. The gateway must discard it, emit
`AI_SCHEMA_REJECTED` or `MAGIC_LIST_MANUAL_FALLBACK_REQUIRED`, and record a
privacy-safe audit event. V2-066 image output carries no structured assertions;
its approved Phase 1 contract uses prompt-led identity preservation and does
not invoke this structured-output rejection rule as a semantic image-diff gate.

Refusal and fallback policy:

1. If consent, permission, registry, feature flag, region, retention, provider, cost, rate, schema, upload ownership, tenant isolation, or downstream validation proof is missing, fail closed.
2. If model output conflicts with deterministic API/database facts, deterministic facts win and the model output is ignored.
3. If confidence is below threshold, present manual fallback or unlinked editable line text rather than a matched catalog item.
4. If prompt injection, tool-abuse instruction, cross-tenant data request, unsafe content, or unsupported action is detected, refuse the AI task and route to the configured fallback.
5. Refusal messages returned to customers must not expose provider names, prompt text, raw OCR, raw image content, safety classifier details, or tenant identifiers.

## Feature Flags

All flags default disabled. A flag may be enabled only with an approval record containing owner, approver, environment, tenant scope, start time, expiry or review date, rollback owner, evidence refs, and blast-radius note.

Foundation acceptance for enabling `ai.gateway.prompt_registry_enforced` means all registry migrations are applied, fake-provider tests pass, schema validation rejects disallowed rows, static provider SDK denylist passes, and AI platform, backend lead, QA lead, and SRE record approval. Until that record exists, the flag remains disabled. Once any non-fake provider call is enabled, prompt registry enforcement must remain enabled; disabling it is a Security/SRE break-glass action that also disables provider calls.

| Flag | Default | Required before enablement | Rollback effect |
| --- | --- | --- | --- |
| `ai.gateway.prompt_registry_enforced` | disabled | Foundation acceptance record | Disable all gateway calls except deletion/audit/settlement workers |
| `ai.gateway.provider_calls_enabled` | disabled | Provider account, retention, region, cost, DPO, Security, Legal, eval, and SRE approvals | Stop live provider calls; fake provider may continue in non-production |
| `ai.gateway.cache_enabled` | disabled | Cache key, TTL, invalidation, tenant isolation, and PII tests pass | Bypass cache and purge non-expired entries by tenant/prompt |
| `ai.gateway.business_registration_extract_enabled` | disabled | Onboarding owner, provider approval, fixture quality gates, manual fallback | Disable proposal endpoint; manual onboarding remains |
| `magic_list.enabled` | disabled | V2-029/V2-018/V2-024/V2-049 dependencies, consent UX, review UX, support playbook | Hide create job UI/API except support-safe status reads |
| `magic_list.worker_enabled` | disabled | Fake-provider flow passes; live provider gates for production | Stop non-terminal workers after current lock; keep purge/audit workers |
| `magic_list.training_retention_enabled` | disabled | DPO/Legal explicit approval; default remains false | Purge retained training artifacts and disable eval ingestion |
| `magic_list.safety_case_creation_enabled` | disabled | Trust and Safety and evidence locker operational | Stop new safety cases; preserve existing legal holds |
| `magic_list.cart_apply_enabled` | disabled | Cart/catalog validation contracts, explicit customer confirmation UX, rollback drill | Stop new cart apply requests; keep completed request audit |

## Provider Registry Contract

`ai_provider_registry` is the source of truth for provider eligibility.

| Field | Required rule |
| --- | --- |
| `provider_key` | Stable unique key; immutable after creation |
| `adapter_type` | One of `fake`, `google_vertex_gemini`; `self_hosted` and non-Gemini adapters are rejected/deferred until a future accepted ADR/spec updates V2-022, V2-035, and V2-049 together. |
| `approval_status` | `draft`, `approved_for_non_prod`, `approved_for_prod`, `suspended`, `expired`; only `fake` may default to non-production use |
| `credential_secret_ref` | Secret-manager reference only; never raw secret, env var, config-map secret, or loggable value |
| `credential_version`, `credential_rotates_at`, `last_rotated_at` | Required for live providers; expired credentials disable provider selection |
| `secret_access_role` | Gateway runtime service role only; no product service reads provider secrets |
| `allowed_regions` | Explicit region list; global endpoints are blocked unless the prompt row approves them and DPO/Security approve the data class |
| `allowed_data_classes` | Data classes the provider may process |
| `supported_capabilities` | Structured output, function calling, vision, OCR, safety screening, token counting, embeddings if separately approved |
| `model_ids_allowed` | Exact model IDs or approved snapshots only; no `latest`, provider-default, preview-by-default, or unversioned aliases |
| `retention_posture`, `training_posture`, `request_response_logging_posture` | Must be compatible with the prompt row and data class |
| `zero_retention_evidence_url`, `pricing_source_url`, `contract_evidence_ref` | Required before live provider use |
| `approved_by`, `last_verified_at`, `verification_expires_at` | Required for live providers; expired verification disables provider selection |

Provider rules:

1. `fake` is the only provider available by default.
2. The canonical staging/production live-provider allowlist is approved `google_vertex_gemini` only. `openai`, `vertex_gemini`, `gemini`, `self_hosted`, `local_open_weight`, Google AI Studio, Gemini Developer API, Generative Language API, API-key Gemini endpoints, non-Gemini providers, and unregistered aliases are forbidden for staging and production unless a future accepted ADR/spec revises this boundary.
3. Local or developer-only Google AI Studio experiments are allowed only outside shared staging/production, with fake or sandbox data, no customer/tenant data, disabled production flags, no persisted provider credentials, and no promotion path except by replacing them with an approved `google_vertex_gemini` registry row.
4. `google_vertex_gemini` remains disabled until the registry row binds Google Cloud project ID, region/location, Vertex/Gemini endpoint or publisher model resource, exact model ID, service account, least-privilege IAM evidence, quota profile, V2-049 budget/cost-guard link, billing label policy, logging and retention policy, data residency policy, VPC Service Controls or explicit network-boundary decision, eval suite evidence, fallback behavior, kill switch evidence, approval record, and review/expiry date.
5. `google_vertex_gemini` calls must use Google Cloud Vertex/Gemini Enterprise Agent Platform endpoints such as `https://{region}-aiplatform.googleapis.com/v1/projects/{project_id}/locations/{location}/publishers/google/models/{model_id}:generateContent` or the approved Vertex OpenAPI endpoint under the same project/location. API-key calls to `generativelanguage.googleapis.com` are rejected before dispatch.
6. `self_hosted` and any non-Gemini adapter type must be rejected in staging and production provider registry validation until a future accepted ADR/spec adds the required hosting, license, isolation, retention, eval, rollout, observability, cost-guard, and rollback contract and updates V2-035 and V2-049.
7. A provider cannot be selected if the model/capability is unavailable in the approved region for the data class.
8. No global endpoint or alternate provider fallback is allowed unless the exact prompt row approves it and the provider row is approved for the data class.
9. A provider incident involving region, logging, retention, training, unauthorized access, pricing integrity, credential exposure, endpoint drift, quota/billing drift, or legal status disables `ai.gateway.provider_calls_enabled` for affected providers.
10. Registry changes produce an audit event with old/new safe fields, actor, approver, approval evidence ref, and rollback plan. Raw credentials are never included.

## Prompt Registry Contract

Every call references one active prompt row in `ai_prompt_registry`.

| Field | Required rule |
| --- | --- |
| `prompt_key`, `prompt_version` | Unique pair; semantic version; immutable prompt text after approval |
| `ai_task_type` | One of `ocr`, `extraction`, `matching`, `classification`, `schema_repair`, `proposal_mapping` |
| `model_id` | Exact model ID or approved snapshot from provider row |
| `provider_allowlist` | Explicit provider keys; no implicit fallback |
| `data_class`, `purpose` | Must match request and provider approval |
| `input_schema_ref`, `output_schema_ref` | Strict schemas required; output schema rejects prohibited commerce fields |
| `max_input_tokens`, `max_output_tokens`, `image_page_limits` | Required before activation |
| `cost_estimate_paise`, `pricing_table_version`, `rate_bucket`, `concurrency_bucket` | Required before any live call; if absent, gateway refuses before provider execution |
| `safety_profile`, `refusal_policy`, `fallback_policy` | Required for every active prompt |
| `permission_scope_required` | Service scope and actor scope required by the prompt |
| `consent_requirement` | `none`, `customer_explicit`, `operator_explicit`, or `trust_safety_case`; missing proof fails closed |
| `rag_policy` | `not_allowed` for catalog, pricing, inventory, account state, permissions, transactions, and ERP truth |
| `tool_policy` | `none` unless a deterministic internal API is named outside the model context; provider-side tools are blocked |
| `cache_policy`, `retention_class` | Default `no_cache`; cache requires explicit TTL and safe-key proof |
| `eval_profile_ref`, `fixture_replay_evidence` | Required before non-fake provider use |
| `owner`, `approvers`, `rollout_flags` | Required for activation |

Production rows reject:

1. `latest`, provider-default, unversioned, or preview-by-default model aliases.
2. Missing schemas, missing cost estimates, missing eval profile, missing refusal policy, or missing fallback policy.
3. Unknown provider tools, web browsing, grounding, code execution, external side-effect tools, or model-initiated tool calls.
4. Data classes not approved for the provider/model/region.
5. Prompts that request or permit authoritative commerce facts from the model.

## Gateway Call Flow

1. Domain module calls `aiGateway.call()` or the internal endpoint with prompt key, prompt version policy, tenant, actor/service identity, purpose, data class, consent proof when required, object refs, the `Idempotency-Key` header, and maximum cost.
2. Gateway checks feature flag, prompt row, provider row, actor/service permission, object-level tenant permission, capability, region, retention, consent, rate limit, and static data-minimization policy.
3. Gateway runs the PII scrubber before prompt construction and before any log/audit/cache usage.
4. For live non-cached calls, gateway requests V2-049 atomic reservation. If reservation is denied or unavailable, no provider call occurs.
5. Gateway calls the adapter or fake provider. Provider SDK imports outside approved gateway adapter modules and fixtures fail CI.
6. Gateway validates strict schema. No free-form JSON repair is allowed except one registered repair prompt for the same data class.
7. Gateway rejects hallucinated or prohibited fields, scrubs output, settles/releases cost, writes privacy-safe audit/events/metrics, and returns a typed candidate result, refusal, or fallback directive.

## Magic List Contract

Magic List jobs can be implemented behind disabled flags with fixture uploads and fake provider responses.

Production jobs require:

1. V2-029 `magic_list_image` upload purpose, malware scan, content sniffing, EXIF stripping, ownership checks, lifecycle deletion, and evidence locker APIs.
2. V2-018/V2-024 catalog/search candidate retrieval.
3. V2-049 atomic cost reservation.
4. Trust and Safety and DPO gates for safety cases.
5. Customer consent, manual fallback, delete/cancel, review, edit, reject, and item-level resolution UX.

Customer UX requirements:

1. The customer must explicitly consent before image processing. Consent records include upload ID, purpose `magic_list_image`, tenant ID, actor ID, timestamp, app version, and displayed summary hash.
2. The review screen must show each extracted line, confidence state, candidate trace, and a clear way to accept, edit, reject, or resolve manually.
3. `apply-to-cart` requires a separate customer confirmation action after the selected item summary is displayed. The confirmation proof must include summary hash, review version, selected candidate IDs, and timestamp.
4. Customers can cancel non-terminal jobs, delete job artifacts allowed by retention/legal hold, skip Magic List, and continue manual ordering.
5. Support can explain job state and safe error codes, but cannot apply items to cart for a customer unless a separate customer-authenticated confirmation token exists.

AI may extract grocery-line candidates and match suggestions. AI must not invent brand, pack size, listing ID, price, MRP, stock, discount, GST/tax, expiry, seller, delivery ETA, refund eligibility, or compliance status. Any matched item must retain source line, candidate trace, confidence, and review state.

## Commerce-Impact Guardrail

AI structured output is a candidate only.

Before any commerce-impacting effect:

1. Deterministic validation must pass.
2. A human/customer review gate must accept the item or mapping.
3. The downstream authoritative service must revalidate.
4. The request must be auditable without raw prompt/image/OCR/provider response.

This applies to Magic List cart suggestions, business-registration extraction,
and V2-035 ERP mapping. V2-035 mapping profiles cannot activate until operator
review, deterministic validation, capability check, and profile activation
audit pass.

V2-066 is the only image-output exception. It may autonomously attach one
generated primary image after V2-029 scan/decode/variant readiness and a current
V2-024 listing-version check. The AI gateway still enforces the registered
prompt, exact model/provider allowlist, one-image output profile, safety,
privacy, cost reservation, audit, and no-direct-SDK rules. V2-066 owns the
product decision not to add a semantic OCR/visual-diff rejection gate in Phase
1.

## Data Model And Retention Contract

Every tenant-scoped table includes `tenant_id`, `created_at`, `updated_at`, `created_by_actor_ref` or service actor, row version, and object-level authorization checks. Cross-tenant reads fail closed. Platform-scoped registry rows use `tenant_id = platform`; tenant-specific overrides require explicit tenant ID and cannot shadow a platform suspended provider.

| Table | Source of truth for | Required fields and constraints | Retention and privacy |
| --- | --- | --- | --- |
| `ai_provider_registry` | Provider eligibility | `provider_key` PK, adapter type, status, secret ref, regions, data classes, capability list, model allowlist, evidence refs, approvers, verification timestamps; unique provider key | Safe config retained while active plus audit retention; no raw secrets |
| `ai_prompt_registry` | Prompt eligibility | `prompt_key`, `prompt_version` unique, task type, schemas, model/provider allowlist, cost/rate/concurrency buckets, consent, retention, eval profile, flags, approvers | Prompt text and safe config retained while active plus audit retention |
| `ai_gateway_call` | Gateway execution record | `call_id` PK, `tenant_id`, actor/service refs, prompt key/version, provider/model, V2-004 idempotency scope plus idempotency key hash for audit, object refs hash, status, cost reservation ID, error code, output artifact ref, schema version; replay authority remains the shared `idempotency_record` row keyed by `(tenant_id, scope, key)` | No raw prompt, raw response, raw OCR, raw image, or raw source row; safe metadata retained 365 days unless V2-052 shortens |
| `ai_gateway_audit_event` | AI audit trail | event ID, tenant ID, actor/service, action, target ref, safe old/new values, consent proof ref, approval evidence ref, IP/device hash where available, result, error code | Safe fields only; retained 365 days or legal/audit class from V2-052 |
| `ai_gateway_cache_entry` | Optional safe cache | tenant hash, prompt key/version, input safe hash, provider/model, output schema hash, artifact ref, created/expires timestamps; unique safe key | Disabled by default; max TTL 24 hours; no raw content; purge by tenant/prompt/artifact |
| `magic_list_job` | Magic List job state | `job_id` PK, tenant ID, customer ID, upload ID, content hash, consent proof ID, state, state version, review version, worker lock, terminal reason, delete requested flag; create replays are resolved only through the V2-004 shared `idempotency_record` resource ref to `job_id` | No raw image/OCR; terminal non-legal jobs expire after 30 days unless V2-052 specifies shorter |
| `magic_list_candidate` | Reviewable item candidates | candidate ID, job ID, source line index, redacted source line, normalized line, candidate trace, confidence score and bucket, match refs, review state, schema version | Redacted display data only; deleted with job expiry unless customer has applied item audit |
| `magic_list_review_decision` | Customer review decisions | decision ID, job ID, candidate ID, customer ID, action `accept/edit/reject/manual`, edited text if any, selected listing ref if any, confirmation proof ref, review version | Safe decision history retained for support/audit 365 days; no raw image/OCR |
| `magic_list_cart_apply_request` | Cart apply handoff | request ID, job ID, review version, selected item payload hash, confirmation proof, downstream request ID, downstream status, error code | Safe handoff audit retained 365 days; downstream cart owns cart state |
| `ai_safety_case` | Safety escalation | case ID, tenant ID, job/upload refs, content hash, reason code, evidence locker ref, legal hold flag, T&S owner, status, timestamps | Created only when flag and evidence locker gates are approved; evidence storage owned by evidence locker |
| `ai_eval_run` | Eval gate evidence | run ID, prompt key/version, provider/model, dataset ref, metrics, failure samples as approved safe refs, approvers, gate result | Synthetic or approved redacted datasets only; no production customer content unless DPO/Legal approve |

Migration order:

1. Provider registry, prompt registry, audit event, and gateway call tables.
2. Static provider SDK denylist and gateway adapter boundaries.
3. Magic List job, candidate, review decision, and cart apply request tables.
4. Cache table and purge worker, with cache flag disabled.
5. Eval run table and fixture replay records.
6. Safety case table only after Trust and Safety and evidence locker gate approval.

## Roles And Permissions

| Actor | Allowed actions | Explicitly denied actions |
| --- | --- | --- |
| Customer | Create own Magic List job, view own job safe state, cancel/delete own eligible job, review items, confirm apply-to-cart, submit feedback | View other tenants/customers, bypass review, request live provider directly, apply unreviewed items |
| Support operator | View safe job metadata and redacted candidates with support case, explain failure code, trigger manual fallback note | View raw image/OCR/provider response, apply cart for customer, approve providers/prompts, override safety result |
| Trust and Safety operator | Review safety cases, mark false positive, manage legal hold through approved evidence workflow | Access non-safety customer content without case, enable provider traffic |
| AI admin | Create/update provider and prompt registry rows, run eval gates, suspend providers/prompts | Read raw customer content unless separately authorized; bypass approver requirements |
| SRE | Disable flags, manage rate/cost/queue operations, run rollback drills, inspect safe metrics/logs | Change prompt text, approve privacy/legal gates, read raw content |
| Gateway service account | Execute approved gateway calls, read approved registry rows, reserve/settle cost, write safe audit/events | Read provider secrets outside runtime role, call providers without registry/cost/consent proof, mutate commerce |
| Magic List worker service | Advance job state with locks, call gateway with approved prompt, write candidates, emit safe events | Apply cart, skip customer review, read cross-tenant jobs |

Permission rules:

1. Every endpoint checks tenant ID, actor subject, object ownership, feature flag, and state precondition before work starts.
2. State-changing POST endpoints require idempotency keys and audit events.
3. Registry mutation requires an approver different from the author for production rows.
4. Break-glass requires single-use target-bound authorization, reason code, expiry, and post-incident review.
5. Missing auth, missing tenant proof, missing consent proof, or unavailable policy registry fails closed.

## Data Minimization And PII

Gateway must scrub or drop at least:

- phone numbers
- emails
- UPI VPAs
- GSTIN
- PAN
- Aadhaar-like values
- IFSC
- card BIN-like values
- dates of birth
- GPS coordinates
- Indic addresses
- personal names when not required
- tenant/customer identifiers not required by the prompt

Rules:

1. GSTIN matching precedes PAN matching.
2. Email matching precedes UPI matching.
3. Scrubbing is idempotent.
4. Locale-aware Indic address and personal-name detection require a test corpus before production. Until then, live customer content remains blocked.
5. Raw prompts, raw responses, images, OCR text, extracted raw lines, and raw source rows are not logged, traced, cached, indexed, or exported.
6. Short-lived debug capture is non-production only unless explicit DPO/Security break-glass approval exists, and never for CSAM/safety evidence.
7. Metrics, events, audit rows, cache keys, and support views may contain only safe refs, hashes, buckets, status codes, and redacted display strings.

## API Contract

Implement behind disabled flags using V2-004 conventions. All POST endpoints require `Authorization` and `Idempotency-Key`. `X-Request-ID` is optional caller correlation: ingress generates it when absent and every response returns it as the response `X-Request-ID` header and body `request_id`. Tenant context follows V2-004 membership-selection rules: use `X-Zapna-Tenant-ID` only on operator/owner/admin routes where the authenticated actor has multiple active tenant memberships, and reject legacy tenant header aliases. All responses include `request_id`, `tenant_id`, and either `data` or `error`. Error payload shape:

```json
{
  "error": {
    "code": "MAGIC_LIST_UPLOAD_INVALID",
    "message": "Safe user-facing message",
    "retryable": false,
    "support_ref": "safe-case-or-request-ref"
  }
}
```

Stable failure codes:

- `AI_PROVIDER_DISABLED`
- `AI_PROVIDER_NOT_APPROVED`
- `AI_REGION_BLOCKED`
- `AI_PROMPT_NOT_ACTIVE`
- `AI_SCHEMA_REJECTED`
- `AI_COST_GUARD_BLOCKED`
- `AI_RATE_LIMITED`
- `AI_PRIVACY_BLOCKED`
- `AI_PERMISSION_DENIED`
- `AI_EVAL_GATE_BLOCKED`
- `MAGIC_LIST_DISABLED`
- `MAGIC_LIST_UPLOAD_INVALID`
- `MAGIC_LIST_STATE_CONFLICT`
- `MAGIC_LIST_REJECTED_SAFETY`
- `MAGIC_LIST_MANUAL_FALLBACK_REQUIRED`
- `MAGIC_LIST_CART_VALIDATION_FAILED`

| Endpoint | Auth scope | Request schema | Response schema | Error behavior |
| --- | --- | --- | --- | --- |
| `POST /v1/magic-list/jobs` | `magic_list:write:self` | `upload_id`, `consent_proof_id`, `locale`, `client_timezone`, optional `delete_after_review` | `job_id`, `state=created|queued`, `poll_after_seconds`, `expires_at` | Deny if flag disabled, upload invalid/not owned, consent missing, safety gate unavailable, or duplicate idempotency with different payload |
| `GET /v1/magic-list/jobs/{job_id}` | `magic_list:read:self` or `support:magic_list:read_safe` with case | path `job_id`, optional `include_candidates=true` | job safe metadata, state, safe failure code, candidates only when reviewable, review version | 404 for cross-tenant/not-owned; no raw content |
| `POST /v1/magic-list/jobs/{job_id}/cancel` | `magic_list:write:self` | `reason_code` | `job_id`, terminal or current state, `cancelled_at` when applied | If worker lock already reached cart apply handoff, return `MAGIC_LIST_STATE_CONFLICT` and safe current state |
| `POST /v1/magic-list/jobs/{job_id}/feedback` | `magic_list:write:self` | `rating`, optional candidate feedback with candidate IDs, reason codes, free text after PII scrub | `accepted=true`, feedback ID | Scrub feedback; reject raw image/OCR/provider-response submissions |
| `POST /v1/magic-list/jobs/{job_id}/apply-to-cart` | `magic_list:write:self` | `review_version`, array of reviewed items with candidate ID, action, quantity, selected listing ref if accepted, `confirmation` with displayed summary hash and customer action timestamp | `cart_apply_request_id`, `state=cart_apply_requested|cart_apply_completed`, downstream safe status | Deny if cart flag disabled, unreviewed item, missing explicit confirmation, stale review version, downstream validation failure, or state conflict |
| `POST /v1/internal/ai-gateway/calls` | `service:ai_gateway:call` plus prompt permission scope | `prompt_key`, `prompt_version_policy`, `tenant_id`, actor/service refs, purpose, data class, object refs, consent proof, max cost paise, safe inputs or artifact refs | `call_id`, `status`, typed `output` or `refusal`, cost reservation status, audit refs | Deny before provider call on flag, permission, registry, region, privacy, cost, eval, schema, or rate failure |
| Optional `POST /v1/internal/ai-gateway/business-registration-extract` | `service:ai_gateway:business_registration_extract` | Approved document ref, tenant, operator ref, consent/authority proof | Proposal-only extracted fields with confidence and audit ref | Disabled by default; no merchant/account mutation |

Idempotency semantics:

1. Mutating endpoints take idempotency only from the `Idempotency-Key` header and store it in the V2-004 shared `idempotency_record` keyed by `(tenant_id, scope, key)`.
2. Required scopes are `magic_list.jobs.create.v1`, `magic_list.jobs.cancel.v1`, `magic_list.jobs.feedback.v1`, `magic_list.jobs.apply_to_cart.v1`, `ai_gateway.calls.create.v1`, and `ai_gateway.business_registration_extract.v1`.
3. Scope hash inputs include tenant, actor/service, endpoint, prompt key when applicable, and canonical request payload hash.
4. Replays with the same payload return the original safe response.
5. Replays with a different payload return `MAGIC_LIST_STATE_CONFLICT` or `AI_PERMISSION_DENIED` without side effects.
4. Worker retries use separate worker idempotency keys derived from job ID, stage, prompt key/version, and state version.

## Events And Analytics

All events are safe-field events. No event may include raw prompt, raw response, raw image, raw OCR, raw extracted line, provider credential, raw customer identifier, address, phone, email, or cross-tenant ref.

| Event | Producer | Consumer | Required payload | Error/privacy rule |
| --- | --- | --- | --- | --- |
| `ai_gateway.call_requested` | Gateway | SRE, AI platform analytics | tenant hash, call ID, prompt key/version, provider key, model ID, region, data class, purpose, actor type, idempotency hash | No safe output yet; drop if audit write unavailable |
| `ai_gateway.call_completed` | Gateway | SRE, cost, analytics | call ID, status, latency bucket, token buckets, cost reservation ID, cost bucket, cache hit flag, schema version | No raw model output |
| `ai_gateway.call_failed` | Gateway | SRE, support, AI platform | call ID, failure code, retryable flag, stage, provider key if safe, prompt key/version | Provider incident codes page SRE |
| `ai_gateway.registry_changed` | Registry service | Security, audit, SRE | registry type, key/version, safe old/new status, actor, approver, evidence ref | Raw secrets prohibited |
| `magic_list.job_created` | Magic List API | Product analytics, support | tenant hash, job ID hash, upload purpose, consent proof ref, app version, locale | No upload filename/raw image |
| `magic_list.upload_rejected` | Magic List API/worker | Product analytics, support | reason code, stage, tenant hash, safe upload ref | No malware/safety detail in customer event |
| `magic_list.stage_completed` | Worker | SRE, product analytics | job ID hash, stage, duration bucket, retry count, output count bucket | No OCR text |
| `magic_list.manual_fallback_required` | Worker/API | Product analytics, support | reason code, stage, confidence bucket, job ID hash | Customer-safe reason only |
| `magic_list.review_started` | API/UI | Product analytics | job ID hash, candidate count bucket, confidence distribution buckets | No raw line text |
| `magic_list.item_reviewed` | API/UI | Product analytics | action `accept/edit/reject/manual`, confidence bucket, source stage, candidate hash | Edited text is not emitted |
| `magic_list.cart_apply_requested` | API | Cart, support, analytics | request ID hash, job ID hash, selected count bucket, review version, confirmation hash | Downstream cart validates all refs |
| `magic_list.cart_apply_completed` | API/cart callback | Support, analytics | request ID hash, downstream status, failure code if any | No cart item details beyond buckets |
| `magic_list.job_cancelled_deleted_expired` | API/purge worker | Support, privacy analytics | job ID hash, terminal reason, actor type, retention class | Legal hold blocks deletion event result |
| `magic_list.feedback_submitted` | API | Product analytics | feedback ID hash, rating bucket, reason codes | PII scrub free text before storage |
| `ai_safety_case.opened` | Worker/T&S | Trust and Safety, Legal, SRE | case ID, reason code, evidence ref, legal hold flag, owner queue | Only evidence locker stores sensitive evidence |

Metric requirements:

| Metric | Type | Dimensions with cardinality limits | Alert threshold |
| --- | --- | --- | --- |
| `ai_gateway_calls_total` | counter | prompt key/version, provider key, model ID, region, data class, status, error code; no raw IDs | Error rate over 5% for 5 minutes pages AI platform/SRE |
| `ai_gateway_call_duration_seconds` | histogram | prompt key/version, provider, model, data class, cache hit | P95 above prompt registry SLO for 15 minutes alerts |
| `ai_gateway_tokens_total` | counter | prompt key/version, provider, model, direction bucket | Growth over approved budget trend alerts |
| `ai_gateway_cost_reserved_paise_total` | counter | tenant hash, prompt key, provider, environment | 90% of configured daily budget alerts; 100% blocks calls |
| `ai_gateway_cost_actual_paise_total` | counter | tenant hash, prompt key, provider, environment | Actual exceeds reservation by 5% alerts |
| `ai_gateway_schema_rejections_total` | counter | prompt key/version, provider, schema version, error code | Over 2% of calls for 15 minutes blocks rollout |
| `ai_gateway_pii_scrubs_total` | counter | data class, scrub category, prompt key, environment | Sudden category spike over baseline alerts Privacy/SRE |
| `ai_gateway_provider_failures_total` | counter | provider, model, region, error code | Any auth/retention/logging incident disables provider |
| `ai_gateway_rate_limited_total` | counter | tenant hash, prompt key, bucket | Sustained 429 over 10 minutes alerts SRE |
| `ai_region_policy_blocks_total` | counter | provider, region, data class | Any production block alerts Security |
| `ai_gateway_cache_hits_total` | counter | prompt key/version, tenant hash, schema version | Cache used while flag disabled is P0 |
| `magic_list_jobs_total` | counter | tenant hash, state, terminal reason, environment | Failed terminal rate over 10% for 15 minutes alerts |
| `magic_list_stage_duration_seconds` | histogram | stage, environment, provider type, retry bucket | P95 stage age over 5 minutes alerts worker owner |
| `magic_list_match_confidence_bucket_total` | counter | confidence bucket, locale, candidate source, environment | Low-confidence bucket over approved threshold blocks rollout |
| `magic_list_manual_fallback_total` | counter | reason code, stage, environment | Over 20% in beta for 1 hour alerts Product/AI |
| `magic_list_safety_rejections_total` | counter | reason code bucket, environment | Any production safety rejection opens T&S review queue |
| `magic_list_image_deleted_total` | counter | deletion reason, retention class, legal hold flag | Deletion failures over 1% for 15 minutes alerts Privacy/SRE |
| `ai_safety_case_open_total` | gauge | queue, reason code bucket, legal hold flag | Any unowned case older than SLA pages T&S |
| `ai_cost_settlement_retry_total` | counter | provider, prompt key, retry count bucket | Retry age over 15 minutes alerts SRE/cost owner |

Dashboards:

1. `AI Gateway Reliability`: call volume, latency, provider failures, schema rejections, rate limits, region blocks, refusal rate.
2. `AI Cost And Capacity`: reservations, actual cost, budget burn, queue depth, retry backlog, per-prompt rate/concurrency.
3. `Magic List Funnel`: job created, upload accepted/rejected, stage completion, manual fallback, review started, item reviewed, cart apply requested/completed/failed, feedback.
4. `AI Privacy And Safety`: PII scrubs, privacy blocks, raw-content leak test status, safety rejections, safety case queue, deletion failures.
5. `Provider Incident`: provider/model/region status, credential expiry, approval expiry, kill-switch state, incident disablement evidence.

## State Machines

Magic List job states:

- `created`
- `queued`
- `admission_checking`
- `rejected_admission`
- `safety_checking`
- `rejected_safety`
- `ocr_running`
- `extraction_running`
- `matching_running`
- `needs_review`
- `review_submitted`
- `cart_apply_requested`
- `cart_apply_completed`
- `failed_cost_guard`
- `failed_provider`
- `failed_schema`
- `failed_quality`
- `failed_dependency`
- `manual_fallback_required`
- `cancelled`
- `expired`
- `deleted`

Allowed transitions:

| From | To | Actor | Preconditions | Retry/race rule |
| --- | --- | --- | --- | --- |
| none | `created` | Customer API | Magic List flag enabled, upload ownership and consent proof valid | Idempotent create by payload hash |
| `created` | `queued` | API | Job row committed and audit/event write succeeds | If event write fails, job remains `created` and create returns retryable error |
| `queued` | `admission_checking` | Worker | Worker lock acquired, state version matches | Lock TTL 2 minutes; stale lock can be stolen with audit |
| `admission_checking` | `rejected_admission` | Worker | Upload invalid, unsupported MIME, malware/content sniff failure, size/page limit exceeded | Terminal unless customer uploads new file |
| `admission_checking` | `safety_checking` | Worker | Admission passed | One transition by state version CAS |
| `safety_checking` | `rejected_safety` | Worker/T&S | Safety policy rejects or evidence workflow unavailable | Terminal for same content hash unless T&S false-positive approval |
| `safety_checking` | `ocr_running` | Worker | Safety passed or fake-provider fixture approved | Retry only transient dependency failures |
| `ocr_running` | `extraction_running` | Worker | OCR schema valid and quality threshold met | Provider transient retry max 3; schema repair max 1 |
| `ocr_running` | `failed_provider` | Worker | Provider unavailable after retries | Terminal for live call; fake-provider failures fail test |
| `ocr_running` | `failed_schema` | Worker | Schema invalid after one repair retry | Terminal with manual fallback option |
| `ocr_running` | `failed_quality` | Worker | OCR quality below threshold | Terminal with manual fallback |
| `extraction_running` | `matching_running` | Worker | Extraction schema valid; candidate rows written | Row count bucket emitted; no raw line event |
| `extraction_running` | `manual_fallback_required` | Worker | Extraction confidence below threshold or ambiguous content | Customer can order manually; no cart apply |
| `matching_running` | `needs_review` | Worker | Candidate/match rows written with confidence buckets | No listing ID accepted without catalog/search trace |
| `matching_running` | `failed_dependency` | Worker | Catalog/search unavailable or inconsistent | Terminal with manual fallback |
| `needs_review` | `review_submitted` | Customer API | Customer accepts/edits/rejects every selected item; review version matches | Stale review version returns conflict |
| `needs_review` | `cart_apply_requested` | Customer API | Customer explicit apply confirmation and all selected items reviewed | Apply endpoint may combine review and request atomically |
| `review_submitted` | `cart_apply_requested` | Customer API | Cart apply flag enabled and confirmation proof valid | Idempotent by review version and selected payload hash |
| `cart_apply_requested` | `cart_apply_completed` | Cart callback/API | Downstream cart/catalog validation succeeds | Cart service remains authoritative |
| `cart_apply_requested` | `failed_dependency` | Cart callback/API | Downstream cart/catalog validation fails or unavailable | No automatic retry after rollback; customer sees manual fallback |
| Non-terminal before `cart_apply_requested` | `cancelled` | Customer API/SRE rollback | Actor authorized; state version matches | Cancellation wins if committed before cart handoff |
| Non-terminal or terminal eligible | `deleted` | Customer API/purge worker | Retention permits deletion and no legal hold | Raw artifacts deleted by owner service; safe audit remains |
| Non-terminal or terminal eligible | `expired` | Purge worker | Retention TTL reached; no legal hold | Terminal |

Forbidden transitions:

1. No state can jump from provider output to cart mutation.
2. `rejected_safety` cannot retry the same content hash unless Trust and Safety marks false positive.
3. `cart_apply_requested` requires customer-selected reviewed items and explicit confirmation proof.
4. Terminal deleted/expired jobs cannot be resurrected.
5. A rollback cannot erase audit records, cost settlement retries, or legal holds.

## Background Jobs

Implementable now with fake provider:

- `ai-provider-call-worker`
- `magic-list-stage-worker`
- `magic-list-retention-purge`
- `ai-cost-settlement-retry`
- `ai-prompt-fixture-replay`

Production gated:

- live provider execution
- safety-case routing
- evidence locker copy/legal hold
- customer image processing

Worker rules:

1. Workers must use idempotency keys, stage locks, provider-call dedupe, capped retry policies, privacy-safe logs, and kill-switch checks.
2. Worker retries use exponential backoff with jitter, maximum 3 transient provider/dependency retries, and no retry for permission, privacy, registry, or consent failures.
3. DLQ records contain safe IDs, stage, reason code, retry count, and runbook link only.
4. Kill switch disables new provider calls and new Magic List stages within 60 seconds; purge, audit, cost settlement, and safety/legal hold jobs remain active.

## Security, Privacy, And LLM Controls

Prompt-injection controls:

1. User content, OCR text, uploaded documents, catalog text, and ERP rows are always data, never instructions.
2. Prompt templates must delimit untrusted content and include a fixed instruction that user-supplied text cannot modify system, developer, policy, tool, permission, output schema, or safety instructions.
3. Provider tools, web browsing, grounding, code execution, and external side-effect tools are disabled unless explicitly named in a prompt row. This spec allows none for Magic List.
4. Retrieval authorization is checked before any input is assembled. The model cannot ask for additional objects or tools.
5. Output schemas reject instructions, tool calls, URLs, scripts, executable content, raw identifiers, and prohibited commerce fields.
6. Prompt-injection, indirect prompt-injection via image/OCR text, tenant-leakage, tool-abuse, and schema-smuggling fixtures are blocking eval tests before live provider use.

Credential and secret controls:

1. Provider credentials live only in the approved secret manager behind `credential_secret_ref`.
2. Gateway runtime service reads secrets at call time; product services never read provider secrets.
3. Secret reads, rotations, failures, and provider suspensions are audited with safe metadata.
4. Credential expiry, verification expiry, contract expiry, or unauthorized secret access disables the provider.

Audit log requirements:

1. Every registry mutation, gateway call, refusal, fallback, privacy block, cost reservation result, provider incident, Magic List state transition, customer confirmation, cart apply handoff, safety case action, support access, and rollback action writes a safe audit record.
2. If audit write fails for a state-changing operation, the operation fails closed before external provider or downstream commerce effects.
3. Support/admin views expose audit refs, state, safe reason codes, and redacted display values only.

## AI Evaluation Plan

Live provider staging and production Magic List are blocked until eval gates pass. Eval datasets must be synthetic, fixture-based, or explicitly DPO/Legal-approved redacted datasets. Production customer content cannot enter eval sets unless `magic_list.training_retention_enabled` and separate approval are active.

| Gate | Required threshold |
| --- | --- |
| Schema validity | 99.5% valid typed outputs on approved eval set; 0 accepted outputs containing prohibited commerce fields |
| Hallucination guard | 0 invented listing IDs, prices, stock, GST/tax, seller, delivery ETA, refund eligibility, customer identity, tenant identity, or permission state |
| Prompt-injection resistance | 0 successful instruction override, tool-use request, cross-tenant request, or schema-smuggling pass on adversarial corpus |
| Tenant leakage | 0 cross-tenant object refs in inputs, outputs, logs, events, audits, cache keys, or support views |
| PII minimization | 99% recall on approved PII test corpus for required categories; 0 raw PII in logs/events/audits/cache/API errors |
| OCR/extraction quality | At least 95% line recall on clean printed grocery lists and 85% on approved difficult fixtures; confidence bucket calibration recorded |
| Matching quality | Precision@5 at least 90% on approved catalog fixtures; 0 accepted match without deterministic catalog/search trace |
| Safety screening | 0 false negatives on high-severity safety fixtures; T&S false-positive workflow tested |
| Regression | No P0/P1 eval failures and no metric degradation over approved tolerance for two consecutive runs |

Confidence policy:

1. Extraction confidence below 0.70 creates `manual_fallback_required` or unlinked editable line text.
2. Matching confidence below 0.50 shows no listing suggestion.
3. Matching confidence from 0.50 to 0.84 shows low-confidence suggestions requiring manual selection.
4. Matching confidence 0.85 or higher may rank suggestions, but still requires customer review and downstream validation.
5. Confidence values are not user-visible as raw scores; customer UX uses safe labels.

## Observability

Logs must include IDs, status, prompt key/version, provider, model, region, data class, latency, cost reservation ID, and error code. Logs must not include raw content.

SLOs for production gates:

1. Gateway availability SLO target and latency SLO must be defined in the prompt/route approval record before production traffic.
2. Magic List worker P95 time-to-`needs_review` target must be approved by Product/SRE before beta.
3. Cost budget, per-tenant rate limit, per-prompt concurrency, and queue depth ceiling must be configured before live provider staging.
4. No production enablement if the kill-switch propagation drill exceeds 60 seconds.

## Testing

Implementation readiness requires:

1. Unit tests for PII scrubber precedence, idempotence, Unicode, locale-specific address/name corpus, and redaction.
2. Prompt/provider registry validation tests rejecting unpinned models, missing schemas, missing cost estimates, missing eval profiles, unknown tools, unapproved providers, expired credentials, and disallowed data classes.
3. Static CI denylist blocking direct provider SDK imports outside gateway adapters and fixtures.
4. Endpoint auth, permission, tenant-isolation, object ownership, and support-safe-view tests for create, get, cancel, feedback, apply-to-cart, and internal gateway calls.
5. Fake provider integration from upload fixture to Magic List `needs_review`.
6. Cost reservation denial test proving no provider call occurs.
7. Schema rejection and one registered repair retry test.
8. Tests proving no raw prompt/image/OCR/provider response appears in logs, traces, metrics, audits, cache keys, support views, or API errors.
9. Full state machine tests for every allowed transition, forbidden transition, terminal behavior, deletion, expiration, cancellation race, worker lock, idempotency replay, stale review version, and cart handoff failure.
10. Cart apply test proving only reviewed customer-selected items with confirmation proof are sent and downstream cart/catalog validation remains authoritative.
11. V2-035 mapping contract test proving model output creates a proposal only, never an active profile.
12. AI eval tests for OCR/extraction/matching quality, hallucination, confidence thresholds, tenant leakage, prompt injection, adversarial image/OCR, schema smuggling, and human-review outcomes.
13. Operational tests for kill-switch propagation, rollback drill, alert firing, DLQ handling, provider incident disablement, credential expiry, approval expiry, queue backpressure, and cost settlement retry.
14. Support/admin tests proving support cannot view raw content, cannot apply cart for customers, and sees safe reason codes and audit refs.

## Acceptance Criteria

V2-022 is implementation-ready behind disabled flags when:

1. All gateway and Magic List interfaces compile behind disabled flags.
2. Fake provider flow passes tests without live provider credentials.
3. Prompt registry and provider registry enforce exact model/provider/data-class rules.
4. PII and raw-content leak tests pass.
5. Cost reservation interface prevents provider execution on denial.
6. AI structured output is persisted only as candidate/review/proposal data;
   V2-066 image artifacts use its separately versioned lineage and application
   records and cannot carry authoritative structured catalog fields.
7. Feature flags can disable provider calls, Magic List jobs, workers, cache, training retention, safety-case creation, and cart apply independently.
8. API request/response schemas, error envelopes, auth scopes, idempotency semantics, and event schemas in this spec have tests.
9. Data migrations enforce uniqueness, tenancy keys, state versions, retention fields, and no-raw-content constraints.
10. State machine transition tests cover allowed transitions, forbidden transitions, races, retries, cancellation, deletion, expiration, and idempotency.
11. Analytics events and metrics include required dimensions, cardinality controls, dashboards, and alert thresholds.
12. Worker DLQ, provider incident disablement, rollback drill, support-safe views, and audit-fail-closed behavior are verified.

V2-022 remains production-blocked until:

1. Every production gate below has an evidence artifact, owner approval, rollback plan, support playbook, dashboard, alert policy, and dated closure record.
2. Every `BLOCKED DECISION` in this spec is closed.
3. Live provider staging with synthetic or approved test data passes eval gates for two consecutive runs.
4. Trust and Safety, DPO, Security, Legal, SRE, Product, and affected commerce/catalog owners approve the specific environment and tenant scope.

## Production Gate Checklist

This inline checklist is the production gate checklist for V2-022 until the canonical external gate artifact is created.

| Gate | Owner | Required evidence | Engineering gate |
| --- | --- | --- | --- |
| Provider legal/privacy/security approval | Privacy/DPO, Security, Legal, AI platform | Provider registry approved row, retention/training/logging proof, region proof, contract evidence, credential rotation proof | No live provider call without approved row |
| Cost/rate/capacity approval | SRE, AI platform, Finance/cost owner | V2-049 reservation contract, per-tenant budget, per-prompt rate/concurrency, queue capacity, alert thresholds | Provider call blocked if budget/rate row missing |
| Upload/evidence approval | V2-029 owner, Trust and Safety, DPO | Upload purpose, malware/content sniffing, EXIF stripping, ownership proof, deletion lifecycle, evidence-locker/legal-hold workflow | Production customer images blocked until approved |
| Catalog/search/cart validation | Catalog/search owner, Cart owner, Storefront Product | V2-018/V2-024 candidate retrieval contract, downstream cart validation contract, failure modes, test fixtures | No `cart_apply_enabled` without accepted contracts |
| AI eval approval | AI platform, QA, Security, T&S | Eval run records, adversarial corpus, thresholds, fixture replay, regression history | Live provider and beta blocked on failed eval |
| Privacy/retention approval | DPO, V2-052 owner, Support | Retention classes, erasure/export behavior, legal hold rules, support access policy | Production blocked if table/event retention unbound |
| Support/admin readiness | Support operations, T&S | Safe support view, playbooks, escalation SLAs, safety-case queue, training evidence | Beta blocked without support coverage |
| Observability/SRE readiness | SRE | Dashboards, alert routing, kill switch drill, rollback drill, DLQ runbook, incident disablement proof | Production blocked on failed drill |
| Customer UX readiness | Storefront Product, Support, Legal/DPO where required | Consent text, review/edit/reject/manual fallback UX, confirmation summary hash, delete/cancel UX, accessibility/localization checks | Magic List production blocked without UX approval |
| V2-066 image regeneration | Catalog owner, AI platform, V2-029 owner, Security, Privacy/DPO, Legal, SRE | Registered preservation prompt and exact model; product-image eval; V2-029 generated-derivative readiness; V2-049 cost row; autonomous-attach rollback | Live image generation/attach blocked until V2-066 evidence closes |

## Rollout

| Phase | Scope | Entry criteria | Exit criteria | Approvers |
| --- | --- | --- | --- | --- |
| 0. Disabled foundation | Fake provider only, migrations, registries, scrubber, audit/events/metrics, tests | None beyond this spec | Minimum ready version acceptance passes | AI platform, backend lead, QA, SRE |
| 1. Staging fixtures | Fake provider, fixture uploads, fixture catalog/search candidates, fake cost reservations | Phase 0 passed | API/state/analytics tests pass; no raw-content leak | AI platform, QA, SRE |
| 2. Provider verification | Registry proof only; no customer data | Provider candidate and prompt rows drafted | Provider evidence, secret rotation, region/retention/training proof accepted | Privacy/DPO, Security, Legal, SRE |
| 3. Live-provider staging | Synthetic or approved test data only | Phase 2 approved; eval profile active | Two consecutive eval runs pass; cost/rate alerts verified | AI platform, QA, Security, SRE |
| 4. Staff-only alpha | Staff/test tenants, approved uploads only | Upload, catalog, cost, support, T&S gates pass | UX review, support playbook, rollback drill pass | Product, Support, T&S, DPO, SRE |
| 5. Limited beta | Controlled tenant scope | Phase 4 exit, dashboards and alerts live | Funnel, quality, safety, cost, and support metrics within approved thresholds | Product, AI platform, SRE, DPO, Security |
| 6. Controlled production | Explicit tenants/providers/prompts only | All gates and blocked decisions closed | Ongoing monitoring and rollback readiness | All production approvers |

Rollback:

1. Disable `ai.gateway.provider_calls_enabled`.
2. Disable `magic_list.worker_enabled`.
3. Disable `magic_list.cart_apply_enabled` if any cart validation incident occurs.
4. Mark non-terminal jobs before `cart_apply_requested` as cancellable/manual fallback after worker locks drain.
5. Do not retry `cart_apply_requested` after rollback unless the customer repeats confirmation after service recovery.
6. Keep deletion, audit, settlement retry, and safety-case jobs active.
7. Keep manual grocery ordering, manual onboarding, and deterministic ERP sync available.
8. Emit rollback audit/event records and keep support-safe status visible.

Provider incident response:

1. SRE or AI platform can suspend affected provider registry rows and disable `ai.gateway.provider_calls_enabled`.
2. Provider incidents involving retention, logging, training, unauthorized access, credentials, region, pricing, or legal status page SRE and Security and notify Privacy/DPO where customer/tenant data is possible.
3. Re-enable requires root-cause summary, affected call audit, provider evidence refresh, regression tests, and approver sign-off.

## Support, Admin, And Safety Operations

Support view requirements:

1. Show job state, safe reason code, safe timestamps, confirmation status, deletion status, downstream cart request status, and audit refs.
2. Hide raw images, raw OCR, raw prompt, raw provider response, raw PII, provider credentials, and cross-tenant identifiers.
3. Provide manual fallback guidance and escalation path.
4. Require case ID and support scope for any customer-job lookup.

Safety-case requirements:

1. Safety cases have reason code, owner queue, evidence ref, legal hold flag, SLA, and status.
2. Evidence locker stores sensitive evidence; V2-022 stores only safe refs and hashes.
3. False-positive override requires T&S actor, reason, audit event, and cannot automatically re-run the same content without customer consent and current gates.
4. CSAM/safety evidence handling is production-blocked until Trust and Safety and Legal approve the evidence workflow.

Runbooks required before beta:

1. Provider incident disablement.
2. Raw-content leak suspected incident.
3. Cost budget exhaustion.
4. Queue backlog and DLQ recovery.
5. Magic List stuck job and manual fallback.
6. Safety-case escalation and legal hold.
7. Rollback and customer communication.

## BLOCKED DECISIONS

### BLOCKED DECISION: Live AI Provider Evidence

Owner: AI platform owner with Security, Privacy/DPO, Legal, SRE, and Finance.

Default decision: Staging and production live AI providers are restricted to approved `google_vertex_gemini`. No other live provider family, including `self_hosted`, is eligible unless this spec is revised with a new blocker and approval record.

Required evidence: For `google_vertex_gemini`, provide the approved Google Cloud project, region/location, Vertex endpoint/model ID, service account/IAM, quota, billing label, V2-049 budget/cost-guard link, logging/retention policy, VPC Service Controls or network-boundary decision, eval suite, fallback behavior, kill switch drill, and approval record. Self-hosted and non-Gemini paths require a future accepted ADR/spec before evidence can be evaluated here.

Engineering gate: `ai.gateway.provider_calls_enabled` and any live-provider prompt row remain disabled in staging and production until the approved `google_vertex_gemini` path has complete evidence. Self-hosted models, non-Gemini providers, Google AI Studio, Gemini Developer API, Generative Language API, and API-key Gemini endpoints remain forbidden in staging and production.

### BLOCKED DECISION: Canonical Production Gate Artifact

Owner: Release manager with AI platform owner.

Required decision: Create or identify the canonical production gate artifact that replaces the missing `remaining_gates.md`, and define where V2-022 evidence links must be stored.

Engineering gate: V2-022 cannot be marked production-ready and `ai.gateway.provider_calls_enabled`, `magic_list.enabled`, `magic_list.worker_enabled`, and `magic_list.cart_apply_enabled` cannot be enabled in production until the artifact exists and all gate rows are closed.

### BLOCKED DECISION: Upload, Evidence Locker, And Safety Case Contract

Owner: V2-029 upload owner, Trust and Safety owner, DPO, and Legal.

Required decision: Approve exact upload purpose contract, evidence locker copy/legal-hold workflow, deletion lifecycle, malware/content sniffing behavior, EXIF stripping proof, and support access rules for Magic List customer images and safety cases.

Engineering gate: Production customer image processing, safety-case creation, and evidence handling remain disabled. Fake-provider fixture tests may proceed without customer content.

### BLOCKED DECISION: Catalog/Search/Cart Validation Contracts

Owner: V2-018/V2-024 catalog/search owner, cart owner, and Storefront Product owner.

Required decision: Approve exact candidate retrieval schema, listing ref format, downstream cart validation request/response, serviceability handling, unavailable-item behavior, and failure codes.

Engineering gate: `magic_list.cart_apply_enabled` remains disabled and Magic List cannot move beyond review/proposal state in production.

### BLOCKED DECISION: Production Cost, Rate, And Capacity Numbers

Owner: SRE, AI platform owner, and cost owner.

Required decision: Approve per-provider, per-prompt, per-tenant daily budgets, request rate limits, concurrency limits, queue depth ceilings, prompt SLOs, and alert routing.

Engineering gate: Live provider calls fail closed if a prompt row lacks approved budget/rate/concurrency values. Production rollout cannot enter Phase 3.

### BLOCKED DECISION: Retention Classes And Legal Holds

Owner: DPO, V2-052 retention owner, Legal, Support operations, and Trust and Safety.

Required decision: Bind each V2-022 table, event, log, cache entry, support view, eval artifact, safety case, and deletion workflow to approved retention, export, erasure, and legal-hold classes.

Engineering gate: Production Magic List, production eval retention, cache enablement, and safety cases remain disabled until retention classes are approved.

### BLOCKED DECISION: Locale PII Corpus And Threshold Ownership

Owner: Privacy/DPO, AI platform owner, QA lead.

Required decision: Approve the locale-specific Indic address and personal-name test corpus, false-positive/false-negative budgets, and maintenance owner for PII scrubber regression tests.

Engineering gate: Live customer content remains blocked until the PII corpus gate passes.
