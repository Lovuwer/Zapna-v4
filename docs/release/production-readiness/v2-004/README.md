# V2-004 Production Readiness Evidence

This directory stores V2-004 reviewer packet inputs, fixture smoke evidence, rollback drill evidence, release dry-run manifests, and command evidence for the Storefront API base scaffold.

Production readiness is gated until independent reviewers return `APPROVE_PRODUCTION_READY`. Implementation agents cannot self-approve this scope.

## Current Wrap-Up Status

As of 2026-07-02, the latest Docker-backed V2-004 wrap-up verification passed against fresh Postgres 16.8 containers using a non-superuser, non-`BYPASSRLS` `zapna_test` role:

- `docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/summary.json`
- `docs/release/production-readiness/v2-004/evidence/docker-fix-20260702T160952Z/summary.json`
- `docs/release/production-readiness/v2-004/evidence/docker-fix-webhook-20260702T161938Z/summary.json`
- `docs/release/production-readiness/v2-004/evidence/docker-platform-audit-20260702T171042Z/summary.json`

The broad Docker run enabled `ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1`, verified `zapna_test rolsuper=false rolbypassrls=false`, passed the DB migration gate with `39` passed / `0` failed checks, and passed `go test -tags=integration -p=1 ./internal/db ./internal/webhooks ./internal/idempotency ./internal/jobs ./cmd/core ./internal/httpserver -count=1`.

The follow-up platform-audit Docker run verified the final route-denial audit repair: `ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1` passed with `38` passed / `0` failed checks, and `go test -tags=integration -p=1 ./internal/db -run TestRLSAPIAuditLogAllowsAuditedPlatformDenialInsert -count=1` passed under the same non-superuser, non-`BYPASSRLS` role.

The latest production-readiness artifacts are:

- `docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/run-results.json`
- `docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.json`
- `docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.json`

`production-readiness:pack` fails only because the two required staging smoke commands are failed. `repo:production-ready` fails with `10` passed / `9` failed checks; manifest gating and rollback preservation now pass, while trusted dashboard smoke, trusted rollback drill, failed smoke ledger rows, blocking reviewer attestations, and stale reviewer-packet checkout binding remain open.

The production-readiness verdict remains `BLOCK_NOT_PRODUCTION_READY` because trusted V2-004 staging smoke and rollback drill proof is still absent; fixture/self-attested evidence is not enough for production approval.

Primary operational artifacts:

- `infra/observability/alerts/storefront-api-base.yml`
- `infra/observability/storefront-api-*-dashboard.grafana.json`
- `ops/runbooks/storefront-api-base.md`
- `docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json`
- `docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json`
- `docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json`
- `docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json`

