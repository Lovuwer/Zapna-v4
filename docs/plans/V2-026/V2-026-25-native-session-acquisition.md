# V2-026 Native Session Acquisition Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `subagent-driven-development` to execute this plan task by task. Use Ponytail at `full`: extend the existing V2-026 OTP/session seams, V2-050 route registry/generator, and native secure-storage contract. Do not add a second auth framework, SMS authority, session store, generic Redis platform package, or stored-response replay for a consumable Kratos flow.

**Goal:** Turn a verified, device-bound native OTP flow into a one-time Kratos session token handoff and publish a client helper that stores and confirms the token without returning it to application code.

**Architecture:** Existing `OTPService` remains the policy authority. A narrow Kratos HTTP adapter starts/completes the pinned phone/code login flow while a merged V2-011 dispatcher contract owns MSG91 delivery/outbox execution; a versioned AES-GCM envelope keeps the raw provider flow ID transient; the stored decision binds purpose, actor, tenant, device, and server-resolved client surface. A single native completion route consumes the provider flow once, confirms the issued session through the existing Kratos context path, revokes on post-issue mismatch, and emits no replayable token evidence. The existing rate-limit evaluator receives one narrow Redis counter-store adapter and its existing Postgres fallback.

**Tech Stack:** Go, PostgreSQL/Goose, Redis via one approved Go client, Kratos HTTP API, Huma/chi, V2-050 OpenAPI generation, TypeScript native secure storage.

---

## Scope, evidence, and authority

- Owning foundation: V2-026 owns the Kratos adapter while Kratos owns session lifecycle. V2-004 owns transaction/RLS/audit, problem envelopes, and normal mutation idempotency. V2-050 owns route lifecycle/OpenAPI/generated clients. V2-001 owns the picker app/runtime paths.
- Accepted follow-up: `V2-026-24-picker-foundation-follow-up-contract.md`; architecture review permits a narrow `authstepup` Redis adapter plus Go dependency. It also found a mandatory source-authority dependency omitted by that design: V2-026 lines 67, 74, 138, 150, and FR-026-002 assign MSG91 delivery/outbox execution to V2-011.
- Current evidence: OTP send/verify, identity mapping, device context, session resolve/revoke, phone-risk and Postgres rate-limit counters exist, but `OTPService` is not composed in production; provider flow IDs are not sealed; OTP verify returns identity context rather than a session token; no native completion route or client orchestration exists; no production Redis primary adapter exists.
- Bounded gap: native login only for pre-provisioned identities with `register_if_missing=false`. Registration, web login, password reset, step-up redesign, SMS provider replacement, and general Redis infrastructure are out of scope.
- Forbidden dependencies: V2-048; local refresh/session authority; caller-selected tenant/actor/client-surface authority; parallel OTP/SMS/session abstractions; stored-response idempotency on the completion route; raw token/flow persistence; POS/ERP/Frappe/payment work.
- Migrations reserved: `202607210027_v2_026_otp_client_surface.sql` and `202607210050_v2_026_native_session_route.sql`; route UUID `00000000-0000-0000-0000-000000026209` must be proven unused before RED work.
- Implementation blocker: do not start this plan until a reviewed V2-011 Phase 1 MSG91 OTP transport contract and implementation commit is merged and its exact dispatcher interface/commit SHA is recorded here. V2-011 remains forbidden until merged; do not fabricate or copy an adapter into V2-026.
- Operational prerequisites after that merge: trusted Redis, Kratos phone/code integration with approved India DLT configuration, public ingress, real native device, and staging credentials. Their absence forces `BLOCK_NOT_PRODUCTION_READY`.

## Published contract

