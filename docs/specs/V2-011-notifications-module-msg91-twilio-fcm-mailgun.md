spec_id: V2-011
title: Phase 1 MSG91 OTP Transport
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires real-provider evidence
updated_at: 2026-08-10

# V2-011: Phase 1 MSG91 OTP Transport

Phase 1 uses MSG91 SMS only for owner, operator, picker, rider, and customer OTP
delivery. V2-026 owns OTP/session policy; this spec owns the narrow provider
transport, approved Indian DLT template mapping, +91 normalization, opaque
provider references, bounded retry classification, and scrubbed diagnostics.

The provider payload contains only the minimum approved fields. OTP values,
phones, template parameters, provider responses, and credentials are absent
from logs and checked-in receipts.

Twilio, FCM/push, WhatsApp, voice, email/Mailgun, marketing, preference centers,
order alerts, campaign automation, and multi-provider failover are deferred.
The app polls canonical state. Existing unused adapters may remain but must not
be launch dependencies.

Acceptance requires one real non-production MSG91 send/verify receipt for each
actor flow shape, plus focused expiry, cooldown, rate-limit, provider-failure,
and PII-scrubbing tests.
