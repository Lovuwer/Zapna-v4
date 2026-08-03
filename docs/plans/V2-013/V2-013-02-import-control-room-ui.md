# V2-013 Plan 02: Operator Import Control Room UI

> **Required skills, in order:** `using-git-worktrees`;
> `ponytail:ponytail` at `full`; `verification-before-completion`;
> `design-consultation` (read the approved direction only); `design-html`
> (reference artifact only); `zapna-cloud-worker`.

## Goal

Promote the existing `apps/operator-dashboard` placeholder package to its
declared Next 15.5.21 / React 19.1.0 baseline and build the bounded
`/operator/imports` control room. The route consumes the corrected Plan 01 port
and serialized V2-050 generated client, plus one narrowly approved presigned
browser-upload helper. It owns no product state machine or Zapna API transport.

## Hard prerequisites

Do not start implementation until all of these are present and evidenced:

1. Plan 01 and Plan 04 are merged/review-clean. Plan 02 corrects Plan 01's
   obsolete blanket control statement through the operation table below; it
   does not require an expected version where the product owner does not.
2. The current reviewed V2-029 upload/readiness contract (including
   fresh-produce compatibility) and V2-033 parse/staging compatibility head are
   merged. The UI consumes server-derived `stock_sheet` and
   `fresh_produce_sheet`; it never derives `import_kind`.
3. V2-035 Plans 01-07 are reviewed at the deterministic-first mapping/provider
   boundary, including provider-unavailable/default-off behavior.
4. V2-025 Plans 07-11 are reviewed: run detail, catalog identity binding,
   durable apply outcome, and the handoff consumed by V2-024 Plan 18.
5. V2-024 Plans 16-19 are reviewed, including Plan 18's complete
   `CatalogPublishedImportConfirmationEnvelope` and Plan 19's independent
   `gpt-5.6-luna` review with reasoning effort `max`. Plan 14 alone is not a
   valid prerequisite.
6. V2-026 Plan 12's current generated session-context contract, Plan 14's
   challenge-create contract, Plan 15's proof-verify/token contract, and Plans
   24-28 are reviewed, along with V2-039 Plans 09-11. The current generated
   `getAuthSessionContext`, `createAuthStepUpChallenge`, and verify operations
   are required inputs, not optional future scaffolding. V2-068 remains
   consumed through V2-025.
7. One serialized V2-050 integration has registered all accepted routes,
   generated the TypeScript client including `TransferTarget` and V2-026
   challenge/verify operations, composed runtime dependencies, and passed
   generation, second-generation-no-diff, compatibility, route inventory, and
   runtime composition gates. Plan 02 does not edit those surfaces.

If any prerequisite is absent or has a blocking verdict, report the exact
missing evidence. Do not create a mock API, parallel client, or replacement
contract.

## Existing package fact and authorized baseline

`apps/operator-dashboard/package.json` currently contains only V2-001 baseline
metadata and deferred scripts; the package has no Next entrypoint, runnable
router, React dependency, browser test configuration, or accessibility stack.
That absence is not a blocker. This plan is explicitly authorized to turn this
same package into the one minimum established web shell. It must not create a
second package, another dashboard, a generic design system, a second API
wrapper, or scaffolding outside this existing app.

Modify these existing files:

- `apps/operator-dashboard/package.json`
- `apps/operator-dashboard/tsconfig.json`
- `apps/operator-dashboard/src/api-client.ts`
- `apps/operator-dashboard/src/imports/import-control-room-port.ts`
- `apps/operator-dashboard/src/imports/import-control-room-model.ts`
- their existing focused `.test.mjs` files only as required by the accepted
  post-V2-050 contract.

Create only these framework/configuration paths:

