# Observability Baseline

Generated on 2026-06-13.

This is a support baseline and registry, not an implementation contract. It does not mark any numbered spec production-ready; each owning spec must still define producers, consumers, schemas, error behavior, ownership, privacy constraints, dashboard/runbook evidence, and health/error visibility before production enablement.

## Buildable Support/SRE Defaults

These defaults are intentionally role-based so engineering can build dashboards, alert rules, runbook hooks, and escalation wiring before real staffed rosters exist. Role placeholders are implementation inputs, not production launch evidence.

Default owner roles:

| Role | Default responsibility | Buildable placeholder |
| --- | --- | --- |
| Release Owner | Gate status, launch-window state, final signer follow-up | `role:release_owner` |
| SRE Lead | Dashboard ownership, alert routing, rollback validation, incident tooling | `role:sre_lead` |
| Support Lead | Support queue health, customer/operator communication status, escalation evidence | `role:support_lead` |
| Security Lead | Secret exposure, auth failure, tenant-isolation, unsafe evidence alerts | `role:security_lead` |
| DPO/privacy owner | Privacy stop authority, PII evidence scrub, retention concerns | `role:privacy_owner` |
| Finance/legal owner | Payment/tax/legal stop authority and approval evidence | `role:finance_legal_owner` |
| Gate owner | Spec-specific health, smoke, and evidence triage | `role:gate_owner:<spec_id>` |

Default severity classes:

| Severity | Trigger class | Default response target | Buildability note |
| --- | --- | --- | --- |
| P0 | Production traffic unsafe, rollback incomplete, live payment/order integrity at risk, confirmed security/privacy exposure | Page SRE Lead, Release Owner, Support Lead, Security Lead, and relevant stop authority immediately | Alert routes may target role aliases until named humans exist |
| P1 | Launch-blocking gate failure, failed production smoke, expired waiver on active window, support queue breach during launch hours | Page owning role and Release Owner within 15 minutes | Blocks GO or rollout expansion |
| P2 | Staging smoke failure, dashboard stale data, waiver expiring within 48 hours, non-production evidence scrub warning | Notify owner role same business day | Does not unblock production without fresh evidence |
| P3 | Documentation drift, non-blocking dashboard gap, future-scope observability improvement | Ticket owner role | Not launch evidence |

Minimum dashboard tiles every production-enabled spec must expose or explicitly inherit through V2-023:

- Service health by environment, spec ID, tenant/outlet where applicable, and owner role.
- Error rate, latency, queue/backlog, failed worker/job count, and provider dependency health where applicable.
- Last smoke result, artifact path, artifact hash, command, commit SHA, environment, and actor role.
- Active alerts by severity, owner role, acknowledgement state, and incident ID.
- Rollback/kill-switch state and last validation timestamp.
- Support-impact status: customer-visible error count, operator-visible error count, support backlog/SLA state, and active communication banner state.

Minimum alert definitions every production-enabled spec must make buildable:

- P0 alert for production smoke failure, rollback validation older than 15 minutes after abort, confirmed secret/PII exposure, tenant isolation failure, or live payment/order integrity risk.
- P1 alert for launch-blocking threshold failure, expired waiver, dashboard data stale for more than 15 minutes during launch window, support SLA breach, or provider dependency outage that blocks pilot scope.
- P2 alert for waiver expiring within 48 hours, staging smoke failure, missing non-production artifact hash, or dashboard data stale outside launch window.

Production launch remains blocked until role aliases are mapped to named staffed rosters, support hours, escalation channels, dashboard URLs, alert route IDs, and captured smoke/rollback artifacts in the frozen launch evidence bundle.

| Spec | Events | Metrics | Integrator Class | Baseline |
| --- | --- | --- | --- | --- |
| V2-001 | 13 | 9 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-002 | 0 | 0 | reserved_no_implementation_until_future_spec | Future-reference only; no current observability requirement until a future accepted spec/ADR reopens V2-002 |
| V2-003 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-004 | 0 | 0 | ready_for_immediate_implementation | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-005 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-006 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-007 | 7 | 10 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-008 | 0 | 0 | reserved_no_implementation_until_future_spec | Future-reference only; no current observability requirement until a future accepted spec/ADR reopens V2-008 |
| V2-009 | 14 | 18 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-010 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-011 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-012 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-013 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-014 | 11 | 15 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-015 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-016 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-017 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-018 | 6 | 11 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-019 | 0 | 0 | deferred_or_future_scope | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-020 | 0 | 0 | deleted_or_merged_tombstone | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-021 | 14 | 15 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-022 | 12 | 19 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-023 | 8 | 7 | conditionally_ready_but_gated | Dashboard and alert runbook required before production enablement |
| V2-024 | 5 | 10 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-025 | 10 | 14 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-026 | 21 | 13 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-027 | 12 | 14 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-028 | 0 | 0 | dependency_or_open_question_gated | No worker-introduced events/metrics; owning spec still needs health/error visibility if implemented |
| V2-029 | 22 | 12 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-030 | 22 | 10 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-031 | 31 | 18 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-032 | 8 | 8 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-033 | 10 | 9 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-034 | 21 | 14 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-035 | 20 | 16 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-036 | 16 | 12 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-037 | 19 | 14 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-038 | 26 | 21 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-039 | 18 | 17 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-040 | 17 | 19 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-041 | 6 | 9 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-042 | 8 | 9 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-043 | 9 | 13 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-044 | 27 | 27 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-045 | 21 | 13 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-046 | 18 | 12 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-047 | 16 | 15 | ready_but_deferred_scope | Dashboard and alert runbook required before production enablement |
| V2-048 | 17 | 11 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-049 | 23 | 12 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-050 | 11 | 10 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-051 | 20 | 19 | ready_for_immediate_implementation | Dashboard and alert runbook required before production enablement |
| V2-052 | 31 | 14 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-053 | 18 | 12 | conditionally_ready_but_gated | Dashboard and alert runbook required before production enablement |
| V2-054 | 13 | 14 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-055 | 17 | 12 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-056 | 17 | 13 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-057 | 14 | 14 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-058 | 16 | 11 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-059 | 16 | 24 | ready_for_review_not_integrator_approved | Dashboard and alert runbook required before production enablement |
| V2-060 | 10 | 9 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-061 | 17 | 10 | dependency_or_open_question_gated | Dashboard and alert runbook required before production enablement |
| V2-062 | 18 | 13 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
| V2-063 | 17 | 11 | deferred_or_future_scope | Dashboard and alert runbook required before production enablement |
