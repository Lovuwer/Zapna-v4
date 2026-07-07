# V2-050 Mobile Version Policy And Guards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the public version-policy endpoint, mobile header capture, compatibility decision service, protected-route guards, force-upgrade behavior, old-client support windows, and web build-skew endpoint required by V2-050.
**Architecture:** A deterministic compatibility service evaluates V2-048 kill switches, route lifecycle, runtime, API-client, native-version, grace-period, and registration policies in the exact FR-050-010 order. Public policy responses stay tenant-safe, and protected-route guards enforce 426, 503, 410, warning headers, and allowed support/meta routes before controller execution.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, Expo Router metadata, TypeScript 5.8.3.

---

## Source Inputs

- Primary spec: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Required spec sections: FR-050-004, FR-050-007, FR-050-008, FR-050-010, FR-050-011, FR-050-012, UI/UX Requirements, Failure Modes, Edge Cases, Testing Plan, Acceptance Criteria, Rollout Plan items 5, 9, 10, and 11
- Data dependency: `docs/plans/V2-050/V2-050-01-registry-data-model.md`
- Runtime dependency: `docs/plans/V2-050/V2-050-02-route-runtime-lifecycle.md`
- Generated client dependency: `docs/plans/V2-050/V2-050-03-openapi-generated-client-ci-gates.md`
- Peer dependency: V2-048 feature-flag evaluator for `kill_switch_blocked`

## Mandatory Worker Skills

