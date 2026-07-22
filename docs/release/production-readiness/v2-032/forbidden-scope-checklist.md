# V2-032 Forbidden Scope Checklist

This checklist is Slice 06 negative evidence only. It does not approve production readiness.

## Scanned Files

The forbidden-scope gate scans docs, routes, migrations, OpenAPI, generated clients, fixtures, scripts, and release evidence.

Exact scanned files:

- `docs/plans/V2-032/V2-032-00-plan-index.md`
- `docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md`
- `docs/plans/V2-032/V2-032-02-source-truth-assertion-runtime.md`
- `docs/plans/V2-032/V2-032-03-guardrail-event-store.md`
- `docs/plans/V2-032/V2-032-04-import-publish-checkout-authority-tests.md`
- `docs/plans/V2-032/V2-032-05-emergency-pause-and-diagnostics.md`
- `docs/plans/V2-032/V2-032-06-forbidden-scope-negative-evidence.md`
- `docs/plans/V2-032/V2-032-07-production-readiness-review.md`
- `docs/plans/V2-052/V2-052-12-v2-029-worm-object-lock-disabled.md`
- `docs/release/production-readiness/v2-032/evidence/api-check-drift.json`
- `docs/release/production-readiness/v2-032/evidence/api-compat.json`
- `docs/release/production-readiness/v2-032/evidence/api-lint.json`
- `docs/release/production-readiness/v2-032/evidence/db-migration-check.json`
- `docs/release/production-readiness/v2-032/evidence/observability-gate.json`
- `docs/release/production-readiness/v2-032/evidence/security-gate.json`
- `docs/release/production-readiness/v2-032/evidence/source-truth-flow.json`
- `docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json`
- `docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json`
- `docs/release/production-readiness/v2-032/evidence/verification-commands.json`
- `docs/release/production-readiness/v2-032/forbidden-scope-checklist.md`
- `docs/release/production-readiness/v2-032/reviewer-packet.md`
- `docs/release/production-readiness/v2-032/reviewer-verdict.md`
- `docs/release/production-readiness/v2-032/reviews/v2-032-07-review-loop-findings.md`
- `docs/release/production-readiness/v2-032/reviews/v2-032-review-findings-backlog.md`
- `docs/release/production-readiness/v2-032/rollback-drill.md`
- `docs/specs/V2-029-upload-service.md`
- `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- `package.json`
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- `scripts/repo/fixtures/v2-032/checkout-from-published.valid.json`
- `scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json`
- `scripts/repo/fixtures/v2-032/deferred-phase2-reference.valid.md`
- `scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md`
- `scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md`
- `scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md`
- `scripts/repo/fixtures/v2-032/phase1-authority.valid.md`
- `scripts/repo/fixtures/v2-032/source-truth-observability.prom`
- `scripts/repo/source-truth-flow-gate.ts`
- `scripts/repo/source-truth-forbidden-scope-gate.ts`
- `scripts/repo/source-truth-guardrail-gate.ts`
- `services/core/cmd/core/main.go`
- `services/core/cmd/core/coordinated_servers.go`
- `services/core/cmd/core/scoped_service_token.go`
- `services/core/cmd/core/upload_runtime.go`
- `services/core/internal/api/envelope.go`
- `services/core/internal/api/errors.go`
- `services/core/internal/api/health.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/problem.go`
- `services/core/internal/api/request_id.go`
- `services/core/internal/api/route_record.go`
- `services/core/internal/httpserver/route_authorization.go`
- `services/core/internal/httpserver/route_controls.go`
- `services/core/internal/httpserver/listener_router.go`
- `services/core/internal/httpserver/server.go`
- `services/core/internal/sourcetruth/check.go`
- `services/core/internal/sourcetruth/diagnostics.go`
- `services/core/internal/sourcetruth/handlers.go`
- `services/core/internal/sourcetruth/pause.go`
- `services/core/internal/sourcetruth/registry.go`
- `services/core/internal/sourcetruth/store.go`
- `services/core/migrations/202606280001_v2_004_base_tables.sql`
- `services/core/migrations/202606280050_v2_050_api_versioning.sql`
- `services/core/migrations/202606290050_v2_050_observation_hll_window_fix.sql`
- `services/core/migrations/202606290051_v2_050_raw_compatibility_telemetry.sql`
- `services/core/migrations/202606290052_v2_050_raw_compatibility_telemetry_hash.sql`
- `services/core/migrations/202606290053_v2_026_auth_step_up_hardening.sql`
- `services/core/migrations/202606290054_v2_026_phone_risk_data.sql`
- `services/core/migrations/202606290055_v2_026_phone_digest_constraints.sql`
- `services/core/migrations/202606290056_v2_026_auth_step_up_production_guards.sql`
- `services/core/migrations/202606290057_v2_026_auth_security_event_audit.sql`
- `services/core/migrations/202606290058_v2_026_auth_security_event_safe_payload_repair.sql`
- `services/core/migrations/202606290059_v2_026_rate_limit_counters.sql`
- `services/core/migrations/202606300001_webhook_receipt_empty_event_raw_hash_unique.sql`
- `services/core/migrations/202606300002_v2_026_support_recovery_case_projection.sql`
- `services/core/migrations/202607020001_v2_026_route_registry_seed.sql`
- `services/core/migrations/202607021001_v2_004_audit_rls_invariant_repair.sql`
- `services/core/migrations/202607021002_v2_004_webhook_receipt_invariant_repair.sql`
- `services/core/migrations/202607021003_v2_004_idempotency_key_shape_repair.sql`
- `services/core/migrations/202607021004_v2_004_idempotency_cleanup_rls_repair.sql`
- `services/core/migrations/202607021005_v2_004_webhook_replay_rls_repair.sql`
- `services/core/migrations/202607021006_v2_004_platform_audit_denial_repair.sql`
- `services/core/migrations/202607021007_v2_004_compatibility_cursor_identity.sql`
- `services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql`
- `services/core/migrations/202607090024_v2_024_catalog_core.sql`
- `services/core/migrations/202607100029_v2_029_uploads.sql`
- `services/core/migrations/202607100030_v2_029_api_namespaces.sql`
- `services/core/migrations/202607100031_v2_029_public_route_registry.sql`
- `services/core/migrations/202607100032_v2_029_internal_route_registry.sql`
- `services/core/migrations/202607110033_v2_033_import_parser.sql`
- `services/core/migrations/202607110034_v2_033_parse_route_seed.sql`
- `services/core/migrations/202607120029_v2_029_idempotency_response_bytes.sql`
- `services/core/migrations/202607130001_v2_029_variant_storage_reference.sql`
- `services/core/migrations/202607140029_v2_029_internal_route_registry.sql`
- `services/core/migrations/202607160033_v2_033_parse_worker.sql`
- `services/core/migrations/202607180029_v2_029_internal_route_registry.sql`
- `services/core/migrations/202607180030_v2_029_upload_maintenance.sql`
- `services/core/migrations/202607180031_v2_033_route_registry_seed.sql`
- `services/core/migrations/202607190050_v2_050_phase1_product_namespaces.sql`
- `services/core/migrations/202607200012_v2_012_store_payments.sql`
- `services/core/migrations/202607200068_v2_068_order_root.sql`
- `services/core/migrations/202607200071_v2_071_fulfilment_windows.sql`

## Allowed Historical References

Legacy filenames, tombstoned flags, and Phase 2 notes are allowed only when the same paragraph marks the reference as out of scope, deferred, not Phase 1, tombstoned, or future accepted spec required.

## Active Implementation Absence Reasons

- No live POS/ERP transport is present in active Phase 1 implementation.
- No live Tally path is present in active Phase 1 implementation.
- No ODBC path is present in active Phase 1 implementation.
- No OD BC path is present in active Phase 1 implementation.
- No local-agent integration is present in active Phase 1 implementation.
- No public ERP endpoint is present in active Phase 1 implementation.
- No connector marketplace is present in active Phase 1 implementation.
- No adapter registry is present in active Phase 1 implementation.
- No source certification platform is present in active Phase 1 implementation.
- No POS writeback is present in active Phase 1 implementation.
- No voucher push is present in active Phase 1 implementation.
- No ERP stock mutation is present in active Phase 1 implementation.
- No Frappe runtime is present in active Phase 1 implementation.
- No ERPNext runtime is present in active Phase 1 implementation.
- No POSNext runtime is present in active Phase 1 implementation.
- No checkout dependency on POS data is present in active Phase 1 implementation.
- No AI direct publish path is present in active Phase 1 implementation.
- No V2-029 WORM/Object Lock/KMS/sealed-download readiness claim is made by V2-032.
- No active byo_erp.* source-truth contract is present in active V2-032 implementation.
