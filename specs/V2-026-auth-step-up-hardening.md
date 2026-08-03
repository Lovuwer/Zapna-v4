spec_id: V2-026
title: V2-026: Auth Step-Up Hardening
contract_status: Contract revised for Kratos identity boundary - engineering-start gated
production_enablement_status: Gated - not production-ready until rollout gates pass
source_v2_spec: specs_v2/V2-026-auth-step-up-hardening.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13
updated_at: 2026-08-03

# V2-026: Auth Step-Up Hardening

## Status

Contract repaired but engineering-start gated; not production-ready.

This is a hand-authored implementation contract for the auth hardening layer. It replaces the generic V2 scaffold for this spec only. Old specs and ADR references are evidence only. Production enablement remains gated by the rollout, monitoring, support, provider, and rollback criteria in this spec.

## Owner

Identity and security owner.

## Summary

V2-026 defines the production auth hardening contract for Storefront API and its web and Expo clients. The revised baseline adopts Ory Kratos behind a Zapna-owned identity adapter for identity, login, recovery, verification, MFA/passkeys, sessions, and session assurance evidence. Zapna still owns the protected-action layer: fresh step-up proof, step-up token issuance and consumption, the canonical high-risk action registry, phone-number risk gates, device posture, rate limits, audit events, metrics, and fail-closed provider outage behavior.

The core invariant is simple: a high-risk mutation cannot be authorized by a base bearer or session credential alone. It requires a fresh proof that is bound to the actor, session, device, requested capability, target object, tenant, nonce, and time window.

## Problem

The previous step-up design minted a short-lived token from an existing base credential without a fresh factor. A stolen session credential could therefore request account deletion, remove payment tokens, change payout configuration, suspend team members, or approve sensitive workflows. Other gaps were action-name drift across specs, OTP enumeration risk, weak timing jitter, SIM-swap gates that could proceed during provider outage, broad admin assumptions, and missing negative tests.

This spec turns auth hardening into an enforceable contract instead of a local guard pattern.

## Goals

- Use Ory Kratos for commodity identity, login, recovery, verification, MFA/passkeys, sessions, and session assurance evidence.
- Require fresh identity proof before every registered high-risk action.
- Publish one canonical step-up action and capability registry that all downstream specs consume.
- Define Zapna OTP send-policy, phone-risk, and provider-gating behavior around Kratos proof flows so SMS/WhatsApp delivery still resists enumeration, replay, brute force, SIM-swap, and recycled-number takeover.
- Define the Zapna identity adapter, Postgres capability baseline, device posture, and step-up token lifecycle with durable state, race handling, and revocation behavior.
- Fail closed when OTP, number-intelligence, audit, or session-risk providers are unavailable for auth, privacy, money, admin, and tenant-isolation sensitive paths.
- Define exact data models, API routes, state machines, permission predicates, audit events, metrics, alerts, runbooks, and negative tests.
- Integrate with the V2-004 API baseline: OpenAPI 3.1, stable error envelope, idempotency, request IDs, tenant isolation, RLS, and generated clients.

## Non-Goals

- Replacing Zapna protected-action authorization with Kratos, Ory Keto, Cerbos, or any external IAM decision alone.
- Making Ory Keto, Cerbos, Temporal, immudb, or Trillian production baseline dependencies for this spec revision.
- Replacing downstream business logic for account deletion, payment-method deletion, data export assembly, payout updates, team management, or compliance queries.
- Allowing emergency flags to bypass step-up for protected actions. Emergency controls may disable the protected action or route it to manual review, but must not allow a protected mutation without proof.
- Storing raw OTPs, raw refresh tokens, raw bearer tokens, raw phone numbers in auth hardening tables, or private keys in client-readable storage.
- Treating phone possession alone as proof for staff/platform actions that require stronger proof or two-person approval.

## Users and Personas

- Customer using customer app or customer web.
- Store owner or operator performing tenant-sensitive actions.
- Platform admin, support, DPO, finance, SRE, or trust-and-safety member with explicit capabilities.
- Background auth worker processing outbox, cleanup, risk refresh, and audit export jobs.
- Downstream service guard consuming step-up tokens for protected routes.

## Assumptions

- ADR-099 governs the revised V2-026 external identity boundary. If this spec and ADR-099 conflict, ADR-099 wins until the spec is repaired.
- Kratos owns identity, login, recovery, verification, MFA/passkeys, sessions, refresh/session lifecycle, and session assurance evidence.
- V2-004 owns the base API envelope, request ID propagation, RLS enforcement, OpenAPI generation pipeline, and generated-client baseline.
- V2-026 owns the Zapna identity adapter, Postgres capability baseline, OTP send-policy, phone-risk state, device posture state, and protected-action step-up semantics even when protected routes live in other specs.
- V2-011 owns provider adapters and delivery outbox execution for MSG91 and Twilio WhatsApp, but V2-026 owns the auth decision about whether a code may be sent and whether Kratos proof evidence can satisfy a Zapna challenge.
- V2-052 owns final audit retention classes. Until that spec is finalized, V2-026 auth security events must be retained for at least 180 days hot and 1 year cold immutable storage.
- Native Expo clients use OS-backed secure storage through the current Expo security adapter. Web clients store Kratos session cookies and Zapna device secrets only in secure, httpOnly, SameSite cookies; web-accessible storage may hold non-secret retry and challenge display state only.
- Tenant IDs in client input are not trusted for auth decisions. Tenant context is derived from current session membership, target object lookup, or platform case context.

## Dependencies

- Upstream: ADR-099, Ory Kratos self-hosted identity runtime, V2-004 Storefront API base, V2-011 Notifications provider dispatch, V2-050 API versioning contract.
- Cross-cutting: V2-052 audit retention and V2-043 fraud/risk signal
  consumption. V2-048 is not a Phase 1 dependency. V2-026 owns its small
  allowlisted, default-off auth rollout configuration and action-registry
  `enabled`/`enforcement_mode` fields; no V2-048 SDK, API, evaluator, or
  kill-switch is required. A future accepted V2-048 integration may supply
  plumbing without changing these auth-safe semantics and cannot block Phase 1.
- Downstream protected-action owners: V2-012 payment methods, V2-027 erasure, V2-030 admin/team/config, V2-040 GST credentials, V2-052 compliance/audit, V2-053 customer portability, V2-055 phone change/recycled guard, V2-061 tenant export, and future specs that add rows to the registry.
- External systems: Kratos, Postgres, Redis, KMS or approved secret manager, MSG91 OTP and number-intelligence APIs, Twilio WhatsApp, OpenTelemetry backend, alerting system.
- Required implementation libraries: a standard libphonenumber-compatible parser/normalizer for phone input, and a Go JOSE library or equivalent security-reviewed JOSE implementation for step-up JWT/JWS/JWK signing, verification, and key handling.

## OSS/vendor research and build-vs-fork decision

| Field | Required content |
|---|---|
| Problem area | Identity/session proof integration, protected-action step-up, token signing, phone normalization, route/action registry gates, and auth-safe audit/observability. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports: Ory Kratos, go-webauthn, pquerna/otp, go-jose, OpenFGA, Casbin, phonenumbers, Spectral, and oasdiff. |
| Candidates | Use Ory Kratos behind `ZapnaAuthAdapter`; use go-jose for JWS/JWK/JWT primitives; use a libphonenumber-compatible parser for E.164 normalization; use Spectral/oasdiff as route/action drift gates. go-webauthn, pquerna/otp, OpenFGA, and Casbin remain reference/defer candidates. |
| Fork/adapt/build decision | Use/adapt commodity identity and cryptographic primitives, but build Zapna protected-action registry, capability checks, target binding, token consume semantics, audit rules, and fail-closed behavior internally. |
| Reason for rejecting candidates | External IAM/policy engines must not become the source of truth for Zapna tenant membership, RLS, protected-action execution, support cases, or audit requirements. |
| License/legal/security approval | Required before dependency lock: license review, security review, provenance check, SBOM/vulnerability scan, Kratos deployment hardening, JOSE key-rotation review, and phone-parser India test evidence. |
| Abstraction boundary/wrapper requirement | Storefront API consumes `ZapnaAuthAdapter`, `Authorizer`, `StepUpTokenSigner`, and `PhoneNormalizer`; generated Go guard constants/metadata and generated TypeScript constants come from the registry. Handwritten action strings are forbidden. |
| Rollback/replace plan | All auth rollout flags remain default-off in production. Rollback disables Kratos adapter acceptance, proof dispatch, or protected action entry rows; it never bypasses the shared guard or permits protected mutations without fresh proof. |
| Test fixture/adaptation plan | Revoked/expired/downgraded Kratos sessions, key rotation, malformed token, nonce/target mismatch, India phone normalization vectors, route-diff checks, provider outage fail-closed tests, and no raw OTP/phone/token/provider payload tests. |
| Owner approval evidence | Identity, Security, SRE, Messaging, Privacy/DPO where support recovery touches personal data, and downstream owner specs for each protected action. Provider-specific payment actions must align to canonical V2-012 Razorpay scope; PhonePe action names are legacy/conflicting and must not be added. |

## External Identity Boundary

Kratos is the only new mandatory OSS runtime in this V2-026 revision. It is hidden behind `ZapnaAuthAdapter`, so Storefront API and downstream specs consume a Zapna contract rather than Kratos internals.

`ZapnaAuthAdapter` is responsible for:

- validating Kratos session evidence for browser and native clients;
- mapping Kratos identity ID, session ID, assurance level, active authenticators, and verification/recovery state to a Zapna actor;
- binding the mapped actor to Zapna tenant membership, platform membership, and device posture records;
- returning an authorization context with `actor_id`, `actor_type`, optional `tenant_id`, Kratos session reference hash, Zapna device binding ID, assurance level, proof methods, capability snapshot, and safe denial reason;
- setting the request context used by `withTenant()` and RLS; and
- emitting `auth.identity_adapter.*` audit events without raw tokens, raw phone numbers, raw OTPs, or provider payloads.

Zapna v1 authorization remains Postgres-backed. Tenant membership, platform membership, and capability grants live in Zapna tables and are read through a stable `Authorizer` interface. Ory Keto is deferred until tenant/resource relationships require a dedicated ReBAC service. Cerbos is deferred until contextual policy rules become too complex for Zapna code and Postgres fixtures, and if introduced later it must sit behind the same `Authorizer` interface.

Kratos session assurance evidence is not authorization by itself. A Kratos AAL2 or equivalent recent MFA event can satisfy the proof evidence part of a Zapna challenge only after V2-026 validates the protected-action registry row, current capability, target ownership, tenant binding, device posture, phone risk, case context, nonce, and token state.

Runtime workflow transitions remain owned by Go core backend service code plus Postgres transactions. TypeScript remains a UI/client artifact target for generated clients, constants, and tests; it is not the backend authority for protected-action guards. XState may be used for diagrams, documentation, or generated transition tests, but it is not a production runtime dependency for the auth path. Temporal, immudb, and Trillian are deferred from this V2-026 baseline.

### Release-Cut Build-Start Patch - 2026-06-16

Ownership split for build-start is explicit: Kratos owns identity and session lifecycle; V2-026 owns `ZapnaAuthAdapter`, protected-action registry rows, step-up challenge creation, Zapna proof-policy evaluation, step-up token signing and consumption, and fail-closed protected-action behavior. V2-004 owns the API envelope, route metadata, request ID propagation, tenant/RLS context, object authorization baseline, error envelope, idempotency baseline, OpenAPI registration, and generated-client baseline. Downstream QR/BYO routes must consume both contracts instead of redefining either one.

The first release slice must add protected-action registry coverage and route-diff tests for QR and BYO-ERP high-risk actions before those routes merge. V2-064 QR campaign admin, campaign suspend/resume, QR destination or preference mutation, and QR administrative override actions require a matching V2-026 step-up registry row, target binding, tenant binding, generated Go guard constants/metadata, generated TypeScript UI/client constants, denial/audit coverage, and V2-004 route metadata. V2-032, V2-033, V2-035, V2-036, and V2-037 BYO-ERP import, export, field mapping, reconciliation, connection/admin configuration, destructive sync, credential-adjacent configuration, and administrative override actions require the same step-up registry, target binding, tenant binding, generated Go guard constants/metadata, generated TypeScript UI/client constants, denial/audit coverage, and V2-004 route metadata. This patch enables build-start registration and test planning only; it does not enable production execution of protected actions.

## Roles and Capabilities

Capabilities are the source of truth for authorization decisions; display roles are not sufficient. The capability service from V2-004 resolves effective capabilities for the actor, tenant, case, and session at request time, and V2-026 records the capability string used for every step-up challenge, token, support recovery, and two-person approval decision.

| Actor class | May request | Required proof | Cross-tenant rule | Explicit denial |
|---|---|---|---|---|
| `customer` | Own login, own session list, own registered customer actions. | Customer OTP plus same device unless registry row narrows it. | None. | Cannot use platform/admin routes or support recovery actions. |
| `tenant_member` | Tenant-scoped actions where membership grants the exact capability. | Staff strong proof for tenant-sensitive actions; customer OTP is not accepted for tenant admin actions. | Only current tenant from session membership or target lookup. | Cannot approve own two-person request or read another tenant without platform case. |
| `platform_member` | Platform, support, DPO, finance, SRE, and trust-and-safety actions with exact capability. | TOTP or WebAuthn/passkey; two-person approval where registry requires it. | Requires platform case context for customer/tenant details. | Role string without capability, missing case, or SMS-only proof is denied. |
| `service` | Background jobs listed in this spec. | Service credential plus job idempotency and audit. | No interactive RLS bypass. | Cannot mint user step-up tokens or lower risk. |

### V2-074 Applicant Capability

Self-service supermarket bootstrap does not add a new actor class. A verified
`customer` actor with no active tenant membership may hold the tenant-null,
`system_seed` capability `customer.supermarket.apply`. It authorizes only
`POST /v1/onboarding/supermarkets`; it does not authorize `/v1/owner`,
`/v1/admin`, tenant selection, cross-tenant reads, activation, or staff
management.

The guard requires the current Kratos-backed customer session, verified
account/phone evidence, current device posture, and the server-side
`supermarket_applicant` eligibility predicate. The V2-074 bootstrap transaction
consumes the eligibility/capability as it creates the owner membership. A
customer already bound to a tenant is denied. The route uses V2-004
idempotency exactly as specialized by V2-074 and never creates a global
idempotency authority.

## Source of Truth and Ownership

| State or decision | Source of truth | Producer/write path | Consumer/read path | Audit, rollback, and support visibility |
|---|---|---|---|---|
| Identity, credentials, sessions, recovery, verification, MFA/passkeys, and assurance level | Kratos | Kratos browser/native flows and admin APIs | `ZapnaAuthAdapter`, support-safe identity views | `auth.identity_adapter.*`; rollback disables adapter acceptance or revokes Kratos sessions through approved admin path. |
| Zapna actor, tenant membership, platform membership, and capability snapshot | Postgres capability tables behind `Authorizer` | Provisioning, owner/admin membership flows, platform admin flows | `ZapnaAuthAdapter`, route metadata, step-up challenge creation, token consume | `auth.capability.*`; role strings are display only. |
| Device posture | `auth_device_binding` | Login/bootstrap adapter handoff and device rotation | Challenge creation, token consume, support-safe device views | `auth.device.*`; lost or risky devices are revoked, not silently trusted. |
| OTP send decision and proof handoff | Kratos proof flow plus Zapna phone-risk/send-policy records | Kratos proof flow, V2-011 dispatcher, V2-026 send-policy gate | `ZapnaAuthAdapter`, step-up proof verification | `auth.otp.*`; support sees status, safe reason codes, and provider class only. |
| Phone risk and blocklist | `auth_phone_risk`, `auth_phone_blocklist` | Number-intelligence worker, fraud/DPDP/support protected actions | OTP send, session risk, step-up challenge creation | `auth.phone_risk.changed` and `auth.phone_blocklist.changed`; protected support recovery may lower risk. |
| Step-up registry | `auth_step_up_action` seeded by migration | Security-reviewed migration only | Challenge creation, Go route guard, TypeScript UI clients via generated artifacts | `auth.registry.changed`; rollback disables entry points or action rows, never bypasses guard. |
| Step-up challenge and token | `auth_step_up_challenge`, `auth_step_up_token` | Challenge create, proof verify, shared guard | Protected route guard and support audit views | `auth.step_up.*`; consumed or disabled tokens require a new challenge. |
| Two-person approval | `auth_two_person_approval` | Protected requester route and `two_person_approve` route | Registry policy evaluator and downstream owner | `auth.two_person.*`; rollback cancels pending approvals and does not execute downstream mutation. |
| Support recovery | `auth_support_recovery_case` | Support recovery route owned by V2-026 with V2-055 business handoff | OTP/risk gates and support console | `auth.support_recovery.*`; rollback re-locks risk state and revokes sessions created by the recovery. |
| Security/audit events | `auth_security_event` append-only stream | Every auth mutation and denial | Audit export, dashboards, support timeline | Exported through V2-052; local interim retention is 180 days hot and 1 year cold immutable. |

## User Journeys

1. Customer login OTP:
   - Client enters the Kratos native or browser login flow.
   - Zapna pre-checks phone-risk and provider health before allowing SMS or WhatsApp proof to be dispatched through V2-011.
   - Kratos verifies the proof and creates the session; `ZapnaAuthAdapter` maps Kratos session evidence to actor, tenant, device, capability, and audit context.

