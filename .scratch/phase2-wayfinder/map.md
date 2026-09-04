## Destination

Reach a Phase 2 state where `V5-003`, the Golden Run corpus and implementation Tickets 01–10 contain enough settled product/domain decisions that an implementation agent can work the frontier without inventing commerce, fulfilment, stock, COD or scheduling policy.

## Notes

- Governing sources: `CONTEXT.md`, ADRs 0001–0006, `docs/specs/V5-003-pilot-commerce-and-fulfilment.md`, `v5/docs/PHASE2_PILOT_COMMERCE_ACCEPTANCE.md`, and `v5/docs/PHASE2_GOLDEN_RUN_CORPUS.md`.
- Use Matt's `grilling` + `domain-modeling` for human product decisions; use `research` for factual/codebase questions; use `codebase-design` only when a module/interface seam itself is the question.
- Location/serviceability is already settled: remote Google place/map-assisted setup, Owner-confirmed Outlet pin, separate Outlet address, simple geographic Delivery radius, optional current-location shortcut only, no raw coordinate UX, future-admission-only changes, protected Outlet-pin mutation.
- COD remains the Phase 2 payment gate. Online payment is not part of this map.
- The existing 10 implementation tickets remain tracer bullets; Wayfinder tickets are decisions/investigations, not duplicate implementation work.

## Decisions so far

<!-- Closed Wayfinder tickets are appended here as one-line context pointers. -->

## Not yet specified

- Additional decision fog discovered while resolving the current frontier may be added here until it becomes precise enough for a ticket.

## Out of scope

- Live online payment/refunds/provider reconciliation.
- Public self-service supermarket signup.
- Polygon delivery zones, route-distance serviceability and sophisticated route optimization.
- Customer delivery OTP/proof-of-delivery fraud system.
- Live rider GPS tracking, scanner/scale hardware, offline mutation queues and 3PL marketplace behavior.
- Architecture refactors that are not required by a concrete Phase 2 decision or implementation seam.
