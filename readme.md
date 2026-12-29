# Zapna

**A supermarket-first commerce orchestration platform — built with strict multi-tenant PostgreSQL security, contract-first APIs, a tiered `.codex/` multi-agent engineering harness, and honest, verifiable engineering evidence.**

Zapna is a **software orchestrator**, not a seller of record or dark-store quick-commerce operator. Partner supermarkets remain the legal seller, inventory owner, invoice issuer, refund-liability owner, and direct recipient of customer funds (`CONTEXT.md`).

> **Note on Repository Structure:** This repository contains both the full-depth **v4 Go/PostgreSQL core & multi-app monorepo** (`services/core/`, `apps/`, `packages/`, `tools/`, `infra/`) and **`v5/`**, an isolated TypeScript product-first reboot (`Fastify` + `Next.js 15` + `Expo 54`) designed to validate the core supermarket commerce loop with minimal moving parts. Per `AGENTS.md` and `v5/AGENTS.md`, `v5/` intentionally does not depend on `services/core/`.

---

## Why This Repo Stands Out

- **Near 1:1 backend test density:** `services/core/` contains **438 production Go files (164,615 lines)** alongside **450 test Go files (161,293 lines)** — a **0.98× test-to-production ratio** spanning unit, RLS isolation, migration-authority, and concurrency integration suites.
- **Honest, tiered `.codex/` multi-agent harness:** Ships **5 role-scoped agent definitions** (`zapna-adjudicator`, `zapna-critical-reviewer`, `zapna-evidence-worker`, `zapna-implementer`, `zapna-reviewer`) with tiered model routing, strict `read-only` vs. `workspace-write` sandboxes, **4 custom engineering skills**, a **2-thread concurrency envelope**, and deterministic routing via `tools/repo-layout` (`repo:context`).
- **Untrusted-data-hardened AI boundary:** LLM integration (`services/core/internal/mapping/provider_gemini.go`) treats all uploaded spreadsheet content as untrusted data, disables HTTP redirects, pins the exact Vertex host, caps responses at 1 MiB, and enforces strict JSON schema output limited to *advisory* column mappings — AI never modifies source price, stock, GTIN, or commerce truth.
- **Cryptographically pinned DB authority:** `services/core/internal/databasemigrate/authority.go` (4,465 lines) enforces least-privilege PostgreSQL role separation, verifies SHA-256 inventories of database objects per migration head, and asserts exact RLS policy SQL expressions.
- **Defense-in-depth CI & security gates:** **11 SHA-pinned GitHub Actions workflows**, **19 required branch-protection status checks**, **9 pinned security scanners** (incl. `gitleaks`, `osv-scanner`, `syft` CycloneDX SBOM, `grype`, `gosec`, `actionlint`, `zizmor`), a **23-class PII artifact scrubber**, **14 Grafana dashboards**, and **60 Prometheus alert rules**.

---

## Honest Codebase Accounting

Automated line counts on large monorepos often inflate totals with lockfiles, OpenAPI JSON specs, logs, or binary assets. The figures below separate **hand-written source code** from generated contracts, documentation, evidence artifacts, lockfiles, and binaries (excluding `.git` and `node_modules`).

### High-Level Composition

| Category | Files | Total Lines | What It Includes |
| --- | ---: | ---: | --- |
| **Hand-written source** (incl. YAML/TOML/GoMod/Patch) | 2,341 | 737,348 | Code-only (excl. YAML/TOML/Patch/GoMod): **2,298 files / 735,127 lines** |
| **Generated / contract JSON** | 109 | 169,354 | OpenAPI v1 specs, compat baselines, schemas, manifests |
| **Documentation** (`.md` / `.mdx` / `.rst`) | 654 | 142,008 | `specs/` (legacy), `docs/`, `ops/`, `v5/docs/`, `.codex/`, root |
| **Evidence artifacts** | 588 | 123,694 | `docs/release/`, `infra/*evidence*`, `docs/agent-evidence/`, `artifacts/` |
| **Assets, logs & build outputs** | 595 | 107,764 | `.webp` product imagery, `.hbc` bundle, `.log`/`.out`/`.err`, `.xlsx`, `.otf`, `.png` |
| **Lockfiles** | 4 | 28,551 | `pnpm-lock.yaml` (root & `v5/`), `go.sum`, prototype lockfile |
| **Other & config JSON/files** | 233 | 22,243 | Non-contract JSON, `package.json`, `tsconfig*.json`, dotfiles |
| **Total extracted repository** | **4,524** | **1,330,962** | **87.09 MiB on disk** |

