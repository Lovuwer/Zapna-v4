spec_id: V2-025
title: Phase 1 Catalog Review And Atomic Publish
status: Active bounded-pilot contract
production_readiness: Not self-approved; requires import-to-customer journey
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-025: Phase 1 Catalog Review And Atomic Publish

## Authority

V2-025 is the only gate from parsed/mapped rows into V2-024. It validates,
previews, records operator decisions, requires protected approval, and applies
the accepted run atomically.

## Required Flow

```text
staged rows
→ deterministic/manual mapping
→ validate
→ preview
→ operator accept/reject/correct
→ protected approve
→ atomic apply
→ published confirmation
```

- Each row retains sanitized source evidence and stable run/row IDs.
- Validation covers required product identity, fixed-pack quantity/unit,
  integer-paise price, non-negative integer stock, duplicate collisions, and
  image readiness.
- Operator corrections are explicit and audited; no AI suggestion is authority.
- Before approval, the operator attests that workbook stock is current for the
  pilot outlet. Phase 1 does not build a precision/timezone stock-observation
  engine.
- Apply writes all accepted catalog/stock/image relationships and one ledger,
  or none. Retry with the same idempotency identity returns the same result;
  payload mismatch fails.
- Rows without a safe approved primary image may be imported but remain hidden
  until one is attached.

## Deferred

Cross-store/global deduplication, probabilistic entity resolution, autonomous
moderation, Gemini-required mapping, supplier trust scoring, bulk rollback
products, reconciliation engines, and automatic image generation are deferred.
Existing tested safeguards may remain.

## Acceptance

Tests cover invalid/duplicate rows, correction, approval authorization,
concurrent/repeated apply, stock attestation, image gating, atomic rollback, and
tenant scope. The golden journey terminates only when the exact uploaded product
is visible through the customer catalog API.
