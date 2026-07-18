# V2-029 Plan 08 Verification

**Slice:** `V2-029-08-observability-privacy-rollback-evidence`

**Status:** Source implementation and synthetic lifecycle complete; final slice
review clean; production readiness blocked on externally owned evidence.

**Verified at (UTC):** `2026-07-12T20:28:21.8118162Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Reviewed implementation head:** `86d0e4e418c84edd5e3d8405f57bf818f96a0aef`

**Fetched target / trusted merge base:** `375074e0e2bce9fe8df0766662ff1dd5a8179dfd` (`origin/main`; ancestor check exit `0`, merge-base exact)

## Foundation And Architecture Evidence

- V2-004 remains the owner of tenant/RLS, idempotency, audit, worker, correlation, and shared observability foundations.
- V2-026 remains the owner of action registration, step-up, two-person approval consumption, audit, and capability authority.
- V2-050 remains the owner of API/release/generated-client lifecycle. V2-029 adds no parallel client, route stack, or release foundation.
- V2-048 rollout/feature-flag surfaces, POS/ERP/local-agent/Frappe runtimes, public raw storage, and customer-upload scope remain forbidden and absent.
- Shared logic introduced or deepened instead of copied local checks: typed upload observability facade, central bounded metric validator, Go AST callsite analyzer, shared evidence schema validator, shared `internal/safecast`, shared review-attestation producer/verifier, storage decorator, and shared derived-pepper provider.

## Implementation Commits

- Metrics and operational runtime: `f321fe8`, `1044c27`.
- Recovery/provisioning/smoke/docs/local stack: `f9c46ac`, `25cb558`.
- Observability proof hardening: `1a1e46f` through `eb603f3`, `13f5a02`, `c13255e`, `da7b664`, `f29efa3`, `e0dc783`, `4fe9f6c`, plus the nested-expression analyzer delta preserved in `974b3b3`.
- Security/privacy/evidence hardening: `50e15a9`, `9501619`, `f246a30`, `f9b7a2b`, `48131f1`.
- Checked numeric conversions: `6f7a83b`.
- Immutable readiness and trusted-review flow: `9afa756`, `ab6c23b`, `25978ea`, `3d2b8cb`, `974b3b3`, `a51ec38`, `f8cb216`, `3431555`, `86d0e4e`.

## Fresh Verification

| Exact command | Exit | Summary / artifact |
| --- | ---: | --- |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/observability-gate.test.mjs` | 0 | 13 passed, 0 failed. |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/launch/smoke.test.mjs` | 0 | 4 passed, 0 failed, including rollback-semantics regression. |
| `node --test --test-name-pattern "V2-029" tools/gate-runner/src/security-gate.test.mjs` | 0 | 21 passed, 0 failed. |
| `$env:GO111MODULE='off'; go test ./scripts/repo/go-observability-analyzer -count=1` | 0 | Structured analyzer package passed. |
| `go test ./internal/uploads ./internal/jobs ./internal/observability ./cmd/core ./cmd/upload-access-provision ./internal/safecast -run "Test.*Upload|Test.*Observability|Test.*Scrub|Test.*Metric|Test.*Trace|Test.*Provision|Test.*Safe" -count=1` | 0 | All six affected packages passed. |
| `go test ./... -count=1` from `services/core` | 0 | All Go packages passed. |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/production-readiness.test.mjs` | 0 | 24 passed, 0 failed at final head. |
| `node --experimental-strip-types --test scripts/repo/production-readiness.test.mjs` | 0 | 98 passed, 0 failed at final signer-trust implementation; final focused rerun also passed. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | 0 | 53 passed, 0 failed, 0 warnings. |
| `gosec -fmt=json ./...` from `services/core` | 0 | 206 files / 73,597 lines, zero findings and zero G115 findings. |
| `corepack pnpm repo:security -- --spec V2-029 --report json` | 1 | 40 passed, 1 failed. Every V2-029 check and Gosec passed; only two inherited Gitleaks false positives in `tools/github-rulesets-verify/src/cli.test.mjs` at commit `775d83d` remain. Reports: `artifacts/security/`. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet` | 0 | Pinned local evidence stack validates. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml build` | 0 | Core test image built from pinned Go digest. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -count=1` | 0 | Uploads passed in 35.225s; jobs passed in 4.591s. Local-only evidence, not staging proof. |
| `corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-provider-contract --actor-role role:sre_oncall --request-id req_v2_029_provider_001` | 1 | Correctly rejected local/synthetic provenance and every unavailable staging scenario. Generated failure output was not retained in Git. |
| Same command with `--mode upload-scanner-outage --request-id req_v2_029_scanner_outage_001` | 1 | Correctly rejected local/synthetic provenance and unavailable scanner/outage scenarios. |
| Same command with `--mode upload-rollback --request-id req_v2_029_rollback_001` | 1 | Correctly rejected local/synthetic provenance and unavailable rollback scenarios. |

## 2026-07-18 Completion Continuation

The completion working tree is based on `1fe451f4d3dcdfcf4f58a65f27ebd54903b558c8`
on `codex/v2-029-completion`. All Docker, build, and test execution ran on the
dedicated GCP worker `zapna-v2-029-test`; the developer workstation was used
only for source editing and orchestration.

This run closes the source-level rollback producer and synthetic lifecycle
proof. It does not replace Plan 08's required production deployment secrets,
attended OpenBao/recovery ceremonies, independent offsite target, or retained
production artifact root.

| Exact command | Exit | Summary / artifact |
| --- | ---: | --- |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-up --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root <r36-secrets> --report-file <r36-evidence>/up.json` | 0 | All 21 synthetic lifecycle phases passed. Up-proof SHA-256: `0b33de63e01e036e1823f73b4588343414c5b26d99c23271a38644ffb257cc5a`. |
| Proven Core execution of `/usr/local/bin/run-rollback-drill.sh --stack-run-proof-sha256 0b33de63... --report /tmp/rollback-drill-report.json`, followed by bounded `docker exec ... cat` export to `<r36-evidence>/rollback-drill-report.json` | 0 | `v2-029.rollback-drill.v1`; all eight exact checks passed. This includes exact non-empty V2-024 commerce preservation, due-worker rollback blocking, real processor recovery after the temporary recovery guard restore, independently budgeted final exact operator-guard restoration, and deadline-exhaustion regression coverage. Report SHA-256: `a07d454341ee9266df4e515e7678fca9504b44a405e29ae660e9e3afd8ec79f1`; mode `0600`. |
| `node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-down ... --remove-secrets --report-file <r36-evidence>/down.json` | 0 | Cleanup authority, stack stop, and secret removal all passed; no synthetic containers, networks, volumes, or r36 secret root remained. |
| `go test ./internal/uploadrollback ./cmd/upload-rollback-drill -count=1 -v` from `services/core` | 0 | Focused rollback producer/orchestration tests passed, including the 15 category/product/listing/stock/ledger mutation, missing-row, and extra-row cases. |
| `go test -p 16 ./... -count=1` from `services/core` | 0 | Every Core package passed or reported no test files. |
| `corepack pnpm repo:test:unit` | 0 | 568 passed, 0 failed, 1 intentional skip (569 total). |
| Plan 00 source-truth, DB migration, V2-029/V2-024/V2-050 API lint/drift/compat, V2-029 API generation, and V2-050 storefront usage gates | 0 | Every gate passed from the current completion tree. |
| `corepack pnpm repo:lint -- --spec V2-029 --report json` | 0 | Repository lint passed. |
| `corepack pnpm repo:typecheck --report json` | 0 | Repository typecheck passed. |
| `corepack pnpm repo:observability -- --spec V2-029 --report json` | 0 | All 53 observability checks passed. |
| Base and synthetic `verify-compose` commands from Plans 08/11 | 0 | Both Compose policy modes passed, including runtime environment and persistent compatibility-telemetry authority. |
| `corepack pnpm db:v2-029:sqlc:verify` | 0 | The four generated SQLC files matched. |
| `corepack pnpm repo:security -- --spec V2-029 --report json` with the worker's pinned scanner path | 0 | All 41 security checks passed with no failures or warnings. |
| `git diff --check` | 0 | No whitespace errors. |

