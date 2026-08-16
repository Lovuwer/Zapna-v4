spec_id: V2-032
title: Phase 1 Source-Truth Guardrail
status: Active reference contract; no standalone runtime
production_readiness: Enforced by import and commerce owners
updated_at: 2026-08-10

# V2-032: Phase 1 Source-Truth Guardrail

For the pilot:

```text
real CSV/XLSX source
→ immutable staged evidence
→ mapping/operator approval
→ V2-025 atomic publish
→ V2-024 catalog and stock authority
→ V2-068 commerce
```

The workbook is input evidence, not live commerce authority. Staged rows,
mapping suggestions, POS values, search indexes, and client caches cannot write
checkout truth directly. Only accepted publication and legal stock/order
transitions may change online authority.

This is a guardrail, not a generic ERP platform. No new route, table, agent,
connector SDK, event bus, or abstraction is required solely for V2-032.
Live POS/ERP sync and writeback remain deferred under their own specs.
