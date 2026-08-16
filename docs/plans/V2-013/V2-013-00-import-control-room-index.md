# V2-013 Import Control Room Plan Index

## Goal and boundary

Deliver only the bounded `/operator/imports` milestone:

`upload -> parse/stage -> deterministic/Gemini mapping -> operator decisions
-> validate/preview -> protected approval -> atomic apply -> published
catalog/stock confirmation`.

This plan set is a web-only operator surface. It does not add a second
dashboard, a product state machine, persistence, SQL, live POS/ERP adapters,
payment/dispatch/assignment flows, or the remainder of V2-013.

## Accepted design direction

The user-preapproved design direction is the artifact outside Git at

`~/.gstack/projects/Lovuwer-Zapna-v4/designs/operator-imports-20260730/approved-direction.md`

(`approved.json` and the finalized HTML/PNG files in that directory are useful
review evidence, not production dependencies). It is an industrial,
table-first application workspace: warm-neutral canvas, strong typography,
compact 4px rhythm, one restrained green action accent, a persistent operator
rail, compact queue/state rail, one primary mapping/decision workspace, and
provenance/audit details on wide screens. It explicitly excludes gradients,
generic SaaS hero treatment, card mosaics, fake progress, ornamental icons,
placeholder metrics, hover-only controls, and screen-local authority.
Plan 03 reviews 375px and 390px narrow layouts in addition to 768/1024/1440,
plus 200% zoom/text without clipping, unreachable actions, or page-level
two-dimensional overflow.

The existing `apps/operator-dashboard` package is only a V2-001 placeholder:
it records the Next 15.5.21 / React 19.1.0 baseline and typed adapters but has no
runnable web framework. Plan 02 is therefore explicitly authorized to promote
that package in place into the one minimum Next App Router shell, including its
runtime dependencies/scripts, app entrypoint/layout/route/navigation/auth/query/
error patterns, and focused browser/accessibility configuration. It must not
create a second app or generic dashboard scaffold. `design-html` may regenerate
a self-contained reference in the artifact directory; it must not add Pretext
or another prototype runtime to production. Plan 03 is the visual/responsive
review owner.

## Execution order and gates

1. **Plan 01 - typed transport adapters.** The adapter is a port over accepted
   contracts only; it does not add routes, OpenAPI, generated clients, or
   runtime composition.
2. **Plan 04 - compatibility correction.** Merge and review the pre-generation
   correction before client generation. It must consume the current V2-025,
   V2-024, V2-026, and V2-039 handoffs listed below; Plan 02 consumes this
   corrected port/model rather than reviving an ownerless confirmation type or
   generic projection hash.
3. **One serialized V2-050 integration.** After all upstream contracts below
   have their required review verdict, the V2-050 owner registers the routes,
   OpenAPI operations, generated TypeScript client exports, and central runtime
   composition in one serialized change. Generation, drift, compatibility, and
   route/runtime composition checks must pass before Plan 02 starts.
4. **Plan 02 - framework-native `/operator/imports` UI.** It promotes the
   existing placeholder package to its declared Next/React baseline, consumes
   the generated client and corrected Plan 01 port, and adds the one bounded
   presigned-POST browser transfer helper described below. It does not edit
   generated output or invent a Zapna API transport.
5. **Plan 03 - design review, accessibility, Computer Use walkthrough, and
   independent Luna-max reviews.** It returns both the bounded slice-scope and
   bounded production-readiness verdicts without claiming full V2-013.
6. **Plan 07 - device-binding transport repair and deployment-host
   constructibility.** The dashboard obtains a fresh opaque proof from the
   deployment callback for each non-auth generated-client request and forwards
   it only as `X-Device-Binding-Proof`; the deployment still owns session,
   binding, factor, and approval evidence.
7. **Plan 08 - operator-import host composition authority.** Freeze the exact
   reuse matrix, test-only resource boundary, secret boundary, and prototype
   disposition before changing the retained host.
8. **Plan 09 - operator-import host composition execution.** Assemble the
   accepted V2-029 and V2-026 test foundations around the already merged
   V2-013/V2-025/V2-035/V2-024/V2-068/V2-050 runtime, prove the real workbook
   flow, and leave the loopback host running for the user.
9. **Plan 10 - host-composition independent review.** Review the plan before
   execution, then review the exact implementation/evidence candidate after
   Plan 09. Confirmed P0-P2 findings are repaired and freshly reviewed.
10. **Plan 11 - retry-safe host connection completion.** Reuse the partial
    Plan 09 implementation and the already merged product modules. Make only
    the disposable operator fixture and host lifecycle retry-safe, retain a
    non-secret failing-stage code, make the documented package command
    executable, and complete the live connection.
