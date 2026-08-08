# V2-013 Retained Import Host Recovery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans`,
> `systematic-debugging`, `zapna-cloud-worker`, and
> `verification-before-completion` task by task. Steps use checkbox (`- [ ]`)
> syntax for tracking.

**Goal:** Recover the existing `/operator/imports` retained test host after a
worker restart and expired disposable V2-026 TLS, then leave it healthy for the
final real workbook walkthrough.

**Architecture:** Extend the existing V2-013 host launcher with a fail-closed,
pre-mutation X.509 preflight and explicit stored-state reconciliation. Keep
certificate creation, Kratos sessions, TOTP, device bindings, and exact
test-only product-authority hydration in the existing V2-026 disposable
fixture; V2-013 only validates and composes those resources.

**Tech Stack:** Node.js ESM, Node `X509Certificate`, Docker, PostgreSQL,
Next.js, the existing V2-026 fixture, and the `zapna-cloud-worker`.

---

## Authority and observed failure

- Owner: V2-013 bounded `/operator/imports` retained-host composition.
- Extended module:
  `scripts/launch/v2-013-operator-host-stack.mjs`.
- V2-026 remains the sole TLS/session/device/step-up authority.
- The retained state says `running`, but its dashboard, creator, and approver
  supervisor PIDs are dead.
- The integrated Core repeatedly exits with
  `core: private listener TLS configuration unavailable`.
- The mounted disposable server certificate expired on 2026-08-05.
- Creator, approver, and dashboard loopback ports refuse connections.
- The existing private host configuration points to an old immutable remote
  source snapshot.
- A real generated-client parse request reaches authorization and idempotency
  but returns stable problem `import_parser.feature_disabled`. The retained
  fixture hydrates upload and mapping guards but omits the existing V2-033
  parser guard rows, whose accepted fail-closed defaults are false.

No product API, OpenAPI, generated client, route registry, migration,
persistence, import-state machine, catalog, stock, approval, or apply authority
is owned by this plan.

## Owned files

- Modify: `scripts/launch/v2-013-operator-host-stack.mjs`
- Modify: `scripts/launch/v2-013-operator-host-stack.test.mjs`
- Modify: `scripts/launch/v2-026-docker-evidence.ts`
- Modify: `scripts/launch/v2-026-docker-evidence.test.mjs`
- Modify: `docs/plans/V2-013/V2-013-00-import-control-room-index.md`
- Create: `docs/plans/V2-013/V2-013-22-retained-import-host-recovery.md`
- Create:
  `docs/plans/V2-013/V2-013-22-retained-import-host-recovery.execution-capsule.json`
- Create: `docs/plans/V2-013/V2-013-23-retained-import-host-final-evidence.md`

Forbidden: product code, V2-026 certificate issuance logic, migrations,
OpenAPI/generated clients, production/user data, cache pruning, V2-024 Plan
12B, and the other ten V2-013 dashboard routes. The one allowed V2-026 fixture
edit is the existing hosted-operator product seed/attestation seam; it may
hydrate only the four already-owned V2-033 parser guard rows for the exact
synthetic tenant/store/outlet and must not create another guard authority.

## Task 1: Prove expired-TLS and stale-running defects

- [ ] Add a focused launcher test that supplies a valid disposable CA/server
  pair and proves preflight accepts it before the first mutating dependency.
- [ ] Add focused tests for an expired CA, expired server certificate,
  not-yet-valid certificate, wrong server SAN, CA/server trust mismatch, and a
  certificate whose remaining validity is shorter than the configured startup
  horizon.
- [ ] Each invalid case must return the same redacted classification
  `operator host TLS preflight failed` and prove no quiesce, seed, integrated
  Core creation, supervisor launch, or persisted secret occurs.
- [ ] Add a test whose stored state is `running` but whose integrated Core
  health and one supervisor identity are absent. `status()` and the next
  `start()` must classify it as stale, perform only the existing exact-marker
  recovery, and never report the stored state as live.
- [ ] Run on the cloud worker:

```text
node --experimental-strip-types --test \
  scripts/launch/v2-013-operator-host-stack.test.mjs
```

Expected RED: the new named tests fail for missing X.509 validation or stale
running-state reconciliation. A dependency, syntax, worker, or zero-test
failure is not an accepted red test.

## Task 2: Add pre-mutation X.509 validation

- [ ] Parse the configured disposable CA and server PEMs with Node
  `X509Certificate`; never shell out with certificate bytes or print paths,
  subjects, fingerprints, or parse errors.
