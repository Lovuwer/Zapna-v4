spec_id: V2-057
title: Physical Inventory Reconciliation
status: Deferred after Phase 1 pilot
production_readiness: No active Phase 1 routes or workflows
updated_at: 2026-08-10

# V2-057: Physical Inventory Reconciliation — Deferred

Phase 1 stock comes from an operator-attested current workbook, atomic V2-025
publication, V2-068 commitments, and V2-003 exact-once transitions. A picker
marking a line unavailable closes that commitment without restocking the
missing units and sets listing availability to zero until the next accepted
import, preventing repeat sale of known-missing stock.

Spot counts, shrinkage reasons, reconciliation ledgers, scanners, scheduled
counts, variance attribution, automatic adjustment, and accounting integration
are deferred. Do not create routes, tables, workers, or UI for them during the
pilot. Existing dormant work may remain.
