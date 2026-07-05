# V2-048 Cache Invalidation Propagation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add derived L1/Redis cache loading, invalidation replay, etag propagation tracking, and emergency propagation evidence.
**Architecture:** Postgres remains authority. API processes serve compiled L1 snapshots, Redis acts as L2 and pubsub transport, and a background invalidator verifies pod-observed etags after write transactions commit.
**Tech Stack:** Go 1.26.4, Redis, pgx v5, River jobs, OpenTelemetry, Prometheus.

---

## Source Inputs

- Primary spec sections: Source of Truth and Write Paths, Background Jobs, NFR cache invalidation targets, Failure Modes, Observability metrics/alerts, Acceptance Criteria item 8
- Prior plan: `V2-048-06-evaluator-snapshot-runtime.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:systematic-debugging` before fixing Redis or propagation test failures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/cache.go`
- Create: `services/core/internal/featureflags/cache_test.go`
- Create: `services/core/internal/featureflags/invalidation.go`
- Create: `services/core/internal/featureflags/invalidation_test.go`
- Create: `services/core/internal/jobs/feature_flag_cache_invalidator.go`
- Create: `services/core/internal/jobs/feature_flag_cache_invalidator_test.go`
- Modify: `services/core/internal/observability/metrics.go`

## Tasks

- [ ] Implement `config_etag` generation from active flag snapshot contents, salt version, manifest version, and client-safe TTL metadata.
- [ ] Add L1 snapshot cache with p95 target <= 60 ms and explicit source metadata `server_l1`.
- [ ] Add Redis L2 cache path with p95 target <= 150 ms and source metadata `redis_l2`.
- [ ] Add database fallback loader with p95 target <= 300 ms and source metadata `database`; high-risk decisions fail closed when fallback cannot load a fresh active revision.
- [ ] Publish invalidation intent after admin write transaction persists state, audit event, idempotency record, and invalidation row.
- [ ] Implement `feature_flag_cache_invalidator` retry schedule 1s/5s/15s, require emergency safe-off invalidation to reach API pods within 15 seconds, and emit a P1 alert signal when emergency disable is not observed by all API pods within 60 seconds.
- [ ] Add etag replay so lost pubsub messages recover through TTL or explicit replay.
- [ ] Record `feature_flag.cache_invalidated.v1` payload fields for later event-schema producer validation.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/jobs -run "TestCache|TestInvalidation|TestFeatureFlagCacheInvalidator" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-048 --report json
```

Expected output:

- Unit tests prove source metadata, etag changes, lost-invalidation recovery, retry schedule, and emergency propagation timeout behavior.
- Observability gate reports cache invalidation metrics and alert fixture hooks are present.

## Acceptance Criteria

- [ ] Normal writes reach all API pods within 5 seconds in staging drill design.
- [ ] Emergency safe-off writes invalidate server caches within 15 seconds and have propagation evidence within 60 seconds or fire P1 alert.
- [ ] Cache and Redis never override Postgres source of truth.
- [ ] Lost invalidation recovers by TTL or etag replay.
