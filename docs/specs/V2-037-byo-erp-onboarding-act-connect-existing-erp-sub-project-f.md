spec_id: V2-037
title: Phase 1 Existing Inventory Source Onboarding
status: Active coordination contract
production_readiness: Proven only by V2-017 golden journey
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-037: Phase 1 Existing Inventory Source Onboarding

This spec coordinates the pilot's one real inventory-source path:

```text
choose CSV/XLSX
→ V2-029 upload/scan
→ V2-033 parse/stage
→ V2-035 deterministic/manual mapping
→ V2-025 validate/review/approve/apply
→ V2-024 published image-ready catalog
→ V2-069 customer read
```

It creates no second runtime owner. Server-issued upload, parse, mapping,
profile, import, approval, publication, and listing IDs are carried forward
exactly. The first broken boundary is repaired and the same candidate journey
resumes; component-complete claims are insufficient.

Live ERP/POS connection, local agents, writeback, continuous sync,
reconciliation, Gemini-required mapping, and multi-source precedence are
deferred. The source workbook is evidence; V2-024 is online commerce authority.
