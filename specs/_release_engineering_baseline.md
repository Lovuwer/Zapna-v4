# Release Engineering Baseline

Generated on 2026-06-13.

## Buildable Release Defaults

These defaults let teams build release, rollback, and artifact plumbing before real pilot rosters, account registrations, production URLs, or live launch evidence exist. Placeholder values are acceptable for buildability only; any production GO path must fail closed until V2-023 records real rosters, staffed hours, environment URLs, smoke output, and rollback drill artifacts.

Default artifact manifest format:

```json
{
  "schema_version": "release_artifact_manifest.v1",
  "release_id": "<release_id>",
  "window_id": "<launch_window_id>",
  "commit_sha": "<git_sha>",
  "created_at": "2026-06-15T00:00:00Z",
  "created_by_role": "role:release_owner",
  "environment": "staging",
  "artifacts": [
    {
      "name": "api-image",
      "type": "container|mobile_build|web_bundle|migration|smoke_result|rollback_drill|sbom",
      "uri": "<private_artifact_uri>",
      "sha256": "sha256:<hex>",
      "bytes": 0,
      "provenance": "ci",
      "pii_classification": "none",
      "retention_until": "2033-06-15"
    }
  ],
  "rollback_controls": [
    {
      "control": "tenant.customer_ordering_enabled",
      "default_safe_state": false,
      "owner_role": "role:sre_lead",
      "validation_command": "corepack pnpm launch:rollback:validate -- --window <launch_window_id>"
    }
  ]
}
```

Default rollback and kill-switch expectations:

- Every production-enabled release path must have a role-owned safe-disable control, validation command, and artifact path before GO.
- Kill switches default to the safest state for production traffic: ordering, checkout, live payments, pilot mobile channel, and order workers disabled unless explicitly enabled by a passed launch window.
- Rollback validation must confirm flag state, worker state, provider/webhook ledger preservation, dashboard state, alert route state, and support communication state.
- A rollback drill may be built and tested in staging with role aliases; production launch remains blocked until the drill artifact is captured against the real pilot environment or approved production-equivalent environment named by V2-023.

| Area | Baseline Requirement | Owning Spec |
| --- | --- | --- |
| CI | lint, typecheck, unit, integration, OpenAPI, generated client, spec lint, stale-term lint, dependency/license, secret scan | V2-001 |
| Artifact promotion | immutable commit-SHA artifacts promoted without rebuild; release manifest and SBOM attached | V2-001 |
| API compatibility | route namespace registry, Go-emitted OpenAPI diff, generated Go/backend artifact compile where applicable, generated TypeScript UI client compile, old-client policy | V2-004/V2-050 |
| Event compatibility | schema registry, fixtures, additive compatibility, replay safety, PII classification | V2-051 |
| Feature rollout | server-side flags, kill switches, stale flag audit, emergency disable without invariant downgrade | V2-048 |
| Migration and backfill | migration manifest, dry-run, rollback/safe-disable path, partial-backfill resume; release manifest must explicitly enumerate every migration/backfill-owning spec for that release | V2-001 |
| Mobile release | EAS build/update/submit profiles, runtime version compatibility, channel mapping, staged rollout | V2-001/V2-010/V2-015/V2-016/V2-050 |
| Production smoke | one read, one mutation, denied permission, idempotent replay, rollback toggle, dashboard/alert proof per enabled spec | V2-023 |