2. Customer account deletion:
   - Customer starts a step-up challenge for `account_delete`.
   - Server checks capability, session age, device binding, target account ownership, phone risk, and action registry policy.
   - Customer completes fresh OTP proof from an allowed channel.
   - Server issues a single-use step-up token scoped to that target account and action.
   - V2-027 consumes the token in the same request that starts erasure.

3. Owner payout configuration change:
   - Owner starts `payout_config_change`.
   - Server requires explicit tenant-owner capability, staff-grade proof if configured for that actor, target tenant binding, and two-person approval when bank details change.
   - A second approver must complete independent fresh proof through `two_person_approve`.

4. Kratos session continuation:
   - Kratos owns session continuation and refresh/session rotation behavior.
   - Storefront API accepts only current Kratos session evidence through `ZapnaAuthAdapter`.
   - If Kratos reports revoked, expired, downgraded, or reused session evidence, Zapna denies protected actions, revokes local device posture where appropriate, and emits audit.

5. Recycled-number risk:
   - A phone number with risk flags cannot unlock an existing account by OTP alone.
   - Existing sessions tied to the phone are risk-locked for high-risk actions.
   - Support recovery proceeds only through `support_recovery_risk_unlock`, an `auth_support_recovery_case`, explicit case reason, staff strong proof, two-person approval, and audit before V2-055 performs any business recovery step.

## Functional Requirements

- FR-026-001: Storefront API auth-facing adapter endpoints and protected-action endpoints must be under `/v1/auth/*` or the documented admin auth paths, described in OpenAPI 3.1, and return the V2-004 problem envelope for errors. Kratos native/browser flow endpoints may remain under the Kratos routing boundary but must be represented in Zapna integration docs and client configuration.
- FR-026-002: Before Kratos or V2-011 dispatches SMS or WhatsApp proof for login, step-up, phone change, or account recovery, Zapna must rate-limit before account lookup and return the same external response shape for sent, suppressed, blocklisted, and unknown-account outcomes.
- FR-026-003: Kratos proof verification is the source of identity proof truth. Zapna must not store raw OTPs and must store only safe proof metadata, HMAC phone identifiers, safe challenge references, and Kratos assurance evidence needed for protected-action decisions.
- FR-026-004: `ZapnaAuthAdapter` must deny expired, revoked, downgraded, missing, or mismatched Kratos session evidence with stable non-disclosing error codes and must emit safe audit events.
- FR-026-005: Number-intelligence checks are required before SMS OTP for login, step-up, phone change, and account recovery. Provider timeout or 5xx must not produce a step-up token or high-risk session.
- FR-026-006: Recent port-out, SIM-swap, recycled-number suspicion, blocklist, DPDP phone-lock, or device-risk flags must route to alternate proof, support review, or denial according to the risk matrix.
- FR-026-007: Kratos owns session continuation, refresh/session rotation, and reuse detection. Zapna must treat Kratos revoked, expired, reused, or downgraded session evidence as fail-closed and must not implement a second refresh-token authority for V2-026.
- FR-026-008: If Kratos session evidence indicates reuse, revocation, expiry, assurance downgrade, or identity recovery state that invalidates protected actions, Zapna must deny protected actions, revoke or lock local device posture when appropriate, and emit `auth.identity_adapter.denied`.
- FR-026-009: Step-up challenge creation must validate the action registry row, current capability, target object predicate, tenant source, session state, device binding, and risk decision before sending any proof challenge.
- FR-026-010: Step-up token issuance requires a proof verified after challenge creation. Base-session-only protected route requests must return `auth.step_up_required`; verify requests that attempt token issuance without fresh proof must return `auth.step_up_fresh_proof_required`.
- FR-026-011: Step-up tokens must be audience `step_up`, single-use, action-bound, capability-bound, target-bound, tenant-bound, session-bound, device-bound, nonce-bound, and expire within the registry TTL.
- FR-026-012: Protected endpoints must consume step-up tokens through the shared guard before executing business logic. Target mismatch, action mismatch, stale session, wrong tenant, wrong device, consumed token, expired token, missing capability, or route not in registry must deny.
- FR-026-013: The action registry must be seeded by migration and exported into generated Go guard constants/metadata for backend protected-action guards and generated TypeScript constants for web and Expo UI clients. Runtime ad hoc action strings are forbidden in backend guards, route metadata, tests, and UI/client code.
- FR-026-014: Any spec adding a high-risk action must add a registry row and a route-diff test in the same change.
- FR-026-015: Admin and support access must use explicit capabilities, case or reason fields where required, two-person policy where required, and immutable audit. Role-string checks are not sufficient.
- FR-026-016: Interactive admin paths must not use RLS bypass. Cross-tenant support detail access requires a platform case context, explicit capability, fresh proof, safe read function or view, and audit.
- FR-026-017: Audit event insertion failure must fail closed for proof dispatch decisions, adapter-context mutations, step-up challenge creation, token issuance, token consumption, and protected actions.
- FR-026-018: Redis may accelerate rate limits and token consumption checks, but Postgres state is authoritative for Zapna actor mappings, capability grants, device posture, proof send-policy decisions, step-up challenges, and consumed step-up tokens.
- FR-026-019: All mutating auth endpoints must require an opaque `Idempotency-Key` header and use the shared V2-004 `idempotency_record` primary key `(tenant_id, scope, key)`. Same header key and matching server canonical `request_hash` returns the stored response; same header key with a non-matching canonical hash returns V2-004 `409 idempotency.key_reuse`. Request IDs, correlation IDs, and client operation IDs are excluded from idempotency scope, hash, replay, and conflict authority.
- FR-026-020: Auth logs, traces, metrics, notifications, audit rows, provider metadata, and client analytics must not contain raw OTP, raw token, raw phone, or full IP address.
- FR-026-021: Step-up target hashes must be computed only from the canonical algorithm in this spec; ad hoc hash inputs or client-provided target hashes are forbidden.
- FR-026-022: Step-up challenge nonce hashes, capability snapshots, target hashes, registry version, and proof verification timestamps must be persisted before a token is issued and rechecked at token consume.
- FR-026-023: Zapna must not persist Kratos refresh tokens, bearer tokens, session cookies, or recovery secrets. Adapter-side duplicate mutation responses still use the shared V2-004 `idempotency_record` for the same `(tenant_id, scope, key)` and server canonical `request_hash`; same-key/non-matching-hash conflicts return V2-004 `409 idempotency.key_reuse`.
- FR-026-024: The rate-limit table in this spec is normative for implementation, QA fixtures, Retry-After behavior, and dashboards.
- FR-026-025: Support recovery and two-person approval are protected workflows in V2-026. Downstream specs may consume their result but may not implement alternate unprotected recovery or approval paths. Runtime execution for these workflows may be deferred, but the policy, registry rows, data contracts, source-of-truth tables, denial behavior, audit requirements, and tests remain in this spec. Until runtime execution ships, every route requiring support recovery or two-person approval must fail closed or remain disabled.
- FR-026-026: Phone parsing and normalization must use a standard libphonenumber-compatible parser that emits canonical E.164 values before HMAC storage, provider dispatch, rate-limit key derivation, or risk checks. Custom regex-only phone parsing is forbidden except for preliminary input shape checks before library normalization. India-specific allow/deny policy, MSG91 routing, DLT constraints, SIM-swap, recycled-number, and phone-risk decisions remain Zapna-owned.
- FR-026-027: Step-up JWT/JWS/JWK operations must use a Go JOSE library or equivalent security-reviewed JOSE implementation. Hand-rolled JWT signing, verification, claim parsing as authority, and decode-only authorization decisions are forbidden. The shared guard must still verify signature, audience, expiry, issuer, `sid`, `did`, `tenant_id`, `action_key`, `capability`, `target_hash`, `nonce_hash`, `challenge_id`, `registry_version`, `jti`, current capability, target ownership, session state, device binding, nonce state, token row state, and registry route pattern before downstream execution.

## Non-Functional Requirements

- OTP send p95 server time excluding provider dispatch enqueue: <= 250 ms when not rate-limited.
- Kratos proof handoff p95: <= 200 ms excluding Kratos provider time.
- Step-up challenge creation p95: <= 300 ms excluding proof delivery provider latency.
- Step-up token consumption p95: <= 80 ms for guard decision excluding downstream business logic.
- Adapter context validation p95: <= 250 ms excluding Kratos network latency.
- Auth endpoints must support at least 500 OTP send attempts per minute in staging load tests while preserving rate-limit correctness.
- All security decisions must be deterministic from persisted state plus current provider result. Client-provided risk labels are ignored.
- Protected actions fail closed when auth DB, audit writer, token signer, number-intelligence provider, proof provider, or registry lookup is unavailable.
- Generated clients must treat all auth problem codes as typed discriminated unions.

## Domain Invariants

- A high-risk action can execute only if a matching registry row exists and the presented token was issued from fresh proof for that exact row.
- Fresh proof is valid only if `proof_verified_at >= challenge.created_at`, `proof_verified_at <= challenge.expires_at`, and the session remains active.
- A proof used for one challenge cannot be replayed into another challenge.
- Login OTP proof is not a standing step-up proof. It may satisfy recent-auth only for low-risk actions when the registry row explicitly allows it.
- Staff, platform, DPO, finance, SRE, and trust-and-safety actions require staff-grade proof. SMS OTP alone is not sufficient for those rows.
- Two-person approval requires two distinct active actors, distinct sessions, distinct device bindings, and independent fresh proofs.
- Phone possession alone cannot recover a risk-locked, recycled-number, recently ported, or DPDP-erased account.
- Rate-limit keys use HMAC phone hashes and IP/network hashes, not raw identifiers.
- A step-up challenge nonce is valid only when the presented nonce hashes to the stored `challenge_nonce_hash`, the JWT `nonce_hash` claim matches the stored value, and the token consumes against the same `challenge_id`.
- Capability is bound twice: the actor must still hold the capability at challenge creation and at token consume, and the token row must contain the same `capability` string as the registry row and JWT claim.
- Step-up tokens are consumed once, even when the downstream protected action later fails validation.
- Session risk can only become stricter without fresh proof. Reducing risk requires a verified proof or support workflow that is itself protected.
- Feature flags may disable challenge creation or protected action entry points, but may not downgrade required proof, target binding, audit, or deny outcomes.

## Data Model

### Kratos identity and session evidence

Kratos owns credentials, login, recovery, verification, MFA/passkeys, sessions, refresh/session lifecycle, and session assurance evidence. Zapna does not persist Kratos raw bearer tokens, refresh tokens, session cookies, OTPs, recovery secrets, or WebAuthn/TOTP secrets.

`ZapnaAuthAdapter` consumes only safe Kratos evidence:

| Field | Type | Requirement |
|---|---|---|
| `kratos_identity_id` | text | Stable Kratos identity reference, mapped to one Zapna actor. |
| `kratos_session_id_hash` | bytea | HMAC of Kratos session ID; raw session ID is never stored in Zapna tables. |
| `assurance_level` | enum | Current Kratos assurance level, including whether a recent second factor was completed. |
| `auth_time`, `authenticated_at`, `expires_at` | timestamptz | Copied from Kratos evidence for freshness checks and support-safe views. |
| `active_methods` | text[] | Safe method names such as `password`, `otp`, `totp`, `webauthn`, or `passkey`; no secrets or provider payloads. |
| `identity_state` | enum | Safe adapter state: `active`, `recovery_pending`, `verification_required`, `disabled`, `unknown`. |

Normative session identifier rule:

- Every `session_id` field in Zapna tables, API paths, audit events, logs, and tests in this spec is a Zapna-local opaque session reference generated or derived by `ZapnaAuthAdapter`, or a Zapna-owned HMAC reference mapped by that adapter.
- The step-up JWT `sid` claim carries this Zapna-local session reference, never a raw Kratos session ID.
- Raw Kratos session IDs may exist only transiently inside the adapter while validating Kratos evidence and deriving `kratos_session_id_hash`; they are never persisted, returned by APIs, placed in JWT claims, logged, or shown in support views.

Adapter constraints:

- One active Zapna actor mapping per Kratos identity unless a future accepted migration defines account merge semantics.
- Any missing, expired, revoked, downgraded, or ambiguous Kratos evidence denies protected actions.
- Adapter audit stores only HMAC prefixes, Zapna-local session references, and safe state names.

### `auth_actor_identity`

Zapna-owned mapping from external identity to local actor, tenant, and platform context.

| Field | Type | Requirement |
|---|---|---|
| `actor_id` | UUID PK | Zapna actor used by downstream services and audit. |
| `kratos_identity_id_hash` | bytea unique | HMAC of Kratos identity ID. |
| `actor_type` | enum | `customer`, `tenant_member`, `platform_member`, `service`. |
| `status` | enum | `active`, `disabled`, `risk_locked`, `pending_review`. |
| `created_at`, `updated_at` | timestamptz | Server timestamps. |

Constraints and indexes:

- Raw Kratos identity ID is not stored.
- `status <> 'active'` denies protected-action challenge creation and token consume.
- Platform support reads use safe views and require case context, capability, fresh proof, and audit.

### `auth_actor_capability`

V1 capability source of truth. Ory Keto is explicitly deferred until relationship complexity requires a dedicated ReBAC service.

| Field | Type | Requirement |
|---|---|---|
| `actor_id` | UUID | References `auth_actor_identity`. |
| `tenant_id` | UUID nullable | Required for tenant-scoped capability grants. |
| `capability` | text | Stable capability string used by route metadata and registry rows. |
| `source` | enum | `tenant_membership`, `platform_membership`, `support_case`, `system_seed`. |
| `status` | enum | `active`, `revoked`, `expired`. |
| `case_id` | UUID nullable | Required for case-scoped platform/support grants. |
| `granted_at`, `expires_at`, `revoked_at` | timestamptz nullable | Lifecycle metadata. |

Constraints and indexes:

- Unique active grant per `(actor_id, tenant_id, capability, case_id)`.
- Role/display names are not authorization.
- `Authorizer` reads this table first in v1; Cerbos and Keto may later sit behind the same interface only after accepted ADR/spec updates.

### `auth_device_binding`

| Field | Type | Requirement |
|---|---|---|
| `id` | UUID PK | Server generated device binding. |
| `actor_id` | UUID | Principal that registered the device. |
| `client_surface` | enum | `customer_app`, `customer_web`, `operator_web`, `admin_web`, `picker_app`, `rider_app`. |
| `binding_secret_hash` | bytea nullable | HMAC of server-issued device secret when public-key binding is unavailable. |
| `public_key_thumbprint` | text nullable | Required for clients that support device public-key binding. |
| `attestation_status` | enum | `verified`, `failed`, `unsupported`, `expired`. |
| `app_version`, `runtime_version` | text | Client version metadata for risk and V2-050 compatibility. |
| `status` | enum | `active`, `rotated`, `lost`, `revoked`, `risk_locked`. |
| `last_seen_ip_hash`, `last_seen_at` | nullable | Safe telemetry only. |

Constraints and indexes:

- Index `(actor_id, status, last_seen_at desc)`.
- High-risk step-up denies `failed`, `lost`, `revoked`, or `risk_locked` devices.

### `auth_proof_send_decision`

Zapna-owned record for the local decision to allow, suppress, or deny a Kratos proof delivery. Kratos owns the actual proof flow, verification state, code attempts, and session creation.

| Field | Type | Requirement |
|---|---|---|
| `id` | UUID PK | Opaque Zapna send decision ID used for audit, rate limits, and support-safe timelines. |
| `kratos_flow_ref_hash` | bytea nullable | HMAC of the Kratos flow reference when Kratos created one; raw flow references are not stored. |
| `tenant_id` | UUID nullable | Present when tenant context is known. |
| `actor_id` | UUID nullable | Null until account lookup is allowed and matched. |
| `phone_hmac` | bytea | HMAC of normalized E.164 phone. |
| `purpose` | enum | `login`, `step_up`, `phone_change`, `account_recovery`. |
| `channel` | enum | `sms`, `whatsapp`, `none_suppressed`, `none_denied`. |
| `status` | enum | `created`, `queued`, `sent`, `suppressed`, `risk_denied`, `provider_unavailable`, `flow_completed`, `expired`. |
| `provider_message_ref_hash` | bytea nullable | HMAC of provider reference when available; raw provider payload is not stored. |
| `risk_decision_id` | UUID | References the decision used to allow, suppress, or deny dispatch. |
| `created_at` | timestamptz | Server creation time used for indexes, freshness, and timing parity. |
| `expires_at` | timestamptz | Local send-policy expiry, normally aligned to the Kratos proof flow TTL. |

Constraints and indexes:

- Index `(phone_hmac, purpose, created_at desc)`.
- Partial index on active send decisions by `(phone_hmac, purpose)` for cleanup.
- Raw phone, raw OTP, Kratos flow payloads, and provider payloads are forbidden.

### `auth_phone_risk`

| Field | Type | Requirement |
|---|---|---|
| `phone_hmac` | bytea PK | HMAC of normalized E.164 phone. |
| `risk_state` | enum | `clear`, `manual_monitoring`, `recent_port`, `recycled_suspected`, `blocklisted`, `dpdp_phone_lock`, `provider_unknown`, `support_review`, `denied`. |
| `risk_reasons` | text[] | Safe reason codes only. |
| `source` | enum | `msg91_hlr`, `manual`, `support_recovery`, `dpdp_erasure_pipeline`, `fraud_signal`, `phone_change`, `provider_outage`. |
| `effective_until` | timestamptz nullable | Required for temporary risk states. |
| `last_checked_at` | timestamptz | Last provider or manual evaluation. |

