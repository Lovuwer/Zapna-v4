# V2-026 Follow-Up Contract: Native Session Acquisition and Picker Outlet Membership

Status: design approved; implementation planning pending

Approved: 2026-07-21

## Goal

Publish the two missing V2-026 integration contracts required by the V2-016
picker workflow without reimplementing V2-026 or creating a second identity,
session, capability, tenant, outlet, or assignment authority.

This follow-up is one contract with two independently mergeable slices:

1. Native Kratos session acquisition for Expo clients.
2. Outlet-scoped picker membership and provisioning.

The slices own disjoint files and may be implemented and reviewed in parallel.
V2-016 may consume either slice only after that slice merges.

## Foundation Usage Evidence

- Owning product/spec slice: V2-026 auth/capability follow-up required by
  V2-016.
- Foundation dependencies read: V2-001, V2-004, V2-026, V2-050, V2-016,
  V2-024, the Phase 1 workflow map, and the V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Foundation owner for release evidence/gates: V2-001.
- Canonical outlet owner: V2-024.
- Consumer: V2-016 picker queue, claim, and Expo authentication.
- Forbidden or deferred specs considered: V2-048 rollout infrastructure,
  device pairing, offline auth/mutations, external IAM/ReBAC engines, and
  V2-030 team-management UI.
- Existing modules extended: `authstepup`, `authz`, V2-004 idempotency/audit
  patterns, the V2-050 contract generator, and the shared native secure-storage
  module.
- New foundation introduced: No.

## Current Implementation Evidence

V2-026's accepted domain implementation remains the authority for Kratos
evidence validation, identity mapping, revocation, safe auth context, OTP
send/verify policy, capability grants, and secure native token storage. The
repository does not, however, wire `OTPService` in `cmd/core`, and only test
fakes currently implement its proof-provider, rate-limit, phone-risk,
account-resolution, and device-risk ports. Slice A must close that runtime seam
for its bounded native-login scope; a fake-backed route is not acceptance.

Existing deep modules and seams to reuse:

- `services/core/internal/authstepup/otp_handlers.go` owns OTP proof policy and
  the `OTPProofProvider` seam.
- `services/core/internal/authstepup/session_kratos_http.go` validates and
  revokes Kratos session evidence.
- `services/core/internal/authstepup/kratos_adapter.go` maps safe Kratos
  evidence to Zapna identity context.
- `services/core/internal/authz/object_predicate.go` is the object-authorization
  seam used by runtime route guards.
- `services/core/internal/authz/capability.go` owns the in-process actor and
  capability representation.
- `packages/api-client-ts/src/native-secure-auth-storage.ts` is the shared
  native secret adapter. It can store, load, and purge the Kratos native
  session token and device secret.
- `packages/api-client-ts/src/client.ts` already supports fresh asynchronous
  bearer lookup for each request.
- `outlet(tenant_id, store_id, outlet_id)` is the V2-024 canonical outlet
  authority.

Two gaps remain:

- OTP login verification returns safe identity context but does not give a
  native client a Kratos session token to store.
- Tenant membership and `picker_assignment` cannot authorize an unclaimed
  outlet queue. No outlet-scoped picker membership exists.

One implementation prerequisite is therefore part of Slice A rather than a
third product slice: the existing V2-026 OTP policy must be composed with
concrete production adapters and passed to `httpserver.Options.OTPService`.
This is foundation completion needed to make the native contract reachable,
not a new OTP policy or identity authority.

The existing V2-026 production-readiness verdict remains blocked by its trusted
staging evidence gates. This follow-up does not reinterpret that verdict and
does not claim production readiness.

## Chosen Architecture

One V2-026 follow-up contract contains two deep modules with separate
interfaces and ownership. Combining the implementations would reduce locality:
the first slice is a credential-transfer and native-client concern, while the
second is a Postgres/RLS and object-authorization concern.

### Slice A: Native session acquisition

#### Module and seam

The server-side module extends `authstepup` with a native-only login completion
operation. The client-side module exposes one interface:

```ts
completeNativeOTPLogin(input): Promise<NativeIdentityContext>
```