External logs are retained on the worker snapshot under
`.cloud-evidence/rollback-r2/final2-*`, `final3-*`, `final4-*`, and `r36-*`; the bounded
current lifecycle reports are retained outside the repository under
`v2029-synthetic-evidence-r36`. Earlier r31/r34/r35 runs are superseded because
subsequent independent review changed the producer and its binary hash. The r33
startup interrupted by the worker's four-hour automatic stop was invalidated
and cleaned through the authoritative `test-down` path before r34/r35.

The current release command executes the rollback binary from the Core
container bound by `v2-029.stack-run-proof.v2`, re-verifies that container,
image, binary hash, and staging environment after execution, reads the bounded
report from Core's writable tmpfs with `docker exec ... cat`, writes the
external report exclusively with mode `0600`, and cleans the in-container
temporary report even when a semantic check fails. Docker's archive API cannot
copy files from this tmpfs; the prior `docker cp` implementation was therefore
rejected by live evidence and replaced.

## Independent Review Loop

- 2026-07-18 completion review: Luna and Terra independently re-reviewed the
  exact completion tree after the r36 run. Both found no material remaining
  source finding and returned `APPROVE_SLICE_SCOPE` /
  `BLOCK_NOT_PRODUCTION_READY`. The loop specifically closed producer/runtime
  provenance, staging persistent telemetry, exact non-vacuous catalog
  preservation, real-worker recovery, stale fences, tmpfs report export,
  safe-file CA loading, and independently budgeted operator-guard restoration.
