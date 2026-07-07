spec_id: V2-042
title: V2-042 Resolved Spec: Customer Support Integration and In-App Ticketing
contract_status: Implementation-limited; production blocked
production_enablement_status: Blocked until named gates and blocked decisions close
source_v2_spec: specs_v2/V2-042-customer-support-integration-freshdesk-in-app-ticketing.md
worker_source: blocked_unblock_work/V2-042
generated_at: 2026-06-13

# V2-042 Resolved Spec: Customer Support Integration and In-App Ticketing

Generated: 2026-06-13

## Status

| Status | Value |
|---|---|
| Implementation status | Implementation-limited to local in-app ticketing, fake Freshdesk adapter, schema/API/event contracts, and deterministic tests behind disabled-by-default flags. |
| Production rollout status | Blocked. No live Freshdesk sync, production customer support launch, provider attachment sync, customer email processing, or external NPS prompt is allowed until the blocked decisions and rollout gates in this spec close. |

V2-042 may be implemented only as a gated local support subsystem with deterministic fake-provider behavior. Engineering may build schemas, APIs, generated clients, event contracts, fake adapter, sandbox proof tooling, redaction, order-context snapshots, webhook security interface, ledgers, monitoring, and tests. All customer-facing production use remains blocked.

V2-042 is not production-ready and must not be represented as production-ready while any blocked decision or production rollout gate below remains open.

## Owner

Primary owner: Support/integrations owner.

Required production co-owners: privacy/compliance owner, security owner, support operations owner, Storefront API owner, notifications owner, upload owner, operator-dashboard owner, audit/retention owner.

## Source References

Historic source references listed by the original V2-042 draft on 2026-06-13. This repair did not re-verify current Freshdesk behavior because the repair scope permits reading only this spec, its repair packet, and the shared rewrite contract. Current provider documentation verification is a blocked production decision below.

- Freshdesk API reference: https://developers.freshdesk.com/api/
- Freshdesk automation webhook article: https://support.freshdesk.com/support/solutions/articles/132589-using-webhooks-in-automation-rules
- Freshdesk API rate limits article: https://support.freshdesk.com/support/solutions/articles/225439-what-are-the-rate-limits-for-the-api-calls-to-freshdesk-
- Freshworks Trust Center: https://trust.freshworks.com/
- Freshworks Data Processing Addendum: https://www.freshworks.com/data-processing-addendum/
- Freshworks sub-processors: https://www.freshworks.com/privacy/sub-processor/
- Freshdesk DPA/security FAQ: https://support.freshdesk.com/support/solutions/articles/50000002361-signing-dpa-nda-and-data-compliance-with-freshdesk-

## Summary

V2-042 defines a Zapna-owned support-ticket subsystem for customer in-app tickets, operator-created tickets, WhatsApp/SMS/email handoff boundaries, order-linked support context, SLA tracking, provider event ingestion, and Freshdesk synchronization. Zapna remains the source of truth for tenant isolation, authorization, original support content, PII reveal, order context, audit, retention, customer export boundaries, and refund/return handoff.

Freshdesk is an optional provider workspace. Live provider use is production-gated. Implementation starts with a fake adapter and sandbox verification flow.

## Goals

- Implement local support ticket create/list/detail/reply/close/reopen flows.
- Implement operator/support queue, public replies, internal notes, case assignment, and provider-event recovery surfaces.
- Implement support handoff to V2-011 notifications, V2-029 uploads, V2-038 refund/return/RTO workflows, V2-027 DPDP escalation, and V2-052 audit/retention.
- Implement a provider adapter with `fake`, `sandbox`, and `live` modes.
- Implement Freshdesk API mapping for ticket create, reply, note, status/update, rate-limit handling, and reconciliation.
- Implement Freshdesk webhook verification interface with connection-secret auth, server-owned mapping, event ledger, dedupe, quarantine, and replay.
- Implement PII minimization/redaction for all provider-bound content.
- Implement sanitized order-context snapshots and audited Zapna links for deeper context.

## Non-Goals

- Voice/IVR support.
- ONDC IGM or marketplace grievance flows.
- AI support classification, response generation, or sentiment.
- Direct mutation of refund, payment, invoice, order, return, RTO, or delivery state.
- Direct customer PII forwarding to Freshdesk.
- Production live Freshdesk enablement without DPA/privacy, security, staffing/SLA, channel, and sandbox evidence gates.

## Feature Flags

These flags already exist in the registry and remain disabled by default:

| Flag | Default | Implementation use |
|---|---|---|
| `support.in_app_ticketing.enabled` | disabled | Enables local customer ticket routes after internal proof. |
| `support.freshdesk_sync.enabled` | disabled | Enables provider sync only in fake/sandbox until production gates close. |
| `support.concierge.enabled` | disabled | Enables Zapna support concierge routing only after staffing/SLA gate. |
| `support.email_channel.enabled` | disabled | Enables Zapna-first email intake only after privacy/channel approval. |
| `support.attachment_external_sync.enabled` | disabled | Enables low-risk Freshdesk attachment copies only after privacy/security approval. |
| `support.nps_prompt.enabled` | disabled | Enables NPS prompt dispatch after support/channel readiness. |

## Dependencies

| Spec/System | Role | Implementation treatment |
|---|---|---|
| V2-004 | API, auth, tenant isolation, RLS, idempotency, error envelope | Hard foundation; use generated contracts/fakes until accepted. |
| V2-011 | WhatsApp/SMS/email/push dispatch and inbound routing | Adapter handoff only; no direct provider sends from V2-042. |
| V2-013 | Operator dashboard shell/routes | Support queue/detail/settings/provider-event routes consume V2-042 APIs. |
| V2-026 | Step-up and high-risk action policy | Required for PII reveal, secret rotation, and provider replay. |
| V2-027 | DPDP erasure/complaints | Required for complaint escalation and support data anonymization. |
| V2-029 | Upload service | Required for support upload readiness, malware scan, EXIF stripping, and audited links. |
| V2-038 | Returns/RTO/refunds | V2-042 only links or requests refund intents; V2-038 owns execution. |
| V2-048 | Feature flags/kill switches | Required for all rollout and rollback controls. |
| V2-050 | API versioning and generated clients | Owns route namespace and client compatibility. |
| V2-051 | Event schema registry | Owns support event schema registration. |
| V2-052 | Audit/retention/legal hold | Owns retention classes and legal hold precedence. |
| Freshdesk | External provider | Fake/sandbox implementation allowed; live production blocked until named decisions and rollout gates close. |

## Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, V2-042 build-start scope is limited to local in-app ticketing, deterministic fake Freshdesk adapter behavior, provider contract tests, redaction tests, and support-safe views for QR and BYO-ERP owned-context references. This patch does not authorize live Freshdesk, production customer support launch, customer email processing, external NPS, provider attachment sync, or any merchant-visible per-customer support data beyond the owning specs' existing customer/operator surfaces.

Support may see only redacted QR campaign/touch identifiers and BYO import/reconciliation statuses when those fields are supplied through the owning QR and BYO-ERP specs' authorized support context APIs. V2-042 must not ingest, display, sync, export, log, or send to Freshdesk raw customer attribution, raw device IDs, raw ERP rows, ERP secrets, signed URLs, unredacted QR scan payloads, raw import files, or per-customer merchant-visible attribution data.

The fake adapter must include fixtures proving that QR and BYO support context remains local, redacted, tenant-scoped, and unlinkable outside the authorized support ticket. Freshdesk live mode remains blocked by BD-042-001 through BD-042-004 and G1 through G7; QR/BYO support context cannot be used as a shortcut around those production gates.

## BLOCKED DECISIONS

These decisions block production enablement and implementation lock for provider-dependent behavior. They do not block local fake-adapter contract work.

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| BD-042-001 Freshdesk legal/privacy approval | Privacy/compliance owner with security owner | Approve or reject Freshdesk as a processor, including DPA, sub-processor review, data residency, purpose limitation, retention/deletion support, and whether any customer email processing exception is legally allowed. | Live Freshdesk mode, provider attachment sync, production customer support launch, and any customer email processing remain disabled until signed approval artifact is attached to the release gate. |
| BD-042-002 Freshdesk technical verification | Support/integrations owner with security owner | Re-verify current Freshdesk ticket, conversation, webhook, auth, custom-field, requester, attachment, and rate-limit behavior against current provider docs and sandbox proof. | Provider adapter implementation lock and sandbox-to-live promotion are blocked until the verification record names API versions, tested endpoints, rate-limit headers, webhook delivery behavior, and failure mappings. |
| BD-042-003 Platform dependency acceptance | Platform architecture owner | Confirm accepted contracts for V2-004, V2-011, V2-013, V2-026, V2-027, V2-029, V2-038, V2-048, V2-050, V2-051, and V2-052. | Production pilot is blocked until generated clients, auth/RLS, idempotency, flags, audit, retention, uploads, notification handoff, refund-intent handoff, and event registry compatibility are signed off. |
| BD-042-004 Support operating model | Support operations owner | Approve staffing hours, queue ownership, SLA calendars, off-hours escalation, customer messaging, and incident escalation path. | Any production customer support launch is blocked until the staffed schedule and escalation contacts are configured and tested. |

## Domain Invariants