- `apps/operator-dashboard/next.config.ts`
- `apps/operator-dashboard/next-env.d.ts`
- `apps/operator-dashboard/vitest.config.ts`
- `apps/operator-dashboard/playwright.config.ts`
- `apps/operator-dashboard/src/app/layout.tsx`
- `apps/operator-dashboard/src/app/page.tsx`
- `apps/operator-dashboard/src/app/providers.tsx`
- `apps/operator-dashboard/src/app/error.tsx`
- `apps/operator-dashboard/src/app/globals.css`
- `apps/operator-dashboard/src/app/operator/imports/page.tsx`
- `apps/operator-dashboard/src/app/operator/imports/loading.tsx`
- `apps/operator-dashboard/src/app/operator/imports/error.tsx`
- `apps/operator-dashboard/src/components/operator-navigation.tsx`
- `apps/operator-dashboard/src/auth/operator-access.ts`
- `apps/operator-dashboard/src/auth/operator-session-bootstrap.ts`
- `apps/operator-dashboard/src/config/operator-runtime-config.ts`
- `apps/operator-dashboard/src/imports/import-control-room-adapter.ts`
- `apps/operator-dashboard/src/imports/import-control-room-query.ts`
- `apps/operator-dashboard/src/imports/import-control-room-view.tsx`
- `apps/operator-dashboard/src/imports/presigned-post-transfer.ts`
- `apps/operator-dashboard/src/api-client.test.ts`
- `apps/operator-dashboard/src/auth/operator-access.test.ts`
- `apps/operator-dashboard/src/auth/operator-session-bootstrap.test.ts`
- `apps/operator-dashboard/src/config/operator-runtime-config.test.ts`
- focused `*.test.ts`, `*.test.tsx`, and browser `*.spec.ts` files under
  `apps/operator-dashboard/src/imports/`.

Use Next App Router as the router; do not add React Router. `layout.tsx` owns
the semantic app shell, `providers.tsx` owns the single TanStack Query provider,
`operator-navigation.tsx` owns the one bounded navigation pattern,
`operator-session-bootstrap.ts` owns the generated session bootstrap,
`operator-access.ts` maps its generated capability facts to route display,
`operator-runtime-config.ts` owns server-side parsing of deployment-provided
API/storage origins, and the three Next route files own loading/error
rendering. Backend route authorization remains authoritative even when the UI
hides a route or action.

Update `package.json` with exactly the declared runtime baseline:

- `next@15.5.21`, `react@19.1.0`, `react-dom@19.1.0`;
- direct workspace dependency `@zapna/api-client-ts` and
  `@tanstack/react-query@5.80.7`;
- the smallest compatible TypeScript/React types, Vitest + jsdom/Testing
  Library, Playwright, and axe browser dev dependencies required by the focused
  gates; no UI framework, state framework, upload SDK, Axios, or Pretext.

Replace deferred package scripts with runnable `dev: next dev`,
`start: next start`, and `build: next build`; retain real `typecheck`; make
`test:imports` run the existing Node contract tests plus focused Vitest tests;
add `test:imports:browser` and `test:imports:accessibility` as real Playwright
selectors. Each test script must select at least one test and reject skips.

## Approved visual and interaction contract

Read the preapproved direction at
`~/.gstack/projects/Lovuwer-Zapna-v4/designs/operator-imports-20260730/approved-direction.md`.
Use `design-consultation` only to confirm fidelity and `design-html` only to
refresh the external reference. Never add Pretext to production.

- Industrial, table-first workspace; canvas `#F4F1E9`, surface `#FFFEFA`, ink
  `#17211B`, muted `#657068`, action `#1F6B4A`, warning `#B86E00`, failure
  `#B64343`, and info `#315E8A`.
- Instrument Sans for interface copy and IBM Plex Mono for hashes, versions,
  row numbers, and evidence; compact 4px rhythm and calm hierarchy.
- Persistent operator rail, queue/backend-state rail, one primary workspace,
  and provenance/audit detail on wide screens. At 1024px audit details toggle;
  at 768px queue becomes a stage selector; at 375px show one linear task pane
  with sticky full-width actions. Only real tables may scroll horizontally.
- Semantic headings/landmarks/tables, visible focus, keyboard operation, live
  announcements, reduced motion, contrast, and 44px targets. No gradient, card
  mosaic, fake progress, hover-only action, decorative metric, or hidden stage.