- [x] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [x] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [x] If V2-048 flag evaluator or Postgres is unavailable, mark the affected verification as `blocked` with the exact missing dependency.
- [x] Hand this slice to the independent production-readiness review in `V2-050-08-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/apiversioning/mobile_headers.go`
- Create: `services/core/internal/apiversioning/mobile_headers_test.go`
- Create: `services/core/internal/apiversioning/compatibility.go`
- Create: `services/core/internal/apiversioning/compatibility_test.go`
- Create: `services/core/internal/apiversioning/support_window.go`
- Create: `services/core/internal/apiversioning/support_window_test.go`
- Create: `services/core/internal/apiversioning/version_policy_handler.go`
- Create: `services/core/internal/apiversioning/version_policy_handler_test.go`
- Create: `services/core/internal/apiversioning/protected_route_guard.go`
- Create: `services/core/internal/apiversioning/protected_route_guard_test.go`
- Create: `services/core/internal/apiversioning/web_build.go`
- Create: `services/core/internal/apiversioning/web_build_test.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `apps/customer-app/src/app-metadata.ts`
- Modify: `apps/picker-app/src/app-metadata.ts`
- Modify: `apps/rider-app/src/app-metadata.ts`
- Modify: `packages/api-client-ts/src/client.ts`
- Modify: `packages/api-client-ts/src/index.ts`

## Tasks

- [x] Add mobile request header parsing.
  - Parse `X-Zapna-App` as `customer|picker|rider`.
  - Parse `X-Zapna-Platform` as `android|ios`.
  - Parse `X-Zapna-App-Version`, `X-Zapna-Build-Number`, `X-Zapna-Runtime-Version`, `X-Zapna-Update-Channel`, `X-Zapna-Api-Client-Version`, and `X-Zapna-Install-Id`.
  - Treat `X-Zapna-Install-Id` as an opaque server-issued non-PII value.
  - Reject raw device identifiers in log, metric, trace, audit, and analytics fields.
  - Bucket native, runtime, and API-client versions before labels or logs are emitted.

- [x] Implement `GET /v1/_meta/version-policy`.
  - Accept query parameters `app`, `platform`, `native_version`, `build_number`, `runtime_version`, `update_channel`, and `api_client_version`.
  - Allow public pre-login access and return only app/platform compatibility metadata.
  - With bearer auth, include only tenant-safe V2-048 feature-flag bootstrap hints.
  - Return `_meta.schema_version = "1.0.0"` and request ID.
  - Return the fields from the spec response: app, platform, decision, reason code, native version, build number, runtime version, update channel, API client version, minimums, recommended version, grace deadline, store URL, update check, and release notes URL.
  - Return `400 api.invalid_version_policy_request` for malformed SemVer, unknown app, unknown platform, unknown channel, or inconsistent query values.
  - Do not reveal tenant names, account existence, user PII, store status, role, order data, or install lookups before authentication.

- [x] Implement compatibility decision precedence exactly.
  - Evaluate V2-048 kill switch first and return `kill_switch_blocked`.
  - Evaluate requested route `sunset` second and return route outcome `route_sunset` with `410`.
  - Evaluate runtime incompatibility third and return `runtime_blocked`.
  - Evaluate API-client minimum fourth and return `unsupported_api_client`.
  - Evaluate expired native minimum or emergency enforce fifth and return `force_upgrade`.
  - Evaluate native minimum within grace sixth and return `deadline_upgrade`.
  - Evaluate below recommended but above minimum seventh and return `soft_upgrade`.
  - Evaluate deprecated route eighth and allow with deprecation metadata.
  - Evaluate registered and compatible app/channel/environment ninth and return `allow`.
  - Evaluate unregistered app/channel/environment outside local development tenth and return `kill_switch_blocked`.
  - Skip route-specific rows for `GET /v1/_meta/version-policy`.
  - Keep auth, tenant authorization, and request validation in their normal layers; the compatibility service only decides route lifecycle and mobile compatibility.

- [x] Implement protected-route guard behavior.
  - Call the compatibility decision service before controller execution when mobile headers are present.
  - Return `426 Upgrade Required` for `force_upgrade`, `runtime_blocked`, and `unsupported_api_client`.
  - Return `503 Service Unavailable` for `kill_switch_blocked`.
  - Return `410 Gone` for `route_sunset` before controller execution.
  - Allow `GET /v1/_meta/version-policy`, `POST /v1/auth/logout`, `GET /v1/_meta/support/blocked-client`, and routes marked `force_upgrade_allowed = true` during force-upgrade blocks.
  - During kill-switch blocks, allow `GET /v1/_meta/version-policy`, `GET /v1/_meta/support/blocked-client`, and routes marked both `force_upgrade_allowed = true` and `kill_switch_allowed = true`.
  - Add `X-Zapna-Compatibility-Decision` to protected-route block and warning responses.
  - Add `X-Zapna-Grace-Deadline` for `deadline_upgrade`.

- [x] Add problem envelopes for mobile blocks.
  - Add `mobile.force_upgrade_required` with title `Update required`, status `426`, app, platform, minimum/recommended native versions, store URL, EAS update flag, support route, support code, and `_meta`.
  - Add `mobile.runtime_blocked` with status `426`, support route, and native build required context.
  - Add `mobile.unsupported_api_client` with status `426`, support route, and minimum API-client version context.
  - Add `mobile.kill_switch_blocked` with title `Service temporarily unavailable`, status `503`, coarse reason code, support route, support code, and `_meta`.
  - Keep details user/support safe and exclude account-specific reasons.

- [x] Implement old-client support-window calculations.
  - Enforce 180 calendar days after route deprecation for public API major support.
  - Enforce at least 30 calendar days between a mobile minimum-version bump and hard force-upgrade unless emergency criteria apply.
  - Compute mobile API-client support until `max(policy_or_route_support_started_at + 180 days, second_compatible_production_release.released_at + 14 days)`.
  - Count compatible production cycles only where app/platform match, update channel is production, status is `production_active`, `released_at IS NOT NULL`, and `production_release_sequence` is greater than the sequence at support start.
  - Require compatible production releases to bundle API client and runtime versions greater than or equal to the minimums.
  - Keep old API-client versions supported past 180 days when fewer than two compatible production cycles exist.
  - Treat telemetry gaps as sunset blockers even when the calendar window elapsed.

- [x] Add web SPA build-skew endpoint.
  - Implement `GET /v1/_meta/web-build?surface={operator|admin|owner|customer-web}`.
  - Return current build identifier and stale threshold.
  - Keep old web builds compatible for 60 minutes after deploy.
  - After 60 minutes, allow high-risk admin/operator mutation routes to return `409 web.build_stale` with refresh instruction.
  - Do not use mobile force-upgrade decisions for web build skew.

- [x] Add mobile app integration points.
  - Add app metadata exposing app name, platform source, native app version, build number, runtime version, update channel, and bundled API-client version for customer, picker, and rider apps.
  - Ensure generated client calls include mobile headers after bootstrap when values are available.
  - Ensure apps can fetch version policy on cold start, login completion, foreground resume after 12 hours, and before protected deep links.
  - Gate protected generated-client calls through the latest policy decision.
  - Use V2-041 keys for soft banner, deadline banner, hard update modal, store action, check-again action, and support action.

- [x] Add compatibility and mobile/EAS tests.
  - Test malformed SemVer, unknown update channel, sideloaded/internal app reporting production, Android production binary before store approval, and iOS same app version with different build number.
  - Test overlap precedence: kill switch beats sunset; sunset beats runtime/client/native checks; runtime beats API-client and native force-upgrade.
  - Test version-policy public response does not vary by account existence.
  - Test force-upgrade blocks protected calls with `426` but allows version-policy, logout, and approved support routes.
  - Test kill-switch blocks protected calls with `503` but allows version-policy and blocked-client support route.
  - Test compatible JS-only update remains `allow`.
  - Test native dependency change requires `runtime_blocked` or native build path.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; Pop-Location
Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm --filter @zapna/customer-app typecheck
corepack pnpm --filter @zapna/picker-app typecheck
corepack pnpm --filter @zapna/rider-app typecheck
corepack pnpm storefront-api:usage --report json --spec V2-050
```