- Zapna support ticket id is the aggregate id.
- Freshdesk ticket id is an external reference and is never used for authorization.
- Every support row has `tenant_id`.
- Customer-visible rows have `customer_id` or a customer-owned ticket link.
- Webhook payloads are evidence, not authority.
- Tenant mapping comes from `support_freshdesk_connection`, configured Freshdesk domain/group, and Zapna ticket mapping.
- Original message bodies remain in Zapna encrypted storage or encrypted references.
- All Freshdesk-bound content is scrubbed and minimized.
- Internal notes are never returned to customers.
- Support code does not mutate payment, refund, return, RTO, invoice, or order state directly.
- Cache/Redis may reduce duplicate notifications but cannot be the correctness store for SLA or provider event dedupe.
- State-changing routes must write the authoritative Zapna table first, emit audit in the same transaction boundary when required, then enqueue provider/event work from the durable outbox.
- Freshdesk webhooks, reconciliation rows, and provider responses can propose mapped changes only after Zapna ticket mapping, tenant connection, signature/replay checks, and transition rules pass.
- Support analytics and dashboards consume registered support events and operational metrics; they are not source of truth for ticket state.

## Source of Truth and Mutation Ownership

| State | Source of truth | Allowed writers | Read consumers | Audit requirement | Rollback/degraded behavior |
|---|---|---|---|---|---|
| Ticket identity, tenant, customer, status, priority, assignment, SLA policy version, sync state | `support_ticket` | Customer support API, operator support API, provider event processor after transition validation, SLA monitor for SLA fields only | Customer app, operator dashboard, support dashboards, provider sync jobs | Append `support_audit_event` for create, status, priority, assignment, close, reopen, escalation, sync-state change | Disabling `support.freshdesk_sync.enabled` preserves local writes and sets provider work to `paused`; no local history is deleted. |
| Public and internal messages | `support_message` encrypted original refs plus scrubbed body | Customer reply API, operator reply/note API, provider event processor for inbound provider replies after mapping | Customer public thread, operator thread, provider sync jobs | Audit message create with actor, visibility, scrubber result, and idempotency key; never audit raw body | If provider sync is off, messages remain local and queued provider work is paused. |
| Linked order/refund/return/RTO/payment context | `support_ticket_link` plus `support_order_context_snapshot` | Server-side linking service only; V2-038 owns refund execution | Operator dashboard, Freshdesk redaction note generator | Audit link create/remove and snapshot generation with source object refs | Degraded dependency returns `424 DEPENDENCY_UNAVAILABLE`; ticket creation can proceed without optional snapshot if customer did not require the order link. |
| Freshdesk connection and provider mapping | `support_freshdesk_connection` and `support_ticket.freshdesk_ticket_id` | Admin connection APIs, provider sync jobs | Provider adapter, webhook parser, admin settings | Audit create, verify, secret rotate, enable/disable, mode change, and provider id attach | Connection can be disabled without deleting tickets; provider events are quarantined until re-enabled or rejected. |
| Provider event evidence | `support_provider_event` | Webhook endpoint, reconciliation job, replay API | Provider event processor, admin replay view, SRE dashboards | Audit quarantine, replay, reject, and successful mapped mutation | Replay is idempotent by `event_key`; rollback disables processing and keeps ledger rows for later replay. |
| Privacy, retention, legal hold, export state | V2-052 policy plus table-level retention/legal-hold columns in V2-042 tables | Retention purge job, DPO/compliance APIs through V2-027/V2-052 | DPO export, retention job, audit review | Audit legal hold applied/removed, export generated, anonymization, purge skip reason | Legal hold wins over purge; anonymization must be repeatable and preserve aggregate metrics without identifying customer data. |

## Data Model

All tables require `tenant_id uuid not null`, `created_at timestamptz not null`, `updated_at timestamptz not null`, RLS by `tenant_id`, and no raw secrets. UUID columns are server generated. `encrypted_ref` values use `{vault:"support-content", key_id, ciphertext_ref, sha256, created_at}` and are never sent to analytics, logs, metrics, or Freshdesk.

| Table | Required columns | Indexes and constraints | Retention/export handling |
|---|---|---|---|
| `support_ticket` | `id uuid pk`, `tenant_id`, `customer_id uuid null`, `created_by_actor_type`, `created_by_actor_id`, `status support_ticket_status`, `priority support_priority`, `channel support_channel`, `subject_scrubbed text`, `category support_category`, `assigned_team_id uuid null`, `assigned_agent_id uuid null`, `sla_policy_id uuid`, `sla_due_first_response_at timestamptz null`, `sla_due_resolution_at timestamptz null`, `dpdp_case_id uuid null`, `freshdesk_ticket_id text null`, `sync_state support_sync_state`, `provider_mode support_provider_mode`, `closed_at timestamptz null`, `closed_by_actor_type null`, `closed_reason support_close_reason null`, `reopened_at timestamptz null`, `legal_hold_state support_legal_hold_state default 'none'`, `anonymized_at timestamptz null` | `unique(tenant_id, freshdesk_ticket_id) where freshdesk_ticket_id is not null`; `idx_support_ticket_customer(tenant_id, customer_id, updated_at desc)`; `idx_support_ticket_queue(tenant_id, status, priority, sla_due_first_response_at)`; `idx_support_ticket_sync(tenant_id, sync_state, updated_at)` | Retention class `support_ticket_metadata`. Export includes ticket metadata and public scrubbed subject. Anonymization nulls `customer_id`, actor ids where legally allowed, and keeps opaque refs for aggregate reporting. |
| `support_message` | `id uuid pk`, `tenant_id`, `ticket_id uuid`, `visibility support_message_visibility`, `actor_type support_actor_type`, `actor_id uuid null`, `channel support_channel`, `body_encrypted_ref jsonb`, `body_scrubbed text`, `scrubber_version text`, `pii_detected jsonb`, `idempotency_record_scope text null`, `idempotency_record_ref_hash text null`, `provider_conversation_id text null`, `sync_state support_sync_state`, `legal_hold_state`, `anonymized_at timestamptz null` | `fk(ticket_id)`, support lookup index `idx_support_message_idempotency_record_ref(tenant_id, idempotency_record_ref_hash)`; `idx_support_message_thread(tenant_id, ticket_id, created_at)` | Retention class `support_message_content`. Export includes customer-visible scrubbed body and attachment refs only. Anonymization removes actor/customer link and encrypted content unless legal hold blocks purge. |
| `support_ticket_link` | `id uuid pk`, `tenant_id`, `ticket_id uuid`, `link_type support_link_type`, `link_id uuid`, `public_ref text null`, `created_by_actor_type`, `created_by_actor_id` | `unique(tenant_id, ticket_id, link_type, link_id)`; `idx_support_link_lookup(tenant_id, link_type, link_id)` | Retention class `support_context_link`. Export includes customer-visible links only. Deleted/anonymized when linked object policy requires and no legal hold applies. |
| `support_order_context_snapshot` | `id uuid pk`, `tenant_id`, `ticket_id uuid`, `order_id uuid`, `snapshot_version int`, `context_scrubbed_json jsonb`, `source_hash text`, `generated_by_actor_type`, `legal_hold_state` | `unique(tenant_id, ticket_id, order_id, snapshot_version)`; `idx_support_context_ticket(tenant_id, ticket_id)` | Retention class `support_context_snapshot`. No address, geocode, payment instrument, phone, email, or full item names. Export includes only scrubbed snapshot. |
| `support_freshdesk_connection` | `id uuid pk`, `tenant_id`, `provider_domain text`, `provider_mode support_provider_mode`, `verified_state support_connection_state`, `secret_ref text`, `webhook_secret_ref text`, `webhook_secret_version int`, `rotation_grace_until timestamptz null`, `group_mapping_json jsonb`, `custom_field_mapping_json jsonb`, `enabled_at timestamptz null`, `disabled_at timestamptz null`, `last_verified_at timestamptz null` | `unique(tenant_id, provider_domain, provider_mode)`; check secret fields are refs, not raw values | Retention class `support_provider_config`. Not customer-exportable. Audit-only after deletion; secrets destroyed through secret manager. |
| `support_provider_event` | `id uuid pk`, `tenant_id`, `connection_id uuid`, `provider text`, `event_key text`, `received_at timestamptz`, `provider_ticket_id text null`, `zapna_ticket_id uuid null`, `state support_provider_event_state`, `http_status_returned int`, `raw_body_sha256 text`, `redacted_headers_json jsonb`, `payload_scrubbed_json jsonb`, `error_code text null`, `replay_count int default 0`, `processed_at timestamptz null` | `unique(provider, connection_id, event_key)`; `idx_provider_event_state(tenant_id, state, received_at)` | Retention class `support_provider_event_evidence`. Raw bodies are not stored. Export excludes provider evidence except user-visible provider-originated replies. |
| `support_sla_policy` | `id uuid pk`, `tenant_id`, `version int`, `timezone text default 'Asia/Kolkata'`, `business_hours_json jsonb`, `severity_thresholds_json jsonb`, `escalation_matrix_json jsonb`, `active_from timestamptz`, `active_to timestamptz null` | `unique(tenant_id, version)`; no overlapping active windows per tenant | Retention class `support_policy_config`. Not customer-exportable. |
| `support_sla_breach` | `id uuid pk`, `tenant_id`, `ticket_id uuid`, `breach_type support_sla_breach_type`, `severity support_priority`, `window_start_at timestamptz`, `breached_at timestamptz`, `alert_key text`, `escalated_to text`, `acknowledged_at timestamptz null` | `unique(tenant_id, ticket_id, breach_type, window_start_at)`; `idx_sla_breach_open(tenant_id, acknowledged_at, breached_at)` | Retention class `support_sla_evidence`. Export includes breach metadata if customer-visible SLA is part of support policy. |
| `support_audit_event` | `id uuid pk`, `tenant_id`, `ticket_id uuid null`, `actor_type`, `actor_id uuid null`, `action text`, `target_type text`, `target_id uuid null`, `purpose text null`, `reason text null`, `safe_summary_json jsonb`, `request_id text`, `created_at` | Append-only; `idx_support_audit_ticket(tenant_id, ticket_id, created_at)`; `idx_support_audit_actor(tenant_id, actor_type, actor_id, created_at)` | Retention class `support_audit`. No raw bodies. Legal hold can extend retention. |
| `support_nps_response` | `id uuid pk`, `tenant_id`, `ticket_id uuid`, `customer_hash text`, `token_hash text`, `score int`, `comment_scrubbed text null`, `submitted_at timestamptz`, `anonymized_at timestamptz null` | `unique(tenant_id, ticket_id)`; `unique(token_hash)`; check `score between 0 and 10` | Retention class `support_feedback`. Export includes own response. Anonymization removes customer hash and token hash. |

