spec_id: V2-072
title: Customer-Safe Live Rider Tracking
status: Phase 1 bounded contract
updated_for: multi-supermarket Phase 1 fulfilment contract
updated_at: 2026-08-03

# V2-072: Customer-Safe Live Rider Tracking

Phase 1 exposes a privacy-safe tracking projection while an assigned delivery
is active. It shows freshness and a coarse last-known point/route progress only;
it never becomes a delivery-state or ETA authority.

The rider app samples only while actively working, with explicit consent,
battery limits, coarse quantization where possible, encrypted transport, short
retention, and terminal deletion. No FCM/push dependency is required.

V2-028 remains delivery-task authority. V2-075 may use the projection for
private logistics advice, but customer and operator APIs read only redacted
facts. Apps never call FleetOps or provider tracking APIs.

## Contract

- `POST /v1/rider/delivery-tasks/{task_id}/tracking` accepts bounded samples
  with task version, consent, accuracy bucket, capture time, and idempotency.
- Core rejects samples from unassigned riders, terminal tasks, stale device
  pairing, invalid coordinates, or excessive frequency.
- Customer reads receive only task-scoped freshness, coarse area, and progress;
  receiver phone, raw coordinates, route geometry, and rider identity are not
  disclosed.
- Duplicate/out-of-order samples are harmless. FleetOps outage leaves the last
  accepted Core fact and marks tracking stale; deterministic Core fallback keeps
  assignment/order work available.

## Definition Of Done

- Active rider tasks expose privacy-safe freshness/progress with bounded
  sampling and terminal cleanup.
- RLS, consent, battery, retention, redaction, idempotency, replay, and provider
  outage tests pass; tracking never mutates delivery state.
