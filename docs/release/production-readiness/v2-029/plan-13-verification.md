# V2-029 Plan 13 Verification

Date: 2026-07-18

## Scope and authority

- Plan 13 reviewed implementation SHA:
  `481ed88e1acd0799f3e4b9706b888cc4ef139e20`.
- Branch: `codex/v2-029-completion`.
- Owning plan:
  `docs/plans/V2-029/V2-029-13-backup-restore-operations-evidence.md`.
- Foundation owners reused:
  V2-001 for repository/release engineering, V2-004 for tenant and
  idempotency foundations, V2-026 for protected recovery actions and
  two-person authority, and V2-050 for API namespace/client authority.
- Forbidden dependencies remained absent: V2-048 rollout/feature-flag
  scaffolding, live POS/ERP adapters, Frappe/ERPNext/POSNext runtime,
  Meilisearch, payment-provider changes, route optimization, 3PL, and
  automatic reconciliation.

Plan 13 implements the offline backup/recovery command, maintenance fencing,
forced-RLS export/restore, authenticated recovery artifacts, clean-room
orchestration, OpenBao restart checkpoints, crash-resumable cleanup, report
producers, and verifier hooks. It does not claim that Plan 08's attended live
session or external authorities have been supplied.

## Cloud verification environment

All builds and tests below ran on the dedicated GCP worker, not on the
developer workstation:

- Project: `project-af259118-12be-4c1f-ad9`
- Zone: `asia-south1-a`
- Worker: `zapna-v2-029-test`
- Machine type: `n2-standard-16`
- Immutable detached checkout:
  `/home/jtkongogle25_gmail_com/zapna-v2-029-final-481ed88`
- PostgreSQL test container: `v2029-test-postgres`
- Test database role: non-superuser, without `BYPASSRLS`

Independent Node/static lanes ran concurrently. Database integration packages
ran with `-p 1` against one freshly recreated database because package-level
parallelism causes unrelated migration/fixture suites to mutate the same
schema. The full non-integration Go suite retained package parallelism with
`-p 8`.

## Fresh exact-SHA verification