The implementation hides proof submission, the one-time Kratos native session
token, immediate OS-backed persistence, safe session-context confirmation, and
failure cleanup. UI callers never receive the raw token.

The production adapter remains the existing Kratos proof/session seam. Slice A
must supply and wire concrete implementations for every `OTPService` port used
by picker login: the Kratos proof provider and existing-identity resolver, a
thin adapter over the existing V2-026 `RateLimitEvaluator` and Postgres counter,
the Postgres phone-risk lookup, the existing adapter-context device store, the
device-risk checker, the existing decision store, the existing audit writer,
and the existing `IndiaSMSDispatchGate`. The picker contract requires a
pre-provisioned identity and sends `register_if_missing=false`; registration of
unknown identities remains outside this follow-up.

Runtime configuration loads the approved DLT gate through
`ZAPNA_CORE_AUTH_OTP_SMS_DLT_ALLOWED`,
`ZAPNA_CORE_AUTH_OTP_SMS_DLT_TEMPLATE_ID`, and
`ZAPNA_CORE_AUTH_OTP_SMS_SENDER_ID`. Production readiness is false unless the
boolean is explicitly true and both identifiers are nonempty and valid for the
configured provider. Missing/invalid DLT configuration fails closed before
provider dispatch and does not fall back to an unregistered sender/template.

The client-visible `proof_flow_ref` remains Zapna-owned. For dispatched login
proofs, `OTPProofProvider.StartOTPFlow` creates the Kratos native login flow and
returns its raw provider flow ID only to `OTPService`. A new auth-specific flow
sealer wraps that ID in a versioned AES-256-GCM envelope bound by associated
data to purpose, client surface, and expiry. The service first records an
internal random provisional hash so audit exists before the external call;
after provider acceptance one store transaction replaces it with the sealed
reference hash, records `sent`, and writes the provider-accepted audit event.
Only then is the sealed Zapna reference returned.

The sealed reference may be stored and replayed by the existing V2-004 OTP-send
idempotency response ledger. It is short-lived continuation data, not a session
token, and reveals no Kratos flow ID without the server key. The database stores
only its hash outside that existing response ledger. Suppressed responses keep
an indistinguishable server-generated dummy reference. Raw provider flow IDs
never enter Postgres, HTTP responses, logs, audit, telemetry, or fixtures.

The auth flow-sealing keyring is V2-026-owned and separate from upload/storage
keys. It reuses the repository's established versioned primary/decrypt-only
keyring and authenticated-envelope discipline, loaded from the secret-file path
in `ZAPNA_CORE_AUTH_OTP_FLOW_KEYRING_FILE`; no key bytes are accepted directly
from ordinary environment variables. Missing, malformed, duplicate, or
synthetic production key material fails readiness.

`OTPProofProvider` gains a distinct `CompleteNativeLoginFlow` operation rather
than changing the safe response of `VerifyOTPFlow`. `OTPService` looks up the
decision by the sealed-reference hash, checks the recorded surface and expiry,
then parses `device_binding_proof`, derives its secret digest through the
existing `ReferenceHasher`, and calls the existing
`PostgresAdapterContextStore.LookupActiveDevice` with the stored actor and
tenant. `DevicePosture` is extended only with its stored `ClientSurface`; the
service requires an active/trusted binding whose actor, tenant, binding ID,
secret hash, and client surface all match. Missing, malformed, revoked,
risk-locked, cross-actor, cross-tenant, wrong-surface, or wrong-secret proofs
fail closed before Kratos is called.

Only after that check does the service unseal the provider flow ID and pass it
to Kratos's pinned native-login-flow update operation. The provider submits the
code and returns the one-time native session token plus mapped safe identity
context. The verified device-binding ID, not a provider-supplied alternative,
is written into the safe verified handoff and required by subsequent
session-context confirmation. If a post-issuance actor, tenant, session, or
device-binding mismatch is detected, the raw token is not returned and the
server performs the same bounded best-effort revocation. The existing
`/v1/auth/otp/verify` behavior and response remain unchanged.

