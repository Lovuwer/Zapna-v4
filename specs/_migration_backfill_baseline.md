# Migration And Backfill Baseline

Generated on 2026-06-13.

Support boundary: This baseline states required gates for schema and data changes. It does not mark any numbered implementation spec production-ready, authorize engineering start, or replace each owning spec's source-of-truth, roles/permissions, APIs/events, analytics, security/privacy, testing, rollout, rollback, monitoring, and support requirements. It is not evidence that any listed spec already has a manifest, dry-run, idempotent resume plan, rollback or safe-disable path, or smoke evidence.

Every schema or data change needs an owning spec, migration manifest, data classification, idempotent resume behavior, rollback or safe-disable path, and production smoke evidence.

| Spec | Integrator Class | Detected Scope | Baseline Gate |
| --- | --- | --- | --- |
| V2-001 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-002 | reserved_no_implementation_until_future_spec | future native connector migration/backfill/schema language only | Future-reference evidence only; no current migration/backfill work until a future accepted spec/ADR reopens V2-002 |
| V2-003 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-004 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-005 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-006 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-007 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-008 | reserved_no_implementation_until_future_spec | future POSNext migration/backfill/schema language only | Future-reference evidence only; no current migration/backfill work until a future accepted spec/ADR reopens V2-008 |
| V2-009 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-010 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-011 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-012 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-013 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-014 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-015 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-016 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-017 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-018 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-019 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-020 | deleted_or_merged_tombstone | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-021 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-022 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-023 | conditionally_ready_but_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-024 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-025 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-026 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-027 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-028 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-029 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-030 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-031 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-032 | phase1_default_off_implementation | migration/backfill/schema language present | Requires Phase 1 gated/default-off manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-033 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-034 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-035 | phase1_default_off_implementation | migration/backfill/schema language present | Requires Phase 1 gated/default-off manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-036 | phase1_default_off_implementation | migration/backfill/schema language present | Requires Phase 1 gated/default-off manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-037 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-038 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-039 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-040 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-041 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-042 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-043 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-044 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-045 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-046 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-047 | ready_but_deferred_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-048 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-049 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-050 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-051 | ready_for_immediate_implementation | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-052 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-053 | conditionally_ready_but_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-054 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-055 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-056 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-057 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-058 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-059 | ready_for_review_not_integrator_approved | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-060 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-061 | dependency_or_open_question_gated | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-062 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
| V2-063 | deferred_or_future_scope | migration/backfill/schema language present | Requires manifest, dry-run, idempotent resume, rollback/safe-disable, smoke evidence |