### Hand-Written Source by Language

| Language | Files | Total Lines | Notes |
| --- | ---: | ---: | --- |
| Go | 891 | 326,692 | 888 in `services/core/` (164,615 prod + 161,293 test) + 3 in `scripts/` |
| TypeScript | 713 | 224,029 | Includes generated OpenAPI client `core.ts` (27,378 nb lines each in root & `v5/`) |
| TSX / React | 377 | 77,510 | Expo/React Native mobile apps & Next.js 15 operator dashboards |
| JavaScript (`.js`/`.mjs`/`.cjs`) | 196 | 72,897 | Tooling, gate runners, tests, scripts |
| SQL | 101 | 26,942 | 91 Goose migrations + 10 `sqlc` query files |
| CSS | 6 | 4,954 | Operator dashboard & `v5/` prototype styles |
| YAML / TOML / Config | 42 | 2,214 | CI workflows, observability alerts, `.codex/` agent TOMLs, `go.mod`, patch |
| Python | 4 | 1,008 | Repository & verification tooling under `tools/` |
| PowerShell / Shell | 7 | 996 | Cloud worker runner & GCP deployment scripts |
| Dockerfile / HCL | 3 | 99 | Core & OpenBao production configs (additional Dockerfiles in `infra/*evidence*`) |

### Hand-Written Source by Directory

| Directory | Code-Only Files | Code-Only Lines | Primary Contents |
| --- | ---: | ---: | --- |
| `services/` | 989 | 352,850 | Go core service (`services/core/`) + 91 Goose migrations + 10 `sqlc` files |
| `v5/` | 606 | 162,818 | Isolated TypeScript reboot (`api`, `customer-app`, `operator-dashboard`, packages) |
| `scripts/` | 87 | 84,665 | API/Expo gates, launch & verification scripts |
| `apps/` | 501 | 74,435 | 4 active apps (`customer-app`, `operator-dashboard`, `picker-app`, `rider-app`) + 4 thin stubs |
| `packages/` | 18 | 31,134 | OpenAPI client & contract helpers (`api-client-ts` dominates via generated `core.ts`) |
| `tools/` | 92 | 28,607 | 9 internal engineering, gate, capsule, routing, and deploy CLI tools |
| `infra/` | 3 | 171 | Plus 8 YAML files (852 lines), OpenBao HCL, Caddy, Grafana & Prometheus configs |

### Automated Test Suite Summary

| Suite | Test Files | Total Test Lines | Share of Codebase |
| --- | ---: | ---: | --- |
| **Go (`*_test.go`)** | 451 | 161,633 | `services/`: 450 files (161,293 lines) · `scripts/`: 1 file |
| **TypeScript / JavaScript (`*.test.*`, `*.spec.*`)** | 382 | 110,319 | `v5/`: 182 · `apps/`: 137 · `scripts/`: 33 · `tools/`: 22 · `packages/`: 5 · `infra/`: 3 |
| **Combined Total** | **833** | **271,952** | **~37.0% of all code-only LOC** |

---

## Architecture Overview

Zapna is organized as a pnpm workspace (`pnpm@10.12.1`, Node `22.16.0`) alongside a standalone Go `1.26.4` module (`github.com/zapna/core`) and an isolated `v5/` workspace.

### 1. Core Backend (`services/core/` — Go 1.26.4)

- **Scale:** 11 `cmd/*` binaries, 50 `internal/*` packages (41 top-level domain directories), 21 direct + 46 indirect Go dependencies (`go.mod`), 91 Goose SQL migrations (`88` Up+Down, `3` Up-only), and 10 `sqlc` query inputs.
- **Key libraries:** `chi/v5`, `huma/v2` (OpenAPI), `pgx/v5`, `goose/v3`, `river` + `riverpgxv5`, `aws-sdk-go-v2/service/s3`, `go-jose/v4`, `excelize/v2`, `nyaruka/phonenumbers`, and OpenTelemetry (`otel`, `metric`, `sdk`).
- **Core domains (by combined prod + test LOC):**

