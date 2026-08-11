spec_id: V2-059
title: Customer-Approved Substitutions
status: Deferred after Phase 1 pilot
production_readiness: No active Phase 1 routes or workflows
updated_at: 2026-08-10

# V2-059: Customer-Approved Substitutions — Deferred

Phase 1 picker decisions are only `picked` or `unavailable`. An unavailable
line is removed from COD due and its commitment is closed without returning the
missing units to sellable stock under V2-003. The picker cannot choose a
replacement and the customer is not asked for substitution preferences or
approval.

Candidate ranking, price-difference rules, preference storage, approval
timeouts, replacement stock commitments, substitution chat, and related UI are
deferred. Do not add placeholder controls or routes. A future accepted spec
must preserve integer-paise money, stock atomicity, and immutable order facts.
