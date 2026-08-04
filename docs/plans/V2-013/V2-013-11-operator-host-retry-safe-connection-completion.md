# V2-013 Retry-Safe Operator Host Connection Completion Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans`,
> `systematic-debugging`, test-driven development, `zapna-cloud-worker`, and
> `verification-before-completion` task by task. Steps use checkbox
> (`- [ ]`) syntax for tracking.

**Goal:** Finish the existing Plan 09 host composition so a failed disposable
startup can be retried safely and the already implemented operator import
modules can be exercised through one retained dashboard.

**Architecture:** Keep the current V2-013 launcher as the only composition
owner. Reuse the V2-026 retained Kratos/TOTP/device fixture, V2-029 synthetic
provider stack, integrated Core runtime, generated V2-050 client, and all
V2-024/V2-025/V2-033/V2-035/V2-039/V2-068 modules unchanged. Repair only the
test-host lifecycle: converge the fixed synthetic fixture keys on retry,
persist one allowlisted non-secret failure stage, and make the checked-in
package command resolve the ignored local config without requiring a hidden
shell variable.

**Tech Stack:** Node.js ESM, TypeScript executed with Node strip-types,
PostgreSQL through the existing V2-026 fixture, Docker on
`zapna-v2-029-test`, Next.js operator dashboard, and existing generated
V2-050 TypeScript client.

---

## Observed evidence and root cause boundary

- Branch/worktree: `codex/operator-host-auth-bridge` at
  `C:\tmp\zapna-operator-host-auth-bridge`.
- Baseline:
  `988234a1945b90f59d599ea1dff786061f09c36e`, which contains the
  review-clean V2-029 Plan 17 cursor-secret runtime prerequisite.
- The retained V2-029 provider is healthy, migration `202608030050` is
  applied once, and the four catalog route records exist.
- The retained V2-026 auth stack and Core are healthy.
- A real host start launched the integrated Core and seeded exactly two
  active `tenant_member` actors, two verified `operator_web` devices, the
  creator/approver capability sets, one store/outlet, and the exact upload and
  mapping guards into the single V2-029 product database.
- The start then failed after the seed boundary and restored the original
  provider Core. The current state records only `status=failed`, so the exact
  later boundary is not retained.
- A second start cannot safely diagnose the later boundary because
  `seedActor()` and the store/outlet inserts use fixed fixture identifiers but
  are plain inserts. This is the first failing invariant to repair.

This plan does not add, replace, or edit product persistence, routes, OpenAPI,
generated clients, migrations, Core composition, catalog/stock writers, or
idempotency authorities.

## Foundation usage evidence

- Owning product/spec slice: V2-013 bounded `/operator/imports` test host.
- Foundation owner for runtime/RLS/idempotency: V2-004, reused unchanged.
- Foundation owner for auth/capability/audit: V2-026, existing fixture extended
  only for its disposable retained-host mode.
- Foundation owner for routes/OpenAPI/generated clients: V2-050, reused
  unchanged.
- Product owners reused unchanged: V2-029 upload/scan, V2-033 parse/stage,
  V2-035 mapping/provider, V2-025 approval/apply, V2-024 catalog publication,
  V2-068 stock rebase, and V2-039 commercial reads.
- Forbidden/deferred specs considered: V2-048 and V2-024 Plan 12B.
- New foundation introduced: No.

## Owned files

- Modify: `scripts/launch/v2-026-docker-evidence.ts`
- Modify: `scripts/launch/v2-026-docker-evidence.test.mjs`
- Modify: `scripts/launch/v2-013-operator-host-stack.mjs`
- Modify: `scripts/launch/v2-013-operator-host-stack.test.mjs`
- Create: `scripts/launch/v2-013-operator-host-supervisor.mjs`
- Create: `scripts/launch/v2-013-operator-host-supervisor.test.mjs`
- Modify:
  `apps/operator-dashboard/src/imports/import-control-room-route.tsx`
- Create:
  `apps/operator-dashboard/src/imports/import-control-room-route.test.tsx`
