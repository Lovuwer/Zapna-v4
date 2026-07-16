spec_id: V2-012-phonepe
title: PhonePe Legacy Tombstone
status: Retired active scope
delivery_status: RETIRED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not applicable; do not implement
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

# V2-012 PhonePe: Legacy Tombstone

## Status

PhonePe is retired from active Zapna Phase 1 scope. This file is a tombstone and
legacy caution note only.

Active prepaid payment scope is Razorpay in
`specs/V2-012-razorpay-full-integration.md`. Manual/cash payment compatibility
is handled by V2-003 and V2-013.

## Purpose

Prevent old PhonePe planning text, routes, controls, schemas, metrics, provider
names, or production gates from re-entering the one-supermarket Phase 1 pilot by
accident.

## Phase 1 Scope

- Keep this file as a retired reference.
- Block new implementation work based on PhonePe naming.
- Point implementers to the Razorpay-only prepaid path and manual payment mode.

## Out Of Scope

- PhonePe Standard Checkout, PhonePe webhooks, PhonePe refunds, PhonePe
  settlement, PhonePe credentials, PhonePe manifests, PhonePe production smoke,
  and PhonePe route/client generation.
- Any multi-provider payment abstraction.
- Any provider selection work for Phase 1.

## Dependencies And Foundation

- V2-012 Razorpay is the active prepaid provider spec.
- V2-003 owns manual payment compatibility and order payment state.
- Active payment/provider config must not define new enabled
  `payments.phonepe.*` controls.
- V2-050 route/codegen must not generate active PhonePe routes from this file.

## Core Data Model

No active PhonePe tables, enums, events, metrics, or routes are introduced.

If legacy database artifacts exist from previous experiments, they must be
treated as inert historical data until a separate cleanup plan explicitly names
them. Cleanup is not part of this spec rewrite.

## API Or Route Contract

No active API route is owned by this tombstone.

Any request to an old PhonePe route in a compatibility environment must fail
closed with a stable retired-scope error such as:

```json
{
  "code": "payment_provider_retired",
  "message": "PhonePe is not active for this Zapna pilot."
}
```

## Roles And Capabilities

No user or service role receives PhonePe capabilities.

Payments, operator, support, SRE, and release owners should use this file only
to deny accidental PhonePe reintroduction.

## Retired Controls

No active PhonePe controls.

Forbidden active control prefixes:

```text
payments.phonepe.
payment.phonepe.
```

If such controls already exist in historical material, they must remain disabled
and must not be used for new Phase 1 rollout decisions.

## State Machine

No active PhonePe state machine exists.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| A developer copies an old PhonePe route into OpenAPI. | Review blocks the change; V2-050 must not generate active PhonePe clients. |
| A payment UI offers Razorpay and PhonePe. | Review blocks the UI; Phase 1 prepaid provider choice is Razorpay-only. |
| A migration adds `phonepe_payment_attempt`. | Review blocks it unless it is part of a separate legacy cleanup or archival plan. |
| A support runbook references PhonePe for the pilot. | Replace with Razorpay/manual payment instructions. |
| A future ADR reopens PhonePe. | That future ADR must create a new spec and explicitly supersede this tombstone. |

## Verification Evidence Required

- `rg -n "phonepe|PhonePe" docs/specs specs services apps packages` reviewed
  for new active implementation references before payment work ships; this
  tombstone and retired docs are classified separately from active code.
- OpenAPI/codegen output contains no active PhonePe routes.
- Active payment config contains no enabled PhonePe payment controls.
- Operator/payment UI fixtures show Razorpay or manual payment only.

## Definition Of Done

- This file remains a tombstone.
- No active PhonePe implementation, route, client, control, schema, event, metric,
  manifest, or production gate is introduced by Phase 1.
- Razorpay and manual payment remain the only Phase 1 payment paths.