- Verify the narrow layout at both 375px and 390px. At 200% browser zoom and
  200% text size, text/controls must not clip or overlap, actions remain
  reachable, and the page has no two-dimensional viewport overflow; only the
  dedicated real-table container may scroll horizontally.

## Generated session bootstrap and credential mode

Before rendering protected route data, `operator-session-bootstrap.ts` calls
the generated `getAuthSessionContext` POST exactly once per bootstrap attempt:

- generate a fresh opaque V2-004 `Idempotency-Key` for every new attempt;
- send exact body `client_surface: "operator_web"` plus the current opaque
  `device_binding_proof` obtained from the accepted V2-026 browser device
  binding source; never invent, parse, reuse after rotation, or persist it;
- accept only generated safe response fields `actor_id`, `actor_type`, nullable
  `tenant_id`, `device_binding_id`, `assurance_level`, nullable `capabilities`,
  and `expires_at`; require a current tenant-member context, non-null tenant,
  matching active device binding, unexpired context, and the generated import
  capabilities needed for the requested view;
- fail closed before route queries on missing/empty proof, missing capability,
  null/wrong tenant, wrong actor type, expired/rotated device, malformed safe
  response, cancellation, or any stable denial (`auth.identity_session_invalid`,
  `auth.identity_reauthentication_required`,
  `auth.identity_adapter_unavailable`, `auth.device_binding_failed`, or
  `auth.audit_unavailable`). Show only a safe bounded reauthenticate, retry, or
  unavailable state.

`createOperatorDashboardApiClient` accepts one discriminated authentication
mode selected by deployment, never by URL/body/query/browser storage:

`operator-runtime-config.ts` also parses the deployment-owned exact
`ZAPNA_OPERATOR_API_ORIGIN` and closed `ZAPNA_OPERATOR_AUTH_MODE=cookie|bearer`;
V2-001 release/runtime configuration owns both. Missing/malformed origin, an
unrecognized mode, or a caller override fails app bootstrap closed.

- **Cookie mode (operator-web default):** no JavaScript bearer token. For a
  same-origin API use same-origin credentials; for a cross-origin API clone the
  generated request with `credentials: "include"` only when its exact
  `URL.origin` equals the deployment-approved API origin and server CORS
  explicitly allows the exact operator origin with credentials. A wildcard
  credentialed origin is invalid.
- **Bearer mode (only when an accepted V2-026 host supplies it):** pass the
  transient `authToken` callback to `createZapnaApiClient`, let the generated
  client read it for every request and strip stale authorization when it
  returns null, and use `credentials: "omit"`. Never use a static
  `Authorization` header or local/session storage.

Reject ambiguous cookie-plus-token configuration, unapproved cross-origin API
origins, wildcard credentialed CORS assumptions, or missing auth evidence.
Real session ID, cookie, auth token, device proof, and denial details never
enter Query cache, DOM, URL, logs, analytics, screenshots, fixtures, or
evidence. Synthetic sentinels are allowed only inside redaction tests.
Focused tests cover both approved modes, same-origin/cross-origin credential
behavior, null/rotated token/proof, fresh idempotency keys, abort, every safe
response field and denial, and all redaction rules.

## Generated-client and presigned-POST transport boundary

All Zapna API operations, including create/finalize upload, mapping, catalog,
commercial, confirmation, and step-up challenge/verify, go through generated
V2-050 client methods exposed by `src/api-client.ts`. Outside the helper below,
there is no URL literal, `fetch`, XMLHttpRequest, Axios instance, generic
request method, handwritten DTO, or generated-file edit.

