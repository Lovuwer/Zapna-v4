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
`/var/tmp/v2-029-plan16-task2`. Unless a different working directory is shown,
commands ran from that repository root. The timed deterministic evidence is
under `/var/tmp/v2-029-plan16-evidence-timed`; its `SHA256SUMS` file has
SHA-256 `83b100d05e584d343d73cd9c8faf2839e434c787a79d9d247504dba3105e6c0a`.
Each named row below has matching `<name>.log`, `<name>.time`, and
`<name>.exit` files there.

| Exact command | CWD / required environment | Exit | Duration | Result / artifact name |
| --- | --- | ---: | ---: | --- |
| `go test ./internal/uploads ./internal/api ./internal/httpserver ./internal/jobs ./internal/observability ./internal/uploadrollback ./cmd/core ./cmd/upload-recovery -run 'Test.*FreshProduce\|Test.*Upload.*Route\|Test.*Upload.*Readiness\|Test.*Upload.*Runtime\|Test.*Upload.*Observability\|Test.*Upload.*Recovery\|Test.*Upload.*Rollback' -count=1` | `services/core`; `ZAPNA_REQUIRE_INTEGRATION_DB=1`; a nonempty bounded fixture marker was supplied, but no integration-tag test consumed it | 0 | 13.74 s | All requested packages passed; `go-nonintegration.*`. |
| `GOFLAGS=-p=1 go test -tags=integration ./internal/uploads ./internal/httpserver ./internal/jobs ./internal/uploadrollback ./cmd/core -run 'Test.*FreshProduce\|Test.*Upload.*Public.*Postgres\|Test.*Upload.*Worker\|Test.*Upload.*Rollback' -count=1` | `services/core`; `ZAPNA_REQUIRE_INTEGRATION_DB=1`; isolated loopback Postgres fixture; serialized packages | 0 | 23.220 s reported package total | Ran rather than skipped; all five packages passed. `/var/tmp/v2-029-plan16-integration-serial.0M1N6P/go-integration.txt`, SHA-256 `73d61736c47ca8d71d7917f3e1eb94d95599a1766000ba2e9ea3a394b5918ccb`. |
| `node --experimental-strip-types --test --test-name-pattern 'V2-029\|fresh' scripts/repo/api-gate.test.mjs` | repository root | 0 | 5.89 s | 29 passed, 0 failed; `api-gate.*`. |
| `node --experimental-strip-types --test --test-name-pattern 'V2-029\|fresh' scripts/repo/observability-gate.test.mjs` | repository root | 0 | 2.00 s | Focused observability contract passed; `observability-gate.*`. |
| `node --experimental-strip-types --test scripts/v2-029/upload-rc-capabilities.test.mjs scripts/v2-029/upload-rc-release-artifacts.test.mjs scripts/v2-029/upload-smoke-export.test.mjs scripts/launch/smoke.test.mjs tools/gate-runner/src/security-gate.test.mjs` | repository root | 0 | 74.70 s | Existing six-mode evidence authority plus additive fresh scenarios passed; `evidence-tests.*`. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | repository root | 0 | 319.62 s | Migration authority gate passed; `migration-check.*`. |
| `corepack pnpm api:generate --report json --spec V2-029` | repository root | 0 | 2.80 s | Existing generator completed; `api-generate.*`. |
| `corepack pnpm api:lint --report json --spec V2-029` | repository root | 0 | 3.80 s | V2-029 API lint passed; `api-lint-v2029.*`. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | repository root | 0 | 2.70 s | Generated artifacts had no drift; `api-drift-v2029.*`. |
| `corepack pnpm api:compat --report json --spec V2-029` | repository root | 0 | 1.90 s | Additive compatibility passed; `api-compat-v2029.*`. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | repository root | 0 | 1.49 s | 53 passed, 0 failed, 0 warnings; `repo-observability.*`. |
| `corepack pnpm api:lint --report json --spec V2-024` | repository root | 0 | 3.58 s | Shared-contract regression passed; `api-lint-v2024.*`. |
| `corepack pnpm api:check-drift --report json --spec V2-024` | repository root | 0 | 2.97 s | Shared-contract regression passed; `api-drift-v2024.*`. |
| `corepack pnpm api:compat --report json --spec V2-024` | repository root | 0 | 1.97 s | Shared-contract regression passed; `api-compat-v2024.*`. |
| `corepack pnpm api:lint --report json --spec V2-050` | repository root | 0 | 3.35 s | Shared-contract regression passed; `api-lint-v2050.*`. |
| `corepack pnpm api:check-drift --report json --spec V2-050` | repository root | 0 | 2.95 s | Shared-contract regression passed; `api-drift-v2050.*`. |
| `corepack pnpm api:compat --report json --spec V2-050` | repository root | 0 | 1.99 s | Shared-contract regression passed; `api-compat-v2050.*`. |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | repository root | 0 | 0.68 s | Generated Storefront client usage passed; `storefront-usage.*`. |

