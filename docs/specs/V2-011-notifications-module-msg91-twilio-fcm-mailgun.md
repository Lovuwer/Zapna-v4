spec_id: V2-011
title: Phase 1 MSG91 OTP Transport; Notifications Deferred
status: Phase 1 reset contract
production_readiness: Not self-approved; requires DLT/provider evidence
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-011: Phase 1 MSG91 OTP Transport; Notifications Deferred

## Active Scope

MSG91 SMS is used only as the OTP transport for customer and operator-created
staff authentication. V2-026/V2-067 own auth policy, eligibility, attempts,
sessions, and enumeration-safe responses.

The transport adapter sends only approved India DLT templates, normalized +91
numbers, opaque correlation references, and the minimum OTP fields.

## Deferred

Push/FCM, transactional order SMS, WhatsApp, voice fallback, email, marketing,
campaigns, substitution prompts, delivery alerts, and notification preference
centres are not launch dependencies and must remain hidden.

Customer, picker, and rider apps refresh/poll current backend state while
visible.

## Safety And Verification

- DLT entity/header/template registration and test evidence before live SMS.
- Secret redaction, phone scrubbing, rate/cooldown, provider timeout/unknown,
  and duplicate-send protection.
- No OTP value or raw phone in logs, audit, metrics, analytics, or errors.
- Provider outage fails authentication safely and never changes an order.
- Tests prove no FCM token registration or order-notification dependency exists.

## Definition Of Done

- MSG91 reliably carries bounded OTP messages.
- Auth policy remains outside the transport.
- No push, marketing, fallback channel, or general notification platform is
  introduced.

## Foundation Usage Evidence

- Owning product/spec slice: V2-011 MSG91 OTP transport.
- Foundation owners: V2-026 auth and V2-004 outbox/idempotency/observability.
- Forbidden/deferred: FCM, Twilio, Mailgun, WhatsApp, voice, marketing,
  preference centre, and V2-048.
- New foundation introduced: No.