- Modify: `package.json`
- Modify: `docs/plans/V2-013/V2-013-00-import-control-room-index.md`
- Create:
  `docs/plans/V2-013/V2-013-11-operator-host-retry-safe-connection-completion.md`
- Create:
  `docs/plans/V2-013/V2-013-11-operator-host-retry-safe-connection-completion.execution-capsule.json`
- Create:
  `docs/plans/V2-013/V2-013-12-operator-host-retry-safe-connection-review.md`

Forbidden: migrations, SQLC, application tables/stores, route registry,
OpenAPI, generated clients, central Core code, broad grants, public binding,
production/user data, V2-048, and V2-024 Plan 12B.

## Task 1: Prove the retry and diagnostic gaps

- [ ] Add one fixture-source test that extracts the retained-host SQL and
  asserts the fixed actor, device, capability, store, and outlet writes have
  explicit retry semantics. It must fail against the current plain inserts:

```js
test("retained hosted fixture converges exact fixed keys on retry", () => {
  assert.match(source, /auth_actor_identity[\s\S]*ON CONFLICT \(actor_id\) DO UPDATE/);
  assert.match(source, /auth_actor_capability[\s\S]*ON CONFLICT DO NOTHING/);
  assert.match(source, /auth_device_binding[\s\S]*ON CONFLICT \(id\) DO UPDATE/);
  assert.match(source, /store[\s\S]*ON CONFLICT \(tenant_id, store_id\) DO UPDATE/);
  assert.match(source, /outlet[\s\S]*ON CONFLICT \(tenant_id, store_id, outlet_id\) DO UPDATE/);
});
```

- [ ] Add a stack lifecycle test whose first start reaches `presentation`,
  fails there, restores the exact provider, records only
  `failureStage:"presentation"`, and whose second start succeeds with the same
  configured actor/device/scope IDs:

```js
assert.equal(firstState.status, "failed");
assert.equal(firstState.failureStage, "presentation");
assert.equal("error" in firstState, false);
assert.deepEqual(events.slice(-3), ["remove-integrated", "restore-provider", "scrub-private"]);
const recovered = await stack.start();
assert.equal(recovered.status, "running");
assert.equal(recovered.failureStage, undefined);
assert.equal(seedCalls, 2);
```

- [ ] Add a partial-integrated-launch test whose launch dependency first
  creates the marker-owned integrated resource and then throws. Cleanup must
  still remove that exact resource before provider restoration even though
  the launch promise never resolves.
- [ ] Add a target-replacement test. Preflight observes immutable provider
  container ID `sha256:original`; the Docker name is then rebound to
  `sha256:replacement`. Quiesce/restore must target the captured original ID
  or fail closed, never stop/start the replacement. Integrated cleanup must
  inspect labels, capture the current ID, and remove that ID rather than its
  reusable name.
- [ ] Add the same hostile replacement test for the provider Postgres target.
  The retained seed must inspect/validate the expected Postgres labels and
  immutable ID, then use that ID for every `docker inspect` and `docker exec`.
  Rebinding `${providerComposeProject}-postgres-1` cannot redirect fixture
  writes. Also prove provider/auth Core environment reads use their captured
  IDs and the Kratos fixture ID is revalidated immediately before identity
  mutation.
- [ ] Add a state-schema test that rejects any persisted `startupStage` outside
  `preflight`, `prepare`, `quiesce`, `integrated-core`, `seed`, or
  `presentation`, and any `failureStage` outside that set plus `recovery`.
  Reject unknown state keys, including `error`, `stack`, `environment`,
  `command`, `response`, and secret-bearing fields; do not merely ignore them.
- [ ] Add a first-start collision test and a retry-authorization test. A fresh
  state uses plain inserts and fails on a pre-owned actor/device/scope key. Only
  a parsed `failed` state or an exactly recovered stale `starting` state with
  the same run ID, target bindings, and non-secret fixture fingerprint may set
  `ZAPNA_V2026_OPERATOR_RETRY=1` and use the convergence clauses.
- [ ] Add a new-stack-instance crash test. Persist `status=starting` at the
  seed/presentation boundary with exact integrated ownership and one
  run-scoped supervisor marker, then construct a new stack instance. Its
  `start()` must first stop only the matching supervisor process group, remove
  exact marker-owned integrated resources, restore the captured original
  provider ID/state, scrub private proofs, and only then retry with convergence
  authorized. No second Core or orphan proxy/dashboard process may remain.