The fresh pinned-scanner command
`corepack pnpm repo:security -- --spec V2-029 --report json` ran from the
repository root with
`PATH=/home/jtkongogle25_gmail_com/.cache/zapna-security-tools/bin:$PATH` and
`UV_CACHE_DIR=/home/jtkongogle25_gmail_com/.cache/zapna-security-tools/uv-cache`.
It exited `0` in `161.49 s`: 41 passed, 0 failed, 0 warnings. Evidence is
`/var/tmp/v2-029-plan16-security-timed`; `security.log` has SHA-256
`7449c721fb5213ee557e40a736fbdd2e616b05cb0ae22167c502c67cdae73d03`,
`time.txt` has SHA-256
`05630d976deed17ae4652e1ca054127364d35925f50c6c8a46307e40564b5ee6`,
and `exit.txt` has SHA-256
`9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa`.
The evidence directory also records exact command/CWD/environment, tool
versions, official archive checksum verification, binary hashes, source and
scanner-artifact hashes, and evidence-file hashes. The scanners are Gitleaks
8.27.2, OSV Scanner 2.3.0, Syft 1.42.3, Grype 0.109.1, Gosec 2.27.1,
Actionlint 1.7.12, uv/uvx 0.11.7, and Zizmor 1.25.2. No cache was pruned and no
repository file was changed by restoration.

Additional repair and Plan 08 preflight evidence retained:

- `node --experimental-strip-types --test --test-name-pattern 'V2-029' scripts/repo/db-gate.test.mjs`: exit `0`, 50.649 s TAP duration,
  `/var/tmp/v2-029-db-focused-fixed.log`, SHA-256
  `0a819d31fac978b8fecbbb1be0013ad55122b2c4ab523582604b785696feb4ae`.
- Exact Plan 08 focused Go packages: exit `0`,
  `/var/tmp/v2-029-plan08-go-focused-repair.log`, SHA-256
  `a1d22fd53973185b2ccb8b6555ad01e8648958a5a356aa0e6919ef15faee6707`.
- Compose policy preflight: exit `0`, no failed rules,
  `/var/tmp/v2-029-plan08-verify-compose.log`, SHA-256
  `38da3aa66c448f8b1268dabca5b0266e666b2d5f2a208517df710f3fba92fd64`.
- `corepack pnpm repo:spec --report json` and
  `corepack pnpm repo:docs --report json`: exit `0`, one pass each; final
  evidence-repair reruns are recorded with the evidence commit.
- `git diff --check`: exit `0`.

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
- Terra accepted the source implementation through `6e4d26e`. Terra and the
  fallback forensic reviewer then correctly blocked `0dbe6bb` because the
  initial canonical records omitted exact commands, durations, fixture
  identity, artifact hashes, and valid verdict syntax.
- This detailed record is the P2 repair. Fresh Terra and `codex-auto-review`
  reviews must bind the final evidence-repair SHA before landing; their exact
  identities, reviewed SHA, findings, repairs, and verdicts are appended after
  that immutable commit exists.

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

`slice_scope_verdict: BLOCK_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
