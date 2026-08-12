spec_id: V2-011
title: Phase 1 MSG91 Default OTP Widget Transport
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires real-provider evidence
updated_at: 2026-08-12

# V2-011: Phase 1 MSG91 Default OTP Widget Transport

Phase 1 uses MSG91 SMS only for owner, operator, picker, rider, and customer OTP
delivery. V2-026 owns OTP/session policy; this spec owns the narrow provider
transport, +91 normalization, opaque provider references, bounded retry
classification, and scrubbed diagnostics.

The bounded pilot uses MSG91's default, unbranded OTP Widget SMS configuration.
Zapna keeps its existing native OTP screens and server-owned auth policy; only
the provider transport is replaced. The provider widget identifier is
configuration, while account auth keys and verified access tokens remain
server-side secrets. A successful widget verification is accepted only after
Zapna's server verifies the provider result and binds it to the expected phone
and current proof flow.

Zapna-branded SMS, a Zapna sender ID, custom SMS copy, direct SendOTP, and their
principal-entity, PE-TM, header, and DLT-template approvals are deferred until
the business has valid Indian DLT registration. The pilot must not use a
fabricated principal-entity ID or treat a dashboard-only sender record as
telecom approval.

The provider payload contains only the minimum approved fields. OTP values,
phones, template parameters, provider responses, and credentials are absent
from logs and checked-in receipts.

Twilio, FCM/push, WhatsApp, voice, email/Mailgun, marketing, preference centers,
order alerts, campaign automation, and multi-provider failover are deferred.
The app polls canonical state. Existing unused adapters may remain but must not
be launch dependencies.

Acceptance requires one real MSG91 default-widget send/verify receipt, plus
focused proof that every active actor flow uses the same verified provider
boundary and preserves expiry, cooldown, rate-limit, provider-failure, and
PII-scrubbing behavior.