- Route: `POST /v1/auth/native-session/complete`, public native acquisition, API/schema `1`/`1.0`, mobile-impact required, no stored-response idempotency, no browser use.
- Request body fields are exactly `proof_flow_ref`, `otp_code`, `device_binding_proof`, and `client_surface`. Request ID comes from the existing V2-004 HTTP lifecycle/header; binding ID and secret are parsed from the opaque device proof. `client_surface` plus V2-050 app/platform/version headers are untrusted compatibility assertions; exact body/header mismatch is rejected and the validated assertion is persisted on the send decision.
- Flow AAD binds the persisted send-decision surface. Completion resolves the device binding and requires its server-owned surface to equal that stored surface before unsealing; only the verified device binding supplies trusted surface authority. No actor or tenant claim is accepted.
- Success: raw Kratos token plus safe actor/tenant/device/surface context, `Cache-Control: no-store`, `Pragma: no-cache`. The raw token exists only in the transport result and native secure-storage callback.
- Internal provider completion returns `NativeSessionToken`, `RawKratosSessionID`, and safe mapped identity. Both raw values must be nonempty for success; only the token enters the success transport and the session ID exists only for the established revoker.
- Client: `completeNativeOTPLogin(input): Promise<NativeIdentityContext>` calls completion, stores immediately with existing `NativeSecureAuthStorage`, obtains fresh bearer state, confirms existing session context, and returns only safe context.
- Stable problems: existing OTP/device/session/audit/rate-limit problems plus `auth.identity_session_invalid`, `auth.identity_adapter_unavailable`, `auth.unsupported_client_version`; never include code, phone, token, flow ID, provider body, or session ID.
- Configuration: existing Kratos public/admin URLs and admin bearer; `ZAPNA_CORE_AUTH_REDIS_URL`; `ZAPNA_CORE_AUTH_OTP_FLOW_KEYRING_FILE`; `ZAPNA_CORE_AUTH_OTP_SMS_DLT_ALLOWED`; `ZAPNA_CORE_AUTH_OTP_SMS_DLT_TEMPLATE_ID`; `ZAPNA_CORE_AUTH_OTP_SMS_SENDER_ID`.

## Owned paths

Create narrowly:

- `services/core/internal/authstepup/otp_flow_sealer.go`
- `services/core/internal/authstepup/otp_flow_sealer_test.go`
- `services/core/internal/authstepup/otp_kratos_http.go`
- `services/core/internal/authstepup/otp_kratos_http_test.go`
- `services/core/internal/authstepup/rate_limit_redis.go`
- `services/core/internal/authstepup/rate_limit_redis_test.go`
- `services/core/internal/authstepup/otp_runtime.go`
- `services/core/internal/authstepup/otp_runtime_test.go`
- `services/core/internal/authstepup/otp_runtime_integration_test.go`
- `services/core/migrations/202607210027_v2_026_otp_client_surface.sql`
- `services/core/migrations/202607210050_v2_026_native_session_route.sql`
- `packages/api-client-ts/src/native-auth-session.ts`
- `packages/api-client-ts/src/native-auth-session.test.mjs`

Modify only the existing seams and tests they own:

