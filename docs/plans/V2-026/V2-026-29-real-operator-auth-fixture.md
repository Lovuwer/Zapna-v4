# V2-026 Real Operator Authentication Fixture Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans task by task. Use test-driven development and verification-before-completion. All implementation and required review agents use `gpt-5.6-luna` at `max`.

**Goal:** Produce repeatable, privacy-safe evidence that a disposable non-production operator can authenticate through real Kratos, enroll and use TOTP at AAL2, present a server-verified `operator_web` device binding, and pass the existing V2-026 core session-context verifier.

**Architecture:** Extend the established `infra/v2-026-docker-evidence` and `scripts/launch/v2-026-docker-evidence.ts` harness. Kratos remains the identity and authentication source; V2-026 remains the actor, capability, device, step-up, and audit authority. All raw credentials are generated for one run, held only in process memory or the harness's mode-`0600` teardown-owned environment file, never emitted as evidence, and destroyed with the disposable stack.

**Tech Stack:** Ory Kratos 1.3.1, Node.js 22.16.0, TypeScript, Docker Compose, PostgreSQL 16.8, existing Go V2-026 HTTP verifier, zapna-cloud-worker.

---

## Authority and stop boundary

- Owning foundation/spec: V2-026 authentication, device binding, and step-up authority.
- Reuse:
  - `auth_actor_identity`, `auth_actor_capability`, and `auth_device_binding` plus their RLS policies;
  - `ReferenceHasher.KratosIdentityHash` and `DeviceBindingSecretDigest` byte contracts;
  - `KratosHTTPSessionVerifier` metadata projection;
  - `v1:<device-binding-id>:<secret>` proof parser;
  - `/v1/auth/session/context`;
  - the existing V2-026 Docker evidence lifecycle and sanitizer.
- V2-025 approval evidence is explicitly out of scope. No synthetic approval reference may be created. Protected import approval/apply must continue to fail closed when that independent evidence is absent.
- One enrolled factor is sufficient for this slice: TOTP. WebAuthn and passkey remain supported alternatives under the accepted product contract but are not additional fixture requirements.
- This is non-production evidence only. Do not create a production user, persistent credential, browser-local secret, new IAM authority, public endpoint, or bypass.
- Forbidden dependencies: V2-048, alternate auth middleware, client-asserted tenant/actor/device authority, plaintext secret persistence, shared OpenAPI/generated-client edits, product migrations, and production/user data.

## Owned files

- Modify: `infra/v2-026-docker-evidence/kratos/kratos.template.yaml`
- Modify: `infra/v2-026-docker-evidence/kratos/identity.schema.json`
- Modify only as needed: `infra/v2-026-docker-evidence/compose.yaml`
- Modify only as needed: `infra/v2-026-docker-evidence/core.Dockerfile`
- Modify: `infra/v2-026-docker-evidence/postgres/init/01-create-databases.sh`
- Modify: `scripts/launch/v2-026-docker-evidence.ts`
- Modify: `scripts/launch/v2-026-docker-evidence.test.mjs`
- Modify: `docs/plans/V2-026/V2-026-00-plan-index.md`
- Create: `docs/plans/V2-026/V2-026-29-real-operator-auth-fixture.md`

Minimal same-authority test-harness helpers may be added under
`scripts/launch/` if keeping credential generation, TOTP calculation, HTTP
flow handling, and output scrubbing in one file would materially reduce
reviewability. Production packages and migrations remain forbidden.

## Task 1: Specify the fixture and fail red

- [ ] Assert Kratos TOTP is explicitly enabled with a deterministic
  non-production issuer.
- [ ] Assert the identity schema marks exactly one safe account-name trait for
  TOTP enrollment without adding a new Zapna identity authority.
- [ ] Assert the harness creates a disposable Kratos identity through the
  admin API with actor, tenant, and device IDs in `metadata_public`, performs a
  native password login, enrolls TOTP through the native settings flow, and
  refreshes/authenticates to AAL2 through the native login flow.
- [ ] Assert the fixture uses randomized run-local email, password, TOTP
  secret, device-binding secret, UUIDs, and idempotency keys.