11. **Plan 12 - completion review.** Independently review Plan 11 before
    execution and the final Plan 09/11 candidate afterward. This review owns
    the bounded host connection only; it does not reopen review-clean product
    specifications or the deferred V2-024 release cutover.
12. **Plan 22 - retained-host recovery and completion repairs.** Reconcile the
    restarted host, validate disposable TLS, hydrate and attest the exact
    existing parser guards, resume the accepted Plan 02 mapping workspace, and
    run only the bounded `/operator/imports` host.
13. **Plan 23 - final evidence and independent review.** Operate the real
    non-production workbook flow, capture safe responsive/accessibility
    evidence, repair confirmed P0-P2 findings, and selectively land the
    import-only commits.
14. **Plan 28 - scalable onboarding transport integration.** After V2-025
    Plan 14 is review-clean, serialize its route/OpenAPI/generated-client
    integration.
15. **Plan 29 - scalable onboarding dashboard and E2E.** Consume Plan 28
    through the generated client, add the explicit stock-attestation and
    accept-clean-as-new dashboard action, and resume Plan 23 from the retained
    6,300-row preview.

The root coordinator owns the single final host-composition cross-package gate
after Plan 10. Historical Plan 03 evidence is reused and is not rerun unless a
material regression is reproduced. Plans 02, 03, 07, 09, and 10 run only their
focused worker gates and local `git diff --check`; they must not duplicate the
final combined command.

## Required upstream contract evidence

Each prerequisite must be merged/review-clean at the current contract head,
with the owning plan's exact capability, version, error, and redaction rules
preserved:

- **V2-029:** current upload/finalize/metadata and readiness contract,
  including the reviewed fresh-produce compatibility work (Plan 16). The
  historical external pilot/production-readiness blocker is evidence, not a
  reason to invent a second upload path. The serialized V2-050 create-upload
  operation returns the accepted short-lived `TransferTarget`; Plan 02 may use
  it only through the bounded browser transfer seam below.
- **V2-033:** current parse/staging and import-kind compatibility head (the
  current compatibility addendum and its final bounded-slice review, Plan 32).
  `stock_sheet` and `fresh_produce_sheet` remain closed, server-derived kinds.
- **V2-035:** reviewed mapping-run/suggestion/profile/provider boundary and
  default-off/provider-unavailable behavior (Plans 01-07). The UI receives
  safe provider metadata only, never prompts or raw provider responses.
- **V2-025:** reviewed catalog-import run detail (Plan 07), frozen catalog
  identity binding (Plans 08-09), and durable apply-outcome read handoff
  (Plans 10-11). Validation, row decisions, approval, apply, repair, versions,
  idempotency, and named hashes stay owned by V2-025.
- **V2-024:** reviewed identity seam and published-confirmation read (Plans
  16-19). Plan 18 owns `GET /v1/operator/imports/{import_run_id}/published-confirmation`,
  operation `getOperatorImportPublishedConfirmation`, schema
  `CatalogPublishedImportConfirmationEnvelope`, capability
  `catalog.import.run.read`, all import/apply/confirmation/projection states,
  ledger IDs, exact count-presence rules, and fail-closed durable agreement.
  This includes `approval_revoked`, `rolled_forward`, partial/full projection
  supersession, and no zero substitutes for unknown values. Plan 19's
  independent `gpt-5.6-luna`/`max` approval is required. Plan 14 alone is not
  sufficient.
- **V2-026:** the current reviewed generated session context contract (Plan
  12), step-up challenge creation (Plan 14), proof verification/token issuance
  (Plan 15), import-control-room permissions and commercial target binding
  (Plans 24-27), commercial-configuration read permission (Plan 28), and real
  non-production Kratos/TOTP/device fixture (Plan 29). The UI
  bootstraps through `getAuthSessionContext` and uses the same current opaque
  device proof for challenge creation; it does not invent session/device facts.
  The exact commercial read capability is `commercial.configuration.read`;
  activation remains backend-owned.
- **V2-039:** reviewed authorized activation and commercial-facts public read
  handoff (Plans 09-11). A configured=false read is version 0 with no paise;
  configured=true has version >=1 and all required paise; backend errors are
  safe and non-secret.
- **V2-068:** focused stock lock/rebase/commitment contract consumed by the
  accepted V2-025 apply path.
- **V2-004, V2-026, and V2-050:** runtime/RLS/idempotency, auth/capabilities/
  audit, and route/OpenAPI/generated-client ownership respectively.

