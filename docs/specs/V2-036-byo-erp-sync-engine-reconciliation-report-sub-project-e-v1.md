spec_id: V2-036
title: ERP Reconciliation Reports
status: Deferred beyond Phase 1
production_readiness: No active routes, workers, or reports
updated_at: 2026-08-10

# V2-036: ERP Reconciliation Reports — Deferred

Phase 1 uses a real operator-attested workbook, V2-025 publication, and Zapna's
online catalog/stock/order authority. Do not build drift reports, scheduled
source snapshots, reconciliation workers, recommended actions, anomaly
classification, or report UI.

A future report may compare a read-only source snapshot with Zapna and suggest
operator actions. It must never mutate catalog, stock, COD orders, or
fulfilment automatically.
