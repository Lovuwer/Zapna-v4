spec_id: V2-074
title: Phase 1 Invite-Only Pilot Supermarket Bootstrap
status: Active bounded-pilot contract; implementation partial
production_readiness: Not self-approved; requires the Phase 1 cross-app journey
updated_for: single-supermarket COD pilot
updated_at: 2026-08-10

# V2-074: Phase 1 Invite-Only Pilot Supermarket Bootstrap

## Purpose And Authority

Phase 1 admits exactly one approved pilot supermarket with one store and one
outlet. There is no public supermarket signup. Deployment authority creates an
expiring, single-use invitation bound to the approved pilot record and owner
phone digest. The invited owner proves that phone through MSG91 OTP and receives
the initial tenant/store/outlet/owner authority atomically.

This bounded contract overrides older multi-supermarket language in current
specs. Existing tenant isolation remains mandatory and preserves a future path,
but Phase 1 does not have to prove or operate a second supermarket.

## Lifecycle

```text
invited → setup → active ⇄ paused
```

Closed/rejected/resubmission workflows, platform approval queues, and public
discovery are deferred. Deployment authority may activate or pause the pilot
through a private audited command after the V2-017 readiness gate.

## Required Bootstrap

1. A deployment-only command creates one pending invitation and writes the raw
   secret exactly once to a restricted durable handoff.
2. The owner starts signup using the invitation and normalized phone.
3. MSG91 OTP is issued and verified using V2-026/V2-011 controls.
4. Completion consumes the invitation once and creates or binds the Kratos
   identity, tenant, store, outlet, owner membership, and exact pilot
   capabilities.
5. Commit ambiguity is recoverable and idempotent; it must not orphan an active
   identity or destroy the only invitation secret.
6. Session refresh returns the new tenant membership and allows the owner to
   open the sole operator workspace.

The database is authoritative for invitation state and one-way consumption.
Caller-supplied timestamps or identifiers cannot expand authority.

The initial owner receives the `operator.owner` marker plus the exact active
leaf grants produced by the existing
`authz.ImportControlRoomCapabilityProvisioningMatrix` and
`authz.UploadCapabilityProvisioningMatrix` owner rows. The marker alone implies
nothing; route authorization and the UI use the same persisted leaf snapshot.

## Minimum Setup

Before activation, the pilot records:

- display/store identity and operational contact;
- one outlet center and delivery radius;
- integer-paise minimum subtotal and delivery fees;
- a small set of delivery windows;
- individual owner/operator/picker/rider identities as needed;
- a published image-ready catalog from a real workbook.

Private pilot commands may provision non-owner staff. A staff-management UI is
not required for Phase 1.

## Security Invariants

- Invitation secrets and OTPs are hashed at rest and absent from logs/receipts.
- The invitation is bound to the approved pilot and normalized phone, expires,
  and cannot be replayed or relabelled.
- Runtime cannot update invitation authority or create another initial-owner
  slot.
- Tenant/store/outlet scope is derived from the authenticated membership.
- Existing operator-session device proof remains fail-closed. When the
  bootstrap has no proof, use one narrow server-owned enrollment path rather
  than allowing a missing proof or client-invented binding.
- Owner capability provisioning uses exact active leaf capabilities; no client
  role implication or hidden-button authorization.
- Kratos admin credentials require TLS except for an explicitly local trusted
  test endpoint.

## Deferred But Retained

Public signup, multiple supermarkets/outlets, admin approval HTTP APIs,
platform-admin UI, self-service staff CRUD, invitation resend/reassignment,
legal-document workflows, overlap arbitration, shared taxonomy coordination,
cross-store carts, and automated onboarding analytics are deferred. Existing
dormant implementation may remain but is not a pilot launch dependency.

## Acceptance

Invite creation, OTP, atomic owner bootstrap, session/device context, operator
workspace access, replay/expiry denial, rollback/commit-ambiguity recovery, and
cross-tenant denial are the opening stages and focused evidence of the sole
candidate-bound `CROSS_APP_JOURNEY_VERIFIED` receipt. A supporting bootstrap
receipt may be retained, but it is not a second completion gate. The same
candidate then imports inventory and completes a real COD delivery. The receipt
does not authorize release by itself.