| Domain Package | Prod / Test Files | Prod / Test LOC | Responsibility |
| --- | ---: | ---: | --- |
| `internal/authstepup` | 61 / 73 | 23,726 / 25,989 | OTP, step-up challenge/proof verification, device binding, two-person approval store, support recovery |
| `internal/db` | 21 / 32 | 19,122 / 15,839 | PostgreSQL pool/tx helpers and `sqlc`-generated query packages (`v2024sqlc`, `v2029sqlc`, `v2035sqlc`) |
| `internal/uploads` | 47 / 51 | 13,806 / 15,183 | Upload lifecycle, S3 storage, storage bootstrap, recovery exports |
| `internal/catalog` | 23 / 20 | 11,178 / 9,390 | Canonical product/variant model, store listings, taxonomy validation |
| `internal/catalogimport` | 32 / 33 | 10,573 / 9,577 | Deterministic import apply outcomes, approval evidence, publish ledger |
| `internal/apiversioning` | 26 / 25 | 8,904 / 6,093 | `/v1` route registry, deprecation & compatibility telemetry, admin handlers |
| `internal/api` | 9 / 17 | 9,511 / 4,430 | `huma/v2` OpenAPI generation, route records, validation diagnostics |
| `internal/mapping` | 23 / 17 | 6,891 / 6,137 | Mapping profiles and advisory Gemini column-mapping provider (`provider_gemini.go`) |
| `internal/importparser` | 24 / 20 | 5,942 / 6,093 | CSV/XLSX (`excelize/v2`) parsing, staged rows, River transactional enqueue |
| `internal/httpserver` | 4 / 13 | 5,231 / 6,840 | HTTP server wiring, middleware, security & rate-limit guards |
| `internal/databasemigrate` | 4 / 4 | 5,044 / 6,077 | Goose migration runner and cryptographic DB authority verifier |
| `internal/fulfilmentwindows` | 5 / 6 | 2,849 / 5,632 | Delivery/pickup window capacity accounting |
| `internal/owneronboarding` | 6 / 7 | 3,087 / 4,222 | Owner bootstrap and store onboarding workflows |
| `internal/orderroot` & `orderlifecycle` | 25 / 26 | 5,105 / 7,101 | Order aggregate root, lifecycle state machine, cancellation decisions |
| `internal/jobs` | 27 / 7 | 3,622 / 2,774 | River background workers (`import_parse.go`, `mapping.go`) |
| `internal/storepayments` | 10 / 7 | 1,956 / 2,414 | Razorpay provider configs, payment attempts, `store_payment_fact_outbox` |

Additional focused packages: `commercialconfig`, `sourcetruth`, `serviceability`, `observability`, `idempotency`, `idempotencykey`, `webhooks`, `uploadrollback`, `uploadrc`, `uploadcontract`, `authz`, `staffprovisioning`, `audit`, `transporttls`, `ratelimit`, `safecast`, `pagination`, `serviceauth`, `safefile`, `tenantscope`, `domainvalidation`, `actorref`, `buildinfo`, and `testsupport`.

- **Verified backend invariants (static grep across prod Go + SQL):**
  - **Multi-tenant RLS & session scoping:** 37 files define `ENABLE ROW LEVEL SECURITY` / `CREATE POLICY`; 62 files use `set_config` / `current_setting` (`app.tenant_id`).
  - **Concurrency & locking:** 48 files use `FOR UPDATE` / `SKIP LOCKED`; 20 files use `pg_advisory_lock` / `pg_advisory_xact_lock`.
  - **Idempotency & integrity:** 53 files enforce `Idempotency-Key`; 17 files verify HMAC/SHA-256 (`hmac.New` / `hmac.Equal`).
  - **Transactional async work:** `internal/importparser/enqueue_river.go` (67 lines) enqueues River jobs inside the caller's `pgx.Tx` with zero ambient authority (no tenant, storage, or raw-byte privileges in the payload — workers must re-hydrate from Postgres).
- **11 CLI / Server Entry Points (`services/core/cmd/`):**
  `core`, `core-db-authority`, `core-migrate`, `owner-invite`, `staff-provision`, `upload-access-provision`, `upload-cache-candidate`, `upload-recovery`, `upload-rollback-drill`, `upload-storage-provision`, `upload-variant-activate`.

---

