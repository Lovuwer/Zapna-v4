# Zapna

**Open-source commerce orchestration for independent local supermarkets — so neighborhood stores can sell online without handing their customers, margins, or inventory to quick-commerce aggregators.**

> **Project Status & How It Was Built:** Zapna is an **incomplete build whose development is currently paused due to lack of funding**. It was engineered from the ground up using **two \$200 Codex subscriptions and one Claude subscription**, orchestrated through a custom multi-agent harness (`.codex/`), written specifications, and automated verification gates. Because sustaining the compute, cloud infrastructure, and agent subscriptions out of pocket was no longer viable without external backing, active commits stopped several months ago — which is why many files and the remaining Phase 1 verification stages have not been updated recently.

---

## The Problem

Independent supermarkets already have real inventory, loyal neighborhood customers, and working in-store billing/POS systems. Yet when they try to go online, they usually hit two bad options:

1. **Aggregator & quick-commerce lock-in:** Third-party delivery platforms take steep commissions, own the customer relationship, act as the seller of record, and compete against local stores with dark stores.
2. **Painful catalog & operations setup:** Most local supermarkets run on messy POS/billing exports (CSV/XLSX spreadsheets with inconsistent column names, missing product data, and store-local SKUs). Turning those spreadsheets into a clean, searchable online storefront — and coordinating picking, delivery, and stock updates — is too expensive and complex for a single store to build alone.

**Zapna solves this by acting purely as a software orchestrator.** The supermarket stays the legal seller, inventory owner, invoice issuer, refund owner, and direct recipient of customer funds (`CONTEXT.md`). Zapna provides the software rails to ingest their catalog, assist with column mapping, take orders, and coordinate in-store picking and local delivery.

---

## Who It Is For

Zapna is built around the real people who run and shop at a neighborhood supermarket:

- **Store Owners** — Configure their store, outlet, payment setup, and staff without giving up ownership of their business or customer funds.
- **Store Operators** — Upload raw CSV/XLSX catalog exports from existing billing software, review AI-suggested column mappings (where AI is strictly advisory and can never alter price, stock, or GTIN), publish products, and monitor incoming orders.
- **In-Store Pickers** — Receive assigned orders on a mobile app, pick items off the shelves, and hand off packed orders.
- **Delivery Riders** — Handle local delivery runs and confirm handoff to the customer.
- **Local Customers** — Browse their neighborhood supermarket's real catalog on mobile, place orders (starting with Cash on Delivery and direct merchant payments), and track delivery.

---

## How It Works (The Core Loop)

At its heart, Zapna turns a supermarket's existing inventory file into a live ordering and delivery loop:

1. **Upload & Parse:** An operator uploads a CSV or Excel (`.xlsx`) export from the store's POS/billing system.
2. **AI-Assisted Mapping (Advisory Only):** An LLM suggests how messy spreadsheet columns map to Zapna's catalog schema. All spreadsheet cells are treated as untrusted input, and AI is strictly forbidden from altering prices, stock counts, item codes, or GTINs.
3. **Human Review & Publish:** The operator approves the mapping and publishes clean store listings.
4. **Customer Browse & Order:** Customers browse the store on mobile, add items to cart, and place an order.
5. **Fulfilment & Stock Readback:** Pickers pack the order, riders deliver it, and inventory reconciles back to the store.

---

## Built With Codex (And Why This Repo Exists)

This repository is also a live stress-test of **how far disciplined, spec-driven agentic engineering can go** on a budget of **two \$200 Codex subscriptions and one Claude subscription** — without a full engineering team.

Rather than ad-hoc prompting, the repo enforces structure so AI agents behave like a real engineering org:

- **Two tracks in one repo:**
  - **v4 Core & Monorepo (`services/core/`, `apps/`, `packages/`, `tools/`, `infra/`):** A full-depth Go + PostgreSQL + Expo + Next.js system built to test strict multi-tenant security, cryptographic migration authority, step-up auth, and production-grade CI/CD.
  - **`v5/` (Product-First Reboot):** A deliberately isolated TypeScript reboot (`Fastify` + `Next.js 15` + `Expo 54`, zero dependency on `services/core/`) focused on getting the end-to-end supermarket loop working end-to-end with minimal moving parts.