- [ ] Validate both `validFrom` and `validTo` against an injected clock and
  require the remaining validity to exceed the injected startup horizon.
- [ ] Require the existing private-listener DNS SAN and reject wildcard,
  additional, missing, IP-only, or reordered authority that does not exactly
  include the configured Core hostname.
- [ ] Verify the server certificate against the configured CA with
  `serverCertificate.verify(caCertificate.publicKey)` and require the expected
  CA/server relationship. Do not accept system trust as a substitute.
- [ ] Run this check after all read-only target/marker classification but
  before provider quiesce, fixture seed, Docker creation/removal, or
  presentation launch.
- [ ] Convert every validation failure to the stable redacted preflight error;
  retain only an allowlisted failure stage in mode-0600 host state.

## Task 3: Reconcile retained state with live resources

- [ ] Extend the existing health/status path so `status:"running"` is true
  only when the integrated Core, dashboard, creator proxy, and approver proxy
  are all live and still match their immutable resource/supervisor markers.
- [ ] Treat dead or mismatched presentation identities as stale retained
  state. Use the existing exact PID/start-time/command-digest checks and exact
  marker-owned Docker checks before signalling or removing anything.
- [ ] `status()` may perform only the existing exact-marker cleanup and
  original-provider restoration when it discovers stale `running` state. That
  recovery does not require a currently valid integrated-Core server
  certificate because it launches, seeds, and quiesces nothing. The X.509 gate
  is mandatory before a subsequent `start()` performs prepare/quiesce/create/
  seed/presentation mutations.
- [ ] Reuse the existing recovery sequence: stop matching presentation process
  groups, remove exact marker-owned integrated resources, restore the captured
  provider Core to its prior state, and scrub private proofs.
- [ ] A malformed marker, replacement resource, unknown process, or incomplete
  recovery fails closed without seeding or launching a replacement stack.
- [ ] Re-run the focused launcher test on the worker. Expected GREEN: nonzero
  selected tests and zero failures/skips.

## Task 3A: Hydrate the accepted parser guard authority

- [ ] Add a focused failing V2-026 fixture test proving the hosted operator
  seed currently omits `import.parser.enabled`,
  `import.parser.xlsx.enabled`, `import.parser.safe_raw_values.enabled`, and
  `import.parser.emergency_stop`.
- [ ] Extend only `seedOperatorScope()` in the existing hosted-operator
  fixture to upsert those exact four rows for the already-classified synthetic
  tenant/store/outlet. Use the existing creator actor reference and existing
  `import_parser_guard_policy` authority.
- [ ] Set the retained walkthrough values to enabled parser, enabled XLSX,
  enabled safe raw values, and disabled emergency stop. Do not change compiled
  defaults or production rollout configuration.
- [ ] Extend the existing hosted-authority verification to require exactly
  four parser guards and exact boolean agreement. Return only guard names,
  counts, and booleans; never return row data or credentials.
- [ ] Extend the V2-013 launcher seed summary assertion so a missing, extra, or
  mismatched parser guard fails before the presentation is recorded running.
- [ ] Run the focused fixture and launcher tests through the cloud worker:

```text
node --experimental-strip-types --test \
  scripts/launch/v2-026-docker-evidence.test.mjs \
  scripts/launch/v2-013-operator-host-stack.test.mjs
```

Expected GREEN: nonzero selected tests, zero failures, and zero skips.

## Task 4: Refresh exact disposable runtime resources

- [ ] Confirm the worker is running and classify the existing
  `v2-026-operator-host` and `v2-013-operator-host` resources from their
  synthetic markers without reading secrets.
- [ ] Before refresh, load the exact tenant/store/outlet, creator/approver
  actor IDs, device IDs, session handoff paths, and proof-state paths from the
  existing ignored host configuration. Write them to one run-private,
  mode-0600 environment file without stdout. Include the existing V2-026
  retained-fixture variable names:
  `ZAPNA_V2026_OPERATOR_TENANT_ID`, `ZAPNA_V2026_OPERATOR_STORE_ID`,
  `ZAPNA_V2026_OPERATOR_OUTLET_ID`, `ZAPNA_V2026_CREATOR_ACTOR_ID`,
  `ZAPNA_V2026_APPROVER_ACTOR_ID`, `ZAPNA_V2026_CREATOR_DEVICE_ID`,
  `ZAPNA_V2026_APPROVER_DEVICE_ID`, the creator/approver handoff paths, and the
  creator/approver proof-state paths. Also include
  `ZAPNA_V2026_EVIDENCE_ENV_FILE` at the deterministic refreshed source
  artifact path and `ZAPNA_V2026_AUTH_MARKER_PATH` at the already classified
  disposable marker path. Reject absent, non-absolute, non-private, or
  mismatched values before unlinking the old marker or running the owner entry
  point; the owner process's child environment is not assumed to propagate
  back to the calling shell.