| Command | Exit | Result and artifact |
| --- | ---: | --- |
| `corepack pnpm install --offline --frozen-lockfile` | 0 | Offline frozen install passed; `/tmp/v2029-481-install.log`. |
| `go test -p 8 ./... -count=1` from `services/core`, without an integration DSN | 0 | Every Go package passed or reported no test files; `/tmp/v2029-481-go-unit.log`. |
| `go test -tags=integration -p 1 ./internal/db ./internal/authstepup ./internal/apiversioning ./internal/uploads -run 'TestV2029\|TestSupportRecoveryIntegration\|TestRecoveryPostgresAdapter' -count=1` with `ZAPNA_TEST_DATABASE_URL=postgresql://zapna_test_runner:zapna_test_runner@127.0.0.1:55432/zapna_test?sslmode=disable` after recreating `zapna_test` | 0 | DB 3.193s, authstepup 40.906s, apiversioning 0.092s, uploads 18.071s; `/tmp/v2029-481-go-integration.log`. |
| `go test ./cmd/upload-recovery ./internal/uploads -run 'Test.*Recovery\|Test.*Snapshot' -count=1` | 0 | Recovery command and service packages passed; `/tmp/v2029-481-recovery.log`. |
| `go vet ./...` from `services/core` | 0 | No findings; `/tmp/v2029-481-vet.log`. |
| `corepack pnpm repo:test:unit` | 0 | 562 passed, 0 failed in 105.771s; `/tmp/v2029-481-node.log`. |
| `node --experimental-strip-types --test scripts/v2-029/upload-backup.test.mjs scripts/v2-029/upload-recovery-compose.test.mjs scripts/v2-029/upload-recovery-openbao-restart.test.mjs scripts/v2-029/upload-rc-release-artifacts.test.mjs scripts/launch/smoke.test.mjs scripts/repo/production-readiness.test.mjs` | 0 | 164 passed, 0 failed in 37.594s; `/tmp/v2029-481-focused-node.log`. |
| `corepack pnpm repo:typecheck` | 0 | Repository TypeScript typecheck passed; `/tmp/v2029-481-typecheck.log`. |
| `corepack pnpm repo:lint -- --spec V2-029 --report json` | 0 | Repository lint gate passed; `/tmp/v2029-481-lint.log`. |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | 604 passed, 0 failed; `/tmp/v2029-481-source.log`. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | 71 passed, 0 failed; `/tmp/v2029-481-dbcheck.log`. |
| `sudo -n env PATH=/usr/local/bin:/usr/bin:/bin corepack pnpm db:v2-029:sqlc:verify` | 0 | SQLC 1.30.0 regenerated and matched all four committed files; `/tmp/v2029-481-sqlc.log`. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | 0 | 53 passed, 0 failed; `/tmp/v2029-481-observe.log`. |
| `corepack pnpm repo:security -- --spec V2-029` with the scanner path | 0 | 41 passed, 0 failed. GoSec 2.27.1 scanned 240 files / 84,493 lines with 0 findings; `/tmp/v2029-481-security.log`. |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --report json` | 0 | Base and merged Compose policy checks passed; `/tmp/v2029-481-compose.log`. |
| `corepack pnpm api:generate --report json --spec V2-029` | 0 | Generated service, storefront, client, and manifest artifacts remained deterministic; `/tmp/v2029-481-api-gen.log`. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | 1,122 passed, 0 failed; `/tmp/v2029-481-api29lint.log`. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | 0 | 9 passed, 0 failed; `/tmp/v2029-481-api29drift.log`. |
| `corepack pnpm api:compat --report json --spec V2-029` | 0 | 2 passed, 0 failed; `/tmp/v2029-481-api29compat.log`. |
| V2-024 `api:lint`, `api:check-drift`, and `api:compat` | 0 | 1,124 / 9 / 2 checks passed with no failures; `/tmp/v2029-481-api24*.log`. |
| V2-050 `api:lint`, `api:check-drift`, and `api:compat` | 0 | 1,118 / 9 / 2 checks passed with no failures; `/tmp/v2029-481-api50*.log`. |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | 0 | Generated storefront boundary check passed; `/tmp/v2029-481-storefront.log`. |
| `docker build --progress=plain -f infra/v2-029-upload-evidence/recovery-tools.Dockerfile -t zapna/v2-029-recovery-tools:481ed88 .` | 0 | Image `sha256:e9885f628e189df01e066c4bd566b5a6789bce1f4de77694b658c374c58ddc29`; `/tmp/v2029-481-image.log`. |
| Runtime image checks for `restic version`, `age --version`, and `/usr/local/bin/upload-recovery` | 0 | Restic 0.18.1, age 1.3.1, and the recovery binary's expected usage exit 2 were verified. |
| `git rev-parse HEAD; git status --porcelain; git diff --check` in the immutable checkout | 0 | Exact SHA matched, status was empty, and the diff check passed. |

No `v2029-481-*` systemd verification unit was running or failed when the
checkout was frozen.

## Red/green and failure-invariant evidence

- A fresh DB reconciliation test exposed a stale `/v1/uploads` expected caller
  list. The migration and exact-case support route already authorized
  `platform_operator_with_case`; the test was corrected without broadening
  runtime authorization.
- Running every integration package concurrently against one database produced
  duplicate migration catalog entries and cross-package fixture drift. This was
  a harness-isolation failure. The final strategy separates the parallel
  non-integration suite from a serialized, fresh-DB integration suite.
- GoSec initially reported eight Plan 13 findings. Seven were bounded
  conversion, fixed-executable, same-file, `CreateTemp`, or directory-fsync
  boundaries and now have narrow justifications.
- Luna rejected the first snapshot-path suppression because the provider output
  name had been removed before use. The added regression failed on the old
  implementation with `provider output path was not isolated in a private
  staging directory`.
- The repaired snapshot producer rejects group/other-writable parents, creates
  and verifies a private `0700` staging directory, starts from an absent child,
  verifies the opened and published inode with `os.SameFile`, uses no-overwrite
  hard-link publication, and removes staging data on success and failure. The
  focused recovery suite and GoSec then passed.
- An initial Compose policy invocation included an extra argument separator and
  correctly failed CLI validation. The exact direct CLI command recorded above
  passed.
- The first non-elevated SQLC verification could not remove Docker-created
  root-owned temporary output. The unchanged verification reran through the
  worker's established elevated Docker path and passed.

## Independent review

Independent `gpt-5.6 Luna` review covered the recovery orchestration, crash
reconciliation, release producer, sensitive cleanup, namespace correction,
scanner boundaries, and snapshot race repair. Independent Terra review covered
architecture, dependency and ownership boundaries, source authority, forbidden
scope, and production readiness.

- Exact reviewed SHA: `481ed88e1acd0799f3e4b9706b888cc4ef139e20`
- Terra-reviewed evidence descendant:
  `2dc23548fe1838d620ab7126c62de89b1b257b18`
- P0-P2 findings after repair: none
- Prior snapshot-path P1: closed
- Terra architecture/source-authority findings: none
- Slice verdict: `APPROVE_SLICE_SCOPE`
- Production verdict: `BLOCK_NOT_PRODUCTION_READY`

The evidence descendant above is Plan 13 focused evidence only. It is not Plan
08's canonical `S0` and must not be used as live release evidence. Plan 08 still
owns the final `V0 -> S0` binding and Plan 09 owns the frozen evaluation.

## Residual external blockers

The implementation slice is complete and review-clean, but overall V2-029 is
not production ready. The following Plan 08 live evidence remains externally
owned and cannot be fabricated by repository tests:

- immutable recovery image pushed to the approved registry and referenced by
  digest;
- independent offsite Restic/S3 target plus separate writer and reader
  credentials;
- deployment variant-origin authority and reachable private origin network;
- attended TLS, age, OpenBao, and operator authorization ceremonies;
- one consolidated clean Plan 08 live backup, clean-room restore/re-seal,
  host-recovery, rollback, and smoke session.

These blockers do not reopen Plan 13 implementation. They keep the allowed
production verdict at `BLOCK_NOT_PRODUCTION_READY` until their live evidence is
supplied and independently reviewed.
