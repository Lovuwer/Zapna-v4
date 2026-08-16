spec_id: V2-067
title: Phase 1 Customer Identity, Profile, And Addresses
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires focused integration evidence
updated_for: single-supermarket delivery pilot
updated_at: 2026-08-10

# V2-067: Phase 1 Customer Identity, Profile, And Addresses

## Phase 1 Scope

- +91 customer identity authenticated by MSG91 OTP before storefront access.
- Enumeration-safe responses, bounded attempts/cooldowns, short OTP expiry,
  and session rotation/revocation.
- A minimal profile containing name and normalized phone; no guest identity.
- Google-assisted delivery addresses containing approved structured text,
  confirmed coordinates, and an immutable address version.
- One selected address for the active cart and order.
- Customer read/update/delete of their profile and addresses, plus account
  deletion with the minimum legally retained order records.
- Server-derived association with the one pilot store after V2-014
  serviceability resolution.

The order snapshots the selected address and customer receiver facts at
admission. Phase 1 uses the customer's profile as the receiver; an alternate
receiver workflow is deferred.

## Authority Rules

- OTP policy and transport are owned by V2-026/V2-011.
- V2-014 owns serviceability; an address record does not imply serviceability.
- V2-068 snapshots the selected address version into the order transaction.
- The customer app uses generated clients. AsyncStorage fixtures or local
  address stores are not production authority.
- Phone, address text, coordinates, and provider payloads are PII and are
  excluded from normal logs, analytics, and checked-in evidence.

## Deferred

Multiple simultaneous store contexts, household profiles, address sharing,
alternate receivers, delivery instructions requiring media, cross-device
address merge, customer segmentation, and rider access to a general customer
profile are deferred.

The rider receives only the minimum order-bound receiver/address facts after
claim/pickup as defined by V2-028. No customer directory is exposed.

## Acceptance

Focused tests prove OTP/session behavior, address ownership, cross-customer and
cross-tenant denial, selected-address versioning, deletion, and PII scrubbing.
The cross-app journey proves that the customer-confirmed address is the same
address used for serviceability, order admission, and the rider task.
