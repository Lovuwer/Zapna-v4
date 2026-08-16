spec_id: V2-039
title: Phase 1 Commercial Configuration
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires checkout evidence
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-039: Phase 1 Commercial Configuration

Phase 1 stores exactly three versioned integer-paise values for the pilot
outlet: minimum order subtotal, delivery fee, and free-delivery subtotal.
V2-068 snapshots the applicable version and computes the authoritative checkout
bill. The customer app never recomputes money.

The owner may read and activate a new version through the operator dashboard.
Activation is authenticated, tenant-scoped, audited, and idempotent. Existing
orders retain frozen values.

Coupons, promotion rules, coupon codes, tips, loyalty, memberships, campaign
targeting, pickup fees, surge/dynamic pricing, tax engines, and stackability
logic are deferred. Do not expose the donor's coupon/tip UI during the pilot.
