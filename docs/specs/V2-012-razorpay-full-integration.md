spec_id: V2-012
title: Razorpay Prepaid Payments
status: Deferred after Phase 1 COD pilot
production_readiness: Existing implementation retained dormant; not launch authority
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-012: Razorpay Prepaid Payments — Deferred

## Disposition

Phase 1 uses COD only. Razorpay order creation, callback verification, webhook
processing, payment expiry, capture reconciliation, and provider refunds are
not launch dependencies and must not block the COD vertical journey.

Existing `storepayments` code, migrations, tests, and provider-safe integer
paise/idempotency protections remain in place. Do not delete or weaken them.
Do not expand the provider integration during the pilot unless a confirmed COD
defect requires a shared fix.

## Reopening Conditions

Prepaid payment may be reactivated only through an accepted current spec after:

1. the COD customer-to-delivery journey is green;
2. test and live merchant ownership/credentials are available;
3. order admission cleanly separates payment-required from COD paths;
4. signature verification, duplicate callback/webhook handling, expiry,
   reconciliation, and the required refund policy have focused tests;
5. the customer and operator surfaces use generated contracts without fake
   payment success; and
6. a payment-specific candidate-bound journey and independent high-risk review
   pass.

PhonePe remains retired by the separate V2-012 tombstone. Razorpay is the only
permitted future prepaid provider unless new authority is accepted.