`operator-runtime-config.ts` parses a server-side, deployment-owned,
per-environment `ZAPNA_OPERATOR_UPLOAD_STORAGE_ORIGINS` value into a frozen set
of canonical origins and passes only that non-secret set to the transfer
provider. V2-001 release/runtime configuration owns the value. It is not
derived from `TransferTarget`, request input, query parameters, cookies, DOM,
local/session storage, or a caller override. Production entries must be
absolute HTTPS origins with no userinfo, path beyond `/`, query, or fragment.
Development/test may use explicitly configured `http://localhost:<port>` or
`http://127.0.0.1:<port>` entries only in a non-production runtime. Missing,
empty, malformed, duplicate-normalization, wildcard, or production-HTTP
configuration fails app bootstrap closed.

`presigned-post-transfer.ts` is the sole exception. It accepts only the
generated create-upload `TransferTarget`, the operator-selected `Blob`, the
declared size/MIME/SHA-256 used in create-upload, and an `AbortSignal`. It may
perform one browser `POST` to object storage after all of these checks:

- method is exactly `POST`; `new URL(target.url).origin` exactly equals one
  frozen allowlist entry; production scheme is HTTPS; URL has no userinfo or
  fragment; and missing/invalid configuration or any redirect fails closed;
- target is unexpired, its expiry is within the V2-029 ten-minute maximum, its
  signed fields are non-empty/bounded, and no caller field can replace or add
  a returned signed field;
- Blob size and MIME equal the create request and Web Crypto SHA-256 equals the
  declared checksum before transfer; checksum mismatch never sends bytes;
- V2-029 owns the multipart file part and freezes its literal field name as
  `file`; `TransferTarget` does not carry a file-field-name property. Append
  the Blob under literal `file` after exactly the returned signed fields and
  reject any returned signed field named `file` to prevent a duplicate or
  collision;
- use `credentials: "omit"`, `cache: "no-store"`, `redirect: "error"`,
  `referrerPolicy: "no-referrer"`, and propagate the supplied abort signal;
- accept every HTTP 2xx storage status and reject every non-2xx; return a
  credential-free bounded
  result, discard references after completion/failure/abort, then call finalize
  through the generated client. Never infer scan/finalize success from the
  storage response.

The target URL and signed form fields may exist transiently only inside this
helper and the browser network request they authorize. They must never enter a
Zapna API request, Query cache, component props/state after transfer, local or
session storage, DOM, console, error text, logs, analytics, screenshots,
fixtures, traces, or evidence. Tests use sentinel URL/policy/signature/
credential values and prove expiry, invalid target, redirect, checksum,
field-substitution/file-field, each 2xx boundary/non-2xx, missing/invalid
allowlist, exact-origin mismatch, production HTTP, explicit dev/test HTTP,
failure, abort, and every redaction rule.

## Per-operation wire-control table

The generated operation is the authority. Plan 02 must encode the following
explicitly and must not restore Plan 01's blanket expected-version rule:

| Operation | Idempotency | Expected version | Step-up proof |
|---|---|---|---|
| `getAuthSessionContext` POST bootstrap | fresh required V2-004 key per attempt | none | body carries `client_surface=operator_web` and current opaque `device_binding_proof`; authenticate through exactly one approved cookie or `authToken` mode |
| Every GET/read: upload metadata, parse run/rows, mapping run/suggestions, catalog-import run/preview, current commercial configuration, published confirmation | none | none in request; preserve response version | none |
| Create upload, finalize upload, cancel upload | required V2-004 key | none | none; exact V2-029 capability/object predicate still applies |
| Object-storage presigned POST | none from V2-004; use returned signed fields exactly | none | none |
| Create parse run | required V2-004 key | none | none |
| Create mapping run | required V2-004 key | none | none |
| Mapping suggestion decision | required V2-004 key | exact server-returned mapping/suggestion version for V2-035 CAS | none |
| Create mapping profile | required V2-004 key | exact server-returned mapping-run/review version frozen by V2-035 | none |
| Activate or revoke mapping profile | required V2-004 key | exact server-returned profile version | exact V2-035 registered protected action proof |
| Create catalog-import run | required V2-004 key | none | none |
| Validate catalog-import run | required V2-004 key | none | none |
| Catalog row decision | required V2-004 key | exact V2-025 run/decision version | none |
| Approve catalog-import run | required V2-004 key | exact V2-025 run version and frozen hashes required by its generated body | exact approve action proof |
| Apply catalog-import run | required V2-004 key | exact V2-025 approved run/apply version and frozen hashes | exact apply action proof |
| Repair catalog-import run | required V2-004 key | exact failed ledger/run version | exact repair action proof |
| Activate commercial configuration | required V2-004 key | exact version returned by `getCurrentCommercialConfiguration` (`0` only when server returned unconfigured) | exact `commercial_configuration_activate` proof |
| Create step-up challenge | fresh required V2-004 key | exact server-returned resource `expected_version` for version-bound actions; omit only for registry actions without a resource version | body carries required nullable `case_id`, resource-bound `expected_version` when required by the generated owner schema, and current opaque `device_binding_proof`; same session/device as bootstrap |
| Verify step-up challenge | required V2-004 key | none | fresh proof evidence; returns the one-use step-up token |

