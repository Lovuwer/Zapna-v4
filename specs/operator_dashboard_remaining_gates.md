# Operator Dashboard Remaining Gates

> **Current status: deferred historical gate input.**
>
> This artifact is not an active MVP gate after the 2026-06-23 lean merge. The
> MVP operator/admin surface is limited to BYO upload status, AI Mapping review,
> canonical apply status, catalog visibility, QR/preferred-store status, support
> tickets, feature flags, and rollback/status diagnostics.
>
> Live order mutations, refunds, rider/picker operations, settlement, returns,
> RTO, production support-provider sync, and broad production action gates remain
> deferred with their owning future specs. Keep this file as future V2-013 input;
> do not use it to block the lean operator surface.

spec_id: V2-013
artifact_status: canonical_gate_input
last_reviewed: 2026-06-17

This artifact replaces the absent legacy readiness-review gate path for V2-013.
It is the deterministic verifier input for production data mode and live
operator-console mutations.

## Verifier Schema

| Field | Requirement |
|---|---|
| `gate_key` | Stable enum matching a flag, dependency, or blocked decision. |
| `owner` | Accountable team or named release role. |
| `required_evidence` | Immutable CI run, approval record, runbook, dashboard link, audit query, contract-test result, or staffing schedule. |
| `status` | One of `blocked`, `pending`, `pass`, `expired`, or `rejected`. Only `pass` can satisfy production enablement. |
| `evidence_ref` | Immutable URI plus SHA-256 hash, or `none` while blocked. |
| `approved_by` | Eligible approver distinct from producer, or `none` while blocked. |
| `approved_at` | UTC timestamp, or `none` while blocked. |
| `expires_at` | UTC timestamp, or `none` while blocked; production verifier rejects expired rows. |
| `route_action_flags` | Exact route/action flags gated by this row. |
| `failure_mode` | Deterministic blocked behavior when the gate is missing, failed, or expired. |

## Required Gate Rows