Constraints and indexes:

- Index `(risk_state, effective_until)`.
- `manual_monitoring` is a post-review risk state that allows only explicitly permitted low-risk auth flows and keeps heightened logging/support visibility until cleared by a later protected review.
- `dpdp_phone_lock` is owned by the DPDP erasure/phone-lock workflow and cannot be lowered by support recovery, phone change, or provider retry paths.
- `source` values name the producer of the decision; `dpdp_phone_lock` is a `risk_state`, not a `source`.
- Updates emit `auth.phone_risk.changed`.

### `auth_phone_blocklist`

| Field | Type | Requirement |
|---|---|---|
| `phone_hmac` | bytea PK | HMAC of normalized E.164 phone. |
| `reason` | enum | `fraud`, `abuse`, `chargeback`, `dpdp_erasure`, `manual_security`, `recycled_number`. |
| `blocked_by_actor_id` | UUID nullable | Null only for automated DPDP or fraud system action. |
| `case_id` | UUID nullable | Required for manual support/security blocks. |
| `blocked_at` | timestamptz | Server time. |
| `expires_at` | timestamptz nullable | Null means permanent. |

Constraints and indexes:

- Index `(expires_at)` where not null.
- Manual inserts require capability `auth.phone_blocklist.write`, fresh staff proof, reason, and audit.

### `auth_step_up_action`

This table is seeded by migration and is the canonical registry.

| Field | Type | Requirement |
|---|---|---|
| `action_key` | text PK | Stable snake-case registry key generated into Go and TypeScript artifacts; handwritten literals outside migration seeds, fixtures, and generated outputs are forbidden. |
| `owner_spec_id` | text | Spec that owns downstream business logic. |
| `capability` | text | Capability required before proof challenge is created. |
| `allowed_actor_types` | text[] | Actor classes allowed to request the action. |
| `proof_policy` | enum | `customer_otp_device`, `customer_old_and_new_phone_device`, `staff_totp_or_webauthn`, `staff_strong_plus_two_person`, `customer_or_staff_strong`. |
| `ttl_seconds` | integer | 60 to 300 inclusive. |
| `target_binding` | enum | `none`, `actor`, `tenant`, `resource`, `case`. |
| `two_person_policy` | enum | `not_required`, `required`, `conditional_by_payload`. |
| `route_patterns` | text[] | Exact protected route patterns that may consume this action. |
| `audit_event` | text | Event emitted on challenge, issuance, consume, and denial. |
| `enabled` | boolean | False disables new challenges, not guard enforcement. |
| `enforcement_mode` | enum | `shadow`, `enforce`, `disabled`; production protected routes may execute only in `enforce`. |
| `registry_version` | integer | Monotonic migration version exported with generated Go guard metadata and TypeScript constants, then persisted on challenges/tokens. |
| `disabled_at`, `disabled_reason`, `disabled_by_actor_id` | nullable | Required when `enforcement_mode = 'disabled'` outside initial migration seed. |

Constraints and indexes:

- Check `ttl_seconds between 60 and 300`.
- `route_patterns` must be non-empty unless `enabled = false` for a future action.
- CI route-diff test fails when protected routes and registry rows diverge.
- Initial migration seeds `enabled = false`, `enforcement_mode = 'shadow'`, and `registry_version = 1`; production enablement changes rows only through security-reviewed migrations.

### `auth_step_up_challenge`

| Field | Type | Requirement |
|---|---|---|
| `id` | UUID PK | Challenge ID. |
| `action_key` | text | References `auth_step_up_action`. |
| `capability` | text | Snapshot of registry capability required at creation and later compared with token/JWT claims. |
| `registry_version` | integer | Registry version used to evaluate challenge creation. |
| `tenant_id` | UUID nullable | Required when registry target binding is tenant or resource. |
| `actor_id` | UUID | Current session actor. |
| `session_id` | UUID | Current active Zapna-local opaque session reference; never a raw Kratos session ID. |
| `device_binding_id` | UUID nullable | Required for high-risk actions unless admin web has approved device posture. |
| `target_type`, `target_id`, `target_hash` | text | Target binding values; hash included in token. |
| `case_id` | UUID nullable | Required for support, DPO, compliance, and admin cross-tenant actions. |
| `risk_decision_id` | UUID | Decision snapshot. |
| `challenge_nonce_hash` | bytea | HMAC of the server-generated raw challenge nonce returned once to the client. |
| `nonce_version` | text | `step-up-nonce-v1` until a migration changes nonce canonicalization. |
| `proof_method` | enum nullable | `otp`, `totp`, `webauthn`, `two_person`. |
| `status` | enum | `created`, `proof_pending`, `proof_verified`, `token_issued`, `consumed`, `expired`, `denied`, `cancelled`. |
| `created_at` | timestamptz | Server creation time used for freshness and active-challenge uniqueness. |
| `expires_at` | timestamptz | Challenge expiry. |
| `proof_verified_at` | timestamptz nullable | Required before token issuance. |
| `proof_attempt_count` | integer | Max 5 proof verification attempts per challenge. |

Constraints and indexes:

- Index `(actor_id, action_key, created_at desc)`.
- Unique active challenge per `(session_id, action_key, target_hash)` until expiry.

### `auth_step_up_token`

| Field | Type | Requirement |
|---|---|---|
| `jti_hash` | bytea PK | HMAC of step-up JWT `jti`. |
| `challenge_id` | UUID | References `auth_step_up_challenge`. |
| `action_key` | text | Denormalized for fast guard checks. |
| `capability` | text | Must equal registry, challenge, and JWT capability claim. |
| `registry_version` | integer | Registry version used at token issuance. |
| `session_id`, `device_binding_id` | UUID nullable | Must match current Zapna-local request session and device binding. |
| `tenant_id` | UUID nullable | Must match protected route target. |
| `target_hash` | text | Must match protected route target. |
| `challenge_nonce_hash` | bytea | Must equal challenge row and JWT `nonce_hash` claim. |
| `status` | enum | `issued`, `consumed`, `expired`, `revoked`. |
| `issued_at`, `expires_at`, `consumed_at` | timestamptz | Token lifecycle. |
| `consuming_request_id` | text nullable | Set on consumption. |

Constraints and indexes:

- Token consume is a single SQL update: `status = 'issued' and expires_at > now()`.
- Partial index on unexpired issued tokens for cleanup.
- Consume also verifies current actor capability, registry row, route pattern, registry `enforcement_mode = 'enforce'`, `capability`, `target_hash`, `tenant_id`, `session_id`, `device_binding_id`, `challenge_id`, and `challenge_nonce_hash` before downstream logic runs.

### `auth_security_event`

Append-only audit and security event stream for auth decisions.

Safe fields only: `event_id`, `schema_version`, `event_name`, `tenant_id`, `actor_id`, `session_id`, `device_binding_id`, `phone_hmac`, `ip_hash`, `action_key`, `target_hash`, `case_id`, `request_id`, `idempotency_record_ref_hash`, `result`, `reason_code`, `risk_level`, `created_at`. Any `session_id` value is the Zapna-local opaque session reference defined above.

`schema_version` starts at `auth-security-event-v1`. Additive fields require a minor migration note and dual-read export for 30 days. Renames, removals, or semantic changes require a new version value, dashboard update, and V2-052 export compatibility test.

Forbidden fields: raw phone, raw OTP, raw token, full IP address, provider secrets, private keys, full provider payload, full user agent when it contains unique identifiers.

### `auth_two_person_approval`

Durable lifecycle for actions whose registry row requires requester/approver separation.

| Field | Type | Requirement |
|---|---|---|
| `request_id` | UUID PK | Server generated approval request. |
| `action_key` | text | Registry action being approved. |
| `target_hash` | text | Same canonical target hash as the protected action. |
| `tenant_id`, `case_id` | UUID nullable | Required according to registry target binding. |
| `requester_actor_id`, `requester_session_id`, `requester_device_binding_id` | UUID | Actor/Zapna-local session/device that requested the protected mutation. |
| `approver_actor_id`, `approver_session_id`, `approver_device_binding_id` | UUID nullable | Distinct actor/Zapna-local session/device required before approval. |
| `requester_step_up_token_jti_hash`, `approver_step_up_token_jti_hash` | bytea nullable | Proof records for each side. |
| `status` | enum | `requested`, `pending_approval`, `approved`, `rejected`, `expired`, `cancelled`, `executed`. |
| `created_at`, `expires_at`, `approved_at`, `executed_at` | timestamptz nullable | `expires_at` is at most 15 minutes after creation. |
| `reason_code` | text nullable | Safe reason for rejection, expiry, or cancellation. |

Constraints and indexes:

- Check `requester_actor_id <> approver_actor_id` before `approved`.
- Unique active approval per `(action_key, target_hash, requester_actor_id)` until terminal.
- Approval consume and downstream execution occur in one transaction or the approval remains `approved` but unexecuted for retry.
- If two-person approval runtime execution is deferred, registry rows and route metadata may still exist, but any route requiring approval must return a stable denial or remain disabled; it must not execute the downstream mutation without an executed approval row and audit event.

### `auth_support_recovery_case`

V2-026 owns the auth risk-unlock portion of support recovery; V2-055 may own downstream phone/account business changes only after this case reaches `executed`.

| Field | Type | Requirement |
|---|---|---|
| `case_id` | UUID PK | Platform case context; raw phone/account details live outside auth tables. |
| `phone_hmac` | bytea | HMAC of the phone under review. |
| `target_actor_id` | UUID nullable | Required once an account match is authorized for support display. |
| `risk_state_before`, `risk_state_after` | enum | Safe risk states only. |
| `requester_actor_id`, `approver_actor_id` | UUID nullable | Distinct platform members for open and approval. |
| `status` | enum | `opened`, `awaiting_evidence`, `pending_second_approval`, `approved`, `executed`, `denied`, `rolled_back`, `expired`. |
| `evidence_refs` | text[] | Safe references to evidence records; no raw documents or phone values. |
| `created_at`, `expires_at`, `approved_at`, `executed_at`, `rolled_back_at` | timestamptz nullable | Cases expire after 24 hours if not executed. |
| `rollback_reason` | text nullable | Required when status is `rolled_back`. |

Constraints and indexes:

- `support_recovery_risk_unlock` requires capability `support.auth_recovery.risk_unlock`, staff strong proof, two-person approval, case status `approved`, and immutable audit.
- Execution may lower `auth_phone_risk` only from `support_review`, `recent_port`, or `recycled_suspected` to `clear` or `manual_monitoring`; `blocklisted`, `dpdp_phone_lock`, and `denied` are denied for support recovery and require the owning blocklist, DPDP erasure/phone-lock, or fraud workflow.
- Rollback restores the locked `risk_state_before` value unless a stricter owning workflow state such as `blocklisted`, `dpdp_phone_lock`, or `denied` has since been applied, revokes sessions created after `executed_at`, and emits `auth.support_recovery.rolled_back`.
- If support recovery runtime execution is deferred, the table, registry rows, API contract, denial codes, audit event schemas, and rollback contract remain required. Any affected route must fail closed or stay disabled until the runtime path can write the case, approval, risk, session, and audit changes transactionally.

## Target Hash and Nonce Canonicalization

Protected route handlers must load the target object from the owning source of truth before challenge creation and again before token consume. Clients never send `target_hash`, `tenant_id`, `owner_actor_id`, or capability as authority.

### Target hash algorithm

1. Load the target object and derive the canonical fields below.
2. Build the exact JSON object with keys in this order: `action_key`, `actor_id`, `binding`, `case_id`, `owner_actor_id`, `target_id`, `target_type`, `tenant_id`, `v`.
3. Serialize as UTF-8 JSON with no whitespace, lowercase UUID strings, JSON `null` for absent nullable fields, and no Unicode normalization beyond stored source-of-truth values.
4. Compute `HMAC-SHA256(pepper, canonical_json)` using KMS pepper purpose `auth_target_hash`.
5. Store and compare the string `v1:<pepper_id>:<base64url_no_padding(hmac)>`.

| Binding | Required canonical fields | Source of truth | Deny when |
|---|---|---|---|
| `none` | `target_type = "none"`, `target_id = "none"`, nullable fields `null` | Registry row only | Route requires a target but row is `none`. |
| `actor` | `actor_id`, `owner_actor_id = actor_id`, `target_type = "actor"`, `target_id = actor_id` | Current authenticated actor loaded from session | Target actor differs from session actor or support case. |
| `tenant` | `tenant_id`, `target_type = "tenant"`, `target_id = tenant_id` | Tenant membership/target lookup | Client tenant differs from loaded target tenant or actor lacks capability in tenant. |
| `resource` | `tenant_id` when resource is tenant-scoped, `owner_actor_id` when customer-owned, `target_type`, `target_id` | Owning domain table for payment, address, export, team, policy, or credential record | Resource missing, soft-deleted, cross-tenant, or not owned by actor/case. |
| `case` | `case_id`, `target_type = "platform_case"`, `target_id = case_id` | Platform case service with active case and actor assignment | Case is absent, expired, not assigned, or does not authorize the requested object. |

Pepper rotation is dual-read and single-write: new challenges use the active pepper id; token consume recomputes with the pepper id embedded in the stored `target_hash`; retired peppers remain decryptable for 10 minutes after the last possible token expiry, then cleanup expires any remaining challenge/token rows for that pepper. If KMS cannot return the required pepper, challenge creation and consume fail closed with `auth.step_up_unavailable`.

Golden target hash vectors use pepper id `test`, pepper bytes `auth-target-test-pepper-v1`, and the algorithm above.

| Name | Canonical JSON | Expected target hash |
|---|---|---|
| Actor | `{"action_key":"account_delete","actor_id":"11111111-1111-4111-8111-111111111111","binding":"actor","case_id":null,"owner_actor_id":"11111111-1111-4111-8111-111111111111","target_id":"11111111-1111-4111-8111-111111111111","target_type":"actor","tenant_id":null,"v":"auth-target-v1"}` | `v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs` |
| Tenant | `{"action_key":"payout_config_change","actor_id":"22222222-2222-4222-8222-222222222222","binding":"tenant","case_id":null,"owner_actor_id":null,"target_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","target_type":"tenant","tenant_id":"aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa","v":"auth-target-v1"}` | `v1:test:DoMwDKF_6ZBYtFFekYWNDxRaHI44bV5ud1DBB5lNznA` |
| Resource | `{"action_key":"payment_method_remove","actor_id":"33333333-3333-4333-8333-333333333333","binding":"resource","case_id":null,"owner_actor_id":"33333333-3333-4333-8333-333333333333","target_id":"pm_01HZY9R6W5R8H4M7VJ1N2Q3P4A","target_type":"payment_method","tenant_id":null,"v":"auth-target-v1"}` | `v1:test:280mJqnv1rmw_uDrqfuY4WNdMT89ynzJlkzAf_XF61Q` |
| Case | `{"action_key":"compliance_query_run","actor_id":"44444444-4444-4444-8444-444444444444","binding":"case","case_id":"case_01HZY9R6W5R8H4M7VJ1N2Q3P4B","owner_actor_id":null,"target_id":"case_01HZY9R6W5R8H4M7VJ1N2Q3P4B","target_type":"platform_case","tenant_id":null,"v":"auth-target-v1"}` | `v1:test:E7LEQWV0PkvgAlzWqdJ4RCrDp_nQZDSGzG198fRrEz0` |

### Step-up nonce contract

Challenge creation generates a 128-bit CSPRNG nonce, returns the base64url value once as `nonce`, and stores only `challenge_nonce_hash = HMAC-SHA256(auth_nonce_pepper, "auth-step-up-nonce-v1:<challenge_id>:<nonce>")` as `v1:<pepper_id>:<base64url_no_padding(hmac)>`. Step-up verify requests must echo `challenge_nonce`; token issuance copies the hash into the JWT `nonce_hash` claim and `auth_step_up_token.challenge_nonce_hash`; token consume compares all three values.

| Challenge ID | Nonce | Test pepper | Expected nonce hash |
|---|---|---|---|
| `aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee` | `MDEyMzQ1Njc4OWFiY2RlZg` | `auth-nonce-test-pepper-v1` | `v1:test:HsIsSRrL8OyInSNdHWIpFIkxUCs7E70_Sjdrh-K9IMc` |
| `ffffffff-1111-4222-8333-444444444444` | `AAECAwQFBgcICQoLDA0ODw` | `auth-nonce-test-pepper-v1` | `v1:test:SxJbDBAhXJoA9SB_F0E1XfVynGO-R8UIdk-YQ02cqPY` |

Nonce mismatch, missing nonce, reused proof with another challenge, or JWT `nonce_hash` mismatch returns `auth.step_up_nonce_mismatch`, emits `auth.step_up.denied`, and never issues or consumes a token.

### Step-up JOSE signing profile

Step-up tokens are compact JWT/JWS values signed by Zapna only after the challenge row, proof verification timestamp, nonce hash, target hash, registry version, and token row are durably written.