- Observability spec review: `SPEC_COMPLIANT`; fake modules, shadowed imports, global/captured/escaped maps, inactive build files, unsafe labels, weak validators, and malformed analyzer input fail closed.
- Observability quality review: `QUALITY_APPROVED`; structured Linux/amd64 AST analysis, generic object-identity escape tracking, and cached cross-platform execution are maintainable and regression-covered.
- Security/privacy xhigh review: `REVIEW_CLEAN`; closed recursive schemas, duplicate-key rejection, all-file evidence scanning, CLI output authority, exact Gitleaks exception, safecast boundaries, and Gosec are clean for slice scope.
- Operational rollback xhigh review: `REVIEW_CLEAN`; emergency pause documentation now matches create/finalize-only pause semantics while preserving clean finalized recovery and fail-closed unsafe work.
- Immutable readiness review: `REVIEW_CLEAN`; exact Git-tree manifests, command evidence, target drift, atomic crash recovery, S1/S2/S3 lineage, protected independent review, default-branch signer identity, and attestation verification are adversarially covered.

## Superseded Pre-Amendment Blocker Record (Historical)

The bullets in this section record the original AWS/CloudFront-era review and
are not current V2-029 authority. The accepted provider-neutral self-hosted
amendment supersedes them. Current blockers are recorded only in Plan 00's
status ledger and Plan 13's verification record.

- No real AWS staging credentials/session, region, private versioned bucket, KMS key, workload IAM identity, CloudFront OAC evidence, or keyring secret-manager/rotation inventory was available.
- No private staging clamd address/deployment identity, sanitized production `clamconf`, resource settings, signature-owner/update proof, EICAR/limit-crossing/outage/cache-boundary artifacts, or license/security approval was available.
- No staging database URL or secure authenticated operator identity was available for capability/guard/support-bind provisioning evidence.
- The protected producer workflow `.github/workflows/v2-029-independent-review.yml` must first land unchanged on `main`, and GitHub environment `v2-029-independent-review` must be configured with at least one required reviewer. Until then Plan 09 cannot obtain trusted pre-S2 review authority.
- The historical inherited Gitleaks fixture findings are now resolved; the
  current worker run passed all 41 repository security checks.
- Therefore the three real staging smoke commands remain nonzero, Plan 09 cannot freeze S0 or run candidate pre-review, the production-ready checkbox remains unchecked, and PR #3 remains draft.

## Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
residual_blocker: Real deployment-owned staging evidence, attended OpenBao/recovery and independent offsite authority, the consolidated retained production artifact root, protected-main review producer bootstrap, and environment reviewer protection are unavailable.
```

Plan 08 task and acceptance boxes intentionally remain unchecked because its
plan explicitly requires all missing production evidence to leave the slice
blocked. The source and synthetic implementation is review-clean; this is not
production approval.

**Evidence/status commit:** `b77fbabef0dac5ebdc0c6b0a256de95fa4633a7a`.
