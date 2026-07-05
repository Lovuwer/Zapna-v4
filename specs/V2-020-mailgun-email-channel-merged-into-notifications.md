spec_id: V2-020
title: V2-020 Resolved Tombstone Contract
contract_status: Deleted/Merged
production_enablement_status: Not Applicable
source_v2_spec: specs_v2/V2-020-mailgun-email-channel-merged-into-notifications.md
worker_source: blocked_unblock_work/V2-020
generated_at: 2026-06-13

# V2-020 Resolved Tombstone Contract

spec_id: V2-020
contract_status: Deleted/Merged
production_enablement_status: Not Applicable
merge_destination: V2-011
implementation_status: not a standalone implementation spec
no_build_status: no V2-020 runtime build, API, worker, migration, route, UI, feature flag, alert, runbook, or deployment
tombstone_owner: Messaging owner
guardrail_owner: Release engineering
cross_spec_verification_status: requires_global_followup

## Status

V2-020 is a deleted/merged tombstone. It is not an implementation spec and must not be scheduled as a standalone build item.

Implementation authority for Mailgun email behavior is `V2-011: Notifications Module - MSG91, Twilio, FCM, and Mailgun`.

V2-020 can only be used as tombstone metadata and a no-build redirect. It does not approve, define, or prove Mailgun production readiness; that remains with V2-011 and its named gates.

## Tombstone Metadata

| Field | Value |
|---|---|
| Merge/replacement target | V2-011 |
| Tombstone owner | Messaging owner |
| Mailgun implementation owner | V2-011 notification module owner |
| Guardrail owner | Release engineering |
| Build status | No V2-020 runtime build, API, worker, migration, route, UI, feature flag, alert, runbook, or deployment. |
| Cross-spec verification status | V2-011 adapter and gate references require global follow-up before they are used as production-readiness evidence. |

## Owner

The messaging owner owns the tombstone redirect. V2-011 owns Mailgun implementation behavior. Release engineering owns the guardrails that prevent direct Mailgun usage outside the notifications module.

## Summary

The old `specs/20-mailgun-email.md` remains merged into V2-011. V2-020 exists only to preserve merge rationale, block accidental standalone implementation, and redirect downstream email needs to V2-011 notification intents or accepted V2-051 events consumed by V2-011.

## Problem

A separate Mailgun spec would create a second email notification system and split ownership for recipient preference, consent, template registration, outbox state, provider attempts, webhooks, suppressions, cost accounting, audit, retention, and rollback.

## Goals

- Preserve V2-020 as a tombstone.
- Redirect Mailgun implementation to V2-011.
- Keep all downstream email producers behind V2-011 notification intents/events.
- Prohibit standalone Mailgun services, endpoints, workers, queues, tables, SDK imports, credentials, egress identities, feature flags, UI, and rollout gates.
- Record exact V2-011 adapter and production-gate references.

## Non-Goals

- No V2-020 API, worker, migration, table, queue, provider adapter, UI, feature flag, metric, alert, runbook, or deployment.
- No standalone email outbox or Mailgun provider-event store.
- No Mailgun production enablement owned by V2-020.
- No customer-web password reset ownership, marketing campaign builder, ONDC email flow, or support ticket ownership under V2-020.

## Users And Personas

V2-020 has no runtime user journey. Customers, owners, operators, admins, support staff, and background workers interact with V2-011 behavior when email notifications are needed.

## Assumptions

- V2-011 remains the single storefront notification module.
- Mailgun email is one channel inside the shared notification model.
- A feature flag can disable Mailgun dispatch, but it cannot create an alternate send path.
- Provider secrets and egress are scoped to V2-011 notification runtime identities, not V2-020.

## Dependencies And Cross-Reference

### Merge Owner

| Spec | Role |
|---|---|
| V2-011 | Owns Mailgun sends, provider adapter, domain verification, webhooks, delivery events, bounces, complaints, suppressions, unsubscribe, template registration, cost, audit, observability, tests, and rollout. |

The references below are merge-target metadata for this tombstone. This V2-020 repair did not independently verify V2-011 or named gate specs under the hard scope limit; integrator/global follow-up must verify those references before treating them as production-readiness proof.