- `iss` is the configured Zapna auth issuer for the environment, anchored at the Storefront API auth boundary such as `https://<api-host>/v1/auth`; verifiers compare it exactly against configuration and never against client input.
- `aud` must be exactly `step_up`. Step-up keys are separate from `customer`, `operator`, `rider`, `platform`, `onboarding`, `pos`, and `ws` audience keys.
- Allowed `alg` is `EdDSA` with Ed25519 keys only. `none`, `HS*`, `RS*`, mixed-audience keys, and algorithm fallback are forbidden.
- Public verification keys are published at `/v1/auth/.well-known/jwks.json` and mirrored into the internal verifier keyset used by the Storefront API guard. Step-up JWKs use `kty = OKP`, `crv = Ed25519`, `use = sig`, `alg = EdDSA`, and a required `kid`.
- Every token header must include `kid`. Verifiers select only a key whose `kid`, audience binding, `alg`, and issuer match the step-up profile; unknown or missing `kid` fails closed and never falls back to a default key.
- Rotation publishes the new verification key before signing with its `kid`; retired verification keys remain available for the maximum registry `ttl_seconds` plus 60 seconds, then any remaining issued tokens for that `kid` are expired or revoked.
- Required claims are `iss`, `aud`, `iat`, `nbf`, `exp`, `jti`, `sid`, `did`, `tenant_id` when applicable, `action_key`, `capability`, `target_hash`, `nonce_hash`, `challenge_id`, and `registry_version`. `sid` is the Zapna-local opaque session reference defined in this spec, not a raw Kratos session ID.
- Server time is authoritative. Verification may allow clock skew leeway of at most 30 seconds for `iat`, `nbf`, and `exp`, but the Postgres challenge/token row expiry and consumed/revoked status checks receive no leeway extension.
- Decode-only claim reads are allowed only for non-authoritative diagnostics. A decoded token, a valid signature, or a valid Kratos assurance event is never sufficient by itself; the shared guard must still perform all DB-backed registry, challenge, token, session, device, nonce, target, capability, and audit checks before downstream execution.

## Rate Limits and Redis Degraded Mode

Redis is the primary short-window counter store. Postgres is the authoritative fallback for buckets marked `postgres_fallback = yes`; buckets marked `fail_closed` deny while Redis is unavailable. All bucket keys are HMACed and contain no raw phone, token, full IP, or user-agent values. `Retry-After` is the maximum seconds until every exceeded bucket would have quota again, capped at 3600 seconds except daily OTP buckets, which may return up to 86400 seconds.

| Flow | Bucket key | Window | Limit | Counter source | Redis unavailable | Error |
|---|---|---:|---:|---|---|---|
| OTP send | `phone_hmac + purpose` | 10 min | 3 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| OTP send | `phone_hmac + purpose` | 24 h | 10 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| OTP send | `ip_network_hash + purpose` | 10 min | 20 | Redis | Fail closed | `auth.rate_limited` |
| OTP send | `device_binding_id/client_fingerprint + purpose` | 10 min | 5 | Redis | Fail closed | `auth.rate_limited` |
| Proof resend | `proof_send_decision_id` | 30 sec | 1 | Redis + send decision row | Postgres fallback | `auth.rate_limited` |
| Proof verify handoff | `kratos_flow_ref_hash` | proof flow TTL | 5 | Kratos flow state + Zapna audit counter | Fail closed if Kratos unavailable | `auth.otp_max_attempts` |
| Proof verify handoff | `phone_hmac + purpose` | 10 min | 10 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| Identity adapter context | `kratos_session_id_hash` | 60 sec | 60 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| Step-up challenge create | `actor_id + action_key` | 10 min | 3 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| Step-up challenge create | `target_hash + action_key` | 30 min | 5 | Redis + Postgres audit counter | Postgres fallback | `auth.rate_limited` |
| Step-up proof verify | `challenge_id` | challenge TTL | 5 | Challenge row | Postgres fallback | `auth.step_up_proof_invalid` |
| Step-up token consume denials | `actor_id + action_key + target_hash` | 5 min | 10 | Redis | Fail closed | `auth.rate_limited` |
| Support recovery risk unlock | `case_id` | 24 h | 3 approval attempts | Postgres case row | Postgres fallback | `auth.rate_limited` |

The Postgres fallback must pass a staging capacity drill at 500 OTP sends/minute, 100 step-up challenge creates/minute, and 200 adapter-context checks/minute for 15 minutes with p95 under 2x normal SLO and no missed hard limits. If that drill fails, the corresponding feature flag cannot advance past staging.

## Step-Up Action Registry

Initial required registry rows:

Decision batch 07 ownership note, 2026-06-15: V2-026 does not own the `risk.list.write` business capability. V2-026 owns fresh-proof and step-up enforcement for the protected action row; V2-043 is the canonical owner of the risk list write contract, route behavior, permission predicates, audit events, and tests. The `risk_list_write` row below must therefore stay owner `V2-043` and must not create a duplicate capability-registry owner.

| Action key | Owner | Capability | Actors | Proof policy | TTL | Target | Two-person | Protected routes |
|---|---|---|---|---|---:|---|---|---|
| `account_delete` | V2-027 | `customer.account.delete` | customer | `customer_otp_device` | 180 | actor | `not_required` | `DELETE /v1/users/me` |
| `payment_method_remove` | V2-012 | `customer.payment_method.delete` | customer | `customer_otp_device` | 180 | resource | `not_required` | `DELETE /v1/users/me/payment-methods/{token_id}` |
| `address_delete` | V2-010 | `customer.address.delete` | customer | `customer_otp_device` | 180 | resource | `not_required` | `DELETE /v1/users/me/addresses/{address_id}` |
| `phone_number_change_commit` | V2-055 | `customer.phone.change` | customer | `customer_old_and_new_phone_device` | 120 | actor | `not_required` | `POST /v1/users/me/phone-change/{request_id}/commit` |
| `support_recovery_risk_unlock` | V2-026/V2-055 | `support.auth_recovery.risk_unlock` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock` |
| `payout_config_change` | V2-030 | `tenant.payout_config.write` | tenant_member, platform_member | `staff_totp_or_webauthn` | 120 | tenant | `conditional_by_payload` | `PUT /v1/tenants/{tenant_id}/payout-config` |
| `platform_config_pricing_write` | V2-030/V2-039 | `platform.config.pricing.write` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `PUT /v1/platform/config/pricing/{key}` |
| `team_member_suspend` | V2-030 | `platform.team.suspend` | platform_member | `staff_totp_or_webauthn` | 180 | resource | `conditional_by_payload` | `POST /v1/platform/team/{member_id}/suspend` |
| `two_person_approve` | V2-030 | `governance.approval.approve` | tenant_member, platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/platform/admin-requests/{request_id}/approve` |
| `risk_list_write` | V2-043 | `risk.list.write` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `conditional_by_payload` | `POST /v1/admin/risk/lists/{list_id}/entries` |
| `legal_hold_write` | V2-052 | `legal_hold.write` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/legal-holds` |
| `compliance_query_run` | V2-052 | `compliance.query.run` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/compliance/queries` |
| `customer_data_export_download` | V2-053 | `customer.data_export.download` | customer | `customer_otp_device` | 120 | resource | `not_required` | `POST /v1/users/me/data-exports/{export_id}/download-session` |
| `session_logout_all` | V2-026 | `auth.session.logout_all_own` | customer, tenant_member, platform_member | `customer_or_staff_strong` | 120 | actor | `not_required` | `POST /v1/auth/logout-all` |
| `session_read_any` | V2-026 | `auth.session.read_any` | platform_member | `staff_totp_or_webauthn` | 120 | case | `not_required` | `GET /v1/auth/sessions` |
| `session_revoke_any` | V2-026 | `auth.session.revoke_any` | platform_member | `staff_totp_or_webauthn` | 120 | case | `not_required` | `DELETE /v1/auth/sessions/{session_id}` |
| `customer_data_export_on_behalf` | V2-053 | `dpo.customer_export.on_behalf` | platform_member | `staff_strong_plus_two_person` | 120 | case | `required` | `POST /v1/admin/customer-data-exports/{request_id}/approve` |
| `tenant_data_export_download` | V2-061 | `tenant.data_export.download` | tenant_member, platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `POST /v1/operator/tenant-exports/{export_id}/download-session` |
| `csam_evidence_view` | V2-022 | `trust_safety.evidence.view` | platform_member | `staff_strong_plus_two_person` | 60 | case | `required` | `POST /v1/admin/trust-safety/evidence/{case_id}/view-session` |
| `gstn_credential_update` | V2-040 | `tenant.gstn_credentials.write` | tenant_member | `staff_totp_or_webauthn` | 120 | tenant | `conditional_by_payload` | `PUT /v1/operator/gstn-credentials` |
| `network_policy_change` | V2-030 | `platform.network_policy.write` | platform_member | `staff_strong_plus_two_person` | 120 | resource | `required` | `PUT /v1/admin/network-policy/{policy_id}` |
| `supermarket_activate` | V2-074 | `platform.supermarket.activate` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/activate`; `CLI cmd/supermarket-onboarding activate` |
| `supermarket_reject` | V2-074 | `platform.supermarket.reject` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/reject`; `CLI cmd/supermarket-onboarding reject` |
| `supermarket_pause` | V2-074 | `platform.supermarket.pause` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/pause`; `CLI cmd/supermarket-onboarding pause` |
| `supermarket_close` | V2-074 | `platform.supermarket.close` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/onboarding/supermarkets/{store_id}/close`; `CLI cmd/supermarket-onboarding close` |
| `catalog_taxonomy_category_create` | V2-024 | `platform.catalog_taxonomy.create` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/admin/catalog/taxonomy/categories`; `CLI cmd/catalog-taxonomy create-category` |
| `catalog_taxonomy_category_update` | V2-024 | `platform.catalog_taxonomy.update` | platform_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `PATCH /v1/admin/catalog/taxonomy/categories/{category_id}`; `CLI cmd/catalog-taxonomy update-category` |
| `catalog_import_approve` | V2-025 | `catalog.import.approve` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/approve` |
| `catalog_import_apply` | V2-025 | `catalog.import.apply` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/apply` |
| `catalog_import_repair` | V2-025 | `catalog.import.repair` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/catalog-import/runs/{import_run_id}/repair` |
| `delivery_cod_deposit_confirm` | V2-028 | `operator.cod_custody.confirm` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/delivery-tasks/{task_id}/deposit-confirmed` |
| `delivery_return_disposition` | V2-028 | `operator.return_disposition.write` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/delivery-tasks/{task_id}/return-disposition` |
| `stock_count_approve` | V2-057 | `operator.stock_count.approve` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/stock-counts/{session_id}/approve` |
| `fulfilment_window_template_create` | V2-071 | `operator.fulfilment_window_template.write` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/fulfilment-window-templates` |
| `fulfilment_window_close` | V2-071 | `operator.fulfilment_window.close` | tenant_member | `staff_totp_or_webauthn` | 120 | resource | `not_required` | `POST /v1/operator/fulfilment-windows/{slot_id}/close` |

Deferred/future action note: `account_merge` is intentionally excluded from the initial registry seed rows, generated Go guard metadata, generated TypeScript UI/client constants, and active route metadata.
V2-055 treats account merge as a non-goal/future policy, so this spec must not activate an account-merge route such as `POST /v1/admin/account-merge/{case_id}/commit`.
A future accepted account-merge spec or ADR must own the action and supply route metadata, target hash semantics, shared guard tests, denial and audit coverage, and oasdiff/Spectral gates before any account-merge mutation route can ship.
Until then, attempted account-merge routes must be absent or fail closed as unregistered or disabled; they must never bypass the registry and shared guard.

Future action rows must be added by migration, reviewed by security, and covered by route-diff, permission, and negative tests before the owning route can ship.

Proof policy semantics:

| Proof policy | Required proof |
|---|---|
| `customer_otp_device` | Customer OTP from an allowed channel plus same active device binding. |
| `customer_old_and_new_phone_device` | Existing factor proof, new phone proof, and same active device binding for phone-change commit. |
| `staff_totp_or_webauthn` | Platform/tenant staff TOTP or WebAuthn/passkey; SMS OTP is denied. |
| `staff_strong_plus_two_person` | Staff TOTP or WebAuthn/passkey plus an approved `auth_two_person_approval` with a distinct approver. |
| `customer_or_staff_strong` | Customer OTP plus same device for own-actor sessions, or staff TOTP/WebAuthn when the actor is staff. |

Two-person policy semantics:

| Two-person policy | Required behavior |
|---|---|
| `not_required` | No approval row is required unless another guard explicitly requires it for the request. |
| `required` | `auth_two_person_approval.status = approved` is required before downstream mutation. |
| `conditional_by_payload` | Request payload classifier owned by the route owner decides whether approval is required; the classifier result is audited and covered by contract tests. |

## API Contract

All endpoints return a request identifier. `X-Request-ID`, `X-Correlation-ID`, and client operation identifiers are optional correlation inputs; ingress generates missing values and excludes all correlation values from idempotency authority. All mutating endpoints require the opaque `Idempotency-Key` header. Errors use `application/problem+json` with fields `type`, `title`, `status`, `code`, `request_id`, and optional safe `details`.

### Stable problem codes

This table is the source of truth for auth problem codes. Endpoint text, generated clients, UI states, rollback plans, analytics, and tests must use these exact names.

| Code | HTTP | Producer | Meaning and safe details |
|---|---:|---|---|
| `auth.rate_limited` | 429 | Rate limiter | Request exceeded one or more configured buckets; include `retry_after_seconds`. |
| `auth.provider_unavailable_fail_closed` | 503 | OTP/number-intelligence/provider gate | External proof or risk provider is unavailable and the path cannot proceed safely. |
| `auth.device_risk_locked` | 403 | Device/session risk gate | Device or session posture blocks auth-sensitive flow. |
| `auth.invalid_phone_format` | 400 | OTP send | Phone cannot be normalized to supported E.164 form. |
| `auth.unsupported_client_version` | 426 | Version gate | Client version is below V2-050 minimum. |
| `auth.otp_invalid` | 400 | Kratos proof handoff | OTP proof is wrong or suppressed; does not disclose account existence. |
| `auth.otp_expired` | 400 | Kratos proof handoff | Kratos proof flow expired by server time. |
| `auth.otp_max_attempts` | 429 | Kratos proof handoff | Proof flow exhausted allowed attempts. |
| `auth.otp_risk_denied` | 403 | Proof send-policy gate | Phone/device/session risk denied proof dispatch or completion. |
| `auth.device_binding_failed` | 403 | Adapter/device proof | Device binding proof failed or mismatched. |
| `auth.audit_unavailable` | 503 | Audit writer | Required audit event could not be persisted. |
| `idempotency.key_reuse` | 409 | V2-004 idempotency layer | Same `Idempotency-Key` header used with a non-matching server canonical `request_hash`. |
| `auth.identity_session_invalid` | 401 | ZapnaAuthAdapter | Kratos session evidence is missing, expired, revoked, downgraded, or ambiguous. |
| `auth.identity_adapter_unavailable` | 503 | ZapnaAuthAdapter | Kratos or adapter verification is unavailable; protected actions fail closed. |
| `auth.identity_reauthentication_required` | 403 | ZapnaAuthAdapter | Kratos assurance evidence is valid for login but too old or too weak for the requested protected action. |
| `auth.step_up_required` | 403 | Protected route guard | Valid step-up token is missing for a registered protected route; include safe `action_key` and allowed proof method classes. |
| `auth.step_up_action_not_registered` | 403 | Registry guard | Route/action has no registry row. |
| `auth.step_up_action_disabled` | 403 | Registry guard | Registry row is disabled or not in enforce mode. |
| `auth.capability_denied` | 403 | Capability guard | Actor lacks required capability at creation or consume. |
| `auth.step_up_target_not_owned` | 403 | Target guard | Server-loaded target is not authorized for actor, tenant, or case. |
| `auth.step_up_target_mismatch` | 403 | Target guard | Token target hash does not match server-loaded target. |
| `auth.step_up_fresh_proof_required` | 403 | Step-up verify | Token issuance attempted without proof verified after challenge creation. |
| `auth.step_up_fresh_proof_unavailable` | 503 | Proof provider/risk gate | Required fresh proof method cannot be completed safely. |
| `auth.step_up_nonce_mismatch` | 403 | Step-up verify/consume | Challenge nonce, stored nonce hash, or JWT nonce hash mismatch. |
| `auth.step_up_proof_invalid` | 400 | Step-up verify | TOTP/WebAuthn/OTP proof failed after timing-safe path. |
| `auth.step_up_token_consumed` | 403 | Protected route guard | Step-up token was already consumed or revoked. |
| `auth.step_up_token_expired` | 403 | Protected route guard | Step-up token expired by server time. |
| `auth.step_up_unavailable` | 503 | Registry/KMS/DB/audit guard | Registry, KMS pepper, token signer, audit writer, or auth DB proof is unavailable. |
| `auth.sim_swap_risk` | 403 | Phone risk gate | Recent SIM-swap/port-out risk requires support or alternate proof. |
| `auth.recycled_number_risk` | 403 | Phone risk gate | Recycled-number risk requires support recovery. |
| `auth.case_required` | 403 | Support/admin guard | Case context is missing or invalid. |
| `auth.two_person_required` | 403 | Approval guard | Registry policy requires distinct second approver. |
| `auth.two_person_same_actor_denied` | 403 | Approval guard | Requester and approver are the same actor/session/device. |
| `auth.support_recovery_not_approved` | 403 | Support recovery guard | Support recovery case is not approved or has expired. |

### `POST /v1/auth/otp/send`

Auth: public Zapna pre-check before the Kratos proof flow, subject to attestation/device risk where available.

Request:

```json
{
  "phone_e164": "+919999999999",
  "purpose": "login",
  "tenant_hint": "optional-public-tenant-slug",
  "register_if_missing": false,
  "client_surface": "customer_app"
}
```

Response is always `202` for accepted and suppressed non-error paths:

```json
{
  "proof_flow_ref": "opaque-kratos-flow-ref",
  "delivery_hint": "if_allowed",
  "expires_in_seconds": 300,
  "retry_after_seconds": 30
}
```

Stable errors: `auth.rate_limited`, `auth.provider_unavailable_fail_closed`, `auth.device_risk_locked`, `auth.invalid_phone_format`, `auth.unsupported_client_version`.

### `POST /v1/auth/otp/verify`

Auth: public for login when completing a Kratos proof flow; current Kratos session evidence is required for step-up or phone change verification when tied to a session.

Request:

```json
{
  "proof_flow_ref": "opaque-kratos-flow-ref",
  "otp_code": "123456",
  "device_binding_proof": "opaque-client-proof"
}
```

Response for login:

```json
{
  "identity_context": {
    "actor_id": "uuid",
    "actor_type": "customer",
    "assurance_level": "aal1",
    "risk_level": "low",
    "expires_at": "timestamp"
  }
}
```

Stable errors: `auth.otp_invalid`, `auth.otp_expired`, `auth.otp_max_attempts`, `auth.otp_risk_denied`, `auth.device_binding_failed`, `auth.identity_adapter_unavailable`, `auth.audit_unavailable`.

### `POST /v1/auth/session/context`

Auth: current Kratos browser or native session evidence.

Request:

```json
{
  "client_surface": "customer_app",
  "device_binding_proof": "opaque-client-proof"
}
```

Response:

```json
{
  "actor_id": "uuid",
  "actor_type": "customer",
  "tenant_id": "uuid-or-null",
  "device_binding_id": "uuid",
  "assurance_level": "aal1",
  "capabilities": ["customer.account.read"],
  "expires_at": "timestamp"
}
```

Behavior: validates Kratos evidence, updates safe Zapna device posture, loads Postgres-backed capabilities, and returns only Zapna-owned public context. It never returns Kratos raw session IDs, bearer tokens, refresh tokens, cookies, provider payloads, or recovery secrets.

Stable errors: `auth.identity_session_invalid`, `auth.identity_reauthentication_required`, `auth.identity_adapter_unavailable`, `auth.device_binding_failed`, `auth.audit_unavailable`.

### `POST /v1/auth/logout`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter`.

Request:

```json
{
  "reason": "user_logout"
}
```

Behavior: requests Kratos session revocation for the current session evidence and revokes active Zapna step-up challenges/tokens plus local device posture for that adapter context. The endpoint is idempotent for the same adapter context, `Idempotency-Key` header, and server request hash.

Response: `204 No Content`.

Stable errors: `idempotency.key_reuse`, `auth.audit_unavailable`, `auth.identity_session_invalid`, `auth.identity_adapter_unavailable`.

### `POST /v1/auth/logout-all`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter`. Own-actor logout-all with more than one active device requires step-up action `session_logout_all`. Platform/support logout-all for another actor requires case context, `auth.session.revoke_any`, step-up action `session_revoke_any`, staff proof, and audit.

Request:

```json
{
  "scope": "own_actor",
  "target_actor_id": null,
  "case_id": null,
  "reason": "user_requested"
}
```

Response: `200`.

```json
{
  "revoked_session_ids": ["uuid"],
  "already_revoked_session_ids": ["uuid"]
}
```

Stable errors: `auth.step_up_required`, `auth.capability_denied`, `auth.case_required`, `auth.audit_unavailable`, `idempotency.key_reuse`.

### `GET /v1/auth/sessions`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter`.

Query:

```text
target_actor_id=optional-uuid&case_id=optional-uuid
```

Returns current actor sessions and devices. Platform reads of another actor require case context, `auth.session.read_any`, staff proof through action `session_read_any`, and audit.

Response: `200`.

```json
{
  "sessions": [
    {
      "session_id": "uuid",
      "device_binding_id": "uuid",
      "client_surface": "customer_app",
      "status": "active",
      "risk_level": "low",
      "created_at": "timestamp",
      "last_seen_at": "timestamp",
      "expires_at": "timestamp",
      "current": true
    }
  ]
}
```

Stable errors: `auth.step_up_required`, `auth.capability_denied`, `auth.case_required`, `auth.audit_unavailable`.

### `DELETE /v1/auth/sessions/{session_id}`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter`.

Own session revocation is allowed without step-up unless it revokes the current last active device, in which case `session_logout_all` proof is required. Revoking another actor session requires `auth.session.revoke_any`, case context, staff proof through `session_revoke_any`, and audit.

Request:

```json
{
  "case_id": null,
  "reason": "lost_device"
}
```

Response: `200`.

```json
{
  "session_id": "uuid",
  "status": "revoked",
  "revoked_at": "timestamp",
  "already_revoked": false
}
```

Stable errors: `auth.step_up_required`, `auth.capability_denied`, `auth.case_required`, `auth.audit_unavailable`, `idempotency.key_reuse`.

### `POST /v1/auth/step-up/challenges`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter`. WebSocket-only credentials are not sufficient.

Request:

```json
{
  "action_key": "payment_method_remove",
  "target_type": "payment_method",
  "target_id": "token_uuid",
  "case_id": null
}
```

The generic challenge request keeps `expected_version` optional because some
registered actor/tenant/case actions have no mutable resource version. For a
resource-bound action, the caller must include the exact authoritative
`expected_version` returned by the owning resource projection; `0` is valid
only for an explicitly unconfigured resource. The server rejects a missing,
unexpected, stale, or mismatched version before challenge creation.

Response:

```json
{
  "challenge_id": "uuid",
  "action_key": "payment_method_remove",
  "required_proof_methods": ["otp"],
  "expires_in_seconds": 300,
  "nonce": "base64url"
}
```

Stable errors: `auth.step_up_action_not_registered`, `auth.capability_denied`, `auth.step_up_target_not_owned`, `auth.step_up_fresh_proof_unavailable`, `auth.sim_swap_risk`, `auth.recycled_number_risk`, `auth.device_risk_locked`, `auth.provider_unavailable_fail_closed`.

### `POST /v1/auth/step-up/challenges/{challenge_id}/verify`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter` for the same session that created the challenge.

Request references proof evidence completed through Kratos or accepted adapter assurance. Zapna verifies freshness, method class, nonce, and challenge binding and does not persist raw OTP, TOTP, or WebAuthn payloads:

```json
{
  "proof_method": "otp",
  "proof_evidence_ref": "opaque-kratos-proof-ref",
  "challenge_nonce": "base64url"
}
```

For staff methods, the same shape is used with `proof_method` set to `totp`, `webauthn`, or `passkey` and an opaque `proof_evidence_ref` from the Kratos flow.

Response:

```json
{
  "step_up_token": "jwt",
  "action_key": "payment_method_remove",
  "expires_in_seconds": 180,
  "token_claims": {
    "aud": "step_up",
    "capability": "customer.payment_method.delete",
    "target_hash": "v1:pepper-id:base64url",
    "nonce_hash": "v1:pepper-id:base64url"
  }
}
```

Stable errors: `auth.step_up_fresh_proof_required`, `auth.step_up_proof_invalid`, `auth.step_up_nonce_mismatch`, `auth.step_up_action_disabled`, `auth.capability_denied`, `auth.audit_unavailable`, `auth.provider_unavailable_fail_closed`.

### Shared Protected Route Guard

Protected routes do not call a public consume endpoint. They use the shared guard:

1. Read `X-Step-Up-Token`.
2. Verify the JWT/JWS with a Go JOSE library or equivalent reviewed JOSE implementation and the step-up JOSE profile above; verify signature, `alg`, `kid`, audience, expiry with allowed clock skew only, issuer, `sid`, `did`, `tenant_id`, `action_key`, `capability`, `target_hash`, `nonce_hash`, `challenge_id`, `registry_version`, and `jti`. `sid` must be the Zapna-local opaque session reference. Decode-only reads are allowed only for non-authoritative diagnostics and never authorize a protected action.
3. Load registry row and protected route pattern; deny unless `enforcement_mode = 'enforce'` and current actor still has the exact capability.
4. Recompute target hash from server-loaded target object using the token pepper id.
5. Load challenge/token rows and compare `challenge_nonce_hash`, `capability`, `target_hash`, `tenant_id`, `session_id`, and `device_binding_id`.
6. Consume durable `auth_step_up_token` row with one conditional update.
7. Emit `auth.step_up.consumed` or denial event.
8. Allow downstream route only after successful consume.

### `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock`

Auth: current Kratos session evidence accepted by `ZapnaAuthAdapter` for a platform member with `support.auth_recovery.risk_unlock`, case assignment, staff strong proof, and step-up action `support_recovery_risk_unlock`.

Request:

```json
{
  "risk_state_after": "manual_monitoring",
  "reason_code": "manual_monitoring",
  "evidence_refs": ["case-evidence-ref"]
}
```

Response: `200`.

```json
{
  "case_id": "uuid",
  "status": "executed",
  "risk_state_before": "recycled_suspected",
  "risk_state_after": "manual_monitoring",
  "executed_at": "timestamp"
}
```

Stable errors: `auth.support_recovery_not_approved`, `auth.two_person_required`, `auth.two_person_same_actor_denied`, `auth.capability_denied`, `auth.case_required`, `auth.audit_unavailable`, `auth.step_up_required`.

## State Machines

### Proof Send Decision

| State | Allowed transitions | Guard |
|---|---|---|
| `created` | `queued`, `suppressed`, `risk_denied`, `provider_unavailable` | Rate limits and risk check completed first. |
| `queued` | `sent`, `provider_unavailable` | Provider outbox accepted or provider unavailable. |
| `sent` | `flow_completed`, `expired` | Kratos owns proof verification and attempt state. |
| `suppressed` | `expired` | No proof was sent; external response stays non-disclosing. |
| `risk_denied` | terminal | No provider send. |
| `provider_unavailable` | terminal | Fail closed unless a safe alternate challenge was created. |
| `flow_completed` | terminal | Adapter may accept resulting Kratos evidence if all Zapna checks pass. |

### Kratos Adapter Context

| State | Allowed transitions | Guard |
|---|---|---|
| `unverified` | `active`, `denied` | Kratos evidence validates, maps to one Zapna actor, and device posture is acceptable. |
| `active` | `reauth_required`, `risk_locked`, `revoked`, `expired` | Assurance is too weak/old, phone/device risk changes, Kratos revokes, or expiry. |
| `reauth_required` | `active`, `denied` | Kratos supplies fresh assurance evidence accepted by Zapna policy. |
| `risk_locked` | `active`, `revoked` | Fresh proof or support workflow may lower risk; serious risk revokes. |
| `revoked` | terminal | Adapter context and step-up tokens denied. |
| `expired` | terminal | Kratos session evidence must be refreshed through Kratos before Zapna accepts it. |
| `denied` | terminal | Audit with safe reason. |

### Step-Up Challenge and Token

| State | Allowed transitions | Guard |
|---|---|---|
| `created` | `proof_pending`, `denied`, `expired` | Registry, capability, target, device, risk, nonce, and rate checks. |
| `proof_pending` | `proof_verified`, `denied`, `expired` | Fresh proof for configured method and matching challenge nonce. |
| `proof_verified` | `token_issued`, `expired` | Session/device/risk/capability unchanged since challenge. |
| `token_issued` | `consumed`, `expired`, `revoked` | Shared guard consumes once. |
| `consumed` | terminal | Downstream action may proceed. |
| `denied` | terminal | Audit with reason. |

### Two-Person Approval

| State | Allowed transitions | Guard |
|---|---|---|
| `requested` | `pending_approval`, `cancelled`, `expired` | Requester has capability, proof, target hash, and registry row requiring approval. |
| `pending_approval` | `approved`, `rejected`, `expired` | Approver is a distinct actor/session/device and completes `two_person_approve` proof. |
| `approved` | `executed`, `cancelled`, `expired` | Downstream protected mutation consumes approval and requester proof in one transaction. |
| `executed` | terminal | Downstream mutation committed and audit written. |
| `rejected`, `cancelled`, `expired` | terminal | No downstream mutation may execute. |

### Support Recovery Case

| State | Allowed transitions | Guard |
|---|---|---|
| `opened` | `awaiting_evidence`, `denied`, `expired` | Platform case exists, assigned support actor, safe reason code. |
| `awaiting_evidence` | `pending_second_approval`, `denied`, `expired` | Evidence references are attached and raw data is not copied into auth tables. |
| `pending_second_approval` | `approved`, `denied`, `expired` | Distinct approver completes staff strong proof and `two_person_approve`. |
| `approved` | `executed`, `rolled_back`, `expired` | `support_recovery_risk_unlock` token consumes successfully. |
| `executed` | `rolled_back` | Risk state was lowered and post-recovery sessions are tracked. |
| `denied`, `rolled_back`, `expired` | terminal | No further risk lowering; rollback revokes recovery-created sessions. |

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry | Idempotency | Fail behavior |
|---|---|---|---|---|---|
| `auth_proof_dispatcher` | Proof send decision queued | proof_send_decision_id | 30s, 2m, 5m, max 5 | proof_send_decision_id | Mark provider unavailable; do not accept adapter context or issue step-up proof. |
| `auth_phone_risk_refresh` | Scheduled and provider callback | phone_hmac batch cursor | 5m, 30m, max 6 | phone_hmac + provider timestamp | Set `provider_unknown`; high-risk flows deny. |
| `auth_identity_adapter_reconcile` | Scheduled and Kratos webhook | cursor or Kratos identity/session reference hash | 3 retries | Kratos event id hash | Update safe adapter mapping/device posture; deny protected actions while ambiguous. |
| `auth_action_registry_drift_check` | CI and daily prod check | route inventory hash | no retry in CI; daily alert | registry version | Production alert; new protected route cannot enable. |
| `auth_security_event_export` | V2-052 retention pipeline | cursor | retry until cursor stable | cursor window | Stop on export failure; do not delete source rows. |
| `auth_rate_limit_rollup` | 5-minute schedule | Redis bucket summaries | best effort | bucket window | Metrics only; Redis remains short-term limiter. |
| `auth_two_person_expiry` | Every minute | approval expiry cursor | 3 retries | request_id | Expire pending approvals and prevent downstream execution. |
| `auth_support_recovery_expiry` | Every 5 minutes | recovery case cursor | 3 retries | case_id | Expire stale cases and keep risk locked. |

## Permissions Matrix