Required enum values:

| Enum | Values |
|---|---|
| `support_ticket_status` | `new`, `open`, `pending_customer`, `pending_internal`, `escalated`, `dpdp_review`, `resolved`, `closed` |
| `support_priority` | `low`, `normal`, `high`, `urgent` |
| `support_sync_state` | `not_applicable`, `pending`, `synced`, `paused`, `retrying`, `failed`, `quarantined` |
| `support_channel` | `in_app`, `operator_created`, `whatsapp_handoff`, `sms_handoff`, `email_handoff`, `freshdesk_webhook` |
| `support_message_visibility` | `public`, `internal` |
| `support_actor_type` | `customer`, `tenant_operator`, `zapna_support`, `platform_admin`, `dpo_compliance`, `system`, `freshdesk_provider` |
| `support_link_type` | `order`, `return`, `refund`, `rto`, `payment`, `delivery`, `incident`, `dpdp_case` |
| `support_provider_mode` | `fake`, `sandbox`, `live` |
| `support_provider_event_state` | `received`, `duplicate`, `authenticated`, `quarantined`, `processed`, `failed`, `replayed`, `rejected` |
| `support_close_reason` | `customer_closed`, `operator_resolved`, `duplicate`, `spam_or_abuse`, `auto_closed_after_idle`, `dpdp_transferred` |
| `support_connection_state` | `unverified`, `verified`, `misconfigured`, `disabled` |
| `support_legal_hold_state` | `none`, `held`, `released` |
| `support_sla_breach_type` | `first_response`, `resolution`, `dpdp_response`, `sync_backlog` |

Migration order:

1. Create enums and tables with RLS deny-by-default.
2. Add generated client schemas and problem+json fixtures.
3. Deploy fake adapter and background jobs with all flags disabled.
4. Backfill is not required for greenfield V2-042. If any pre-existing support rows exist, a migration assessment must count rows by tenant and either migrate them into `support_ticket` with `provider_mode='fake'` or attach a `BLOCKED DECISION` before rollout.
5. Run restore test from backup into a staging environment and verify ticket, message, provider event, audit, and legal-hold rows preserve referential integrity.

## Ticket Lifecycle and SLA Contract

Status transition rules are deterministic and enforced by the API and provider event processor. Invalid transitions return `409 SUPPORT_INVALID_STATUS_TRANSITION` with `current_status`, `requested_status`, and `allowed_transitions`.

| From | To | Actor | Preconditions | Side effects |
|---|---|---|---|---|
| none | `new` | customer, tenant_operator, zapna_support | Valid tenant, actor permission, optional link authorized, idempotency key accepted | Insert ticket, first public message if body supplied, audit `support.ticket.created`, emit `support.ticket.created.v1`, enqueue provider create if sync enabled. |
| `new` | `open` | tenant_operator, zapna_support, system provider mapping | First human/support response or assignment accepted | Set first-response timestamp if unset, audit, emit status changed. |
| `new`, `open` | `pending_customer` | tenant_operator, zapna_support | Public reply sent to customer and no DPDP case in active review | Set customer-waiting state, audit, emit status changed. |
| `new`, `open`, `pending_internal`, `pending_customer` | `pending_internal` | tenant_operator, zapna_support, system dependency handoff | Internal dependency, refund-intent, upload-review, or provider-sync wait recorded | Audit reason and dependency ref. |
| `new`, `open`, `pending_customer`, `pending_internal` | `escalated` | tenant_operator, zapna_support, SLA monitor | Escalation reason provided or SLA breach row inserted | Insert/attach `support_sla_breach` when applicable, alert support lead, emit `support.ticket.escalated.v1`. |
| any non-closed | `dpdp_review` | dpo_compliance, zapna_support | DPDP complaint/case ref present | Link `dpdp_case`, block normal close, route to compliance queue, emit escalation event. |
| `open`, `pending_customer`, `pending_internal`, `escalated` | `resolved` | tenant_operator, zapna_support | Resolution summary present; no active `dpdp_review` | Audit resolution, enqueue optional NPS only if flag and channel approved. |
| `resolved` | `closed` | customer, tenant_operator, zapna_support, system auto-close | Manual close reason required except customer self-close; no active DPDP review; auto-close only after idle window | Set `closed_at`, `closed_reason`, audit, emit `support.ticket.closed.v1`. |
| `closed` | `open` | customer, tenant_operator, zapna_support | Reopen within 14 calendar days of `closed_at`, or operator override reason; no legal hold conflict | Set `reopened_at`, clear close fields, audit, emit `support.ticket.reopened.v1`. |
| any | any | freshdesk_provider | Mapped provider event authenticated and transition legal for `system provider mapping` | Apply only if local transition is legal; otherwise quarantine event with `SUPPORT_PROVIDER_TRANSITION_REJECTED`. |

Additional lifecycle rules:

- Customer close is allowed only for the customer's own ticket in `resolved` or `pending_customer`.
- DPDP review blocks normal close, auto-close, NPS prompt, and provider status close until DPO/compliance records `dpdp_transferred` or releases the case.
- Auto-close is disabled until BD-042-004 approves the support operating model. If approved, it may close only `resolved` tickets after 7 full calendar days without customer reply.
- Reopen after 14 days requires operator or Zapna support capability plus reason. Customer attempts after the window return `409 SUPPORT_REOPEN_WINDOW_EXPIRED`.
- `spam_or_abuse` closure is operator-only, must keep audit evidence, and must not delete customer-visible history.

Default SLA policy for internal proof and pilot proposals:

| Priority | First response target | Resolution target | Business hours | Escalation |
|---|---|---|---|---|
| `urgent` | 30 minutes | 4 business hours | Support calendar in `support_sla_policy`, timezone `Asia/Kolkata` | Breach alerts support lead immediately and repeats every 30 minutes while unacknowledged. |
| `high` | 2 business hours | 1 business day | Same policy calendar | Breach alerts assigned team and support lead. |
| `normal` | 8 business hours | 3 business days | Same policy calendar | Breach alerts assigned team. |
| `low` | 1 business day | 5 business days | Same policy calendar | Breach appears in SLA dashboard; alert only if queue age exceeds 2 business days. |
| `dpdp_review` | 24 clock hours | Compliance-defined deadline | Clock hours, not business hours | DPO/compliance owner alerted on creation and breach. |

The production SLA calendar, off-hours contacts, and customer-facing SLA promises remain blocked by BD-042-004. Tests must use deterministic fixture calendars for Asia/Kolkata, weekends, holidays, DST-free behavior, and boundary timestamps.

## API Contract

All APIs use V2-050 problem+json errors and idempotency for mutations.

Common API rules:

- Authentication and tenant resolution come from V2-004. Request body `tenant_id`, `customer_id`, and actor ids are ignored if supplied by clients; the server derives them from auth and route context.
- Mutating routes require `Idempotency-Key` with 8 to 128 visible ASCII characters. V2-004 `idempotency_record (tenant_id, scope, key)` is the only authority for replay, canonical fingerprint comparison, and stored responses. Support tables may keep non-authoritative `idempotency_record_scope` and `idempotency_record_ref_hash` audit refs only; ticket/message business uniqueness is separate and is not an idempotency substitute.
- List routes use `limit` from 1 to 100 and opaque `cursor`. Responses use `{ "items": [], "next_cursor": "..." }`.
- All error responses use `application/problem+json` with `type`, `title`, `status`, `code`, `detail`, `request_id`, and optional `fields`.
- Generated clients must be produced from the OpenAPI schema before implementation is accepted. Contract tests compare checked-in request/response fixtures against generated clients for customer, operator, admin, webhook, and provider-event replay APIs.

Required OpenAPI components:

```json
{
  "SupportTicketCreateRequest": {
    "type": "object",
    "required": ["subject", "message_body"],
    "additionalProperties": false,
    "properties": {
      "subject": { "type": "string", "minLength": 3, "maxLength": 160 },
      "message_body": { "type": "string", "minLength": 1, "maxLength": 8000 },
      "priority": { "enum": ["low", "normal", "high", "urgent"], "default": "normal" },
      "category": { "type": "string", "maxLength": 64 },
      "links": {
        "type": "array",
        "maxItems": 5,
        "items": {
          "type": "object",
          "required": ["link_type", "link_id"],
          "additionalProperties": false,
          "properties": {
            "link_type": { "enum": ["order", "return", "refund", "rto", "payment", "delivery", "incident", "dpdp_case"] },
            "link_id": { "type": "string", "format": "uuid" }
          }
        }
      },
      "upload_ids": { "type": "array", "maxItems": 10, "items": { "type": "string", "format": "uuid" } }
    }
  },
  "SupportMessageCreateRequest": {
    "type": "object",
    "required": ["message_body"],
    "additionalProperties": false,
    "properties": {
      "message_body": { "type": "string", "minLength": 1, "maxLength": 8000 },
      "upload_ids": { "type": "array", "maxItems": 10, "items": { "type": "string", "format": "uuid" } }
    }
  },
  "SupportTicketResponse": {
    "type": "object",
    "required": ["ticket_id", "status", "priority", "channel", "subject_scrubbed", "links", "sync_state", "created_at", "updated_at"],
    "properties": {
      "ticket_id": { "type": "string", "format": "uuid" },
      "status": { "enum": ["new", "open", "pending_customer", "pending_internal", "escalated", "dpdp_review", "resolved", "closed"] },
      "priority": { "enum": ["low", "normal", "high", "urgent"] },
      "channel": { "enum": ["in_app", "operator_created", "whatsapp_handoff", "sms_handoff", "email_handoff", "freshdesk_webhook"] },
      "subject_scrubbed": { "type": "string" },
      "links": { "type": "array" },
      "sync_state": { "enum": ["not_applicable", "pending", "synced", "paused", "retrying", "failed", "quarantined"] },
      "sla": { "type": "object" },
      "created_at": { "type": "string", "format": "date-time" },
      "updated_at": { "type": "string", "format": "date-time" }
    }
  },
  "SupportTicketDetailResponse": {
    "allOf": [
      { "$ref": "#/components/schemas/SupportTicketResponse" },
      {
        "type": "object",
        "required": ["messages"],
        "properties": {
          "messages": {
            "type": "array",
            "items": {
              "type": "object",
              "required": ["message_id", "visibility", "actor_type", "body_scrubbed", "created_at"],
              "properties": {
                "message_id": { "type": "string", "format": "uuid" },
                "visibility": { "enum": ["public", "internal"] },
                "actor_type": { "enum": ["customer", "tenant_operator", "zapna_support", "platform_admin", "dpo_compliance", "system", "freshdesk_provider"] },
                "body_scrubbed": { "type": "string" },
                "created_at": { "type": "string", "format": "date-time" }
              }
            }
          }
        }
      }
    ]
  }
}
```

Operator-only schemas:

| Route | Request schema | Response schema | Required errors |
|---|---|---|---|
| `POST /v1/operator/support/tickets` | `SupportTicketCreateRequest` plus `customer_id uuid` and optional `assigned_team_id uuid`; server verifies same tenant | `SupportTicketDetailResponse` | `403 SUPPORT_PERMISSION_DENIED`, `404 CUSTOMER_NOT_FOUND`, `422 SUPPORT_LINK_NOT_ALLOWED`, `424 SUPPORT_DEPENDENCY_UNAVAILABLE` |
| `POST /v1/operator/support/tickets/{ticket_id}/public-replies` | `SupportMessageCreateRequest` plus optional `set_status` in `open`, `pending_customer`, `resolved` | `SupportTicketDetailResponse` | `404 SUPPORT_TICKET_NOT_FOUND`, `409 SUPPORT_INVALID_STATUS_TRANSITION`, `422 SUPPORT_SCRUBBER_REJECTED` |
| `POST /v1/operator/support/tickets/{ticket_id}/internal-notes` | `{ "message_body": "...", "upload_ids": [] }`; visibility forced to `internal` | `SupportTicketDetailResponse` visible only to support actors | `403 SUPPORT_PERMISSION_DENIED`, `422 SUPPORT_SCRUBBER_REJECTED` |
| `PATCH /v1/operator/support/tickets/{ticket_id}` | Partial object with `status`, `priority`, `assigned_team_id`, `assigned_agent_id`, `closed_reason`, `reason`; all fields optional but at least one required | `SupportTicketResponse` | `409 SUPPORT_INVALID_STATUS_TRANSITION`, `422 SUPPORT_REASON_REQUIRED` |
| `POST /v1/operator/support/tickets/{ticket_id}/escalate` | `{ "target": "support_lead|dpo_compliance|refund_ops|security", "reason": "..." }` | `SupportTicketResponse` | `422 SUPPORT_ESCALATION_TARGET_INVALID` |
| `POST /v1/operator/support/tickets/{ticket_id}/refund-intents` | `{ "linked_order_id": "uuid", "reason": "...", "requested_amount_paise": 0 }`; V2-038 validates execution | `{ "handoff_id": "uuid", "status": "requested" }` | `424 REFUND_HANDOFF_UNAVAILABLE`; V2-042 never mutates refund state |
| `POST /v1/operator/support/tickets/{ticket_id}/pii-reveal-sessions` | `{ "purpose": "...", "case_id": "uuid", "fields": ["phone","email","address"] }` | `{ "reveal_session_id": "uuid", "expires_at": "date-time" }` | `403 STEP_UP_REQUIRED`, `403 SUPPORT_PII_REVEAL_DENIED`, `424 AUDIT_UNAVAILABLE` |

### Customer APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/customer/support/tickets` | List own tickets with cursor pagination. |
| POST | `/v1/customer/support/tickets` | Create own ticket with optional order and upload links. |
| GET | `/v1/customer/support/tickets/{ticket_id}` | Read own public thread only. |
| POST | `/v1/customer/support/tickets/{ticket_id}/messages` | Add own public reply. |
| POST | `/v1/customer/support/tickets/{ticket_id}/close` | Close own ticket when legal transition allows. |
| POST | `/v1/customer/support/tickets/{ticket_id}/reopen` | Reopen within configured window. |
| POST | `/v1/customer/support/nps` | Submit NPS prompt token. |

Customer route schemas and errors:

| Route | Request schema | Response schema | Required errors |
|---|---|---|---|
| `GET /v1/customer/support/tickets` | Query `limit`, `cursor`, optional `status` enum | `{ "items": [SupportTicketResponse], "next_cursor": string|null }` | `401 AUTH_REQUIRED`; never leaks existence of other-customer tickets |
| `POST /v1/customer/support/tickets` | `SupportTicketCreateRequest` | `201 SupportTicketDetailResponse` | `409 idempotency.key_reuse`, `422 SUPPORT_SCRUBBER_REJECTED`, `422 SUPPORT_LINK_NOT_ALLOWED`, `429 SUPPORT_RATE_LIMITED`, `424 AUDIT_UNAVAILABLE` |
| `GET /v1/customer/support/tickets/{ticket_id}` | Path only | `SupportTicketDetailResponse` with public messages only | `404 SUPPORT_TICKET_NOT_FOUND` for missing or unauthorized |
| `POST /v1/customer/support/tickets/{ticket_id}/messages` | `SupportMessageCreateRequest` | `201 SupportTicketDetailResponse` | `409 SUPPORT_TICKET_CLOSED`, `422 SUPPORT_SCRUBBER_REJECTED`, `429 SUPPORT_RATE_LIMITED` |
| `POST /v1/customer/support/tickets/{ticket_id}/close` | `{ "reason": "customer_closed" }` optional | `SupportTicketResponse` | `409 SUPPORT_INVALID_STATUS_TRANSITION`, `409 SUPPORT_DPDP_REVIEW_ACTIVE` |
| `POST /v1/customer/support/tickets/{ticket_id}/reopen` | `{ "message_body": "..." }` optional | `SupportTicketDetailResponse` | `409 SUPPORT_REOPEN_WINDOW_EXPIRED`, `409 SUPPORT_DPDP_REVIEW_ACTIVE` |
| `POST /v1/customer/support/nps` | `{ "token": "opaque", "score": 0, "comment": "optional" }` | `{ "submitted": true }` | `410 SUPPORT_NPS_TOKEN_EXPIRED`, `409 SUPPORT_NPS_ALREADY_SUBMITTED`, `422 SUPPORT_SCRUBBER_REJECTED` |

### Operator and Support APIs

| Method | Path | Capability |
|---|---|---|
| GET | `/v1/operator/support/tickets` | `support.ticket.read` |
| POST | `/v1/operator/support/tickets` | `support.ticket.write` |
| GET | `/v1/operator/support/tickets/{ticket_id}` | `support.ticket.read` |
| POST | `/v1/operator/support/tickets/{ticket_id}/public-replies` | `support.ticket.reply` |
| POST | `/v1/operator/support/tickets/{ticket_id}/internal-notes` | `support.ticket.note` |
| PATCH | `/v1/operator/support/tickets/{ticket_id}` | `support.ticket.write` |
| POST | `/v1/operator/support/tickets/{ticket_id}/escalate` | `support.ticket.escalate` |
| POST | `/v1/operator/support/tickets/{ticket_id}/refund-intents` | `support.refund.request` and V2-038 handoff |
| POST | `/v1/operator/support/tickets/{ticket_id}/pii-reveal-sessions` | `support.context.pii_reveal` plus purpose/audit/step-up where required |

### Admin APIs