Expected output:

- Compatibility decision tests pass for every ordered precedence row and overlap fixture.
- Version-policy endpoint tests pass for public, bearer, malformed, and tenant-safe response cases.
- Protected-route guard tests pass for 426, 503, 410, warning headers, and allowed support/meta routes.
- Old-client support-window tests pass for two-compatible-cycle plus 180-day calculations.
- Customer, picker, and rider TypeScript typechecks pass with generated client imports and mobile metadata.

Fresh verification evidence:

- `Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 1.282s`
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/internal/apiversioning`.
  - Artifacts: none.
- `Push-Location services/core; go test ./...; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all core packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm storefront-api:usage --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `1` passed check, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- Extra drift evidence: `corepack pnpm api:generate --report json` exited `0` and generated `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, and `packages/api-client-ts/openapi-client-manifest.json`.
- Extra drift evidence: `corepack pnpm api:check-drift --report json` exited `0` with `5` passed checks and `0` failures.
- Extra lint evidence: `corepack pnpm api:lint --report json --spec V2-050` exited `0` with `172` passed checks and `0` failures.
- Extra client evidence: `corepack pnpm --filter @zapna/api-client-ts typecheck` exited `0` without diagnostics.

Post-review fix evidence:

- `Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 1.308s`.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/internal/apiversioning`.
  - Artifacts: none.
- `Push-Location services/core; go test ./...; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all core packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm storefront-api:usage --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `1` passed check, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm --filter @zapna/api-client-ts typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `node --experimental-strip-types --test packages/api-client-ts/src/client.test.mjs`
  - Exit code: `0`
  - Summary: `4` tests passed for exact V2-041 keys, policy fetch triggers, protected-call gating, and blocking decision fail-closed behavior.
  - Artifacts: none.
- `corepack pnpm api:lint --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `172` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:check-drift --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `5` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.

Third review-fix evidence:

- `Push-Location services/core; go test ./internal/api ./internal/httpserver -run "TestRequiredVersionPolicyAndBlockedClientMetaRoutes|TestBaseJSONEndpoints|TestOpenAPISnapshot|TestBuildAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api` and `github.com/zapna/core/internal/httpserver`; covers the required blocked-client support query, top-level support response, and OpenAPI schema.
  - Artifacts: none.
- `Push-Location services/core; go test ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/cmd/core 2.647s`.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 3.057s`.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/internal/apiversioning`.
  - Artifacts: none.
- `Push-Location services/core; go test ./...; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all core packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `corepack pnpm api:generate --report json`
  - Exit code: `0`
  - Summary: generated OpenAPI snapshot, compatibility aliases, TypeScript client, and manifest after the blocked-client support schema change.
  - Artifacts: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json`.
- `corepack pnpm --filter @zapna/api-client-ts typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `node --experimental-strip-types --test packages/api-client-ts/src/client.test.mjs`
  - Exit code: `0`
  - Summary: `6` tests passed for exact V2-041 keys, triggers, controller gating, cached allow failover, fail-closed blocking decisions, and generated-client protected request gating.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics; React Native `Platform`, `AppState`, and `Linking` lifecycle wiring is typechecked with local ambient declarations.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics; React Native `Platform`, `AppState`, and `Linking` lifecycle wiring is typechecked with local ambient declarations.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics; React Native `Platform`, `AppState`, and `Linking` lifecycle wiring is typechecked with local ambient declarations.
  - Artifacts: none.
- `corepack pnpm storefront-api:usage --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `1` passed check, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:lint --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `173` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:check-drift --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `5` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.