Kratos native flow create/update endpoints are private core dependencies and
must not be exposed by public/mobile ingress. Release verification includes a
negative probe proving that a mobile client holding the sealed reference and
OTP cannot reach either Kratos endpoint directly.

#### HTTP contract

Publish one native-only operation:

```text
POST /v1/auth/native-session/complete
```

Reserve the V2-050 route migration identifier:

```text
202607210050_v2_026_native_session_route.sql
```

Reserve the V2-026 proof-decision migration identifier:

```text
202607210027_v2_026_otp_client_surface.sql
```

The latter adds a constrained, nullable `client_surface` column to
`auth_proof_send_decision`. Existing rows remain `NULL` because their original
surface cannot be reconstructed safely and they are ineligible for native
completion. New decisions must persist a validated non-null surface
immutably. Lookup returns it so completion compares the request to the recorded
value before calling Kratos.

Request:

```json
{
  "proof_flow_ref": "opaque-flow-reference",
  "otp_code": "123456",
  "device_binding_proof": "opaque-client-proof",
  "client_surface": "picker_app"
}
```

Allowed `client_surface` values are `customer_app`, `picker_app`, and
`rider_app`. The server verifies that the value matches the stored proof-flow
decision; it is not authorization input.

Success response:

```json
{
  "native_session_token": "opaque-kratos-token",
  "identity_context": {
    "actor_id": "opaque-actor-id",
    "actor_type": "tenant_member",
    "assurance_level": "aal1",
    "risk_level": "low",
    "expires_at": "server-timestamp"
  }
}
```

The raw token is permitted only in this one success response and transient
client memory. It is forbidden from Postgres, V2-004 idempotency response
records, audit events, logs, metrics, traces, analytics, fixtures, problem
bodies, screenshots, and support views.

The response must set `Cache-Control: no-store` and `Pragma: no-cache`.
Generated types may expose the transport field only to the shared native auth
module; app presentation code must not import or return that transport type.

#### At-most-once and retry behavior

This credential-issuance operation is deliberately non-replayable. It must not
use V2-004 response-body idempotency because the current idempotency ledger
persists response bytes. Kratos proof-flow consumption is the at-most-once
authority.

A retry after the proof flow is consumed returns the existing non-disclosing
`auth.otp_invalid` problem. A request after server expiry returns
`auth.otp_expired`. Neither path replays the token. No second local session or
refresh authority is introduced.

This narrow exception applies only to one-time external credential issuance.
Every Zapna-owned state mutation performed during completion, including audit
and safe handoff state, remains transactional and fail-closed.

Completion writes a safe attempt event before calling Kratos. After Kratos
returns a token, the existing proof-decision row is locked and the verified
handoff plus success audit are committed atomically before the HTTP response is
written. If that transaction or response preparation fails, the server makes a
bounded best-effort revocation using the still-transient token and reports an
operational failure without returning it. A process crash in this window can
leave only an unreachable Kratos session: the token has not been returned,
persisted, or logged. No exact abandoned-session metric is claimed for a hard
process crash. The durable pre-call attempt event and bounded Kratos session
expiry are the residual controls; retry remains denied by Kratos flow
consumption.

#### Client flow

1. The generated client submits the native completion request.
2. The shared native auth module receives the token in function-local memory.
3. It immediately calls the existing OS-backed
   `storeKratosNativeSessionToken` adapter.
4. It confirms the session through the existing Zapna session-context path
   using fresh bearer lookup.
5. It returns only safe identity context to the app.

If secure storage fails, the module purges local auth state, makes a best-effort
current-session revocation with the transient token, and returns a bounded local
failure. The UI restarts login; it never displays or logs the token. If session
context confirmation fails, the module performs the same purge/revoke behavior.

#### Slice A ownership

The executable plan may own only the existing V2-026/V2-050 auth contract and
shared native-client paths needed for this operation. Its exact ownership is:

```text
services/core/internal/authstepup/otp_handlers.go
services/core/internal/authstepup/otp_handlers_test.go
services/core/internal/authstepup/otp_contract_test.go
services/core/internal/authstepup/proof_send_decision.go
services/core/internal/authstepup/proof_send_decision_test.go
services/core/internal/authstepup/otp_store.go
services/core/internal/authstepup/otp_store_integration_test.go
services/core/internal/authstepup/otp_flow_sealer.go
services/core/internal/authstepup/otp_flow_sealer_test.go
services/core/internal/authstepup/otp_runtime.go
services/core/internal/authstepup/otp_runtime_test.go
services/core/internal/authstepup/otp_runtime_integration_test.go
services/core/internal/authstepup/adapter.go
services/core/internal/authstepup/adapter_context_store.go
services/core/internal/authstepup/adapter_context_store_test.go
services/core/internal/authstepup/store.go
services/core/internal/authstepup/store_test.go
services/core/internal/authstepup/otp_kratos_http.go
services/core/internal/authstepup/otp_kratos_http_test.go
services/core/internal/authstepup/kratos_adapter_test.go
services/core/internal/authstepup/session_kratos_http_test.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/server_test.go
services/core/internal/api/route_record.go
services/core/internal/api/route_record_test.go
services/core/internal/api/openapi.go
services/core/internal/api/openapi_test.go
services/core/cmd/core/main.go
services/core/migrations/202607210027_v2_026_otp_client_surface.sql
services/core/migrations/202607210050_v2_026_native_session_route.sql
packages/api-contracts/openapi/core-service.v1.openapi.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
packages/api-contracts/openapi/core.v1.json
packages/api-client-ts/src/generated/core.ts
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/native-auth-session.ts
packages/api-client-ts/src/native-auth-session.test.mjs
packages/api-client-ts/src/index.ts
```

Generated files are edited only by the generator in this slice. No app route or
screen is part of Slice A. The store extends its existing transaction-local SQL
in `otp_store.go`; it does not edit shared SQLC inputs or generated database
output. `otp_runtime.go` owns only thin composition adapters around the existing
V2-026 rate-limit, risk, Kratos, decision-store, device-risk, and audit
authorities plus the existing India DLT gate; it must not introduce a second
policy engine, device store, or identity table.

### Slice B: Picker outlet membership

#### Module and seam

The persistence module owns the lifecycle of a picker worker's relationship to
one canonical outlet. The existing `authz.EvaluateObjectPredicate` seam exposes
the authorization decision to V2-016 through one new predicate:

```go
const PredicatePickerOutletMembership = "picker_outlet_membership"
```

The in-process actor carries exact active outlet scopes:

```go
type OutletScope struct {
    TenantID string
    StoreID  string
    OutletID string
}
```

The predicate requires all of the following:

- the exact route capability;
- an active `tenant_member` actor;
- existing membership in the object's tenant;
- nonempty server-loaded tenant, store, and outlet identifiers; and
- an exact active `(tenant_id, store_id, outlet_id)` picker membership.

Every tenant, store, outlet, actor-type, or membership mismatch is hidden as
`object.not_found`. The existing `picker_assignment` predicate remains the
authority for claimed task and order operations.

#### Data contract

Reserve migration identifier:

```text
202607210026_v2_026_picker_outlet_membership.sql
```

The migration adds the membership table plus the one canonical pilot service
actor/capability seed described below; it adds no other schema or grants:

```text
auth_picker_outlet_membership
  tenant_id UUID
  store_id UUID
  outlet_id UUID
  actor_id UUID
  status active|revoked
  version BIGINT > 0
  granted_at TIMESTAMPTZ
  revoked_at TIMESTAMPTZ nullable
```

The primary key is `(tenant_id, store_id, outlet_id, actor_id)`. The table has
an exact composite foreign key to the V2-024 `outlet` table and a foreign key to
`auth_actor_identity`. Status/revocation-time coherence is enforced by database
constraints. Tenant RLS is enabled and forced with both `USING` and
`WITH CHECK` policies.

Do not add outlet columns to `auth_actor_capability`. Capabilities remain the
tenant-scoped action authority; membership is the worker-to-outlet relation.
Do not encode outlet IDs in capability strings, reuse task assignment IDs, or
introduce a generic actor-object membership framework.