- [ ] Classify the existing V2-026 marker and current Kratos resource, then
  unlink only that exact disposable marker before refresh. The marker writer
  is refuse-to-overwrite, so retaining a digest bound to the expired evidence
  env is invalid.
- [ ] Recreate only expired V2-026 disposable TLS/session/device material by
  securely sourcing the private environment and running the accepted Plan 29
  authentication-only owner entry point from the exact remote source
  snapshot. This refreshes the disposable TLS/auth stack and proves a real
  Kratos AAL2/TOTP/device flow without crossing into later product migrations:

```text
set -a
. /var/tmp/zapna-v2-013-operator-host/v2-013-operator-host/v2-026-refresh.env
set +a
node --experimental-strip-types \
  scripts/launch/v2-026-docker-evidence.ts \
  --run-id v2-026-operator-host --skip-down --real-operator-only
```

- [ ] Require the owner run to prove the refreshed disposable Kratos/Core
  stack with a real AAL2/TOTP/device flow and to leave it healthy. Do not use
  pre-start `--host-operator`: its inline verifier targets the V2-026 auth
  Core before the integrated product Core exists. The existing V2-013
  `--seed-hosted-operator-only` step runs after the integrated Core launches
  and remains the sole point that creates the exact retained
  creator/approver sessions, product-DB device bindings, and four private
  handoff/proof files.
- [ ] Immediately regenerate the digest-bound V2-026 marker through its owner
  CLI using the refreshed evidence env, current classified Kratos resource,
  and exact marker path:

```text
node --experimental-strip-types \
  scripts/launch/v2-026-docker-evidence.ts \
  --write-disposable-auth-marker \
  --compose-project v2-026-operator-host \
  --service kratos \
  --resource-name v2-026-operator-host-kratos-1 \
  --evidence-env "$ZAPNA_V2026_EVIDENCE_ENV_FILE" \
  --marker-path "$ZAPNA_V2026_AUTH_MARKER_PATH"
```

- [ ] Validate the new marker against the exact refreshed environment digest
  and live Kratos labels/health before V2-013 reads it.
- [ ] Preserve the marker-classified V2-029 PostgreSQL, object storage,
  ClamAV, and mapping state.
- [ ] Create a fresh remote source snapshot at the exact final candidate SHA.
  Hash-match all owned files; do not reuse an old mutable snapshot.
- [ ] Regenerate the ignored `.codex-local/operator-host-config.json` against
  that snapshot and the refreshed marker outputs. Retain the existing
  mode-0600 Agent Platform credential path; never print or copy its value.
- [ ] Start through `corepack pnpm v2-013:operator-host:start`.
- [ ] Require that start's existing V2-026 seed step writes fresh
  creator/approver AAL2/TOTP sessions, verified product-DB device bindings,
  and all four private handoff/proof files at the configured exact paths.
  Reject randomly selected tenant/actor/device IDs, stale file timestamps, or
  empty handoff/proof paths.
- [ ] Require healthy integrated Core, dashboard, creator, approver, storage
  bridge, auth Core/Kratos, PostgreSQL, ClamAV, and mapping worker before
  persisting `running`.
- [ ] Read back the four parser guard rows through the runtime tenant scope and
  require exact expected values before replaying the browser parse request.
  The generated request must progress beyond
  `import_parser.feature_disabled`; any other failure is diagnosed separately.

## Task 5: Focused verification and commit

- [ ] Run the capsule commands from the exact remote snapshot.
- [ ] Run local `git diff --check` and prove the diff contains only this
  plan's owned code/docs plus the separately-capsuled Plan 02 UI correction.
- [ ] Record commands, exits, selected/pass/fail/skip counts, source SHA,
  source manifest, fixture digest, job IDs, and safe transcript paths in Plan
  23.
- [ ] Commit the launcher repair separately from the plan commit.
- [ ] Leave the worker and retained host running. Plan 23 owns the real
  provider smoke, Computer Use walkthrough, final review, evidence commit, and
  selective landing.

## Commit checkpoints

1. `docs(v2-013): plan retained import host recovery`
2. `fix(v2-013): recover retained import host safely`
3. `docs(v2-013): record retained import host evidence`

Do not push, deploy to production, rebase, squash, terminate the worker, or
merge the complete `codex/operator-host-auth-bridge` branch.