| Action | Endpoint/job | Allowed actor/capability | Explicitly denied | Tenant source | Object predicate | High-risk controls | Rate/idempotency | Audit and negative tests |
|---|---|---|---|---|---|---|---|---|
| Request login proof | `POST /v1/auth/otp/send` plus Kratos flow | Anonymous client under rate, device, and phone-risk gates | Rate-limited IP/device/phone, blocklisted phone, unsupported client, provider outage | Tenant hint is non-authoritative | No account existence disclosure | HLR/phone-risk gate before SMS/WhatsApp proof dispatch | Phone/IP/device buckets; idempotency by request hash | `auth.otp.requested`; test registered vs unknown timing and response parity. |
| Verify identity context | `POST /v1/auth/session/context` | Holder of current Kratos session evidence | Revoked/expired/downgraded/ambiguous Kratos evidence, failed device proof | Kratos evidence plus adapter mapping | One Kratos identity maps to one active Zapna actor | Adapter contract; no Kratos shape leaks | V2-004 idempotency for mutating device posture updates | `auth.identity_adapter.accepted` or `auth.identity_adapter.denied`; test Kratos outage fail-closed. |
| Bootstrap supermarket application | `POST /v1/onboarding/supermarkets` | Verified unbound `customer` with tenant-null `customer.supermarket.apply` | Unverified account/phone, stale session/device, active tenant membership, caller-supplied tenant ID | Deterministic server-derived V2-074 tenant UUID | Actor is eligible and unbound | Current customer proof; no platform or tenant power | V2-004 tenant-scoped idempotency per V2-074 | `onboarding.supermarket_created` or controlled denial; test replay, conflicting reuse, second binding, and cross-actor denial. |
| Read own supermarket onboarding state | `GET /v1/owner/onboarding/supermarkets/{store_id}` | Paired tenant owner with `supermarket.onboarding.read` | Customer/non-owner/service actor, wrong tenant/store/outlet, unpaired/stale session | Server-loaded owner membership and store/outlet | Target is the caller's sole-store draft/readiness projection | Base paired owner session; bounded redacted fields and immutable access audit | Bounded/rate-limited read; no mutation | `onboarding.supermarket_read`; test membership/capability/scope, field redaction, allowed next actions, rate limit, and audit failure. |
| Edit or submit supermarket draft | V2-074 owner update and submit routes | Paired tenant owner with `supermarket.onboarding.write` | Customer/non-owner/service actor, wrong tenant/store/outlet, stale version | Server-loaded owner membership and draft | Draft belongs to the sole store/outlet and remains editable/submittable | Base paired owner session; no step-up because the command cannot activate, pause, close, write serviceability, or grant membership | V2-004 idempotency and expected draft version | Controlled `onboarding.*` event; test scope, role/capability, stale version, service actor, and replay. |
| Read own serviceability configuration | `GET /v1/owner/serviceability/config` | Paired tenant owner with `location.zone.read` | Customer/non-owner/service actor, wrong tenant/store/outlet, unpaired/stale session | Server-loaded owner membership and sole outlet | Returns only caller's active/pending center/radius versions and readiness | Base paired owner session; bounded redaction and immutable access audit | Bounded/rate-limited read; no mutation | `serviceability.config_read`; test membership/capability/scope, neighboring-store/geometry omission, rate limit, and audit failure. |
| Submit serviceability proposal | `PUT /v1/owner/serviceability/config` | Paired tenant owner with `location.zone.write` | Customer/non-owner/service actor, wrong tenant/store/outlet, stale version, second outlet | Server-loaded owner membership and sole outlet | Proposal is bounded and cannot replace active version before platform approval | Base paired owner session; no step-up because this route only creates pending activation/reapproval state | V2-004 idempotency and expected configuration version | `serviceability.config_submitted`; test scope, coordinates/radius, stale version, active-version preservation, and replay. |
| Resolve own location/serviceability | V2-014 customer geocode/place/reverse/serviceability routes | Current customer with route-exact `location.geocode.self` or `location.serviceability.read` | Anonymous/stale session, another customer's address/session token, caller-selected tenant/store/outlet, unbounded query | Server-loaded customer/address version; provider session token is caller-bound | Geocode returns safe candidate only; serviceability uses one confirmed owned address version | Base customer session; no step-up, provider-key secrecy, rate limit, redaction | Request/address/session-token buckets; idempotency for reverse/resolve | Controlled location audit; test address/token ownership, enumeration parity, provider outage, scope injection, and safe fields. |
| Read supermarket onboarding queue/detail | V2-074 admin queue/detail GET routes | `platform_member` with `platform.supermarket.read` | Tenant/customer/service actor, staff without capability, unbounded query, raw provider/secret fields | Platform onboarding scope with server-loaded target for detail | Bounded redacted readiness projection only | Current staff session, field-level redaction, and audit; no step-up for routine queue reads | Pagination/rate limits; no mutation | `onboarding.supermarket_read`; test capability, field redaction, cross-tenant query denial, pagination, and audit failure. |
| Activate supermarket | HTTP activate or `CLI cmd/supermarket-onboarding activate` | `platform_member` with `platform.supermarket.activate` | Tenant/customer/service actor, missing/stale proof, wrong store/case context | Server-loaded tenant/store/outlet | Pending aggregate and V2-014/V2-024 readiness match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `onboarding.supermarket_activated`; test HTTP/CLI registry parity, target/store mismatch, overlap race, and replay. |
| Reject supermarket | HTTP reject or `CLI cmd/supermarket-onboarding reject` | `platform_member` with `platform.supermarket.reject` | Tenant/customer/service actor, missing/stale proof, wrong store | Server-loaded tenant/store | Pending aggregate and controlled reason match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `onboarding.supermarket_rejected`; test HTTP/CLI registry parity, reason, target mismatch, and replay. |
| Pause supermarket | HTTP pause or `CLI cmd/supermarket-onboarding pause` | `platform_member` with `platform.supermarket.pause` | Tenant/customer/service actor, missing/stale proof, wrong store | Server-loaded tenant/store | Active aggregate and target version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `onboarding.supermarket_paused`; test HTTP/CLI registry parity, target/version mismatch, and replay. |
| Close supermarket | HTTP close or `CLI cmd/supermarket-onboarding close` | `platform_member` with `platform.supermarket.close` | Tenant/customer/service actor, missing/stale proof, wrong store | Server-loaded tenant/store | Active/paused aggregate and target version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `onboarding.supermarket_closed`; test HTTP/CLI registry parity, terminal replay, target/version mismatch. |
| Create taxonomy category | HTTP create or `CLI cmd/catalog-taxonomy create-category` | `platform_member` with `platform.catalog_taxonomy.create` | Tenant/customer/service actor, missing/stale proof, invalid parent/version | Platform taxonomy | Expected taxonomy version and submitted parent/level | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `taxonomy.category_created`; test HTTP/CLI registry parity, invalid parent, stale version, and replay. |
| Update taxonomy category | HTTP update or `CLI cmd/catalog-taxonomy update-category` | `platform_member` with `platform.catalog_taxonomy.update` | Tenant/customer/service actor, missing/stale proof, delete attempt, wrong category/version | Server-loaded taxonomy/category | Stable category ID and expected taxonomy version | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected version | `taxonomy.category_updated`; test HTTP/CLI registry parity, delete denial, target/version mismatch, and replay. |
| Manage listing visibility | `POST /v1/operator/catalog/listings/{listing_id}/visibility` | Paired `tenant_member` with `catalog.listing.override.write` | Customer/picker/rider/service actor, wrong scope, stale version | Server-loaded tenant/store/outlet/listing | Reversible visibility overlay and expected listing version match | Base paired staff session; no step-up because it cannot mutate canonical listing, price, stock, payment, or order history | V2-004 idempotency and expected listing version | `catalog.listing_visibility_changed`; test scope, capability, stale version, replay, and immutable catalog record. |
| Manage substitute relation | `PUT /v1/operator/catalog/listings/{listing_id}/substitutes/{candidate_listing_id}` | Paired `tenant_member` with `catalog.substitute_relationship.write` | Customer/picker/rider/service actor, wrong tenant/store/outlet, stale version, ineligible pair | Server-loaded tenant/store/outlet for both listings | Both listings are current, same-scope, eligible, and expected relation version matches | Base paired staff session; no step-up because this bounded merchandising relation cannot change price, stock, order, payment, or customer opt-in | V2-004 idempotency and expected relation version | `catalog.substitute_relationship_changed`; test scope, pair eligibility, stale version, replay, and missing capability. |
| Start/read/retry parse run | V2-033 interactive parse create/status/rows/retry routes | Paired tenant owner/operator with the exact `import.parser.run.create`, `.run.read`, `.row.read`, `.run.retry`, and optional `.row.raw.read` capability required by the route/field | Customer/picker/rider/service actor, wrong scope, unsafe upload, stale/non-retryable run, raw read without explicit capability | Server-loaded tenant/store/outlet/upload/parse run | Upload is scan-clean and run/version/state match; raw values are separately gated and redacted | Base paired staff session; no step-up because parsing cannot publish catalog/stock; raw reads are field-redacted and individually audited | V2-004 idempotency for mutations, expected versions, bounded reads | Controlled `import_parser.*` event; test every capability independently, raw-field omission, scope/state/version, replay, and audit failure. |
| Consume parser internal handoff | V2-033 sample and handoff GET routes plus parser worker | Exact least-privilege service identity with `import.parser.sample.read`, `import.parser.handoff.read`, or `import.parser.worker.execute` | Interactive actor on private route, wrong service/purpose/scope, raw-value expansion | Server-loaded tenant/store/outlet/run and consumer purpose | Bounded scrubbed sample or staged refs/safe values only; worker writes only V2-033 staging | Private authenticated transport and service/object predicate; no step-up token | Bounded pagination and durable worker idempotency | Controlled service audit; test service swap, purpose/scope mismatch, raw expansion, and replay. |
| Create/read/finalize/cancel upload | V2-029 interactive upload routes | Paired owner/operator with exact `upload.request`, `upload.metadata_read`, `upload.finalize`, or `upload.logical_delete` capability | Customer/picker/rider/service actor, wrong scope/kind/state/version, capability mismatch | Server-loaded tenant/store/outlet/upload | Current upload ownership, state, kind, checksum, and expected version match | Base paired staff session; no step-up because these commands cannot publish catalog/stock | V2-004 idempotency for mutations and expected upload version | Controlled `upload.*` event; test each capability, scope/kind/state/version, replay, and no storage-ref leak. |
| Read upload readiness | V2-029 internal ready-for-parse/ready-image routes | Exact V2-033 or V2-024/V2-025 service identity with `upload.readiness.parse.read` or `upload.readiness.image.read` | Interactive actor, wrong service/purpose/scope/kind, unclean/not-ready object | Server-loaded tenant/store/outlet/upload and consumer purpose | Returns only safe readiness metadata for the exact clean kind/version | Private authenticated transport and service/object predicate; no step-up token | Bounded reads; audit each eligibility decision | Controlled readiness audit; test service swap, scope/kind/state mismatch, raw-byte/storage-ref omission. |
| Approve catalog import | `POST /v1/catalog-import/runs/{import_run_id}/approve` | `tenant_member` with `catalog.import.approve` | Customer/platform-without-tenant, wrong tenant, stale preview/proof | Server-loaded tenant/store/outlet/import run | Current preview hash and operator scope match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected run version | `catalog_import.approved`; test registry, tenant/preview mismatch, and replay. |
| Apply catalog import | `POST /v1/catalog-import/runs/{import_run_id}/apply` | `tenant_member` with `catalog.import.apply` | Customer/platform-without-tenant, wrong tenant, unapproved/stale run | Server-loaded tenant/store/outlet/import run | Approved preview/hash/version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected run version | `catalog_import.applied`; test registry, approval/tenant/version mismatch, and replay. |
| Repair catalog import | `POST /v1/catalog-import/runs/{import_run_id}/repair` | `tenant_member` with `catalog.import.repair` | Customer/platform-without-tenant, wrong tenant, non-repairable run | Server-loaded tenant/store/outlet/import run | Failed apply state and expected run version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected run version | `catalog_import.repair_requested`; test registry, state/tenant/version mismatch, and replay. |
| Confirm COD deposit | `POST /v1/operator/delivery-tasks/{task_id}/deposit-confirmed` | `tenant_member` with `operator.cod_custody.confirm` | Rider/customer, wrong tenant/outlet/task, stale proof/version | Server-loaded tenant/store/outlet/task | Existing exact COD custody event and expected task version | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected task version | `delivery.cod_deposit_confirmed`; test registry, amount/custody/tenant mismatch, and replay. |
| Decide returned stock | `POST /v1/operator/delivery-tasks/{task_id}/return-disposition` | `tenant_member` with `operator.return_disposition.write` | Rider/customer, wrong tenant/outlet/task, stale proof/version | Server-loaded tenant/store/outlet/task | Immutable terminal return fact and expected versions match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and task/stock versions | `delivery.return_disposition_applied`; test registry, binding/quantity/version mismatch, and replay. |
| Approve physical count | `POST /v1/operator/stock-counts/{session_id}/approve` | `tenant_member` with `operator.stock_count.approve` | Picker/customer, wrong tenant/outlet/session, stale proof/version | Server-loaded tenant/store/outlet/count session | Submitted decision, allowlist, and stock version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and session/stock versions | `stock_count.approved`; test registry, binding/version mismatch, and replay. |
| Create fulfilment-window template | `POST /v1/operator/fulfilment-window-templates` | `tenant_member` with `operator.fulfilment_window_template.write` | Customer/picker/rider, wrong tenant/outlet, stale proof/version | Server-loaded tenant/store/outlet configuration | Expected configuration version and future-only template match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected configuration version | `fulfilment_window.template_created`; test registry, scope/version mismatch, and replay. |
| Close fulfilment window | `POST /v1/operator/fulfilment-windows/{slot_id}/close` | `tenant_member` with `operator.fulfilment_window.close` | Customer/picker/rider, wrong tenant/outlet/slot, stale proof/version | Server-loaded tenant/store/outlet/slot | Future slot and expected slot version match | Staff TOTP/WebAuthn, target-bound single-use token | V2-004 idempotency and expected slot version | `fulfilment_window.closed`; test registry, scope/version mismatch, accepted-order preservation, and replay. |
| Read fulfilment windows | V2-071 operator template/window GET routes | Paired `tenant_member` with `operator.fulfilment_window.read` | Customer/picker/rider/service actor, wrong tenant/store/outlet, unbounded query | Server-loaded tenant/store/outlet | Bounded safe configuration/capacity projection | Base paired staff session, redaction, and audit | Pagination/rate limits; no mutation | Controlled read audit; test capability/scope, exact-capacity privacy, pagination, and audit failure. |
| Read/execute assigned picker task | V2-016 task/order reads plus claim/picked/unavailable/scan/weight/substitution/packed/payment-received/collected routes | Paired picker with `picker.fulfilment_task.execute`; pool read/claim additionally require current eligible-pool membership | Customer/operator/rider/service actor, unpaired or wrong assigned picker, wrong order/task/store/outlet, stale version, invalid transition | Server-loaded eligible task or current assignment | Actor/device and current versions satisfy the V2-016 read/transition predicate | Base paired picker session; no per-tap step-up because reads/facts are bounded to operational progress and cannot reassign work, alter frozen totals, or confirm operator custody | Bounded/rate-limited reads; V2-004 idempotency per command plus task/order version | Controlled `picker.*` event; test claim race, pairing/assignment/scope mismatch, private-field omission, frozen amount, transition denial, and replay. |
| Manage physical-count session | V2-057 operator create/submit/reject routes | Paired `tenant_member` with route-exact existing `inventory.count_session.create`, `inventory.count_session.freeze`, or `inventory.variance.review` | Customer/picker/rider/service actor, wrong capability/tenant/store/outlet, stale/expired session | Server-loaded tenant/store/outlet/session | Session allowlist, expiry, state, and expected version match | Base paired staff session; no step-up because these commands cannot adjust stock | V2-004 idempotency and expected session version | Controlled `stock_count.*` event; test each capability, scope, allowlist, stale/expired state, replay, and no stock mutation. |
| Enter physical count | `PUT /v1/picker/stock-counts/{session_id}/listings/{listing_id}` | Paired assigned picker with existing `inventory.count.capture` | Customer/operator/rider/service actor, unpaired/unassigned picker, wrong scope/listing, submitted/expired session | Server-loaded count-session assignment | Listing is allowlisted and session/version are current | Base paired picker session; no step-up because entry cannot adjust stock | V2-004 idempotency and expected row/session versions | `stock_count.entry_recorded`; test assignment/scope/allowlist/version, offline replay, and no stock mutation. |
| Execute assigned delivery task | Rider acknowledge/pickup/start/COD/tracking/POD/delivered/failed/returned routes enumerated by V2-028 | Paired rider with `rider.delivery_task.execute` and current assignment | Unpaired/unassigned/customer/operator/service actor, wrong task/route/store/outlet, stale version, invalid transition | Server-loaded assignment and task/route | Actor/device is current assigned rider; versions and transition prerequisites match | Base paired rider session; no per-tap step-up because facts are bounded to assigned operational progress and cannot confirm custody, restore stock, or mutate commercial orders directly | V2-004 idempotency per command plus monotonic task/route version | Controlled `delivery.*` event; test stolen session, unpaired device, assignment/scope mismatch, frozen-COD mismatch, transition denial, and replay. |
| Read operator delivery projections | `GET /v1/operator/delivery-tasks` | Paired `tenant_member` with `operator.delivery_task.read` | Customer/picker/rider/service actor, wrong tenant/store/outlet, unbounded query | Server-loaded tenant/store/outlet | Bounded assignment/route/tracking/COD/exception projection; no receiver contact/raw coordinates/POD media | Base paired staff session, redaction, and audit | Pagination/rate limits; no mutation | Controlled read audit; test capability/scope, private-field omission, pagination, and audit failure. |
| Create step-up challenge | `POST /v1/auth/step-up/challenges` | Active adapter context with registry capability | Base session without capability, WS-only credential, stale session, wrong tenant, missing target, risk locked | Adapter context plus target lookup | Target belongs to actor/tenant/case | Registry proof policy and risk gate | Per action/user limits; idempotent challenge | `auth.step_up.challenge_created`; test stolen session credential cannot pass without proof. |
| Verify step-up proof | `POST /v1/auth/step-up/challenges/{challenge_id}/verify` | Same session and device that created challenge | Wrong proof, old proof, other session/device, provider unavailable | Challenge row | Challenge actor/session/device matches | Fresh proof after challenge creation | Attempts per challenge; idempotent response | `auth.step_up.proof_verified`; test proof replay denied. |
| Consume step-up token | Shared guard | Protected route with matching registry row | Missing/expired/consumed/mismatched token, unregistered route, target spoof | Server-loaded target object | Target hash, tenant, action, capability match | Durable single-use consume | Conditional update by jti hash | `auth.step_up.consumed`; test target/action/tenant mismatch. |
| Approve two-person request | `POST /v1/platform/admin-requests/{request_id}/approve` | `governance.approval.approve` plus assigned tenant/platform scope | Same actor/session/device as requester, expired request, missing proof | Approval request row | Target hash and requester proof match original action | Staff strong proof; requester/approver separation | Per-request attempts; idempotent approval | `auth.two_person.approved`; test same actor denied. |
| Support recovery risk unlock | `POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock` | `support.auth_recovery.risk_unlock` | Missing case, not approved, same approver, `blocklisted`, `dpdp_phone_lock`, or `denied` risk state, raw data in auth | Platform case | Case authorizes phone hash and target actor | Staff strong plus two-person approval | Per-case limits; idempotent execution | `auth.support_recovery.executed`; test rollback re-locks and revokes sessions. |
| Manage phone blocklist | Admin endpoint owned by V2-030 | `auth.phone_blocklist.write` | Platform member without capability/case/proof; tenant operators | Platform case | Case authorizes phone hash | Staff strong proof, reason, audit | Idempotent by phone+reason+case | `auth.phone_blocklist.changed`; test no RLS bypass and no raw phone logs. |
| Read another actor sessions | `GET /v1/auth/sessions` | `auth.session.read_any` | Platform member without case/proof/capability; tenant operators | Platform case | Case permits actor/session | Staff strong proof | Rate limited; audit every read | `auth.session.read_any`; test no role-only access. |
| Revoke another actor session | `DELETE /v1/auth/sessions/{session_id}` | `auth.session.revoke_any` | Role-only platform admin, wrong case, same tenant without capability, raw Kratos session ID | Zapna-local target session lookup | Case permits actor/session | Staff proof for another actor | Idempotent revoke | `auth.session.revoked`; test platform admin without case denied. |
| Registry migration | Migration/CI | Security-reviewed migration | Runtime ad hoc strings | Migration version | Route inventory diff | Security owner approval | CI fails on diff | `auth.registry.changed`; test route without row fails. |