- **Tiered `.codex/` Multi-Agent Harness:** `.codex/config.toml` caps concurrency at `max_concurrent_threads_per_session = 2` and separates **5 role-scoped agents** with explicit `read-only` vs. `workspace-write` sandboxes:
  - `zapna-implementer` (`gpt-5.6-terra`, `workspace-write`) — Builds bounded tasks and halts automatically on blockers or missing authority.
  - `zapna-reviewer` (`gpt-5.6-terra`, `read-only`) — Reviews diffs for correctness and test gaps only after the bound vertical slice is green.
  - `zapna-critical-reviewer` (`gpt-5.6-sol`, `read-only`) — Audits high-risk changes (auth, tenant isolation, money, PII, migrations, rollback).
  - `zapna-adjudicator` (`gpt-5.6-sol`, `read-only`) — Resolves architecture disputes and reviews evidence (never allowed to approve human release).
  - `zapna-evidence-worker` (`gpt-5.6-luna`, `read-only`) — Cheap extraction, log triage, and repo mapping.
- **4 Custom Codex Skills (`.codex/skills/`):** `zapna-module-discovery` (deterministic routing via `pnpm repo:context`), `zapna-vertical-integration` (candidate-bound vertical slice proofs), `zapna-slice-review-verdict` (structured blocker classification), and `zapna-cloud-worker` (async GCP build/test execution with cryptographic `receipt.json` provenance).

---

## Honest Codebase Numbers

Large repos often inflate line counts with lockfiles, OpenAPI JSON specs, logs, or binary assets. Below is the **exact, verified accounting** separating hand-written source code from everything else (excluding `.git` and `node_modules`).

### High-Level Breakdown

| Category | Files | Total Lines | What It Includes |
| --- | ---: | ---: | --- |
| **Hand-written source code** | 2,298 | **735,127** | Go, TypeScript, TSX, JavaScript, SQL, CSS, Python, Shell, PowerShell, Dockerfile, HCL (737,348 lines incl. YAML/TOML/GoMod/Patch) |
| **Automated tests** *(subset of source above)* | 833 | **271,952** | **~37.0% of all code-only LOC** (451 Go test files + 382 TS/JS test files) |
| **Generated / contract JSON** | 109 | 169,354 | OpenAPI v1 specs, compatibility baselines, schemas, manifests |
| **Specs & documentation** | 654 | 142,008 | `docs/specs/` (current), `specs/` (legacy), ADRs, runbooks, plans |
| **Evidence artifacts** | 588 | 123,694 | `docs/release/`, `infra/*evidence*`, `docs/agent-evidence/`, `artifacts/` |
| **Assets, logs & build outputs** | 595 | 107,764 | `.webp` imagery, `.hbc` bundle, `.log`/`.out`/`.err`, `.xlsx`, fonts |
| **Lockfiles & config JSON** | 237 | 50,794 | `pnpm-lock.yaml`, `go.sum`, `package.json`, `tsconfig*.json`, dotfiles |
| **Total extracted repository** | **4,524** | **1,330,962** | **87.09 MiB on disk** |

### Hand-Written Source by Language

| Language | Files | Total Lines | Where It Lives |
| --- | ---: | ---: | --- |
| Go | 891 | 326,692 | `services/core/` (438 prod files / 164,615 lines + 450 test files / 161,293 lines — **0.98× test-to-prod ratio**) + 3 files in `scripts/` |
| TypeScript | 713 | 224,029 | Apps, `v5/` Fastify API, scripts, and OpenAPI client (`core.ts` generated client accounts for 27,378 nb lines each in root & `v5/`) |
| TSX / React | 377 | 77,510 | Expo 54 / React Native 0.81 mobile apps & Next.js 15 operator dashboards |
| JavaScript (`.js`/`.mjs`/`.cjs`) | 196 | 72,897 | Gate runners, capsule tooling, routing CLI, unit tests |
| SQL | 101 | 26,942 | 91 Goose migrations (`88` Up+Down, `3` Up-only) + 10 `sqlc` query files |
| CSS | 6 | 4,954 | Operator dashboard & `v5/` prototype stylesheets |
| Python / Shell / PowerShell / HCL / Dockerfile | 14 | 2,103 | Deployment CLI, cloud worker runner, OpenBao & container configs |