### 2. Frontend Applications (`apps/`)

All active mobile apps standardize on **Expo `54.0.36`**, **React Native `0.81.5`**, **React `19.1.0`**, **Expo Router `6.0.24`**, and **TypeScript `5.9.3`**. Web dashboards use **Next.js `15.5.21`**, **React `19.1.0`**, **TanStack Query `5.80.7`**, **Vitest `3.2.7`**, **Playwright `1.55.1`**, and **`@axe-core/playwright` `4.10.2`**.

| App | Status | Stack | Prod TS/TSX LOC | Test Files / LOC | Highlights |
| --- | --- | --- | ---: | ---: | --- |
| `apps/customer-app` | Active | Expo 54 / RN 0.81 / NativeWind 4 / Zustand 5 / FlashList 2 | 41,507 | 110 / 11,854 | Full storefront routes (`(tabs)`, `category/[id]`, `search`, `cart`, `payment`, `order/[id]`, `onboarding/*`), WCAG-checked tokens (`src/theme/tokens.ts`) |
| `apps/operator-dashboard` | Active | Next.js 15.5 / React 19 / Vitest / Playwright / axe-core | 6,720 | 23 / 3,967 | Catalog, imports control room, orders, settings, sign-in routes |
| `apps/picker-app` | Active | Expo 54 / RN 0.81 / `expo-secure-store` 15 | 1,712 | 3 / 382 | Phone-code auth, secure storage, fulfilment workflow; explicitly blocks offline high-risk mutations |
| `apps/rider-app` | Active | Expo 54 / RN 0.81 / `expo-secure-store` 15 | 1,692 | 3 / 406 | Phone-code auth, secure storage, delivery workflow; enforces fresh online challenge & cache expiry |
| `apps/customer-web` | Stub | TypeScript | 241 | 1 / 74 | API client wrapper + step-up auth state machine (`V2-001-03 Web` deferred) |
| `apps/owner-portal` | Stub | TypeScript | 202 | 1 / 60 | API client wrapper + step-up auth state machine (`V2-001-03 Web` deferred) |
| `apps/admin-dashboard` | Stub | TypeScript | 4 | 0 / 0 | Scaffolded API client wrapper only |
| `apps/onboarding-wizard` | Stub | TypeScript | 4 | 0 / 0 | Scaffolded API client wrapper only |

*Note:* Raw line counts for `apps/customer-app` look much larger if binary `.webp` assets (58,804 lines) and `products.json` fixtures (2,716 lines) aren't excluded. The table above reports **hand-authored TS/TSX only**.

---

### 3. Shared Packages (`packages/`)

| Package | Purpose | Status & Notable Details |
| --- | --- | --- |
| `@zapna/api-client-ts` | Typed OpenAPI fetch client + mobile auth/storage helpers | `openapi-fetch` `0.13.7` + `openapi-typescript` `7.8.0`; ~2,301 hand-authored TS lines + generated `src/generated/core.ts` (27,378 nb lines); 5 test files |
| `@zapna/api-contracts` | Canonical OpenAPI specs, compat baselines & fixtures | **156,403 nb lines of JSON** (`core-service.v1.openapi.json`, `core.v1.json`, `storefront-api.v1.openapi.json`, compat baselines) |
| `@zapna/release-manifest-schema` | JSON Schemas for CI evidence, gates, waivers & release manifests | 7 schemas, 4 valid examples, 2 invalid fixtures (444 nb lines) |
| `@zapna/tsconfig` | Shared base TypeScript config | `base.json` (29 nb lines) |
| `design-tokens`, `eslint-config-zapna`, `feature-flags-ts`, `test-utils`, `ui-rn`, `ui-web` | Reserved workspace packages | **Placeholders** (`package.json` only, 13 lines each; deferred to `V2-001-03`). Active tokens currently live in `apps/customer-app/src/theme/tokens.ts`. |

---

### 4. The `v5/` Product-First Reboot

`v5/` is an isolated pnpm workspace (0 references to `services/core/`) focused on proving the end-to-end supermarket loop cleanly: **catalog import → enrichment → review → publish → customer browse → cart → COD order → fulfilment → stock reconciliation**.

