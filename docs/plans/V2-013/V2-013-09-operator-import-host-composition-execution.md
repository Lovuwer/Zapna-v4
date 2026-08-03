# V2-013 Plan 09: Operator Import Host Composition Execution

> **Required discipline:** use `executing-plans`,
> `systematic-debugging`, test-driven development, and
> `verification-before-completion`. Run builds/tests/runtime diagnostics only
> through `zapna-cloud-worker`.

## Owned paths

- `apps/operator-dashboard/src/api-client.ts`
- `apps/operator-dashboard/src/api-client.test.ts`
- `apps/operator-dashboard/src/app/operator/imports/page.tsx`
- `apps/operator-dashboard/src/auth/operator-access.ts`
- `apps/operator-dashboard/src/auth/operator-access.test.ts`
- `apps/operator-dashboard/src/auth/operator-session-bootstrap.test.ts`
- `scripts/launch/v2-026-docker-evidence.ts`
- `scripts/launch/v2-026-docker-evidence.test.mjs`
- `scripts/launch/v2-013-operator-host-proxy.mjs`
- `scripts/launch/v2-013-operator-host-proxy.test.mjs`
- `scripts/launch/v2-013-operator-host-stack.mjs`
- `scripts/launch/v2-013-operator-host-stack.test.mjs`
- `package.json`

Delete the untracked prototype `services/core/host_migrate_fixture.go`. Preserve
all unrelated dirt and ignored `.codex-local` prototypes.

Forbidden: migrations, SQLC, domain stores, shared route registry, OpenAPI,
generated clients, central Core composition, V2-048, V2-024 Plan 12B, broad
ACL grants, and production/user data.

The page entrypoint is an authorized minimal same-authority expansion found
during the retained-host walkthrough. It reads only proxy-injected,
allowlisted, non-secret host coordinates when the explicit disposable host
mode is enabled; ordinary deployment-owned environment configuration remains
unchanged. The existing API client is also the single conversion boundary
between the browser/storage `sha256:<hex>` digest and V2-029's raw lowercase
hex upload declaration. Neither change creates another upload, auth, route, or
runtime authority.

## Task 1: RED the exact host boundary

- [ ] Add focused `node:test` cases for:
  - exact loopback binding and same-origin host endpoints;
  - strict synthetic project/resource markers and refusal of unknown targets;
  - one product database and one integrated Core;
  - exact actor/capability/device/store/outlet and upload/mapping guard keys;
  - no migration helper, app-owned DDL, broad grants, route generation, or
    production target;
  - mode-0600 private handoffs, no-store secret responses, and redacted command
    records;
  - two distinct actor/device/session/factor fixtures in one tenant scope and
    rejection when creator and approver actor IDs match;
  - cleanup being explicit rather than automatic after successful hosting.
- [ ] Extend proxy tests to require `deviceBindingProofSource`,
  `stepUpProofEvidenceSource`, and `approvalInputSource`, with host calls
  rejecting cross-origin, wrong method, malformed tuples, abort, replay, stale
  challenge, and unsupported proof methods.
- [ ] Add approval-reference vectors for the exact
  `approval:host_<unpadded-base64url-HMAC-SHA256>` format, NUL-delimited
  canonical tuple, exact-tuple determinism, changed-field separation,
  lowercase preview-hash normalization, and rejection of malformed,
  wrong-prefix, padded, illegal-character, and over-128-character payloads.
- [ ] Require stock and fresh-produce create-upload requests to send the same
  generated tenant/store/outlet scope headers.
