# V2-048 Exposure Conversion Ingestion Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement guarded `/v1/flags/exposures` and `/v1/flags/conversions` ingestion with privacy filters, allowlists, dedupe, attribution lookup, and idempotency semantics.
**Architecture:** Endpoints accept only safe analytics fields and are disabled for production logging unless the experiment logging flag and metric-contract gates allow it. HTTP replay uses V2-004 idempotency; `conversion_id` is analytics identity only.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, V2-004 idempotency, Postgres partitions.

---

## Source Inputs

- Primary spec sections: Evaluation APIs exposures/conversions, Functional Requirements FR-014, FR-016, Experiment Metric Integrity, Security and Privacy, Concurrency Tests
- Prior plans: `V2-048-18-experiment-metric-contract-gates.md`, `V2-048-02-manifest-experiment-stale-schema.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/experiment_handlers.go`
- Create: `services/core/internal/featureflags/experiment_handlers_test.go`
- Create: `services/core/internal/featureflags/experiment_store.go`
- Create: `services/core/internal/featureflags/experiment_store_test.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-exposure.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-conversion.valid.json`

## Tasks

- [ ] Register `POST /v1/flags/exposures` with 1200/min rate limit and public access only for client-safe flags.
- [ ] Support authenticated Go backend callers for exposure ingestion with scoped bearer/service-token auth, server-derived context, the same 1200/min rate limit policy, and no client authority over server-only exposure fields.
- [ ] Deduplicate exposures by `(env, flag_key, revision_no, variant, context_hash, exposure_dedupe_window)` and return `202` with `accepted`, `deduped`, and `rollup_date`.
- [ ] Register `POST /v1/flags/conversions` requiring V2-004 `Idempotency-Key` header and `conversion_id` as analytics event identity only.
- [ ] Support authenticated Go backend callers for conversion ingestion with scoped bearer/service-token auth, server-derived context, V2-004 idempotency semantics, and production logging still blocked by the experiment gate unless explicitly enabled later.
- [ ] Reject conversion events absent from metric-contract allowlist with `422 feature_experiment.conversion_not_allowed`.
- [ ] Return `409 feature_experiment.conversion_identity_conflict` when duplicate `conversion_id` uses conflicting immutable analytics identity fields.
- [ ] Return V2-004 `409 idempotency.key_reuse` when the same idempotency key has a different canonical request hash.
- [ ] Attribute conversions to the latest eligible exposure for same context hash, flag, revision, and variant within the attribution window.
- [ ] Exclude internal/test/bot/opted-out traffic from persisted rollup inputs according to metric contract and opt-out policy.
- [ ] Reject request bodies containing raw phone, email, address, exact GPS, payment token, raw IDs, or free-form text.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/idempotency -run "TestExposure|TestConversion|TestExperimentIdempotency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm repo:security -- --spec V2-048 --report json
```

Expected output:

- Tests prove public client-safe producer acceptance, authenticated backend producer acceptance, server-token denial cases, exposure dedupe, conversion idempotency, conversion identity conflict, allowlist rejection, attribution window boundary, revision-boundary isolation, opt-out no logging, disabled production logging, and PII rejection.
- API and security gates pass V2-048 exposure/conversion fixtures.

## Acceptance Criteria

- [ ] Exposure and conversion APIs never store raw PII.
- [ ] Conversion idempotency and analytics identity are separate.
- [ ] Unknown conversion events are rejected and excluded from rollups.
