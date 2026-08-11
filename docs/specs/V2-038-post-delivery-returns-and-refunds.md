spec_id: V2-038
title: Returns And Refunds
status: Deferred after Phase 1 COD pilot
production_readiness: No active Phase 1 routes or workflows
updated_at: 2026-08-10

# V2-038: Returns And Refunds — Deferred

Phase 1 has no prepaid capture, provider refund, post-delivery return, store
credit, exchange, or credit-note workflow.

Picker unavailability is handled before delivery by V2-003: the frozen line
total is removed from COD due, its commitment is closed exactly once without
restocking the missing units, and an all-unavailable order is cancelled.
Customer cancellation before picking releases reserved units normally and has
no refund because no money has been collected.

Failed or disputed deliveries are handled manually for the single pilot and
must not silently mutate stock or money. A future accepted spec must define
eligibility, immutable refund obligations, provider execution, accounting,
returns disposition, customer/operator UX, and end-to-end evidence before this
scope is activated. Existing dormant implementation may remain.
