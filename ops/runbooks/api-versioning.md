# API Versioning Operations Runbook

## Blocked Client Support

Use this flow for V2-050 `force_upgrade`, `runtime_blocked`, `unsupported_api_client`, and `kill_switch_blocked` cases.

Collect only:

- App: `customer`, `picker`, or `rider`
- Platform: `android` or `ios`
- Native version and build number
- Runtime version
- API client version
- Update channel
- Request ID
- Support code
- Approximate timestamp

Do not ask for device identifiers, install IDs, access tokens, refresh tokens, phone numbers, email addresses, tenant names, account IDs, order IDs, request bodies, or response bodies.

Public support route:

```text
GET /v1/_meta/support/blocked-client?app={app}&platform={platform}&decision={decision}&support_code={support_code}
```

This response is static and non-PII. It must not be used to infer whether an account, tenant, order, install, provider record, or user exists.

## Aggregate Compatibility Lookup

Use `GET /v1/admin/api-versioning/compatibility` with `api.versioning.read`.

Allowed lookup dimensions:

- Time window
- App
- Platform
- Route pattern
- Decision
- Version bucket

Only rounded HLL aggregate buckets are visible. Cells below 50 distinct installs are suppressed. Raw install events, raw device identifiers, phone numbers, email addresses, tenant data, account data, order data, access tokens, refresh tokens, request bodies, and response bodies are not available through V2-050 tooling.

## Mobile Policy Checks

Use `GET /v1/admin/api-versioning/mobile-policies` with `api.versioning.read`.

Before escalating a force-upgrade issue, confirm:

- Active policy for the app/platform/environment
- Minimum native/runtime/API-client versions
- Store URL and release notes URL
- Decision mode and grace period
- Latest staged/active policy evidence

Policy changes require `api.versioning.mobile_policy.write`, fresh step-up, idempotency, expected version, reason, activation evidence, release-owner approval, and immutable audit.

## EAS Rollout Checks

Use rollout records and `GET /v1/admin/api-versioning/compatibility` to inspect release impact.

Production rollout, revert, republish, activation, and binary rollback decisions must be recorded through:

```text
POST /v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision
```

The decision requires `api.versioning.eas_rollout.write`, release approval, idempotency, expected version, evidence, and audit. If audit or evidence persistence fails, the rollout state must not change.

## Emergency Sunset And Rollback

Emergency sunset requires `api.versioning.emergency_sunset`, fresh step-up, an incident ID, user impact note, fallback plan, API platform owner approval, Security/SRE approval, and a post-incident review due within five business days.

Support cannot override compatibility decisions. Rollback, policy changes, emergency sunset, or route lifecycle changes require the write capabilities and approvals in the V2-050 permissions matrix.
