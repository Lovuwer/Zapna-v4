# V2-029 Plan 16 Verification

## Scope And Reviewed Head

- Slice: serialized fresh-produce public route, shared contract/runtime/job,
  observability, recovery, and existing six-mode evidence integration.
- Implementation range: `f3c26b8` through reviewed source head `6e4d26e`.
- Focused Plan 08 test repair: `6c27e72`.
- Status record: `100a7cb`.
- The implementation reuses V2-004/V2-026/V2-050 and the existing V2-029
  upload/storage authorities. It adds no V2-048 dependency, parser behavior,
  provider branch, client generator, or smoke mode.

## Focused Verification

All builds, tests, generation, migrations, scanners, and diagnostics ran on
`zapna-v2-029-test`. The retained final-source snapshot is
`/var/tmp/v2-029-plan16-task2`.

| Command | Exit | Result / artifact |
| --- | ---: | --- |
| Exact Plan 16 non-integration Go package command | 0 | Passed; `/var/tmp/v2-029-plan16-go-repair.OlQ8Uf`. |
| Exact Plan 16 integration Go command with `GOFLAGS=-p=1` | 0 | Ran rather than skipped and passed; `/var/tmp/v2-029-plan16-integration-serial.0M1N6P`. |
| `node --experimental-strip-types --test --test-name-pattern "V2-029\|fresh" scripts/repo/api-gate.test.mjs` | 0 | 29 passed, 0 failed; `/var/tmp/v2-029-api-focused-fixed.log`. |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs` | 0 | Passed; `/var/tmp/v2-029-db-focused-fixed.log`. |
| `corepack pnpm api:generate --report json --spec V2-029` | 0 | Generation completed. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | Passed. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | 0 | No generated drift. |
| `corepack pnpm api:compat --report json --spec V2-029` | 0 | Additive compatibility classification passed. |
| V2-024 and V2-050 API lint/drift/compat regression gates | 0 | Shared contract regressions passed. |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | 0 | Storefront usage passed after typed logout repair. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | 0 | 53 passed, 0 failed, 0 warnings; `/var/tmp/v2-029-plan08-repo-observability.log`. |
| `corepack pnpm repo:security -- --spec V2-029 --report json` | 0 | 35 passed, 0 failed, 0 warnings; `/var/tmp/v2-029-security-repair-final.log`. |
| `corepack pnpm install --frozen-lockfile` with pnpm `10.12.1` | 0 | Reproducible dependency install passed. |
| Live brace-glob reproducer for minimatch `5.1.9` patched, `9.0.8`, and `10.2.5` | 0 | All three generations passed. |
| `corepack pnpm@11.4.0 --pm-on-fail=ignore audit --json` | 0 | Zero info/low/moderate/high/critical findings; `/var/tmp/v2-029-pnpm-audit-fixed.json`. |
| Plan 08 observability-gate tests | 0 | 14 passed, 0 failed. |
| Plan 08 smoke tests | 0 | 10 passed, 0 failed, 1 platform-specific skip. |
| Plan 08 production-readiness tests | 0 | 24 passed, 0 failed. |
| Plan 08 security-gate tests | 0 | 24 passed, 0 failed. |
| Exact Plan 08 focused Go package command with `set -o pipefail` | 0 | All five packages passed after `6c27e72`; `/var/tmp/v2-029-plan08-go-focused-repair.log`. |
| `upload-rc-stack.ts verify-compose ... --allow-unresolved-deployment-secret-paths --report json` | 0 | Compose policy passed with no failed rules; `/var/tmp/v2-029-plan08-verify-compose.log`. |
| `corepack pnpm repo:spec --report json` | 0 | 1 passed, 0 failed, 0 warnings; `/var/tmp/v2-029-ledger-spec.log`. |
| `corepack pnpm repo:docs --report json` | 0 | 1 passed, 0 failed, 0 warnings; `/var/tmp/v2-029-ledger-docs.log`. |
| `git diff --check` | 0 | No whitespace errors. |

## Material Findings And Repairs

- Guard recovery/probe races were repaired by `2fddccc` and `54e95dd`.
- Security scanning false positives were narrowed to exact validated paths and
  historical hostile fixtures by `a4746f9` and `8acdfff`.
- A dependency repair initially broke legacy brace-expansion callable imports.
  The reproduced P2 was repaired by `5a60af4` and `6e4d26e` with one exact
  `minimatch@5.1.9` compatibility patch plus the compatible `9.0.8`
  resolution. Frozen install, live behavior, audit, and security gates passed.
- The Plan 08 focused Go command exposed a stale two-kind queue-age test
  expectation. `6c27e72` explicitly covers the fresh kind and asserts the
  canonical kind count; focused and full requested package commands passed.

## Independent Review

- Luna was unavailable. The user-authorized `codex-auto-review` equivalent
  independently reviewed `100a7cb`: no P0-P3, `APPROVE_SLICE_SCOPE`, with
  production readiness blocked only on Plans 08/09.
- Terra accepted the source implementation through `6e4d26e`, then correctly
  blocked `100a7cb` because Plans 14-16 lacked canonical verification records.
  This record set and synchronized plan checkboxes are the repair and require a
  fresh Terra and fallback-forensic review before landing.

## External Live-Evidence Blocker

The deterministic Plan 08 preflight is complete. The single consolidated live
session cannot start because the worker has none of these external,
deployment-owned inputs:

- `ZAPNA_V2_029_DEPLOYMENT_SECRETS_ROOT`
- `ZAPNA_V2_029_OFFSITE_TARGET_EVIDENCE_FILE`
- `ZAPNA_V2_029_LIVE_SMOKE_FIXTURE_ROOT`
- `ZAPNA_V2_029_RECOVERY_OPENBAO_SOURCE_CEREMONY_FILE`

Plan 09 consequently cannot freeze canonical `S0` or run its protected trusted
review workflow. These external readiness blockers do not invalidate or block
landing the bounded review-clean source slice.

`slice_scope_verdict: PENDING_REVIEW_AFTER_EVIDENCE_REPAIR`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