### Hand-Written Source by Directory

| Directory | Code-Only Files | Code-Only Lines | Role |
| --- | ---: | ---: | --- |
| `services/` | 989 | 352,850 | Go `1.26.4` core backend (`11` `cmd/*` binaries, `50` `internal/*` packages, `91` SQL migrations) |
| `v5/` | 606 | 162,818 | Isolated TypeScript reboot (`api`, `customer-app`, `operator-dashboard`, packages) |
| `scripts/` | 87 | 84,665 | API/Expo verification gates and launch scripts |
| `apps/` | 501 | 74,435 | 4 active apps (`customer-app`, `operator-dashboard`, `picker-app`, `rider-app`) + 4 thin stubs |
| `packages/` | 18 | 31,134 | Typed OpenAPI client (`@zapna/api-client-ts`), contracts, release schemas |
| `tools/` | 92 | 28,607 | 9 custom engineering CLIs (`phase1-golden`, `execution-capsules`, `gate-runner`, `repo-layout`, `zapna-deploy`, etc.) |
| `infra/` | 3 | 171 | Plus 8 YAML files (852 lines), Caddy/OpenBao production configs, 14 Grafana dashboards, 60 Prometheus alerts |

---

## Apps & Components at a Glance

### Active Applications (`apps/` & `v5/apps/`)

| App | Stack | Prod TS/TSX LOC | Tests (Files / LOC) | What's Built |
| --- | --- | ---: | ---: | --- |
| `apps/customer-app` | Expo 54 / RN 0.81 / React 19 / NativeWind 4 / Zustand 5 | 41,507 | 110 / 11,854 | Full customer storefront (`(tabs)`, categories, search, cart, payment, order tracking, onboarding) |
| `apps/operator-dashboard` | Next.js 15.5 / React 19 / Vitest / Playwright / axe-core | 6,720 | 23 / 3,967 | Catalog, imports control room, orders, settings, sign-in |
| `apps/picker-app` | Expo 54 / RN 0.81 / `expo-secure-store` 15 | 1,712 | 3 / 382 | Secure phone-code auth & picking workflow (blocks offline high-risk mutations) |
| `apps/rider-app` | Expo 54 / RN 0.81 / `expo-secure-store` 15 | 1,692 | 3 / 406 | Secure phone-code auth & delivery workflow (enforces fresh online challenge) |
| `v5/apps/api` | Fastify 5.12 / `postgres` / `exceljs` | 17,422 | 22 / 17,016 | Isolated v5 catalog import, enrichment, mapping, publication & Open Food Facts SQLite index |
| `v5/apps/operator-dashboard` | Next.js 15.5 / `@base-ui/react` / `motion` / axe-core | 19,318 | 45 / 9,556 | Updated operator catalog & imports flow with 16 Next.js BFF routes |
| `v5/apps/customer-app` | Expo 54 / RN 0.81 / React 19 | 41,610 | 114 / 13,188 | Forked storefront wired to v5 catalog contracts |

*Scaffolded stubs (not yet implemented):* `apps/customer-web` (241 LOC), `apps/owner-portal` (202 LOC), `apps/admin-dashboard` (4 LOC), `apps/onboarding-wizard` (4 LOC), plus 6 reserved workspace packages (`design-tokens`, `ui-web`, `ui-rn`, `eslint-config-zapna`, `feature-flags-ts`, `test-utils`).

---

## Key Engineering & Security Highlights

For reviewers inspecting code quality beneath the product story:

- **Hardened AI-to-Commerce Boundary** (`services/core/internal/mapping/provider_gemini.go`, 257 lines) — Treats uploaded spreadsheets as untrusted input, disables HTTP redirects, pins the exact endpoint host, caps responses at 1 MiB, and restricts output via strict JSON schema to advisory column mappings only.
- **Cryptographically Pinned Database Authority** (`services/core/internal/databasemigrate/authority.go`, 4,465 lines) — Enforces least-privilege PostgreSQL roles, verifies SHA-256 inventories of DB objects per migration head, and asserts exact Row-Level Security (`app.tenant_id`) policy expressions. Backed by 5,387 lines of unit and integration tests.
- **Multi-Tenant Isolation & Concurrency Safety** — 37 prod/SQL files enforce PostgreSQL RLS policies, 48 use `FOR UPDATE` / `SKIP LOCKED`, 20 use advisory locks, 53 enforce `Idempotency-Key`, and 17 verify HMAC signatures.
- **Two-Person Step-Up Approvals** (`services/core/internal/authstepup/two_person_store.go`, 1,158 lines) — Serializes sensitive approvals via advisory locks, binds step-up JTI hashes to targets, and writes atomic security audit events.
- **Zero-Ambient-Authority Background Jobs** (`services/core/internal/importparser/enqueue_river.go`, 67 lines) — Enqueues River jobs inside the caller's `pgx.Tx` with minimal IDs only, forcing workers to re-hydrate tenant and storage authority from PostgreSQL.
- **CI/CD, Security & Observability** — 11 SHA-pinned GitHub Actions workflows, 19 required branch-protection checks (`bypass_actors: []`), 9 pinned scanners (`gitleaks`, `osv-scanner`, `pnpm-audit`, `license-policy`, `syft` CycloneDX SBOM, `grype`, `gosec`, `actionlint`, `zizmor`) with zero active suppressions, a 23-class PII artifact scrubber, 14 Grafana dashboards, and 60 Prometheus alert rules.

---

## Current Status & What's Left to Finish

Development on Zapna is **currently paused due to a lack of funding**. Most of the codebase has been untouched for several months simply because continuing to self-fund the cloud worker VMs, testing infrastructure, and AI agent subscriptions was not sustainable without grant or open-source backing. With funding or API credit support, the repository is structured to resume immediately from its existing specs and verification gates:

- **Done / In Place:** Full Go core domain modules + near-1:1 test suite, Expo customer/picker/rider apps, Next.js operator dashboard, isolated `v5/` catalog import/mapping/publish pipeline, single-VM Caddy/OpenBao/Postgres deployment tooling, CI/security/observability stack, and the `.codex/` agent harness.
- **Paused / Remaining Work:**
  - **Phase 1 Golden Run (`progress.md`, `2026-08-17`):** Stage 1 (`Deployment and runtime identity`) passed; **Stages 2–16** (owner bootstrap through live order fulfilment and stock readback) are pending.
  - **Deferred Web Stubs & Shared Packages:** `customer-web`, `owner-portal`, `admin-dashboard`, `onboarding-wizard`, and the 6 placeholder packages under `packages/`.
  - **Open-Source Cleanup:** Adding `LICENSE`, `CONTRIBUTING.md`, and `SECURITY.md`; adding `-- +goose Down` rollbacks to 3 Up-only migrations; resolving the pending CI runner image digest in `.github/ci/runner-images.lock.json`; and trimming committed build/evidence files (`apps/picker-app/dist/`, `docs/release/production-readiness/`).

---

## Quick Start

### Prerequisites
- **Node.js:** `22.16.0` (`.node-version`) · **pnpm:** `10.12.1` (`corepack enable`)
- **Go:** `1.26.4` (`.go-version`) for `services/core/`
- **PostgreSQL:** `16.8` (root CI) / `17` (`v5/` CI)

```bash
# Install root workspace & run baseline checks
corepack pnpm install
corepack pnpm verify:fast
corepack pnpm repo:lint
corepack pnpm repo:typecheck
corepack pnpm repo:test:unit

# OpenAPI contract & drift verification
corepack pnpm api:lint
corepack pnpm api:check-drift
corepack pnpm api:compat

# Run Go core tests
cd services/core && go test ./...

# Run isolated v5/ workspace checks
cd v5 && corepack pnpm install && corepack pnpm check
```

---

*Built by [@Lovuwer](https://www.google.com/search?q=https%3A%2F%2Fgithub.com%2FLovuwer).*