- [ ] Add a concurrent-start test. One live launcher owns the atomic start
  lease; a second process with the same config must return an
  `operator host start already active` error without cleanup, recovery, seed,
  or Docker mutation. A dead lease owner may be atomically quarantined and
  replaced; PID reuse with a different start time or command digest does not
  count as the same owner.
- [ ] Add supervisor crash-window tests. The supervisor writes its
  mode-0600 run/role/process-group marker before spawning the real command.
  Killing the launcher before or after the child spawn still leaves an exact
  supervisor marker that recovery can validate. A missing, malformed,
  mismatched-run/role, or PID-reused marker is never signalled. Spawn a child
  that itself spawns a descendant and prove normal stop and stale recovery
  terminate the exact supervisor process group, not only the parent PID.
- [ ] Add a CLI/source test proving `corepack pnpm
  v2-013:operator-host:start` resolves
  `.codex-local/operator-host-config.json` from the source root when neither a
  positional config nor `ZAPNA_OPERATOR_HOST_STACK_CONFIG` is supplied.
- [ ] Sync only the changed test files to the immutable remote snapshot and
  run:

```text
node --experimental-strip-types --test \
  scripts/launch/v2-013-operator-host-stack.test.mjs \
  scripts/launch/v2-013-operator-host-supervisor.test.mjs \
  scripts/launch/v2-026-docker-evidence.test.mjs
```

Expected RED: nonzero with the named retry/failure-stage/default-config
assertions selected. Dependency, syntax, worker, or zero-test failures do not
count.

## Task 2: Make the disposable V2-026 fixture converge

- [ ] Change only retained-host fixture SQL. Keep ordinary V2-026 evidence
  behavior unchanged.
- [ ] Derive and persist a non-secret SHA-256 fixture fingerprint from the
  configured tenant/store/outlet plus creator/approver actor and device IDs.
  On a fresh start use the existing plain inserts. Enable the upserts below
  only when the loaded mode-0600 state is `failed`, or when a stale `starting`
  state has first completed exact recovery, and its run ID, captured target
  IDs/fingerprints, and fixture fingerprint all match the current plan:

```js
const retryAuthorized =
  loadedState.status === "failed" &&
  loadedState.fixtureFingerprint === fixtureFingerprint(plan) &&
  sameBindings(loadedState.bindings, observedBindings);
```

Pass only `ZAPNA_V2026_OPERATOR_RETRY=1` to the retained seed when this
condition is true. An unrecovered starting state, absent/stopped/malformed/
mismatched/unknown state, or failed recovery performs no upsert.
- [ ] Upsert `auth_actor_identity` by `actor_id`, refreshing only the new
  Kratos identity hash, accepted `tenant_member` type, active status, and
  `updated_at`:

```sql
ON CONFLICT (actor_id) DO UPDATE
SET kratos_identity_id_hash = EXCLUDED.kratos_identity_id_hash,
    actor_type = EXCLUDED.actor_type,
    status = EXCLUDED.status,
    updated_at = statement_timestamp()
WHERE auth_actor_identity.actor_type = 'tenant_member'
```

- [ ] Insert the same allowlisted tenant-membership capabilities with
  `ON CONFLICT DO NOTHING`. Extend the exact verifier with
  `capability_authority_violations=0`; an active grant is conforming only when
  `source='tenant_membership'`, `case_id IS NULL`, and `expires_at IS NULL OR
  expires_at > statement_timestamp()`. The exact capability-name arrays,
  wildcard count, and tenant checks remain mandatory. Add a focused mocked
  seed-summary test proving one source/case/expiry violation fails before
  presentation starts.

