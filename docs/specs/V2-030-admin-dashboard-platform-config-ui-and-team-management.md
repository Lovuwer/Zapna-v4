spec_id: V2-030
title: Platform Admin Retired For Phase 1
status: Merged into V2-013 where useful
delivery_status: RETIRED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not applicable as a standalone Phase 1 surface
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-030: Platform Admin Retired For Phase 1

## Status

V2-030 is retired as a standalone Phase 1 product. The one-supermarket pilot
does not build `apps/admin-dashboard`, global platform config UI, platform team
management, revenue dashboards, or broad admin governance.

Useful store-admin ideas are folded into V2-013 only when they directly support
the pilot operator control room.

## Purpose

Stop Phase 1 from spending effort on a platform-admin surface before the pilot
has proven stock upload, publish, order, picker, rider, and operator workflows.

## Phase 1 Scope

- Treat V2-030 as a merge/retire spec.
- Carry forward only these useful ideas into V2-013:
  - capability-based access instead of role-string authorization;
  - expected-version and idempotency on staff actions;
  - audit rows for high-impact changes;
  - small pilot staff/team membership inside the operator control room;
  - read-only config display for serviceability/payment/order status where
    useful to operators.

## Out Of Scope

- `apps/admin-dashboard`.
- `/v1/admin/*` route family for Phase 1.
- Platform member management, global capability grants, two-person approval
  platform, platform config registry, revenue dashboard/export, tenant directory,
  store-owner PII reveal, audit search product, generic admin template, finance
  close, settlement, refund operations, or support platform.

## Dependencies And Foundation

- V2-013 is the active operator/admin surface for the pilot.
- V2-026 remains the foundation for auth and capabilities.
- Domain-owned status/pause controls stay with V2-013 and the relevant
  serviceability/payment/order specs.
- V2-052-style audit ideas may be consumed by V2-013/V2-004 if foundation
  already provides them.

## Core Data Model

No standalone V2-030 data model is created for Phase 1.

V2-013 may own small pilot records such as `staff_assignment` and
`operator_action_request`. It must not create platform-member, platform-config,
global approval, revenue export, or tenant-owner PII tables under V2-030.

## API Or Route Contract

No active V2-030 route contract exists for Phase 1.

Forbidden active platform-admin route families:

```text
/v1/admin/*
/admin/*
```

This ban applies to standalone platform-admin behavior from V2-030. It does not
block store/outlet-scoped operator routes owned by V2-013, even if an existing
frontend path uses admin-like naming during migration.

Exception: health, development, or historical documentation routes that already
exist outside this Phase 1 scope are not authorized by this file and must not be
expanded for the pilot.

## Roles And Capabilities

No Phase 1 platform-admin roles are introduced.

Pilot capabilities live in V2-013 and V2-026, scoped to the store/outlet.

## V2-030 Controls

No active V2-030 flags.

If historical flags such as `admin_dashboard.enabled` exist, they remain off and
must not block or govern Phase 1 operator work.

## State Machine

No standalone V2-030 state machine exists.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| A developer starts `apps/admin-dashboard` for Phase 1. | Block and redirect to V2-013 operator control room scope. |
| Store owner needs to manage picker/rider staff. | Use the pilot staff membership section in V2-013, scoped to the store/outlet. |
| Operator needs to see whether ordering is paused. | Show read-only order/payment/serviceability status inside V2-013; do not build platform admin. |
| Finance asks for settlement dashboard. | Defer; Phase 1 does not include settlement or revenue admin. |
| Support asks for broad tenant search. | Defer; Phase 1 allows only store/outlet-scoped operator visibility. |

## Verification Evidence Required

- Search confirms no new Phase 1 implementation depends on active V2-030
  platform-admin routes.
- V2-013 contains the pilot staff/config/action ideas that are actually needed.
- OpenAPI/codegen for Phase 1 does not require `/v1/admin/*` routes from V2-030.
- No V2-030 flag or platform-admin control is required to enable the pilot.

## Definition Of Done

- V2-030 is clearly retired for Phase 1.
- No standalone admin dashboard, platform config UI, revenue dashboard, platform
  team management, or broad support/admin surface is built.
- The only retained concepts are implemented through V2-013 where they support
  stock publish, order board, staff assignment, and safe operator actions.