- `services/core/internal/authstepup/{otp_handlers.go,otp_handlers_test.go,otp_contract_test.go,otp_store.go,otp_store_integration_test.go,proof_send_decision.go,proof_send_decision_test.go,adapter.go,adapter_context_store.go,adapter_context_store_test.go,store.go,store_test.go,kratos_adapter_test.go,session_kratos_http_test.go}`
- `services/core/internal/api/{route_record.go,route_record_test.go,openapi.go,openapi_test.go}`
- `services/core/internal/httpserver/{server.go,server_test.go}`
- `services/core/cmd/core/{main.go,main_test.go}`
- `services/core/go.mod`, `services/core/go.sum`
- generated only through repository generators: three OpenAPI snapshots, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json`
- `packages/api-client-ts/src/index.ts`

Shared/generated ownership handoff: Slice A owns the auth-route generation pass first. V2-016 Plan 05 must regenerate from this merged state and preserve it; Plan 13 must preserve Slice A runtime wiring. No hand editing generated files. App routes/screens and the login UX remain V2-016 Plan 07.

## Security, transaction, retry, and rollback invariants

- AES-256-GCM envelope uses strict file-loaded keyring, version/key ID, random nonce, and AAD for purpose, expiry, and persisted send-decision surface. Primary/decrypt-only rotation is supported; “expired” means expired sealed flow, not invented key-validity timestamps.
- Raw phone may cross only the approved V2-026 send-policy boundary into the merged V2-011 dispatch/Kratos seam. Raw phone, provider flow/session IDs, and token never enter DB, audit, logs, errors, metrics, fixtures, generated examples, or idempotency storage.
- OTP send stores a provisional random-reference hash, calls Kratos once, seals the returned flow ID, then atomically locks/swaps to the sealed-reference hash and appends required audit. Suppressed dummy references remain indistinguishable.
- Completion performs every local decision/device/surface check before unsealing or calling Kratos; calls provider completion at most once; confirms the issued session through the existing resolver; best-effort revokes on any post-issue mismatch; returns no token on failure.
- Completion is intentionally not stored-response idempotent because the provider flow is consumed once. Reject `Idempotency-Key`; keep the route-framework exception exact to method/path. Retrying after uncertain provider completion returns bounded failure and starts a new login flow; it never replays a credential.
- Redis is primary; existing Postgres fallback/degraded rules remain unchanged. The adapter is one `RateLimitCounterStore`, not a general Redis framework. Redis-only bucket outage denies dispatch.
- Before provider completion, reuse `auth.otp.verified` with existing result `requested`, reason `none`, safe flow-hash prefix, purpose, actor/device references, and empty safe session reference; commit it durably and prevent the provider call on audit failure. After issuance, commit the verified handoff plus `auth.otp.verified` result `verified` atomically. Failure after token issue triggers revocation by transient raw Kratos session ID and no token return.
- Rollback disables the route/runtime first, regenerates contracts without it, then Goose-downs route and client-surface migrations. Existing sessions are revoked through established auth operations, never by deleting Zapna session authority.
- Observability uses existing auth metrics/traces and bounded provider outcome/reason codes; no new high-cardinality or credential-bearing fields.

## Task 1: Flow envelope and immutable client-surface storage

**Required skills:** `test-driven-development`, `ponytail:ponytail` full, `golang-security`, `zapna-pii-scrubber-india`, `zapna-with-tenant`.

- [ ] RED: AES-GCM round trip, tamper/wrong AAD, malformed/unknown key, expired flow, rotation, strict 32-byte canonical base64 key material, duplicate/synthetic production material, and plaintext-leak tests.
- [ ] GREEN: implement auth-specific stdlib sealer and strict safe-file keyring loader; no generic crypto abstraction.
- [ ] RED migration Up/Down/Up and legacy-row tests. Add nullable `client_surface`, enum constraint, trigger requiring it on new rows and forbidding mutation while permitting unrelated updates to legacy null rows. Reuse the existing `auth.otp.verified` event contract; do not alter append-only event vocabulary in this migration.
- [ ] Replace only the one proof-send insert with transaction-local inline SQL including surface; do not regenerate SQLC. Extend `DevicePosture` only with `ClientSurface` and return the existing binding column.
- [ ] Remote focused commands: `(cd services/core && go test ./internal/authstepup -run 'TestOTPFlow|Test.*ClientSurface|Test.*Device.*Surface|Test.*NativeSessionCompletionAudit' -count=1)` and `(cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 ZAPNA_TEST_DATABASE_URL="$ZAPNA_TEST_DATABASE_URL" ZAPNA_TEST_MIGRATOR_DATABASE_URL="$ZAPNA_TEST_MIGRATOR_DATABASE_URL" go test ./internal/authstepup -run 'Test.*(OTPClientSurfaceMigration|OTPFlowReferenceSwap|NativeSessionCompletionAudit)' -count=1)`.

Expected: no plaintext provider flow ID is observable; new decisions and active device lookup preserve exact surface; migration round trip exits 0.

## Task 2: Redis primary counter adapter

**Depends on:** Task 1 only for plan order. **Required skills:** `test-driven-development`, `golang-security`, `golang-context`, `review-failure-invariants`.

- [ ] RED adapter tests for atomic fixed-window increment/first-expiry, TTL, context cancellation/timeout, connection/auth/protocol failures, bounded errors, and no raw key logging.
- [ ] Add one maintained Redis client dependency to `go.mod`/`go.sum`; use it directly in `rate_limit_redis.go`. Do not build RESP, pooling, retries, or a generic client wrapper.
- [ ] Implement the existing `RateLimitCounterStore` contract and configure `ZAPNA_CORE_AUTH_REDIS_URL`; reuse `RateLimitEvaluator` and `PostgresRateLimitCounterStore` unchanged.
- [ ] Fail staging/production runtime readiness closed for absent/malformed Redis configuration; tests prove Redis-only OTP buckets deny on outage and fallback buckets use the existing Postgres path without double counting.
- [ ] Remote focused command: `(cd services/core && go test ./internal/authstepup -run 'TestRedisRateLimit|TestRedisUnavailable' -count=1)`.

Expected: focused tests exit 0 and production composition has a real primary store without a parallel rate-limit authority.

## Task 3: Atomic OTP send handoff and pinned Kratos provider

**Depends on:** Task 1 and the recorded merged V2-011 dispatcher contract/implementation SHA. **Required skills:** `test-driven-development`, `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, `golang-context`, `review-failure-invariants`.