| Method | Path | Capability | Purpose |
|---|---|---|---|
| POST | `/v1/admin/support/freshdesk-connections` | `support.integration.write` + step-up | Create connection from secret refs and provider scope. |
| POST | `/v1/admin/support/freshdesk-connections/{connection_id}/verify` | `support.integration.write` | Verify account, custom fields, group mapping, and sandbox callback setup. |
| POST | `/v1/admin/support/freshdesk-connections/{connection_id}/rotate-secret` | `support.integration.write` + step-up | Rotate secret refs and emit audit. |
| POST | `/v1/admin/support/provider-events/{event_id}/replay` | `support.integration.replay` + reason | Replay quarantined/failed provider event idempotently. |

Admin route schemas:

| Route | Request schema | Response schema | Required errors |
|---|---|---|---|
| `POST /v1/admin/support/freshdesk-connections` | `{ "provider_domain": "tenant.freshdesk.com", "provider_mode": "fake|sandbox|live", "secret_ref": "...", "webhook_secret_ref": "...", "group_mapping": {}, "custom_field_mapping": {} }`; `live` rejected until gates close | `support_freshdesk_connection` public config without secrets | `403 STEP_UP_REQUIRED`, `409 SUPPORT_LIVE_PROVIDER_BLOCKED`, `422 SUPPORT_PROVIDER_CONFIG_INVALID` |
| `POST /v1/admin/support/freshdesk-connections/{connection_id}/verify` | `{ "expected_domain": "...", "callback_probe": true }` | `{ "verified_state": "verified|misconfigured", "checked_at": "date-time", "evidence_id": "uuid", "failures": [] }` | `424 SUPPORT_PROVIDER_UNAVAILABLE`, `422 SUPPORT_PROVIDER_FIELD_MISSING` |
| `POST /v1/admin/support/freshdesk-connections/{connection_id}/rotate-secret` | `{ "new_secret_ref": "...", "new_webhook_secret_ref": "...", "grace_period_minutes": 0 }`; max grace 60 minutes | `{ "webhook_secret_version": 2, "rotation_grace_until": "date-time|null" }` | `403 STEP_UP_REQUIRED`, `422 SUPPORT_SECRET_REF_INVALID` |
| `POST /v1/admin/support/provider-events/{event_id}/replay` | `{ "reason": "...", "dry_run": false }` | `{ "event_id": "uuid", "state": "processed|quarantined|rejected", "mutation_applied": true|false }` | `409 SUPPORT_EVENT_ALREADY_PROCESSING`, `429 SUPPORT_REPLAY_RATE_LIMITED` |

### Freshdesk Webhook API

| Method | Path | Auth | Response contract |
|---|---|---|---|
| POST | `/v1/webhooks/freshdesk/{connection_id}` | Opaque connection id plus `X-Zapna-Timestamp`, `X-Zapna-Nonce`, `X-Zapna-Signature-Version`, and `X-Zapna-Signature` HMAC headers derived from the configured webhook secret ref | `200` success/duplicate; `202` authenticated quarantine; `401` invalid signature/expired timestamp/replayed nonce; `429` only for abusive unauthenticated traffic. |

Zapna must prefer `202 quarantine` over provider retry storms when an authenticated event cannot be mapped safely.

Webhook security contract:

- Signature canonical string: `{method}\n{path}\n{timestamp}\n{nonce}\n{sha256(raw_body)}`.
- `X-Zapna-Signature` is lowercase hex `HMAC-SHA256(canonical_string, active_webhook_secret)`.
- Timestamp replay window is 300 seconds. Nonce uniqueness is enforced per `connection_id` and `webhook_secret_version` for 24 hours in durable storage; cache may only accelerate rejection.
- During secret rotation, the previous secret is accepted only until `rotation_grace_until`, and accepted events record the version used.
- Invalid signature stores only minimal rejected metadata: connection id hash, timestamp, nonce hash, raw body hash, request id, and rejection code. Raw body is discarded.
- Authenticated events are converted to `support_provider_event` before processing. Processing is asynchronous and idempotent.

Freshdesk webhook payload normalized schema:

```json
{
  "provider": "freshdesk",
  "provider_event_id": "opaque-or-derived",
  "provider_ticket_id": "12345",
  "provider_conversation_id": "67890",
  "event_type": "ticket_created|ticket_updated|reply_created|note_created|status_changed",
  "occurred_at": "2026-06-13T10:30:00+05:30",
  "provider_status": "open",
  "provider_priority": "high",
  "custom_fields": {
    "cf_zapna_ticket_id": "uuid",
    "cf_zapna_tenant_ref": "tenant_public_ref",
    "cf_zapna_sync_version": 1
  },
  "body_scrubbed": "optional scrubbed text",
  "attachments": []
}
```

`event_key` is `sha256(provider + connection_id + provider_event_id)` when the provider event id is present; otherwise it is `sha256(provider + connection_id + provider_ticket_id + provider_conversation_id + event_type + occurred_at + sha256(raw_body))`.

## Freshdesk Provider Adapter

Implement an interface equivalent to:

```ts
interface SupportProviderAdapter {
  createTicket(input: RedactedProviderTicketCreate): Promise<ProviderTicketResult>;
  createReply(input: RedactedProviderReplyCreate): Promise<ProviderConversationResult>;
  createNote(input: RedactedProviderNoteCreate): Promise<ProviderConversationResult>;
  updateTicket(input: RedactedProviderTicketUpdate): Promise<ProviderTicketResult>;
  verifyConnection(input: ProviderConnectionRef): Promise<ProviderVerificationResult>;
  parseWebhook(input: ProviderWebhookInput): Promise<ProviderWebhookVerificationResult>;
}
```

Adapter input/output contracts:

```ts
type RedactedProviderTicketCreate = {
  connection_id: string;
  tenant_public_ref: string;
  zapna_ticket_id: string;
  subject_scrubbed: string;
  body_scrubbed: string;
  priority: "low" | "normal" | "high" | "urgent";
  channel: "in_app" | "operator_created" | "whatsapp_handoff" | "sms_handoff" | "email_handoff";
  custom_fields: {
    cf_zapna_ticket_id: string;
    cf_zapna_tenant_ref: string;
    cf_zapna_customer_ref?: string;
    cf_zapna_order_ref?: string;
    cf_zapna_channel: string;
    cf_zapna_sync_version: number;
  };
  requester: { type: "zapna_relay"; relay_address: string };
};

type ProviderTicketResult = {
  ok: boolean;
  provider_ticket_id?: string;
  provider_sync_version?: number;
  retry_after_seconds?: number;
  rate_limit_reset_at?: string;
  error_code?: "PROVIDER_UNAVAILABLE" | "PROVIDER_RATE_LIMITED" | "PROVIDER_VALIDATION_FAILED" | "PROVIDER_AUTH_FAILED" | "PROVIDER_MAPPING_FAILED";
  redacted_error_detail?: string;
};

type ProviderConversationResult = ProviderTicketResult & {
  provider_conversation_id?: string;
};

type ProviderWebhookVerificationResult = {
  authenticated: boolean;
  duplicate: boolean;
  event_key: string;
  normalized_payload?: object;
  rejection_code?: "SIGNATURE_INVALID" | "TIMESTAMP_EXPIRED" | "NONCE_REPLAYED" | "MAPPING_UNSAFE" | "SCHEMA_INVALID";
};
```

Adapter errors never include raw provider payloads, requester email, phone, address, payment fields, or unsanitized message bodies. `fake` mode must deterministically simulate success, validation error, 429, 5xx, malformed success, duplicate event, and out-of-order webhook cases from fixture inputs.

Required modes:

| Mode | Use | External calls |
|---|---|---|
| `fake` | Default CI/local/dev mode. | None. |
| `sandbox` | Freshdesk proof account only. | Allowed with sandbox credentials and evidence capture. |
| `live` | Production tenant support. | Disabled until production gates close. |

## Freshdesk Field Mapping

Freshdesk custom fields must be verified before sync:

| Field | Value | Rule |
|---|---|---|
| `cf_zapna_ticket_id` | Zapna ticket UUID | Opaque id only. |
| `cf_zapna_tenant_ref` | Non-reversible tenant public ref | No tenant legal name unless approved. |
| `cf_zapna_customer_ref` | Non-reversible support customer ref | No phone/email. |
| `cf_zapna_order_ref` | Public order ref or opaque id | No address/payment data. |
| `cf_zapna_channel` | Channel enum | Non-sensitive. |
| `cf_zapna_sync_version` | Integer | Non-sensitive. |

Freshdesk requester identity rule: V2-042 must always use a Zapna-controlled relay requester address in fake, sandbox, and live modes. Customer email, phone, address, name, or account identifiers must not be sent to Freshdesk as requester identity or custom fields in V2-042. Any future exception for customer email processing requires BD-042-001 approval, a new explicit spec revision, customer notice/consent basis where required, audit evidence, and positive/negative privacy tests. Until then, "direct customer PII forwarding to Freshdesk" means any raw or reversible customer email, phone, address, name, account id, or payment identifier in provider payloads, logs, metrics, custom fields, requester fields, attachments, or webhook ledgers.

## PII Minimization and Redaction

| Data class | Stored in Zapna | Sent to Freshdesk |
|---|---|---|
| Customer message body | Original encrypted ref plus scrubbed text. | Scrubbed text only. |
| Internal note | Original encrypted ref plus scrubbed text. | Scrubbed text only if sync enabled. |
| Phone/email | User/profile service. | Omitted or Zapna relay. |
| Delivery address/geocode | Order/address service. | Omitted; audited Zapna link only. |
| Payment instrument | Payment service. | Omitted. |
| Refund totals | Refund/order service. | Count and total summary only. |
| Uploads | V2-029 object store. | Disabled by default; audited links only. |