| `v5/` Workspace | Stack | Prod TS/TSX LOC | Test Files / LOC | Notes |
| --- | --- | ---: | ---: | --- |
| `v5/apps/api` | Fastify `5.12`, `postgres` `3.4.9`, `exceljs` `4.4.0` | 17,422 | 22 / 17,016 | Catalog enrichment, import snapshot, mapping profile, publication, Open Food Facts SQLite reference index |
| `v5/apps/customer-app` | Expo 54 / RN 0.81 / React 19 | 41,610 | 114 / 13,188 | Forked storefront with 21 diff entries and 4 new adoption behavior tests |
| `v5/apps/operator-dashboard` | Next.js 15.5 / `@base-ui/react` / `motion` / axe-core | 19,318 | 45 / 9,556 | 16 Next.js BFF API routes; note legacy `prototype/` folder still remains on disk |
| `v5/packages/api-client-ts` | `openapi-fetch` `0.13.7` | 2,503 (hand) | 5 / 1,006 | Adds `catalog.v1.openapi.json` (140L) & generated `catalog.ts` (199L) with drift check |

---

## Notable Engineering Highlights

1. **Cryptographically Pinned Migration Authority** (`services/core/internal/databasemigrate/authority.go`, 4,465 lines) — Separates PostgreSQL roles (`zapna_core_owner`, `zapna_core_migrator`, `zapna_core_runtime`, `zapna_import_parser_raw_executor`, `zapna_import_parser_maintenance`), verifies SHA-256 hashes of function/relation/dependency inventories at cutover heads, and validates exact RLS policy expressions. Tested by `authority_integration_test.go` (3,323 lines) and `authority_test.go` (2,064 lines).
2. **Untrusted-Data-Hardened LLM Boundary** (`services/core/internal/mapping/provider_gemini.go`, 257 lines) — Disables HTTP redirects (`http.ErrUseLastResponse`), pins `aiplatform.googleapis.com`, enforces a model allow-list, limits responses to 1 MiB (`io.LimitReader`), and restricts output via strict JSON `responseSchema` to advisory `column_mapping` suggestions only.
3. **Database-Enforced Two-Person Approval & Step-Up Auth** (`services/core/internal/authstepup/two_person_store.go`, 1,158 lines) — Serializes concurrent approvals via advisory locks, binds step-up JTI hashes to target hashes, validates capability grants against a DB action registry, expires stale records inside transactions, and records audit events atomically.
4. **Zero-Ambient-Authority Transactional Job Enqueue** (`services/core/internal/importparser/enqueue_river.go`, 67 lines) — Enqueues `import_parser_parse_run` inside the caller's `pgx.Tx` carrying only minimal IDs/references — forcing workers to re-hydrate tenant, storage, and byte authority strictly from PostgreSQL.
5. **High-Signal Integration Test Suites** — Standouts include `internal/httpserver/server_test.go` (4,851 lines), `internal/databasemigrate/authority_integration_test.go` (3,323 lines), `internal/db/rls_integration_test.go` (2,780 lines), `internal/owneronboarding/postgres_store_integration_test.go` (2,294 lines), and `internal/db/v2_068_stock_rebase_concurrency_integration_test.go` (2,249 lines).

---

## Tiered Multi-Agent Engineering Harness (`.codex/`)

Zapna treats AI-assisted development as a disciplined, auditable engineering system rather than ad-hoc prompting. `.codex/config.toml` caps concurrency at `max_concurrent_threads_per_session = 2` and pairs **5 role-scoped agent TOMLs** with **4 custom skills** and deterministic CLI routing:

### Agent Definitions (`.codex/agents/`)

| Agent | Model | Sandbox | Role |
| --- | --- | --- | --- |
| `zapna-adjudicator` | `gpt-5.6-sol` | `read-only` | Rare architecture dispute adjudication & production-readiness evidence review (cannot approve human release) |
| `zapna-critical-reviewer` | `gpt-5.6-sol` (`high`) | `read-only` | Audits high-risk diffs: auth, tenant isolation, money, PII, migrations, transactions, rollback |
| `zapna-implementer` | `gpt-5.6-terra` | `workspace-write` | Executes bounded task briefs; halts if `repo:context` reports `stalled`, `blocked`, or `authority_gap` |
| `zapna-reviewer` | `gpt-5.6-terra` (`high`) | `read-only` | Standard diff review for correctness, reuse, and test gaps; refuses broad review before journey is green |
| `zapna-evidence-worker` | `gpt-5.6-luna` | `read-only` | Low-cost extraction, repo mapping, log triage, and focused evidence collection (no child spawning) |