| gate_key | owner | required_evidence | status | evidence_ref | approved_by | approved_at | expires_at | route_action_flags | failure_mode |
|---|---|---|---|---|---|---|---|---|---|
| `domain_command_contracts` | Domain specs | Accepted generated-client contracts and command legality matrix for order, payment, picker, rider, return/RTO, stock, substitution, support, notification, and settlement domains. | blocked | none | none | none | none | `operator_console_v2_enabled`, `operator_console_production_data_enabled`, `operator_console_production_actions_enabled` | Production data mode and live mutations remain disabled. |
| `production_route_action_flags` | Frontend Platform and SRE | V2-048 flag rows with owners, default-off policy, rollback owner, and emergency-disable semantics. | blocked | none | none | none | none | `operator_console_v2_enabled`, `operator_console_login_enabled`, `operator_console_scope_select_enabled`, `operator_console_home_enabled`, `operator_console_orders_enabled`, `operator_console_order_detail_enabled`, `operator_console_picking_enabled`, `operator_console_riders_enabled`, `operator_console_substitutions_enabled`, `operator_console_cancellations_enabled`, `operator_console_returns_enabled`, `operator_console_rto_enabled`, `operator_console_stock_corrections_enabled`, `operator_console_settlement_enabled`, `operator_console_support_handoff_enabled`, `operator_console_audit_enabled`, `operator_console_notifications_enabled`, `operator_console_notification_preferences_update_enabled`, `operator_console_support_case_mode_enabled`, `operator_console_platform_investigation_mode_enabled`, `operator_console_production_data_enabled`, `operator_console_production_actions_enabled`, `operator_console_support_provider_sync_enabled` | Route/action flags cannot be enabled in production. |
| `operator_permissions_and_scope_tests` | Security | Permission, object-predicate, support-case, platform-investigation, and outlet-scope test evidence. | blocked | none | none | none | none | `operator_console_v2_enabled`, `operator_console_support_case_mode_enabled`, `operator_console_platform_investigation_mode_enabled` | Production routes fail closed for non-mock data. |
| `production_support_staffing` | Store Operations and Support | Support staffing schedule, operating hours, escalation path, and case ownership approval. | blocked | none | none | none | none | `operator_console_support_handoff_enabled`, `operator_console_support_case_mode_enabled`, `operator_console_support_provider_sync_enabled` | Support handoff and production support views remain disabled. |
| `refund_stock_authority` | Store Operations and Finance | Refund authority, stock-correction authority, thresholds, and escalation approval. | blocked | none | none | none | none | `operator_console_production_actions_enabled`, `operator_console_stock_corrections_enabled` | Refund and stock-correction actions remain disabled. |
| `step_up_two_person_thresholds` | Security | V2-026 protected-action rows and two-person approval thresholds for high-risk console actions. | blocked | none | none | none | none | `operator_console_production_actions_enabled`, `operator_console_stock_corrections_enabled`, `operator_console_notification_preferences_update_enabled`, `operator_console_support_handoff_enabled` | High-risk actions return step-up/approval-required denial. |
| `freshdesk_fallback_runbook` | Support Platform | Freshdesk decision, fallback runbook, replay/idempotency behavior, and case source-object mapping evidence. | blocked | none | none | none | none | `operator_console_support_handoff_enabled`, `operator_console_support_provider_sync_enabled` | External support sync remains disabled. |
| `audit_case_scope` | Security and Privacy | V2-052 audit rows, safe payload review, case/investigation scoped access tests, and audit-query evidence. | blocked | none | none | none | none | `operator_console_support_case_mode_enabled`, `operator_console_platform_investigation_mode_enabled` | Case-scoped support/admin access remains disabled. |
| `observability_dashboards_runbooks` | SRE | Dashboard definitions, alert thresholds, paging policy, and runbook links for route load, denied action, R-016 update, production gate, and rollback signals. | blocked | none | none | none | none | `operator_console_v2_enabled` | Production enablement verifier returns blocked. |
| `production_smoke_mock_isolation` | Frontend Platform and QA | Smoke proof that production data mode cannot hit mock fixtures, sandbox adapters, fake command handlers, or fixture-only enums. | blocked | none | none | none | none | `operator_console_production_data_enabled` | Production data mode remains disabled. |
| `rollback_route_action_flags` | SRE | Drill proving every route/action flag can be disabled without hiding audit trails, support tickets, settlement blockers, R-016 preference history, or recovery queues. | blocked | none | none | none | none | `operator_console_v2_enabled`, `operator_console_login_enabled`, `operator_console_scope_select_enabled`, `operator_console_home_enabled`, `operator_console_orders_enabled`, `operator_console_order_detail_enabled`, `operator_console_picking_enabled`, `operator_console_riders_enabled`, `operator_console_substitutions_enabled`, `operator_console_cancellations_enabled`, `operator_console_returns_enabled`, `operator_console_rto_enabled`, `operator_console_stock_corrections_enabled`, `operator_console_settlement_enabled`, `operator_console_support_handoff_enabled`, `operator_console_audit_enabled`, `operator_console_notifications_enabled`, `operator_console_notification_preferences_update_enabled`, `operator_console_support_case_mode_enabled`, `operator_console_platform_investigation_mode_enabled`, `operator_console_production_data_enabled`, `operator_console_production_actions_enabled`, `operator_console_support_provider_sync_enabled` | Production route/action flags remain disabled. |

## Deterministic Invariants

- The verifier reads only this file, registered route/action flags, and immutable CI/audit evidence references.
- Every required `gate_key` above must appear exactly once.
- Production enablement requires every row to have `status = pass`, resolvable evidence, a non-expired `expires_at`, and an eligible approver.
- Missing files, duplicate gate keys, unknown gate keys, `blocked`, `pending`, `expired`, `rejected`, `waived`, unresolvable evidence, or expired evidence all return `blocked`.
- V2-013 production route/action flags remain disabled until this artifact passes and all V2-013 blocked decisions are resolved.
