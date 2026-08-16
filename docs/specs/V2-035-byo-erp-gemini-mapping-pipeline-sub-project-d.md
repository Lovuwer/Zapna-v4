spec_id: V2-035
title: Phase 1 Deterministic And Manual Workbook Mapping
status: Active bounded-pilot contract; Gemini deferred
production_readiness: Not self-approved; requires real-workbook evidence
updated_for: single-supermarket pilot
updated_at: 2026-08-10

# V2-035: Phase 1 Deterministic And Manual Workbook Mapping

## Phase 1 Scope

Map the pilot workbook's source columns to the V2-025 staged catalog fields.
Exact normalized header rules run first. The operator then corrects unresolved
or ambiguous mappings and creates a server-issued mapping profile bound to the
accepted source shape.

No mapping result writes catalog/stock directly. Every mapping and correction
is structured, validated, tenant-scoped, auditable, and subject to V2-025
review/approval.

## Gemini Disposition

Gemini suggestions, confidence calibration, prompt/version management,
provider retries, AI evaluation corpora, autonomous mapping, and provider cost
controls are deferred. Existing provider code may remain dormant. Phase 1
cannot require a Gemini credential or call to complete the real workbook.

## Acceptance

Tests cover deterministic matches, ambiguity/no-match, manual correction,
profile creation/reuse/revocation, stale source shapes, invalid target fields,
tenant scope, and exact server-issued identifier propagation. The golden
journey must use deterministic/manual mapping only.