Where an accepted owner-generated schema is stricter than this consumer table,
the owner wins and Plan 02 updates the adapter/tests rather than loosening it.
No client creates a version, target hash, capability, tenant/store/outlet scope,
or step-up binding.

## Generated V2-026 step-up flow

Implement one route-local step-up coordinator inside the adapter/query layer;
do not add auth middleware or a general credential store:

1. Require a fresh successful `getAuthSessionContext` bootstrap. From the
   latest backend projection select the generated protected action, target
   type/ID, and server version. Call generated `createAuthStepUpChallenge` with
   a fresh idempotency key and exact body `action_key`, `target_type`,
   `target_id`, required nullable `case_id`, the exact server-returned
   `expected_version` for resource-bound actions, and the current opaque
   `device_binding_proof`. For normal tenant import `case_id` is explicitly
   `null`; non-null is allowed only when a separately trusted generated case
   context owns the action and never comes from caller text, URL, local state,
   or route parameters. The server derives capability, tenant/store/outlet,
   target hash, registry version, session/device, expiry, and risk facts, and
   rejects missing, unexpected, stale, or mismatched versions according to the
   registry action metadata.
2. Keep `challenge_id`, nonce, required proof methods, and expiry only in the
   active modal/action closure. Collect proof using the existing V2-026/Kratos
   adapter flow; send `proof_method`, opaque `proof_evidence_ref`, and nonce to
   the generated verify operation with a fresh idempotency key. Never collect
   raw OTP/TOTP/WebAuthn/provider payload into app logs or durable state.
3. Validate the safe verify response action/capability/target metadata and
   expiry, then hold `step_up_token` only in the same closure long enough for
   one approve/apply/repair/mapping-profile activation/revoke/commercial
   activation request. The generated action request must carry the exact
   expected version used by the server target binding.
4. Require challenge create and verify to remain bound to the same authenticated
   session and `device_binding_id` returned by bootstrap. Device-proof rotation
   invalidates bootstrap/challenge and requires a fresh full flow.
5. Clear challenge/proof/token material on success, error, cancellation,
   timeout, navigation, unmount, refresh, or version/target change. Never place
   it in TanStack Query cache, React devtools-visible shared state, local/session
   storage, URL, DOM, analytics, console, screenshot, or error message.
6. Treat expiry, consumed/replayed token, wrong action/capability, tenant/store/
   outlet/target/hash/version drift, registry disablement, and stale session or
   device as fail-closed. A retry or V2-004 replay attempt obtains a fresh
   challenge/proof/token; one-use proof is never reused.

Tests must independently alter action, tenant, store, outlet, target ID, target
hash, expected version, session, device binding/proof, nullable case ID, expiry,
and replay state; assert that null is sent for normal import, untrusted non-null
cases fail before challenge creation, no protected mutation is sent with a
mismatch, and all session/proof/challenge material is redacted and evicted from
caches and error surfaces.

## Full V2-024 Plan 18 confirmation contract

Map the generated `CatalogPublishedImportConfirmationEnvelope` directly:

```text
import_run_id: UUID
import_run_state: created | validating | preview_ready | review_in_progress |
                  approved | applying | applied | validation_failed |
                  approval_revoked | apply_failed | repair_required |
                  cancelled | superseded
apply_state: pending | approval_revoked | applied | failed |
             repair_required | rolled_forward | null
confirmation_state: not_applied | pending | confirmed | failed |
                    repair_required
projection_state: not_observed | current | partially_superseded | superseded
version: integer >= 1
apply_ledger_id: UUID?
catalog_publish_ledger_id: UUID?
counts?: {
  approved_rows?: integer
  created_products?: integer
  updated_listings?: integer
  updated_stock?: integer
  expected_published_listings?: integer
  expected_published_stock?: integer
  observed_current_listings?: integer
  observed_current_stock?: integer
  stock_rebase_exceptions?: integer
}
problems?: [{ code: stable_problem_code }]
```

Freeze these presence and fail-closed rules in adapter, model, fixtures,
component tests, and browser walkthrough assertions:

1. `not_applied` covers `created`, `validating`, `preview_ready`,
   `review_in_progress`, `validation_failed`, `cancelled`, and `superseded`;
   these states omit apply/receipt IDs, `apply_state`, and `counts`, and require
   `projection_state=not_observed`. `approval_revoked` remains `not_applied`
   but includes its exact revoked generation
   `apply_ledger_id`, `apply_state=approval_revoked`, durable version, and only
   selected-generation fields actually present; it has no receipt.
2. `pending` requires `import_run_state=approved|applying`,
   `apply_state=pending`, and `projection_state=not_observed`. It exposes only
   durably present selected-generation counts, including `approved_rows`, and
   never fabricates a receipt.
3. `confirmed` requires `import_run_state=applied`,
   `apply_state=applied|rolled_forward`, both linked ledger IDs, exact durable
   agreement, and every confirmed count. `rolled_forward` stays explicit and
   is never renamed to an import-run state.
4. Projection lineage is independently
   `current|partially_superseded|superseded`; later legitimate publication does
   not erase durable confirmation. Expected totals come from immutable receipt
   listing/stock row counts, and observed totals come from current V2-024 source
   lineage in the same snapshot.
5. `failed` requires `import_run_state=apply_failed` and `apply_state=failed`;
   `repair_required` requires the matching import-run and apply
   `repair_required` states. Each preserves only IDs/counts present on its
   durable ledger/receipt; all unknown fields remain absent/null. No raw
   recovery evidence or free-form text is rendered.
6. Missing receipt, mismatched IDs/states/counts, invalid state combination,
   out-of-scope fact, negative count, unknown enum, or unknown required value
   fails closed to the safe `system.dependency_unready`/contract-incompatible
   UI. Unknown is never replaced with zero. Zero is displayed only when the
   envelope explicitly and validly returns a known zero.

`version` is the durable import-run version. IDs/counts are opaque durable
values. Do not add a generic projection hash, ownerless confirmation type,
transport success field, or row-level projection source of truth.

## Backend-owned route states

Render loading, empty, retryable failure, uploaded/scanning, parsed/staged,
deterministic mapping, safe provider metadata/provider-unavailable, mapping
decisions, validation preview, row errors, blocked/partial acceptance,
awaiting protected approval, applying, failed/repair-required, and every valid
confirmation/projection combination above. Unknown or stale responses fail
closed; a response with a lower version never replaces a newer projection.

Commercial reads render only backend configured/unconfigured facts. Provider
prompts/responses, raw source rows, signed fields, secret-bearing errors, and
unnecessary PII are never rendered. The route does not optimistically mark a
mutation successful or persist product state locally.

## Implementation tasks

### 1. Establish the minimum runnable shell

- [ ] Add the exact package dependencies/scripts/config and Next App Router
  paths listed above; prove `dev`, `build`, and `start` execute the same app.
- [ ] Route `/` to the bounded operator entry without adding marketing/admin
  pages. Add only `/operator/imports` and the smallest navigation entry.
