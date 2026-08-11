spec_id: V2-026
title: Phase 1 Identity, Session, And Capability Foundation
status: Active existing foundation; expansion frozen
production_readiness: Required by every authenticated Phase 1 surface
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-026: Phase 1 Identity, Session, And Capability Foundation

## Authority

V2-026 owns authentication policy, Kratos identity/session resolution, Zapna
actor binding, tenant membership, exact capability snapshots, trusted-device
proof, step-up policy, session rotation/revocation, and the authenticated route
context consumed by customer, owner, operator, picker, and rider surfaces.
V2-011 owns only MSG91 transport. V2-074 owns initial invited-owner eligibility
and atomic bootstrap.

## Phase 1 Actors

- `customer` — normalized +91 phone identity and customer-owned data.
- `tenant_member` — one pilot tenant membership with an individual owner,
  operator, picker, or rider role marker and exact active leaf capabilities.
- `service` — narrowly named internal/deployment identities where an accepted
  current contract requires them.

There is no shared staff identity, guest commerce identity, public supermarket
registration, client-selected tenant, or role-name implication. A marker such
as `operator.owner` does not authorize a route by itself. Authorization checks
the same persisted, tenant-scoped leaf-capability snapshot used by adapters.

## OTP And Session Rules

- OTP start/verify is enumeration-safe, purpose-bound, normalized-phone-bound,
  short-lived, attempt/rate/cooldown limited, and replay resistant.
- Successful verification rotates or creates the intended session; logout,
  disablement, and account deletion revoke applicable sessions.
- Kratos session evidence is resolved server-side and bound to the Zapna actor
  and active tenant membership. Clients cannot supply actor/tenant authority.
- High-risk catalog approval/apply and configuration activation retain the
  already-implemented step-up requirement.
- Existing operator-web device proof remains fail-closed. Enrollment, when
  needed, is a narrow server-owned authenticated operation that returns a
  secret once, stores only its digest, and cannot be replaced by trusting a
  missing/client-invented proof.

## Provisioning

V2-074 initial owner bootstrap persists the `operator.owner` marker and the
exact owner leaf grants from the existing import-control-room and upload
capability matrices. Private pilot provisioning may add operator, picker, and
rider members with only their exact required leaves. Disablement takes effect
on the next authoritative context read and revokes active sessions as required.

## Safety

- OTPs, phones, invitation material, sessions, device secrets, and provider
  payloads are absent from routine logs and checked-in evidence.
- Authentication and capability stores remain tenant/RLS scoped; cross-actor
  and cross-tenant probes fail.
- Retryable durable auth writes are idempotent and detect payload mismatch.
- Production Kratos/admin/provider secrets require TLS and restricted
  deployment configuration.

## Deferred

SSO/social login, passkeys, delegated enterprise identity, dynamic RBAC
builders, multi-tenant switching, customer guest mode, generalized device
fleet management, behavioral risk scoring, and an identity administration
product are deferred. Existing foundation code is retained but not expanded for
these uses.

## Acceptance

Focused tests prove OTP expiry/replay/rate limits, session rotation/revocation,
exact leaf authorization, step-up, device enrollment/proof, actor/tenant
derivation, disablement, idempotency, and PII scrubbing. The sole golden journey
uses these controls for owner, customer, picker, and rider stages.