#### Provisioning contract

The concrete V2-026 Postgres module publishes lookup, bind, and versioned revoke
operations. It does not introduce an interface with only one implementation.

The module publishes one narrow management capability owned by this follow-up:

```text
picker.outlet_membership.provision
```

The requester and target are always distinct fields. Bind accepts
`PickerOutletMembershipBindRequest{RequesterActorID, TargetActorID, TenantID,
StoreID, OutletID, IdempotencyKey, RequestID}`. Revoke accepts the same fields
plus `ExpectedVersion`. The module computes the canonical request hash; callers
cannot supply it. Both return
`PickerOutletMembershipResult{TargetActorID, TenantID, StoreID, OutletID,
Status, Version, GrantedAt, RevokedAt}` with no capability or identity secrets.

Before target validation or mutation, the transaction verifies the canonical
pilot service actor published by this migration: actor type `service`, status
`active`, and active global `system_seed` capability
`picker.outlet_membership.provision`. The migration reserves actor ID
`a0260000-0016-4026-8026-000000000001` and the identity hash is SHA-256 of the
non-secret canonical principal string `service:picker-access-provision:v1`.
This uses the existing `auth_actor_identity` and `auth_actor_capability`
authorities; it creates no identity or grant table.

The CLI uses that fixed requester and a dedicated deployment secret for its
database connection; requester identity cannot be supplied by a flag or free
environment value. The module permits this service only the fixed bind/revoke
operations and six published picker grants. It cannot grant its own management
capability, arbitrary capabilities, or change actor identity. Safe audit fields
contain both requester and target actor IDs in the access-controlled audit
record. Missing/inactive seed identity or capability fails closed.

Bind and revoke use the same serialized transaction skeleton:

1. Begin one V2-004 platform-global database transaction and lock/validate the
   canonical pilot service actor plus its global system-seed capability.
2. Switch that same transaction to the exact tenant with
   `db.WithTenantScopeTx`.
3. Call `idempotency.PostgresStore.BeginTx` before target-domain reads or
   locks.
4. Lock the same active target `auth_actor_identity` row `FOR UPDATE`.
5. Lock canonical outlet and membership rows in deterministic
   `(tenant_id, store_id, outlet_id, actor_id)` order.
6. Apply membership/capability mutations and write the required safe audit.
7. Call `idempotency.PostgresStore.CompleteTx` with the safe response.
8. Commit once.

An exact replay returns the completed safe response without acquiring domain
locks or incrementing versions. Reusing a key with a different canonical
request hash returns the existing V2-004 idempotency-key-reuse problem and
performs no mutation. A failed audit, completion, or commit exposes no partial
membership or capability state.

Within that skeleton, bind:

1. Locks and validates the active `tenant_member` actor.
2. Locks and validates the canonical active outlet lineage.
3. Creates or reactivates the exact picker outlet membership.
4. Ensures the six tenant-scoped picker capability grants exist:
   `picker.tasks.read`, `picker.tasks.claim`, `picker.orders.read`,
   `picker.lines.resolve`, `picker.orders.pack`, and
   `picker.pickup.handoff`.
5. Writes the required safe audit event.
6. Completes the existing V2-004 idempotency record atomically.

Rebinding a revoked row changes `status` from `revoked` to `active`, clears
`revoked_at`, sets a new `granted_at`, and increments `version` exactly once.
An idempotent replay never increments it. Binding an already-active membership
with a new valid key returns its current representation without a version bump;
same-key/different-input remains the stable V2-004 key-reuse error.

Revoke locks the actor's picker memberships in that tenant, checks
`expected_version`, revokes the selected membership, and revokes the six picker
capabilities only when no other active picker outlet membership remains for the
actor in that tenant. Audit or idempotency failure rolls back the entire change.
The actor-row lock shared with bind prevents a concurrent bind from racing the
final-membership capability decision. A stale version returns the stable
retryable `object.version_conflict` problem and performs no mutation. Only an
already-authorized requester receives the safe current membership projection
and current version needed to refetch and retry; denied callers receive no
target state.