## Security and Privacy

- Auth hardening tables store hashes, opaque IDs, safe reason codes, and encrypted/sealed provider references only.
- Zapna stores only HMAC references to Kratos identity/session evidence. Raw Kratos session IDs, bearer tokens, refresh tokens, cookies, recovery secrets, OTP values, WebAuthn credentials, TOTP secrets, and provider payloads are forbidden in Zapna tables, logs, analytics, and support views.
- Phone lookup uses deterministic HMAC with a KMS-managed pepper. Raw phone is read from the owning profile/contact table only when dispatching a provider message, is not copied into auth event tables, and emits `auth.raw_phone_accessed` with actor/service, purpose, request ID, and provider but not the phone value.
- Kratos session continuation is not reimplemented in Zapna. Duplicate response replay for Zapna-owned adapter mutations is authorized only by V2-004 `idempotency_record`.
- OTP provider metadata is reduced to provider, template ID, message ID hash, status, and error class.
- Timing noise for suppressed OTP paths uses cryptographic randomness and bounded delay calibrated to provider dispatch enqueue latency.
- Number-intelligence provider outage opens a circuit breaker and sets `provider_unknown`; high-risk paths deny until a safe alternate factor is verified.
- Staff strong proof is TOTP or WebAuthn/passkey registered to the platform member. SMS OTP alone is denied for platform admin, DPO, finance, SRE, trust-and-safety, and support override actions.
- Customer OTP for step-up is allowed only when phone risk is clear or alternate safe channel is available.
- No interactive path may bypass RLS. Cross-tenant detail access uses security-reviewed read functions or views and requires capability, case, fresh proof, and audit.
- API responses for auth denials must not reveal whether a phone, user, tenant, payment method, address, export, or account exists.
- Native clients store Kratos native session tokens and Zapna device secrets only in the approved OS secure-storage adapter. Web clients receive Kratos session cookies and Zapna device secrets only through secure, httpOnly, SameSite cookies; JavaScript-readable storage is limited to non-secret retry and challenge display state with expiry.

## Failure Modes

| Failure | Expected behavior | User-facing behavior | Recovery | Required test |
|---|---|---|---|---|
| MSG91 OTP send timeout | Challenge becomes `provider_unavailable`; no session or proof issued. | "Verification is temporarily unavailable." | Circuit breaker, provider alert, retry only via new challenge. | Provider timeout integration test. |
| HLR/number-intelligence timeout | Risk state becomes `provider_unknown`; SMS denied for login and all high-risk actions unless safe alternate proof exists. | "Verification requires another method." | Retry provider check after backoff; support review for locked accounts. | HLR 5xx fail-closed test. |
| Twilio WhatsApp fallback unavailable | No fallback proof issued. | "Verification is temporarily unavailable." | Alert messaging owner; retry when provider healthy. | Fallback outage test. |
| Kratos unavailable or ambiguous | `ZapnaAuthAdapter` denies session context and protected actions. | "Verification is temporarily unavailable." | Restore Kratos or disable protected action entry points; do not bypass step-up. | Kratos outage and ambiguous identity mapping tests. |
| Audit insert fails | Auth mutation aborts. | "Action could not be verified." | Page security owner; replay is not allowed without audit. | Audit DB failure test. |
| Redis unavailable | Buckets marked Postgres fallback use persisted counters; buckets marked fail closed deny. Kratos session continuation is unaffected except where adapter checks require Zapna risk/rate state. | "Try again later." | SRE runbook; restore Redis; inspect replay risk. | Redis outage and capacity drill. |
| Kratos reports revoked/reused/expired/downgraded session | Adapter denies and revokes or locks local device posture when appropriate. | User must sign in or complete fresh verification again. | Security event review; inspect Kratos session event and Zapna adapter audit. | Kratos revoked/reused/downgraded session tests. |
| Step-up token replay | Deny with consumed-token error; downstream action does not execute. | "Verification expired. Try again." | User starts new challenge. | Replay consume test. |
| Target ID spoof | Deny without revealing target existence. | "Action not available." | Audit denial and rate monitor. | Cross-tenant target spoof test. |
| Device binding mismatch | Deny challenge verify or token consume. | "Use the same device to continue." | Re-login or support flow. | Device swap test. |
| Recycled-number risk | Existing account cannot be unlocked by phone OTP alone. | "Account recovery needs review." | V2-055 support workflow. | Recycled phone takeover test. |
| Support recovery error | Risk state remains locked; no V2-055 recovery handoff executes. | "Account recovery needs review." | Reopen or rollback case with second approver. | Support recovery denial and rollback tests. |
| Client clock skew | Server time controls expiry; tokens include leeway <= 30 seconds for verification only. | "Verification expired." | Client retries. | Clock skew test. |

## Edge Cases

- OTP request is rate-limited before a user lookup, including registration attempts.
- Blocklisted phones receive the same send response as a non-disclosing accepted request, but no provider message is sent.
- A device is uninstalled and reinstalled, losing its binding secret; high-risk actions require reproof and may enter medium risk for 24 hours.
- A user changes tenant context after creating a challenge; target tenant in token remains fixed.
- A staff member creates a request and then tries to approve it as second approver; denied.
- An action is disabled or removed from the registry while issued tokens exist; new challenges deny with `auth.step_up_action_disabled`, existing tokens deny at consume, and the route must stay disabled until a replacement registry row is enforced.
- Shadow-mode registry rows may be used only in staging, CI, or non-mutating dry-run probes. A production high-risk mutation cannot execute from a shadow-only row.
- A user verifies OTP after phone risk changes to blocked; verification denies even if the code is correct.
- A protected route adds a new path without registry update; CI route-diff test fails and runtime guard denies.

## UI/UX Requirements

V2-026 owns API behavior, not screen layout. Consuming UI specs must implement:

- Step-up-required state when an API returns `auth.step_up_required`.
- Step-up unavailable/disabled state when an API returns `auth.step_up_unavailable` or `auth.step_up_action_disabled`; UI must not offer bypass or repeated fast retry.
- Proof method selector only for methods returned by the challenge endpoint.
- Same-device continuation copy when device binding does not match.
- Provider-unavailable state that does not suggest retry loops faster than server `Retry-After`.
- Recycled-number/support-review state that does not reveal previous account details.
- Expired/consumed step-up state that restarts the challenge.
- Accessibility coverage for OTP input, error summary focus, countdown, resend disabled state, and high text scale.

## Observability

OpenTelemetry is the required telemetry instrumentation surface for V2-026 spans, metrics, and log correlation. Auth services must emit OTel spans and metrics with the safe attribute names in this section and must propagate request, trace, tenant, actor, and action correlation without raw OTP, raw token, raw phone, or full IP values. Postgres `auth_security_event` remains the append-only source of truth for audit, support timelines, rollback evidence, and compliance export; OTel data is operational telemetry and cannot replace audit writes or weaken fail-closed audit behavior.

### Metrics

- `auth_proof_send_total{purpose,channel,outcome,risk_decision}`
- `auth_proof_handoff_total{purpose,outcome,assurance_level}`
- `auth_proof_provider_latency_seconds{provider,operation,outcome}`
- `auth_number_intelligence_check_total{provider,outcome,risk_state}`
- `auth_rate_limit_denied_total{bucket,purpose}`
- `auth_identity_adapter_context_total{actor_type,outcome,reason_code}`
- `auth_identity_adapter_latency_seconds{outcome}`
- `auth_kratos_session_evidence_total{outcome,assurance_level}`
- `auth_step_up_challenge_total{action_key,outcome,proof_policy}`
- `auth_step_up_token_consume_total{action_key,outcome}`
- `auth_step_up_denied_total{action_key,reason_code}`
- `auth_device_risk_decision_total{client_surface,risk_level,decision}`
- `auth_audit_write_failure_total{operation}`
- `auth_two_person_approval_total{action_key,outcome,reason_code}`
- `auth_support_recovery_total{outcome,reason_code}`
- `auth_raw_phone_access_total{purpose,producer}`

Metric `outcome` values are limited to: `accepted`, `suppressed`, `queued`, `sent`, `verified`, `failed`, `denied`, `expired`, `rate_limited`, `provider_unavailable`, `reauth_required`, `ambiguous`, `downgraded`, `issued`, `consumed`, `revoked`, `approved`, `executed`, `rolled_back`.

Metric and log `risk_state` values are limited to the `auth_phone_risk.risk_state` enum: `clear`, `manual_monitoring`, `recent_port`, `recycled_suspected`, `blocklisted`, `dpdp_phone_lock`, `provider_unknown`, `support_review`, `denied`.

Metric and log `reason_code` values are limited to: `none`, `rate_limit_phone`, `rate_limit_ip`, `rate_limit_device`, `rate_limit_actor_action`, `invalid_phone`, `unsupported_client`, `provider_timeout`, `provider_5xx`, `audit_write_failed`, `otp_wrong`, `otp_expired`, `otp_max_attempts`, `phone_blocklisted`, `dpdp_phone_lock`, `sim_swap_risk`, `recycled_number_risk`, `provider_unknown`, `manual_monitoring`, `device_binding_failed`, `session_expired`, `session_revoked`, `kratos_unavailable`, `identity_ambiguous`, `assurance_downgraded`, `reauth_required`, `registry_missing`, `registry_disabled`, `capability_denied`, `case_required`, `target_not_owned`, `target_mismatch`, `nonce_mismatch`, `token_consumed`, `token_expired`, `same_actor_denied`, `two_person_required`, `support_recovery_not_approved`, `redis_unavailable`, `kms_unavailable`.

### Structured Logs

Required fields are split by whether the value is always available or only known for a specific auth event:

Always-required fields: `timestamp`, `schema_version`, `level`, `event_name`, `request_id`, `outcome`, `reason_code`, `latency_ms`.

Required when known or applicable to the event: `tenant_id`, `actor_id`, `session_id`, `device_binding_id`, `phone_hmac_prefix`, `ip_hash_prefix`, `action_key`, `target_hash`, `risk_state`, `provider`.

Anonymous OTP send, invalid-phone, unsupported-client, and pre-account-lookup suppression logs must still include the always-required fields and any derived safe hashes, but they must not invent tenant, actor, session, device, provider, or target values. Any `session_id` field follows the Zapna-local opaque session reference rule and never contains a raw Kratos session ID.

Forbidden fields: raw OTP, raw token, raw phone, full IP, provider secret, private key, full address, full provider payload.

### Audit and Domain Events

All events use schema `auth-security-event-v1`, are produced by V2-026 auth services or jobs, are consumed by V2-052 audit export, support timeline, alerting, and security dashboards, and fail closed for state-changing auth paths when the event cannot be written.

| Event | Producer | Payload schema | Consumer | Privacy constraints |
|---|---|---|---|---|
| `auth.otp.requested` | Proof send-policy gate | `event_id`, `request_id`, `purpose`, `tenant_id`, `phone_hmac`, `ip_hash`, `outcome`, `reason_code`, `retry_after_seconds` | Support timeline, dashboards | No raw phone or existence disclosure. |
| `auth.otp.verified` / `auth.otp.failed` | Kratos proof handoff | `proof_flow_ref_hash_prefix`, `purpose`, `actor_id`, `session_id`, `device_binding_id`, `outcome`, `reason_code` | Audit, support | No OTP value, provider payload, or raw Kratos session ID. |
| `auth.identity_adapter.accepted` / `auth.identity_adapter.denied` / `auth.identity_adapter.reconciled` | ZapnaAuthAdapter | `kratos_identity_id_hash_prefix`, `kratos_session_id_hash_prefix`, `actor_id`, `outcome`, `reason_code`, `assurance_level`, `expires_at` | Audit, support, alerts | No raw Kratos identifiers, tokens, cookies, or response bodies. |
| `auth.step_up.challenge_created` | Step-up challenge create | `challenge_id`, `action_key`, `capability`, `target_hash`, `case_id`, `registry_version`, `outcome` | Audit, route owners | Target hash only; no target payload. |
| `auth.step_up.proof_verified` / `auth.step_up.denied` | Step-up verify/guard | `challenge_id`, `action_key`, `reason_code`, `nonce_hash_prefix`, `proof_method`, `outcome` | Security dashboard | Nonce hash prefix only. |
| `auth.step_up.consumed` | Shared guard | `jti_hash_prefix`, `challenge_id`, `action_key`, `capability`, `target_hash`, `consuming_request_id` | Audit, downstream owner | Token hash prefix only. |
| `auth.two_person.requested` / `auth.two_person.approved` | Approval workflow | `request_id`, `action_key`, `target_hash`, `requester_actor_id`, `approver_actor_id`, `outcome`, `reason_code` | Audit, downstream owner | Distinct actors only; no evidence payload. |
| `auth.support_recovery.opened` / `auth.support_recovery.executed` / `auth.support_recovery.rolled_back` | Support recovery workflow | `case_id`, `phone_hmac`, `target_actor_id`, `risk_state_before`, `risk_state_after`, `outcome`, `reason_code` | Support, security, V2-055 handoff | No raw phone, raw documents, or previous account details. |
| `auth.raw_phone_accessed` | Provider dispatch | `request_id`, `producer`, `purpose`, `provider`, `phone_hmac`, `case_id`, `outcome` | Privacy audit | Raw phone is never logged. |
| `auth.registry.changed` | Migration/CI | `registry_version`, `action_key`, `enforcement_mode`, `changed_by`, `outcome` | Security dashboard, generated clients | No customer data. |

### Client Analytics

Client analytics are best-effort and must never gate auth decisions. Producers are web and Expo clients; consumers are product analytics and identity/security dashboards. Payloads use safe values only: `event_name`, `client_surface`, `app_version`, `runtime_version`, `request_id`, `action_key`, `proof_method`, `outcome`, `reason_code`, `retry_after_seconds`, `session_age_bucket`, and `high_text_scale_enabled`.

| Event | Trigger | Required payload | Forbidden payload | Error behavior |
|---|---|---|---|---|
| `auth_step_up_required_shown` | Client receives `auth.step_up_required` | `action_key`, `client_surface`, `reason_code` | Target id, phone, token, OTP | Drop if analytics unavailable. |
| `auth_step_up_challenge_started` | Challenge response rendered | `action_key`, `proof_method`, `expires_in_seconds` | Nonce, challenge id unless hashed by analytics SDK | Drop if analytics unavailable. |
| `auth_step_up_proof_submitted` | User submits proof | `action_key`, `proof_method` | OTP, WebAuthn payload, TOTP | Drop if analytics unavailable. |
| `auth_step_up_completed` | Protected action accepted after consume | `action_key`, `outcome = consumed` | Token, target id | Drop if analytics unavailable. |
| `auth_step_up_failed` | Step-up UI receives stable problem code | `action_key`, `reason_code`, `retry_after_seconds` | Existence hints, raw provider error | Drop if analytics unavailable. |
| `auth_support_recovery_shown` | User is routed to support review | `reason_code`, `client_surface` | Previous account details or raw phone | Drop if analytics unavailable. |

### Traces

Required spans:

- `auth.otp.send`
- `auth.number_intelligence.check`
- `auth.otp.dispatch.enqueue`
- `auth.otp.verify`
- `auth.identity_adapter.validate`
- `auth.identity_adapter.context`
- `auth.step_up.challenge.create`
- `auth.step_up.proof.verify`
- `auth.step_up.token.issue`
- `auth.step_up.token.consume`
- `auth.audit.write`

### Dashboards

Dashboards must show proof provider health, number-intelligence circuit state, proof send/handoff outcomes, Kratos adapter denials, assurance downgrades, ambiguous identity mappings, step-up challenge funnel, denial reasons, device risk locks, provider fail-closed counts, exact rate-limit bucket spikes, Redis fallback/fail-closed state, route drift gate status, two-person approval aging, support recovery cases, raw-phone access counts, client step-up failure reasons, and audit write failures.

### Alerts

- P0: `auth_audit_write_failure_total > 0` for 1 minute.
- P0: `auth_identity_adapter_context_total{reason_code="identity_ambiguous"} > 0` for platform/admin sessions in 5 minutes.
- P0: step-up consume success on a route not present in the registry, any occurrence.
- P0: support recovery risk unlock without two-person approval, any occurrence.
- P1: OTP or number-intelligence provider unavailable rate > 5 percent for 5 minutes.
- P1: number-intelligence circuit open for > 10 minutes.
- P1: `auth_identity_adapter_context_total{reason_code="kratos_unavailable"}` > 1 percent for 5 minutes.
- P1: `auth_step_up_denied_total{reason_code="target_mismatch"}` spike above baseline for 10 minutes.
- P1: `auth_step_up_denied_total{reason_code="nonce_mismatch"}` > 5 in 10 minutes.
- P1: Redis fallback active for Postgres-backed buckets > 10 minutes or fail-closed bucket denial > 1 percent for 5 minutes.
- P2: OTP rate-limit denials > 3x 7-day same-hour baseline.

