# V2-029 Amendment To The V2-050 Client Boundary

**Status:** Implemented for V2-029 Plan 07 Phase B

**Owner:** Backend / API Platform

## Decision

V2-050's public TypeScript client remains a single storefront client generated from
`storefront-api.v1.openapi.json`. `core.v1.json` remains an exact compatibility alias
of that storefront document. V2-029 does not create an internal client or repurpose
either V2-050 path.

The complete runtime contract is now published separately as
`core-service.v1.openapi.json`, with a separately named
`core-service.v1.compat-baseline.json`. The service document is the authoritative
snapshot for server-route reconciliation. It includes public routes and hidden or
internal operations such as upload readiness, `/readiness`, `/metrics`, and
`/v1/openapi.json`.

## Deterministic Boundary

Before generating the storefront snapshot, the API generator validates each full
service operation's path, auth class, auth audience, `x-zapna-internal`, and
`x-zapna-hidden` signals. Contradictory visibility signals fail generation. It then
removes internal paths, internal audiences, hidden/internal operations, and
non-client auth classes, followed by pruning unreachable components and security
schemes.

The resulting storefront document is copied byte-for-byte to `core.v1.json`. The
existing TypeScript client and manifest are generated only from that filtered
document. V2-029 therefore exposes five public upload operations to clients while
retaining both service-token readiness operations in the full service contract.

## Compatibility Treatment

The frozen V2-050 storefront and core compatibility baselines are not refreshed by
this amendment. A removed storefront operation is treated as a boundary correction
only when all three conditions are proven:

1. the frozen baseline signals show that the operation was non-public;
2. the current full service document retains the same operation identity; and
3. the repository usage scan finds no application or package consumer of that
   operation ID.

Any ambiguous signal, public operation removal, missing full-service operation, or
consumer reference remains a breaking change governed by V2-050's existing
major-version or emergency-exception process.

The new full-service baseline is also frozen by content hash after its initial
release in this slice. Ordinary `api:generate` requires it to exist and never creates
or refreshes it. Lint, drift, and compatibility fail when it is missing, and drift or
compatibility fail when its frozen content changes. A future baseline change must use
an explicitly accepted API release lifecycle together with a reviewed hash update;
deleting and regenerating the file cannot establish compatibility authority.

## Regression Guarantees

- All V2-024 and V2-029 server operations remain in the full service contract.
- Only storefront-reachable operations appear in the storefront aliases, generated
  paths, generated schemas, client methods, and manifest.
- V2-024 and V2-050 lint, drift, compatibility, and consumer-usage gates run as
  regressions for this amendment.
- The generated client contains no upload-readiness, catalog-publish,
  catalog-snapshot, source-truth guardrail, metrics, readiness, or OpenAPI-document
  operation.
- No V2-048 feature flag, rollout API, SDK, or release dependency is introduced.

## Rollback

Revert the Plan 07 Phase B implementation commit and regenerate the existing V2-050
artifacts. Do not modify the frozen storefront compatibility baselines as part of a
rollback. If a future product requirement needs an internal generated client, it
requires a separately accepted owning spec and cannot be inferred from this
amendment.