- [ ] Assert no raw password, session token, cookie, TOTP seed/code, OTP URI,
  bearer token, device-binding secret/proof, raw Kratos identity/session ID,
  or environment-file content reaches stdout, stderr, JSON evidence, command
  evidence, plans, fixtures, or Git.
- [ ] Assert a fixture failure reports only a stable stage name, safe status,
  and scrubbed problem metadata.
- [ ] Run the exact focused Node test on zapna-cloud-worker and record the
  expected failing assertions before implementation.

## Task 2: Configure disposable Kratos TOTP

- [ ] Enable only the existing Kratos TOTP self-service method in the evidence
  configuration and set a clearly non-production issuer.
- [ ] Extend the evidence identity schema with Kratos's TOTP account-name
  credential annotation while preserving the canonical email/password
  identifier.
- [ ] If host access is required, bind Kratos evidence ports to loopback with
  ephemeral host ports; never expose the admin API publicly.
- [ ] Preserve all current health checks, Toxiproxy drills, ephemeral secrets,
  and teardown behavior.
- [ ] Provision the exact accepted V2-004 runtime/parser NOLOGIN role shapes
  required by the current immutable migration chain before running migrations;
  grant only `zapna_core_runtime` membership to the disposable core login.
- [ ] Bound this authentication-only database at migration
  `202607300026`: it contains the required V2-004/V2-026 auth, RLS, route, and
  capability foundations and avoids pretending that the evidence harness owns
  the later V2-068 migration-authority ceremony. Do not rewrite or bypass any
  applied migration.
- [ ] Scope that migration cutoff and local route-registry reconciliation to
  `--real-operator-only`. The default/full evidence mode remains `goose up`
  with CI fail-closed reconciliation. This disposable auth-only fixture does
  not claim current global route-registry evidence.
- [ ] Wait for Compose health before invoking the real fixture; do not rely on
  Kratos enrollment time to hide a Core startup race.
- [ ] Generate a per-run one-day disposable CA and Core internal-listener
  certificate, mount them read-only, and delete the private material during
  teardown. This only satisfies the existing mandatory mTLS listener startup
  contract; the fixture never exports or records the keys.
- [ ] Package Core's existing committed rate-limit policy configuration in the
  evidence image so current runtime route-control validation uses its owning
  V2-050 contract rather than panicking on a missing file.
- [ ] If TLS setup fails before Compose starts, delete the already-generated
  environment file before propagating the failure.

## Task 3: Create the real session and verified device binding

- [ ] Generate all fixture identifiers and credentials per run.
- [ ] Create one active disposable Kratos identity with exact V2-026 metadata:
  `actor_id`, `tenant_id`, and `device_binding_id`.
- [ ] Log in through `GET /self-service/login/api` followed by
  `POST /self-service/login?flow=<id>` and retain the returned session token
  only in memory.
- [ ] Start `GET /self-service/settings/api` with `X-Session-Token`, extract
  the TOTP enrollment material only in memory, calculate the current RFC 6238
  code, and complete `POST /self-service/settings?flow=<id>`.
- [ ] Obtain a fresh password-only session, then elevate it through
  `GET /self-service/login/api?aal=aal2` and
  `POST /self-service/login?flow=<id>` with TOTP.
- [ ] Derive the Kratos identity and device secret hashes exactly as the
  production Go `ReferenceHasher` does. Seed one active tenant member, the
  minimum session-context capability fixture, and one active, verified
  `operator_web` device binding inside the disposable tenant transaction.
- [ ] Do not persist a raw Kratos identity ID or device secret in Zapna
  PostgreSQL.

## Task 4: Prove the existing V2-026 verifier

- [ ] Call the existing core `/v1/auth/session/context` contract with the real
  Kratos session evidence and `v1` device proof.
- [ ] Require the response to project the exact disposable actor, tenant, and
  device IDs and the expected operator surface from server-owned records.