### Runbooks

Runbooks must exist before production enablement for:

- OTP provider outage.
- Number-intelligence provider outage.
- Kratos outage, assurance downgrade, or ambiguous identity mapping.
- Step-up registry drift.
- Audit writer outage.
- Phone-risk false positive support handling.
- Emergency disable of a protected action without bypassing step-up.

## Testing Plan

### Unit Tests

- Phone normalization through the libphonenumber-compatible parser, HMAC storage, proof-flow reference hashing, local proof send-decision expiry, and no raw proof persistence.
- Kratos evidence parsing, assurance-level mapping, active method mapping, and stable denial reason mapping.
- JOSE helper verification for step-up signing profile, JWS/JWK validation, `issuer`, `audience`, `alg`, `kid`, rotation, clock skew, rejected malformed tokens, and no decode-only authorization path.
- Rate-limit key derivation does not require account lookup.
- Registry proof policy evaluation for every initial action row.
- Step-up target hash generation, golden vectors, pepper-id parsing, rotation dual-read, and mismatch behavior.
- Step-up nonce hash generation, golden vectors, JWT `nonce_hash` claim comparison, and nonce replay denial.
- Risk matrix decisions for `clear`, `manual_monitoring`, `recent_port`, `recycled_suspected`, `blocklisted`, `dpdp_phone_lock`, `provider_unknown`, `support_review`, `denied`, and device-risk inputs.
- Rate-limit `Retry-After` calculation for every bucket in the normative rate-limit table.

### Integration Tests

- Postgres RLS denies cross-tenant actor, capability, device, proof send-decision, and step-up reads, using the shared RLS fixtures instead of copy-pasted per-route setup.
- Redis unavailable path either uses defined Postgres fallback or fails closed.
- MSG91 timeout, 5xx, malformed success, and duplicate status callbacks.
- Twilio WhatsApp fallback allowed and denied cases.
- Audit failure aborts proof send-policy, adapter-context mutation, and step-up mutations.
- Kratos unavailable, revoked, expired, downgraded, or ambiguous evidence fails closed and cannot issue a step-up token.
- Protected route guard consumes token once and prevents downstream execution on denial.
- KMS target pepper and nonce pepper unavailable fail closed for challenge creation and token consume.
- Support recovery risk unlock writes case, approval, phone-risk, session revocation, and audit changes transactionally; if runtime is deferred, routes requiring it fail closed or remain disabled.

### E2E Tests

- Customer login happy path.
- Login unknown phone and registered phone have matching response shape and timing envelope.
- Customer account deletion requires fresh proof and same-device token consume.
- Payment method removal target mismatch denies.
- Owner payout config change requires second approver when registry policy requires it.
- Staff compliance query requires staff strong proof, case ID, two-person approval, and audit.
- Recycled-number risk sends user to support review and does not expose account details.
- Support recovery risk unlock requires distinct requester/approver, staff proof, approved case, and rollback re-locks risk.
- When support recovery or two-person runtime execution is deferred, E2E coverage may assert the documented fail-closed denial or disabled route behavior instead of an executed approval/recovery happy path.

### Contract Tests

- OpenAPI schemas for every auth endpoint and problem code.
- Logout, logout-all, session list, and session revoke contracts cover success, stable errors, idempotency replay, idempotency mismatch, own-actor, and cross-actor cases.
- Generated TypeScript web/Expo clients compile and expose typed problem codes.
- Generated Go guard constants/metadata and generated TypeScript UI/client constants match active migration seed rows.
- Protected route inventory matches `auth_step_up_action.route_patterns` using shared route inventory and action-registry fixtures.
- oasdiff and Spectral gates fail on unregistered protected routes, missing adapter metadata, raw secret examples, local refresh-token authority, and ad hoc action strings.
- Deferred or future action notes are absent from migration seed rows, generated Go guard metadata, generated TypeScript UI/client constants, route metadata, and route inventory; a placeholder protected route for such an action fails route-diff, oasdiff, and Spectral gates unless a future accepted owning spec or ADR supplies the full registry contract.
- Backward-compatible error shape for old supported clients from V2-050.
- Client analytics schemas reject raw OTP, token, phone, target id, nonce, and WebAuthn payload fields.
- Catalog and target-object authorization checks use reusable fixtures/helpers for target loading, tenant binding, capability assertions, route metadata, and registry lookup; copy-pasted per-route authorization tests are rejected in review.

### Permission and Negative Tests

- Base-session-only step-up challenge verify fails.
- Stolen session credential cannot issue a step-up token without proof.
- Expired Kratos proof evidence cannot be used as step-up proof.
- Staff SMS OTP cannot satisfy `staff_totp_or_webauthn`.
- Second approver same as requester is denied.
- Two-person approval with same session or same device binding is denied even when actor differs through account switch.
- Support recovery on `blocklisted`, `dpdp_phone_lock`, or `denied` phone risk is denied and cannot lower risk.
- Platform member without case cannot read or revoke another actor session.
- Role string without capability is denied.
- Cross-tenant target ID returns non-disclosing denial.
- Step-up token replay, nonce mismatch, target mismatch, route mismatch, action mismatch, capability mismatch, device mismatch, stale session, revoked session, disabled registry row, and expired token all deny and audit.

### Concurrency Tests

- Parallel adapter-context checks do not create duplicate device posture mutations and replay only through matching V2-004 `idempotency_record` entries.
- Concurrent Kratos revocation or assurance downgrade during challenge creation prevents token issuance.
- Two concurrent step-up consumes of one token result in exactly one success.
- OTP resend race respects per-phone, per-device, per-IP/network, per-action, and per-challenge rate limits at the exact thresholds in this spec.
- Registry disable during challenge prevents token issuance or route consume according to current registry state.

### Mobile and Web Security Tests

- Secure-storage adapter is the only holder of Kratos native session tokens and Zapna device secrets.
- Local cache contains no raw OTP, token, or phone.
- App/runtime version too old receives typed upgrade error.
- Same-device challenge continuation is enforced after app restart.
- Offline clients cannot queue protected high-risk actions without a fresh online challenge.

## Acceptance Criteria

- [ ] All active registry rows in this spec are present in migration seed data, generated Go guard constants/metadata, and generated TypeScript UI/client constants.
- [ ] Every protected route has an active registry row and every active registry row has a route-diff test.
- [ ] Deferred or future action notes such as `account_merge` are excluded from active seed data, generated Go guard metadata, generated TypeScript UI/client constants, and route metadata; route-diff, oasdiff, and Spectral gates fail any attempted protected route until a future owning spec or ADR supplies full registry ownership, target hashing, shared guard tests, and denial/audit coverage.
- [ ] Base-session-only requests cannot obtain or consume a step-up token.
- [ ] OTP send performs rate-limit and risk checks before account lookup and has non-disclosing responses.
- [ ] Kratos owns proof verification, and Zapna tests prove no local raw OTP persistence, no raw proof payload storage, and no Zapna-owned OTP verifier path.
- [ ] HLR/number-intelligence and proof-provider outage fail closed for high-risk auth paths.
- [ ] Kratos owns session continuation; Zapna tests prove there is no second refresh-token authority and revoked, expired, reused, downgraded, or ambiguous Kratos evidence fails closed.
- [ ] Step-up tokens are durable single-use and target-bound.
- [ ] Admin/support cross-tenant access requires explicit capability, case, staff proof, and audit; no interactive RLS bypass is used.
- [ ] Phone normalization uses a libphonenumber-compatible parser for E.164 canonicalization; tests prove custom regex-only parsing is limited to preliminary shape checks and that India/MSG91 risk policy remains Zapna-owned.
- [ ] Step-up JWT/JWS/JWK handling uses a Go JOSE library or equivalent reviewed JOSE implementation; tests prove hand-rolled JWT verification/signing and decode-only authorization decisions are rejected while target, nonce, capability, session, and device checks still run.
- [ ] Audit, OpenTelemetry metrics, OpenTelemetry traces, log correlation, dashboards, alerts, and runbooks named above exist before production enablement, and Postgres append-only audit remains the source of truth.
- [ ] Rollback drills prove protected actions are disabled rather than allowed without step-up.
- [ ] Target hash implementation matches the canonical field list, HMAC/pepper format, rotation behavior, and all golden vectors in this spec.
- [ ] Step-up nonce persistence, verify request echo, JWT `nonce_hash`, token row hash, replay denial, and nonce golden vectors pass unit, integration, and negative tests.
- [ ] Exact rate-limit thresholds, windows, bucket keys, counters, and `Retry-After` values from this spec are covered by boundary tests.
- [ ] Adapter-context duplicate mutation replay returns only matching V2-004 `idempotency_record` responses for the same `(tenant_id, scope, key)` and server canonical `request_hash`; same-key/non-matching-hash returns V2-004 `409 idempotency.key_reuse`.
- [ ] All `/v1/auth/*` endpoint success and error responses are represented in OpenAPI, generated clients, and contract tests.
- [ ] oasdiff plus Spectral route gates enforce protected-action registry coverage, adapter metadata, and no local identity/session authority in OpenAPI.
- [ ] Stable problem-code table has no unregistered auth codes in API handlers, UI state mappings, rollback docs, logs, or tests.
- [ ] Shared helpers/fixtures cover RLS, route inventory, action registry, and catalog/target-object authorization checks so protected-route tests do not copy-paste divergent setup.
- [ ] Support recovery and two-person approval workflows use the V2-026 source-of-truth tables, distinct actor/Zapna-local session/device gates, protected registry actions, rollback behavior, and audit events; if runtime execution is deferred, acceptance evidence may be fail-closed or disabled-route tests proving affected routes do not execute downstream mutations.
- [ ] Client analytics and structured logs use only the approved outcome/reason enums and reject raw OTP, token, phone, nonce, target id, and full IP fields.
- [ ] Rollout flags, owners, default states, approval gates, disabled registry row behavior, and rollback drill pass/fail evidence are recorded before any production tenant enforcement.

## Rollout Plan

### Feature flags and gates

All controls are default off in production and owned by the identity and
security owner unless a row names an additional approver. For Phase 1, V2-026
owns the allowlisted local configuration and action-registry
`enabled`/`enforcement_mode` plumbing as well as the auth-safe semantics below.
It must not import V2-048 APIs, SDKs, evaluators, or kill switches. A later
accepted V2-048 adapter may replace only the plumbing behind this V2-026-owned
contract.

| Flag | Default | Owner/approver | Enables | Promotion gate | Rollback behavior |
|---|---|---|---|---|---|
| `auth_kratos_identity_adapter_v1` | off | Identity, SRE, Security | `ZapnaAuthAdapter` acceptance of Kratos session evidence | Adapter tests for accepted, revoked, expired, downgraded, ambiguous, and unavailable Kratos evidence pass in staging | Disable adapter acceptance or force Kratos re-login; do not fall back to local session authority. |
| `auth_proof_send_policy_v1` | off | Identity, Messaging | Non-disclosing proof send-policy, timing parity, safe Kratos proof handoff metadata | Provider sandbox, Kratos proof-flow, and timing parity tests pass | Suppress proof sends and show provider unavailable; do not reveal account state. |
| `auth_number_intelligence_fail_closed_v1` | off | Identity, Risk | Number-intelligence checks and provider_unknown fail-closed | HLR outage drill passes | Deny high-risk SMS proof and route to support/alternate proof. |
| `auth_postgres_rate_limit_fallback_v1` | off | Identity, SRE | Postgres fallback for marked buckets | 15-minute capacity drill passes thresholds in this spec | Buckets without safe fallback fail closed. |
| `auth_route_diff_gates_v1` | off | Identity, Security, SRE | oasdiff and Spectral route-diff enforcement in CI | Route inventory, OpenAPI, and registry fixtures are clean | Block release; do not bypass protected-route registration. |
| `auth_step_up_shadow_v1` | off | Identity, Security | Registry drift checks and dry-run challenge decisions | Route inventory diff clean for 7 days | Disable shadow logging; protected production mutations remain disabled or enforced. |
| `auth_step_up_enforce_staff_v1` | off | Identity, Security, Support | Staff/internal protected action enforcement | Staff runbook, support training, alert routing, and provider drills pass | Disable protected entry points or rows; guard still denies missing proof. |
| `auth_support_recovery_case_v1` | off | Identity, Support, DPO | `auth_support_recovery_case` and risk unlock route | Two-person approval, rollback, and privacy audit tests pass | Stop new cases; existing approved but unexecuted cases expire; executed cases can roll back. |
| `auth_step_up_enforce_pilot_tenant_v1` | off | Identity, Pilot owner | One pilot tenant enforcement | Staff enforcement stable 7 days, pilot smoke and rollback drill pass | Disable pilot protected entry points; existing tokens deny if row disabled. |
| `auth_step_up_enforce_all_tenants_v1` | off | Identity, Security, SRE | General tenant enforcement | Pilot stable 14 days, dashboards/alerts green, support staffing ready | Disable affected action rows or entry points; no bypass flag exists. |

Approval evidence must include flag value, approving actor, timestamp, environment, dashboards checked, rollback command, and drill result.

1. Deploy schema for actor identity mapping, capability grants, device bindings, proof send decisions, phone risk, blocklist, registry, step-up challenges, step-up tokens, and auth security events.
2. Seed the initial action registry with `enabled = false`, `enforcement_mode = shadow`, and `registry_version = 1`; rows are active for route-diff checks but cannot authorize production mutation.
3. Enable the Kratos identity adapter in staging and prove fail-closed behavior for unavailable, revoked, expired, downgraded, reused, and ambiguous Kratos evidence.
4. Enable proof send-policy non-disclosure, proof-flow metadata hashing, CSPRNG timing noise, and provider fail-closed behavior in staging with provider fakes, Kratos fixtures, and sandbox templates.
5. Enable number-intelligence checks in staging. If the provider is unavailable, staging must demonstrate fail-closed behavior.
6. Enable oasdiff and Spectral route gates in CI before any protected action row can enter enforce mode.
7. Enable step-up in shadow mode only for staging, CI, and non-mutating dry-run probes; production protected mutations remain disabled until their registry rows are in `enforce`.
8. Enable enforcement for internal/staff tenants, then one pilot tenant, then all tenants.
9. Rollback path: disable new high-risk action entry points or set registry rows to `disabled`; do not disable guard enforcement. Existing protected routes must return `auth.step_up_required`, `auth.step_up_action_disabled`, or `auth.step_up_unavailable`, not proceed unprotected.
10. Cleanup: remove shadow-only metrics and stale flags after 30 days of stable enforcement.

### Disabled registry row behavior

- `enabled = false` denies challenge creation with `auth.step_up_action_disabled`.
- `enforcement_mode = shadow` may record dry-run decisions but cannot authorize a production mutation.
- `enforcement_mode = disabled` denies challenge creation and token consume. Existing tokens for that action deny at consume and emit reason `registry_disabled`.
- Removing a row is allowed only after route inventory shows no protected route consumes it and all issued tokens are expired or revoked.

### Rollback drill pass/fail criteria

Rollback drills pass only when: protected mutation returns one of the stable deny codes above, no downstream business mutation occurs, audit and metrics are written, support dashboard shows the disabled action within 5 minutes, and re-enabling requires the same approval gate as initial rollout. Drills fail if any request proceeds without proof, if denial is not audited, if generated clients see an unknown problem code, or if support cannot identify the affected action and tenant.

### Support readiness

Before production enforcement, support must have runbooks for OTP provider outage, number-intelligence outage, Kratos outage, assurance downgrade, ambiguous identity mapping, registry drift, audit outage, false-positive phone risk, support recovery rollback, two-person approval expiry, and emergency action disable. Support tooling must show adapter context status, Kratos evidence status, device status, phone-risk status, challenge/token status, registry row state, approval state, recovery case state, and audit timeline without raw OTP, token, phone, or full IP.

## Implementation Notes

- Use server time for all expiry and freshness checks.
- Use KMS-managed peppers for HMAC values and rotate peppers through dual-read migration.
- Use a standard libphonenumber-compatible parser/normalizer for all phone input that reaches auth decisions; regex checks may reject obviously malformed input before parsing but must not be the source of E.164 truth.
- Use a Go JOSE library or equivalent reviewed JOSE implementation for step-up JWT/JWS/JWK operations; never hand-roll signing, verification, key selection, or claim validation.
- Store raw Kratos session tokens/cookies and step-up tokens only on the client or Kratos boundary; Zapna stores only hashes, references, and claims needed for revocation and audit.
- Use transactions for adapter-context mutation, proof send decisions, step-up token issuance, token consume, and audit insertion.
- Do not trust client tenant, target, risk, actor, or capability fields.
- Downstream protected routes must load the target object before computing target hash and consuming the token.
- User-visible strings are localized outside API handlers; API returns stable codes.

## Open Questions

No implementation-blocking open questions for V2-026. Provider procurement, template approval, and final retention classes are tracked as dependencies, and this spec defines fail-closed behavior until those dependencies are healthy.

## Definition of Done

- The OpenAPI auth contract, registry seed, migrations, generated Go guard metadata, generated TypeScript UI/client constants, guards, workers, metrics, alerts, runbooks, and tests above are implemented.
- The negative test matrix passes in CI and the provider outage drills pass in staging.
- V2-026 can be used by downstream specs only through the registry and shared guard; ad hoc step-up checks are rejected in review.
