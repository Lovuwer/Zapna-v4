spec_id: V2-072
title: Live Rider Tracking Deferred
status: deferred_not_launch_scope
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-072: Live Rider Tracking Deferred

Phase 1 exposes backend-owned delivery statuses only. Customer detail refreshes
or polls while visible; it does not show a rider point, path, ETA, or live map.

No rider-location sampling, background permission, ingestion endpoint,
retention job, websocket/channel, customer tracking projection, or FCM
dependency should be implemented from this spec.

V2-028 remains delivery-task authority and external Google Maps navigation is a
rider-device handoff only.

## Reopening Condition

A future accepted spec must demonstrate customer value, rider consent, Android
battery/privacy behavior, precise retention, abuse controls, operational
ownership, and independent privacy/security review before any live tracking
work begins.

## Definition Of Done

- Launch apps hide live tracking.
- Current specs and generated clients contain no active tracking route.
- Status polling is sufficient for the pilot.