Until V2-030 publishes owner/team-management HTTP routes, the pilot operational
adapter is a narrow `picker-access-provision` command modeled on the existing
`upload-access-provision` command. It calls the same concrete module and adds no
second provisioning authority. Its bind/revoke flags provide the target and
outlet tuple, idempotency key, request ID, and revoke expected version; the
requester is the fixed pilot service actor above. V2-030 may later call the
module directly with an independently authenticated human requester after its
team-management contract merges; it may not inherit the pilot service
credential or weaken these request/result contracts.

The concrete module publishes `ListActivePickerOutletMemberships(actor_id,
tenant_id)` using transaction-local SQL colocated in
`picker_outlet_membership.go`, matching the existing V2-026 store style. Slice
B does not edit a session loader or public session response. The later V2-016
route resolver is the only consumer allowed to call this lookup and construct
the request-local `authz.Actor.OutletScopes` before evaluating the predicate.
Until that explicit integration merges, the predicate is published but is not
wired to a route.

#### Slice B ownership

Its exact owned paths are:

```text
services/core/migrations/202607210026_v2_026_picker_outlet_membership.sql
services/core/internal/authz/capability.go
services/core/internal/authz/capability_test.go
services/core/internal/authz/object_predicate.go
services/core/internal/authz/object_predicate_test.go
services/core/internal/authstepup/picker_outlet_membership.go
services/core/internal/authstepup/picker_outlet_membership_test.go
services/core/internal/authstepup/picker_outlet_membership_integration_test.go
services/core/cmd/picker-access-provision/main.go
services/core/cmd/picker-access-provision/main_test.go
specs/_capability_registry.md
```

Slice B deliberately owns no SQLC input or generated database output. It must
not edit `services/core/sqlc.yaml`, V2-016 task tables, routes, OpenAPI,
generated TypeScript clients, or picker app screens. Slice A and Slice B
therefore have disjoint file and migration ownership and remain independently
mergeable.

## Transactions, Failure, Security, and Privacy

- Native credential transfer never enters a database transaction, retry
  ledger, log, audit payload, metric label, trace attribute, or problem body.
- Safe OTP handoff/audit changes remain transactional and fail closed.
- Membership bind/revoke uses V2-004 tenant context, canonical lock ordering,
  idempotency, audit, and rollback behavior.
- Bind and revoke serialize on the same actor identity row; no network call
  occurs between `BeginTx` and `CompleteTx`.
- Membership rows use forced RLS and exact canonical outlet lineage.
- Client-provided tenant/store/outlet values are never authorization facts.
- Raw phone, OTP, bearer/session token, device secret, Kratos identifier,
  address, payment data, and provider payloads remain forbidden from evidence.
- No local refresh token, session continuation, or device-pairing authority is
  introduced.
- No network call occurs inside the membership transaction.

## Verification Contract

Slice A must prove:

- native completion succeeds only for a matching native proof flow;
- dispatched sends replace the provisional hash with the sealed-reference hash
  atomically before returning the sealed Zapna flow reference;
- envelope tampering, wrong associated data, expired keys, unknown key IDs, and
  missing production key material fail closed without exposing a provider ID;
- raw Kratos flow IDs never enter the OTP-send idempotency response, and the
  public/mobile network cannot reach Kratos native flow create/update endpoints;
- browser and mismatched client surfaces are denied;
- missing, malformed, revoked, risk-locked, cross-actor, cross-tenant,
  wrong-surface, and wrong-secret device proofs fail before Kratos issuance;
- the verified device-binding ID is identical in the handoff and confirmed
  session context, and any post-issuance mismatch revokes without returning the
  token;
- missing, false, or malformed India DLT allow/template/sender configuration
  fails readiness and performs no provider dispatch;
- the token is stored before safe context is returned;
- UI-facing results never contain the token;
- storage/context failure purges state and attempts revocation;
- consumed-flow retries never replay a token;
- response headers disable caching;
- raw tokens are absent from idempotency rows, audit, logs, telemetry,
  problems, fixtures, and generated examples;
