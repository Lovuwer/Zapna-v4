# V2-029 Plan 08 Verification

**Slice:** `V2-029-08-observability-privacy-rollback-evidence`

**Status:** Local implementation and slice review complete; production readiness blocked on external and inherited evidence.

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

## Independent Review Loop

- Observability spec review: `SPEC_COMPLIANT`; fake modules, shadowed imports, global/captured/escaped maps, inactive build files, unsafe labels, weak validators, and malformed analyzer input fail closed.
- Observability quality review: `QUALITY_APPROVED`; structured Linux/amd64 AST analysis, generic object-identity escape tracking, and cached cross-platform execution are maintainable and regression-covered.
- Security/privacy xhigh review: `REVIEW_CLEAN`; closed recursive schemas, duplicate-key rejection, all-file evidence scanning, CLI output authority, exact Gitleaks exception, safecast boundaries, and Gosec are clean for slice scope.
- Operational rollback xhigh review: `REVIEW_CLEAN`; emergency pause documentation now matches create/finalize-only pause semantics while preserving clean finalized recovery and fail-closed unsafe work.
- Immutable readiness review: `REVIEW_CLEAN`; exact Git-tree manifests, command evidence, target drift, atomic crash recovery, S1/S2/S3 lineage, protected independent review, default-branch signer identity, and attestation verification are adversarially covered.

## Blocking External Inputs

- No real AWS staging credentials/session, region, private versioned bucket, KMS key, workload IAM identity, CloudFront OAC evidence, or keyring secret-manager/rotation inventory was available.
- No private staging clamd address/deployment identity, sanitized production `clamconf`, resource settings, signature-owner/update proof, EICAR/limit-crossing/outage/cache-boundary artifacts, or license/security approval was available.
- No staging database URL or secure authenticated operator identity was available for capability/guard/support-bind provisioning evidence.
- The protected producer workflow `.github/workflows/v2-029-independent-review.yml` must first land unchanged on `main`, and GitHub environment `v2-029-independent-review` must be configured with at least one required reviewer. Until then Plan 09 cannot obtain trusted pre-S2 review authority.
- Repository-wide `repo:security` remains red on two inherited Gitleaks fixture findings outside V2-029.
- Therefore the three real staging smoke commands remain nonzero, Plan 09 cannot freeze S0 or run candidate pre-review, the production-ready checkbox remains unchecked, and PR #3 remains draft.

## Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
residual_blocker: Real staging/deployment evidence, protected-main review producer bootstrap, environment reviewer protection, and inherited Gitleaks cleanup are unavailable.
```

Plan 08 task and acceptance boxes intentionally remain unchecked because its plan explicitly requires all missing staging evidence to leave the slice blocked. Local implementation is review-clean; this is not production approval.

**Evidence/status commit:** `b77fbabef0dac5ebdc0c6b0a256de95fa4633a7a`.