Outbound scrubber failure fails closed and emits a privacy alert.

## Retention, Deletion, Export, and Legal Hold

V2-052 owns final retention periods. Until V2-052 production policy is accepted, these are implementation fixtures, not production retention approval:

| Data class | Default fixture retention | Deletion/anonymization behavior | Export boundary | Legal hold precedence |
|---|---|---|---|---|
| Ticket metadata | 730 days after close | Replace `customer_id` and actor ids with null where legally allowed; keep ticket id, tenant id, status, category, timestamps, and non-identifying metrics | Customer export includes own ticket metadata and public status history | Hold blocks anonymization and purge. |
| Message content | 365 days after close | Delete encrypted refs and replace `body_scrubbed` with `[anonymized]`; preserve timestamps and visibility | Customer export includes public messages authored by or shown to customer before anonymization | Hold blocks encrypted ref deletion. |
| Internal notes | 730 days after close | Delete encrypted refs after retention; keep safe audit summary | Not customer-exportable unless required by legal/compliance review | Hold blocks purge. |
| Order context snapshots and links | 365 days after close or linked object retention, whichever is shorter | Delete snapshots and remove optional public refs when linked object policy requires | Export includes only customer-visible scrubbed order refs and statuses | Hold blocks purge. |
| Provider event evidence | 180 days after processing unless held | Keep raw body hash only; delete scrubbed provider payload after retention | Not customer-exportable except provider-originated public reply already stored as message | Hold blocks purge. |
| Audit events | 1095 days or V2-052 policy | Append-only; anonymize actor ids only when V2-052 permits | Export excludes internal audit unless required by DPO/compliance | Hold blocks purge. |
| NPS responses | 365 days after submission | Remove `customer_hash`, `token_hash`, and comment after retention; keep aggregate score by tenant/date bucket | Export includes own response until anonymized | Hold blocks purge. |

Retention job requirements:

- `support.retention_purge` must run idempotently by tenant and retention class.
- Purge candidates with `legal_hold_state='held'` are skipped with `skip_reason='legal_hold'` and audited.
- Customer erasure requests from V2-027 must anonymize V2-042 customer links without deleting evidence required for open disputes, DPDP complaints, fraud/abuse review, or legal hold.
- Provider deletion requests are production-blocked until BD-042-001 confirms Freshdesk deletion support. Before that approval, live provider sync remains disabled.
- Export payloads are generated from Zapna source-of-truth tables only; Freshdesk is never queried as export source of truth.

## Order Context Attachment

Zapna creates `support_order_context_snapshot.context_scrubbed_json` server-side from an allowlist:

```json
{
  "order_ref": "ord_opaque_public_ref",
  "order_status": "out_for_delivery",
  "placed_at": "2026-06-13T10:30:00+05:30",
  "store_ref": "tenant_store_public_ref",
  "delivery_state": "attempted_once",
  "payment_state": "captured",
  "refund_summary": { "count": 1, "total_paise": 24900 },
  "item_summary": {
    "item_count": 12,
    "sensitive_item_names_omitted": true,
    "problem_line_refs": ["line_opaque_1"]
  }
}
```

Freshdesk receives only a generated redaction-banner note plus audited Zapna links for deeper context.

## Permissions

Use the shared permission baseline and enforce object-level authorization on every route.

| Role | Allowed access | Denied access | Required audit |
|---|---|---|---|
| Customer | Create, list, read, reply, close, and reopen own tickets only; view public messages and customer-visible links only | Other customers' tickets; internal notes; provider events; PII reveal; admin/provider settings | Create, reply, close, reopen, NPS submit |
| Tenant operator with `support.ticket.read` | Same-tenant queue/detail, public messages, internal notes, scrubbed order context | Other tenants; PII reveal; provider replay; integration secrets | Reads that reveal linked context are sampled; all exports audited |
| Tenant operator with `support.ticket.write`/`reply`/`note` | Same-tenant create, assignment, status update, public reply, internal note according to capability | DPDP closure override without DPO capability; refund execution; secret rotation | Every mutation |
| Zapna support concierge | Assigned tenant/case only, same capabilities as configured assignment | Unassigned tenant/case; platform-wide browsing | Every read and mutation with assignment id |
| Platform admin | Denied by default; case-scoped access only when assigned support/compliance case grants it | Bulk customer data access; unassigned ticket browsing; raw message body access | Every access, including denied attempts where feasible |
| DPO/compliance | DPDP case-scoped read, legal-hold, export, erasure/anonymization workflow, DPDP closure/release | Provider secret access; unrelated tickets | Every read/mutation with case id and purpose |
| Support integration admin | Connection create/verify/disable/secret rotation, provider event replay | Customer message raw body, unrestricted PII reveal | Step-up and audit for create, rotate, replay, live-mode attempts |
| System jobs | Background processing under service identity and narrow job scope | Human-only PII reveal and manual close reason bypass | Every state mutation and retry terminal failure |

PII reveal requires `support.context.pii_reveal`, purpose, case id, field list, V2-026 step-up where configured, and V2-052 audit availability. If audit is unavailable, reveal fails closed with `424 AUDIT_UNAVAILABLE`.

## Abuse and Rate Limits

| Vector | Control | Error/side effect | Test requirement |
|---|---|---|---|
| Customer ticket spam | Per-customer and per-tenant sliding limits for create and reply; operator override requires reason | `429 SUPPORT_RATE_LIMITED`; emit abuse metric without raw body | Boundary tests for allowed, limited, and reset windows |
| Attachment abuse | V2-029 malware scan, MIME allowlist, size quota, EXIF stripping, and support review state before links display | `422 SUPPORT_ATTACHMENT_REJECTED`; no provider sync | Fake upload tests for malware, oversized, disallowed MIME, EXIF |
| NPS token replay | Single-use `token_hash`, 14-day expiry, ticket/customer binding, score range validation | `410 SUPPORT_NPS_TOKEN_EXPIRED` or `409 SUPPORT_NPS_ALREADY_SUBMITTED` | Replay and expired token tests |
| Provider replay abuse | Durable nonce/event-key uniqueness, replay API throttled by actor and event, reason required | `429 SUPPORT_REPLAY_RATE_LIMITED`; audit denied replay | Replay throttle and duplicate event tests |
| Scrubber bypass attempt | Server-side scrubber on every outbound provider payload and analytics/comment field | `422 SUPPORT_SCRUBBER_REJECTED`; privacy alert on scrubber unavailable | Fixtures for phone, email, GSTIN, PAN, Aadhaar, UPI VPA, IFSC, cards, address |

## Background Jobs

| Job | Purpose |
|---|---|
| `support.freshdesk.create_ticket` | Sync redacted local ticket to provider in fake/sandbox/live mode. |
| `support.freshdesk.sync_message` | Sync redacted public reply or internal note. |
| `support.freshdesk.sync_status` | Sync mapped status/priority/custom fields. |
| `support.webhook.process_event` | Process authenticated provider event ledger row. |
| `support.freshdesk.reconcile` | Poll provider updates within rate limits and repair missed callbacks. |
| `support.sla_monitor` | Insert durable breach rows and enqueue alerts. |
| `support.retention_purge` | Apply V2-052 retention/legal hold/anonymization rules. |
| `support.nps_prompt` | Send optional post-resolution prompt through V2-011 when enabled. |

## Event, Analytics, Metrics, and Dashboards

V2-051 owns schema registration. V2-042 owns event production and privacy-safe payloads. Events are emitted only after the authoritative Zapna transaction commits. Event emission failure records an outbox retry; state mutation must not be reported as complete to downstream dashboards until the event is published or permanently failed with alert.