- [ ] Require Kratos to report `aal2` and an active TOTP authentication method.
- [ ] Prove a wrong device secret, wrong device ID, and cross-tenant identity
  metadata fail closed without identity/device enumeration. Prove Kratos's
  highest-available policy rejects the password-only session until TOTP
  elevation, and prove Core also denies that session; this fixture's positive
  operator-step-up evidence must be the distinct TOTP-backed AAL2 session.
- [ ] Emit only a safe result summary: stage statuses, factor name, AAL, client
  surface, and hashes of sensitive references where a correlation value is
  required.
- [ ] Do not claim V2-025 approval/apply readiness from this evidence.

## Task 5: Lifecycle, verification, and independent review

- [ ] Run all builds, tests, Docker, Postgres, Kratos, and runtime diagnostics
  on zapna-cloud-worker.
- [ ] In `--real-operator-only`, run focused V2-026 unit tests for Kratos
  session resolution, reference hashing, transient evidence, and safe audit
  behavior. Do not select the separate migration-
  authority integration harness: its exact single-application cluster and
  deployment authentication boundary are intentionally not provided by this
  multi-service auth-emulation stack. Preserve the original broader Go gate
  for default/full evidence mode.
- [ ] Prove fixture teardown removes the run-local credentials and destroys or
  recreates only exact disposable test resources.
- [ ] Keep retained dependency/compiler/BuildKit caches.
- [ ] Obtain independent Luna-max forensic review covering session authenticity,
  TOTP enrollment/freshness, tenant isolation, device proof hashing, negative
  paths, secret leakage, cleanup, and plan executability.
- [ ] Reproduce or directly prove every reported P0-P2 before repair; rerun
  focused verification and fresh independent review after any valid repair.
- [ ] Stop the worker and prove `TERMINATED` after the queue checkpoint. If a
  temporary machine-type fallback was used, restore the normal configured
  machine type before final reporting.

## Exact focused verification

Run through `scripts/worker.ps1 run -RemoteCommand` from the uploaded exact
candidate source:

```powershell
node --experimental-strip-types --test scripts/launch/v2-026-docker-evidence.test.mjs
corepack pnpm launch:v2-026:docker-evidence -- --real-operator-only --skip-load --run-id v2-026-real-auth-fixture
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run locally:

```powershell
git diff --check
```

Required evidence:

- exact source SHA and uploaded-source hash;
- exact commands, exits, selected/pass/fail/skip counts, and durations;
- safe evidence artifact path and SHA-256;
- `real_operator_session=passed`;
- `kratos_assurance_level=aal2`;
- `enrolled_factor=totp`;
- `device_binding_surface=operator_web`;
- negative-path summaries without raw credentials;
- teardown proof and final worker `TERMINATED` status.

## Acceptance criteria

- [ ] A real Kratos 1.3.1 session, not a stub or synthetic bearer, is accepted.
- [ ] TOTP is enrolled and used through Kratos self-service APIs and the
  accepted session is AAL2.
- [ ] The matching device binding is active, verified, `operator_web`, and
  validated by the existing production proof contract.
- [ ] Actor, tenant, identity, and device relationships originate from
  server-owned Kratos metadata and V2-026 PostgreSQL records.
- [ ] Negative device and tenant cases fail closed, and the AAL1 control is
  never confused with the TOTP-backed AAL2 session.
- [ ] No forbidden secret or sensitive raw reference is logged, persisted in
  evidence, committed, or exposed to a browser.
- [ ] Existing V2-025 approval-evidence enforcement remains unchanged and
  absent evidence is not treated as success.
- [ ] Independent review finds no valid P0-P2 within this bounded fixture scope.

## Foundation usage evidence

- Identity/session provider: Kratos through the accepted V2-026 adapter.
- Tenant/RLS authority: V2-026 tables under the existing V2-004 tenant
  transaction mechanism.
- Device proof and step-up authority: V2-026.
- Idempotency authority: V2-004; no alternate ledger is introduced.
- Approval/apply authority: V2-025; deliberately not synthesized here.
- API/OpenAPI/generated-client authority: V2-050; no contract change.
- Release authority: V2-001.
- Forbidden/deferred foundation: V2-048.
