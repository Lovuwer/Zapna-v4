# V2-032 Rollback Drill

Verdict: passed for local readiness evidence; production enablement remains gated by the independent verdict.

## Disable Controls

- Disable `source_truth.guardrail_checks.enabled` to stop new source-truth guardrail assertions from allowing unsafe upload, parse, map, approve, apply, import, publish, or order actions.
- Disable `source_truth.import_emergency_pause` only through the same rollout-control path used to enable it; emergency pause blocks unsafe new import, publish, and order actions while preserving safe reads.
- Disable `source_truth.diagnostics.enabled` to close support diagnostics without deleting existing `source_truth_guardrail_event` history.

## Preserved Reads And Evidence

- Existing V2-024 published catalog and stock reads remain available for customer checkout and order reads.
- Existing order reads, audit records, source-truth guardrail events, support case records, and repair paths remain readable.
- Existing guardrail event evidence references remain immutable application evidence for support and repair investigation.
- The rollback does not authorize checkout/order creation from upload files, staged rows, AI suggestions, POS files, search projections, caches, or support diagnostics.

## Re-Enable Gate

- Re-enable requires the same approval gate, verification commands, reviewer packet, and independent production-readiness verdict as rollout.
- This rollback artifact contains only control names and gate outcomes; it excludes sensitive operational content.