| Event | Producer | Consumers | Payload schema | Error behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| `support.ticket.created.v1` | Customer/operator API | Notifications, analytics, operator dashboard | `event_id`, `tenant_id`, `ticket_id`, `actor_type`, `channel`, `priority`, `category`, `has_order_link`, `created_at` | Outbox retry; alert after 15 minutes backlog | Support/integrations owner | No subject/body, no customer id; analytics uses tenant hash/customer hash only where needed. |
| `support.message.added.v1` | Reply/note APIs, provider event processor | Notifications, analytics, provider sync | `ticket_id`, `message_id`, `visibility`, `actor_type`, `channel`, `sync_state`, `created_at` | Provider sync paused if scrubber or provider unavailable | Support/integrations owner | No body or attachment names. |
| `support.ticket.status_changed.v1` | APIs, SLA monitor, provider event processor | Analytics, notifications, operator dashboard | `ticket_id`, `from_status`, `to_status`, `actor_type`, `reason_code`, `changed_at` | Invalid transitions fail before event | Support/integrations owner | Reason code only; no free-text reason. |
| `support.ticket.escalated.v1` | Escalation API, SLA monitor, DPDP handoff | Notifications, incident routing, analytics | `ticket_id`, `target`, `breach_type`, `priority`, `sla_policy_version`, `escalated_at` | Alert if notification handoff fails | Support operations owner | No customer identifiers or raw complaint text. |
| `support.provider.sync_succeeded.v1` | Provider sync jobs | Analytics, admin dashboard | `ticket_id`, `connection_id`, `operation`, `provider_mode`, `latency_ms`, `sync_version` | None; emitted after success | Support/integrations owner | Connection id is internal; not customer-exportable. |
| `support.provider.sync_failed.v1` | Provider sync jobs | Alerts, admin dashboard | `ticket_id`, `connection_id`, `operation`, `provider_mode`, `error_code`, `retry_after_seconds`, `attempt` | Retry by backoff; alert on threshold | Support/integrations owner | Redacted error code only. |
| `support.provider.event_quarantined.v1` | Webhook/reconciliation processor | Alerts, admin replay dashboard | `event_id`, `connection_id`, `provider_event_state`, `reason_code`, `received_at` | Quarantine row remains until replay/reject | Support/integrations owner | No raw payload. |
| `support.sla.breached.v1` | `support.sla_monitor` | Alerts, analytics, support dashboard | `ticket_id`, `breach_type`, `priority`, `policy_version`, `breached_at`, `alert_key` | Dedupe by `alert_key` | Support operations owner | No customer identifiers. |
| `support.nps.submitted.v1` | NPS API | Analytics only | `ticket_id`, `score_bucket`, `submitted_at`, `channel` | Duplicate token rejected before event | Support operations owner | Score bucket may be exact 0-10; comments excluded. |
| `support.privacy.scrubber_failed.v1` | Scrubber wrapper | Privacy alert dashboard | `operation`, `tenant_id`, `ticket_id`, `field`, `failure_code`, `occurred_at` | Provider outbound call fails closed | Privacy/compliance owner | No failed content. |

Allowed analytics dimensions:

- `tenant_hash`, `provider_mode`, `channel`, `priority`, `category`, `status`, `actor_type`, `visibility`, `operation`, `error_code`, `breach_type`, `sla_policy_version`, `date_bucket`, `score_bucket`.
- Customer-level analytics may use `customer_hash = hmac(analytics_salt, tenant_id + customer_id)` only for dedupe and abuse metrics. It must not be shared with Freshdesk or tenant-facing dashboards.
- Disallowed dimensions: raw customer id, phone, email, address, name, order id, payment id, message body, attachment name, exact geocode, provider requester identity.

Operational metrics:

| Metric | Formula | Labels | Alert |
|---|---|---|---|
| `support_queue_open_total` | Count `support_ticket` where status not in `closed` | tenant, priority, assigned_team | Alert support lead when urgent open > 0 for 30 minutes or normal queue age p95 exceeds SLA. |
| `support_ticket_age_seconds` | Now minus `created_at` for open tickets | tenant, priority, status | Dashboard p50/p95/p99. |
| `support_sla_breach_total` | Count inserted `support_sla_breach` | tenant, breach_type, priority | Page support lead for urgent/high first-response breach. |
| `support_provider_sync_backlog_total` | Count tickets/messages with sync_state in `pending`, `retrying`, `failed` | tenant, connection, provider_mode, operation | Alert integrations owner if backlog age > 15 minutes in live or > 60 minutes in sandbox. |
| `support_webhook_quarantine_total` | Count provider events state `quarantined` | tenant, connection, reason_code | Alert integrations owner if > 5 in 15 minutes per connection. |
| `support_scrubber_failure_total` | Count scrubber failures | tenant, operation, field | Page privacy owner on any live failure. |
| `support_freshdesk_rate_limited_total` | Count provider 429 responses | tenant, connection, operation | Alert if rate-limit pause exceeds 15 minutes live. |
| `support_replay_attempt_total` | Count replay attempts by actor and event | tenant, actor_type, outcome | Alert security owner on denied replay spikes. |

Required dashboards:

- Support queue dashboard: open tickets, queue age p50/p95/p99, SLA breaches, assignment coverage, escalations, DPDP reviews.
- Freshdesk sync dashboard: provider mode, connection health, sync backlog, error codes, rate limits, webhook quarantine, replay outcomes.
- Privacy dashboard: scrubber failures, PII reveal sessions, retention purge skips, legal holds, export/anonymization jobs.
- Abuse dashboard: create/reply rate limits, attachment rejections, NPS replay attempts, provider replay throttles.

Every dashboard must name data source query, owner, refresh interval, alert links, and privacy review status before pilot.

## Failure Modes

| Failure | Required behavior |
|---|---|
| Freshdesk API unavailable | Local ticket succeeds; sync becomes retryable; customer sees local ticket. |
| Freshdesk rate limited | Pause provider sync for the connection; no duplicate tickets; back off using headers/config. |
| Invalid webhook secret | Return 401, store minimal rejected metadata, alert. |
| Authenticated unmapped webhook | Store quarantined event and return 202. |
| Duplicate webhook | Return stored success/no-op. |
| Scrubber unavailable | Fail provider call closed and alert. |
| Operator permission revoked | Next read/write denied without existence leak. |
| SLA monitor crash | Replay from durable state without duplicate breach rows. |
| Audit unavailable | Mutations requiring audit fail closed. |
| Freshdesk group misconfigured | Verification fails and sync remains disabled. |

## Operations, Runbooks, and Degraded Mode

Support operations package required before any production pilot:

| Artifact | Owner | Required contents | Acceptance evidence |
|---|---|---|---|
| Quarantine/replay runbook | Support/integrations owner | How to inspect `support_provider_event`, dry-run replay, replay with reason, reject unsafe event, and verify idempotency | Successful sandbox drill with duplicate, unmapped, out-of-order, and invalid-signature fixtures |
| Provider outage runbook | Support/integrations owner | Disable `support.freshdesk_sync.enabled`, pause connection, customer/operator message, backlog monitoring, re-enable and reconcile steps | Rollback drill proves local ticketing continues and queued sync resumes without duplicates |
| Privacy incident runbook | Privacy/compliance owner | Scrubber failure response, provider payload containment, Freshdesk deletion request path after BD-042-001, audit export, customer notification decision owner | Simulated scrubber failure alert and fail-closed provider call |
| SLA breach runbook | Support operations owner | Alert routing, acknowledgement, escalation contacts, off-hours handling, DPDP-specific handling | SLA fixture inserts one breach row and one alert key per window |
| Dependency degraded runbook | Platform architecture owner | Behavior when V2-011, V2-029, V2-038, V2-052, or audit service is unavailable | Integration tests assert `424` or degraded local behavior as defined below |

Degraded-mode contract:

- Freshdesk unavailable, disabled, rate-limited, or misconfigured: local ticket create/read/reply/close/reopen continues. Provider sync state becomes `paused`, `retrying`, or `failed`; customer UI must say support ticket was received locally without promising external sync.
- Notification handoff unavailable: ticket mutation succeeds only if audit succeeds; notification job retries from outbox and operator dashboard shows notification backlog.
- Upload service unavailable: ticket creation can proceed without attachments if the customer confirms removing uploads; if uploads are required for the category, return `424 SUPPORT_UPLOAD_DEPENDENCY_UNAVAILABLE`.
- Refund-intent handoff unavailable: support ticket remains unchanged except for an internal note/handoff failure audit; no refund state is mutated.
- Audit unavailable: PII reveal, secret rotation, provider replay, legal hold, erasure, and status mutations fail closed. Customer create/reply also fails closed if audit is required by V2-052 for the action.
- Event registry/publisher unavailable: authoritative transaction can commit only if an outbox row is durable; publishing retries and dashboards mark event freshness degraded.

Support scripts:

| Script/command | Purpose | Permission | Output constraints |
|---|---|---|---|
| `support:connection:verify --tenant --connection` | Runs provider config and webhook callback verification | `support.integration.write` + step-up | Redacted evidence id, no secrets |
| `support:provider-events:replay --event --dry-run --reason` | Dry-run or apply replay | `support.integration.replay` | Event state, mutation decision, no raw payload |
| `support:sync:pause --tenant --connection --reason` | Pauses provider sync without disabling local support | `support.integration.write` | Audit id and affected backlog count |
| `support:sla:recompute --tenant --ticket --dry-run` | Recomputes deterministic SLA windows | Support operations admin | Breach keys and expected alerts only |
| `support:retention:dry-run --tenant --class` | Shows retention/anonymization candidates | DPO/compliance | Counts and opaque ids only |

Incident ownership:

- Freshdesk sync incident: support/integrations owner primary, security owner if auth/signature issue, privacy owner if payload leak risk.
- Local support outage: Storefront API owner primary with support operations owner for customer communication.
- Audit/retention/legal hold incident: audit/retention owner primary with DPO/compliance owner.
- SLA staffing incident: support operations owner primary.

## Testing Requirements

Contract tests:

- OpenAPI fixtures for every customer, operator, admin, and webhook route, including success, validation, authorization, not-found/no-existence-leak, idempotency replay, idempotency conflict, and problem+json body shape.
- Generated client compatibility tests that compile and execute fixture calls for customer app, operator dashboard, and admin tooling.
- Provider adapter fixtures for `createTicket`, `createReply`, `createNote`, `updateTicket`, `verifyConnection`, and `parseWebhook`, including success, validation failure, 429 with retry header, 5xx, auth failure, malformed provider success, and redacted error detail.
- Event schema tests for every `support.*.v1` event listed in this spec, including required fields, enum values, disallowed PII fields, and outbox retry behavior.

Unit tests:

