spec_id: V2-011
title: Phase 1 Minimal Notifications And Pending Feed
status: Phase 1 reset contract
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review before live sends
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-13

# V2-011: Phase 1 Minimal Notifications And Pending Feed

## Status

V2-011 is rewritten as a minimal transactional notification and pending-feed
contract. It does not enable a multi-provider notification platform.

Live SMS, WhatsApp, push, or email provider sends are optional and default-off.
The guaranteed Phase 1 behavior is a backend pending feed plus stub sink events
that apps and the operator board can poll.

## Purpose

Provide reliable, privacy-safe nudges for order and operations events without
making live provider integrations a blocker for the pilot.

## Phase 1 Scope

- Create pending-feed items for customer, operator, picker, and rider surfaces.
- Use stub sink for local/CI/staging notification attempts.
- Optionally enable minimal transactional provider sends only for approved
  templates and channels after evidence exists.
- Notify/refetch hints for order created, payment paid/failed, order ready for
  picking, item unavailable, packed, rider assigned, picked up, delivered,
  delivery failed, and import/publish attention.
- Deduplicate by source event and recipient.
- Store only route hints, opaque object references, safe reason codes, and
  expiry.

## Rich-Commerce Follow-On Event Hints

When the owning follow-on spec is implemented and enabled, V2-011 also accepts
transactional refetch hints for:

- V2-038 return information required, decision recorded, refund pending,
  refunded, or reconciliation required;
- V2-040 receipt/tax-document available or document review required;
- V2-045 recurring cycle due, changed, skipped, or expired;
- V2-059 substitution proposal awaiting customer, expiring, accepted, rejected,
  expired, or operator review required; and
- V2-073 Support Zapna payment state, fixed-term activation/expiry, manual-renew
  availability, or refund state.

V2-039 campaign/offer marketing is not added to V2-011. A promotion may appear
only through an ordinary storefront refetch; the transactional pending feed
must not become a campaign channel. Follow-on payloads keep the existing strict
allowlist and contain opaque ids, safe state/reason, route hint, schema version,
expiry, and `refetch_required` only. They never contain basket/item names,
return evidence, document bodies, coupon codes, contribution amounts, or PII.

## Out Of Scope

- Marketing campaigns, preference center, broad consent platform, multi-provider
  orchestration, Mailgun-only program, WhatsApp support workflow, OTP ownership,
  direct FCM/APNs migration, provider settlement/cost platform, customer support
  platform, and live provider rollout as a Phase 1 dependency.

## Dependencies And Foundation

- V2-003: order lifecycle events.
- V2-012: payment state events.
- V2-013: operator attention feed.
- V2-016/V2-015/V2-028: picker/rider/delivery events.
- Stock import/publish specs: import attention and publish completion.
- V2-004: API envelope, RLS, idempotency, queues.
- V2-026: recipient identity and roles.
- V2-050: generated clients and route compatibility.
- Notification-owned provider gates and pending-feed switches.

## Core Data Model

| Record | Purpose |
|---|---|
| `notification_intent` | One source-domain request to notify a recipient or role. |
| `pending_feed_item` | Pollable/refetchable app item with route key, object ref, safe title key, reason code, state, and expiry. |
| `notification_attempt` | Stub or provider attempt with channel, template key, state, dedupe key, and safe error. |
| `notification_delivery_event` | Append-only lifecycle events such as created, seen, acked, expired, failed, or suppressed. |

Payloads may contain:

- `route_key`
- `object_type`
- `object_id`
- `notification_id`
- `schema_version`
- `expires_at`
- `safe_reason_code`
- `refetch_required`

Payloads must not contain raw phone, email, push token, OTP, full address,
payment instrument, item-level private notes, bearer URLs, or provider secrets.

## API Contract

| Method | Route | Purpose |
|---|---|---|
| `GET` | `/v1/notifications/pending-feed` | Current actor's pending feed items. |
| `POST` | `/v1/notifications/pending-feed/{item_id}/ack` | Mark item seen/acked. Requires idempotency. |
| `POST` | `/v1/internal/notifications/intents` | Source services enqueue a transactional intent. |
| `GET` | `/v1/operator/notifications/pending-feed` | Operator attention feed for active outlet. |

Provider-specific webhook routes are not Phase 1 requirements. If a live
provider is enabled later for a minimal transactional template, its route and
signature verification must be added by a provider-specific change.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Read/ack own order notification feed. |
| Operator | Read/ack outlet operator attention feed. |
| Picker | Read/ack assigned picker feed. |
| Rider | Read/ack assigned rider feed. |
| System worker | Create intents from source-domain events. |

## Notification Guards

| Guard | Default | Effect |
|---|---|---|
| `notifications.pending_feed.enabled` | on | Enables pollable feed. |
| `notifications.stub_sink.enabled` | on | Stores attempts without external provider calls. |
| `notifications.sms.transactional.enabled` | off | Allows approved SMS transactional sends only. |
| `notifications.push.transactional.enabled` | off | Allows approved push sends only. |
| `notifications.email.transactional.enabled` | off | Allows approved email sends only. |
| `notifications.live_provider.enabled` | off | Master live provider emergency stop. |

Disabling live providers must not delete pending-feed items or source-domain
events.

## State Machine

Intent states:

```text
created
-> pending_feed_created
-> attempted_stub
-> terminal
```

Optional provider path:

```text
pending_feed_created
-> provider_attempted
-> provider_accepted
-> delivered
```

Failure states:

```text
suppressed
failed
expired
requires_operator_attention
```

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Push/SMS provider is disabled. | Pending-feed item is still created; app/operator polling remains the fallback. |
| Duplicate order-created event arrives. | Dedupe key prevents duplicate active feed items for same recipient/source event. |
| Old app receives unknown route key. | App ignores the item safely and refetches order list/detail. |
| Picker unavailable item needs operator attention. | Operator pending feed receives a safe route hint to the order detail. |
| Customer notification would expose address or item note. | Payload is rejected by schema/privacy tests. |
| Live provider send fails. | Attempt records safe failure; pending-feed item remains visible until ack/expiry. |

## Verification Evidence Required

- Schema tests proving allowed payload fields and forbidden PII rejection.
- Unit tests for intent, pending feed, ack, expiry, dedupe, and stub sink state.
- Contract tests for pending-feed routes and internal intent route.
- Permission tests for customer, operator, picker, rider, wrong outlet, and
  unassigned actor.
- Integration tests for V2-003/V2-012/V2-013/V2-016/V2-015/V2-028 source
  events, or explicit evidence that V2-016/V2-015 events are emitted through
  V2-003/V2-028 only.
- Rollback tests proving provider disable keeps pending feed active.
- If live sends are enabled: template evidence, credential reference, provider
  signature/webhook evidence where applicable, smoke run, redaction proof, and
  owner approval.

## Definition Of Done

- Pending feed and stub sink support the Phase 1 operational loop.
- Source-domain events create safe route-hint notifications for the right actor.
- Provider sends are optional, default-off, and not required for the pilot to
  operate.
- No marketing platform, broad consent center, multi-provider orchestration,
  support platform, or live push/SMS/email dependency is introduced.