- the concrete Kratos proof/account adapters, V2-026 rate-limit adapter,
  Postgres risk/decision stores, device-risk checker, audit writer, flow sealer,
  India SMS dispatch gate, adapter-context device store, and `OTPService`
  composition are wired with fail-closed readiness; and
- OpenAPI generation, drift, compatibility, security, unit, typecheck, and
  affected Go tests pass.

Slice B must prove:

- missing, inactive, wrong-type, or wrong-capability pilot requester fails
  closed before target mutation; requester flags cannot override the seed actor;
- exact membership permits queue/claim while wrong tenant/store/outlet and
  inactive membership return hidden denial;
- `picker_assignment` behavior is unchanged;
- bind/revoke idempotency, key reuse, expected-version conflict, and audit
  rollback are deterministic;
- rebind increments exactly once, clears revocation state, and exact replay
  does not increment;
- bind-versus-bind and bind-versus-final-revoke concurrency preserve active
  membership/capability invariants;
- concurrent final-membership revocation cannot leave capabilities active or
  revoke capabilities while another active membership remains;
- inactive actors and outlets cannot be bound;
- forced RLS denies missing and cross-tenant reads/writes for application and
  owner roles;
- Up/Down/Up migration behavior is clean; and
- focused authz/authstepup tests, PostgreSQL integration tests, migration
  checks, security gates, vet, formatting, and diff checks pass.

All builds, Docker work, database integration tests, Go tests, Node tests,
generation, lint, typecheck, and broad gates run on the configured low-cost
Zapna cloud worker. Local execution is limited to source inspection, editing,
Git, and cloud orchestration.

## Review and Merge Contract

- Each slice receives an independent implementation review.
- Slice A uses `gpt-5.6 Luna` with `xhigh` reasoning because it handles raw
  session credentials and auth contracts.
- Slice B uses `gpt-5.6 Luna` with `xhigh` reasoning because it adds a migration,
  forced RLS, provisioning, and authorization behavior.
- Every valid P0-P2 finding is corrected, verified, and re-reviewed.
- Each slice is independently commit-ready and mergeable.
- V2-016 Plan 05 waits for both slices to merge.
- V2-003 and V2-071 are unrelated to these missing contracts and may integrate
  independently. This follow-up does not edit their owned files.
- Production readiness remains `BLOCK_NOT_PRODUCTION_READY` until the existing
  V2-026 trusted-staging gates and this follow-up's own release evidence are
  independently approved.

## Alternatives Rejected

### Add the token to `/v1/auth/otp/verify`

Rejected because the route uses V2-004 response-body idempotency. The raw token
would be persisted and replayable from the idempotency ledger.

### Let Expo call Kratos directly for the whole proof flow

Rejected because it bypasses the existing Zapna rate, risk, audit, proof-flow,
and handoff module. Kratos remains the proof/session authority behind the
existing Zapna seam.

### Combine both follow-up implementations

Rejected because the slices have disjoint seams, dependencies, files, tests,
and failure modes. A combined review would reduce locality without increasing
leverage.

### Extend `auth_actor_capability` with outlet scope

Rejected because it couples the action authority to a workforce relationship,
changes existing uniqueness and RLS semantics, and creates broad migration
risk.

### Create V2-016-local membership or session adapters

Rejected because V2-026 owns both contracts. V2-016 remains a consumer and
must not create parallel authorities.

## Acceptance Criteria

- One V2-026 follow-up contract produces two independently mergeable slices.
- Native Expo clients can acquire and store a Kratos session without exposing,
  persisting, logging, or replaying the raw token outside the approved seam.
- Picker queue and claim authorization can require exact active outlet
  membership plus capability and tenant membership.
- Membership provisioning and revocation are executable for the pilot through
  one V2-026 module and its narrow command adapter.
- Existing V2-026, V2-004, V2-024, V2-050, `picker_assignment`, and shared
  native-storage authorities are reused unchanged outside the stated
  extensions.
- No V2-016 implementation resumes until both follow-up slices merge and their
  independent reviews find no material defect.
- No production-readiness claim is made by this contract.