```sql
'capability_authority_violations', (
  SELECT count(*)
  FROM auth_actor_capability
  WHERE actor_id IN (:creator_actor_id, :approver_actor_id)
    AND tenant_id = :tenant_id
    AND status = 'active'
    AND (
      source <> 'tenant_membership'
      OR case_id IS NOT NULL
      OR (expires_at IS NOT NULL AND expires_at <= statement_timestamp())
    )
)
```
- [ ] Upsert `auth_actor_identity` only when the existing fixed actor ID is
  already a `tenant_member`. A conflicting customer/platform/service actor ID
  must not be rewritten and must fail the unchanged post-seed authority
  assertion.
- [ ] Upsert `auth_device_binding` by `id`, refreshing only its same actor,
  `operator_web` surface, new binding hash, verified status, fixture versions,
  active status, and `last_seen_at`. The conflict update must include
  `WHERE auth_device_binding.actor_id = EXCLUDED.actor_id`; a fixed device ID
  owned by a different actor is never rebound and causes the post-seed
  assertion to fail:

```sql
ON CONFLICT (id) DO UPDATE
SET actor_id = EXCLUDED.actor_id,
    client_surface = EXCLUDED.client_surface,
    binding_secret_hash = EXCLUDED.binding_secret_hash,
    attestation_status = EXCLUDED.attestation_status,
    app_version = EXCLUDED.app_version,
    runtime_version = EXCLUDED.runtime_version,
    status = EXCLUDED.status,
    last_seen_at = EXCLUDED.last_seen_at
WHERE auth_device_binding.actor_id = EXCLUDED.actor_id
```

- [ ] Upsert the exact fixed store and outlet keys with fixture name/status
  only:

```sql
ON CONFLICT (tenant_id, store_id) DO UPDATE
SET name = EXCLUDED.name,
    status = EXCLUDED.status,
    updated_at = statement_timestamp()
```

```sql
ON CONFLICT (tenant_id, store_id, outlet_id) DO UPDATE
SET name = EXCLUDED.name,
    status = EXCLUDED.status,
    updated_at = statement_timestamp()
```

- [ ] Do not delete rows, change ACL/RLS, create a migration, introduce a new
  role, or broaden capabilities. The existing exact synthetic marker,
  database target, app-role connection, authority assertions, creator/approver
  separation, and mode-0600 handoffs remain required.
- [ ] Run the same focused three-file Node test again on the worker. Expected GREEN:
  exit `0`, nonzero selected tests, zero failures/skips.

## Task 3: Retain one safe failure boundary and repair the launcher entry point

- [ ] Move preflight inspection/readiness inside the startup error boundary.
  Before each existing boundary, assign the allowlisted local stage and
  persist it as `startupStage` while status is `starting` and as
  `failureStage` only in failed state:

```js
let failureStage = "preflight";
// inspect/authReady; no mutation cleanup is armed
failureStage = "prepare";
// prepare
failureStage = "quiesce";
// quiesce
failureStage = "integrated-core";
integratedAttempted = true;
// launch/wait
failureStage = "seed";
// seed/assert
failureStage = "presentation";
// presentation
```

- [ ] Serialize cross-process start with a host-private atomic lease. Create a
  unique mode-0700 candidate directory, write a mode-0600 owner record
  containing `{pid,startTime,commandDigest,runId}`, then atomically rename it
  to the fixed lease directory. If the fixed directory exists and its exact
  owner identity is live, fail without mutation. If its owner is dead,
  atomically rename the whole stale directory to a unique quarantine path,
  acquire the fixed lease, validate the quarantined record, then remove only
  that exact private quarantine. Release a lease only when its owner record
  still matches the current launcher.
- [ ] Treat a loaded `status=starting` as a stale/crashed start, never as a
  normal retry. Before new preparation:
  1. revalidate persisted run, fixture fingerprint, and immutable resource
     bindings;
  2. stop only presentation process identities whose PID/start-time/command
     digest still match;
  3. remove only marker-owned integrated Core/storage resources;
  4. restore the captured original provider container ID to its recorded prior
     running state;
  5. scrub private proof/environment files; and
  6. persist exactly `status:"failed"`, `failureStage:"recovery"`,
     `recoveredFromStartup:true`, with `startupStage` omitted. That state is
     eligible for exact fixture convergence.
  Any mismatch or incomplete cleanup fails closed and does not seed or launch.