- status transition matrix, including DPDP review closure block, customer close, operator close reason, auto-close disabled by default, reopen within 14 days, reopen after window with operator override, and provider-proposed illegal transition quarantine;
- SLA calculations in Asia/Kolkata with fixture calendars, holidays, weekend boundaries, first-response and resolution windows, breach key determinism, and duplicate breach prevention;
- PII scrubber fixtures for phone, email, GSTIN, PAN, Aadhaar, UPI VPA, IFSC, card-like numbers, addresses, geocode, names in requester fields, and attachment metadata;
- provider status/priority/source mapping and Freshdesk custom-field validation;
- provider event key derivation with provider event id present/absent;
- webhook canonical string, HMAC signature, timestamp expiry, nonce replay, rotation grace, and raw-body hash behavior;
- permission predicates for every role matrix row and PII reveal step-up/audit requirements;
- NPS token expiry, single-use replay, score range, and comment scrubber behavior;
- retention candidate selection, legal-hold skip, anonymization output, export payload filtering, and repeatable purge idempotency.

Integration tests:

- RLS isolation for all support tables and no existence leak across tenants/customers;
- idempotent create/reply/note/update/escalate/replay with stored-response replay and hash-conflict rejection;
- fake Freshdesk adapter create/reply/note/update/rate-limit/5xx/malformed success/duplicate/out-of-order scenarios;
- webhook valid signature, invalid signature, expired timestamp, nonce replay, duplicate event, unmapped event, out-of-order event, authenticated quarantine, replay dry-run, replay apply, and replay throttle;
- V2-011 notification handoff fake, including unavailable dependency and retry outbox;
- V2-029 upload readiness fake for malware, oversized file, disallowed MIME, EXIF stripping, and dependency unavailable;
- V2-038 refund intent handoff fake where V2-042 records handoff but never mutates refund state;
- V2-052 audit unavailable fail-closed cases for PII reveal, provider replay, secret rotation, legal hold, erasure, and configured customer mutations;
- retention purge/legal hold/anonymization/export flow with fixture customer erasure request and held ticket;
- metrics and alert behavior for SLA breach, sync backlog, webhook quarantine, scrubber failure, rate limit, and replay abuse thresholds;
- dashboard query tests verifying PII-safe dimensions only.

E2E tests:

- customer creates order-linked ticket, receives operator reply, replies, closes, reopens within window, then closes and receives optional NPS only when enabled;
- operator creates ticket on behalf of customer and internal note remains hidden from customer and provider analytics payloads;
- Freshdesk outage while local ticketing continues, sync backlog appears, rollback disables provider sync, and reconciliation later syncs without duplicate provider tickets;
- durable SLA breach row creates a single alert and escalation event;
- DPDP complaint escalation moves ticket to `dpdp_review`, blocks normal closure/NPS/provider close, and releases only through DPO/compliance action;
- privacy scrubber outage fails provider sync closed while local ticket remains available;
- retention dry-run then purge/anonymization preserves legal-hold rows and removes export-prohibited fields;
- production rollback drill in staging: disable provider sync, quarantine webhook, replay event, preserve local ticket, verify dashboards and alerts.

## Acceptance Criteria

- Schema acceptance: all tables, enums, RLS policies, constraints, indexes, retention/legal-hold columns, encrypted refs, and migration order in this spec are implemented and covered by migration/restore tests.
- Lifecycle acceptance: every status transition row has positive and negative tests, exact problem+json errors, audit rows, and expected event side effects; DPDP review blocks normal close/NPS/provider close; reopen windows are deterministic.
- SLA acceptance: fixture calendars, thresholds, breach definitions, escalation targets, dedupe keys, and alert destinations are implemented and tested for Asia/Kolkata boundary cases.
- API acceptance: every route has OpenAPI request/response schemas, generated clients, idempotency semantics, pagination envelope, validation rules, and problem+json fixture tests.
- Provider acceptance: fake adapter mode passes CI with no Freshdesk credentials; sandbox mode can produce dated evidence without changing production flags; live mode rejects enablement while BD-042-001, BD-042-002, BD-042-003, or BD-042-004 remains open.
- Webhook acceptance: HMAC timestamp/nonce/signature verification, rotation grace, duplicate detection, quarantine, replay, and rejection behavior pass deterministic fixtures.
- Privacy acceptance: no raw or reversible PII appears in Freshdesk-bound payloads, requester fields, logs, metrics, traces, analytics, notifications, provider ledgers, or checked-in fixtures; Zapna relay requester is the only implemented requester mode.
- Retention/export acceptance: retention dry-run, legal-hold skip, anonymization, erasure, purge, customer export, and audit export tests pass with expected payload snapshots.
- Permissions acceptance: every role matrix row has positive and negative tests, including no-existence-leak behavior and PII reveal step-up/audit failure cases.
- Analytics acceptance: all events are registered with V2-051, payload tests reject disallowed PII dimensions, metric formulas are implemented, dashboards have owners and refresh intervals, and alert thresholds fire once per dedupe key.
- Operations acceptance: runbooks and support scripts listed in this spec exist, emit redacted output, require the named permissions, and have sandbox drill evidence.
- Rollback acceptance: drill proves provider sync disablement, event quarantine/replay, local ticket preservation, event backlog recovery, dashboard/alert behavior, and no duplicate provider tickets.
- Production gate acceptance: production pilot cannot start until all blocked decisions are closed with named owner signoff artifacts, support staffing is active, monitoring is green, restore test passes, and rollback owner is on call.

## Rollout

Production rollout is blocked until every gate below has a dated artifact, owner signoff, pass/fail result, rollback owner, and audit location.

| Gate | Owner/approvers | Required artifact | Go/no-go threshold |
|---|---|---|---|
| G1 contract/schema readiness | Support/integrations owner, Storefront API owner, V2-050 owner | OpenAPI schemas, generated clients, migration/restore evidence, fake adapter CI results | 100% required contract tests pass; restore test passes; all flags disabled. |
| G2 privacy/security readiness | Privacy/compliance owner, security owner, audit/retention owner | BD-042-001 decision, webhook HMAC tests, scrubber fixtures, retention/export/legal-hold evidence | No unresolved privacy blocker; no raw PII in fixture scans; audit available. |
| G3 dependency acceptance | Platform architecture owner plus dependency owners | BD-042-003 signoff matrix for V2-004, V2-011, V2-013, V2-026, V2-027, V2-029, V2-038, V2-048, V2-050, V2-051, V2-052 | All required dependency contracts accepted or production pilot is no-go. |
| G4 operations readiness | Support operations owner, support/integrations owner, SRE/incident owner | Runbooks, support scripts, dashboards, alerts, staffing schedule, escalation contacts, on-call rollback owner | Synthetic checks green; alert routes tested; staffed support window active. |
| G5 Freshdesk sandbox proof | Support/integrations owner, security owner | BD-042-002 verification record with sandbox endpoint proof, webhook proof, rate-limit proof, mapping proof | Sandbox sync works for internal tenant; no live credentials used; no PII leak. |
| G6 rollback drill | Support/integrations owner, SRE/incident owner, privacy owner | Staging drill log disabling sync, quarantining webhook, replaying event, preserving local ticket, reconciling backlog, validating dashboards | Drill passes with no duplicate provider tickets, no lost local messages, and expected alerts. |
| G7 pilot approval | Product/support owner, privacy owner, security owner, support operations owner | Pilot tenant checklist, support staffing, monitoring thresholds, rollback owner, customer comms, go/no-go record | All earlier gates pass; pilot starts only during staffed support hours. |

Sequenced rollout:

1. Deploy schema, APIs, jobs, dashboards, and support scripts with all flags disabled.
2. Run contract, unit, integration, E2E, fake adapter, analytics, privacy, and restore tests in CI/staging.
3. Enable `support.in_app_ticketing.enabled` for an internal tenant only; keep provider sync, email channel, attachment external sync, and NPS disabled.
4. Run local internal proof: create/list/detail/reply/close/reopen, operator note hidden, SLA breach, DPDP closure block, retention dry-run, and dashboards.
5. Configure sandbox Freshdesk connection with secret refs only and run `support:connection:verify`.
6. Enable `support.freshdesk_sync.enabled` in sandbox mode for internal tenant only; run sandbox webhook, reconciliation, rate-limit, and quarantine/replay proof.
7. Execute G6 rollback drill before any production pilot.
8. Keep live provider mode disabled until BD-042-001 through BD-042-004 are closed and G1 through G7 pass.
9. Pilot one production tenant only during staffed support hours. Entry threshold: zero critical alerts, sync backlog age below 5 minutes for 60 minutes, scrubber failures zero, webhook quarantine rate below 1% of events, support staffing present, rollback owner online.
10. Pilot exit threshold: 7 consecutive staffed support days with no P0/P1 privacy/security incident, SLA breach rate below approved threshold, provider sync success >= 99% for eligible operations, zero unresolved duplicate provider tickets, and rollback drill still valid within 14 days.
11. If thresholds fail, disable `support.freshdesk_sync.enabled` first, then disable external NPS/attachment/email flags if enabled, keep local ticketing only if local APIs and audit are healthy, and open incident review before re-entry.

Production disablement checks:

- Disabling Freshdesk sync must not delete tickets, messages, provider ledgers, audit rows, or order snapshots.
- Disabling local in-app ticketing must block new customer creates while preserving customer read access to existing tickets unless security/privacy incident requires narrower access.
- Rollback must be reversible by re-running verification, processing queued outbox rows idempotently, and reconciling provider state without duplicate tickets.