### Exact V2-011 Mailgun Adapter References

| Reference | Contract |
|---|---|
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:15-22` | V2-011 merges Mailgun into the shared notification outbox, template, consent, dispatch, webhook, retry, cost, audit, and observability system. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:149` | CI blocks Mailgun client imports outside the notifications provider adapter package and approved fixtures. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:150` | Standalone `email_outbox` is forbidden. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:390` | V2-011 owns `/v1/admin/tenants/{tenant_id}/mailgun-domain`. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:398` | V2-011 owns `/v1/webhooks/notifications/mailgun`. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:480-486` | V2-011 owns notification intake, fanout, dispatch, provider-event apply, reconcile, template coverage, and domain verifier jobs. |
| `specs_v2/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md:752-753` | V2-011 defines the shared provider adapter interface and provider request idempotency approach. |

### V2-011 Production Gates

| Gate | V2-011 Reference | Purpose |
|---|---|---|
| V2-004 | `:7`, `:356` | API envelope, auth/RLS, worker access, tenant scope, errors, health/readiness. |
| V2-026 | `:7` | Core auth/OTP policy dependency for the broader notification module. |
| V2-041 | `:73`, `:90` | Locale fallback and provider template registration coverage. |
| V2-048 | `:68`, `:85` | Channel flags, dispatch kill switches, marketing flag, webhook apply flag, audited writes. |
| V2-049 | `:69`, `:86` | Atomic provider cost reservation and settlement for Mailgun and other providers. |
| V2-050 | `:70`, `:87` | `/v1` route namespace, webhook compatibility, generated client policy, errors. |
| V2-051 | `:71`, `:88` | Event schemas and fixtures for notification-producing events. |
| V2-052 | `:72`, `:89` | Audit and provider-event retention, PII retention, DLQ evidence. |
| V2-023 | `:101`, `:775-776` | Pilot launch evidence for credentials, templates, webhooks, smoke sends, cost guard, DLQ, redaction, and rollback when Mailgun is enabled. |

### Blocked Decision For Global Follow-Up

- BD-001: The V2-011 adapter lines and production-gate references above are merge-reference metadata only until an integrator verifies V2-011 and the named gate specs. This V2-020 repair worker did not open those specs under the hard scope limit. Until verified, V2-020 may be accepted only as a deprecated no-build tombstone, not as evidence that Mailgun implementation is production-ready.

## Functional Requirements

- FR-001: V2-020 must remain `Deleted/Merged`.
- FR-002: No implementation ticket, release gate, branch, package, migration, route, worker, queue, or UI may treat V2-020 as a standalone Mailgun feature.
- FR-003: Any spec that needs email delivery must create a V2-011 notification intent or produce an accepted V2-051 event consumed by V2-011.
- FR-004: Mailgun domain verification, provider webhook receipt, suppression, bounce, complaint, unsubscribe, template, cost, audit, retention, and observability behavior must be owned by V2-011.
- FR-005: Direct Mailgun SDK imports, dependencies, provider URLs, API-key reads, routes, migrations, registry rows, and egress policies outside the V2-011 allowlist must be rejected by guardrails.
- FR-006: V2-020 may appear in shared registries only as a tombstone, merge rationale, or denylist source, not as owner of live notification behavior.

## Non-Functional Requirements

- Tombstone checks must be deterministic and CI-friendly.
- Denylist failures should name the violating file, matched token, owning spec, and allowed V2-011 path.
- The tombstone must not create runtime latency, storage, credentials, egress, audit rows, logs, metrics, dashboards, or support duties.

## Data Model

V2-020 creates no data model. Mailgun-related rows belong to V2-011 shared notification structures such as notification intent, outbox, provider attempt, provider event, template registration, preference, suppression, audit, and retention records.

Forbidden standalone artifacts include `email_outbox`, `mailgun_outbox`, `email_delivery_attempt`, `mailgun_delivery_attempt`, `email_provider_event`, `mailgun_provider_event`, a Mailgun-specific queue, or a Mailgun-specific domain verifier outside V2-011.

## API Contract

V2-020 exposes no APIs.

Allowed Mailgun-related routes are V2-011-owned notification routes, including:

- `/v1/admin/tenants/{tenant_id}/mailgun-domain`
- `/v1/webhooks/notifications/mailgun`

Forbidden route ownership includes `/v1/mailgun/*`, `/v1/email/*` for provider send, `/v1/webhooks/mailgun`, `/v1/webhooks/email`, and any V2-020-owned provider route.

## State Machines

V2-020 has no state machine. Mailgun send and callback states belong to V2-011 outbox and provider-event state.

## Background Jobs And Async Work

V2-020 defines no jobs. V2-011 owns notification dispatch, provider-event apply, reconcile, template coverage, domain verification, and archive/redaction jobs.

## Permissions Matrix

| Action | Allowed Owner | V2-020 Result |
|---|---|---|
| Request email notification | Producer through V2-011 intent/event | Redirect only. |
| Send through Mailgun | V2-011 notification dispatcher identity | Forbidden. |
| Start Mailgun domain verification | V2-011 route with accepted capability checks | Forbidden. |
| Receive Mailgun webhook | V2-011 webhook route | Forbidden. |
| Add Mailgun dependency | V2-011 notification provider package and approved fixtures | Forbidden. |
| Add Mailgun route/table/worker | V2-011 only where accepted | Forbidden. |

## Security And Privacy

V2-020 owns no secrets or privacy processing. Mailgun credentials, webhook secrets, domain keys, raw provider payload controls, PII redaction, suppression, consent, and retention are V2-011/V2-052 responsibilities.

## Failure Modes

| Failure | Required Handling |
|---|---|
| Planner schedules V2-020 as buildable | Reject and redirect to V2-011. |
| Downstream spec depends on V2-020 for email behavior | Correct dependency to V2-011. |
| Shared registry marks V2-020 as owner of live Mailgun route | Correct owner to V2-011 or mark V2-020 as denylist/tombstone only. |
| Domain module calls Mailgun directly | CI, dependency, env, route, migration, registry, or egress guard fails. |

## UI/UX Requirements

V2-020 owns no UI. Notification preferences, operator replay, admin domain/template/suppression, and support surfaces consume V2-011 APIs where their owning specs accept the UI scope.

## Observability

V2-020 creates no runtime observability. Mailgun metrics, logs, alerts, dashboards, and rollout evidence belong to V2-011. Tombstone validation can publish CI/release guardrail evidence only.

## Testing Plan

V2-020 requires guardrail validation, not feature tests:

- Verify V2-020 remains `Deleted/Merged` in readiness outputs.
- Verify old spec 20 redirects to V2-020 for tombstone rationale and V2-011 for implementation.
- Verify V2-011 owns Mailgun adapter, domain route, webhook route, jobs, tests, observability, and rollout gates.
- Verify any direct Mailgun usage outside V2-011 allowlists is denied.
- Verify no V2-020-owned route, migration, queue, worker, UI, secret, egress identity, event, metric, or flag exists.

## Acceptance Criteria

- [ ] `contract_status` is `Deleted/Merged`.
- [ ] `production_enablement_status` is `Not Applicable`.
- [ ] V2-020 is absent from implementation waves as a buildable item.
- [ ] V2-011 is named as the implementation authority for Mailgun adapter and gates.
- [ ] V2-011 adapter and gate references are marked `requires_global_followup` until integrator verification is complete.
- [ ] Downstream email behavior depends on V2-011, not V2-020.
- [ ] Guardrail or denylist failures identify the violating file, matched token, owning spec, and allowed V2-011 path.
- [ ] Shared-file corrections, if needed, are handled by the integrator outside this worker directory.

## Rollout Plan

V2-020 has no runtime rollout. The process rollout is to keep the tombstone, maintain direct-usage bans, and route any Mailgun enablement through V2-011 release gates.

## Open Questions

No V2-020-specific open questions remain. Launch locales, Mailgun pilot requirement, provider cost caps, retention class, raw provider payload access, and smoke evidence are V2-011 or upstream gate questions.

## Definition Of Done

V2-020 is done when it only acts as a deleted/merged tombstone, V2-011 owns every Mailgun behavior, direct Mailgun usage outside V2-011 is denied, and no planner or release gate can schedule V2-020 as standalone implementation.