- [ ] Bootstrap through generated `getAuthSessionContext` before route data;
  use returned generated capabilities for owner/operator route display and fail
  closed for all other/unknown contexts while preserving backend authorization
  as final authority.
- [ ] Add skip link, semantic landmarks, deterministic focus restoration,
  route loading/error boundaries, and one Query provider with bounded retry /
  cancellation and no credential persistence.

### 2. Implement generated adapters and exact controls

- [ ] Implement every Zapna API operation through generated V2-050 exports and
  assert the wire-control table in adapter tests.
- [ ] Implement the presigned-POST helper and sentinel redaction/expiry/
  checksum/abort/target tests, then finalize only through the generated client.
- [ ] Implement session bootstrap plus generated step-up challenge/verify/action
  flow and their credential mode, device/case/session binding, expiry, replay,
  cache-eviction, and redaction tests.
- [ ] Preserve opaque cursors, safe problems, response versions, named hashes,
  and all Plan 18 presence rules. No operation aliases or handwritten DTOs.

### 3. Build the state-first workspace

- [ ] Build queue/state rail, accessible staging/mapping tables, row-adjacent
  validation errors and summary, provenance/audit-safe evidence, and the exact
  confirmation/projection views.
- [ ] Gate edit/accept/reject/validate/approve/apply/repair/profile activation /
  revoke/commercial activation only from backend state/capability facts.
- [ ] Never show local success before a generated read confirms it; announce
  state/error changes and preserve focus through retry/correction transitions.

### 4. Responsive, accessibility, and security pass

- [ ] Verify 375/390/768/1024/1440 behavior plus 200% zoom and text size, no
  page-level two-dimensional overflow, keyboard-only use, focus, table headers,
  labels/errors, live regions, contrast, 44px targets, and reduced motion.
- [ ] Prove no raw provider material, PII, signed field, transfer target, Blob,
  challenge nonce, proof reference, or step-up token reaches DOM, console,
  Query cache, storage, analytics, screenshots, or evidence.

### 5. Focused tests

- [ ] Unit/component tests cover all operation controls, state and confirmation
  matrices, unknown/zero handling, stale responses, capability denial, step-up
  binding/replay/expiry, transfer security, forbidden controls, and redaction.
- [ ] Playwright covers session bootstrap, credential modes, the live route,
  upload transfer fixture, protected flow, keyboard/focus,
  375/390/768/1024/1440 layouts, 200% zoom/text, overflow, and axe checks. Every
  focused suite selects tests and has zero skips.

## Worker verification and handoff

Run these exact focused commands through the coordinator-owned
`zapna-cloud-worker` from repository root. Record job ID, command, exit code,
selected/passed/failed/skipped counts, duration, and artifact/report path. A
missing command or skipped/zero-selected suite is a blocker.

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard test:imports:browser
corepack pnpm --filter @zapna/operator-dashboard test:imports:accessibility
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
```

For the runnable-shell gate, the worker must start the built app through the
package `start` script on an isolated port, wait for readiness, request
`/operator/imports`, require a non-5xx response and the expected page landmark,
then terminate the process and record the log/artifact path. Plan 03 reuses the
same start path for browser review. The coordinator owns worker lifecycle; this
plan does not independently start, stop, or substitute a local worker.

Run `git diff --check` locally. The root's combined services/API/client/spec/
docs gate runs once after Plan 03, not here.

## Acceptance and stop boundary

Plan 02 is complete only when the existing package is a runnable Next 15.5.21 /
React 19.1.0 app, the exact owned paths and no second scaffold are present,
session bootstrap/credential mode is generated-client-only and fail-closed,
Zapna API traffic is generated-client-only, the deployment-owned storage-origin
allowlist and sole browser transfer seam are bounded/redacted, wire controls and
step-up session/device/case bindings match their owners, the full Plan 18 matrix
fails closed, all focused worker gates pass with zero skips, and local
`git diff --check` passes. Stop on missing owner contracts or evidence rather
than weakening a foundation.