- [ ] RED send tests for provisional hash before provider call, one provider call, transient raw flow ID, sealed reference swap/audit transaction, rollback, suppressed indistinguishability, and zero leakage.
- [ ] Change `OTPProviderSendResult` to transient `ProviderFlowID`; extend the concrete store operation to lock by provisional hash and atomically write sealed-reference hash/status/audit.
- [ ] RED Kratos HTTP tests for exact pinned native login-flow and code-method requests, phone identity lookup, exactly one active identity and tenant membership, timeouts, bounded response size, invalid/expired/max-attempt code, disabled/ambiguous identity, outage, and redaction.
- [ ] Implement the existing `OTPProofProvider` and account-resolver seams with `net/http`, consuming the exact merged V2-011 dispatcher contract for delivery. Do not add direct MSG91 calls, a courier replacement, or an SMS authority in V2-026; the existing India DLT gate remains a mandatory fail-closed policy prerequisite.
- [ ] Remote focused command: `(cd services/core && go test ./internal/authstepup -run 'TestOTP(Send|Kratos|Account)' -count=1)`.

Expected: provider flow IDs remain transient, pre-provisioned active identity/tenant is required, and every provider error is bounded.

## Task 4: Native completion domain and production composition

**Depends on:** Tasks 1–3. **Required skills:** `test-driven-development`, `zapna-idempotency-pattern` with the documented exception, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `golang-security`.

- [ ] RED completion tests for invalid/stale/wrong-purpose decision; malformed device proof; actor/tenant/device/digest/status/surface mismatch; durable attempt before provider; no provider call on local/audit denial; one completion call; nonempty transient raw session ID; confirmed context; revocation by that session ID on confirmation/mismatch/store/response-preparation failure; and zero token/flow/session-ID leakage.
- [ ] Add `OTPAPI.CompleteNativeLogin` and a distinct provider completion method. Derive trusted surface from `LookupActiveDevice`, then unseal immediately before Kratos completion.
- [ ] Confirm issued evidence through existing `KratosHTTPSessionResolver`/auth context. On any mismatch or confirmation failure, best-effort revoke through the existing revoker and return no token.
- [ ] Compose the existing normalizer/hashers/risk/device/decision/audit/session components, new sealer/Kratos provider/Redis store, and India DLT gate in thin `otp_runtime.go`; wire it from `cmd/core/main.go` with direct readiness tests in `main_test.go`.
- [ ] Staging/production fails closed for missing/malformed/synthetic flow keys, missing Redis, invalid DLT allow/template/sender values, or incomplete Kratos configuration.
- [ ] Remote focused commands: `(cd services/core && go test ./internal/authstepup -run 'Test.*Native|TestOTPRuntime' -count=1)` and `(cd services/core && go test ./cmd/core -run 'Test.*OTP|Test.*Native' -count=1)`.

Expected: raw token leaves the service only on fully confirmed success; runtime cannot advertise ready with a fake/incomplete dependency.

## Task 5: Native-only route, contract generation, and safe client helper

**Depends on:** Task 4. **Required skills:** `test-driven-development`, `golang-swagger`, `expo-data-fetching`, `react-native-best-practices`, `zapna-pii-scrubber-india`.

