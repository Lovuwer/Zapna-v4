spec_id: V2-034
title: On-Premises ERP Connector Agent
status: Deferred beyond Phase 1
production_readiness: No active routes, workers, or installers
updated_at: 2026-08-10

# V2-034: On-Premises ERP Connector Agent — Deferred

The Phase 1 supermarket uploads CSV/XLSX through V2-037. Do not build a local
agent, installer, pairing protocol, command queue, tunnel, update service,
hardware discovery, scheduled extraction, or support tooling.

If reopened, the connector is read-only and produces source snapshots; it
cannot become catalog, stock, checkout, or order authority. Reopening requires
observed pilot pain that manual workbook import cannot reasonably solve.