### Custom Skills (`.codex/skills/`)

- **`zapna-module-discovery`** — Routes every non-trivial task through `pnpm repo:context --intent "<task>" --mode plan|implement|review`, returning authoritative specs, module ownership, model route, required skills, and focused checks.
- **`zapna-vertical-integration`** — Proves cross-module workflows as candidate-bound vertical slices bound to commit SHAs, runtime digests, migration heads, and terminal conditions (`docs/agent-evidence/integration-journeys/`).
- **`zapna-slice-review-verdict`** — Separates blockers into `slice_owned`, `inherited_global`, `external_evidence`, and `future_full_spec_gate`, emitting structured verdicts distinct from human release approval.
- **`zapna-cloud-worker`** — Submits durable async builds, tests, migrations, and security scans to an isolated GCP worker, returning mode-0600 command files and `receipt.json` provenance (tree SHA, command digest, exit code, stdout/stderr hashes).

---

## CI/CD, Security, Tooling & Observability

### GitHub Actions & Branch Protection (`.github/`)
- **11 SHA-pinned workflows:** `repo-baseline.yml`, `v5-check.yml`, `v5-self-hosted.yml`, `issue-96-verification.yml`, `mobile-release.yml`, `demo-android-apk.yml`, `production-android.yml`, `production-images.yml`, `release-dry-run.yml`, `release-audit.yml`, and `v2-029-independent-review.yml`.
- **19 required status checks** in `.github/rulesets/v2-001-branch-protection.json` (with `bypass_actors: []`, code-owner review, and stale-review dismissal): `repo-layout`, `repo-catalog-validate`, `repo-context-eval`, `repo-format`, `repo-lint`, `repo-typecheck`, `repo-test-unit`, `repo-test-integration`, `api-lint`, `api-check-drift`, `api-compat`, `db-migration-check`, `repo-security`, `repo-spec`, `repo-docs`, `repo-expo`, `repo-build`, `repo-observability`, `repo-release-dry-run`.

### Security Posture (`security/`)
- **9 pinned scanners (`security/scanner-policy.json`):** `gitleaks@8.27.2`, `osv-scanner@2.3.0`, `pnpm-audit@11.4.0`, local `license-policy` (denies AGPL/SSPL), `syft@1.42.3` (CycloneDX JSON SBOM), `grype@0.109.1` (`fail-on-severity: high`), `gosec@2.27.1`, `actionlint@1.7.12`, and `zizmor@1.25.2`.
- **Zero active suppressions:** All 5 suppression ledgers (`gitleaks`, `grype`, `license`, `osv`, `pnpm-audit`) currently have `suppressions: []`.
- **PII / secret redaction:** `security/artifact-scrubbers.yml` scrubs 23 sensitive field classes (`customer_phone`, `merchant_pan`, `merchant_gstin`, `merchant_bank_account`, `merchant_ifsc`, tokens, keys, precise location, `device_id`, `push_token`) to `[REDACTED]`.

### Production Infra & Observability (`infra/`, `ops/`)
- **Single-VM Production (`infra/zapna-production/`):** Digest-pinned images with `--no-build`; only **Caddy `2.10.2-alpine`** exposes ports 80/443. PostgreSQL, Kratos admin, OpenBao, SeaweedFS, ClamAV, Docker, and Core internal listeners stay off host ports.
- **14 Grafana dashboards** (`infra/observability/*.grafana.json`) covering API versioning, auth step-up, import parser, mobile release, release candidates, storefront health/idempotency/rate limits/tenant isolation/webhooks, and uploads.
- **60 Prometheus alert rules** across 6 YAML files (upload service: 25, auth step-up: 11, API versioning: 9, import parser: 7, storefront API: 7, repo release: 1).
- **Operational runbooks:** 6 under `ops/runbooks/` plus 9 Markdown guides under `docs/runbooks/`.

### Internal Engineering Tooling (`tools/` — 9 packages)