Second review-fix evidence:

- `Push-Location services/core; go test ./internal/apiversioning -run "TestCompatibilityDecision|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 1.449s`; covers mobile problem top-level fields, `_meta.request_id`, web stale threshold, and compatibility precedence.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/httpserver -run "TestProductionUnregisteredMobileSurface|TestMobileCompatibilityGuard|TestMobileKillSwitchBeatsSunset|TestWebBuildEndpoint" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/httpserver 0.991s`; covers unregistered production mobile surface row 10, protected-route blocks, kill-switch precedence, and web-build stale threshold.
  - Artifacts: none.
- `Push-Location services/core; go test ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/cmd/core 1.436s`; production handler kill-switch wiring tests pass with `_meta.request_id` mobile problem shape.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 3.192s`.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/internal/apiversioning`.
  - Artifacts: none.
- `Push-Location services/core; go test ./...; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all core packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `corepack pnpm api:generate --report json`
  - Exit code: `0`
  - Summary: generated OpenAPI snapshot, compatibility aliases, TypeScript client, and manifest after adding `stale_after_seconds`.
  - Artifacts: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json`.
- `corepack pnpm --filter @zapna/api-client-ts typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `node --experimental-strip-types --test packages/api-client-ts/src/client.test.mjs`
  - Exit code: `0`
  - Summary: `6` tests passed for exact V2-041 keys, triggers, controller gating, cached allow failover, fail-closed blocking decisions, and generated-client protected request gating.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm storefront-api:usage --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, status `pass`, `1` passed check, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:lint --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `172` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:check-drift --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `5` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.

Final review-fix evidence:

- `Push-Location services/core; go test ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/cmd/core 1.332s`; production handler wires the mobile kill-switch evaluator from runtime config.
  - Artifacts: none.
- `node --experimental-strip-types --test packages/api-client-ts/src/client.test.mjs`
  - Exit code: `0`
  - Summary: `5` tests passed for exact V2-041 keys, version-policy triggers, policy controller gating, blocking decision fail-closed behavior, and generated-client protected request gating.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/api-client-ts typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/apiversioning -run "TestMobileHeaders|TestCompatibilityDecision|TestSupportWindow|TestVersionPolicy|TestProtectedRouteGuard|TestWebBuild" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok github.com/zapna/core/internal/apiversioning 1.990s`.
  - Artifacts: none.
- `Push-Location services/core; go test ./internal/api ./internal/httpserver ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: `ok` for `github.com/zapna/core/internal/api`, `github.com/zapna/core/internal/httpserver`, and `github.com/zapna/core/internal/apiversioning`.
  - Artifacts: none.
- `Push-Location services/core; go test ./...; $code=$LASTEXITCODE; Pop-Location; exit $code`
  - Exit code: `0`
  - Summary: all core packages passed; `internal/buildinfo` reported `[no test files]`.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/customer-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/picker-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm --filter @zapna/rider-app typecheck`
  - Exit code: `0`
  - Summary: TypeScript typecheck completed without diagnostics.
  - Artifacts: none.
- `corepack pnpm storefront-api:usage --report json --spec V2-050`
  - Exit code: `0`
  - Summary: first rerun surfaced a test-only handwritten `/v1` literal finding; after replacing it with a generated-client runtime path, rerun result `passed`, status `pass`, `1` passed check, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:lint --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `172` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.
- `corepack pnpm api:check-drift --report json --spec V2-050`
  - Exit code: `0`
  - Summary: gate result `passed`, `5` passed checks, `0` failures.
  - Artifacts: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`.

## Acceptance Criteria

- [x] `/v1/_meta/version-policy` returns deterministic decisions for all ordered precedence rows and overlap fixtures.
- [x] Protected mobile route guards return `426` for force-upgrade/runtime/API-client blocks, `503` for kill-switch blocks, and `410` for sunset routes.
- [x] Force-upgrade and kill-switch modes permit only the approved support/meta/logout routes from V2-050.
- [x] Old-client API-client support windows are computed from `mobile_app_release.production_release_sequence` with the two-compatible-cycle plus 180-day formula.
- [x] Public version-policy responses do not reveal tenant, account, user, install, order, or store existence.
- [x] Customer, picker, and rider app metadata includes mobile headers and bundled generated-client version.
- [x] Web SPA build skew returns a stale-build signal without using mobile force-upgrade decisions.