- [ ] Run on the cloud worker and require a targeted assertion failure:

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$candidate = (git rev-parse HEAD).Trim()
$remoteSource = "/home/jtkongogle25_gmail_com/zapna-snapshots/v2-013-operator-host-$($candidate.Substring(0, 12))"
& $worker run -RemoteCommand "cd '$remoteSource' && corepack pnpm install --frozen-lockfile --prefer-offline && node --experimental-strip-types --test scripts/launch/v2-013-operator-host-stack.test.mjs scripts/launch/v2-013-operator-host-proxy.test.mjs scripts/launch/v2-026-docker-evidence.test.mjs"
$nodeCode = $LASTEXITCODE
& $worker run -RemoteCommand "cd '$remoteSource' && corepack pnpm --filter @zapna/operator-dashboard exec vitest run src/api-client.test.ts src/auth/operator-access.test.ts src/auth/operator-session-bootstrap.test.ts"
$uiCode = $LASTEXITCODE
if ($nodeCode -eq 0 -and $uiCode -eq 0) { exit 1 }
```

Before either command, copy the exact candidate to that new remote snapshot,
write a manifest of candidate SHA plus owned-file SHA-256 values, and verify
the remote hashes match. Never overwrite a retained evidence/source directory.
The expected RED transcript must name the missing host behavior and select at
least one test in each lane; setup, source, dependency, or zero-test failures
do not count as RED.

## Task 2: Prove the real fresh-factor seam

- [ ] Run the existing V2-026 retained-fixture primitive twice for one shared
  tenant/store/outlet: once as creator and once as approver. Each actor has two
  private handoffs: browser handoff for its session/device proof and
  server-only proof state for its TOTP seed and exact Kratos session facts.
  All are mode `0600`; none is printed or retained as evidence.
- [ ] Parameterize only the retained fixture's existing seed target so the host
  can name the already migrated, marker-validated V2-029 synthetic Postgres
  container/database. Seed directly there through the same V2-026 fixture
  transaction; do not copy auth rows from the auth-only database or add grants.
- [ ] Against the disposable Kratos/Core stack:
  1. create a real protected-action challenge;
  2. run native Kratos `aal=aal2` TOTP using the challenge-bound token;
  3. require the raw Kratos session ID before/after to match;
  4. require the new `authenticated_at` to be strictly after challenge
     creation and not after challenge expiry;
  5. derive the Zapna session ID with the existing reference-HMAC contract and
     the V2-026 current-session proof reference with the exact accepted hash
     framing;
  6. verify the challenge through Core and consume the returned token once.
- [ ] Record only pass/fail, factor kind, safe reference hashes, session-ID
  equality, and timestamps rounded as required by accepted safe evidence.
- [ ] If session identity changes, preserve the focused transcript and stop
  this task without weakening V2-026.

## Task 3: GREEN the retained operator and presentation access

- [ ] Keep `tenant_member` as the accepted V2-026 actor type.
- [ ] Require distinct creator and approver actor IDs. Give each only the exact
  server-issued, non-wildcard capability rows required to bootstrap and use
  the bounded dashboard. Shared tenant/store/outlet IDs are server-owned fixture
  inputs; actor/device/session/factor IDs are never shared.
- [ ] Do not treat UI role projection as backend authorization. Every visible
  and dispatched action still requires the exact server-issued capability and
  backend enforcement.
- [ ] For the existing owner-only mapping-profile presentation, derive the
  owner presentation only when both exact mapping activation/revocation
  capabilities are server-issued; otherwise show the operator handoff.
- [ ] Retain the stock create-upload scope-header repair and its parity test.
- [ ] Never add a role/capability string to the backend or generated contract.

## Task 4: Implement the bounded host proxy

- [ ] Replace inline static bootstrap secrets with same-origin transient
  callbacks. Serve secret responses with `Cache-Control: no-store`, reject
  non-loopback/public host configuration, and never echo errors containing
  upstream bodies.
- [ ] Proxy only `/v1/**`, the dashboard document/assets, the exact
  presigned-POST storage path, and closed host callback paths.
- [ ] Validate the advertised storage origin before rewriting it. Preserve
  signed form fields and the upload file bytes exactly; reject redirects,
  credentials in URLs, unexpected origins, methods, and paths.
- [ ] The fresh-factor callback performs Task 2's native Kratos TOTP flow and
  returns only `{proofMethod:"totp", proofEvidenceRef:<opaque>}`.
- [ ] The approval callback returns the exact requested run version and preview
  hash plus a deterministic host-HMAC operator-review attestation reference bound to
  the current tenant, store, outlet, actor, run, version, and hash. It is
  created only in the rendered approval action's callback, never by V2-026
  fixture setup or stack startup. It never returns the HMAC key or raw binding
  material. An exact tuple retry returns the same reference; a changed
  run/version/hash/scope/actor tuple returns a different reference. V2-025
  remains the owner of approval idempotency/replay and ledger creation.
  Missing or mismatched callback input fails closed before V2-025 approval.
- [ ] Generate a separate random 32-byte run-local approval-attestation key and
  keep it only in private host memory/mode-0600 teardown state. Compute the
  exact canonical framing from Plan 08 and return only
  `approval:host_<unpadded-base64url-digest>`. Never use the V2-026 reference
  key, step-up signer, Gemini key, or browser-supplied key material.
- [ ] Instantiate separate creator and approver proxy origins. Each proxy reads
  only its own private handoffs. The creator origin cannot serve approver
  credentials; the approver origin cannot serve creator credentials. Both use
  the same Core/database and safe runtime scope.
- [ ] Keep every secret in active call closure/private host memory and erase
  obsolete token/TOTP references after replacement or shutdown.

## Task 5: Assemble existing deep modules

- [ ] Add `v2-013-operator-host-stack.mjs` as a typed-by-validation,
  parameterized launcher. Reuse the existing V2-029 synthetic stack lifecycle
  and V2-026 Docker evidence fixture rather than copying their setup logic.
- [ ] Prove the provider and auth resources are disposable/test-only before
  writing. Reject an absent/mismatched marker.
- [ ] Stop only the exact validated V2-029 synthetic Core before launching the
  integrated Core. Record its prior running/health state. On any later startup
  failure, stop/remove only the partial integrated host and restore the
  original Core. On retained success, keep the original stopped; explicit
  teardown restores its recorded prior state.
- [ ] Use the V2-029 migrated database as the one product database. Seed only
  the exact disposable auth/scope rows there through the existing
  parameterized V2-026 fixture authority and
  assert:
  - exactly two distinct active actor identities in the same tenant;
  - exactly two active verified `operator_web` devices, one per actor;
  - the exact required capability set for each actor, with no wildcard;
  - one tenant/store/outlet scope;
  - upload guards `uploads.stock_sheet.enabled=true`,
    `uploads.fresh_produce_sheet.enabled=true`,
    `uploads.scan.enforce=true`, and `uploads.emergency_pause=false`;
  - mapping guards `mapping.suggestions.enabled=true`,
    `mapping.profile.activation.enabled=true`,
    `mapping.emergency_stop=false`, and
    `mapping.gemini.enabled=true` only when the backend provider is securely
    configured (otherwise `false`).
- [ ] Launch one integrated Core with:
  - provider DB, storage, ClamAV, upload scheduler, and parse worker from
    V2-029/V2-033;
  - Kratos, reference-HMAC, step-up signer/registry, and device auth from
    V2-026;
  - merged operator-import runtime, mapping worker/provider, V2-025 catalog
    import, V2-024 confirmation, V2-068 stock rebase, and V2-039 reads enabled;
  - real Gemini only through the established backend secret path.
- [ ] Keep V2-024 public catalog reads, operator visibility, and ordering
  cutover flags disabled in this bounded host. The dashboard uses the accepted
  operator published-confirmation route; V2-024 Plan 12B staging
  telemetry/attestations remain a later release lane.
- [ ] Assert `/health`, V2-026 session context, exact route availability, and
  runtime worker readiness before starting the dashboard/proxy.
- [ ] Assert exactly one Core is connected as the active upload/parse/mapping
  scheduler/provider owner for the product database; a second active Core is a
  startup failure.
- [ ] Add a package script for start/status/stop with explicit commands. Start
  and status may retain the stack. Stop requires exact stored markers and is
  not run while the user is testing.
- [ ] Remove `services/core/host_migrate_fixture.go`.

## Task 6: Focused GREEN verification

- [ ] Through `zapna-cloud-worker`, run:

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$candidate = (git rev-parse HEAD).Trim()
$remoteSource = "/home/jtkongogle25_gmail_com/zapna-snapshots/v2-013-operator-host-$($candidate.Substring(0, 12))"
& $worker run -RemoteCommand "cd '$remoteSource' && corepack pnpm install --frozen-lockfile --prefer-offline && node --experimental-strip-types --test scripts/launch/v2-013-operator-host-stack.test.mjs scripts/launch/v2-013-operator-host-proxy.test.mjs scripts/launch/v2-026-docker-evidence.test.mjs && corepack pnpm --filter @zapna/operator-dashboard test:imports && corepack pnpm --filter @zapna/operator-dashboard typecheck"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Run only the affected Core packages/selectors needed to prove unchanged
  composition and protected-action behavior:

```powershell
& $worker run -RemoteCommand "cd '$remoteSource/services/core' && go test -count=1 ./cmd/core -run '^TestOperatorImportRuntime' && go test -count=1 ./internal/authstepup -run '^Test(CurrentSessionProofEvidenceVerifier|StepUpChallenge.*Verify|KratosHTTPResolver)' && go test -count=1 ./internal/catalogimport -run '^Test(Approve|ApprovedImport|CatalogImportActionCoordinates)'"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Require a matched remote source manifest, non-zero selected counts for every
selector, zero selected skips, exact exits/pass/fail counts/durations, and the
worker transcript path. A setup failure or missing integration prerequisite is
a blocker, never a pass.

- [ ] Run locally:

```powershell
git diff --check
git status --short
```

## Task 7: Live workbook walkthrough

- [ ] Start/status the reviewed host on `zapna-v2-029-test` and retain it.
- [ ] Use the real `ITEMS NEW.xlsx` bytes and select `stock_sheet`.
- [ ] Operate the rendered dashboard through Computer Use:
  1. bootstrap the real creator tenant session at the creator loopback origin;
  2. upload and complete the presigned transfer;
  3. observe scan success and server-created parse/staging version;
  4. observe deterministic mapping and the configured provider result;
  5. create/use the active profile and review row decisions;
  6. validate and read the preview;
  7. preserve the server-issued `import_run_id`, open that run at the distinct
     approver loopback origin, and prove the bootstrapped actor differs from
     `created_by_actor_id`;
  8. approve with the approver's fresh TOTP step-up and approver-bound operator
     attestation;
  9. apply with the approver's separate fresh one-use V2-026 proof;
  10. refresh and read V2-024 catalog/stock confirmation.
- [ ] Exercise one recoverable validation failure and successful correction.
- [ ] Prove refresh preserves backend-owned state, browser console has no
  material error, expected network failures are safe/retryable, and no secret
  appears in HTML, bundle, network response capture, logs, or screenshots.
- [ ] Record only safe IDs/hashes/statuses and screenshot paths. Do not include
  upload bytes, row PII, signed fields, prompts, responses, or credentials.

## Commit checkpoints

1. `docs(v2-013): plan operator import host composition`
2. `feat(v2-013): compose disposable operator import host`
3. Any confirmed review repair as a separate focused commit.

Do not push, merge, rebase, squash, or terminate the retained host.