- [ ] Prove route UUID unused; RED route-registry/handler tests. Seed exact route metadata and the sole `routeRequiresIdempotency` exception for `POST /v1/auth/native-session/complete`.
- [ ] Handler rejects browser/absent/unsupported compatibility headers, conflicting body/header surface, and any `Idempotency-Key`; it never trusts those values over the verified device-derived surface. Set no-store headers on success and problems.
- [ ] Define exact schemas/problem list and tests rejecting provider IDs/token examples. Run `corepack pnpm api:generate --report json --spec V2-026`; never hand edit snapshots or generated client.
- [ ] RED then implement `native-auth-session.ts`: completion -> immediate existing secure storage -> fresh bearer lookup -> existing session-context confirmation -> safe context return. On storage/confirmation/mismatch, purge local state and best-effort revoke without masking cleanup.
- [ ] Export only the helper and safe types. App UI/login routing remains V2-016 Plan 07.
- [ ] Remote focused commands: `(cd services/core && go test ./internal/api ./internal/httpserver -run 'Test.*Native|Test.*Idempotency' -count=1)` and `node --experimental-strip-types --test packages/api-client-ts/src/native-auth-session.test.mjs`.

Expected: generated contract has no idempotency header and the client never returns/logs the raw token.

## Task 6: Final cloud verification and independent review

**Depends on:** Tasks 1–5. **Required skills:** `zapna-cloud-worker`, `verification-before-completion`, `requesting-code-review`, `zapna-slice-review-verdict`, `systematic-debugging` only on unexpected failures.

- [ ] Verify exact commit/hash in a new immutable worker snapshot and run:

```sh
(cd services/core && test -z "$(gofmt -l internal/authstepup internal/api internal/httpserver cmd/core)")
(cd services/core && go test ./internal/authstepup ./internal/api ./internal/httpserver ./cmd/core -count=1)
node --experimental-strip-types --test packages/api-client-ts/src/native-auth-session.test.mjs
(cd services/core && go vet ./...)
(cd services/core && go test ./... -count=1)
corepack pnpm db:migration:check --report json --spec V2-026
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:check-drift --report json --spec V2-026
corepack pnpm api:compat --report json --spec V2-026
corepack pnpm storefront-api:usage --report json --spec V2-026
corepack pnpm repo:observability -- --spec V2-026 --report json
corepack pnpm repo:security -- --spec V2-026 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
```

- [ ] With provisioned services, run one trusted Redis/Kratos/Postgres phone-code integration and public-ingress negative probe. Missing credentials/fixture is recorded as the exact production-readiness blocker; it cannot be reported green from mocks.
- [ ] Record commands, exit codes, summaries, source hash, sanitized dependency versions/role attributes, and artifacts.
- [ ] Dispatch independent Luna xhigh reviews with distinct scopes: (a) sealing/PII/DLT/device/session/revocation; (b) Redis/failure/concurrency/migrations/idempotency exception; (c) route/OpenAPI/generated client/token leakage/runtime readiness.
- [ ] Reproduce each material P0-P2 finding, apply the smallest repair, rerun affected and final remote verification, and obtain fresh review until no material implementation defect remains.
- [ ] Dispatch independent Terra xhigh source-authority/spec-alignment adjudication after Luna findings are confirmed. Keep Terra's production-readiness review separate; without trusted live provider/ingress/device evidence its only honest verdict is `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Commit the completed Slice A in the V2-016 worktree. Slice B is independently mergeable; under the single-worktree constraint serialize editors. V2-016 Plan 05 waits for both slice commits.

## Acceptance criteria

- [ ] A pre-provisioned picker can acquire a Kratos native session through the existing auth authority; no parallel session or OTP authority exists.
- [ ] The exact reviewed V2-011 dispatcher contract/implementation SHA is recorded and all delivery calls cross that boundary; V2-026 contains no direct provider transport or outbox.
- [ ] Provider flow ID, OTP code, phone, session ID, and token remain transient and absent from every persistence/observability/generated-example path.
- [ ] Trusted surface comes from the verified device binding, not caller-controlled request metadata.
- [ ] Provider completion occurs at most once; post-issue mismatch revokes and never returns a token; replay cannot return a stored credential.
- [ ] Redis primary plus existing Postgres degraded semantics are concretely wired and fail closed.
- [ ] The client stores, freshly confirms, and returns only safe context; Plan 07 can consume it without duplicating auth logic.
- [ ] All required cloud verification is fresh and independent reviews have no valid P0-P2 implementation finding. Production readiness is not claimed without trusted live evidence.
