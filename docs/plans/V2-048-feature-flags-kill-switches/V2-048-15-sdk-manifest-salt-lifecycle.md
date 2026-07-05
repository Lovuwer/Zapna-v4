# V2-048 SDK Manifest Salt Lifecycle Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement salt manifest lifecycle, SDK manifest generation/publication, stale-client 426 handling, and manifest rollback procedure.
**Architecture:** Postgres salt and SDK manifest tables are authoritative. CI generates signed manifests from database state and parity vectors; clients use manifests as derived artifacts only.
**Tech Stack:** Go 1.26.4, Node.js 22.16.0, TypeScript 5.8.3, pnpm, SHA256 signing/digest metadata.

---

## Source Inputs

- Primary spec sections: Data Model `feature_flag_salt_manifest` and `feature_flag_sdk_manifest`, Deterministic Bucketing salt rules, Implementation Notes, Failure Modes salt/SDK mismatch, Acceptance Criteria item 5
- Prior plans: `V2-048-02-manifest-experiment-stale-schema.md`, `V2-048-05-deterministic-bucketing-parity.md`, `V2-048-08-evaluate-bootstrap-api.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for manifest payload fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/manifest.go`
- Create: `services/core/internal/featureflags/manifest_test.go`
- Create: `scripts/repo/feature-flag-manifest.ts`
- Create: `scripts/repo/feature-flag-manifest.test.mjs`
- Create: `packages/feature-flags-ts/src/manifest.ts`
- Create: `packages/feature-flags-ts/src/manifest.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts`

## Tasks

- [ ] Implement salt lifecycle validation: draft, active, retiring, retired, rolled_back, exactly one active salt per env, prod two-person approval, Security plus Release Engineering approval for activation and rollback, effective/retire windows, and no active prod experiments on old salt before activation.
- [ ] Implement SDK manifest generation from `feature_flag_sdk_manifest`, active salt, client-safe flag defaults, TTLs, and V2-050 min app/API/runtime/update-channel fields.
- [ ] Include `config_etag`, manifest version, salt version, signed payload digest, surface, and state in generated manifest artifacts.
- [ ] Ensure bootstrap returns `426 client.version_unsupported` when stale manifest or salt could produce different buckets for active client-safe flags.
- [ ] Implement rollback procedure: require Security plus Release Engineering approval, republish last safe manifest, mark failed salt `rolled_back`, block new experiment launches, and require 1000-row parity vector rerun before writes reopen.
- [ ] Emit `feature_flag.sdk_manifest_published.v1` and input data for `feature_flag.sdk_parity_passed.v1`.
- [ ] Add manifest publisher gate that fails release when signing, parity, stale salt, missing min-version metadata, or unsafe client-exposure payload is detected.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestManifest|TestSaltLifecycle" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --experimental-strip-types --test scripts/repo/feature-flag-manifest.test.mjs
corepack pnpm --filter @zapna/feature-flags-ts test
corepack pnpm repo:release-dry-run -- --spec V2-048 --candidate v2-048-manifest-fixture --env staging --report json
```

Expected output:

- Tests prove salt lifecycle rules, Security plus Release Engineering approval gates, generated manifest content, stale-client 426 inputs, rollback path, and no server-only rule/predicate leakage.
- Release dry run reports manifest parity and publication evidence.

## Acceptance Criteria

- [ ] Bucketing salt source of truth is persisted and tested.
- [ ] SDK manifests are generated/signed from Postgres state.
- [ ] Stale salt or manifest mismatch cannot silently evaluate active client-safe flags.
- [ ] Rollback preserves safe manifest and blocks experiment launch until parity reruns.
