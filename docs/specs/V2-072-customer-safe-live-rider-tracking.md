spec_id: V2-072
title: Customer Live Rider Tracking
status: Deferred after Phase 1 pilot
production_readiness: No active Phase 1 routes or workflows
updated_at: 2026-08-10

# V2-072: Customer Live Rider Tracking — Deferred

Phase 1 customers poll the canonical order status from V2-003. No rider
coordinates, map marker, route line, live ETA, background sampling, websocket,
retention worker, or push channel is required.

The customer app may show the donor-designed status stepper using real server
states, but must not simulate rider movement. A future accepted spec must cover
consent, access control, coarse disclosure, retention, battery impact, failure
behavior, and production evidence before live tracking is enabled.
