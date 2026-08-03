# V2-026 Import Control Room Action Enforcement Review

Reviewed implementation candidate:
`1cf184a0eec4c8f7febd2a243b94610ff5f3b3d2`

Merged checkpoint:
`47f0826c75e8bb27ad3e8824165251b135877fa3`

Reviewer: `/root/v2026_action_enforcement_review`, `gpt-5.6-luna`,
reasoning effort `max`, read-only.

## Scope and findings

- The forward-only migration requires exactly the six reviewed disabled-shadow
  version-1 action rows, including their exact owner, capability, route, actor,
  proof, target, TTL, audit, and disablement facts.
- It updates exactly those six rows to enabled/enforce and fails closed on
  missing, extra, or drifted preconditions. Its Down section is comments-only,
  so rollback cannot silently weaken authorization history.
- The API inventory changes only those six actions from downstream-pending to
  implemented and preserves the established protected routes.
- No production tenant, idempotency, product-persistence, route, OpenAPI,
  generated-client, or UI authority changed in this slice.
- The historical Plan 24 Go selector exposed an inherited stale platform
  support-session test fixture. V2-004 correctly rejected its empty tenant
  before the intended case/capability assertions. The fixture now supplies
  canonical `db.PlatformTenantID` only for platform-member tests; production
  authorization and customer/tenant-member behavior are unchanged.
- Fresh independent rereview of the exact repaired head found no P0-P2
  finding.

## Verification

All builds and tests ran on `zapna-v2-029-test` through the cloud-worker
wrapper.

- Focused API inventory test: exit `0`, 1 passed, 0 failed; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/api-focused-retry.tap`,
  SHA-256
  `4b8be62689b76134c3b4691d5d8d7d4afe413320d0c5e9b286c5d4f6b89a8252`.
- Focused database-checkpoint test: exit `0`, 1 passed, 0 failed; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/db-focused-retry.tap`,
  SHA-256
  `cb90691dc15d15ee369dc87759861297ca2ae4311e932f1b853c4965a971d574`.
- V2-026-owned authz/authstepup tests: exit `0`, both packages passed;
  artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/go-owned-focused.log`,
  SHA-256
  `73573ab0401a46bfff79e74a9bae08c2006a1610834eccbbcc3f938e5b260ce7`.
- Exact Plan 24 Go selector after the fixture repair: exit `0`; authz passed
  in `0.014s`, authstepup passed in `9.606s`; artifact
  `/var/tmp/v2-026-action-enforcement-1cf184a0/go-plan24-exact.log`,
  SHA-256
  `9908ca6e27a480a5a809170de70c0d937e2b49ba781986d03996fc21c5b41d36`.
- `go vet ./internal/authz ./internal/authstepup`: exit `0`; artifact
  `/var/tmp/v2-026-action-enforcement-1cf184a0/go-vet.log`.
- `db:migration:check --spec V2-026`: exit `0`; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/db-migration-check.json`,
  SHA-256
  `00aac3d303683c828c29502db367123c4314b20a2417c7b3fc37e480ffdb1d32`.
- `api:lint --spec V2-026`: exit `0`; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/api-lint.json`, SHA-256
  `8045554c321e72f97f5696d4658c47ee03b3a6fbf0595a774f16c1f7d9d6be85`.
- `api:check-drift --spec V2-026`: exit `0`; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/api-drift.json`, SHA-256
  `62f7f15b03755777650ae0e542b46a083ea00a9e2f107495f3e5c01ff968ddf9`.
- `repo:spec`: exit `0`, 1 passed; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/repo-spec.json`, SHA-256
  `f72781373bd3993c26201d0108dcc2b85f42046c9b954bf7587822f36039837a`.
- `repo:docs`: exit `0`, 1 passed; artifact
  `/var/tmp/v2-026-action-enforcement-a333d49f/repo-docs.json`, SHA-256
  `9e64b09dc3573df029e8ab3c864e00cbef9620b6c3a5c897f79ad25c15ce187e`.
- `git diff --check`: exit `0`; source and evidence worktrees were clean at
  their recorded checkpoints.

The first historical-selector run failed only in the inherited stale fixture
described above; the exact selector passed after the test-only repair. Initial
Node invocations without Node's required TypeScript stripping were invalid
harness attempts and are not counted as product evidence.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

The readiness block is limited to deferred V2-024 external cutover/full
milestone evidence, not this bounded authorization checkpoint.
