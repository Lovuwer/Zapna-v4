# V2-048 Deterministic Bucketing Parity Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the exact V2-048 bucketing algorithm and golden-vector parity across Go, TypeScript web, and Expo runtimes.
**Architecture:** Go owns the canonical vector generator and evaluator test oracle. TypeScript consumers implement the same integer-only algorithm and consume shared JSON golden vectors generated from persisted salt records.
**Tech Stack:** Go 1.26.4, TypeScript 5.8.3, Node.js 22.16.0, SHA256, pnpm workspaces.

---

## Source Inputs

- Primary spec sections: Deterministic Bucketing, Data Model `feature_flag_salt_manifest`, Functional Requirements FR-007 and FR-017, Acceptance Criteria items 4 and 5
- Existing files: `packages/feature-flags-ts/package.json`, `apps/customer-app`, `apps/picker-app`, `apps/rider-app`
- Prior plans: `V2-048-02-manifest-experiment-stale-schema.md`, `V2-048-04-rule-context-validation.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `expo:native-data-fetching` before Expo runtime integration tests are added.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/bucketing.go`
- Create: `services/core/internal/featureflags/bucketing_test.go`
- Create: `services/core/internal/featureflags/testdata/bucketing-golden-vectors.json`
- Create: `packages/feature-flags-ts/src/bucketing.ts`
- Create: `packages/feature-flags-ts/src/bucketing.test.mjs`
- Modify: `packages/feature-flags-ts/package.json`
- Modify: `package.json` only if repo unit tests must include the feature-flags package test file.

## Tasks

- [ ] Implement Go algorithm: `input = "v1|" + env + "|" + flag_key + "|" + bucketing_key + "|" + public_salt_value`, SHA256, first 8 bytes as unsigned big-endian integer, `bucket = u64 mod 100000`.
- [ ] Implement percentage match as `bucket < basis_points` using integer basis points only.
- [ ] Implement variant selection over declared-order weights, returning the last variant only as the defensive tail when the sum is exactly 100000.
- [ ] Generate at least 1000 golden vectors covering dev/staging/prod, multiple flag keys, boundary buckets, stale salt versions, percentage thresholds, and multivariate variants.
- [ ] Implement TypeScript bucket, percentage, and variant functions that produce identical results without floating point.
- [ ] Add parity tests that load the same vector file from Go and TypeScript.
- [ ] Add Expo React Native parity coverage that loads the same golden vector file through the Expo app test runtime for customer, picker, and rider app compatibility.
- [ ] Add a release-gate fixture that fails on any Go/TypeScript vector mismatch and records `feature_flag.sdk_parity_passed.v1` input fields for later event work.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags -run "TestBucket|TestGolden" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm --filter @zapna/feature-flags-ts test
corepack pnpm repo:expo -- --spec V2-048 --report json
corepack pnpm repo:test:unit --report json
```

Expected output:

- Go, TypeScript web, and Expo React Native tests pass against the same 1000-row golden vector file.
- Boundary bucket cases prove `bucket < basis_points` behavior and exact variant boundaries.

## Acceptance Criteria

- [ ] Go, web TypeScript, and Expo-consumed TypeScript implementations use the exact persisted-salt algorithm.
- [ ] No floating-point math is used for bucket or variant assignment.
- [ ] Parity mismatch blocks release before SDK manifest publication.
