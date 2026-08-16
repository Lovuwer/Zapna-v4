spec_id: V2-033
title: Phase 1 CSV/XLSX Parse And Immutable Staging
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires real-workbook evidence
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-033: Phase 1 CSV/XLSX Parse And Immutable Staging

## Scope

Parse the pilot supermarket's accepted CSV/XLSX workbook into immutable,
typed, tenant-scoped staged rows while preserving sanitized source coordinates
and values needed for operator review. No external POS/ERP connection or
writeback is authorized.

Existing protections against macros, formulas, hidden content, external links,
unsafe archives, excessive sheets/rows/cells, ambiguous numeric values, and
resource exhaustion remain. They are not to be expanded into a general document
platform during Phase 1.

The parser reports row-level errors without silently guessing units, prices,
stock, or product identity. Price becomes integer paise only through explicit
validated conversion. The original object remains private V2-029 evidence.

## Deferred

Arbitrary spreadsheet dialects, OCR, PDF, email ingestion, connector plugins,
live Tally/POS reads, streaming parsing, distributed parse workers, and
automatic repair are deferred.

## Acceptance

Focused tests cover the real pilot workbook, CSV/XLSX parity, safety rejection,
locale/numeric ambiguity, limits, immutable rerun behavior, tenant scope, and
sanitized errors. The golden journey records the server-issued parse/stage IDs.