The V2-050 serialized integration must expose the accepted upload and
parse/staging operations, mapping-run/suggestion operations, V2-025 import-run
read/validate/preview/decision/approve/apply/repair operations, the V2-039
commercial read/activation operations, and the V2-024 confirmation read. Exact
operation IDs and schemas come from those contracts; Plan 02 must not create
aliases or handwritten DTOs.

## Shared non-negotiable rules

- Every Zapna API call uses the generated V2-050 client. No Zapna API URL
  literal, generic `fetch`, Axios instance, internal HTTP, handwritten API
  client, or generated-file edit is allowed in Plan 02/03.
- The sole non-Zapna network exception is a shared V2-013 helper that receives
  the generated create-upload `TransferTarget` and posts the selected `Blob`
  plus exactly the returned signed form fields to the validated, short-lived
  object-storage target. The V2-001 deployment/runtime configuration owner
  supplies a per-environment immutable storage-origin allowlist; callers,
  upload responses, URLs, browser storage, and query parameters cannot extend
  it. The helper may not call a Zapna API, accept arbitrary fields, follow
  redirects, persist credentials, or expose them outside transient transfer
  memory. Exact-origin/HTTPS, expiry, checksum, abort, target validation, and
  redaction are mandatory. V2-029 owns the generated file field name `file`;
  only HTTP 2xx storage responses are transfer success.
- Backend owns state, capability, expected-version, idempotency, step-up,
  audit, tenant/store/outlet scope, and redaction. Wire controls are
  operation-specific: reads have neither idempotency nor request expected
  version; upload mutations have idempotency but no expected version; mapping,
  catalog-import, and commercial mutations follow their exact owner contracts.
- Protected approve/apply/repair/activation flows use only generated V2-026
  challenge/verify operations and the resulting one-use proof bound to action,
  capability, tenant/store/outlet, target hash, and expected version. Proofs
  are expiry/replay checked, redacted, and never durably browser-cached.
- Before route data or challenge creation, the UI calls generated
  `getAuthSessionContext` with a fresh idempotency key,
  `client_surface=operator_web`, and the approved current opaque
  `device_binding_proof`.
  Cookie mode and generated-client `authToken` mode are mutually exclusive;
  cross-origin cookies are included only for the exact deployment-approved API
  origin and matching credentialed CORS configuration. Missing/unsafe session
  evidence fails closed before import calls.
- The browser does not infer success, fake progress, or persist product state
  locally. Raw uploads, prompts, provider responses, real signed transfer
  fields, step-up proof material, signed URLs, secrets, and unnecessary
  sensitive rows never enter unrelated Zapna API requests, logs, DOM,
  screenshots, fixtures, analytics, caches, or evidence. Synthetic sentinels
  are allowed only in redaction tests. The real Blob/target/fields exist only
  in the generated create-upload response closure and approved transfer; proof
  material exists only in its owning generated V2-026 request closure.
- No V2-048 feature flags/kill switches/rollout SDKs; no V2-024 Plan 12B
  cutover; no full V2-013 dashboard or production deployment.
- Any upstream review that is not approved, any generated-client drift or
  route mismatch, or any missing worker evidence is a prerequisite blocker,
  not a reason to weaken the boundary.

## Plan files

- `V2-013-01-import-control-room-adapters.md`
- `V2-013-02-import-control-room-ui.md`
- `V2-013-03-import-control-room-review-and-walkthrough.md`
- `V2-013-04-import-control-room-contract-compatibility.md`
- `V2-013-05-import-control-room-action-contract-constructibility.md`
- `V2-013-06-import-control-room-action-contract-review.md`
- `V2-013-07-device-binding-host-compatibility.md`
- `V2-013-08-operator-import-host-composition.md`
- `V2-013-09-operator-import-host-composition-execution.md`
- `V2-013-10-operator-import-host-composition-review.md`
- `V2-013-11-operator-host-retry-safe-connection-completion.md`
- `V2-013-12-operator-host-retry-safe-connection-review.md`
- `V2-013-22-retained-import-host-recovery.md`
- `V2-013-22-retained-import-host-recovery.execution-capsule.json`
- `V2-013-23-retained-import-host-final-evidence.md`
- `V2-013-28-scalable-onboarding-decision-integration.md`
- `V2-013-28-scalable-onboarding-decision-integration.execution-capsule.json`
- `V2-013-29-scalable-onboarding-dashboard-and-e2e.md`
- `V2-013-29-scalable-onboarding-dashboard-and-e2e.execution-capsule.json`
- `V2-013-02-import-control-room-ui.execution-capsule.json`
