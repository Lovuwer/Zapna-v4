spec_id: V2-011
title: V2-011 Notifications Module: Provider, Delivery, Consent, And Operations Contract
contract_status: blocked_pending_blocked_decisions
production_enablement_status: blocked_no_live_customer_sends
source_v2_spec: specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-011.repair.json
repaired_at: 2026-06-15

# V2-011 Notifications Module: Provider, Delivery, Consent, And Operations Contract

## Status

V2-011 is not production-ready. This repaired file is the V2-011 implementation authority for notification provider adapters, send policy, delivery state, API routes, provider webhooks, analytics, support operations, rollout, rollback, and testing.

Implementation may build local, CI, and staging `stub_sink` behavior from this file. Any live external provider call, live customer send, production credential activation, or production push path remains blocked until every `BLOCKED DECISION` item is closed and every production gate in this file passes.

Live customer sends are disabled by default in every environment. No provider/channel/template/app surface may enter `production_enabled` unless the production gate evaluator writes allow evidence and the release manifest explicitly enables that exact tuple.

## Authority And Precedence

- This file replaces the earlier "overlay" wording for V2-011. It is no longer an addendum to an unseen current draft.
- If another V2-011 draft or older model conflicts with this file, this file wins for V2-011 behavior and data semantics.
- Existing notification tables may be reused only when their fields, constraints, state transitions, audit behavior, privacy rules, and API semantics satisfy this file. Missing fields must be migrated before the affected route or worker is enabled.
- Named external specs still own their own canonical domains. V2-011 consumes them only through explicit contracts and must fail closed when those contracts, provider evidence, audit proof, or database proof are unavailable.
- Support or readiness artifacts are not implementation authority unless this file names their required schema and gate.

## Accountable Owners

| Area | Accountable owner role | Required responsibility |
|---|---|---|
| Product scope | Notifications product owner | Purpose taxonomy, channel policy, customer-impact decisions, blocked-decision closure |
| Engineering | Notifications platform owner | Adapter package, outbox, API routes, provider webhooks, state machines, migrations |
| Identity/security | Identity and AppSec owners | Service auth, customer auth, target-bound step-up, webhook verification, secret handling |
| Privacy/compliance | Privacy owner | Consent basis, opt-out propagation, provider PII review, retention/deletion/export handling |
| SRE | SRE on-call owner | SLOs, alerts, DLQ, circuit breakers, incident runbooks, rollback drills |
| Support | Support operations owner | Redacted failure views, replay workflow, escalation ownership, customer-facing explanations |
| Release | Release manager | Release manifest, canary gates, production signoffs, rollback authorization |
| Mobile | Mobile app owners | Push token registration, OS permission behavior, release-build device evidence |

## Source References

Official provider docs were reviewed on 2026-06-13. Key source URLs retained from the prior draft:

- MSG91 docs: https://docs.msg91.com/ and https://msg91.com/help/webhook-new
- Twilio webhook security: https://www.twilio.com/docs/usage/webhooks/webhooks-security
- Twilio WhatsApp concepts: https://www.twilio.com/docs/whatsapp/key-concepts
- Twilio Content API: https://www.twilio.com/docs/content/create-and-send-your-first-content-api-template
- Mailgun webhook security: https://documentation.mailgun.com/docs/mailgun/user-manual/webhooks/securing-webhooks
- Mailgun domain verification: https://documentation.mailgun.com/docs/mailgun/user-manual/domains/domains-verify
- Mailgun templates: https://documentation.mailgun.com/docs/mailgun/user-manual/sending-messages/send-templates
- FCM HTTP v1: https://firebase.google.com/docs/cloud-messaging/send/v1-api
- FCM token management: https://firebase.google.com/docs/cloud-messaging/manage-tokens
- APNs registration/sending docs: https://developer.apple.com/documentation/usernotifications/registering-your-app-with-apns and https://developer.apple.com/documentation/usernotifications/sending-notification-requests-to-apns
- Expo push setup: https://docs.expo.dev/push-notifications/push-notifications-setup/
- Expo notifications SDK: https://docs.expo.dev/versions/latest/sdk/notifications/
- Expo push sending and FAQ: https://docs.expo.dev/push-notifications/sending-notifications/ and https://docs.expo.dev/push-notifications/faq/

## Goals

- Make provider integration implementable before production credentials exist.
- Make every live provider send fail closed unless credentials, templates, DLT/domain/app credentials, feature flags, cost reservations, retention, support readiness, and smoke evidence pass.
- Provide adapter contracts for MSG91, Twilio WhatsApp, Mailgun, Expo Push Service, direct FCM, and direct APNs.
- Provide deterministic sandbox/test sinks and provider-stub contract tests.
- Gate production push by Expo app credentials, native FCM/APNs credentials where applicable, release evidence, device-lab proof, pending-feed fallback, and mobile owner approval.
- Ensure OTP, security, legal, support-safety, and critical operational notifications cannot be silently dropped.
- Make support, privacy, analytics, audit, rollback, and SRE operations first-class acceptance criteria.

## Non-Goals

- This spec does not enable live production provider sends.
- This spec does not approve marketing campaign content, audience selection, or campaign strategy.
- This spec does not replace V2-026 OTP generation, validation, or target-bound step-up ownership.
- This spec does not decide V2-023 support staffing, app-store ownership, or pilot launch readiness.
- This spec does not move direct FCM/APNs ahead of the mobile app token and release contracts.

## Release-Cut Build-Start Patch - 2026-06-16

The first stable build-start slice may implement fake/stub notification behavior only: `stub_sink`, local fixtures, pending-feed fixtures, route resolution tests, and route-hint-only payload handling. Route-hint payloads may carry only an approved route key, opaque object reference, notification id, schema version, expiry, and invalidation/refetch hints. They are advisory navigation inputs, not state changes.

QR and BYO notification payloads must not mutate customer preference, preferred store, store attribution, orders, payments, BYO import state, merchant campaign state, consent, suppression, or notification settings. They may only navigate to an allowed route and trigger server refetch through the owning generated client. Expired, unknown, disabled, or old-client-incompatible payloads must be ignored with redacted diagnostics.

Live sends remain gated. No MSG91, Twilio, Mailgun, Expo, FCM, or APNs customer send is enabled by this build-start patch, and no provider tuple may leave `stub_sink`/disabled behavior without the existing blocked decisions, production gate evaluator, release manifest evidence, and owner approvals.

## Provider Adapter Interface

All external sends must go through a V2-011 adapter package. Direct SDK/API imports from domain modules remain forbidden and must fail lint.

```ts
type ProviderKey =
  | "msg91_sms"
  | "msg91_otp"
  | "msg91_voice"
  | "twilio_whatsapp"
  | "mailgun_email"
  | "expo_push"
  | "fcm_direct"
  | "apns_direct";

type NotificationChannel =
  | "sms"
  | "otp"
  | "voice"
  | "whatsapp"
  | "email"
  | "push"
  | "pending_feed";

type NotificationClassification =
  | "security"
  | "legal"
  | "transactional_order"
  | "support"
  | "marketing"
  | "system";

interface NotificationProviderAdapter {
  providerKey: ProviderKey;
  capabilities(): ProviderCapabilities;
  validateReadiness(input: ProviderReadinessInput): ProviderReadinessResult;
  send(input: ProviderSendRequest): Promise<ProviderSendResult>;
  normalizeWebhook?(input: RawProviderWebhook): Promise<ProviderWebhookResult>;
  classifyError(input: ProviderErrorInput): ProviderErrorClassification;
  reconcile?(input: ProviderReconcileRequest): Promise<ProviderReconcileResult>;
}
```

Required capability fields:

- `supports_idempotency`
- `supports_status_webhook`
- `supports_reconciliation`
- `supports_hard_bounce_or_invalid_token`
- `requires_template_registration`
- `requires_domain_or_sender_approval`
- `supports_sandbox`
- `allowed_modes`
- `provider_rate_limit_policy_ref`
- `privacy_pii_matrix_ref`

Required send input fields:

- `notification_id`, `attempt_id`, `tenant_id`, `recipient_user_id`, `channel`, `provider`, `template_key`, `locale`, `classification`, `purpose`, `ttl_seconds`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `credential_ref`, `template_ref`, `cost_reservation_ref`, `redacted_recipient_ref`, `rendered_payload_ref`, `provider_metadata_safe`, `trace_context`, `consent_policy_snapshot_id`, and `production_gate_decision_id`.

Forbidden send input fields:

- raw OTP after provider request construction;
- plaintext phone/email/push token outside the short-lived in-memory provider request builder;
- bearer export/download URL;
- provider secret;
- payment token, refresh token, card/UPI detail, or support private note;
- customer free-text support content unless the provider route and support handoff explicitly allow it.

Required send result fields:

- `provider_message_id`, `provider_request_id`, `accepted_at`, `terminal_state_if_known`, `retry_class`, `cost_actual_if_known`, `sanitized_error_code`, `raw_response_ref`, `idempotency_outcome`, `quota_remaining_if_known`, and `provider_latency_ms`.

## Provider Modes And Readiness

Provider readiness is evaluated per `(environment, tenant_id, provider, channel, template_key, locale, app_surface)`.

| Mode | External provider call | Live customer recipients | Default |
|---|---:|---:|---:|
| `stub_sink` | No | No | Yes |
| `sandbox_provider` | Sandbox/test only | No | No |
| `live_non_customer` | Yes | No | No |
| `live_customer` | Yes | Yes | No |

Readiness states:

- `disabled`: provider/channel cannot send.
- `stub_ready`: fake adapter can respond deterministically.
- `sandbox_ready`: sandbox credentials and allowlisted test-recipient path are ready.
- `production_candidate`: production credential exists but one or more approvals or smoke gates are incomplete.
- `production_enabled`: live customer send allowed for the exact approved tuple only.
- `suspended`: manually or automatically disabled due to incident, reputation, signature, cost, privacy, abuse, or support-readiness signal.

Only `production_enabled` can live-send to customer recipients. The default mode in every environment is `stub_sink` unless a release manifest explicitly enables a stricter mode.

Readiness result schema:

```json
{
  "decision_id": "uuid",
  "state": "stub_ready",
  "can_call_external_provider": false,
  "can_send_customer": false,
  "blocking_codes": [],
  "required_evidence": [],
  "safe_to_retry_after_gate_close": true,
  "evaluated_at": "iso-8601",
  "evaluator_version": "v2-011"
}
```

## Sandbox And Test Sinks

V2-011 must implement these sinks before live providers:

- `FakeNotificationProvider`: deterministic fake for all provider keys. Supports accepted, transient failure, permanent failure, timeout-after-accept, duplicate callback, out-of-order callback, invalid token, hard bounce, complaint, unsubscribe, quota exceeded, circuit open, and template-rejected scenarios.
- `NotificationTestSink`: stores sanitized provider request envelopes and scripted provider results. It never reaches external networks.
- `WebhookFixtureSink`: receives signed/unsigned provider fixtures and validates verifier behavior without mutating tenant state unless the fixture maps to an outbound row and passes the provider trust rules.
- `CostReservationFake`: simulates V2-049 reserve, settle, release, hard-cap, and override paths.
- `TemplateRegistryFake`: simulates V2-041 active, missing, pending, rejected, locale-fallback, and DLT mismatch paths.

Staging sandbox sends must use allowlisted non-customer recipients and test credentials. No sandbox/test mode may send to arbitrary customer contact points.

## Provider-Specific Contract

### MSG91 SMS, OTP, And Voice

Production gates:

- production authkey in environment-scoped secret store;
- transactional/OTP route approval;
- sender id and PEID/principal entity evidence where applicable;
- DLT template id per SMS/OTP/voice template and locale;
- approved variable list and rendered text fixture;
- V2-026 OTP policy and send-command schema accepted for OTP/voice fallback;
- provider webhook proof mode configured and tested.

MSG91 webhook proof modes:

- `signed_hmac_query`: preferred. Provider callback URL contains a server-generated callback id and HMAC proof over `(provider_account_id, callback_id, issued_at, nonce)` with a server-held secret. Replay cache is keyed by nonce and raw body hash.
- `ip_allowlist_plus_secret`: allowed only for staging or non-critical production events. Request source and configured shared secret must match, and events still cannot mutate tenant state unless outbound row mapping matches.
- `crqid_match_untrusted`: fallback for providers without cryptographic proof. Callback can be durably recorded and reconciled but cannot mark delivered, failed, or suppressed without a later trusted reconcile result.

Webhook handling:

- SMS/voice delivery reports are received and deduped using provider account id, provider request id/message id, server callback id, and raw body hash.
- Callback tenant selection uses outbound `provider_account_id`, sender id/domain, `provider_message_id`, `notification_id`, or server-issued `CRQID`.
- MSG91 callback body tenant/user claims are never trusted.
- If cryptographic proof is absent or invalid, event state is `received_untrusted`; it can create observability and reconciliation evidence but cannot mark delivered.

### Twilio WhatsApp

Production gates:

- production account/subaccount credential;
- approved WhatsApp sender;
- active Content SID per template/locale for business-initiated sends;
- server-recorded 24-hour service window for freeform support replies;
- raw request signature validation fixtures for webhook callbacks;
- V2-042 handoff contract accepted for inbound support messages.

Webhook handling:

- Verify `X-Twilio-Signature` against exact request URL and raw body/parameters before parsing business fields.
- Deduplicate by Twilio account, message SID/event id, and raw body hash.
- Ignore tenant ids/slugs in payloads.
- Freeform support replies outside a recorded 24-hour service window are blocked before provider call.

### Mailgun Email

Production gates:

- production API credential and region selection;
- verified tenant sending domain or approved platform fallback domain;
- SPF/DKIM/CNAME/MX evidence as applicable;
- active Mailgun template per template/locale/domain;
- webhook signing key and replay-token cache;
- bounce, complaint, unsubscribe, and suppression ingestion;
- domain reputation/warmup threshold for live customer sends.

Webhook handling:

- Verify HMAC SHA256 signature using timestamp and token before parsing business fields.
- Reject replayed webhook tokens.
- Process hard bounce, complaint, unsubscribe, temporary failure, delivered, and stored events through the shared suppression and delivery-state model.
- A Mailgun unsubscribe updates only the email channel and matching purpose scope unless the unsubscribe payload explicitly states a broader supported scope.

### Expo Push Service

Production gates:

- V2-010/V2-015/V2-016 token registration contract accepted;
- Android FCM V1 credential and iOS APNs credential/entitlement configured through EAS or accepted direct credential store;
- release-build device proof for each app surface/platform;
- app-store/internal release ownership evidence;
- pending feed and ack/expiry contract implemented;
- push receipt handling and invalid token cleanup implemented.

Implementation path:

- `expo_push` is the default adapter for Expo app clients.
- Push payloads contain versioned data only and no raw PII, OTP, bearer URL, or support private note.
- Push is a refetch hint. Critical rows must also appear in pending feed until ack or expiry.
- If OS push permission is denied, unknown, revoked, or platform delivery is disabled, V2-011 must still create the pending-feed row and may use another allowed channel only if the channel policy and consent matrix permit it.
- Foreground display, background display, notification categories, and action buttons are owned by the mobile app contracts; V2-011 owns the server payload version and fallback behavior.

### Direct FCM And Direct APNs

Production gates:

- native token registration accepted by app specs;
- Firebase project/sender id/service-account evidence for FCM;
- APNs key/certificate, topic/bundle id, entitlement, and environment evidence for APNs;
- direct-send adapter smoke tests on physical release builds;
- release owner and mobile owner approval.

Default:

- `fcm_direct` and `apns_direct` are disabled unless explicitly enabled by release owner and mobile owner for a named app surface, platform, and app version range.

Public-source-backed provider evidence defaults:

- Sender/domain/app evidence must be captured per provider/channel/template/locale: MSG91 sender/PEID/DLT or route approval, Twilio WhatsApp sender and Content SID, Mailgun verified sending domain and DNS records, Expo/FCM/APNs app credentials, provider account mode, owner, approver, and expiry or review date.
- Webhook and callback evidence must include proof mode, raw-body or exact-URL signature verification fixture where supported, duplicate/replay fixture, delivery/failure event mapping, dedupe key, retry behavior, and a rule that unsigned or weakly proven callbacks are record-only until reconciled.
- Consent and suppression evidence must record purpose scope, opt-in/opt-out state, unsubscribe/complaint/hard-bounce/invalid-token ingestion, suppression-list source, effective time, revocation path, and audit id before any marketing or non-essential notification can live-send.
- Rate-limit and delivery telemetry evidence must record provider quota or project throttle policy, local circuit-breaker thresholds, delivery/failure callback coverage, DLQ behavior, and dashboard/alert owner for each production tuple.
- These defaults do not close BD-011-003, BD-011-005, BD-011-006, BD-011-008, or any live provider gate; production credentials, provider approvals, mobile release evidence, privacy approval, canary smoke, and support/SRE signoff remain external evidence.

## Source Of Truth And Data Model

V2-011 owns notification intent, send policy snapshots, outbox state, provider attempts, webhook receipts, provider event apply records, pending-feed notification rows, replay requests, provider readiness, and notification audit entries.

V2-011 does not own canonical user identity, login sessions, OTP challenge generation/validation, canonical mobile app release ownership, global route shape, or global retention classes. It stores immutable snapshots and foreign references to those systems and fails closed if required proofs are unavailable.

Required tables and fields:

| Table | Source-of-truth role | Required fields and constraints |
|---|---|---|
| `notification_intent` | Canonical request to notify a recipient | `notification_id`, `tenant_id`, `source_service`, `source_event_id`, `recipient_user_id`, `classification`, `purpose`, `template_key`, `locale`, `channel_policy`, `priority`, `ttl_seconds`, `payload_ref`, `redacted_recipient_ref`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `status`, `created_by`, `created_at`; no raw idempotency-key uniqueness because replay/conflict authority is the shared V2-004 `idempotency_record` |
| `notification_policy_snapshot` | Immutable send-time policy decision | `policy_snapshot_id`, `notification_id`, `classification`, `purpose`, `legal_basis`, `consent_required`, `consent_status`, `quiet_hours_rule`, `suppression_result`, `selected_channel_order`, `fallback_policy`, `evaluated_at`, `evaluator_version` |
| `notification_outbox` | Canonical delivery state | `outbox_id`, `notification_id`, `tenant_id`, `channel`, `provider`, `state`, `state_reason`, `next_attempt_at`, `attempt_count`, `terminal_at`, `operator_attention_owner`, `last_transition_audit_id`; legal state transitions enforced by database constraint or transition oracle |
| `notification_provider_config` | Provider readiness and mode | `provider`, `channel`, `environment`, `tenant_scope`, `credential_ref`, `mode`, `state`, `allowed_recipient_policy`, `webhook_proof_mode`, `owner`, `approved_by`, `approved_at`, `suspended_reason`, `expires_at` |
| `notification_template_provider_registration` | Provider template activation | `template_key`, `channel`, `provider`, `locale`, `tenant_or_domain_scope`, `provider_template_id`, `DLT_fields`, `sender_or_domain_fields`, `approval_state`, `evidence_ref`, `activated_by`, `activated_at`, `disabled_at` |
| `notification_provider_attempt` | Each provider or sink attempt | `attempt_id`, `outbox_id`, `provider`, `credential_ref`, `provider_message_id`, `provider_request_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `cost_reservation_ref`, `gate_decision_id`, `sanitized_result`, `raw_response_ref`, `retry_class`, `created_at`, `completed_at` |
| `notification_provider_event_receipt` | Durable raw webhook receipt | `receipt_id`, `provider`, `event_family`, `provider_account_id`, `raw_body_hash`, `signature_status`, `proof_status`, `dedupe_key`, `tenant_resolution_status`, `raw_body_ref`, `received_at`; unique `(provider, dedupe_key)` |
| `notification_provider_event_apply` | Tenant-scoped mutation from a trusted event | `apply_id`, `receipt_id`, `tenant_id`, `notification_id`, `attempt_id`, `from_state`, `to_state`, `legal_transition`, `apply_status`, `dlq_reason`, `applied_at` |
| `notification_suppression` | Channel and purpose suppression | `suppression_id`, `tenant_id`, `recipient_hash`, `channel`, `provider`, `scope`, `reason`, `source`, `effective_at`, `expires_at`, `revoked_at`, `audit_id` |
| `notification_delivery_preference` | Notification opt-in/out and quiet-hours preference | `preference_id`, `tenant_id`, `recipient_user_id`, `channel`, `purpose_scope`, `opt_status`, `quiet_hours_window`, `locale`, `updated_by`, `updated_at`, `audit_id` |
| `notification_pending_feed` | Customer-visible pending notification row | `pending_id`, `notification_id`, `recipient_user_id`, `classification`, `purpose`, `surface`, `state`, `expires_at`, `acked_at`, `ack_actor`, `ack_idempotency_record_ref_hash` |
| `notification_push_token` | Push token registry projection | `app_surface`, `platform`, `token_kind`, `encrypted_token_ref`, `token_hash`, `runtime_version`, `channel`, `build_number`, `credential_environment`, `permission_state`, `last_seen_at`, `invalidated_at` |
| `notification_replay_request` | Replay approval and execution | `replay_id`, `notification_id`, `reason_code`, `requested_by`, `approved_by`, `step_up_ref`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `state`, `created_at`, `executed_at` |
| `notification_production_gate_evidence` | Gate evidence | `gate_key`, `provider`, `channel`, `template_key`, `app_surface`, `environment`, `evidence_ref`, `status`, `owner`, `approver`, `expires_at`, `audit_id` |
| `notification_audit_log` | Immutable audit trail | `audit_id`, `tenant_id`, `actor_type`, `actor_id`, `role`, `action`, `target_type`, `target_id`, `before_hash`, `after_hash`, `reason_code`, `step_up_ref`, `ip_hash`, `user_agent_hash`, `created_at` |
| `notification_dlq` | Dead-lettered notification work | `dlq_id`, `work_type`, `notification_id`, `attempt_id`, `receipt_id`, `provider`, `channel`, `reason_code`, `retry_count`, `first_failed_at`, `last_failed_at`, `owner`, `next_action`, `payload_ref` |

Raw payload refs must point to restricted encrypted storage. Production use requires an approved V2-052 retention class mapping. Until that mapping is accepted, production provider calls and production webhook raw payload storage are blocked.

## State Machines And Transition Rules

Every state transition must be written by a single transaction that updates the canonical row and appends `notification_audit_log`. State transition code must reject illegal transitions with `409 illegal_state_transition`.

Intent states:

- `requested` -> `policy_evaluated`
- `policy_evaluated` -> `queued`
- `policy_evaluated` -> `suppressed`
- `policy_evaluated` -> `blocked`
- `policy_evaluated` -> `requires_operator_attention`
- `queued` -> `cancelled`
- terminal states: `suppressed`, `blocked`, `cancelled`

Outbox states:

- `created` -> `gate_evaluated`
- `gate_evaluated` -> `queued`
- `gate_evaluated` -> `blocked_by_gate`
- `gate_evaluated` -> `requires_operator_attention`
- `queued` -> `sending`
- `sending` -> `provider_accepted`
- `sending` -> `failed_transient`
- `sending` -> `failed_permanent`
- `provider_accepted` -> `delivered`
- `provider_accepted` -> `failed_transient`
- `provider_accepted` -> `failed_permanent`
- `provider_accepted` -> `unknown_pending_reconcile`
- `failed_transient` -> `queued` only while retry budget remains
- `failed_transient` -> `notification_dlq`
- `unknown_pending_reconcile` -> `delivered`
- `unknown_pending_reconcile` -> `failed_permanent`
- `unknown_pending_reconcile` -> `notification_dlq`
- terminal states: `delivered`, `failed_permanent`, `blocked_by_gate`, `requires_operator_attention`, `notification_dlq`

Pending-feed states:

- `visible` -> `acked`
- `visible` -> `expired`
- `visible` -> `revoked`
- `acked`, `expired`, and `revoked` are terminal.

Readiness states:

- `disabled` -> `stub_ready`
- `stub_ready` -> `sandbox_ready`
- `sandbox_ready` -> `production_candidate`
- `production_candidate` -> `production_enabled`
- any non-terminal state -> `suspended`
- `suspended` -> `production_candidate` only after a new approval audit event and smoke evidence.

Provider event apply rules:

- A trusted provider event may mutate delivery state only if it maps to exactly one outbound attempt by server-owned keys.
- Duplicate trusted events return success without a second mutation.
- Out-of-order events may move to a later terminal state only when the transition table permits it.
- Untrusted events may create `notification_provider_event_receipt` and analytics, but cannot create `notification_provider_event_apply`.
- Provider webhook payloads can never select tenant, user, or order without server-owned mapping.

## Consent, Preference, Quiet-Hour, And Suppression Contract

V2-011 owns notification-specific preference snapshots and suppression enforcement. If a global consent/preference registry is later accepted, V2-011 must consume it through a versioned snapshot and preserve the same enforcement matrix.

| Classification | Lawful basis and consent rule | Quiet-hour rule | Opt-out and unsubscribe rule | Missing policy source behavior |
|---|---|---|---|---|
| `security` | Security purpose; marketing consent not required | Never deferred | Marketing unsubscribe cannot block; channel hard bounce or invalid token may block that channel and require fallback/operator attention | Fail closed to `requires_operator_attention` for customer-impacting sends except OTP rules owned by V2-026 |
| `legal` | Legal or compliance notice; marketing consent not required | Never deferred | Marketing unsubscribe cannot block; legal suppression requires privacy/legal owner approval | Block live send until legal basis snapshot exists |
| `transactional_order` | Contractual/order purpose; marketing consent not required | Critical order rows never deferred; non-critical order rows may defer by customer quiet hours | Marketing unsubscribe cannot block; channel-level hard bounce may require fallback | `requires_operator_attention` for critical rows, `blocked_by_gate` for non-critical rows |
| `support` | Support service purpose; WhatsApp freeform requires recorded service window | Support safety never deferred; ordinary support may respect quiet hours | Marketing unsubscribe cannot block support safety; provider unsubscribe blocks marketing only unless scoped broader | Block freeform provider call and create support escalation |
| `marketing` | Explicit opt-in required for exact channel and purpose scope | Always defer during quiet hours | Any unsubscribe, complaint, or opt-out suppresses matching channel and purpose; no fallback to non-opted channel | Suppress with `consent_missing` and do not send |
| `system` | Internal/system purpose; no customer send unless mapped to another classification | Internal only | No customer opt-out impact unless externally sent | Block external send |

Opt-out propagation:

- Provider `unsubscribe` and `complaint` events write `notification_suppression` before any future marketing send can be queued.
- Hard bounce or invalid token suppresses only the affected channel/contact point unless policy owner approves broader suppression.
- Customer preference changes must write `notification_delivery_preference` and an audit row, then invalidate cached policy snapshots for future notifications.
- A critical notification blocked by channel suppression must attempt only explicitly allowed fallback channels, otherwise it becomes `requires_operator_attention` with support visibility.

## Channel Selection, Fallback, And Provider Failover

Channel selection must be deterministic and stored in `notification_policy_snapshot.selected_channel_order`.

| Purpose family | Primary path | Fallback path | Escalation |
|---|---|---|---|
| OTP/security | V2-026-approved OTP channel, usually `msg91_otp` or `msg91_sms` | V2-026-approved voice fallback only when anti-abuse policy permits | `requires_operator_attention`; no blind multi-provider duplicate OTP sends |
| Active order critical | Push plus pending feed when app token exists | SMS or WhatsApp if policy, consent matrix, and provider gates allow | Operator attention for active order owner |
| Legal notice | Email when verified | SMS or pending feed only if legal owner approves template and channel | Legal/support escalation |
| Support safety | Pending feed plus support-owned channel | WhatsApp freeform only in service window; otherwise approved template/email | Support operations escalation |
| Marketing | Opted-in channel only | No fallback to a non-opted channel | Suppressed with reason |

Provider failover within the same channel is disabled by default. It may be enabled only when:

- both providers have `production_enabled` readiness for the exact template and locale;
- idempotency keys prevent duplicate customer-visible messages;
- cost reservation has remaining budget;
- provider-specific compliance rules allow the route;
- failover order and stop conditions are stored in `notification_policy_snapshot`.

## Roles, Permissions, Step-Up, And Audit

All APIs require authenticated principals and object-level tenant authorization. State-changing and sensitive-read routes must append `notification_audit_log`.

| Capability | Allowed actor | Permission | Step-up | Audit requirement |
|---|---|---|---|---|
| Create intent | Internal service principal only | `notifications:intents:create` for tenant and purpose | No, unless source service policy requires it | Intent payload hash, source service, idempotency key |
| Read own pending feed | Customer user | Own `recipient_user_id` only | No | Read audit sampled; ack always audited |
| Ack pending notification | Customer user | Own pending row only | No | Before/after state, ack idempotency key |
| Read failure queue | Notification operator, support agent, SRE | Tenant-scoped `notifications:failures:read` | No for redacted view; yes for raw debug ref access | Query reason, filters, returned count |
| Replay notification | Notification operator or support lead | `notifications:replay:create` | Required for security, legal, OTP, support-safety, or customer-impacting replay | Reason code, approver, step-up ref, old/new attempts |
| Approve provider readiness | Notification admin plus release manager | `notifications:readiness:approve` | Required | Evidence refs, expiry, exact tuple |
| Suspend provider readiness | Notification admin, SRE incident commander, security admin | `notifications:readiness:suspend` | Required unless active Sev1 break-glass is recorded | Reason, incident id, exact tuple |
| Activate provider template | Notification admin | `notifications:templates:activate` | Required | Template evidence, locale, provider id |
| View raw provider payload ref | Security/privacy approved support lead or SRE | `notifications:payload_ref:read` | Required | Access justification, ref only; no plaintext in app logs |
| Process provider webhook | Webhook service principal | Provider route allowlist | Not applicable | Receipt id, proof status, dedupe outcome |

Step-up requirements use a single-use, target-bound token with action, tenant, target id, actor, expiry, and risk context. If the V2-026 step-up contract is unavailable, protected actions must fail with `403 step_up_unavailable`.

Break-glass:

- Only `suspend` may use break-glass without step-up during an active incident.
- Break-glass must write an audit row, page SRE and security, and expire within 2 hours unless converted to normal approval.

## API And Route Contract

New implementation must align with V2-050 route shape. The old draft path `/v1/webhooks/notifications/{provider}` is not the preferred route and may exist only as a registered compatibility alias approved by V2-050.

Common requirements:

- All state-changing routes require the opaque `Idempotency-Key` header, authenticated actor, tenant context, and JSON request/response bodies unless the status is `204`. `X-Request-Id` and `X-Correlation-Id` are optional correlation headers; ingress generates and returns them when absent, and neither header participates in idempotency scope, `request_hash`, replay, or conflict decisions.
- Success response envelope: `{"data": ..., "meta": {"request_id": "...", "trace_id": "..."}}`.
- Error envelope: `{"error": {"code": "...", "message": "...", "retryable": false, "field_errors": []}, "meta": {"request_id": "..."}}`.
- No response may include plaintext phone, email, push token, OTP, provider secret, raw provider response, bearer URL, or support private note.
- Pagination uses `limit` and opaque `cursor`; maximum `limit` is 100.
- Standard error codes: `400 invalid_request`, `401 unauthenticated`, `403 forbidden`, `403 step_up_required`, `403 step_up_unavailable`, `404 not_found`, `409 idempotency.key_reuse`, `409 illegal_state_transition`, `422 policy_blocked`, `423 gate_closed`, `429 rate_limited`, `503 provider_unavailable`, `503 dependency_unavailable`.

| Route | Producer and consumer | Request schema | Success | Idempotency and rate limit | Audit and privacy |
|---|---|---|---|---|---|
| `POST /v1/notifications/intents` | Producer: internal domain services. Consumer: V2-011 outbox | `recipient_user_id`, `classification`, `purpose`, `template_key`, `locale`, `payload_ref`, `channel_policy`, `ttl_seconds`, `source_event_id` | `202` with `notification_id`, `state`, `policy_snapshot_id` | Shared V2-004 scope `notifications.intent.create` keyed by `Idempotency-Key`; 120/min/service/tenant default | Audit create; payload ref only |
| `GET /v1/me/notifications/pending` | Producer: customer app. Consumer: pending feed | `limit`, `cursor`, optional `surface` | `200` with pending rows and cursor | 300/min/user | Own rows only; no provider metadata |
| `POST /v1/me/notifications/{notification_id}/ack` | Producer: customer app. Consumer: pending feed | `ack_reason`, `client_seen_at`, `surface` | `204` or `200` idempotent ack | Shared V2-004 scope `notifications.pending.ack` keyed by `Idempotency-Key`; 120/min/user | Audit ack; own row only |
| `GET /v1/operator/notifications/failures` | Producer: operator/support/SRE. Consumer: support console | filters: `tenant_id`, `state`, `classification`, `provider`, `age`, `cursor` | `200` redacted failure rows | 60/min/actor | Audit sensitive read; no raw payload |
| `POST /v1/operator/notifications/{notification_id}/replay` | Producer: support lead/operator. Consumer: replay worker | `reason_code`, `target_channel`, `force_stub`, `expected_state`, `approval_ref` | `202` with `replay_id` | Shared V2-004 scope `notifications.replay.request` keyed by `Idempotency-Key`; 10/min/actor and 3/hour/notification | Audit replay and step-up when required |
| `GET /v1/admin/notifications/provider-readiness` | Producer: admin/release/SRE. Consumer: admin console | filters by provider/channel/template/environment | `200` readiness rows and blocking codes | 60/min/actor | Audit read sampled; redacted credential refs |
| `POST /v1/admin/notifications/provider-readiness/{provider}/{channel}/approve` | Producer: notification admin and release manager. Consumer: gate evaluator | `environment`, `tenant_scope`, `template_key`, `locale`, `app_surface`, `evidence_refs`, `expires_at`, `reason_code` | `200` new readiness state | Shared V2-004 scope `notifications.provider_readiness.approve` keyed by `Idempotency-Key`; 5/min/actor | Step-up and immutable audit required |
| `POST /v1/admin/notifications/provider-readiness/{provider}/{channel}/suspend` | Producer: admin/SRE/security. Consumer: gate evaluator | `environment`, `tenant_scope`, `template_key`, `locale`, `reason_code`, `incident_id` | `200` suspended state | Shared V2-004 scope `notifications.provider_readiness.suspend` keyed by `Idempotency-Key`; 20/min/actor during incident | Step-up or break-glass audit |
| `GET /v1/admin/notifications/templates` | Producer: admin. Consumer: template console | filters by channel/provider/locale/status | `200` template rows | 60/min/actor | No rendered customer PII |
| `POST /v1/admin/notifications/templates/{template_key}/activate` | Producer: admin. Consumer: template registry projection | `provider`, `channel`, `locale`, `provider_template_id`, `evidence_refs`, `effective_at` | `200` active registration | Shared V2-004 scope `notifications.template.activate` keyed by `Idempotency-Key`; 5/min/actor | Step-up and audit required |

## Provider Webhook Contracts

Webhook routes:

- `POST /v1/webhooks/msg91/notifications`
- `POST /v1/webhooks/twilio/whatsapp`
- `POST /v1/webhooks/mailgun/events`
- `POST /v1/webhooks/expo-push/receipts` if Expo receipt callbacks are supported; otherwise receipts are polled by worker.

Common webhook behavior:

- The raw body is durably recorded before parsing when retention gates are available.
- Signature/proof verification happens before business-field trust.
- Valid duplicate events return `200` with no second mutation.
- Malformed requests return `400`.
- Invalid trusted-provider signature returns `401` and no tenant mutation.
- Storage/dependency failure returns `503` so provider retry can occur.
- MSG91 callbacks without configured cryptographic proof return `202` after record-only receipt and cannot mutate delivery state.
- Webhook flood rate limit is 600/min/provider account and 60/min/dedupe key; excess valid events are queued or `429` only if no durable queue capacity remains.

Provider event normalization schema:

```json
{
  "receipt_id": "uuid",
  "provider": "mailgun_email",
  "provider_account_id": "string",
  "event_family": "delivered|failed|bounced|complained|unsubscribed|opened|clicked|unknown",
  "provider_message_id": "string",
  "provider_event_id": "string",
  "occurred_at": "iso-8601",
  "signature_status": "valid|invalid|absent|not_supported",
  "proof_status": "trusted|untrusted|replayed",
  "dedupe_key": "string",
  "raw_body_hash": "sha256",
  "safe_summary": {}
}
```

Webhook ownership:

- Producer: external provider or receipt polling worker.
- Consumer: V2-011 webhook ingestor and state transition worker.
- Schema owner: Notifications platform owner.
- Privacy owner: Privacy owner approves `safe_summary` fields.
- Error owner: SRE owns queue, DLQ, and retry behavior.

## OTP, Security, And Critical Non-Drop Invariant

For `classification in ("security", "legal", "transactional_order", "support")` with critical purposes such as OTP, active order, substitution decision, delivery, and support safety:

- quiet hours cannot defer the row;
- marketing consent cannot block the row;
- cost guard cannot silently skip the row;
- missing template/credential/provider health cannot convert the row to success or suppression;
- no allowed channel means `requires_operator_attention`, alert, and explicit owner result;
- replay requires capability, reason, idempotency, audit, and target-bound step-up when applicable.

For OTP specifically:

- V2-026 owns OTP generation, validation, expiry, retries, rate limits, and risk gates.
- V2-011 receives only an OTP send command and challenge id.
- Raw OTP may exist only in memory during provider request construction.
- Persisted rows store challenge id, expiry, template id, redacted recipient facts, policy snapshot, and provider attempt facts.
- If the V2-026 OTP send-command or step-up contract is missing, OTP live sends and OTP replay are blocked.

## Production Gate Evaluator

Every dispatch worker calls `assertProductionGate()` before a live provider call:

```ts
interface ProductionGateInput {
  environment: "local" | "ci" | "staging" | "production";
  mode: "stub_sink" | "sandbox_provider" | "live_non_customer" | "live_customer";
  tenantId: string;
  provider: ProviderKey;
  channel: NotificationChannel;
  templateKey: string;
  locale: string;
  classification: NotificationClassification;
  recipientClass: "customer" | "staff" | "test_recipient";
  appSurface?: "customer" | "rider" | "picker";
  appPlatform?: "ios" | "android" | "web";
}
```

The evaluator returns one of:

- `allow_provider_call`
- `route_to_stub_sink`
- `route_to_sandbox_provider`
- `blocked_by_template`
- `blocked_by_credential`
- `blocked_by_domain_or_sender`
- `blocked_by_cost`
- `blocked_by_app_release`
- `blocked_by_retention`
- `blocked_by_consent_policy`
- `blocked_by_rate_limit`
- `blocked_by_circuit_breaker`
- `requires_operator_attention`

The evaluator output is persisted on `notification_provider_attempt.gate_decision_id` before any external provider call.

Required production gate evidence:

| Gate | Evidence owner | Required evidence | Expiry behavior |
|---|---|---|---|
| Credential | Security owner | Secret ref, rotation date, environment binding, least-privilege scope | Expired credential returns `blocked_by_credential` |
| Template | Notifications product owner and notification admin | Provider template id, locale, DLT/domain fields, rendered fixture, approval evidence | Expired template returns `blocked_by_template` |
| Cost | Finance/cost owner via V2-049 | Reservation and hard-cap policy | Missing cost proof returns `blocked_by_cost` |
| Retention/privacy | Privacy owner via V2-052 | Retention class, provider PII matrix, DPA/subprocessor approval | Missing proof returns `blocked_by_retention` |
| Mobile app | Mobile owner and release manager | Release-build device proof, app version, credential environment, token registration contract | Missing proof returns `blocked_by_app_release` |
| Support | Support operations owner | Failure view, replay runbook, escalation owner, coverage window | Missing proof blocks production enablement |
| SRE | SRE owner | Dashboards, alerts, DLQ, rollback drill, on-call runbook | Missing proof blocks production enablement |

## Security, Privacy, And Provider PII Controls

Provider PII minimization matrix:

| Provider | PII sent | Forbidden fields | Regionality and approval | Retention/deletion rule |
|---|---|---|---|---|
| MSG91 | Phone number, approved SMS/OTP/voice template variables | Raw OTP in storage, payment data, support private note | India route and DLT evidence required where applicable | Store raw provider payload only by approved V2-052 class; deletion requests remove raw refs where legally allowed |
| Twilio WhatsApp | WhatsApp-capable phone, approved template variables or support freeform in service window | OTP outside approved flow, bearer URLs, private notes unless support handoff allows | Subprocessor and region/data-flow approval required before live use | Suppression and audit retained by approved class; raw payload refs restricted |
| Mailgun | Email address, approved template variables, domain metadata | OTP unless template approved, payment data, private notes | Region must be selected and approved with domain evidence | Unsubscribe/complaint suppression retained; raw events by approved class |
| Expo Push | Push token, app surface/platform, opaque notification ids | Phone, email, OTP, raw order detail, bearer URLs | Mobile owner approval and credential environment binding required | Invalid tokens are invalidated and encrypted refs deleted per retention class |
| Direct FCM/APNs | Push token, app topic/bundle id, opaque notification ids | Same as Expo Push | Direct credential approval and app release evidence required | Same as Expo Push |

Controls:

- Provider secrets are stored only in the environment-scoped secret store and referenced by `credential_ref`.
- Raw provider requests/responses are encrypted, access-controlled, and referenced by id only.
- Logs, metrics, analytics events, audit summaries, and provider metadata must use hashes, ids, or redacted summaries.
- Production use of MSG91, Twilio, FCM, APNs, Expo Push, Mailgun, analytics, crash, support, cloud, or device-farm processors requires a privacy owner-approved processor record covering contract/DPA status, subprocessor list, data classes, locations or regions, transfer restrictions, security controls, breach cooperation, deletion/export support, retention commitments, and contact path.
- Provider credentials, approved templates, or passing provider-stub tests are not privacy approval and cannot satisfy BD-011-005.
- Data-subject export must include notification metadata and preference/suppression state, not provider raw payloads unless privacy owner approves a redacted extract.
- Data deletion must delete or anonymize raw refs and push tokens where retention law allows while preserving minimum audit facts needed for fraud, legal, and incident defense.
- Production enablement requires DPA/subprocessor, region, and retention evidence for each provider.
- Customer-facing notification app surfaces must document a privacy owner-approved not-directed-to-children/no-known-child-processing posture or an approved guardian-consent design before live customer sends.

## Abuse Prevention, Rate Limits, And Circuit Breakers

Rate limits:

- Intent creation: 120/min/service/tenant by default, lower for OTP per V2-026.
- Customer pending reads: 300/min/user.
- Customer ack: 120/min/user.
- Replay: 10/min/actor, 3/hour/notification, 50/day/tenant unless incident override.
- Admin approve/template activate: 5/min/actor.
- Admin suspend: 20/min/actor during incident.
- Webhooks: 600/min/provider account and 60/min/dedupe key, with durable queue preferred over rejection.

Circuit breakers:

- Open provider/channel circuit after 5 consecutive provider timeouts or a 20 percent transient failure rate over 5 minutes for the exact provider/channel/environment tuple.
- Open privacy/security circuit immediately on invalid signature spike, suspected tenant-spoof payloads, credential leak, or provider abuse signal.
- When circuit is open, non-critical sends are `blocked_by_circuit_breaker`; critical sends follow fallback and then `requires_operator_attention`.
- Closing a circuit requires SRE owner approval, smoke evidence, and audit.

## Support And Admin Visibility

Support failure view must show:

- `notification_id`, tenant, redacted recipient, classification, purpose, channel, provider, template key, current state, state reason, age, retry count, next action, operator owner, and safe provider error code.
- No plaintext contact point, OTP, provider secret, raw payload, bearer URL, payment data, or support private note.

Replay runbook:

1. Support/operator confirms customer impact and current state.
2. Route checks replay eligibility, tenant authorization, idempotency, rate limits, and expected state.
3. Sensitive rows require step-up and support lead/operator approval.
4. Replay creates `notification_replay_request` and a new outbox/attempt link without mutating old attempts.
5. Replay result is visible in the failure view and emits lifecycle analytics.

Escalation:

- `requires_operator_attention` for critical notifications pages the notification operator and the owning domain service.
- Provider-wide incident pages SRE and release manager.
- Privacy or signature incident pages security and privacy owner and suspends the affected tuple.

## Analytics, Events, Dashboards, And Metrics

All events use this common schema:

```json
{
  "event_id": "uuid",
  "event_name": "notification_provider_attempted",
  "event_version": 1,
  "occurred_at": "iso-8601",
  "tenant_id": "uuid-or-internal-id",
  "notification_id": "uuid",
  "attempt_id": "uuid-or-null",
  "classification": "transactional_order",
  "purpose": "order_delivery_update",
  "channel": "push",
  "provider": "expo_push",
  "template_key": "order_delivery_update",
  "locale": "en-IN",
  "state_from": "queued",
  "state_to": "sending",
  "reason_code": "none",
  "actor_type": "system|customer|operator|admin|provider",
  "source_service": "orders",
  "trace_id": "string",
  "privacy": "redacted_no_raw_pii"
}
```

Lifecycle event taxonomy:

- `notification_intent_created`
- `notification_policy_evaluated`
- `notification_gate_blocked`
- `notification_suppressed`
- `notification_pending_created`
- `notification_provider_attempted`
- `notification_provider_accepted`
- `notification_delivered`
- `notification_failed`
- `notification_bounced`
- `notification_complained`
- `notification_unsubscribed`
- `notification_acked`
- `notification_replay_requested`
- `notification_replayed`
- `notification_readiness_approved`
- `notification_readiness_suspended`
- `notification_template_activated`
- `notification_dlq_enqueued`
- `notification_circuit_opened`
- `notification_circuit_closed`

Metric names and dimensions:

| Metric | Type | Dimensions | Owner | Alert threshold |
|---|---|---|---|---|
| `notifications.intent.created_total` | Counter | env, tenant_hash, classification, purpose | Notifications platform | Sudden 5x baseline spike |
| `notifications.gate.blocked_total` | Counter | env, provider, channel, blocking_code | Release/SRE | Any production critical block for 5 min |
| `notifications.provider.attempt_total` | Counter | env, provider, channel, classification, result | SRE | Error ratio > 5 percent for 10 min |
| `notifications.provider.latency_ms` | Histogram | env, provider, channel | SRE | p95 > provider SLO for 10 min |
| `notifications.delivery.success_total` | Counter | env, provider, channel, classification | Product/SRE | Critical success drops below 99 percent rolling 30 min |
| `notifications.pending.ack_latency_ms` | Histogram | env, app_surface, classification | Product/Mobile | Critical p95 ack > 15 min |
| `notifications.webhook.signature_invalid_total` | Counter | env, provider | Security/SRE | > 10 invalid/min/provider |
| `notifications.dlq.depth` | Gauge | env, work_type, provider | SRE | > 0 critical rows for 5 min or > 100 any rows |
| `notifications.operator_attention.open` | Gauge | env, classification, owner | Support/SRE | > 0 security/legal critical rows for 5 min |
| `notifications.replay.success_total` | Counter | env, provider, channel | Support | Replay failure ratio > 10 percent |
| `notifications.opt_out.total` | Counter | env, channel, provider, scope | Privacy/Product | Complaint spike > 2x baseline |
| `notifications.invalid_token.cleanup_total` | Counter | env, app_surface, platform | Mobile/SRE | Invalid token rate > 10 percent |
| `notifications.cost_guard.block_total` | Counter | env, provider, channel | Finance/SRE | Any critical block for 5 min |
| `notifications.readiness.state` | Gauge | env, provider, channel, state | Release | Unexpected production_enabled tuple |

Cardinality policy:

- Metrics must not include user id, notification id, attempt id, phone, email, token, provider message id, or raw error text.
- Tenant dimension must be hashed or bucketed for shared dashboards.

Dashboards:

- SRE dashboard: provider health, DLQ, circuit breakers, latency, alert status.
- Support dashboard: operator attention, replay outcomes, redacted failures by tenant.
- Privacy dashboard: unsubscribe, complaint, suppression, raw payload access.
- Release dashboard: readiness state, production gate evidence, canary status.

## Production Operations

SLOs:

- No silent drop for critical classifications: every critical row reaches terminal success, explicit suppression/block, or `requires_operator_attention` with alert.
- Durable intent write availability target: 99.9 percent monthly for non-marketing notifications.
- Critical provider attempt starts within 60 seconds p95 after gate allow when provider circuit is closed.
- Trusted webhook durable receipt within 5 seconds p95 while provider route is healthy.
- Operator attention alert fires within 5 minutes for security, legal, active-order, and support-safety rows.

Queue and retry policy:

- Transient provider failures retry with exponential backoff and jitter: 1 min, 5 min, 15 min, 60 min, then DLQ unless a classification-specific TTL expires earlier.
- Permanent provider errors do not retry and must update suppression when applicable.
- Unknown provider-accepted outcomes move to `unknown_pending_reconcile` and schedule reconcile before DLQ.
- Retry attempts must reuse the notification id and create a new attempt id.

DLQ schema:

- `work_type`: `send_attempt`, `webhook_apply`, `reconcile`, `replay`, `receipt_poll`.
- `reason_code`: controlled enum, no raw provider text.
- `owner`: SRE, support, notifications platform, privacy, or source domain.
- `next_action`: `retry`, `manual_review`, `suspend_provider`, `privacy_review`, `discard_after_approval`.

Incident severity:

- Sev1: critical notifications silently dropping, cross-tenant leak, credential leak, provider sends to unauthorized recipients.
- Sev2: provider-wide outage for critical channel, DLQ critical rows, invalid signature spike.
- Sev3: non-critical provider degradation, marketing suppression ingestion issue, dashboard partial outage.

Rollback verification:

- Setting readiness to `suspended` must stop new provider calls within 1 minute.
- Dispatch mode must route to `stub_sink` or permitted fallback.
- Webhook receipt and reconciliation remain active unless security owner disables the route.
- Rollback drill evidence must include before/after metrics, audit id, incident id, and smoke result.

## Release Manifest And Readiness Evidence

Each release manifest applies only to the exact provider/channel/template/locale/app_surface tuple it names. Broad provider, channel, template, locale, or app-surface enablement is forbidden without separate tuple evidence.

Release manifest schema:

```json
{
  "manifest_version": 1,
  "environment": "production",
  "tenant_scope": "tenant-id-or-all",
  "provider_tuple": {
    "provider": "mailgun_email",
    "channel": "email",
    "template_key": "order_receipt",
    "locale": "en-IN",
    "app_surface": null
  },
  "mode": "live_customer",
  "feature_flag": "notifications.mailgun_email.order_receipt.en_IN",
  "evidence_refs": {
    "credential": "ref",
    "template": "ref",
    "cost": "ref",
    "retention": "ref",
    "processor_dpa": "ref",
    "subprocessor": "ref",
    "transfer_region": "ref",
    "provider_pii": "ref",
    "raw_payload_access": "ref",
    "deletion_export": "ref",
    "support": "ref",
    "sre": "ref",
    "smoke": "ref",
    "rollback_drill": "ref",
    "breach_escalation": "ref",
    "privacy_approval": "ref"
  },
  "approvals": {
    "product_owner": "actor-id",
    "engineering_owner": "actor-id",
    "privacy_owner": "actor-id",
    "sre_owner": "actor-id",
    "release_manager": "actor-id"
  },
  "expires_at": "iso-8601"
}
```

Canary requirements:

- Enable one tenant, one provider, one channel, one template, one locale at a time.
- Start with `live_non_customer` smoke, then a limited customer cohort only after smoke passes.
- Canary success threshold: zero unauthorized sends, zero raw PII log findings, zero critical DLQ rows, provider accepted p95 under 60 seconds, alert test passed, rollback drill completed.
- Stop condition: any cross-tenant mismatch, invalid signature mutation, unauthorized recipient, Sev1/Sev2 alert, or complaint spike above threshold.

`readiness_after.json` schema:

```json
{
  "spec_id": "V2-011",
  "contract_status": "blocked_pending_blocked_decisions|implementation_ready_stub_only|production_candidate|production_enabled",
  "production_enablement_status": "blocked_no_live_customer_sends|gated|enabled",
  "blocked_decisions": [
    {
      "id": "BD-011-001",
      "owner": "Identity and AppSec owners",
      "required_decision": "string",
      "engineering_gate": "string",
      "status": "open|closed"
    }
  ],
  "required_test_suites": [],
  "gate_evidence_refs": [],
  "generated_at": "iso-8601"
}
```

Validation command required from implementation:

```bash
notifications-readiness validate --spec V2-011 --schema v2-011.readiness.schema.json --input readiness_after.json
```

The validator must fail if any blocked decision is open while `contract_status` is `production_candidate` or `production_enabled`.

## Testing Requirements

Provider-stub contract tests are required before integration is considered complete.

Shared adapter tests:

- readiness states for disabled, stub, sandbox, production candidate, production enabled, and suspended;
- no provider call when credential/template/domain/app/cost/retention/support/SRE gate is missing;
- idempotency key reuse and duplicate response behavior;
- transient/permanent error classification;
- sanitized error storage and raw response restriction;
- cost reservation reserve/settle/release calls;
- no forbidden PII fields in logs, metrics, provider metadata, analytics, audit summaries, or webhook summaries;
- direct provider import lint;
- provider quota, backoff, circuit-breaker, and DLQ behavior.

RBAC and API contract tests:

- positive and negative authz tests for every route in the API contract;
- object-level tenant isolation tests;
- step-up required, expired, reused, wrong-target, and unavailable cases;
- error envelope, status code, pagination, idempotency, and rate-limit tests;
- audit row creation for every state-changing and sensitive-read route.

Source-of-truth and state-machine tests:

- legal and illegal transitions for intent, outbox, pending feed, readiness, event receipt, event apply, and replay;
- duplicate webhook and duplicate idempotency behavior;
- rollback from `production_enabled` to `suspended`;
- migration tests proving existing tables satisfy required fields and constraints.

Consent and suppression tests:

- opt-in, opt-out, unsubscribe, complaint, hard bounce, invalid token, quiet-hour, and marketing suppression behavior;
- marketing send with missing consent is suppressed without provider call;
- security/legal/critical order rows bypass marketing opt-out and quiet hours but never silently succeed;
- provider unsubscribe updates only the allowed channel/purpose scope.

Webhook tests:

- valid, invalid, replayed, altered-body, wrong-url, duplicate, out-of-order, and tenant-spoof fixtures;
- Twilio signature fixtures for form and JSON bodies;
- Mailgun HMAC timestamp/token fixtures and replay-token cache;
- MSG91 `signed_hmac_query`, `ip_allowlist_plus_secret`, and `crqid_match_untrusted` fixtures;
- server-owned tenant/message mapping only;
- webhook flood and durable queue failure behavior.

Push tests:

- Expo token registration projection, rotation, deletion, permission denied, permission revoked, invalid token cleanup;
- pending-feed item created for every critical push;
- push receipt success and failure mapping;
- app killed/background/offline ack reconciliation;
- foreground/background payload version behavior by app surface;
- direct FCM/APNs adapters remain disabled without explicit gate evidence.

Support and operations tests:

- failure views redact raw PII and show required next-action fields;
- replay runbook creates new attempt and audit without mutating old attempt;
- raw provider payload access requires step-up and approved role;
- SLO alert thresholds, DLQ, queue retry, provider rate limits, circuit breakers, incident escalation, and rollback drill tests;
- `readiness_after.json` schema validation and failure when blocked decisions are open.

Privacy tests:

- provider PII matrix enforcement;
- raw payload refs stored only in encrypted restricted storage;
- provider retention class missing blocks production;
- data-subject export/deletion behavior;
- logs, metrics, analytics, audit, and safe summaries contain no raw phone, email, push token, OTP, secret, bearer URL, or private note.

## Acceptance Criteria

- [ ] Authority is unambiguous: this file is the V2-011 implementation authority and conflicting older V2-011 text is superseded.
- [ ] Provider adapters exist for MSG91, Twilio WhatsApp, Mailgun, Expo Push Service, direct FCM, and direct APNs, with direct FCM/APNs disabled by default.
- [ ] Fake provider and sandbox/test sinks pass deterministic contract tests.
- [ ] Production gate evaluator blocks live sends without approved credentials, templates, DLT/domain/app credentials, cost, retention, release, support, SRE, and smoke evidence.
- [ ] RBAC, step-up, object authorization, rate limits, audit, error envelope, idempotency, and status codes are implemented and tested for every API.
- [ ] Source-of-truth tables and legal transition oracle exist for intents, outbox, provider attempts, webhooks, event apply, suppression, preference, pending-feed, replay, readiness, audit, and DLQ.
- [ ] Consent, opt-out, unsubscribe, quiet-hour, legal-basis, suppression, and transactional-vs-marketing rules pass tests.
- [ ] Provider fallback/channel selection is deterministic and persisted in the policy snapshot.
- [ ] MSG91 callbacks are record-only/untrusted unless a configured proof mode passes.
- [ ] Twilio and Mailgun signature verification fixtures pass before tenant mutation.
- [ ] Expo push path creates pending-feed fallback for critical notifications and handles denied/revoked OS permission.
- [ ] OTP/security/legal/critical notifications cannot be silently dropped.
- [ ] Webhook routes align with V2-050 or have registered compatibility aliases.
- [ ] Provider metadata, logs, metrics, audit summaries, analytics events, and support views exclude raw PII, OTPs, provider secrets, support private notes, and bearer URLs.
- [ ] Analytics lifecycle events, metrics, dashboards, owners, dimensions, cardinality limits, and alert thresholds are implemented.
- [ ] SLOs, DLQ, retry/backoff, circuit breaker, incident, support escalation, and rollback drill requirements pass tests.
- [ ] `readiness_after.json` schema and validator command exist, and validation fails when blocked decisions are open but status claims production readiness.
- [ ] No production provider tuple can enter `production_enabled` until all `BLOCKED DECISION` items are closed and release manifest evidence is approved.

## Rollout, Rollback, Monitoring, And Support

1. Implement schemas, migrations, fake providers, adapter interfaces, production gate evaluator, direct provider import lint, and state transition oracle.
2. Implement RBAC, step-up checks, audit writes, rate limits, and route contract tests.
3. Implement notification APIs and V2-050 webhook routes in record-only mode.
4. Implement provider contract tests, webhook fixtures, consent/suppression tests, and privacy redaction tests.
5. Implement analytics events, metrics, dashboards, alerts, DLQ, circuit breakers, and support failure view.
6. Implement Expo token registration projection and pending-feed fallback using accepted app-spec contracts.
7. Enable staging `sandbox_provider` only for allowlisted non-customer recipients.
8. Load production credentials and template/domain/app release evidence as disabled `production_candidate`.
9. Run non-customer live smoke for one provider/channel/template/locale tuple at a time.
10. Promote a provider/channel/template/app-surface tuple to `production_enabled` only after all gates close, blocked decisions are closed, canary thresholds pass, and release manifest is approved.
11. Roll back by setting readiness state to `suspended`, dispatch mode to `stub_sink` or allowed fallback, and keeping webhook receipt/reconciliation active unless security owner disables the route.
12. Support monitors failure views and operator-attention queues during rollout; SRE owns alerts and incident coordination.

## BLOCKED DECISION

### BD-011-001: OTP And Target-Bound Step-Up Contract

- Owner: Identity owner and AppSec owner.
- Required decision: Accepted V2-026 contract for OTP send command, challenge id fields, OTP retry/rate limits, sensitive replay policy, and single-use target-bound step-up token schema.
- Engineering gate: OTP, voice fallback, sensitive replay, provider readiness approval, template activation, and protected raw-payload access fail closed until this is accepted.

### BD-011-002: Canonical Route Shape And Alias Approval

- Owner: API platform owner.
- Required decision: Accepted V2-050 route shape, auth envelope, route alias registry, webhook alias policy, error envelope, and idempotency header contract.
- Engineering gate: Public API and webhook routes cannot be marked implementation-ready until this is accepted.

### BD-011-003: Template Registry Contract

- Owner: Template/communications product owner and notifications platform owner.
- Required decision: Accepted V2-041 template registry contract for template keys, locale fallback, provider template ids, DLT fields, approval state, activation, and rollback.
- Engineering gate: Live provider sends and template activation fail closed until this is accepted.

### BD-011-004: Cost Reservation Contract

- Owner: Cost/finance owner and notifications platform owner.
- Required decision: Accepted V2-049 reservation, settle, release, hard-cap, override, and audit contract for provider sends.
- Engineering gate: Live provider sends fail with `blocked_by_cost` until this is accepted.

### BD-011-005: Retention, Raw Payload, And Provider PII Classes

- Owner: Privacy owner.
- Required decision: Accept V2-052 retention classes and privacy owner approval for notification intent metadata, raw provider payload refs, provider event receipts, audit logs, suppression rows, push tokens, deletion/export handling, DPA/subprocessor evidence, transfer/region posture, processor breach cooperation, and raw payload access controls.
- Engineering gate: Production provider calls, raw webhook storage, push-token registration, provider readiness evidence, and release manifest approval fail closed until retention/provider PII, DPA/subprocessor, transfer/region, deletion/export, and raw-payload access evidence are accepted.

### BD-011-006: Mobile Token Registration And Push UX Contract

- Owner: Mobile app owners.
- Required decision: Accepted V2-010/V2-015/V2-016 contracts for push token registration, OS permission states, foreground/background display, app surface ownership, channel/category policy, release-build evidence, and invalid token cleanup.
- Engineering gate: Expo, direct FCM, and direct APNs live customer sends fail closed until this is accepted.

### BD-011-007: Support Handoff And WhatsApp Service Window Contract

- Owner: Support operations owner and V2-042 owner.
- Required decision: Accepted support handoff contract for inbound WhatsApp/support messages, 24-hour service window source, private-note boundaries, escalation owner, and replay/customer-explanation workflow.
- Engineering gate: WhatsApp freeform support replies and support-safety production sends fail closed until this is accepted.

### BD-011-008: Launch Gate, Staffing, And Production Signoff

- Owner: Release manager and V2-023 launch owner.
- Required decision: Accepted pilot launch gate for support staffing, app-store/internal release ownership, remaining production gates, canary cohort, incident coverage, and rollback drill evidence.
- Engineering gate: No provider/channel/template/app-surface tuple may enter `production_enabled` for live customers until this is accepted.

## Definition Of Done

V2-011 reaches `implementation_ready_stub_only` only when adapter interfaces, fake providers, local/CI contract tests, schemas, state transition oracle, RBAC contracts, route contracts, audit contracts, and privacy-safe analytics contracts pass with all live providers disabled.

V2-011 reaches `production_candidate` only when all `BLOCKED DECISION` items are closed, migrations are complete, provider-specific gates have evidence, support/SRE/privacy dashboards exist, canary plans are approved, and `readiness_after.json` validates.

V2-011 reaches `production_enabled` only for an exact provider/channel/template/locale/app-surface tuple after release manifest approval, smoke success, alert test, DLQ/replay/redaction/cost/rollback drills, and V2-023 launch gates pass. Until then, production customer sends remain blocked.
