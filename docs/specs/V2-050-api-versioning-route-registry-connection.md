spec_id: V2-050
title: Phase 1 API Contracts And Generated Clients
status: Active foundation; expansion frozen
production_readiness: Required by every active client surface
updated_at: 2026-08-10

# V2-050: Phase 1 API Contracts And Generated Clients

All active external routes use the existing `/v1` registry, OpenAPI contracts,
and generated `packages/api-client-ts` clients. Customer, operator, picker, and
rider apps do not create duplicate handwritten commerce transports. Route
authentication, capabilities, tenant derivation, idempotency, and error shapes
remain server-owned.

Phase 1 work adds only routes needed by the accepted single-supermarket
journey. Contract generation and drift validation remain required whenever a
route changes.

Additional API version families, compatibility gateways, feature/kill-switch
platforms, client-lifecycle telemetry, consumer registries, schema federation,
deprecation automation, and generalized connection policy are deferred.
Existing route/client safety must not be weakened, but it should not be
expanded unless it unblocks the real vertical flow.
