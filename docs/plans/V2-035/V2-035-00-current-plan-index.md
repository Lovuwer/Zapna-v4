# V2-035 Current Mapping Suggestions Plan Index

## Goal

Implement deterministic-first, optionally Gemini-assisted mapping suggestions
for the merged V2-033 parse/staging foundation. Suggestions are advisory and
can never validate, approve, apply, or publish.

## Baseline and authority

- Planning base: `6eac30ac49ec7c68dea63cb1e5779e6ba51bfa11`.
- V2-033 owns scrubbed samples, immutable `import_kind`, parser normalization,
  candidate keys, staged rows, sample hashes, and input snapshot hashes.
- V2-035 owns mapping runs, suggestions, reviews, profiles, provider boundary,
  prompt safety, and profile lifecycle.
- V2-025 owns validation, approval, apply, and publication intent.
- V2-026 owns capabilities/step-up; V2-004 owns idempotency; V2-050 owns shared
  routes/OpenAPI/generated clients/runtime registry.
- V2-048 is forbidden and is neither a dependency nor a blocker.

## Resolved contract decisions

- Create-run accepts `parse_run_id` plus closed mode
  `deterministic_only|provider_if_available`. Tenant/store/outlet,
  `import_kind`, snapshot hash, provider key, and model are server-derived.
- Provider selection is backend configuration. An unavailable optional
  provider leaves deterministic suggestions usable with a safe provider
  outcome.
- Profile revoke is an explicit protected operation. It disables the selected
  active profile and may reactivate only its exact prior reviewed predecessor;
  it never creates or edits mappings during rollback.
- Provider I/O is outside every database transaction.

## Migration reservations

Immediately rescan all refs/worktrees and the authoritative applied-migration
ledger before execution. Candidate product migration:
`202607310035_v2_035_mapping_suggestions.sql`. Reserve any route-registry
migration later in the serialized V2-050 lane.

## Execution order

1. Plan 01 — domain and deterministic engine.
2. Plan 02 — prompt safety and fake/Gemini provider seam.
3. Plan 03 — schema, RLS, store, run service, and worker recovery.
4. Plan 04 — decisions, profiles, and product-owned handlers.
5. Plan 05 — product-owned runtime/observability contract handoff.
6. The queue-owned V2-050 plan — serialized routes, OpenAPI, generated
   clients, central runtime/job composition, and route registration.
7. Plan 06 — post-integration runtime verification and real smoke.
8. Plan 07 — final evidence and independent review.
9. Plan 08 — Agent Platform Express provider compatibility and restricted
   real-provider evidence. This additive amendment supersedes only Plan 02's
   Google AI Studio host/path; every advisory, privacy, schema, transport, and
   no-publish invariant remains unchanged.

Plan 02 starts only after Plan 01 freezes its allowlists, target types, and
schema versions. Migrations, shared contracts, generation, runtime wiring, and
database verification are serial.

## Forbidden scope

No catalog/stock mutation, V2-025 approval, raw upload access, raw prompt or
response logging, customer/order/payment/staff data, signed URLs, secrets,
provider marketplace, V2-048, internal HTTP composition, production data, or
automatic profile activation.

## Current provider endpoint

Plan 08 changes the optional `gemini` provider transport to Google Cloud
Agent Platform Express mode at the hardcoded
`https://aiplatform.googleapis.com/v1/publishers/google/models/{model}:generateContent`
endpoint. The key remains backend-only in `x-goog-api-key`; no project,
location, endpoint, credential, prompt, or response becomes API- or
browser-configurable.