| Tool | Src / Test LOC | Purpose |
| --- | ---: | --- |
| `tools/phase1-golden` | 5,670 / 2,593 | 16-stage Phase 1 golden run orchestrator, unit-test runner, `verify:fast` |
| `tools/execution-capsules` | 4,637 / 2,021 | Capsule readiness, run state, spec-ready checks, durable worker jobs, journeys |
| `tools/gate-runner` | 3,812 / 1,856 | Static gates (`repo:spec`, `repo:docs`, `flags:contract`, `tokens:check-drift`), security & SQL contract gates |
| `tools/repo-layout` | 2,630 / 1,634 | Repo lint, capability catalog, `repo:context` agent-routing engine |
| `tools/zapna-deploy` | 2,085 / 842 | Production VM CLI (`deploy`, `status`, `invite-owner`, `backup`, `restore`) & GCP provisioners |
| `tools/storefront-api-usage` | 387 / 404 | Audits storefront API usage across apps and packages |
| `tools/repo-toolchain` | 274 / 91 | Verifies pinned toolchain and runs workspace typecheck |
| `tools/affected-change-matrix` | 132 / 106 | Computes affected modules/checks matrix from git diffs |
| `tools/github-rulesets-verify` | 55 / 0 | Verifies branch-protection ruleset compliance |

---

## Specifications, ADRs & Current Status

- **Current specs (`docs/specs/`):** 51 entries (49 `.md`, incl. active `V2-*` up to `V2-075` and `V5-001`–`V5-004`).
- **Legacy specs (root `specs/`):** 95 files (72,526 lines, `V2-001`–`V2-066` plus 28 baseline/registry docs), preserved for history and explicitly superseded by `docs/specs/`.
- **Architecture Decision Records (`docs/adr/`):** 5 ADRs (`0001` direct-merchant model, `0002` global catalog / store-private commerce, `0003` products with variants, `0004` AI assists learning, not commerce truth, `0005` import source evidence inside `v5/`).
- **Phase 1 Golden Run Status (`progress.md`, `2026-08-17T02:09:43Z`):**
  - Run `phase1-20260817020534201-91651df1` (`production`, `full` catalog, `api-only`)
  - Stage 1 (`Deployment and runtime identity`): **passed** (3 attempts)
  - Stages 2–16 (owner bootstrap through customer delivered status & stock readback): **pending**
- **`v5/` Operator Flow Status (`v5/docs/ISSUE_81_IMPLEMENTATION_STATUS.md`):** Documents completion of the `V5-003` `/operator/imports` flow migration with passing reported unit, mapping API, Playwright, and axe-core checks (15 Postgres-env-gated tests skipped when unconfigured).

---

## Quick Start & Verification Commands

### Prerequisites
- **Node.js:** `22.16.0` (`.node-version`)
- **pnpm:** `10.12.1` (`corepack enable`)
- **Go:** `1.26.4` (`.go-version`) for `services/core/`
- **PostgreSQL:** `16.8` (root CI baseline) / `17` (`v5/` CI workflow)

### Common Commands

```bash
# Install root workspace dependencies
corepack pnpm install

# Fast baseline verification, linting & typechecking
corepack pnpm verify:fast
corepack pnpm repo:lint
corepack pnpm repo:typecheck
corepack pnpm repo:test:unit

# OpenAPI contract & drift checks
corepack pnpm api:lint
corepack pnpm api:check-drift
corepack pnpm api:compat

# Go core tests (run inside services/core/)
cd services/core && go test ./...

# v5/ isolated workspace checks
cd v5 && corepack pnpm install && corepack pnpm check
```

---

## Roadmap & Open-Source Hygiene

Known items tracked for ongoing hardening before broader open-source adoption:
- Complete **Stages 2–16** of the Phase 1 Golden Run (`progress.md`).
- Implement deferred web stubs (`admin-dashboard`, `onboarding-wizard`, `customer-web`, `owner-portal`) and shared packages (`design-tokens`, `ui-web`, `ui-rn`, `eslint-config-zapna`, `feature-flags-ts`, `test-utils`).
- Add root `-- +goose Down` rollbacks to the 3 Up-only migrations (`202607100029`, `202607100030`, `202607190050`).
- Resolve the pending CI runner image digest in `.github/ci/runner-images.lock.json`.
- Add standard community files (`LICENSE`, `CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`) and trim committed build/evidence outputs (`apps/picker-app/dist/`, `docs/release/production-readiness/`).

---

*Built by [@Lovuwer](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FLovuwer).*
