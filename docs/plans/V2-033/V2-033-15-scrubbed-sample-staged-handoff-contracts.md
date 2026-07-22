# V2-033 Scrubbed Sample And Staged Handoff Contracts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provide V2-035 with scrubbed samples and V2-025 with staged references/counts without exposing raw upload authority or publishing data.

**Architecture:** Two internal, versioned service endpoints reuse the Plan 13 read/store/audit/error boundary and read only fully staged runs through purpose-bound service identities. Both read staged data and write their required purpose audit in one tenant transaction before returning. One parser-owned scrub module constructs every mapping sample; the publish handoff exposes opaque row refs and safe candidates, never object handles or approval state.

**Tech Stack:** Go 1.26.4, Huma internal routes, V2-050 internal API versioning, V2-026 service capabilities, parser-owned deterministic scrubbing, SHA-256 canonical hashes.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033, V2-035, and V2-025 specs control. V2-035 receives scrubbed samples only; V2-025 receives staged refs/safe values only. Neither endpoint can map, approve, apply, publish, or become checkout authority.

## Files

- Create: `services/core/internal/importparser/scrub.go`
- Create: `services/core/internal/importparser/scrub_test.go`
- Create: `services/core/internal/importparser/handlers_handoff.go`
- Create: `services/core/internal/importparser/handlers_handoff_test.go`
- Modify: `services/core/internal/importparser/read_service.go`
- Modify: `services/core/internal/importparser/read_store_postgres.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/cmd/core/config.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `zapna-paise-discipline`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing draft PR.

## Tasks

- [ ] Add failing tests for non-staged runs, wrong service identity/purpose/version/scope, raw-value leakage, unsafe headers/values, deterministic sampling, page/count mismatch, object-key/signed-URL leakage, and forbidden publish fields/actions.
- [ ] Implement `GET /v1/internal/imports/parse-runs/{parse_run_id}/sample` requiring `X-Internal-API-Version: 1`, the existing mapping-service identity/capability, exact tenant/store/outlet/object scope via `scopedServiceTokenRouteSecurityResolver`, an audited purpose, and `state=staged`.
- [ ] Build a deterministic bounded sample from ordered rows through one parser-owned scrub module used by every sample output. Remove or replace with stable codes any formula-like text, phone, email, address, Aadhaar-like, UPI/payment, credential, URL/object reference, oversized content, and `image_reference` content. A public removed-value hash may derive only from the existing row hash plus source coordinate and stable reason code; it must never hash secret or PII bytes. Return deterministic `sample_hash` and `input_snapshot_hash` over the typed, sorted safe DTO.
- [ ] Never expose full raw rows, object keys, signed URLs, filenames as authority, upload byte handles, customer/order/payment/staff data, or free-form parser errors to V2-035.
- [ ] Implement `GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff` requiring the distinct existing publish-service identity/capability, exact tenant/store/outlet/object scope via `scopedServiceTokenRouteSecurityResolver`, an audited purpose, and `state=staged`.
- [ ] Return only parse-run ID, upload checksum, parser version, source format, counts, sorted opaque staged-row refs, row hashes, allowlisted safe candidate values, and a canonical handoff hash. Fetch `MaxRows + 1`, fail with a stable integrity problem when the returned reference count differs from `row_count_staged`, and hash a typed sorted DTO rather than maps or raw JSON. Omit raw values, object handles, signed URLs, formulas, mapping decisions, approval status, and apply instructions.
- [ ] Reuse one Plan 13 read/handoff service, Postgres store, audit, and stable error boundary. Each endpoint must perform its staged read and required purpose-audit write in the same tenant transaction before any response is returned.
- [ ] Register both internal routes as non-public V2-050 records with distinct service capabilities, tenant/store/outlet/object binding, internal version checks, audit events, and stable existence-hiding errors. Add production config/wiring and named focused tests in `cmd/core`; Plan 17 alone owns OpenAPI and generated-client regeneration.
- [ ] Add negative contract tests proving samples cannot publish or call tools and handoff output cannot write V2-024 or bypass V2-025 approval.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Sample|Handoff|Scrub)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] V2-035 receives only deterministic scrubbed samples from staged runs.
- [ ] V2-025 receives only staged refs, safe candidates, lineage counts, and hashes.
- [ ] Both routes enforce internal version, service identity, scope, purpose audit, and state.
- [ ] The routes cannot expose raw upload authority and cannot allow AI direct publish, approval, apply, or checkout behavior.