- [ ] Launch dashboard/creator/approver through
  `v2-013-operator-host-supervisor.mjs`. The stack precomputes one private
  marker path per role and starts the supervisor as a detached process-group
  leader. Before it spawns the real command, the supervisor writes
  `{schemaVersion,runId,role,pid,startTime,commandDigest}` mode `0600`, then
  supervises the non-detached child. On SIGTERM it terminates its child,
  waits, and removes only its own matching marker. The parent waits for the
  validated marker before continuing, eliminating the post-spawn/pre-journal
  window. Normal stop and recovery signal the process group only after PID, start time,
  command digest, run ID, role, marker path, and private mode all match.
- [ ] On failure persist `{status:"failed", failureStage}` and no exception
  message, stack, command, environment, response body, path contents, session,
  proof, TOTP, provider key, password, signed field, or workbook data. On a
  running/stopped state omit `failureStage` and `startupStage`. Persist the
  non-secret fixture fingerprint in starting state and reject a mismatch
  before recovery/retry authorization. `recoveredFromStartup` is an
  allowlisted boolean present only on the exact recovered failed state.
- [ ] Arm marker-owned integrated cleanup immediately before invoking
  `launchIntegratedCore`, not after it resolves. If creation/start throws
  halfway, inspect and remove only exact marker-owned integrated Core/storage
  resources before restoring the original provider. A preflight failure
  performs no mutation cleanup.
- [ ] Extend Docker inspection to return the immutable container `.Id`, require
  the canonical 64-hex container ID shape, include it in the persisted
  authority fingerprint, and capture all four resources used across the host
  boundary: provider Core, provider Postgres, auth Core, and auth Kratos. Pass
  the captured provider Core ID to all provider lifecycle mutations:

```js
const observed = await inspect(plan.providerTarget);
const providerResourceID = requireContainerID(observed.resourceID);
await quiesceProvider(plan, providerResourceID);
// ...
await restoreProvider(plan, { ...originalCore, resourceID: providerResourceID });
```

Use the same inspect-validate-ID-mutate pattern for marker-owned integrated
cleanup:

```js
const observed = await inspectDockerResourceOptional(target.resourceName);
assertOwnedIntegratedLabels(observed.labels, target);
await runCommand(["docker", "rm", "-f", requireContainerID(observed.resourceID)]);
```

Do not mutate a Docker target by reusable name after classification. A missing
captured ID or ID/name replacement is a safe startup/cleanup failure.
- [ ] Change
  `ZAPNA_V2026_OPERATOR_PRODUCT_POSTGRES_CONTAINER_ID` to carry the actual
  validated 64-hex Postgres container ID, matching its existing name. In
  `seedHostedOperator`, require that shape, inspect that ID, require
  `com.docker.compose.project=<provider project>` and
  `com.docker.compose.service=postgres`, and use only that ID in every retained
  `docker exec`/`psql` call. The database URL continues to supply only the
  existing app-role credentials/database name; it never selects a Docker
  target.
- [ ] Read provider and auth Core environments by their captured container
  IDs. Pass the captured Kratos ID separately from its marker-bound resource
  name and revalidate name-to-ID plus the existing compose/service/healthy
  labels immediately before the retained fixture creates identities. Any
  replacement aborts before fixture mutation.
- [ ] Preserve the current cleanup order and exact-target checks. A failed
  retry restores the original provider Core and removes only marker-owned
  integrated/presentation resources.
- [ ] Make CLI precedence exact:

```js
const configPath =
  argv[3] ??
  process.env.ZAPNA_OPERATOR_HOST_STACK_CONFIG ??
  resolve(process.cwd(), ".codex-local", "operator-host-config.json");
```

The config must still be absolute after resolution and pass all existing
marker/path/origin validation. `.codex-local/**` remains ignored and is never
committed.
- [ ] Run the same focused Node tests. Expected GREEN: exit `0`, nonzero
  selected tests, zero failures/skips.

## Task 4: Reproduce the failed start, then complete the live connection

- [ ] Run the exact readiness command before changing runtime state and require
  `READY`:

```text
corepack pnpm repo:spec-ready V2-013 --capsule docs/plans/V2-013/V2-013-11-operator-host-retry-safe-connection-completion.execution-capsule.json
```
- [ ] Hash-match the local owned files into the retained remote snapshot.
- [ ] Run the documented package command without a positional config or config
  environment variable:

```text
corepack pnpm v2-013:operator-host:start
```

- [ ] If startup fails, read only the allowlisted `failureStage` and the
  corresponding redacted process log. Form one hypothesis, add one focused
  failing test, and repair only that boundary. Do not stack speculative fixes.
- [ ] Repeat start. The fixed fixture IDs must converge; exact counts,
  capability sets, guards, actor/device separation, and one active integrated
  Core must pass. No cleanup or database recreation is required for the
  already classified disposable rows.
- [ ] Require retained `status=running`, healthy creator and approver loopback
  origins, healthy Core, stopped original provider Core, and the same product
  database. Keep all services and the worker running for the user.

### Strict-Mode connection repair

- [x] Reproduce the retained dashboard's inert file selection under React
  Strict Mode. The regression test must render the connected control room in
  `<StrictMode>`, select a file, and require one call to the existing
  `ImportControlRoomController` upload path.
- [x] Repair only the controller lifecycle lease. A development effect replay
  must cancel the pending disposal of the same controller. A real dependency
  replacement must dispose the old controller, and a real unmount must still
  dispose and abort after the replay window. Do not add upload, auth, route,
  storage, or import authority.
- [x] Return the controller dispatch promise to the existing view so the
  selected-file intent remains connected to the server-owned operation.

Focused repair evidence:

- The valid red Strict-Mode regression reached zero `createUpload` calls before
  the lifecycle repair.
- Cloud-worker job `job-20260804T023330450Z-86808bf5` passed both route
  lifecycle regressions (`2/2`): Strict-Mode replay and callback-only
  controller replacement.
- Cloud-worker job `job-20260804T023416391Z-9a8ce21a` passed the affected
  dashboard gate (`25/25`), and
  `job-20260804T023428974Z-f196e905` passed typecheck.
- Independent Luna-max review reproduced and repaired one P1 shared-signal
  replacement defect, then returned `APPROVE_CAPSULE` with no remaining
  P0-P2 findings. Its nonblocking P3 records the absence of a direct unmount
  assertion; the generation-guarded cleanup still disposes and aborts after
  the replay window.

## Task 5: Focused capsule verification

- [ ] From the hash-matched remote snapshot run once:

```text
node --experimental-strip-types --test \
  scripts/launch/v2-013-operator-host-stack.test.mjs \
  scripts/launch/v2-013-operator-host-supervisor.test.mjs \
  scripts/launch/v2-013-operator-host-proxy.test.mjs \
  scripts/launch/v2-026-docker-evidence.test.mjs
corepack pnpm --filter @zapna/operator-dashboard exec vitest run \
  src/api-client.test.ts \
  src/auth/operator-access.test.ts \
  src/auth/operator-session-bootstrap.test.ts \
  src/imports/import-control-room-route.test.tsx
corepack pnpm --filter @zapna/operator-dashboard typecheck
```

- [ ] Run the unchanged affected Core selectors once:

```text
cd services/core
go test -count=1 ./cmd/core -run '^TestOperatorImportRuntime'
go test -count=1 ./internal/authstepup \
  -run '^Test(CurrentSessionProofEvidenceVerifier|StepUpChallenge.*Verify|KratosHTTPResolver)'
go test -count=1 ./internal/catalogimport \
  -run '^Test(Approve|ApprovedImport|CatalogImportActionCoordinates)'
```

- [ ] Run local `git diff --check`. Record exact exits,
  selected/pass/fail/skip counts, durations, source manifest, and transcript
  paths.
- [ ] Stop this implementation capsule after its focused gates and retained
  `running` status. Plan 12 assigns independent review, root-owned batch gates,
  and the Computer Use walkthrough; do not duplicate them here.

## Commit checkpoints

1. `docs(v2-013): plan retry-safe host connection completion`
2. `feat(v2-013): complete retry-safe operator host connection`

Do not push, merge, rebase, squash, publish publicly, or terminate the retained
host/worker.
