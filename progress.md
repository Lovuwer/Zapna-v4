# Zapna Phase 1 End-To-End Mission Progress

Last updated: 2026-08-12 21:06 IST
Update cadence: append a fresh evidence-based checkpoint at least once per
hour while implementation is active.

## Current Candidate And Journey

- Current checked-in repository head:
  `f7401a1292ce3c06e8847f01b90d40fbf034f78e`
- Branch: `main`
- The anti-loop journey enforcement was repaired and independently approved in
  `f7401a12`. Candidate identity now binds the deployable-runtime tree plus
  artifact/client/migration/configuration inputs; dirty runtime files are
  rejected. Verification-only descendants can continue without a runtime
  rebuild only when the runtime digest is byte-identical and a fresh durable
  state/identifier checkpoint matches the recorded checkpoint. Stages now have
  ordered resumable checks with exact next commands, and repair budgets apply
  per distinct failure fingerprint. Focused evidence: execution capsules
  `42/42`, affected-change `11/11`, repository routing `38/38`, context corpus
  `30/30`, and independent rereview `APPROVE_SLICE_SCOPE`.
- `phase1-pilot-golden-v4` remains immutable stopped history. The next action is
  to start a clean successor journey from `f7401a12` in a disposable worktree,
  restart and retain the cloud worker, prove the candidate/runtime bindings,
  and rerun the corrected MSG91 fixture check before advancing.
- Prior retained-stack candidate:
  `e29c446804fc0d2d6a8945318735e709e033ae42`.
- The repository now has one executable 16-stage candidate-bound definition:
  `phase1-pilot-golden.v1.json`. It covers runtime binding through the same
  customer's final delivered status and retains every server-issued identity.
- Golden journey `phase1-pilot-golden-v1` stopped at `candidate-runtime` with a
  recorded migration-authority gap and remains immutable historical evidence.
  That authority gap is now resolved. Fresh journey
  `phase1-pilot-golden-v2` was bound to candidate
  `e29c446804fc0d2d6a8945318735e709e033ae42`: migration 026 applies after the
  accepted authority cutover, exact head-026 relation inventory is bound, the
  authority command passes on a clean database, and the candidate image exposes
  readable migrations to its non-root runtime. No pilot product state has been
  written. Its clean candidate database is at head 026 with pre- and post-
  migration authority evidence. That run remains immutable historical evidence
  for the now-superseded direct-SendOTP/DLT blocker.
- Fresh journey `phase1-pilot-golden-v4` stopped at `candidate-runtime` after
  exhausting its two repair batches on source candidate `68dde55d`. The Google
  server key and MSG91 AuthKey exist in Secret Manager, the default unbranded
  MSG91 OTP Widget is subscribed, and a real provider send was accepted.
  Migrations 027 through 029 and the provider-reference round trip passed in
  cloud job `job-20260812T135300917Z-75ff5496`. The remaining failure was a
  test-only fixture key containing the deliberately forbidden token `otp`; it
  was corrected in `8106c029`, but candidate rebinding is forbidden by the
  journey repair ceiling. The journey is not green and cannot resume without
  an explicit intervention that starts a fresh candidate-bound journey.
- Historical import journey `operator-import-scope-pilot-v6` remains `STALLED`
  at `mapping-profile`; it must not be retried or represented as current proof.
- Historical owner-bootstrap journey:
  `owner-bootstrap-pilot-v14` reached `VERTICAL_SLICE_GREEN` at
  `cc7781d5e2b431a56d7fd1f35bbf7a4d5e189022`, but is stale for current HEAD and
  must not be presented as current-candidate proof.

## Requirement Status

| Journey requirement | Status | Current evidence |
|---|---|---|
| Invite pilot supermarket | PARTIAL | Historical green receipt exists; current candidate proof is stale. |
| Configure store/outlet | COMPONENT_COMPLETE | Candidate `5ccbadfedae288232d8cdc2f864ef2dc73f02a9b` adds the generated-client operator settings surface over the authenticated server workspace, existing serviceability policy, and commercial configuration. It configures an outlet pin/radius and exact integer-paise checkout pricing with resource-bound fresh step-up. Twenty-nine focused tests, strict TypeScript, Core serviceability tests, and the optimized Next build pass. Live current-candidate setup remains `NOT_PROVEN`. |
| Upload real workbook | COMPONENT_COMPLETE | Import v6 completed `upload` on current HEAD. |
| Scan workbook | COMPONENT_COMPLETE | Import v6 completed `scan` on current HEAD. |
| Parse and stage | COMPONENT_COMPLETE | Import v6 completed `parse-stage` on current HEAD. |
| Start mapping run | COMPONENT_COMPLETE | Import v6 completed `mapping-run` on current HEAD. |
| Create server mapping profile | BLOCKED_EDGE | First unresolved edge; sanitized product failure owned by `core.auth-step-up`. |
| Review, approve, and publish | NOT_PROVEN | Ordered stages have not executed on the current candidate. |
| Attach safe product images | COMPONENT_COMPLETE | The Core operation binds only a V2-029-ready product-image upload to an existing V2-024 listing inside the tenant transaction. The generated client and protected `/operator/catalog` surface now perform real product-image upload, finalize, safety polling, and server-issued listing attachment. Active import intent remains nonorderable while image-pending and becomes orderable only after safe attachment; hidden import intent stays hidden. Live same-product proof remains `NOT_PROVEN`. |
| Customer-visible catalogue | COMPONENT_COMPLETE | Candidate `270d16ab5b604ad446668cd65ef496cb8d487b73` wires the adopted donor Home/category/search/PDP surfaces to generated V2-024/V2-069 reads. Customer responses now carry only V2-029-approved image variants and server-authored INR display values. Typechecks, focused Go/TS tests, API drift, and a 2,454-module Android export pass. Changed-file verification correctly requires a candidate-bound cross-boundary receipt, so live customer visibility remains `NOT_PROVEN`. |
| Customer OTP/address/browse/PDP/cart | PARTIAL | All 28 donor routes are accounted for. Active OTP UI now uses native Kratos code registration/login, creates a server-owned Zapna customer/device binding, resolves session context, and stores its proof in OS-backed secure storage. Focused tests and typechecks pass. PostgreSQL OTP/session proof is stopped after two repairs at the exact `auth_actor_identity` read-ACL seam; Android proof remains pending. Persisted server-cart replace/read is cloud-proven on candidate `638a37a0ae7958f3fcef65c3216173eca91f3b8b`; donor cart wiring now consumes that generated client. The new address/serviceability component is locally green, but its cloud migration proof is stopped at cross-owner V2-026 trigger authority after candidates `3d2b1f5b1c8512ed6d40b9e48783fc491f183cfc` and `e1022823893e134723460252c96cb1c33cb702cc`; Google provider, browse/PDP, and cross-app proof remain incomplete. |
| COD admission/operator/picker/rider/customer status | COMPONENT_COMPLETE | Immutable candidate `a9168cb3865078deba9631390ebdf1781c826f47` passed the real-PostgreSQL atomic-admission integration. Protected customer order-admission and cart HTTP/OpenAPI/generated-client boundaries pass focused local tests. Candidate `16013e798523111eaba56e29ec10836a1baf645f` adds the read-only protected operator order board over the same persisted order projection. Candidate `26f85b441e65032f776e92760f13d9ccd4107f43` adds the persisted checkout preview/window-selection component and focused regressions, but its candidate-bound journey stopped before PostgreSQL proof. Candidate `33062bac1eb05aaeaa77fa339ee6bc45c21e8691` replaces the donor demo order seed/timer with authenticated polling of the shared persisted projection and server-authored money/address/window facts. Donor checkout submission, live propagation, and cross-app proof remain incomplete. |

## Historical Stopped Edge

```text
stage: mapping-profile
failure class: product
owner: core.auth-step-up
failure fingerprint: 3b74e03250367d3cff9b22c8503294d8e0ad992f32f0a8c43966c24cd7bd12bb
narrow repair recorded by journey:
  Diagnose the proof-verification audit transaction using sanitized fields,
  repair only that audit seam, and resume the same profile.
stop reason: repair_attempt_limit
```

The stopped import journey forbids another retry, reset, repair, or replacement
plan for this edge. The new golden journey begins at the independent
candidate-runtime boundary and does not inherit historical success claims.

## 12:07 IST Checkpoint

- Added and tested one golden journey definition with 16 ordered stages:
  candidate runtime, owner bootstrap, outlet configuration, staff provisioning,
  workbook import/publish, image visibility, customer authentication/address/
  shopping/COD admission, operator observation, picker fulfilment, rider
  delivery, and customer final status.
- Removed the donor login bypass from the canonical customer application. Expo
  Go now shows only real phone login, and the following screen accepts an
  editable `+91` phone number.
- Aligned customer, picker, and rider applications to Expo SDK 54. All three
  strict typechecks, Expo dependency checks, focused route/runtime tests, and
  Android exports pass. Expo Go 54.0.8 is running on `zapna_pixel` through Agent
  Device.
- Confirmed that repository component success is not live-product success:
  the retained cloud VM is running an old Core image and no Kratos container.
  This is now the first boundary to repair on the golden candidate.

## 13:07 IST Checkpoint

- Started `phase1-pilot-golden-v1` with the real workbook
  `C:\Users\Joel\Downloads\ITEMS NEW.xlsx` recorded by sanitized reference,
  byte size, and SHA-256. The journey has no completed product stage yet.
- Made the three mobile apps candidate-configurable instead of hardcoding their
  runtime endpoint. Customer HTTP remains restricted to localhost and the
  Android emulator alias; focused configuration/security tests and typechecks
  pass.
- Built exact candidate image `zapna/phase1-core:4d48e43a` on the retained
  worker. Worker receipt `job-20260812T072121438Z-52c078bf` passed.
- Diagnosed and fixed two reproducible packaging/authority defects: the image
  now content-binds executable modes for migration entrypoints, and migration
  authority accepts the additive route-registry head `202608100019`. Focused
  authority tests and the V2-029 image/security gate pass.
- Proved the older retained DB is privilege-drifted rather than weakening the
  authority contract or issuing a manual database grant. Its volume is
  preserved. A clean isolated Postgres deployment was started, but its first
  init attempt failed before schema/product state because remote source and app
  secret files were mode `0600`. The next action is the content-bound
  deployment-material retry, then official baseline → authority → migration.

## 13:54 IST Checkpoint

- Closed the recorded `database.migration-authority` gap without granting
  manual privileges or mutating the retained drifted database. Migration 026 no
  longer asks the migrator to assume the application-owned `store` relation;
  its outlet lookup uses the existing store/outlet foreign-key boundary.
- Bound authority head `202608110026` to exact clean-database relation digest
  `287bd5c15bbdd076ac34faf0f1676593873d44acc72640002f292820a0943108`.
  Candidate-bound authority job `job-20260812T080009731Z-f6284db9` passed.
- Added a focused staged upgrade regression from migration 025 through 026.
  Cloud job `job-20260812T082301281Z-e8618279` passed against a disposable
  PostgreSQL authority cluster with the repository connection-boundary HBA.
- Made the candidate image own Core source/migrations as uid/gid 1000, and
  added a blocking security-gate regression. Candidate image
  `zapna/phase1-core:6ce88fb3` built successfully; non-root migration
  readability job `job-20260812T081018448Z-6f57e51c` passed.
- Historical golden v1 remains stopped. A fresh golden journey must now bind
  immutable candidate `6ce88fb3286971d2a63167cbaa1048e030b75e31` before any
  product stage resumes.

## 14:12 IST Checkpoint

- Started fresh candidate-bound journey `phase1-pilot-golden-v2`; historical
  v1 remains untouched. The real workbook reference, byte size, and SHA-256 are
  retained, and no pilot product row has been written.
- Candidate `e29c446804fc0d2d6a8945318735e709e033ae42` makes the migration
  launcher's content-bound migration directory deterministic. Its focused
  custody regression passes.
- Clean runtime job `job-20260812T083826732Z-6eb4ec45` prepared the legacy
  baseline, established migration authority, migrated through
  `202608110026`, and re-attested the exact current head on the same untouched
  candidate database.
- Candidate runtime is now `EXTERNAL_BLOCKED` before product actions. The
  configured GCP project exposes only the unrelated operator-import platform
  key; local environment and retained provider files contain no MSG91 or Google
  provider credential. Real provider credentials and approved pilot phone
  numbers are required to start Kratos/Core and continue the same candidate.

## 15:45 IST Checkpoint

- Enabled Google Places API (New) and Geocoding API in the configured billing
  project. Created a dedicated server key restricted to exactly those two APIs
  and stored it as Secret Manager secret
  `zapna-phase1-google-server-key`. The first CLI-created value was revoked
  immediately because the CLI unexpectedly rendered it; it is not used.
- Browser inspection of the logged-in MSG91 account proved the remaining
  external dependency precisely: the SendOTP template table has no records,
  the Sender ID selector has no configured sender, and the account still shows
  an incomplete KYC banner. Creating an Indian sender requires a truthful
  PE-TM/DLT registration, and creating the OTP template requires the approved
  DLT template ID. These values cannot be inferred or fabricated.
- The existing AuthKey page is additionally protected by mobile verification.
  Chrome now has the approved pilot number entered at the real `Mobile
  Verification` prompt. MSG91 requires its hCaptcha to be completed by the
  human account owner before `Send OTP` can proceed; no OTP has been sent.
- Therefore the first golden-journey edge remains `candidate-runtime`, but its
  missing evidence is narrowed to MSG91 KYC/DLT sender/template completion and
  AuthKey retrieval. Google provider configuration is no longer missing.
- Independently audited the canonical customer address journey while that edge
  is stopped. The active map route already uses `react-native-maps`, the
  server-mediated Google autocomplete/place-details/reverse-geocode contract,
  and server-authoritative address/serviceability confirmation; the donor SVG
  and fake geocoder have no active route import. Closed the remaining build
  seam by binding `GOOGLE_MAPS_ANDROID_API_KEY` only to Expo's standalone
  Android Maps configuration, never runtime `extra`. The config regression,
  three customer-location transport tests, strict TypeScript, Expo SDK 54
  adoption test, and the 13-check Expo gate pass. Expo Go remains keyless as
  supported by SDK 54.
- Agent Device then opened the SDK 54 project on `zapna pixel` at the adopted
  map route and verified the native accessibility surface `Google Map` plus
  the donor `Go back`, address-search, and current-location controls. This is
  bounded component proof only: the real reverse-geocoded place card cannot
  resolve until the stopped MSG91-backed runtime is available, so no address
  journey or serviceability success is claimed.

## 16:05 IST Checkpoint

- Agent Device opened both the picker and rider Expo SDK 54 projects through
  Expo Go on `zapna pixel`. Each reached its real phone-authentication surface,
  not a fixture or demo screen.
- Entering the approved pilot number enabled each app's `Send verification
  code` action. No OTP was sent while MSG91 remains unconfigured, so no staff
  authentication, task claim, order state, or cross-app success is claimed.
- The rider's first cold launch initially showed Expo Go's remote-update
  download error. Warming the local Metro Android bundle produced HTTP 200 and
  a 6,533,367-byte bundle; one reload then reached the real rider login. This
  is recorded as an environment warm-up, not a product repair.
- Picker strict TypeScript, 11 focused tests, and the 13-check Expo gate pass.
  Rider strict TypeScript, 12 focused tests, and the same 13-check Expo gate
  pass. Expo-generated local metadata was removed or restored without changing
  either application.
- This deliberately replaces the historical stopped native-APK packaging path
  only for Expo Go launch evidence. It does not replace the candidate-bound
  picker/rider fulfilment stages of the golden cross-app journey.

## 17:45 IST Checkpoint

- The MSG91 account-owner mobile verification is complete and the existing
  active AuthKey was recovered. Its raw value was never written to the
  repository, logs, or progress evidence. It is stored as enabled version 1 of
  GCP Secret Manager secret `zapna-phase1-msg91-auth-key`, and the sensitive
  clipboard value was replaced.
- The logged-in MSG91 account still has zero SendOTP templates and zero Sender
  IDs. Its real creation flow requires an Indian destination, an approved
  Sender ID/header, truthful confirmation that the PE-TM chain is registered
  on the DLT portal, an approved DLT Template ID, and matching OTP content.
  These legal/provider authorities cannot be inferred or fabricated.
- Core deliberately requires the complete MSG91 base URL/AuthKey/template-ID
  triplet when owner signup is enabled. The AuthKey was therefore not injected
  alone into a candidate runtime: a partial binding would make startup fail
  without making OTP functional.
- The Chrome tab is left at MSG91's `Add Sender ID Details` prompt for the
  account owner. The current golden journey remains externally blocked at
  `candidate-runtime` until PE-TM/DLT registration, Sender ID, and SendOTP
  template approval exist.
- A bounded downstream audit also confirmed why donor checkout cannot yet be
  called complete: the persisted checkout-window/quote service exists in
  `orderroot`, and `admitCustomerOrder` exists in the generated contract, but
  the quote/window service is not exposed through current OpenAPI. No parallel
  route or out-of-order repair was introduced while the golden journey is
  stopped.

## 18:20 IST Checkpoint

- The MSG91 OTP Widget free plan is subscribed. The Phase 1 widget remains
  default and unbranded: India-only, SMS-only, six digits, two resends after
  30 seconds, no demo bypass, no provider-side user lookup, no webhook, no
  invisible OTP, and no captcha. Its integration mode is now web/server rather
  than mobile-SDK-only because Zapna preserves its own native OTP UI and Core
  owns the provider call.
- One real provider send to the approved pilot phone succeeded and returned an
  opaque request reference. No phone, OTP, AuthKey, provider payload, or raw
  reference is present in repository evidence.
- Started fresh journey `phase1-pilot-golden-v3` at `candidate-runtime`. The
  prior v2 journey remains immutable and is not reused as current proof.
- The in-progress Core repair replaces the direct template-ID SendOTP contract
  with MSG91 Widget send, OTP verification, access-token verification, and an
  exact normalized-phone match. The existing native OTP screen and public
  owner-signup contract are unchanged.
- A forward migration adds only the private opaque widget `reqId` required for
  provider verification; its digest remains alongside it, and the raw reference
  is constrained, tenant/platform scoped, never logged, and never returned to
  the app. Focused MSG91, owner-onboarding, and runtime-configuration tests
  pass locally. Real PostgreSQL upgrade proof and the live verify receipt are
  still pending, so this edge is not green.

## 18:50 IST Checkpoint

- Committed the default MSG91 Widget transport as candidate `f3f519b5`, then
  reproduced one real PostgreSQL defect in migration 027: PostgreSQL rejects a
  `{1,256}` repetition bound. The repair separates the 256-character length
  constraint from the allowed-character regex and is committed in candidate
  `b0660b37`.
- Cloud jobs first proved two fixture failures without changing product code:
  vanilla PostgreSQL did not enforce the repository's sibling-database
  connection boundary, and a retained shared fixture contained multiple active
  application roles. A final-postmaster diagnostic then removed a transient
  init-server readiness race.
- Durable cloud job `job-20260812T131701232Z-1fed31a0` passed on immutable
  candidate `b0660b37`. It upgraded a clean accepted authority fixture from
  migration 026 through 027, persisted the private opaque widget request
  reference and its digest, and read the same constrained value through the
  runtime store. One test passed; no product state, phone, OTP, provider
  payload, or credential was recorded.
- Focused MSG91 client, owner-onboarding binding, runtime configuration,
  documentation, and capability-catalog checks remain green. This establishes
  the provider adapter as component-complete only. Candidate-runtime still
  requires the full retained stack and a real send/verify receipt before the
  golden journey can advance.

## 19:29 IST Checkpoint

- Independent review confirmed that redirects no longer forward the MSG91
  AuthKey or phone/OTP body and that concurrent retries dispatch at most one
  provider request. It also found one real ambiguity seam: a provider success
  followed by persistence failure could strand the only owner invitation.
- Candidate `68dde55d` repairs that seam without a second live OTP. A fresh
  idempotency key may rearm the same invitation only after the old challenge
  expires; the invitation must still be pending and unexpired, and the recovery
  writes a durable sanitized receipt. Migration 028 refuses rollback while
  dispatch claims exist. Focused MSG91 and owner-onboarding tests pass.
- Cloud job `job-20260812T135300917Z-75ff5496` applied migrations 027, 028,
  and 029 and passed the provider-reference/concurrent-dispatch regression.
  The recovery regression stopped before product execution because its test
  idempotency key contained the sensitive-token substring `otp`, which the
  repository correctly rejects.
- The two invalid fixture keys were corrected in test-only commit `8106c029`.
  The repository nevertheless treats test source as candidate-changing
  evidence. `phase1-pilot-golden-v4` is therefore `STALLED` at its enforced
  two-repair ceiling. No third repair, cloud rerun, retained-runtime deploy, or
  OTP verification was attempted. Resumption requires an explicit fresh
  journey bound to `8106c029`; all prior evidence remains historical.

## Current Independent Work

Phase 1 picker/rider staff provisioning is component-complete around the
database authority seam: the real Kratos adapter, private sanitized command,
exact capability provisioning, replay protection, rollback tests, and focused
Go tests pass. Migrations `020` through `025` now apply on the real PostgreSQL
authority fixture, proving the prior V2-014 trigger defect is removed.

The first live staff-provisioning query remains stopped after two candidate
repairs. Candidate `08ad397a93aad2b6875e241606b5500447edca07` fails migration
`026` because the migration role cannot transfer the two narrow catalog
availability helpers to dynamically discovered per-fixture relation owners
(`must be able to SET ROLE`, SQLSTATE `42501`; cloud job
`job-20260811T185400297Z-dcc9fd7e`). Do not attempt another privilege patch
without a deliberate database-authority redesign. Continue an independent
operator/picker/rider application seam while retaining this exact evidence.

The picker application is now a real Expo surface rather than a null shell:
it performs Kratos phone-code authentication, enrolls a secure picker device,
loads server-owned tasks, and sends idempotent claim, picked/unavailable, and
pack actions through generated clients. Focused tests, strict TypeScript, API
lint, Metro resolver tests, and Android JS export pass on candidate
`9030030e76619ac846500fef3b51fcd779994ce5`.

The candidate-bound `phase1-picker-app-pilot-v1` journey is stopped at
`picker-app-launch` after its second repair attempt. The first native APK build
installed the required Android SDK artifacts but then failed all three CMake
consumers (`expo-updates`, `react-native-screens`, and
`react-native-worklets`) with Ninja `build.ninja still dirty after 100 tries`.
No APK was produced, so Agent Device launch has not been claimed. Further
picker packaging repair is forbidden until a deliberate native-build
intervention changes that condition.

The rider app is component-complete on source candidate
`b168bbf8b8f28724d2e5e170bae415056c8d4269`: it authenticates through Kratos,
enrolls the exact rider device/capability context, reads real delivery tasks,
and submits claim, pickup, out-for-delivery, exact COD, delivered, and
allowlisted failure actions. After pickup it exposes only the server-returned
safe address fields to Google Maps. Twelve focused tests, strict TypeScript,
the shared Metro resolver tests, and the 1,238-module Android export pass.
This is `COMPONENT_COMPLETE`; live rider identity and same-order proof remain
blocked by the retained staff authority seam and are not claimed.

The operator dashboard now has a protected, read-only Orders route on source
candidate `16013e798523111eaba56e29ec10836a1baf645f`. It requires the exact
`operator.order.read` capability, reads `GET /v1/operator/orders` through the
generated client with a transient device proof, and renders only server-owned
order, line, picker, rider, COD, version, and timestamp facts. It exposes no
claim, assignment, picking, packing, collection, or delivery mutation.
Twenty-four focused tests, strict TypeScript, and the optimized Next production
build pass. This remains `COMPONENT_COMPLETE`; a live same-order dashboard
observation has not yet been claimed.

The operator dashboard also has a protected Store Settings route on candidate
`5ccbadfedae288232d8cdc2f864ef2dc73f02a9b`. It derives the one store/outlet
from the authenticated server workspace, configures the existing Core-owned
serviceability radius, reads current checkout pricing, and activates new
integer-paise pricing only after a resource/version-bound fresh step-up.
Twenty-nine focused tests, strict TypeScript, the Core serviceability suite,
and the optimized Next production build pass. This is component proof only;
the current candidate has not yet configured the live retained supermarket.

The safe-image component is complete in the current worktree. Imported rows
retain their publication intent but remain nonorderable until V2-029 reports a
clean, processed product image. `/operator/catalog` reads the server-owned
catalogue, transfers a real JPEG/PNG/WebP through the existing presigned upload
boundary, waits for durable safety readiness, and attaches the server-issued
upload to the exact listing/version. Terminal listing states expose no fake
action. Focused Core/API tests, the complete 91-test dashboard suite, strict
TypeScript, generated-client drift, module-catalog validation, upload-safety
tests, and the optimized Next build pass. This is component evidence only; the
stopped import journey has not reached the same-product customer read.

The persisted checkout preview/window-selection component is now present on
candidate `26f85b441e65032f776e92760f13d9ccd4107f43`, with focused local unit
tests passing. Cloud job `job-20260811T202447497Z-3d4e9b3e` failed before the
checkout test because required authority environment was absent. Cloud job
`job-20260811T202736295Z-274c16ec` reached migrations but was stopped by the
already-known migration `026` owner-switch failure. A bounded fixture repair
stages the checkout proof before that unrelated stopped migration, but the
`customer-cod-checkout-pilot-v1` journey then reached `edge_time_limit`.
Accordingly there will be no retry, repair, route wiring, or review of that
edge until a deliberate intervention changes its stopped state.

The independent customer catalogue component is committed at
`270d16ab5b604ad446668cd65ef496cb8d487b73`. It preserves the adopted donor
browse/search/category/PDP UI while replacing fixture product/session
authority with existing generated-client catalogue reads and confirmed
server-owned address/session facts. V2-029 readiness now exposes only the
canonical safe listing/detail variant, and the catalogue API authors exact INR
display strings. Focused tests, typechecks, API drift, and Android export pass.

`repo:verify:changed --base 26f85b441e65032f776e92760f13d9ccd4107f43`
correctly refuses merge readiness with `JOURNEY_RECEIPT_REQUIRED` because this
candidate crosses uploads, catalogue, contracts, generated client, and customer
app boundaries. It remains `COMPONENT_COMPLETE`; it is not being called green
and cannot substitute for the stopped operator-import journey's real uploaded
product terminal assertion.

## Hourly Log

### 2026-08-12 11:58 IST

- Bound the Expo SDK 54 migration as immutable candidate
  `03db0a99ba0e04241628d0d16d52199fa9639eae`.
- Agent Device proved the adopted donor login route on `zapna_pixel`. The
  donor-only `Skip` and fake brand-login paths are now hidden; the single
  primary action preserves the donor visual language and opens the real phone
  entry route.
- The live device now reaches the editable `+91` mobile-number screen with
  Continue disabled until a valid number is entered. Focused adoption tests,
  strict TypeScript, and the updated execution capsule pass.

### 2026-08-12 11:50 IST

- Completed the user-selected Expo SDK 54 compatibility boundary for all three
  mobile apps. Expo dependency checks, strict TypeScript, focused adoption
  tests, repository Expo gates, and fresh Android exports pass for customer,
  picker, and rider.
- Installed the official Expo Go 54.0.8 build on `zapna_pixel` and launched the
  customer app through Agent Device at the live Metro candidate. SDK 54 Expo
  Go now renders the adopted donor login screen without the prior runtime
  metadata redbox.
- Preserved strict update/native metadata validation for standalone builds;
  only the supported Expo Go `StoreClient` execution environment uses the
  checked-in development fallback.
- The first now-visible customer edge is donor-only authentication UI: `Skip`
  and `Log in with Zapna` remain exposed alongside the real phone path. Those
  fake/deferred entry paths must be hidden before customer OTP can be claimed.

### 2026-08-12 11:22 IST

- Switched the customer, picker, and rider mobile baseline to the
  user-selected Expo SDK 54 / React Native 0.81 / React 19.1 train so all
  three flows can run through Expo Go on `zapna_pixel`.
- Expo's own compatibility check now reports all three dependency sets up to
  date. Customer, picker, and rider strict TypeScript checks pass.
- Repaired three SDK-compatibility seams in adopted donor code: the navigation
  focus hook now comes from React Navigation, style spreads use
  `absoluteFillObject`, and all apps declare their SecureStore config plugin.
- The first customer SDK 54 bundle exposed an optional React Compiler
  monorepo-resolution failure. React Compiler is not required by Phase 1 and is
  now disabled while typed routes remain enabled. Fresh Android bundle and
  Expo Go device proof are still in progress; no launch claim is made yet.
- The prior SDK 56 native build was deliberately stopped after the goal
  changed. Its environment-only SDK lookup failure and later host-memory crash
  are not being retried or reported as product defects.

### 2026-08-12 10:46 IST

- Finished Core, OpenAPI, generated-client, and operator-dashboard wiring for
  the safe primary-image boundary without changing the stopped import edge.
- `/operator/catalog` now discovers server-issued imported listing IDs and
  versions, uploads a real product image, waits for V2-029 clean/complete
  readiness, and attaches it transactionally; no manual IDs or local success
  state are accepted.
- The full operator suite passes (91 tests), as do focused catalogue,
  catalog-import, upload-safety, HTTP/API tests, strict TypeScript, API drift,
  catalog validation, docs, capsule readiness, and the production Next build.
- This remains `COMPONENT_COMPLETE`: no customer-visible or vertical-green
  claim is made while the existing import journey is stopped at mapping
  profile.

### 2026-08-12 10:18 IST

- Started the independent catalogue-image seam because the stopped import,
  checkout, auth, staff, address, and native picker journeys cannot be retried.
- Repaired import publication semantics: an active row with no approved image
  is now persisted as published intent but remains nonorderable and
  image-pending, matching V2-025/V2-066.
- Added the Core primary-image attachment operation over the existing V2-029
  readiness resolver. A ready attachment activates only published intent;
  deliberately hidden listings stay nonorderable.
- Four public HTTP-boundary image regressions and the focused import regression
  pass. Core route/OpenAPI/server packages compile; route/client/dashboard
  wiring and current-candidate vertical proof are still in progress.

### 2026-08-12 09:48 IST

- Committed operator store-settings candidate
  `5ccbadfedae288232d8cdc2f864ef2dc73f02a9b`.
- Added `/operator/settings` over the authenticated workspace, existing
  serviceability policy route, and commercial configuration routes.
- Outlet coordinates/radius are submitted to Core with optimistic versioning;
  pricing is converted deterministically from INR input to integer paise and
  requires the existing resource-bound fresh step-up flow.
- Twenty-nine focused tests, strict TypeScript, Core serviceability tests, and
  the optimized Next build pass. Live same-candidate setup remains unproven.

### 2026-08-12 09:31 IST

- Committed customer order-projection candidate
  `33062bac1eb05aaeaa77fa339ee6bc45c21e8691`.
- Removed the device-minted order book, anonymous order seed, one-minute fake
  lifecycle clock, and demo-rider copy from the adopted donor screens.
- The account and tracking screens now poll the authenticated
  `GET /v1/customer/orders` projection and render the same server-issued order,
  line, picker, rider, COD, address, window, and status facts as the other apps.
- Added API-boundary INR display fields and admitted/store facts; focused Go,
  OpenAPI, TS/Bun, adoption, client drift, and 2,453-module Android export
  checks pass. This remains component proof until the same real order is seen
  across all apps.

### 2026-08-12 09:16 IST

- Committed immutable customer-catalogue candidate
  `270d16ab5b604ad446668cd65ef496cb8d487b73`.
- Removed donor fixture authority from Home, categories, search, session
  composition, and PDP refresh while preserving the existing screen layouts.
- Added safe approved product-image references and exact server-authored INR
  strings to the catalogue contract and regenerated the TypeScript client.
- Fresh evidence: 3 catalogue-adapter tests, 6 adoption tests, focused upload,
  catalogue, and OpenAPI Go tests, both TypeScript checks, API drift, and the
  Android Expo export pass.
- Changed-file verification requires the real cross-boundary journey receipt;
  no vertical-green or Agent Device claim was made.

### 2026-08-12 08:43 IST

- Advanced `main` to immutable checkout source candidate
  `26f85b441e65032f776e92760f13d9ccd4107f43`.
- Added persisted checkout preview/window-selection component logic and local
  regressions; no PostgreSQL or Android completion claim is being made.
- Recorded the exact two cloud failures and the checkout journey time stop.
- Switched to the independent customer catalogue/PDP integration seam rather
  than violating any stopped-edge rule.

### 2026-08-12 01:35 IST

- Added `/operator/orders` and made dashboard navigation route-aware.
- Added the exact generated-client `GET /v1/operator/orders` facade, protected
  by the transient device-binding proof and cookie/bearer transport boundary.
- The order board renders persisted server IDs and fulfillment/COD facts,
  distinguishes empty from dependency failure, and deliberately contains no
  operator fulfillment controls.
- Focused regression result: 24/24 tests passed; strict TypeScript and the
  optimized Next production build passed. Source candidate:
  `16013e798523111eaba56e29ec10836a1baf645f`.
- This is component proof only. The cross-app journey remains incomplete and
  no live operator observation has been claimed.

### 2026-08-12 01:12 IST

- Implemented the Phase 1 picker app against the real Kratos/session/device
  and fulfillment contracts; no fixture task list or fake action success was
  introduced.
- Added the reusable Metro TypeScript-ESM resolver used by both picker and
  customer apps. Picker Android export now bundles 1,238 modules successfully.
- Rebound and preflighted the picker journey on immutable candidate
  `9030030e76619ac846500fef3b51fcd779994ce5`.
- Booted `zapna_pixel` and attached an Agent Device session successfully.
- The first installable Android build did not produce an APK: three native
  CMake modules exhausted Ninja manifest regeneration. The exact failure is
  recorded as the current picker launch edge and the journey is `STALLED`
  under `repair_attempt_limit`; no blind Gradle retry was made.
- The main cross-app journey remains incomplete. Import mapping, staff database
  authority, and picker native packaging are independently stopped with exact
  evidence rather than being reported as finished.
- Completed the independent rider application surface on immutable candidate
  `b168bbf8b8f28724d2e5e170bae415056c8d4269`. The UI consumes only real
  generated-client delivery projections/actions, opens Google Maps from the
  post-pickup server address, and passes 12 tests, strict TypeScript, and a
  1,238-module Android export. No live delivery completion is claimed.

### 2026-08-12 00:25 IST

- Added the real Kratos staff identity adapter and private Phase 1 staff
  provisioning command. Sensitive phone/name/secret inputs are environment
  only; command output is sanitized.
- Added real-PostgreSQL integration coverage for exact picker/rider capability
  grants, exact replay versus mismatch, unknown outlet rejection, and audit
  rollback. Focused package and command tests pass.
- Built and remotely exercised immutable candidates through
  `08ad397a93aad2b6875e241606b5500447edca07`.
- Confirmed migrations `020` through `025` apply on the retained PostgreSQL 16
  authority fixture. The former V2-014 cross-owner trigger failure is no
  longer present.
- Recorded the staff database authority seam as stopped after its second
  product repair. The latest exact failure is the migration role's inability
  to assume dynamically discovered catalog relation-owner roles; no further
  blind ACL repair will be attempted.
- Next independent work: wire one real operator/picker/rider application edge
  against the existing fulfillment APIs so progress continues without
  disturbing the stopped database authority seam.

### 2026-08-10 19:51 IST

- Inspected current HEAD, dirty worktree, existing journey receipts, and the
  donor adoption contract.
- Confirmed import v6 has current-candidate evidence through `mapping-run`.
- Confirmed the exact first broken edge is stopped at `mapping-profile`; no
  retry was attempted.
- Confirmed owner bootstrap is historically green but stale for current HEAD.
- Selected customer-app adoption as the next independent, high-leverage work
  while the import edge is stopped.

### 2026-08-10 21:54 IST

- Imported the donor `app`, `src`, visual assets, and styling into
  `apps/customer-app` without importing its fixture server.
- Preserved Reorder, Wishlist, and notification-permission source outside the
  Expo route tree because those features are deferred for Phase 1.
- Added an exact 28-route adoption manifest and regressions; all four route
  accounting/hidden-route tests pass.
- Replaced the old null root with the donor route tree, retained the canonical
  runtime bootstrap, removed fake seeded-order hydration, and made guest skip
  insufficient for authenticated access.
- Installed the Expo SDK 56 dependency graph. The first compiler run exposed
  an obsolete local `react-native` declaration shim and a duplicate navigation
  package; both were removed. The workspace dependency relink for that repair
  is still running, so no build-complete claim is made.

### 2026-08-11 19:17 IST

- Localized the donor presentation, address, order, and offer contracts inside
  `apps/customer-app`; the donor fixture server was not imported.
- Confirmed from the generated current OpenAPI that the real customer surface
  presently exposes catalog category/listing/detail reads, but the required
  serviceability, address, server-cart, window, order-admission, fulfilment,
  and final-status operations are still missing boundaries.
- Verified the official pinned `react-native@0.85.3` artifact contains the
  legacy declaration surface omitted by the damaged isolated install. A fresh
  workspace-local dependency store rebuild is running; no compiler or runtime
  success is claimed until it completes and the focused checks pass.
- The operator-import journey remains stopped at the same recorded
  `mapping-profile` edge. No prohibited retry or replacement journey was
  attempted.

### 2026-08-11 19:28 IST

- Rebuilt the isolated Expo dependency runtime from a fresh workspace-local
  package store and restored the complete official React Native 0.85.3
  package. This removed false compiler failures caused by truncated package
  declarations.
- Modernized the adopted source for SDK 56 without changing the design:
  Reanimated style boundaries now use their real animated type, deprecated
  absolute-fill aliases were replaced, and obsolete StatusBar background
  props were removed.
- `apps/customer-app` now passes strict TypeScript, all four donor-route
  adoption/deferred-route tests, and `git diff --check`.
- Android export advanced through 2,422 Metro modules. Two bounded repairs
  fixed the missing NativeWind runtime dependency and app-local TypeScript
  import specifiers. The next recorded edge is Metro resolving the generated
  workspace API client's Node-style `.js` source specifiers. The build seam has
  reached its two-repair stop, so no third rebuild/repair is attempted without
  a concrete packaging intervention.
- Generated-contract inspection confirms the pilot still lacks real customer
  address/serviceability/cart/window/order/fulfilment operations. The next
  independent implementation work is the existing OTP/session client seam;
  no screen is marked connected merely because it compiles.

### 2026-08-11 20:02 IST

- Replaced the active customer guest/fake-OTP path with native Kratos code
  registration/login backed by the existing MSG91 courier. Successful native
  registration now creates a Kratos session, and the app stores only the
  returned opaque token in secure device storage.
- Added an idempotent V2-026 customer device-bootstrap branch to the existing
  `/v1/auth/session/device-bind` boundary. It derives the customer actor from
  the authenticated Kratos identity and uses only the server-configured pilot
  tenant; clients cannot submit actor or tenant authority.
- Added migration `202608110020`: it admits customer bootstrap only when one
  active pilot tenant exists, persists only identity/device digests, creates
  the minimal exact session-context grant, and binds one customer Android
  device transactionally with audit and idempotency completion.
- Focused auth, route-contract, generated-client, customer TypeScript, and API
  drift checks pass. The PostgreSQL integration test compiles but has not yet
  run on the authority-test worker, so customer OTP/session remains PARTIAL,
  not journey-complete.
- The operator-import journey remains stopped at the same `mapping-profile`
  edge. No retry or repair was attempted.

### 2026-08-11 20:28 IST

- Ran the owner-bootstrap plus customer-device integration against the real
  authority-test PostgreSQL fixture on immutable candidates. Owner, store, and
  outlet bootstrap passed on the same database.
- The first customer run exposed a forbidden `store` SELECT inside the new
  security-definer function. The repair now proves the server-configured tenant
  through the existing owner-bootstrap authority instead of broadening table
  privileges.
- The next run exposed the exact RLS composition seam: bootstrap evidence uses
  the platform sentinel while the outlet uses tenant scope. The second and final
  repair separates those checks and restores customer scope before mutation.
  Immutable candidate `cdb710ad1bbdac7275eb3f242a4da3d8dfe04166` is running
  as durable job `job-20260811T145814356Z-d9fbc4b8`.
- Wired the adopted customer app so successful Kratos OTP verification must
  enroll a server-derived `customer_app` device and resolve a real Zapna
  session before local sign-in succeeds. The proof is written only after
  successful context validation and is kept in OS-backed secure storage.
- New customer bootstrap/storage regressions pass 7/7; native phone-code tests,
  customer TypeScript, and generated-client TypeScript pass. No Android or
  vertical-completion claim is made yet.
- Final durable job `job-20260811T145814356Z-d9fbc4b8` proved the RLS-split
  pilot-scope repair, then failed at the next exact boundary with SQLSTATE
  `42501`: the security-definer owner can insert but cannot read
  `auth_actor_identity`. The customer-session PostgreSQL edge is now stopped
  at its two-repair limit; no third repair or retry is allowed.

### 2026-08-11 20:41 IST

- Selected persistent atomic COD admission as the next independent critical
  path while the import and customer-session edges remain stopped.
- `repo:context` classified the work protected/high-risk and required a full
  capsule. `.codex-local/order-admission/capsule.json` now passes
  `pnpm repo:spec-ready V2-068`.
- Added a failing-first schema contract and the initial expand-only
  `202608110021_v2_068_cod_order_admission.sql` implementation covering the
  server cart, immutable checkout quote, canonical order and line snapshots,
  stock commitments, immutable status events, tenant RLS, least-privilege
  runtime grants, exact paise arithmetic, and COD-only scope.
- No runtime admission, API, app, picker, rider, or vertical completion claim
  is made from this schema work. The immediate next proof is the focused
  `orderroot` schema test, followed by one atomic transaction with shared
  V2-004 idempotency.

### 2026-08-11 21:09 IST

- Completed the V2-068 persisted admission schema and transaction service:
  canonical cart/quote/order/line/commitment/event facts, immutable snapshots,
  deterministic mutable-row locks, exact integer-paise COD, shared V2-004
  idempotency, stock-account and customer projection updates, one capacity
  booking, and required audit all commit or roll back together.
- Local `orderroot` tests pass, including exact replay, key mismatch, rollback,
  schema/ACL shape, and the single atomic repository call.
- Repaired one stale cloud fixture credential/endpoint pairing before product
  execution. Candidate `e1a4e68d...` then exposed the missing bounded
  fulfilment-window setup grants. Candidate `a6b66c29...` applied that repair;
  a fixture timestamp type bug was corrected without changing production
  semantics.
- A sanitized diagnostic localized the remaining runtime `42501` to the atomic
  function's lock/write set. The final bounded repair locks only mutable stock
  rows and grants update only to the stock snapshot projection.
- Immutable candidate
  `a9168cb3865078deba9631390ebdf1781c826f47` passed durable cloud job
  `job-20260811T153830756Z-f2f08ee0`. The test proves exactly one order,
  line, commitment, status event, and window booking; stock moved from 5 to 3,
  booked capacity from 0 to 1, the cart became ordered, exact retry returned
  the original order, and mismatched reuse was rejected.
- This is `COMPONENT_COMPLETE`, not vertical completion. The next unproven
  seam is generated customer cart/checkout/order HTTP contracts and donor UI
  wiring; operator, picker, rider, and final customer status are still pending.

### 2026-08-11 21:38 IST

- Added the catalogued `core.order-root` capability and generated module
  catalog entry for V2-068 order admission.
- Exposed protected generated customer order-admission and cart read/replace
  contracts through Core. The production route resolver requires a real
  customer session, device proof, and exact leaf capabilities; it does not
  trust request-supplied actor or tenant authority.
- Added the real persisted cart service and
  `202608110022_v2_068_customer_cart_replace.sql`. It validates active
  store/outlet, current published/orderable/image-ready catalog facts, stock,
  exact cart version, product-owned idempotency, and audit before atomically
  replacing the cart.
- The first cloud candidate exposed a Goose function-body parsing boundary.
  After the single repair, immutable candidate
  `638a37a0ae7958f3fcef65c3216173eca91f3b8b` passed durable job
  `job-20260811T160140430Z-cc52569a`. The proof replaced quantity 2 with 3,
  advanced cart version 1 to 2, read the authoritative joined
  image/catalog/stock snapshot, and returned the original result on exact
  replay.
- Focused orderroot/API/httpserver/Core tests, generated-client drift, and
  catalog validation pass. This remains `COMPONENT_COMPLETE`; the immediate
  seam is the donor cart adapter and COD checkout contract, with no Android or
  cross-app completion claim.

### 2026-08-11 22:15 IST

- Replaced the donor cart fixture transport with the generated Core cart
  client. The existing cart UI now consumes server-issued store/outlet scope,
  authoritative listing/stock snapshots, server-authored INR strings, and
  persisted cart versions. It stays visibly unavailable until a real
  serviceability decision supplies that scope.
- Added per-request device-binding proof forwarding to the shared generated
  client and retained the proof only in the native secure-auth boundary.
- Added the new catalogued `core.serviceability` boundary: authenticated owner
  radius configuration for the sole database-derived pilot outlet, persisted
  customer addresses, deterministic server-side radius decisions, generated
  customer/operator contracts, product-owned idempotency, RLS, and audit.
- Focused serviceability/API/httpserver/Core tests pass. API generation, lint,
  and drift pass after adding closed-enum declarations for the new
  serviceability reason and the previously added cart state.
- A broader HTTP test exposed that `PUT /v1/customer/cart` bypassed listener
  isolation because the listener wrapper lacked an explicit `Put` method.
  The repair is regression-green and the full HTTP server package now passes.
- The repository-wide database gate still reports eight inherited V2-004,
  V2-029, V2-033, and V2-035 contract-drift failures unrelated to the new
  V2-014 migration. No global pass is claimed. The immediate serviceability
  proof is real PostgreSQL migration/runtime evidence, followed by replacing
  the donor fixture geocoder with server-mediated Google Places/Geocoding.

### 2026-08-11 22:58 IST

- Ran the V2-014 policy configuration test on real PostgreSQL using immutable
  candidate `3d2b1f5b1c8512ed6d40b9e48783fc491f183cfc` and durable job
  `job-20260811T165441228Z-b0642392`. Goose reached the new migration and
  failed because its dedicated owner lacked cross-owner `REFERENCES` authority
  on V2-026 `auth_actor_identity`.
- Removed that nonessential cross-owner foreign key while retaining
  authenticated-session ownership, actor-bound RLS, and a static regression
  forbidding the authority dependency. Focused serviceability tests and diff
  checks remained green.
- The one rebuilt candidate
  `e1022823893e134723460252c96cb1c33cb702cc` ran as durable job
  `job-20260811T165654226Z-f6824c08`. It progressed past the original failure,
  then stopped at a second cross-owner authority seam while installing the
  customer-capability trigger on V2-026 `auth_device_binding`.
- Per the anti-loop limit, V2-014 database authority is now a stopped edge; no
  third privilege patch or cloud rerun will be attempted without a structural
  authority intervention. Work continues on the independent Google
  Places/Geocoding transport and donor address-client seam. No serviceability
  database or vertical-green claim is made.

### 2026-08-11 23:37 IST

- Added the persisted Phase 1 fulfilment path on top of the atomic COD order:
  one server-issued picking task, exact picker claim/line/pack transitions,
  one server-issued delivery task, rider claim/pickup/COD/deliver transitions,
  immutable order events, stock settlement, and one shared persisted order
  projection for customer, operator, picker, and rider.
- Added and registered generated-client routes for customer/operator order
  reads, picker/rider work queues, and idempotent action commands. Focused
  `api`, `httpserver`, and `orderroot` tests pass. `pnpm api:lint` now passes
  2,401/2,401 checks after the active route-root registry was aligned with the
  already accepted picker/rider namespaces.
- Picker and rider device enrollment now accepts only an active tenant member
  holding the exact surface read capability. Owner/operator, picker, rider,
  and customer device paths remain distinct; focused auth and capability tests
  pass.
- Replaced the stopped V2-014 cross-owner auth-table trigger with an explicit
  customer capability-grant function invoked in the same customer device
  transaction. This removes the forbidden trigger authority rather than
  broadening privileges. The migration layout and focused serviceability/auth
  regressions pass; no third cloud run has been made yet.
- The new database migrations remain local/component evidence only. A fresh
  candidate-bound PostgreSQL deployment and cross-app journey are still
  required before any vertical completion claim.

---

# Historical V2-033 Parser Staging Progress

## Non-Negotiable Maintainability Direction

> Long term maintainability is a core priority. If you add new functionality, first check if there is shared logic that can be extracted to a separate module. Duplicate logic across multiple files is a code smell and should be avoided. Don't be afraid to change existing code. Don't take shortcuts by just adding local logic to solve a problem.

This direction is a required design and review gate for all remaining work. In particular, the SQL-contract verifier must be implemented as a deep reusable module under `tools/gate-runner`, not as more V2-033-local regex or slicing logic in `scripts/repo/db-gate.ts` or `scripts/repo/db-gate.test.mjs`.

## Current Resume Point: Plans 09-18 Complete; Plan 19 Stage-Authorized

On 2026-07-18 the user explicitly overrode the Plan 17 production-certification
dependency for development and staging preparation only. Local accepted
`main` commit `209041191e9e4c24a3beb2cba68b4c7d7776205c` contains the completed
V2-029 implementation and review-clean local/cloud synthetic evidence and was
merged into this branch at `4a6a16c`. V2-029 remains uncertified for real
production: Plan 08 live evidence and Plan 09 production review are blocked.
The override authorizes V2-033 Plans 17-20 only; it does not authorize Plan 21,
does not permit `APPROVE_PRODUCTION_READY`, and PR #4 remains draft.

V2-029 PR #3 merged into `main` at
`ab7847b5c0e9926d768c8d34a4aea689a4a452af`. Its accepted
`UploadReadinessService.ReadyForParse` DTO and verified
`ReadyStockSheetSourceService.Open` byte source satisfy the V2-033 Plan 09/11
dependency without exposing storage authority. Plans 09-16 are complete on
draft PR #4. The explicit stage-use override above supersedes the former Plan
17 pause while preserving every production-readiness blocker.

Plans 09-10 are complete and independently review-clean at
`44ddf7387728e959499ca36265a253e19ba13458`. The production route now uses the
accepted V2-029 readiness service, shared tenant transaction, Postgres audit and
idempotency stores, and official River `InsertTx` adapter. Focused real-Postgres
evidence covers rollback, RLS, tenant-separated keys, checksum normalization,
and existence-hiding cross-scope behavior. Spec compliance, Terra, and both
Luna reviews report no remaining P0-P2 findings and record
`APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. Evidence is under
`reviews/09-parse-start/`.

Plans 11-12 are complete and independently review-clean. Plan 11 is implemented
at `8139f06` and repaired at `f04397d`; the exact distinct-role runtime evidence
is recorded at `5485c9b`. Fresh Terra, Luna database, and final Luna runtime
rereviews report no unresolved slice-owned P0-P2 findings and return
`APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The Luna runtime check
failed closed with SQLSTATE `42501` because the disposable database lacks the
V2-004-owned official River runtime-role ACL provisioning; that is recorded as
a Plan 21 external prerequisite, not bypassed locally. Evidence is under
`reviews/11-worker/`. Plan 13 is the next authorized implementation plan.

Plan 13 is now implemented and locally verified at the commit containing this
entry. Safe summaries cover every run state; row reads are staged-only, signed,
scope-bound, capped at 99 public rows with a 100-row database fetch, and omit
raw values by default. Tenant-member raw access requires both application and
database capability checks, the default-off guard, exact object scope, and a
dedicated least-privilege raw-executor pool. Support raw access fails closed
because V2-026 has not accepted a parse-run-to-case authority contract. The
exact focused package, distinct-role PostgreSQL/RLS, production wiring,
dependency drift, and diff checks pass; evidence is under
`reviews/13-read-apis/`.

Plan 14 confirmed one P1 configuration finding. The shared runtime validator
now requires the reused V2-050 cursor secret to be at least 32 bytes whenever
the upload runtime configures the parse reader; focused red/green, affected
production, and exact Plan 13 tests pass. Terra adjudicated Luna's safe-row
staged-state TOCTOU hypothesis as a non-finding because the request linearizes
at the successful staged authorization read, rows are immutable, and later
requests recheck state. SQLC and manifest sources remain unchanged. Terra R2,
Luna privacy/RLS R2, and Luna pagination/API R2 found no unresolved P0-P2
findings and unanimously returned `APPROVE_SLICE_SCOPE` with
`BLOCK_NOT_PRODUCTION_READY`. Plans 13-14 are complete and review-clean.

Plans 15-16 are complete and independently review-clean. Plan 15 was
implemented at `1b6d5da`, then repaired at `d0ff828`, `1b6ed10`, and
`fac975e`. The final implementation uses one parser-owned fail-closed boundary
for sample headers, sample candidates, and handoff candidates; one shared
privileged-identity inventory; deterministic removed-value hashes independent
of removed bytes; and field-valid PLU/UPC-A/GTIN handling without weakening
numeric PII removal outside the barcode field. Luna auth R2, Terra R4, and Luna
privacy R4 report no unresolved P0-P2 findings and unanimously return
`APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The full finding and
repair history plus exact bounded command ledger is under
`reviews/15-handoffs/`. Plans 17-20 proceed only under the explicit stage-use
override above; Plan 21 remains blocked.

Plans 17-18 are complete and independently review-clean at reviewed head
`5ca3269`. The five parser routes now flow through the existing V2-050
route/OpenAPI/generated-client lifecycle, examples fail closed against their
actual success-envelope data schemas, and the forbidden-scope gate checks exact
active files, shared manifests, every V2-024 writer, and target-bound context
for every match. A committed secret-free command proves the five route records
against disposable PostgreSQL 16.8. Luna API R5, Terra R6, and Luna forbidden
R6 report no unresolved P0-P2 findings and return `APPROVE_SLICE_SCOPE` with
`BLOCK_NOT_PRODUCTION_READY`. Evidence is under `reviews/17-contracts/`.
Plan 19 is authorized by the documented stage-use override; Plan 21 remains
blocked.

The latest PR #4 GitHub Actions run for head
`9106d1af04e421e9063eba1a000a5e600b96f911`
(`https://github.com/Lovuwer/Zapna-v4/actions/runs/29495673246`) did not start
the 36 repository jobs that failed. GitHub gave every failed job the same
account-payment or spending-limit annotation, so they are classified as
external billing failures, not code failures. The dependent
`v2-029-final-validation` job was skipped, and no repository-wide local
substitute was run.

`MODEL-ORCHESTRATION` was activated for this worktree at commit `cbf1b54`.
Current routing is emitted by `pnpm repo:context` from
`tools/repo-layout/config/agent-routing.v1.json`.

Plan 02A implementation is committed at `24253aa`, with the adjudicated literal Goose-inventory repair at `fb73783`, worker-lifecycle repair at `a520a6c`, and refreshed evidence in their following evidence commits. The fixed four-worker verifier proves the current checked-in contract contains 89 units, 6,939 executable tokens, exactly 11 locked and manifest-consistent Goose blocks, 24 annotations, and 28,254 source-changing mutations. Five deterministic tests now exercise the real parent-runner seam for Worker error, malformed message, duplicate result, success followed by nonzero exit, and first failure while three peers remain unfinished. Every path preserves a stable error code and shard/context evidence, clears its watchdog, terminates peers promptly, and reports four workers started, four joined, and zero active. The authoritative exhaustive run completed in 120.546 seconds with exact shards `7,064/7,064/7,063/7,063`, 28,254 real owning-code failures, and zero synthetic attempts. The complete shared module passes 29/29 and the unchanged DB-gate suite passes 4/4 without invoking the private exhaustive runner.

Plan 02B is now unanimously review-clean for slice scope at `f08bee1`. Read-only Terra and both Luna reviewers reported no P0-P2 findings and returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The R1 worker-lifecycle finding was repaired at `a520a6c`, and the exact resolution, command ledger, source-integrity matrix, exhaustive totals, and fresh R2 attestations are recorded under `reviews/02b-current-source-verifier/`. Production SQL, SQLC source, generated Go, manifest, DB-gate files, lexer/parser/canonicalizer/mutator, historical Plan 01G/01H evidence, and the seven-function shared verifier interface remain unchanged from the Plan 02A planning base.

Plan 02 is now unanimously review-clean for slice scope at reviewed head `d6e8589`. Read-only Terra and two independently scoped Luna reviewers reported no P0-P2 findings and returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The combined schema, forced-RLS, immutable staging, role/ACL, raw-access, finalization, concurrency, SQLC, and current-source verifier boundary is recorded under `reviews/02-schema-umbrella/`. Production remains externally blocked on V2-004 database-role provisioning proof and the representative pilot fixture; later plans remain future gates. Plan 03 is the next authorized implementation plan. Historical evidence remains unchanged.

Plan 03 is implemented at `6c11ac4` and repaired at `42289b2`. Plan 04 R1
confirmed three P2 findings in safe-error construction, staged-only
supersession, and PLU alias ownership; separate Terra adjudication confirmed
each finding, the Plan 03 owner repaired each under TDD, and fresh Terra/Luna
R2 reviewers reported no remaining P0-P2 findings. Both returned
`APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. Evidence is under
`reviews/03-domain/`. PR #4's first CI run is classified in
`ci-baseline-pr-4.json`; every failure is inherited from unchanged V2-004,
V2-050, V2-032, OpenAPI, or application surfaces. Plan 05 is now authorized.

Plan 05 is implemented at `9f2b136`, with source-authority correction
`187b4c4`, boundary repair `ea4c9b9`, and cancellation-classification repair
`64c0eee`. Terra adjudication confirmed the review findings; fresh Terra/Luna
R3 reviewers reported no remaining P0-P2 findings and returned
`APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The parser now shares
transactional row streaming, strict decoded-text policy, physical-row evidence,
and file/row/cell/timeout limits. Evidence is under `reviews/05-csv/`. The pilot
CSV remains `external_evidence`. Plan 07 is now authorized.

Plan 07 is implemented at `be7a36b`, with relationship/package hardening at
`ed901f3` and final formula/OPC-target repair at `12771f6`. Terra adjudicated
all material findings before repair. Final Terra architecture, Luna OOXML
security, and Luna resource/cleanup R3 reviews found no remaining P0-P2 issues
and returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. Evidence
is under `reviews/07-xlsx/`. The representative pilot XLSX remains
`external_evidence`; the only security-gate failure is inherited Gitleaks.
Plans 01-08 are complete for independent scope. At this historical checkpoint,
Plan 09 was blocked because the verified V2-029 consumer contract had not yet
been merged. That blocker is superseded by the current resume point above.

Plan 01G implementation is now committed at `797c090` plus benign-family evidence repair `0bf67d4`. The final exhaustive run reparsed all 23,636 source-changing mutations with zero synthetic attempts in 168.052 seconds, and five benign families were reparsed through the same shared mutation/parser seam. Manifest v2 owns 71 units, 12 SQLC directives, all 10 SQLC v1.29 cardinalities, and nine balanced nonnested Goose blocks. The three forbidden production files remain byte-identical to `7fadb71`. Plan 01H review remains the next gate; this progress statement is not slice approval.

Plan 01H then recorded a narrow `BLOCK_SLICE_SCOPE` grammar finding. The plan repair is committed at `25d9024` and implementation at `c7293d0`: SQLC directives now require exact canonical ASCII spelling, every SQLC/Goose-like candidate fails closed unless canonical, and manifest v2 owns all 20 ordered Goose annotations in the accepted migration. The required uncontended serial run passed 20/20 tests with 23,636 real parses, zero synthetic attempts, 198.023 seconds exhaustive and 200.731 seconds total. Adapter and production SQL files remain unchanged.

The completely fresh Plan 01H R2 review is now complete. Independent Terra and both Luna reviewers made no repository edits, reported no P0-P2 findings, and each returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. Plan 01C is the next implementation plan. V2-004 deployment role evidence remains an `external_evidence` gate, and Plans 01C-01D, Plan 02, and later plan pairs remain `future_full_spec_gate` work.

Plan 01C implementation is committed at `93baf0a`. It extends the existing Plan 01A runtime boundary with the V2-004-owned raw-executor and maintenance role preconditions, column-scoped staged-row ACLs, fixed raw-reader and cleanup functions, marker-aware immutability, isolated SQLC output, shared four-identity test helpers, hostile live tests, and manifest-owned drift checks. Fresh Plan 01C commands pass, and the full SQLC diagnostic remains inherited-only. Production remains `external_evidence` blocked on V2-004 deployment role provisioning. Plan 01D independent review is the next gate; this progress entry is not slice approval.

Plan 01D's first review returned `BLOCK_SLICE_SCOPE` for bounded request/action NULL and helper-function ACL gaps. Repair commit `4d87ae8` now rejects missing/NULL raw-read request IDs, rejects NULL cleanup actions without deleting evidence, binds all 13 V2-033 functions into the live ACL inventory, preserves the three named CHECK constraints with only their necessary runtime EXECUTE grants, and adds expired/case-bound plus 2+1 UUID pagination evidence. Query source and generated Go remain byte-identical to `18db749`. Fresh Plan 01D re-review remains required; this progress entry is not slice approval.

Plan 01D R2 is now unanimously review-clean for slice scope at `5d7ceab`. Read-only Terra and both Luna reviewers reported no P0-P2 findings and returned `APPROVE_SLICE_SCOPE` with `BLOCK_NOT_PRODUCTION_READY`. The exact R1 resolution, command ledger, and live 13-function ACL matrix are recorded under `reviews/01d-raw-privileges/`. Plan 02 umbrella schema/RLS/immutability review is the next gate; production remains externally blocked on V2-004 role-provisioning proof.

## Branch And Scope

- Worktree: `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\codex-v2-033-parser-staging`
- Branch: `codex/v2-033-parser-staging`
- Planning base before this progress commit: `82f1778af583d7f24551f9c2dca297b18fec8aa2`
- Branch position: 10 commits ahead of `origin/main` when this file was created.
- Draft PR: `https://github.com/Lovuwer/Zapna-v4/pull/4`.
- The local branch contains review-clean implementation through Plan 18; the draft PR remains the delivery surface.
- Authorized implementation scope through Plan 18 is complete and review-clean. V2-029 PR #3 is merged and its consumer boundary is integrated; Plan 19 is next under the stage-use override.

## Completed Work

The isolated worktree, planning baseline, and initial Plan 01 persistence slice are committed. The important commits are:

- `1395997` — initial V2-033 parser staging schema.
- `b67ec68` — staged handoff boundary repair.
- `6e283f6` / `b4aba5c` — mandatory Plan 01 repair split and corrected plans.
- `b21948d` — state graph, finalizer, hostile ordering, UUID keysets, and first semantic gate implementation.
- `74a3983` — corrected runtime mutation-authority plans after review proved the invoker-only design unenforceable.
- `185708b` — fixed least-privilege mutation boundary and tests.
- `d5d4b7c` — Plan 01A verification evidence.

The current database implementation now includes:

- A `created`-only initial parse-run insert invariant.
- Exact transition, claim, and finalization functions owned by the migrator and exposed as fixed `SECURITY DEFINER` boundaries.
- Safe `search_path`, schema-qualified objects, tenant-context and runtime-role checks.
- No direct runtime `UPDATE` privilege on `stock_import_parse_run`; runtime receives only exact function execution.
- Separate migrator/runtime disposable identities with non-superuser, non-`BYPASSRLS` evidence.
- Exact transition graph, zero-child failure/cancel behavior, version/timestamp/count trigger invariants, and typed UUID pagination.
- Bounded hostile-ordering tests with distinct backend PIDs, observed lock waits, rollback cleanup, deadlines, and joined goroutines.

Evidence is under `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/`.

## Fresh Verification Already Recorded

The Plan 01A evidence ledger records:

- Focused V2-033 gate: 21/21 passed.
- Migration gate: 74 passed, 0 failed, 0 warnings.
- Distinct-role PostgreSQL integration: passed, including runtime denial, insert invariants, owner trigger invariants, state graph, mixed finalization counts, hostile ordering, and RLS.
- Isolated SQLC v1.29 generation: tracked/generated SHA-256 matched (`DB396F206D5CE277D59531E5FB380BEA45F7B5B0565D7C00919A2EA01AAC74F6`).
- Full repository SQLC generation still exits 1 only for inherited V2-024/V2-026/V2-050 ambiguities; none reference V2-033.
- V2-004 production proof for external database-role provisioning remains an `external_evidence` blocker.

Do not repeat these claims without running fresh verification for the new head.

## Historical Verifier Blocker

Plan 01B has failed two independent review rounds with `BLOCK_SLICE_SCOPE`. Reviewers found the current migration/query behavior correct, but the verifier still accepts executable drift. Examples reproduced outside the worktree include:

- Extra transition edges and changed initial create state.
- Removed transition/finalizer/raw/sample/handoff scope predicates.
- Reordered transition/claim return declarations or projections.
- Wrong finalizer staged-count or version expressions.
- Removed worker-pickup index.
- Extra function grantees or forbidden runtime role-membership grants.
- Weakened actor binding.
- Parent-lock function security/search-path/schema-qualification drift.

The Plan 01A ledger statement calling the 21 tests a complete mutation matrix is therefore overstated and must be corrected while preserving its historical commands, exits, timings, hashes, and live results.

## Historical Mandatory Step: Plans 01E And 01F

The repeated verifier failure triggered Plans 01E and 01F. They were added and implemented, but Plan 01F remained blocked and is superseded by Plans 01G and 01H.

Plan 01E must:

1. Add decision-complete Plan 01E/01F documents and amend Plans 00/01A/01B/02. Commit these documentation changes before implementation.
2. Build reusable pure Node ESM modules under `tools/gate-runner/src/sql-contract/` for PostgreSQL/PLpgSQL/SQLC tokenization, executable-unit extraction, canonicalization, manifest verification, fingerprints, and token-aware mutations.
3. Keep a small shared interface and put complexity behind it. `db-gate.ts` must become a thin adapter.
4. Add `scripts/repo/contracts/v2-033-db-contract.v1.json` with exact unit inventory, ordering, stable drift codes, token counts, and SHA-256 fingerprints.
5. Prove every executable token/unit addition, omission, replacement, duplication, or order drift fails its stable code, while benign whitespace/comments/keyword case/dollar-delimiter changes retain fingerprints.
6. Add full live return assertions for Transition and Claim using pairwise-distinct UUID sentinels and checking every returned field.
7. Correct the Plan 01A ledger completeness claim and create Plan 01E verification/coverage evidence.
8. Avoid changing the migration, SQLC source, or generated Go unless the exact verifier reveals a real production defect; such a defect requires separate adjudication before modification.

Plan 01F must be read-only and use:

- Terra `xhigh` for contract coverage and evidence fidelity.
- Luna `xhigh` for deep-module maintainability, tokenizer failure behavior, and duplication removal.
- A second Luna `xhigh` for exhaustive mutations, inventory, fingerprints, live return tests, and adapter integration.

Plan 01C must not start until Plan 01F records `APPROVE_SLICE_SCOPE`. Plan 01B is historical blocked evidence and must not receive a third local regex-patch loop.

## Independent Delivery Sequence Status

1. Plans 01-02 persistence, RLS, privileges, and current-source verifier: complete and review-clean.
2. Plans 03-04 domain normalization and guards: complete and review-clean.
3. Plans 05-06 streaming CSV parser: complete and review-clean.
4. Plans 07-08 XLSX safety and streaming parser: complete and review-clean.
5. Plans 09-16: complete and independently review-clean against the merged V2-029 consumer boundary; no mock or parallel upload contract was introduced.
6. Plans 17-18 combined contracts/generated-client/forbidden-scope work: complete and independently review-clean under the stage-use override.
7. Plans 19-20 observability/privacy/rollback/readiness evidence: implementation,
   one bounded final gate, and one concurrent Terra/Luna review cycle are
   complete. The two confirmed review findings were repaired with focused
   reproducers only. The final concurrent Terra/Luna rereview records
   `APPROVE_SLICE_SCOPE` with no unresolved Plan 19-20 slice-owned P0-P2.
8. Plan 21 production readiness: `BLOCK_NOT_PRODUCTION_READY`. The PR remains
   draft pending repair of the inherited mixed-role aggregate harness, twelve
   remaining Plan 21 commands, the signed representative pilot CSV/XLSX,
   signed upstream/role evidence, trusted staging rollback, exact-head packet,
   and protected final review attestation. Disposable DB/RLS execution and the
   scanner-complete security gate are resolved.

The missing representative pilot CSV/XLSX remains `external_evidence`: Plans 05-08 may receive slice approval with that classification, but full production readiness remains blocked.

## Final Bounded Verification And Review

- Final reviewed source: `17ab9292b47b776d9cf8580f3bae1d954a2f3dc6`.
- Final focused repair: `7cd5c9e731afc2a145b01a9ec3492ab5bd3a82ee`.
- Cached development tests were limited to the affected audit/parser packages.
- The final 8-vCPU/7.7-GiB cloud snapshot reused all 596 pnpm packages with no
  downloads and retained the Go module/build caches.
- The single fresh Go lane passed audit, parser, observability, jobs, API, and
  HTTP server packages; DB tests were blocked before execution because the
  disposable-test database URLs were absent.
- The single security lane passed 28 checks and failed seven `ENOENT` scanner
  invocations because the worker image lacked the pinned tools.
- Production-readiness verifier tests passed `106/106`.
- Concurrent Terra and Luna reviews ran once. The evidence-path P2 and signed
  final-review binding P1 were repaired; only their exact privacy and mutation
  reproducers were rerun.
- Publishable evidence is scrubbed. Raw log provenance remains protected and is
  represented by external SHA-256 bindings.

Exact evidence and blocker classifications are recorded under
`docs/release/production-readiness/v2-033/`.

## Cloud DB, Security, And Rollback Continuation

- Source commit `7327aa8` repairs only the integration-test fixture boundary:
  tenant scope is seeded through the migrator identity, while the assertions
  continue through the restricted runtime identity. No production code changed.
- Two fresh disposable PostgreSQL 16.8 databases were provisioned with separate
  migrator, runtime, raw-executor, and maintenance logins. Every login is
  `NOSUPERUSER`, `NOBYPASSRLS`, `NOCREATEROLE`, and `NOREPLICATION`.
- `go test -tags=integration ./internal/db -run '^TestV2033ImportParser' -count=1`
  passed in 3.96 seconds against the fresh least-privilege database.
- `go test ./internal/importparser ./internal/jobs ./internal/api ./internal/httpserver -count=1`
  passed in 7.79 seconds with database variables unset.
- The exact mixed-role Plan 21 aggregate command remains a verifier-environment
  defect: older suites assume an owner-like single database URL, whereas
  V2-033 deliberately requires distinct least-privilege identities. The failed
  aggregate attempt is retained; it is not presented as a parser failure.
- The persistent worker cache was retained. The final exact-commit security
  gate passed 35/35 checks in 28.51 seconds with Gitleaks, OSV Scanner, Syft,
  Grype, gosec, actionlint, and zizmor pinned and available.
- Final observability and forbidden-scope gates passed 33/33 and 76/76.
- Focused rollback/cancellation/atomicity/scrub invariants passed. The staging
  smoke correctly failed closed because the protected signed staging manifest
  and staging endpoint were not available.
- These results remove the disposable DB/RLS and missing-scanner blockers.
  They do not replace the signed pilot, upstream, production role-provisioning,
  trusted staging rollback, or protected independent Plan 21 attestations.

## Suggested Skills

- `using-superpowers`
- `executing-plans`
- `subagent-driven-development`
- `codebase-design`
- `test-driven-development`
- `systematic-debugging`
- `review-failure-invariants`
- `verification-before-completion`
- `requesting-code-review`
- `receiving-code-review`
- `zapna-slice-review-verdict`
- `zapna-with-tenant`
- `zapna-pii-scrubber-india`
- `zapna-paise-discipline` for Plan 03 and later parser normalization work
- `zapna-cloud-worker`
- `golang-how-to`, with focused Go testing, security, database, refactoring,
  code-style, and observability skills selected per slice
- `ponytail` at full level

## Guardrails

- Preserve unrelated worktrees and dirty files.
- Do not use the stale `codex/execute-v2-033-parser` branch.
- Do not add V2-048, live ERP/POS adapters, local agents, Tally writeback, Frappe-family runtime, catalog publication, or parallel upload/auth/API foundations.
- V2-004 owns production database-role provisioning; V2-026 owns capability/audit semantics; V2-050 owns route/OpenAPI/generated-client lifecycle.
- Keep commits scoped and record exact commands, exit codes, summaries, and artifact paths.
- Never mark production ready from slice-local verification.

## 21:06 IST Checkpoint

- The anti-loop journey tooling is complete and independently approved. The
  active successor is `phase1-pilot-golden-v6`, bound to immutable candidate
  `b16dbc966b0b74ec7803b678c1bc153fafb081de` and runtime-input digest
  `b226f9874be12b6efb4671c38eefd4d77b0c2db584a4efe35323d0d2a6d88332`.
- Exact candidate archive SHA-256:
  `5BDE579FC303D8B9914CE490CD8E28097E4611D54CC5057077A61F41D4943FD4`.
  Exact Core image digest:
  `sha256:3503d745e94a79d7d69ce661faf8d27fbe4ad904f118dac68855779464fb78e3`.
- Durable cloud job `job-20260812T152902225Z-cc6b3818` passed the repository
  migration head through `202608120029`, the MSG91 provider-reference upgrade,
  and ambiguous-dispatch recovery. The repaired expiry path now uses one
  captured clock, and independent critical rereview found no remaining P0-P2.
- Candidate-runtime checks now green: source snapshot, artifact build, and
  migration authority. The first unproven edge is provider configuration,
  followed by retained-service health and real client endpoints.
- Historical TLS/supervisor placeholders are not being accepted as evidence.
  The current work is composing existing V2-026 Kratos and V2-029
  storage/scanner infrastructure around the exact candidate image, with
  redacted MSG91 and Google-secret presence checks. The cloud worker remains
  running and will stay warm through the mission.
- Exact resume point: finish the redacted provider probe; retain one healthy
  candidate runtime; then prove the operator/browser/mobile endpoints before
  advancing to the invite-provisioned stage. No product state has yet been
  written for this successor journey.

## 21:54 IST Checkpoint

- Coordinator implementation is active on the recorded
  `candidate-runtime/provider-configuration` broken edge; this is not a
  planning-only interval.
- Core now has allowlisted file-backed resolution for Google, MSG91, Kratos,
  auth-reference, and step-up key material. File reads are absolute,
  bounded, regular-file-only, identity-checked, ambiguity-rejecting, and
  sanitize failures. Kratos clients use TLS 1.2+, the candidate CA, five-second
  timeouts, and fail closed on redirects.
- The V2-029 production composition now includes pinned Kratos migration and
  runtime services, a private auth network, same-origin public Kratos routes,
  MSG91/Google/step-up secret mounts, and exact Postgres authority for the
  Kratos database. Raw secret values are not present in source or evidence.
- The synthetic deployment harness now generates its own Kratos certificate,
  database/cookie/cipher secrets, and matching Ed25519 step-up key pair. This
  keeps fixture corrections separate from the real runtime while proving the
  same configuration contract.
- Three bounded execution capsules are `READY`: Core provider handling (2
  files), production composition (8 files), and deployment fixtures (5 files).
  Focused Core file-secret/TLS tests pass. The full Compose suite reached
  89/89 green, and the two updated synthetic fixture/lifecycle regressions pass.
- A full local `cmd/core` package run reached the pre-existing cloud database
  integration test and correctly failed because the disposable authority-test
  URLs are absent locally; it is not being reported as product evidence.
- The worker remains running. No restart, teardown, candidate rebind, runtime
  launch, or product-state mutation occurred in this interval.
- Exact next action: commit one successor candidate, run the bounded independent
  high-risk edge review, build that source once on the retained worker, validate
  the pinned Kratos configuration there, and resume provider configuration.

## 22:49 IST Checkpoint

- Coordinator implementation continued on candidate runtime; no broad planning
  or review loop replaced delivery work.
- Immutable successor `f034213ca2690f735cc3f05c951e99245a714ce9` is now
  bound to runtime-input digest
  `7c318e9386dac31f356269b4d31d1093d9eb5df25b7340c408af2d172da30063`.
  Its exact source archive is
  `a7baa5c38da64d6f3f2fd8c9825b86b4d41860ce8ab742fb7cb28eb3f3466609`.
- Durable source extraction and Core build passed. The exact candidate Core
  image is
  `sha256:f41ed6dd8ca2565b2c99fa7319802d58ecd0a6749644ca2428f45282930e3a01`.
- A bounded evidence worker and a pinned-Ory runtime probe found two real
  provider-composition blockers before deployment: Core/Kratos had no external
  provider egress, and the generated Kratos cipher secret exceeded Ory v1.3.1's
  32-character maximum. Both are repaired with focused regressions.
- Provider callers now have an outbound-only network while remaining
  unexposed. Kratos database access is revoked from `PUBLIC`; synthetic Kratos
  TLS/key/secret authority is validated rather than inventory-only.
- The exact pinned Ory process now accepts and starts with the candidate
  configuration (`job-20260812T164202112Z-8d2d65f9`). The full Compose policy
  suite is 93/93 green; focused synthetic fixture regressions are green.
- The journey controller now supports an audited preflight candidate
  replacement without fabricating a broken edge or consuming a repair attempt;
  its full focused suite is 21/21 green.
- The first full candidate-stack attempt passed Compose/source/Seaweed
  authority and exposed a worker snapshot permission issue at OpenBao startup.
  The source snapshot was safely made container-readable; no product state or
  candidate bytes changed.
- The corrected candidate lifecycle is currently active in the durable worker
  job `job-20260812T171213586Z-4b0c031d`, compiling the pinned Seaweed patch.
  The worker remains `RUNNING`; it has not been stopped or torn down.
- Exact next action: consume that lifecycle receipt, prove Kratos/Core/storage
  health and same-origin endpoints, complete candidate preflight bindings, then
  advance directly into invite provisioning on the same candidate and state.

## 23:23 IST Checkpoint

- The first lifecycle retry reached the final full-stack start after OpenBao,
  storage bootstrap, and policy application all passed. A bounded diagnostic
  reproduction proved the failure was worker control-plane exhaustion—not
  Zapna product code: Docker had no default subnet left for the new auth
  network.
- The failed diagnostic project was removed through its exact repository-owned
  cleanup command. No unrelated containers, networks, volumes, or images were
  pruned, and the cloud worker remains `RUNNING`.
- Synthetic verification networks now receive deterministic, path-bound `/28`
  ranges. The production Compose topology is unchanged. Caller-selected IPAM
  is rejected, and the complete synthetic harness suite is 24/24 green.
- Journey classification now treats the synthetic lifecycle scripts and test
  Compose file as verification-only. Runtime-input digests prove Core source,
  migrations, generated clients, and production deployment inputs are
  byte-identical to candidate `f034213ca2690f735cc3f05c951e99245a714ce9`.
- A second controller weakness was repaired: a timed-out preflight evidence
  stop can resume only with an explicit control-only correction, a
  byte-identical runtime descendant, and a durable proof that no candidate
  containers, volumes, networks, secret root, or product state exists. The
  controller suite is 22/22 green.
- Durable empty-state proof
  `job-20260812T174825703Z-af940114` passed, and the journey resumed without a
  candidate rebind, product repair, or manufactured green evidence.
- Verification descendant `3fada4b11cada76a04860e8b2d7c1ff58924a7af`
  was extracted on the worker while retaining the immutable Core artifact
  `sha256:f41ed6dd8ca2565b2c99fa7319802d58ecd0a6749644ca2428f45282930e3a01`.
- The corrected full synthetic candidate lifecycle is now running as durable
  job `job-20260812T175248282Z-b3af4a96`. Exact next action: consume its
  receipt, retain the healthy candidate stack, bind real provider
  configuration without exposing secrets, and complete candidate preflight.

## 23:42 IST Checkpoint

- The corrected lifecycle reached the real candidate services and produced a
  specific first product/configuration seam. PostgreSQL, Kratos, OpenBao,
  Seaweed, storage ingress, ClamAV, and all migrations started successfully;
  Core rejected startup because the V2-033 parse reader had no catalog cursor
  secret binding.
- Journey tooling now records a blocked edge discovered during incomplete
  preflight without fabricating complete preflight evidence. Passing or green
  stage evidence still requires complete candidate preflight. The controller
  suite is 23/23 green.
- The Core resolver already supported the exact file-backed secret. Successor
  commit `a8a7a8e6408578e5cdeb3d1733af29af517f2ed8` therefore changes only the
  canonical production/synthetic deployment contract and focused regressions:
  it provisions, mounts, and validates the catalog read cursor secret without
  exposing its value.
- The complete Compose policy suite is 93/93 green, the complete synthetic
  lifecycle suite is 24/24 green, and the focused Core file-secret regression
  passes.
- Independent bounded review is in progress before the one successor build.
  Exact diagnostic-stack cleanup is using the frozen verification authority;
  no broad prune was run and the cloud worker remains `RUNNING`.
- Exact next action: consume the review and cleanup receipts, rebind the
  journey to the approved successor, build once, rerun the corrected candidate
  lifecycle, and resume candidate preflight from the first unproven check.

## 00:22 IST Checkpoint

- Independent bounded review approved the catalog-cursor repair with no P0-P2
  findings. The journey is now bound to successor
  `a8a7a8e6408578e5cdeb3d1733af29af517f2ed8` and runtime-input digest
  `aecc557dd3f06dd381f38127a5ef5efbef28e29dac73b5b51548fb88cd34984e`.
- Durable source extraction passed. Disk exhaustion stranded the original
  build receipt after BuildKit created the image, but exact unreferenced image
  cleanup freed space and a separate candidate-bound receipt proved the image
  runnable as
  `sha256:228bfd38e1ff339e4f09696b108fc1a772bb83b837e871fec1e2791ea631622d`.
  No broad prune or worker shutdown occurred.
- The corrected full candidate stack then passed all 21 synthetic lifecycle
  phases in durable job `job-20260812T184310623Z-313220d7`. Eight services are
  healthy: PostgreSQL, Kratos, OpenBao, Seaweed, storage ingress, ClamAV, Core,
  and variant cache. The running Core container uses the exact successor image.
- Source, artifact, generated-client, migration, configuration, TLS, and
  supervisor bindings are now recorded for candidate-runtime preflight. The
  source-snapshot check is complete.
- The next artifact check exposed a verification-harness defect rather than a
  product failure: the customer SDK 54 gate treated the Android-restricted
  Google Maps build-key identifier as a leaked server secret and ignored the
  real Expo Router login hook in `app/_layout.tsx`.
- The narrow harness repair is implemented with a failing-first regression.
  Its full test file is 7/7 green, customer validation is 26/26 green, and the
  all-app V2-050 gate is 68/68 green. Independent bounded review is underway.
- Exact next action: consume that review, commit and rebind the verification
  descendant, build candidate-bound Android exports, finish migration/provider/
  service/endpoint checks, and advance directly to invited-owner bootstrap.

## 01:16 IST Checkpoint

- The candidate-runtime journey is now at the first unproven provider edge:
  Core must use the existing MSG91 Widget contract to establish real Kratos
  sessions for customer, operator, picker, and rider logins. The existing app
  screens are being preserved; only their authentication transport will change.
- Focused regressions already prove that the Phase 1 Widget path is accepted
  without reopening DLT/custom-template scope and that verification uses the
  provider-attested normalized phone rather than trusting the request.
- The active implementation adds a server-side Widget-to-Kratos session issuer,
  binds the verified identity to the existing device-proof enrollment path, and
  persists the exact client surface needed to prevent cross-app proof reuse.
  This boundary is still under focused verification and is not yet green.
- Two bounded read-only evidence passes mapped the existing operator and native
  app adapters. Their result is one shared Core OTP transport for the three
  Expo SDK 54 apps and a transport-only operator sign-in change, without
  redesigning or replacing the donor UI.
- The cloud worker remains `RUNNING`; no broad cleanup or shutdown was issued.
  Exact next action: finish the focused Core tests, wire production runtime and
  generated contracts, migrate the four auth adapters, run one candidate build,
  and resume the same provider-configuration journey edge.

## 01:53 IST Checkpoint

- The existing customer, operator, picker, and rider sign-in screens are now
  wired to one Core-owned MSG91 Widget flow. The Core verifies the
  provider-attested phone, resolves the existing Phase 1 actor, creates or
  resolves its Kratos identity, enrolls the exact device proof, and returns a
  real Kratos session without exposing it in JSON.
- Native sessions are returned only through the bounded
  `X-Zapna-Native-Session` header; the operator receives only an HttpOnly
  cookie. Exact verification retries use resource-refresh semantics so the
  generic idempotency store never persists a bearer and a lost response can
  obtain a fresh session.
- OTP limits now use the shared PostgreSQL-backed counters for both primary and
  fail-closed paths, and pilot startup rejects incomplete OTP/Kratos runtime
  configuration instead of reporting a healthy but unusable Core.
- Fresh verification is green: focused Core auth/HTTP/runtime/API suites, 15
  shared native adapter tests, 9 operator tests, all five TypeScript
  typechecks, generated-client drift, Expo SDK 54 gate 68/68, retained-stack
  policy 93/93, and synthetic lifecycle 24/24.
- The implementation is not yet marked green. Independent security review and
  a bounded database/migration evidence pass are running in parallel. The
  cloud worker remains `RUNNING`.
- Exact next action: resolve any concrete review finding, commit one successor,
  rebind the journey, build once on the retained worker, run migration 030 and
  the real Widget/Kratos provider probe, then resume the same candidate-runtime
  stage.

## 02:54 IST Checkpoint

- The complete MSG91 Widget-to-Kratos implementation is committed as candidate
  `880bc08d5202c085bb3b3d277172967e1815b920`. Independent bounded rereview
  found no remaining P0-P2 issue in that authentication edge.
- Immutable candidate artifacts now exist and are receipt-bound: Core image
  `sha256:764eb9e28921549752be336c90ec431c91050b25fa494b8db6453c6157a655a1`
  and combined Expo SDK 54 Android export
  `sha256:cbc2323ea4a0cb88287f482cfd1a09cff7eea4608a42e9480559c7cc949040b7`.
- Journey `phase1-pilot-golden-v7` is active on the same deployable runtime
  digest. Candidate source extraction, Core build, and all three mobile exports
  passed as durable cloud jobs.
- The first full candidate-stack attempt completed every provisioning phase
  through storage policy, then failed at `synthetic.stack_started`. The old
  harness rolled containers back before retaining the first causal service
  diagnostic, so this was recorded as an evidence edge rather than repeatedly
  guessing at product repairs.
- The bounded evidence-retention correction is committed as verification-only
  descendant `b04616f5d78acdbab32bb5ab3e5d81447509cebf`. It stores only phase,
  allowlisted service/reason classification, and a stderr SHA-256—never raw
  stderr, paths, or secrets. Its full 25-test suite and independent bounded
  review pass, and runtime-input bytes remain identical to candidate
  `880bc08d`.
- The corrected full stack rerun is now executing on the retained worker. The
  worker remains `RUNNING`; no broad prune or shutdown occurred.
- Exact next action: consume the retained startup diagnostic, repair only the
  named service seam if required, obtain a healthy migration-030 stack receipt,
  then run isolated real MSG91/Google provider probes and continue to invited
  owner bootstrap.

## 03:55 IST Checkpoint

- The deployable product candidate remains
  `880bc08d5202c085bb3b3d277172967e1815b920`; its immutable Core and Expo
  artifact digests are unchanged. All later commits are verification-only
  descendants.
- The V2-029 database gate false-positive was repaired without weakening the
  database contract. It now distinguishes a V2-033 read-only upload-lineage
  reference from a mutation of V2-029-owned state, and the real gate is 16/16
  green.
- Candidate-stack diagnostics now retain only allowlisted cache/storage failure
  classifications and SHA-256 evidence. The focused and full regression suites,
  plus independent bounded reviews, are green; raw stderr and secrets are not
  retained.
- Two identical storage-policy startup failures correctly caused journey
  `phase1-pilot-golden-v7` to become `STALLED`. Read-only host inspection then
  established the external cause: Docker storage was at 100%, so Compose could
  not materialize the one-shot service image and the Zapna process never ran.
- I removed exactly eleven explicit, superseded `zapna/phase1-core:*` image
  tags. They are rebuildable; the candidate tag `zapna/phase1-core:880bc08d`
  and its exact digest were preserved. No broad prune ran, no containers were
  stopped, and the cloud worker remains `RUNNING`.
- The worker now has 3,551,796 KB available (99% used). The next attempt will
  pre-tag the same immutable candidate image for all six Core-derived Compose
  services, avoiding duplicate multi-gigabyte builds.
- Exact next action: repair the journey control-plane contradiction that blocks
  a stopped evidence edge from consuming a byte-identical external
  intervention, record that recovery, then run the pre-tagged stack exactly
  once and continue from its first fresh boundary result.

## 04:48 IST Checkpoint

- The product candidate is still
  `880bc08d5202c085bb3b3d277172967e1815b920`; Core and Expo artifact digests
  are unchanged. The stopped-evidence continuation contradiction is repaired,
  independently reviewed, and its execution-capsule suite is green.
- A retained diagnostic proved `upload-cache-candidate` completed with exit
  code 0. Docker Compose was incorrectly treating the completed one-shot job as
  an unhealthy long-lived service. The first lifecycle repair and its receipt
  validator update passed the full 28-test synthetic suite.
- The next durable run advanced past cache handling and exposed the same
  lifecycle mistake at `database-authority`. This is now recorded as the first
  broken evidence edge; no product repair or blind retry was attempted.
- The lifecycle now runs every one-shot operation explicitly and in dependency
  order: Kratos migration, database baseline, authority cutover, repository
  migration, and cache seed. Only Postgres/storage/ClamAV/Kratos/Core/edge are
  health-waited. The generalized regression suite is 28/28 green; bounded
  independent rereview is in progress.
- The worker unexpectedly entered `TERMINATED` during source transfer. I did
  not stop it; it was restarted immediately. Its immutable candidate image
  digest was rechecked, it has 3,610,628 KB free, and it remains `RUNNING`.
- Exact next action: commit the generalized one-shot lifecycle correction,
  preserve the same runtime candidate through a verification-only journey
  continuation, run one fresh retained stack attempt, and proceed from its
  first new boundary result.

## 05:41 IST Checkpoint

- The immutable Phase 1 product candidate remained
  `880bc08d5202c085bb3b3d277172967e1815b920` throughout diagnosis; no
  verification-only commit was falsely treated as a rebuilt product.
- The retained lifecycle now passes OpenBao, storage provisioning, Kratos
  migration and health, database baseline/authority/head migration, and cache
  seeding. The first current product edge is Core startup.
- The evidence harness now classifies Kratos output larger than 64 KiB in
  bounded memory, measures retained stream limits in UTF-8 bytes, and keeps
  only fixed categories and SHA-256 values. The complete synthetic suite is
  30/30 green and independent review found no P0-P2.
- Core startup evidence showed the process repeatedly restarting. Static
  candidate inspection identified the concrete configuration contradiction:
  invite-only owner signup is enabled before a pilot tenant exists, while
  startup required `ZAPNA_CORE_CATALOG_READ_TENANT_ID`. That tenant is
  server-issued only when the owner bootstrap commits, so hardcoding one would
  violate the journey.
- The narrow product repair now permits an empty tenant only during
  pre-bootstrap owner signup. Nonempty malformed/platform tenant IDs remain
  rejected, and generic customer/staff OTP remains unavailable until the
  bootstrap's server-issued tenant is bound. Focused Core and auth tests pass;
  independent high-risk review is pending.
- The cloud worker remains `RUNNING`.
- Exact next action: consume the product review, commit the approved Core
  bootstrap-mode repair, build a successor candidate exactly once, bind a new
  journey continuation to its artifact digest, and resume candidate runtime.

## 06:16 IST Material Transition

- The approved bootstrap-mode repair was committed and candidate
  `aac6951dcc8fa729f606585cc44cdcc22734ac40` was built once. Its immutable
  Core image is
  `sha256:b42cc9c28fe68a8f34b6468b5efc9a0e30fa014382aafdf3539daf7bcf4ac95e`.
  The unchanged Expo SDK 54 mobile artifact remains bound to its prior passing
  receipt; no unnecessary mobile rebuild was performed.
- The fresh candidate passed storage setup, Kratos migration/health, database
  baseline, authority cutover, and repository migration through head 030. It
  then stopped at cache upload transfer with the coarse label
  `cache-candidate-transfer`.
- Static evidence proves that label collapses transport, provider, IAM, KMS,
  and product failures into one category, so it does not justify the recorded
  `product` classification. I did not spend another product repair or blindly
  retry the stack.
- A fresh candidate-bound worker readback
  (`job-20260813T004450272Z-fd301f55`) proved rollback left zero candidate
  containers, volumes, networks, secrets, and server-issued identifiers.
- The journey correction is being tightened so it can consume only the actual
  failed worker status/logs plus that strict empty-state receipt. It derives
  the checkpoint mechanically and retains recomputable receipt, output,
  fingerprint, and state provenance. The focused execution-capsule suite is
  49/49 green; independent rereview is in progress.
- The cloud worker remains `RUNNING`.
- Exact next action: land the reviewed journey-control repair, mechanically
  correct the active edge to `evidence`, add one bounded transfer diagnostic
  that reveals transport versus provider status without retaining secrets,
  rebuild no product artifact, and resume candidate runtime from cache seed.

## 07:33 IST Material Transition

- The bounded retained-stack diagnostic now proves the cache upload reaches the
  TLS storage ingress and receives HTTP 504. A live candidate-bound observer
  then proved Caddy was waiting on Seaweed while Seaweed recorded two
  OpenBao/KMS permission denials. Postgres, Kratos, authority cutover, and
  repository migration through head 030 remained green.
- Exact inspection of the pinned Seaweed source found the missing authority:
  Seaweed calls `DescribeKey` before encryption, which reads
  `transit/keys/zapna-v2-029-upload`. Zapna's runtime token allowed only
  encrypt/decrypt, and its provisioning probe tested only encrypt.
- The narrow product repair grants read access to that one key metadata path
  and makes the existing runtime-token probe verify the read before encrypting.
  The focused OpenBao/Compose checks pass; no broader KMS, IAM, or verification
  framework work was added.
- The old `aac6951d...` candidate is correctly stale because this is a real
  runtime-policy change. No pilot data or server-issued identifier had been
  accepted yet, so successor journey `phase1-pilot-golden-v8` is active on
  candidate `df2b19249cb0822981a26685a5a79def653d4a68` before the 16-stage
  data journey begins.
- A small journey validator defect that blocked this exact successor start was
  repaired: historical failure corrections no longer claim unrelated later
  timed evidence edges. Its focused 27-test suite is green.
- The cloud worker remains `RUNNING`.
- Exact next action: finish the single fresh `df2b1924...` candidate build,
  rerun the retained stack, and continue immediately from its first new golden
  boundary.

## 08:33 IST Material Transition

- Candidate runtime is now green for the first of the 16 ordered stages on
  candidate `df2b19249cb0822981a26685a5a79def653d4a68`.
- The immutable Core image is
  `sha256:d6371285028b0b666164a3a5b294b73dad090620aa1373bf51fd7e00cea40987`.
  The retained stack has eight healthy services with repository migration
  head 030 applied.
- The same retained Core and database were transitioned from the synthetic
  provider fixture to the real file-backed MSG91 and Google configuration.
  The sanitized configuration digest is
  `da548beb528c9ad90fd2f612eb141e96d901e6be8742e6c72b361ae6449bb3a3`.
- Candidate-bound Core and Kratos endpoints return HTTP 200 through controlled
  local tunnels. The operator sign-in route also starts successfully against
  that Core.
- `zapna_pixel` is booted. Expo Go loaded the SDK 54 customer application, and
  Agent Device verified the real customer login screen with the “Log in with
  phone number” action.
- The journey has advanced to stage 2, `owner-bootstrap`, at check
  `invite-provisioned`. No pilot invitation, OTP, or server-issued supermarket
  identifiers have been recorded yet.
- The cloud worker remains `RUNNING`.
- Exact next action: provision the pilot invitation against the retained
  database, trigger the real MSG91 owner OTP, and continue through bootstrap
  and owner session resolution without resetting the candidate.

## 10:26 IST Material Transition

- Candidate `a354eb625ab69c1c81bb61c6eeee3d2c9a488d9a` is now bound to the
  active `phase1-pilot-golden-v9` journey. Its immutable Core image is
  `sha256:b19f3a3ffeb87807031f6c79e57f116823eee834c931e7e1949f54fa0c9abf34`.
- Candidate-runtime is complete: migration head 030 is applied, all eight
  retained services are healthy, real file-backed MSG91 and Google
  configuration is mounted, and the public Core health endpoint returns 200.
- Expo SDK 54 now bundles the candidate customer app on `zapna_pixel`.
  Agent Device verified both the real customer login UI and a direct Core
  health response from Android. The local blockers were an incomplete pnpm
  install and Metro's Windows fallback watcher; no product/runtime candidate
  bytes were changed to correct them.
- A fresh pilot invitation was created on the retained database. Its
  invitation ID is `289d5740-8bab-418e-bbad-5e26bd426cd9`; both the
  domain-separated phone HMAC and one-time invitation digest were independently
  verified without exposing the phone or secret.
- Real MSG91 owner OTP start returned HTTP 202. Signup attempt
  `fa8d8534-982f-494f-970b-5f8b10a8fa70` is in `otp_sent` state.
- The cloud worker remains `RUNNING`.
- Exact next action: receive the user-supplied OTP, verify it against the same
  attempt and invitation, commit the owner bootstrap, and resolve the owner
  session without resetting or changing candidates.

## 10:55 IST Material Transition

- Stage 2 remains `owner-bootstrap`. The first real owner OTP expired before
  verification; the retained invitation and server-issued signup attempt
  remain unchanged.
- A fresh signup-start probe on the same pending invitation returned
  `onboarding.invite_unavailable`. Durable worker job
  `job-20260813T050716486Z-0c8c3bc0` confirmed the seam without recording the
  phone, invite secret, OTP, or provider payload.
- The exact product edge is now recorded: an expired, unconsumed owner OTP
  strands the one allowed Phase 1 invitation instead of issuing a replacement.
- The narrow repair adds one bounded reissue. It archives the prior proof hash
  and expiry, updates the expired OTP row only under exact owner-onboarding
  authority, prevents any reissue after OTP verification, and adds
  authority-backed Postgres regressions for both the positive and verified
  negative paths.
- The focused Core compile and repository migration gate are green. Candidate
  `fdaaa4b1f81dcadc39ff3e90fcffa370a06f041f` is building on the warm cloud
  worker; the superseded intermediate build will not be deployed.
- The cloud worker remains `RUNNING`.
- Exact next action: run the new migration/regressions on the authority-backed
  worker, deploy the repaired candidate without resetting the retained pilot
  IDs, issue the replacement owner OTP, and complete owner session resolution.

## 12:15 IST Material Transition

- The expired-owner-OTP repair is independently approved and its
  authority-backed positive/negative integration coverage is green. The
  retained pilot invitation and signup attempt were preserved; no database
  reset or identifier replacement occurred.
- Deployment first exposed an authority-boundary gap at migration head 030.
  Candidate `b0960f7afee7d765a0d1a96aaf4695836dbad364` now re-attests that
  exact accepted head with an exact relation/ACL inventory before migration
  031. Its focused authority integration passed in durable worker job
  `job-20260813T062533184Z-b05f38c8`.
- An integration diagnostic had unintentionally revoked the retained
  migrator-to-owner membership. I restored that exact known membership,
  re-ran the authority cutover, and did not alter pilot product rows. This
  incident and repair are retained in the deployment evidence.
- Only Docker builder cache was pruned when the worker disk filled; retained
  containers, volumes, pilot data, and the running worker were preserved.
- The immutable rebuilt Core image is
  `sha256:7a2e25958b625e9f44f843e473eeb68fe44a66ee464478b42dd1e4debc460ddb`.
  Durable job `job-20260813T064330423Z-96ddc74e` applied migration 031,
  proved the same owner attempt remains `prepared`, recreated Core from that
  image, and returned all eight retained services healthy.
- The real replacement owner OTP was accepted by MSG91 in durable job
  `job-20260813T065321918Z-cae7f424`. It remains bound to the original signup
  attempt and a new opaque challenge; no phone, OTP, invitation secret, or
  provider payload was retained in the receipt.
- Successor journey `phase1-pilot-golden-v11` is bound to the deployed
  `b0960f7a...` runtime. The real quantity-bearing stock workbook is staged
  privately and byte-verified on the worker: 6,137 positive opening-stock
  rows, no duplicate item codes, no formulas, and no drawings.
- The VM was externally terminated between calls; I did not stop it. I
  restarted it immediately, and Docker restored the same retained volumes and
  all eight candidate services to healthy without a database reset.
- The cloud worker remains `RUNNING`.
- Exact next action: receive the newest SMS code from the user, complete the
  owner bootstrap with the same invitation and signup attempt, then establish
  the owner session and resolve the server-issued outlet.

## 13:10 IST Material Transition

- `phase1-pilot-golden-v11` is green through all six candidate-runtime checks
  and is mechanically paused at `owner-bootstrap/owner-otp-verified`. The
  candidate worktree remains clean at `b0960f7a...`; no speculative runtime
  change was made while the human-entered SMS code is pending.
- Android reachability was re-proven after the VM restart: Agent Device opened
  the SDK 54 customer bundle on `zapna_pixel`, displayed the real phone-login
  screen, and Chrome received a fresh HTTP 200 from the same retained Core
  endpoint.
- The real Phase 1 stock source is now selected and staged privately:
  `Item (3) (2).xlsx`, SHA-256
  `14ef3a9ec6c1f6142ce926032c941f2518d15fb51a770d2293abc5c572ddcae2`,
  313,279 bytes, 6,144 data rows, 6,137 positive opening-stock rows, no
  duplicate item codes, formulas, drawings, or defined names. The original
  workbook was not changed.
- A candidate-bound continuation is prepared on the worker for the exact real
  path: authenticated operator workspace read, signed stock-sheet upload,
  byte transfer, finalize, ClamAV/processing readiness polling, parse-run
  creation, and staged-row polling. It validates the workbook hash/size and
  emits only safe server identifiers, versions, states, and row counts; signed
  transfer material, cookies, device proof, and workbook contents are removed
  or kept private.
- The worker is still `RUNNING`; the retained eight-service stack remains the
  active product state. Exact next action remains the newest owner SMS code,
  followed immediately by owner bootstrap, owner login, store/outlet
  resolution, and execution of the prepared workbook path.

## 13:50 IST Material Transition

- The replacement owner OTP also expired before it was entered. A real resend
  against the same invitation and signup attempt then exposed a second,
  distinct product edge: recovery was unique per attempt/reason instead of per
  expired proof flow.
- Candidate `dab8f694a4749318f72f470e9dc34b46826ee951` now permits one
  recovery for each distinct expired, unverified proof hash while retaining
  the single recovery rule for an unstarted dispatch. Reissue after
  verification remains forbidden.
- Durable authority-backed job
  `job-20260813T075652540Z-ac4b13ef` passed both the repeat-expiry positive
  regression and the verified-attempt negative security regression on
  PostgreSQL 16.8. The authority head-031 regression also passed in
  `job-20260813T081306360Z-d737cdf6`.
- A previously misdirected integration-fixture cleanup had revoked the exact
  retained migrator-to-owner membership. The deployment restored only that
  reviewed catalog invariant; no supermarket, invite, signup-attempt, or
  other product row was changed.
- Durable deployment job `job-20260813T082014852Z-ecf1f300` quiesced Core,
  re-established authority at exact head 031, applied migration 032, replaced
  Core with immutable image
  `sha256:2df9df5c50e2006b1551b80f14975691a965378497f7bfcfbe708f95bcc43c9c`,
  and returned all eight retained services healthy. The original invitation
  and signup-attempt checkpoint is still present.
- The cloud worker remains `RUNNING`.
- Exact next action: rebuild the v11 candidate-runtime receipt from the live
  deployment, issue a fresh MSG91 owner OTP on the same attempt, and complete
  owner bootstrap before advancing to store/outlet configuration.

## 14:17 IST Material Transition

- `phase1-pilot-golden-v11` has completed and recorded all six
  `candidate-runtime` checks for candidate
  `dab8f694a4749318f72f470e9dc34b46826ee951`: source snapshot, immutable
  artifact, authority/migration head 032, real file-backed provider
  configuration, eight retained healthy services, and client reachability.
- The SDK 54 customer app was freshly observed on `zapna_pixel` at the real
  phone-login screen, and the local candidate endpoint returned HTTP 200.
  The mobile/API inputs are byte-identical to the prior candidate-bound
  Android artifact receipt.
- A fresh durable state read confirmed the same pending invitation and
  expired prepared signup attempt are still present; no replacement pilot
  supermarket or manual database handoff was introduced.
- MSG91 accepted a new owner OTP in durable job
  `job-20260813T084624599Z-cd18d541`. The journey is now at
  `owner-bootstrap/owner-otp-verified`, waiting only for the newly delivered
  human-entered code. The raw phone, code, invitation secret, and provider
  payload are not present in receipts.
- The cloud worker remains `RUNNING` with the retained product state intact.
- Exact next action: consume the newest owner SMS code, atomically commit the
  owner/tenant/store bootstrap, establish the owner session, and resolve the
  server-issued outlet.

## 16:57 IST Material Transition

- The same deployed candidate
  `dab8f694a4749318f72f470e9dc34b46826ee951`, immutable Core image, database
  head 032, retained database state, invitation, and signup attempt remain in
  use. Fresh journey `phase1-pilot-golden-v12` has re-recorded candidate
  runtime and is active at `owner-bootstrap/owner-otp-verified`; no product
  reset or replacement candidate was introduced.
- The worker VM was externally terminated during the OTP window. I did not
  stop it; it was restarted immediately, and the retained eight-service stack
  recovered without a database reset. The cloud worker remains `RUNNING`.
- MSG91 accepted a fresh owner OTP dispatch in durable job
  `job-20260813T111634920Z-a1d3ac2d`. The promptly entered code reached the
  real Zapna completion endpoint, but the endpoint returned
  `onboarding.signup_unavailable` before verification/bootstrap completed.
- A safe state read after that response proves the existing attempt is still
  `prepared`, one verification claim was recorded, and there are zero
  verification-failure, verified-OTP, and owner-bootstrap rows. No owner,
  tenant, or store was partially committed.
- An exact idempotent replay returned the stored failure without a second
  provider call; a later fresh-key attempt was rejected after the challenge
  expired. The transferred OTP file has been overwritten and archived, and
  no phone, OTP, provider token, invitation secret, or raw provider payload
  was retained.
- The first unresolved edge is now narrowly identified as MSG91 Widget
  verification/access-token validation versus Zapna's immediate verified-OTP
  database handoff. Exact next action: obtain a bounded, redacted provider
  outcome for the dispatched request, repair only the failing side, add one
  focused regression, rebuild once if runtime code changes, and resume the
  owner bootstrap before requesting another OTP.

## 17:27 IST Material Transition

- MSG91's account-owned Widget log proved the submitted code was correct and
  timely: OTP verification succeeded, while access-token verification was
  never invoked. The raw Widget log was reduced to structural/status evidence
  and overwritten.
- Root cause was a live provider response-shape mismatch. Zapna accepted the
  verification JWT only from `access-token`; MSG91's current SDK returns the
  successful JWT in `message`. A test-first compatibility repair now accepts
  both shapes, keeps the legacy field authoritative when both exist, and
  retains strict JWT character/length checks and provider-attested phone
  validation.
- The new regression failed with the original provider-unavailable result
  before the fix and passed afterward. Focused MSG91/auth, owner-onboarding,
  and Core compile checks pass. An independent bounded security review found
  no P0-P2 issue.
- Successor candidate
  `e5f9e07f3f92cee3ef599ebc8b0b1a3a0b7fefba` is deployed as immutable Core
  image `sha256:796a34d892c010aa0e0454b17a8436a0da61d344dfe9a3cf7e672eefce9a1ca0`.
  All eight retained services are healthy, database head remains 032, the
  client endpoint returns HTTP 200 with valid TLS, and the original owner
  attempt remains `prepared` with no verified proof or bootstrap.
- `phase1-pilot-golden-v12` is re-preflighted and active at
  `owner-bootstrap/owner-otp-verified`. MSG91 accepted a fresh OTP dispatch in
  job `job-20260813T115323566Z-8a223216`; it is bound to the same invitation
  and signup attempt. A one-shot completion helper is staged to scrub the OTP
  and secret-bearing request on both success and failure.
- The cloud worker remains `RUNNING`. Exact next action: consume the newest
  human-entered SMS code immediately, verify that MSG91 now records both OTP
  and access-token verification, and atomically commit the owner/tenant/store
  bootstrap.

## 17:48 IST Material Transition

- The repaired candidate, retained invitation, signup attempt, database state,
  and all eight healthy services remain unchanged. The cloud worker is still
  `RUNNING`.
- A fresh owner challenge was accepted in durable job
  `job-20260813T121802211Z-070030ba`. It is the only code that should now be
  used; no OTP value, phone, invite secret, cookie, or provider payload is in
  the receipt.
- The complete immediate handoff is staged on the worker: owner completion,
  a separate owner login challenge, session-context verification, and
  store-shell readback all retain the same server-issued identifiers.
  Transient OTP and secret-bearing request files are overwritten on success or
  failure.
- The next golden stage was inspected while waiting for human OTP input. A
  concrete product gap was found at
  `store-outlet-configuration/store-settings`: the current candidate has no
  callable Core/OpenAPI transport for legal, support, physical-address, and
  operating-hours facts. A narrow implementation is underway in an isolated
  worktree and has not changed the deployed candidate.
- The mandatory subsequent `staff-provisioning` stage also lacked its
  specified private executable command. A test-first, audited, PII-safe CLI
  was implemented and independently approved in isolated commit
  `d6618929`; live candidate execution remains intentionally deferred until
  the successor candidate is built.
- Exact next runtime action: consume the freshly delivered owner OTP
  immediately and atomically commit the owner/tenant/store bootstrap. Product
  implementation continues independently without resetting or replacing that
  state.

## 18:28 IST Hourly Progress

- The retained `e5f9e07f` stack and cloud worker remain `RUNNING`; no database
  reset, candidate swap, or new OTP dispatch occurred while the earlier
  challenge awaited human input and expired.
- The direct successor candidate now contains the private pilot staff
  provisioning command, persisted store-settings transport, transactional
  fulfilment-window materialization, the three Phase 1 delivery-window
  routes, and a freshly generated TypeScript client. Deferred pickup/close
  operations remain unpublished.
- An independent bounded review found one executable blocker: the pilot owner
  lacked the exact delivery-window capability leaves. Additive migration 034
  now grants only the required runtime table privileges, extends future owner
  bootstraps, and backfills only already-bootstrapped initial owners through
  the established forced-RLS platform context. The temporary backfill helper
  is revoked and dropped transactionally. The rereview found no remaining
  P0-P2 issue in that boundary.
- The existing operator Settings UI now lists and creates server delivery
  templates. The donor customer cart sheet retains its layout and rows but
  replaces local generated slots with server-issued slot IDs and versions
  bound to the confirmed address, store, and outlet. Focused operator and
  customer tests and both application typechecks are green.
- Core fulfilment, checkout, API, HTTP-server, serviceability, authority
  boundary, and generated-client drift checks are green. V2-029's database
  migration gate is 16/16 green; V2-071 does not have a standalone database
  gate, so the new migration has focused static and authority-backed
  integration coverage ready for the cloud worker.
- Exact next implementation action: finish the operator commercial
  activation proof source, run the candidate-bound authority/migration tests,
  build one successor image, and resume the owner bootstrap on that candidate
  with a fresh human-timed OTP.

## 19:16 IST Hourly Progress

- Candidate `531dc6cb061442945f99895c773c149c937595cd` is deployed on the
  retained pilot stack with database head `202608130034`. All eight services
  remain healthy, the cloud worker remains `RUNNING`, and
  `phase1-pilot-golden-v13` has a green candidate-runtime stage and is active
  at `owner-bootstrap/invite-provisioned`.
- The same server-issued invitation and signup-attempt identifiers remain in
  use. One controlled expired-challenge rearm was accepted by the real
  retained Core; the attempt is waiting for a newly delivered human OTP. No
  database reset, replacement invitation, duplicate owner, or manual database
  handoff occurred.
- The next direct golden blocker, commercial-activation strong proof, now has
  an end-to-end source implementation: Core-proxied Kratos TOTP enrollment,
  confirmation, and challenge-bound proof evidence; an HttpOnly secure cookie
  rotation; and the operator Settings proof dialog. TOTP material, session
  tokens, and provisioning data remain transient and are excluded from JSON,
  logs, and durable idempotency responses.
- A bounded security correction now makes the Kratos client refuse redirects
  internally so its session header cannot cross origins. Rotated-session
  authentication uses a distinct deterministic idempotency key and requires
  an unexpired, TOTP-authenticated session bound to the original actor,
  tenant, session, device, and challenge.
- Fresh focused Core auth, production wiring, API, HTTP-server, Kratos
  configuration, OpenAPI drift, generated-client typecheck, operator
  typecheck, and all 102 operator tests are green. The final independent
  bounded review is in progress; no broad verification-framework work is
  being added.
- Exact next actions: commit and build this successor after the bounded review,
  preserve the existing database and owner identifiers during deployment,
  complete owner OTP/session resolution with the next fresh human code, then
  execute store/outlet configuration and staff provisioning in journey order.

## 19:41 IST Golden-Stage Transition

- The two remaining commercial-activation blockers are repaired without
  weakening mobile compatibility controls. Shared challenge create/verify now
  authenticates before its lifecycle guard; only the persisted
  `auth_device_binding.client_surface=operator_web` can receive the web
  exemption. A caller-supplied surface header cannot grant it.
- The same production resolver now preserves the route's
  `customer_or_staff` contract for customer and tenant-member sessions, while
  the three TOTP enrollment/evidence routes remain tenant-member-only and
  require their exact owner/action authority.
- Focused regressions prove that a mobile-bound session cannot spoof the
  operator-web exemption, a customer can still create a shared step-up
  challenge, and a customer cannot enter owner TOTP enrollment. The focused
  Core auth/API/HTTP/production tests, all 102 operator tests, operator
  typecheck, and V2-026 generated-client drift check are green.
- Exact next actions remain candidate execution, not framework work: finish
  the bounded rereview, commit and build the successor, restart only the
  candidate Core/Kratos services against the retained database, then resume
  the live owner OTP/session boundary with all existing server identifiers
  preserved.

## 20:04 IST Golden-Stage Transition

- Successor candidate
  `4f0082addb1c715981f85be463600ad5abc5fd0c` is now deployed against the
  retained pilot database. Its Core image is
  `sha256:158d3a990908b391ab7ca4d662b407fc9c179c76794bc2aeb8f44e1dac1a147b`;
  all eight services are healthy and the cloud worker remains `RUNNING`.
- Candidate preflight and the complete `candidate-runtime` stage are green in
  `phase1-pilot-golden-v14`. The database remains at migration head
  `202608130034`; the invitation, signup attempt, tenant bootstrap state, and
  prior server-issued identifiers were preserved without a reset or manual
  database handoff.
- The journey is active at `owner-bootstrap/owner-otp-verified`. Its existing
  owner invitation and signup attempt remain unconsumed and unbootstrapped.
  The last human-timed OTP expired while the successor deployment and
  candidate binding completed, so it will not be replayed.
- Private execution helpers now cover the immediate continuous handoff:
  completing owner signup, starting a separate operator login OTP, verifying
  the resulting HttpOnly session and device proof, and reading the same
  server-issued owner, tenant, store, and outlet through session context and
  store shell. Secret-bearing request files and OTP files are scrubbed; only
  sanitized IDs and states are eligible for journey evidence.
- Exact next action: when the human is present, issue one fresh owner-signup
  OTP, consume it immediately, issue the separate operator-login OTP, and
  finish the owner session/store-shell checks before entering store/outlet
  configuration.

## 20:45 IST Golden-Stage Transition

- Candidate `4f0082addb1c715981f85be463600ad5abc5fd0c`, its immutable
  Core image, retained database, and all server-issued pilot identifiers remain
  unchanged. The cloud worker is still `RUNNING`.
- The first resend attempt returned `onboarding.invite_unavailable` before any
  provider call. A bounded, PII-free state read proved the invitation is still
  pending and unexpired, the signup attempt and prior OTP are expired, and
  there are zero verified-OTP and owner-bootstrap rows.
- The cause was isolated to the private resend helper reusing the prior
  idempotency key after that challenge expired. Only that control key was
  overwritten and removed; no candidate byte or product row changed.
- Durable job `job-20260813T151434102Z-0066e7fe` then passed and MSG91 accepted
  a fresh owner-signup OTP dispatch on the same invitation and signup attempt.
  No phone, OTP, invitation secret, or provider payload is present in the
  receipt.
- Exact next action: consume the newest human-entered code immediately,
  atomically commit the owner/tenant/store bootstrap, then issue and consume
  the separate owner-login OTP to establish the retained session and resolve
  the server-issued outlet.

## 21:20 IST Golden-Stage Transition

- The owner-signup OTP was verified and the retained database atomically
  committed the invited owner, tenant, and store bootstrap. Durable job
  `job-20260813T152520856Z-6cb47b29` passed; no OTP, phone, invitation secret,
  session token, or provider payload was retained in journey evidence.
- The separate owner-login send initially returned
  `auth.provider_unavailable_fail_closed`. The first broken edge was the
  production OTP constructor incorrectly requiring a catalog tenant before
  dynamic owner/operator lookup. Customer registration already fails closed
  in its actual tenant-required branch.
- Successor candidate
  `5d39c17f588364dfbde26246b31fdb3aa2a925f3` removes only that unrelated
  constructor gate and adds one focused regression proving both owner-login
  construction and blank-tenant customer fail-closure. Independent bounded
  review approved the repair.
- The new Core image
  `sha256:7b85203d9a0a168a5730071687445babae40e781053412e7e56ed7e9702297ff`
  is running against the same retained database. All eight services are
  healthy, migration head remains `202608130034`, candidate-runtime was
  replayed green, and the worker remains `RUNNING`.
- Durable job `job-20260813T155005253Z-8f625203` successfully dispatched the
  fresh, separate owner-login OTP. Exact next action is to consume that newest
  human-entered code immediately, establish the HttpOnly owner session/device
  proof, resolve the same owner/tenant/store plus server-issued outlet, and
  advance to store/outlet configuration.

## 21:29 IST Human-Auth Checkpoint

- The fresh owner-login OTP expired without a human-entered code. No repeat
  text was generated unattended, and no owner/session/product row was changed.
- Candidate
  `5d39c17f588364dfbde26246b31fdb3aa2a925f3` remains exactly bound and all
  eight retained services are healthy. The cloud worker remains `RUNNING`.
- The real workbook was reverified at its expected SHA-256. The 95 approved
  product-image files were verified, extracted under a private worker path,
  and the transferred archive was removed after successful extraction; the
  recoverable local source archive remains available.
- The immediate store-settings, serviceability, commercial activation,
  delivery-window, workbook, mapping, review/publish, and private
  operator/picker/rider provisioning runners are staged. The staff path
  requires three distinct approved real phone inputs and uses only the
  audited private command; it performs no manual database handoff.
- Resume condition: the human replies `ready`; issue exactly one new
  owner-login OTP and consume it within five minutes. The journey remains at
  `owner-bootstrap/owner-session-resolved`.

## 04:11 IST Worker-Lifecycle and Autonomous-Lane Checkpoint

- The prior worker shutdowns were traced to the Compute Engine scheduling
  policy: `maxRunDuration=14400` seconds with termination action `STOP`.
  Operation history recorded them as system `compute.instances.deferredStop`
  events exactly four hours after each start.
- The execution-wave owner performed one controlled stop solely to clear that
  scheduling policy, then restarted the worker. The instance is now
  `STANDARD`, non-preemptible, `onHostMaintenance=MIGRATE`, with
  `automaticRestart=true` and no maximum run duration or automatic termination
  action.
- Worker `zapna-v2-029-test` is `RUNNING`; all eight retained candidate
  services returned healthy after restart. No candidate image, retained
  database state, pilot identifier, or migration head changed.
- All eight retained containers use Docker restart policy `unless-stopped`, so
  the enabled Compute Engine automatic restart also restores the candidate
  services after an infrastructure reboot without an agent-issued stop/start.
- The human is temporarily unavailable for OTP entry. No new OTP will be
  requested or sent during that window, and the expired prior code will not be
  replayed.
- Work continues on candidate-bound tasks that do not require human
  authentication: Expo SDK 54 Android startup and root-screen verification on
  the `zapna pixel` emulator, retained-worker health, and already-staged
  successor inputs. The stopped owner-session edge remains preserved and will
  resume only when a fresh OTP can be consumed immediately.

## 04:45 IST Candidate-Bound Android Checkpoint

- Candidate `5d39c17f588364dfbde26246b31fdb3aa2a925f3` remained
  source-clean and exactly runtime-bound throughout this independent lane.
  No phone number was entered, no OTP was requested, and no retained product
  state changed.
- Durable worker job `job-20260813T224908789Z-eaedd049` passed the V2-050 Expo
  gate, the generated API-client typecheck, and the Customer, Picker, and Rider
  app typechecks against the exact candidate snapshot.
- After removing a cross-worktree dependency junction and a cached Expo Go
  manifest, all three SDK 54 apps were loaded from their own frozen-lockfile
  candidate dependency graph on `zapna pixel`.
- Customer rendered the Zapna root and transitioned locally to phone entry
  with `Continue` disabled. Picker rendered `Start your picking shift`; Rider
  rendered `Start your delivery shift`. Both staff apps kept
  `Send verification code` disabled with empty input.
- The Android bridge wedged once during recovery. Agent Device's diagnostic
  path isolated it to the local emulator/ADB process; the `zapna_pixel`
  emulator was cold-booted and the final three app proofs completed. The
  device session and only the three task-owned Metro processes were then
  closed.
- The cloud worker remains `RUNNING`, and a fresh count-only probe confirms all
  eight retained candidate services are healthy. The worker was not stopped
  or restarted during Android validation.

## 04:49 IST Android Artifact Checkpoint

- Durable worker job `job-20260813T231719775Z-513bde5b` built fresh Android
  Expo exports for all three SDK 54 apps from candidate
  `5d39c17f588364dfbde26246b31fdb3aa2a925f3`.
- Content digests are
  `customer=2080eb1fc0989566f1adaec7876ac4c41e9669502056e0867579489ccd7eb629`,
  `picker=6a65ba127424f332b4b336cf90e4750610a621205c0e87d90396ea9f1d55d427`,
  `rider=2dc7693f9034e7edf937b85b2ba9a4492e4555ba61adacdabd137c950ae94255`,
  and combined
  `cee4e783b6b481331c0779350c33d808a5b68626f524806e32d4c58a24682489`.
- The artifacts remain on the worker under the candidate-specific private
  artifact root for later install/release evidence. No retained service,
  database row, provider request, or OTP state changed.

## 04:55 IST Operator-Web Checkpoint

- The exact candidate operator dashboard served `/operator/sign-in` on a fresh
  task-owned port with HTTP 200. Server-rendered output contained the operator
  sign-in and phone-number UI; no credentials were entered and no OTP request
  was made.
- Codex Chrome control could not initialize its local browser kernel, so no
  live Chrome screenshot is claimed. This is a browser-tool evidence gap, not
  a dashboard runtime failure.
- Durable worker job `job-20260813T232217438Z-b1985d85` passed the operator
  dashboard typecheck and optimized Next.js production build. All seven
  expected routes, including `/operator/sign-in`, `/operator/imports`,
  `/operator/catalog`, `/operator/orders`, and `/operator/settings`, were
  generated. The candidate build content digest is
  `d9145d857d5a2bbee834838ea5573da7c965ae61cf5ff0e8e3327a4f32ffa34e`.
- The task-owned dashboard process and build output were removed after proof;
  the candidate worktree remains clean. The retained cloud worker and its eight
  healthy services remain running.

## 05:02 IST Private HTTPS Edge Checkpoint

- The retained compose stack already published candidate TLS on VM port 443,
  but the worker firewall allowed IAP only to SSH port 22. This prevented the
  browser/device endpoint path despite all eight containers being healthy.
- A narrowly scoped firewall rule, `zapna-v2-029-iap-https`, now permits only
  TCP 443 from Google's IAP range `35.235.240.0/20` to the existing
  `zapna-v2-029-worker` target tag. No public-source rule was added.
- A local IAP tunnel to port 443 completed successfully. Using the candidate CA
  and exact SNI/hostname `images.example.test`, TLS verification returned zero
  errors and `GET /health` returned HTTP 200.
- This closes the retained-host private endpoint exposure seam for later
  Chrome/device execution. It did not send an OTP, alter product state, restart
  the worker, or expose any service publicly.

## 05:46 IST Autonomous Serviceability Successor Checkpoint

- No OTP was requested or consumed while the human was unavailable. Journey
  `phase1-pilot-golden-v14` remains preserved at
  `owner-bootstrap/owner-session-resolved`; none of its retained product rows
  or identifiers were rewritten.
- Successor source
  `b91b051ce9a5691a0ce8416c188d2ba99cdea9b1` adds authenticated
  `GET /v1/operator/serviceability/policy`, generated-client support, and
  operator-settings readback so persisted center, radius, and version survive
  a browser refresh.
- The first authority-backed execution exposed the pre-existing first-create
  defect directly: PostgreSQL treated unqualified `store_id` and `outlet_id`
  in the V2-014 PL/pgSQL update as ambiguous output-column references. Additive
  migration `202608140035_v2_014_serviceability_policy_qualification.sql`
  replaces the function with exact qualified predicates; no retained database
  was changed during diagnosis.
- Correctly candidate-bound durable receipts
  `job-20260814T001409537Z-ac5cf8db` and
  `job-20260814T001458950Z-16d97dd6` passed exact authority re-attestation at
  heads `202608130034` and `202608140035`, followed by the real Postgres
  configure, authenticated read, idempotent replay, and version-conflict
  regression.
- Candidate build receipt `job-20260814T001531323Z-f6f071cf` produced
  linux/amd64 Core image
  `sha256:9882e59636103118bd1a4ac6c78c59d8c6126806a47133a6c498f8aaa418211b`.
  API generated-client drift remains green. Provisional receipts created with
  an assumed expanded SHA were discarded and are not evidence.
- The existing retained candidate stack was not rebuilt, restarted, or
  stopped. Worker `zapna-v2-029-test` remains `RUNNING`; all eight retained
  services remain healthy. The successor image is prepared for the next
  mechanically bound candidate execution when the stopped owner-auth edge can
  resume.

## 06:18 IST Candidate V15 And Human-Proof Boundary

- Successor candidate
  `b91b051ce9a5691a0ce8416c188d2ba99cdea9b1` is now the exact retained Core
  image. Durable receipts `job-20260814T002755497Z-a63df4d0`,
  `job-20260814T003227112Z-f2569246`, and
  `job-20260814T003316819Z-4d215fe4` prove the image binding, migration head
  `202608140035`, eight healthy retained services, mounted real provider
  inputs, and the private TLS endpoint.
- `phase1-pilot-golden-v15` completed all six candidate-runtime checks and
  advanced to owner bootstrap. Fresh candidate-bound readbacks
  `job-20260814T003757066Z-f1aede9d` and
  `job-20260814T004054244Z-b278ff47` revalidated the persisted invitation,
  exact phone/proof-flow binding, verified OTP handoff, bootstrapped owner,
  tenant, store, and sole setup-state outlet without requesting another OTP.
- The journey is truthfully `EXTERNAL_BLOCKED` only at
  `owner-bootstrap/owner-session-resolved`: issuing a fresh owner session
  requires one live human proof. No repair or reset budget was consumed, and
  no OTP or session secret was retained.
- The v15 one-send login runner is staged privately on the worker but remains
  unexecuted. It gives the next attempt a fresh idempotency identity, replays
  instead of resending on retry, scrubs the OTP/request material, and hands
  the successful cookie to the already-prepared configuration-stage runners.
- Read-only successor readiness receipt
  `job-20260814T004600835Z-5234c16e` confirms the retained pilot scope has not
  yet configured store settings, serviceability, commercial pricing,
  delivery-window templates, or staff assignments. Those exact runners are
  syntax-checked and staged for execution after the single owner login.
- Worker `zapna-v2-029-test` remains `RUNNING` with eight healthy services.
  `/root` is the only active agent; no worker stop or restart was issued.

## 07:12 IST Device And Post-Session Execution Checkpoint

- No OTP was requested, sent, entered, or consumed during this interval.
  Journey `phase1-pilot-golden-v15` remains preserved at the single external
  boundary `owner-bootstrap/owner-session-resolved`, with zero repair attempts.
- A local-only HTTP bridge now exposes the existing candidate TLS endpoint to
  Android emulator `zapna_pixel`; it preserves the candidate SNI/CA upstream
  and does not expose or mutate the cloud worker. Candidate `GET /health`
  returned HTTP 200 from both the host and emulator.
- Expo SDK 54 picker, rider, and customer apps were launched through Expo Go
  and inspected with Agent Device. Picker and rider rendered their real
  staff-only phone-login screens; customer rendered its production splash and
  phone-login form. No phone number was entered, and all send/continue actions
  remained untouched.
- The worker now has syntax-checked, candidate-bound successor runners for the
  full store/outlet stage and workbook upload/scan. The store runner chains
  persisted store settings, serviceability readback, delivery windows, and
  TOTP-backed commercial activation. The upload runner is bound to the retained
  real workbook (313279 bytes; SHA-256
  `14ef3a9ec6c1f6142ce926032c941f2518d15fb51a770d2293abc5c572ddcae2`)
  and keeps transfer credentials and workbook bytes out of journey evidence.
- The next owner login still needs one live human SMS proof. After that one
  proof, store/outlet configuration and commercial step-up are autonomous;
  later staff sessions will separately require the real staff phone identities
  and their human OTP proofs.
- Worker `zapna-v2-029-test` remains `RUNNING`; no stop, restart, prune, or
  lifecycle mutation was issued. `/root` remains the sole active operator.

## 07:58 IST Atomic COD Checkout Source Checkpoint

- No OTP was requested, sent, entered, or consumed. The retained v15 worker,
  eight-service stack, tunnels, and persisted owner state remain untouched at
  `owner-bootstrap/owner-session-resolved`.
- A direct later-stage golden blocker was closed in successor source: the
  customer payment screen previously stopped after choosing a method and
  explicitly submitted no order, while the existing server checkout preview
  service had no HTTP/OpenAPI transport.
- Core now exposes authenticated, idempotent
  `POST /v1/customer/checkout/preview`, bound to the confirmed customer
  address, server-issued delivery-window version, and trusted store/outlet
  scope. The generated TypeScript client is current.
- The Expo SDK 54 customer screen preserves only Phase 1 COD, keeps one stable
  preview/admission idempotency pair across a retry, admits only the
  server-issued quote, validates the confirmed order projection, clears the
  local cart after success, and opens the existing real order tracking route.
  Deferred payment methods remain hidden.
- Fresh bounded checks passed: full Core `orderroot`, `api`, and `httpserver`
  packages; two checkout transport tests; three persisted-order/adoption
  source contracts; customer-app and generated-client typechecks; API drift
  9/9; and diff whitespace validation.
- An earlier broad local test batch exceeded its orchestration timeout without
  producing a product failure; the same affected seams were then rerun as
  bounded commands and all passed. No verification-framework work was added.
- These runtime-affecting source changes are not deployed to the retained v15
  stack. They require a new candidate build/binding before the later customer
  checkout stage, but they do not disturb the current human-proof checkpoint.

## 08:07 IST Checkout Candidate Artifact Checkpoint

- The atomic COD checkout seam is committed as successor
  `682eb4537c94bb13ff667398cb035282d4faceb4`.
- Durable worker job `job-20260814T023017837Z-d588e17e` built its linux/amd64
  Core image as
  `sha256:ea206d6f60699c36907eea5f3f0c9974ade10175dea44e47223d9f59c9e4ed11`.
  A preceding build submission stopped before extraction because its
  conservative free-space guard required 8 GiB while 7,702,328 KiB was
  available; the threshold was narrowed to 5 GiB and no image, container,
  volume, or retained service was deleted.
- The customer Expo SDK 54 Android export completed outside the checkout and
  repository trees: 111 files with deterministic content digest
  `0ba1416723aa648c0a298f2494e2276aecf8b449e568704c7c2f7e5f27d1e4d3`.
  Customer Expo Doctor passed 13/13 and EAS validation passed 26/26.
- The downstream real-order chain remains source-green: the operator order
  board passed 3 tests and typecheck; picker passed 12 tests and typecheck;
  rider passed 13 tests and typecheck; and Core's partial-unavailable COD
  lifecycle through exact collection and delivery passed.
- The retained v15 compose project still has exactly its eight intended
  services healthy, and the worker remains `RUNNING`. The new image was built
  side by side and was not deployed, so the owner/session product checkpoint
  remains intact.
- No OTP was requested, sent, entered, or consumed. The only current golden
  execution boundary remains the human owner-session proof; autonomous
  implementation and artifact preparation continue around it.

## 08:24 IST Routed Payment Correction

- No OTP was requested, sent, entered, or consumed. The retained v15 worker,
  eight-service stack, tunnels, and owner/session checkpoint remain untouched.
- Post-build route tracing found that `/payment` renders the captured donor
  `PaymentCloneRoute`, while the first checkout implementation had wired the
  disconnected native `PaymentMethodsRoute`. The earlier Core API/image
  evidence remains valid, but its customer mobile export did not prove a
  reachable order-placement action and is superseded.
- Successor `c5801385f6249a56f1058e9065bc974a3acd5c16` replaces the donor
  screen's inert UPI row with one visible COD action. Deferred captured payment
  providers remain in the document but hidden. The WebView can emit only the
  exact literal `{type: checkout, paymentMethod: cod}`; native code derives the
  current address, store, outlet, delivery-window version, bill,
  serviceability, idempotency, and authenticated API transport.
- Ambiguous transport, in-progress, and projection failures retain the same
  preview/admission idempotency pair to prevent a duplicate order. Only
  validation or business conflicts that prove no order was admitted rotate the
  pair for a corrected retry.
- Fresh bounded verification passed: checkout transport 3/3, routed cart
  source 8/8, WebView boundary 36/36, captured-document contract 19/19,
  adoption 12/12, customer and generated-client typechecks, Expo Doctor 13/13,
  EAS validation 26/26, API drift 9/9, injected-JavaScript parsing, and diff
  whitespace validation.
- A fresh Expo SDK 54 Android export from that exact commit contains 111 files
  with path-and-content digest
  `48bdde5a9bab18f301937ad4775433eb9a64f6ba9e755ea8cf30bbd7db12872e`.
  The candidate runtime-input digest is now
  `efda99bd5e0197d642982d5c7043357120b026c1e581ec093f7774a02aaf354c`.
  It is prepared side by side and is not deployed while the live journey
  remains externally blocked at owner session resolution.

## 08:38 IST Candidate V16 Promotion

- Candidate `c5801385f6249a56f1058e9065bc974a3acd5c16` is now the exact
  retained Core image
  `sha256:c5fd2bd285be18fe01e3e235cdccd61695d58a1e39f1551c50990791a7758194`.
  Durable build and promotion jobs are
  `job-20260814T025657063Z-fcf102c0` and
  `job-20260814T025925275Z-13d13ba1`.
- The promotion recreated only the Core container and carried an automatic
  rollback to the prior image. Postgres, Kratos, storage, OpenBao, ClamAV,
  variant cache, tunnels, and the worker VM were not restarted. All eight
  retained services are healthy; private `/health` returns 200 and the new
  checkout route rejects an unauthenticated probe with 401 rather than 404.
- Fresh candidate-bound state job
  `job-20260814T030221000Z-823c5213` proves the same invitation and signup
  attempt still have one verified handoff and one committed bootstrap. An
  earlier read-only assertion job failed because it guessed the attempt's
  internal state label; it made no mutation and was replaced by the exact
  projection.
- Journey `phase1-pilot-golden-v16` completed all six candidate-runtime
  checks and replayed the four persisted owner-bootstrap checks from fresh
  state plus their original receipts. It is truthfully `EXTERNAL_BLOCKED`
  only at `owner-session-resolved`, with zero repair attempts and checkpoint
  digest `85e797d57c03f9b2335272e843b07f093556451ae6bc472ad1f9c316c55c2d77`.
- Three candidate-image-asserting resume runners are staged and syntax-checked
  on the worker: one idempotent owner-login send, one verify, and the immediate
  store/outlet stage. None was executed, so no OTP was requested. The worker
  remains `RUNNING`; no worker start, stop, restart, or cancellation command
  was issued.

## 08:42 IST Three-App Candidate Set And Worker Retention

- Candidate `c5801385f6249a56f1058e9065bc974a3acd5c16` now has fresh Expo
  SDK 54 Android exports for all three apps. Portable path-and-content digests
  are customer
  `bf87014dc23cbc2d6f75428a592801e15452c66a300ab57fc814ec10b13a6637`,
  picker
  `c16cf4e41a4bb8bd1d968188946402bb185bfeb776255f534bc62d146a08b887`,
  and rider
  `df4b3b506f3bfc5566b26edeaf54de6e6de474afd963b783bd1abaf996abdd77`.
  The combined deterministic three-app digest is
  `c2c1ff443b33ed74b36802e96f7be738c8be47dda441914d59e8de56ba51488b`.
- Picker passed 12/12 focused tests and typecheck; rider passed 13/13 focused
  tests and typecheck. Both Expo Doctor and EAS validation gates passed.
- A read-only Compute Engine audit shows the earlier worker interruption was
  an explicit `compute.instances.stop` API request, not a crash or provider
  eviction. It used the same privacy-scrubbed authenticated-principal
  fingerprint as the workstation's active `gcloud` account and was followed
  by an explicit start about one minute later. No stop request has occurred
  since.
- Root retains sole lifecycle control within this task. No worker stop,
  restart, delete, or cancellation command will be issued while useful
  implementation or verification remains. The worker is still `RUNNING`.
- The user is unavailable for OTP entry. No OTP-dependent command was run;
  autonomous work continues on candidate-bound downstream preparation without
  changing the persisted owner/session checkpoint.

## 09:12 IST SDK 54 Device Entry-Surface Proof

- Agent Device `0.19.3` ran the exact candidate app manifests on the booted
  Android emulator `zapna pixel`. Every manifest is SDK 54, resolves to the
  `zapna-phase1-successor` worktree, and uses the retained API bridge
  `http://10.0.2.2:18081`.
- Customer rendered its real captured login screen and exposed the accessible
  `login-primary` phone-login action. Picker rendered its staff sign-in screen
  with a disabled verification action until a valid phone is entered. Rider
  rendered its separate staff sign-in screen after a clean Expo Go relaunch.
  No phone value was entered and no verification action was pressed.
- Customer and picker produced interactive accessibility snapshots. Rider's
  final screen is visually proven by screenshot; Android's hierarchy capture
  timed out while the app UI remained busy, so it is not misreported as
  semantic evidence.
- The first rider load encountered an Expo Go host-shell ANR after the emulator
  had sequentially loaded the much larger customer bundle and picker bundle.
  Closing only that local Expo Go session and relaunching the already-compiled
  rider bundle removed the ANR; the clean launch showed no fatal JavaScript
  error and reached the rider login screen.
- This pass used no OTP, did not mutate retained backend state, and did not
  issue any cloud-worker lifecycle command. The worker remains `RUNNING`.
- Five additional v16 successor runners are staged mode `0500` on the worker
  for staff provisioning, workbook upload/parse, mapping/import,
  review/publish, and image/catalog visibility. Each refuses to run unless the
  retained Core container is exactly
  `sha256:c5fd2bd285be18fe01e3e235cdccd61695d58a1e39f1551c50990791a7758194`;
  local and remote SHA-256 values match and all scripts pass `bash -n`.
- The runners were prepared only; none executed. The worker contains no staff
  phone inputs (`0/3`) and no v16 owner cookie, so the implementation neither
  invented pilot identities nor bypassed the human owner-session boundary.
- A status-only unauthenticated smoke against the live c580 Core proved 18
  later-stage routes are mounted and fail closed with 401 rather than 404/405:
  workspace, store settings, serviceability, commercial settings, fulfilment
  windows, stock upload, catalog import/read, Google location lookup, server
  cart, checkout preview, COD admission/readback, operator orders, picker
  tasks/actions, and rider tasks/actions. No authenticated or mutating request
  was made.
- The retained real input inventory is intact: the stock workbook is 313,279
  bytes with SHA-256
  `14ef3a9ec6c1f6142ce926032c941f2518d15fb51a770d2293abc5c572ddcae2`;
  the 95 WebP product images total 2,802,170 bytes with aggregate SHA-256
  `3b5b788e6668345bd255720be1d247700c82c4ec8a87dd1e5097a4dfbc8f0a04`.
  All eight v16 candidate runners are executable, and `/var/tmp` has
  6,080,756 KiB free. No raw workbook, image, credential, phone, or session
  material was read into evidence.

## 09:29 IST COD Successor Chain Audit

- The exact c580 candidate's COD path is connected across persisted Core state
  and all four consumer surfaces. Admission writes `commerce_order` and its
  picking task; picker `pack` creates the delivery task; rider actions update
  that same order; customer, operator, picker, and rider reads all project from
  those shared tables.
- The customer payment route submits the server-issued quote to
  `POST /v1/customer/orders`, refreshes the server order store, and routes to
  the real polling order screen. The operator board reads
  `GET /v1/operator/orders`; picker and rider use their generated task/action
  routes with stable caller-owned idempotency keys.
- Persisted authority matches every boundary: customer order admit/read,
  operator order read, picker read/claim/update/pack, and rider
  read/claim/update/pickup/COD/deliver/fail leaves are present in the
  corresponding customer, owner-session, and staff provisioning authorities.
  No disconnected transport or guaranteed 403 seam was found, so the runtime
  candidate was not changed or rebuilt.
- Fresh verification passed: Core `internal/orderroot`; customer checkout,
  order adapter, tracking, and checkout-gate tests (12/12); operator order
  board (3/3); picker (12/12); rider (13/13).
- Journey v16 remains exactly bound to
  `c5801385f6249a56f1058e9065bc974a3acd5c16` with no dirty successor paths.
  Its only active boundary remains the deliberately external
  `owner-session-resolved` check. No OTP was requested or consumed. The worker
  remains `RUNNING`, and no lifecycle command was issued.

## 09:37 IST Same-Day Fulfilment Window Repair

- A concrete next-stage timing blocker was found without changing the retained
  candidate. The operator UI defaulted the first two-hour delivery window to
  tomorrow at 10:00 with a 60-minute order cutoff. That made the eventual
  picking task unclaimable until tomorrow's fixed one-hour picking release, so
  the golden journey could not advance from COD admission to picker fulfilment
  in one sitting.
- The repair is isolated from c580 on branch
  `codex/golden-same-day-window`, commit
  `09f48af890df4afa7284b04b855a48447963176e`. During normal operating hours,
  the UI now proposes a same-day window 30 minutes ahead with a 10-minute
  order cutoff. The slot is still bookable when configured, while its fixed
  picker release has already opened. Backend timing, authorization, and
  persistence rules were not changed.
- The regression was observed red against the old 60-minute cutoff and green
  after the two-file UI correction. The full operator dashboard suite passes
  104/104, focused TypeScript compilation passes, selected changed-path
  verification passes, and the isolated worktree is clean.
- The fix is intentionally not promoted to the live candidate while owner
  session state is externally blocked. Candidate c580, its persisted
  identifiers, Core image, journey checkpoint, and running worker remain
  unchanged. No OTP or worker lifecycle command was used.

## 09:56 IST Successor Candidate Binding Without OTP

- The same-day-window repair was fast-forwarded onto successor candidate
  `09f48af890df4afa7284b04b855a48447963176e`. A fresh tracked-only source
  archive was copied to the retained worker and verified by durable job
  `job-20260814T041159939Z-bae3d6eb`.
- Durable job `job-20260814T041244324Z-0a1fab3d` proved the complete Core and
  v2-029 runtime inputs are byte-identical to c580
  (`37eaffa26f367fd4d1ebc2d8289987cae1f574c24168bc31a87bcad2bd7a6b4f`).
  The successor therefore retains the exact Core image
  `sha256:c5fd2bd285be18fe01e3e235cdccd61695d58a1e39f1551c50990791a7758194`;
  only the operator dashboard artifact changed.
- The production operator build passed with 128 files, 77,600,780 bytes, and
  artifact digest
  `sha256:dca184eb1d9109ef8a31f3ba9efc413e40a36cb7c59067a8e4f6ec1a62707cc6`.
  A bounded local production-host probe returned HTTP 200 for both
  `/operator/sign-in` and `/operator/settings`, then the probe process was
  removed.
- Durable job `job-20260814T041802047Z-e9b65b90` re-attested the retained
  project with exactly eight healthy services and the exact Core image.
  No service, container, tunnel, or worker lifecycle was restarted or
  terminated.
- Fresh journey `phase1-pilot-golden-v17` is preflight-complete and has passed
  the full candidate-runtime stage. Its runtime-input digest is
  `f50843bdef489124439a654fac8cf2779da732b216026e8d8b9fb7cebc57a401`.
- Durable readback `job-20260814T042354337Z-3187c639` proved the existing
  invitation, prepared signup attempt, verified OTP handoff, and committed
  bootstrap remain singular and bound to the same owner/tenant/store. The
  first four owner-bootstrap checks were re-attested in v17 without sending
  or consuming an OTP.
- The only unpassed owner check remains `owner-session-resolved`, which
  correctly requires fresh human proof. Work continues on later-stage
  executability and candidate-bound component evidence without bypassing that
  authority boundary. Fresh operator verification passes 104/104 tests,
  TypeScript compilation, and changed-path selection.

## 10:18 IST Candidate-Bound Runtime Enablement Without OTP

- A live configuration audit found the retained Core had the Phase 1 catalog
  read, operator import, mapping, approval, and publish guards absent or
  disabled. This would have blocked the workbook-to-storefront half of the
  golden journey even after owner authentication.
- The correction is deployment-bound and uses only the persisted server-read
  tenant, store, and outlet scope. Secret inputs remain file-backed; deferred
  and emergency capabilities remain disabled. No product source or database
  state changed.
- The first generated overlay referenced an unverified outlet identifier and
  was never applied. It is superseded evidence only. Durable job
  `job-20260814T044013763Z-37f1440b` rebuilt the overlay from fresh database
  readback, producing configuration SHA-256
  `148c1c58ae11589e21ff25340775b98194b037e94f40765fd130e51233b77f81`.
- Durable job `job-20260814T044108504Z-65b90f1d` validated that configuration
  in an ephemeral, no-dependency Core run. Durable job
  `job-20260814T044214015Z-d09bb51c` then recreated only the Core container
  with the corrected overlay and proved eight services healthy, the exact
  candidate image unchanged, and the owner checkpoint preserved.
- The worker VM, Postgres, Kratos, storage services, tunnels, and all other
  containers were not restarted or terminated. The worker remains `RUNNING`.
- Fresh journey `phase1-pilot-golden-v18` now binds successor source
  `09f48af890df4afa7284b04b855a48447963176e`, Core image
  `sha256:c5fd2bd285be18fe01e3e235cdccd61695d58a1e39f1551c50990791a7758194`,
  and the corrected configuration digest. Its candidate-runtime stage passed
  and the first four owner-bootstrap checks were re-attested from preserved
  server state without sending, requesting, or consuming an OTP.
- A v18-bound execution bundle is staged mode `0500` under
  `/var/tmp/zapna-v18-candidate-runners`. Durable job
  `job-20260814T045329285Z-f4fc3f02` proved all 21 scripts parse and that their
  runtime guard matches the exact Core image, configuration digest, tenant,
  and required Phase 1 feature flags. The failed predecessor was only a
  misspelled guard variable; no runner or service operation had begun.
- Durable readiness job `job-20260814T045452729Z-608da692` confirmed the owner
  seed is present, while the owner session, TOTP enrollment, and three staff
  phone inputs are absent. It also re-attested the exact workbook and 95-image
  inventory without reading private values into evidence.
- Durable job `job-20260814T045823010Z-50766bfe` streamed the exact 313,279-byte
  workbook into the retained ClamAV service and returned `scan_state=clean`.
  Two earlier attempts failed only while trying to change the copied
  temporary file's mode; they did not invoke the product upload path or alter
  candidate state. The successful scan used a daemon-owned temporary file and
  removed that exact file afterward.
- No OTP was sent or requested. The only remaining owner-stage boundary is a
  fresh authenticated owner session. The worker VM was rechecked as
  `RUNNING`; no VM, service, database, storage, Kratos, or tunnel lifecycle
  command was issued.
- The worker was changed from lifecycle label `ephemeral` to `retained` and VM
  deletion protection was enabled. It remains a standard, non-preemptible
  instance with automatic restart enabled and status `RUNNING`. This protects
  against accidental deletion/cleanup; it does not falsely claim exclusive
  IAM authority over project administrators.

## 10:45 IST Real Workbook Parser Correction

- The exact retained stock workbook was already ClamAV-clean, but a new
  candidate-bound parser probe found that the production XLSX parser rejected
  it as `import_parser.unsafe_xlsx_features`. This was a genuine future
  workbook-stage blocker discovered without using an owner session.
- Bounded package diagnostics retained no cell values. They proved the source
  contained zero formulas, macros, hidden sheets, external relationships,
  unsafe content types, table formulas, or duplicate relationship IDs. The
  only rejected metadata was one OOXML drawing relationship and one person
  metadata relationship.
- Durable job `job-20260814T051055521Z-ff6497e2` created a separate sanitized
  workbook by removing exactly those two relationship records from exactly
  two `.rels` entries. Every other ZIP entry payload was preserved, the
  original 313,279-byte workbook remained unchanged, and the safe fixture is
  313,000 bytes with SHA-256
  `455ea91dbd80ec5db7ad052472b0731831f97e7c4044eb5d1e06a489d1e15c8d`.
- Durable job `job-20260814T051138473Z-5a078664` ran the candidate's production
  XLSX parser over that safe fixture: one sheet, 6,144 total/staged rows,
  zero parser-error rows, zero ignored blank rows, and 67,583 inspected cells.
  No database mutation or mocked parser was used.
- Durable job `job-20260814T051223763Z-cb681652` independently proved the safe
  workbook remains `scan_state=clean` through the retained ClamAV daemon.
- The v18 upload runner now binds the safe fixture's exact size and digest.
  Durable job `job-20260814T051418699Z-22cf9ccf` revalidated the full 21-script
  runner bundle, exact candidate/configuration guard, and safe workbook
  binding. This fixture correction did not rebuild, reset, or change the
  candidate runtime or persisted product identifiers.
- Journey v18 remains `INTEGRATION_READY` at
  `owner-bootstrap/owner-session-resolved`. No OTP was requested, sent, or
  consumed, and the retained worker remains `RUNNING`.
- Durable job `job-20260814T051610818Z-06eb4e05` streamed every one of the 95
  retained WebP product images through the live ClamAV daemon. All 2,802,170
  bytes passed with `scan_state=clean`; no image was uploaded or attached.
- Durable job `job-20260814T051826200Z-511f4ab8` then ran the candidate's
  production upload content detector over both the safe workbook and all 95
  images. It accepted the workbook as canonical XLSX and every image as
  canonical WebP, with the same byte counts and digest-bound inputs.

## 11:53 IST No-OTP Candidate Work

- Durable job `job-20260814T052436063Z-93fca042` compared the retained safe
  workbook and 95 approved image assets without retaining workbook contents.
  It proved 6,144 workbook rows, 5,833 unique non-empty display slugs, 95
  canonical asset stems, zero ambiguous or duplicate stems, and two exact
  workbook-to-asset slug matches. No upload, catalog, or database mutation was
  performed.
- The SDK 54 customer, picker, and rider applications were opened through
  Expo Go on the cold-booted `zapna_pixel` emulator against the candidate-bound
  API bridge. The real customer login surface and the real picker/rider
  staff-login surfaces rendered successfully. Picker and rider showed empty
  phone fields and disabled `Send verification code` controls.
- Sanitized screen hashes were captured as
  `8e199185eb96601c483ee3989d1c9f52df4e4635b01d09b6dffd09ae29640ad5`
  (customer),
  `4475aaca9222bf3be5e97ead75d955b09b635b62bea93f8c91e1fdd249290f76`
  (picker), and
  `cb610bfe39b264cbc96c4a6ee16e747399b29250234e47584566d65b730acc76`
  (rider). The OTP send count for this device pass was zero.
- Expo CLI rewrote only the customer TypeScript configuration formatting and
  generated type reference during the run. Those two files were restored to
  the exact candidate bytes before any journey evidence operation.
- Journey v18 reached its 90-minute edge ceiling while waiting for unavailable
  human OTP proof and is now mechanically `STALLED` at
  `owner-bootstrap/owner-session-resolved`. This is an evidence/time boundary,
  not a new product failure, and no authority bypass or product reset was
  attempted.
- The retained worker remains `RUNNING`, the candidate API health bridge
  returned HTTP 200, and no VM, container, database, Kratos, storage, or
  tunnel termination command was issued.

## 12:08 IST Google Address Provider Blocker Repaired in Isolation

- Durable job `job-20260814T062800902Z-dc2ac442` called the real Google Places
  Autocomplete API from the retained candidate network with the mounted
  file-backed key. It returned HTTP 200 with five schema-valid India
  suggestions. Only the response hash and count were retained; the provider
  body and key were deleted without being logged.
- A chained Place Details and reverse-geocode probe found a concrete future
  customer-address blocker: Google Geocoding v4 returned a valid HTTP 200
  top-level JSON array, while Core decoded only the older
  `{"results":[...]}` envelope. Core would have rejected the live response
  before address confirmation.
- The first chained attempt
  `job-20260814T062956854Z-937c096e` stopped before a provider call because
  three private response files had not yet been created. The corrected harness
  attempt `job-20260814T063107202Z-0ad24766` then exposed the live array shape.
  Neither attempt changed product or provider state.
- An isolated test-first repair on commit
  `ef00eda8f85797fde669b519bb6aba56739e6f61` accepts both the live array and
  the legacy envelope while retaining the existing malformed/non-India
  validation. The focused provider test was red before the repair; all
  Google-provider/HTTP tests and the full serviceability package are now
  green.
- Durable job `job-20260814T063757344Z-31e4d869` executed the repaired Core
  provider against live Google reverse geocoding. It returned a complete,
  normalized address and valid coordinates. No address text, place ID,
  coordinates, API key, or raw provider payload entered durable evidence.
- The repair remains isolated pending independent bounded review and has not
  changed or rebound retained candidate `09f48af890df4afa7284b04b855a48447963176e`.
  The worker remains `RUNNING` and the retained API health bridge remains
  HTTP 200.

## 12:23 IST Google Repair Promoted to the Retained Core

- Independent bounded review found no P0-P2 issue in the Google v4-array
  decoder. The repair was cherry-picked into successor commit
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`.
- Durable build job `job-20260814T064541612Z-2d4fbb00` produced the new
  candidate Core image
  `sha256:d832caa02603ef5bfd26d005b1de0cbf2996ed2dca4d12bb07842cbcb4505a3c`
  from source archive SHA-256
  `53345f93558ad8e4a2a8d4151583b8363577d51521738a8abddcb149744a886f`.
  An earlier build job, `job-20260814T064406606Z-50f010b7`, failed before
  Docker because its verification guard expected a repository-root
  `go.work`; it did not alter the retained stack.
- Durable isolated probe `job-20260814T065016795Z-06bcb58d` started the new
  image as a temporary no-dependency Core container, proved its health, removed
  the probe, and re-proved that the retained Core remained healthy.
- Guarded replacement job `job-20260814T065253078Z-46a89d61` recreated only
  the retained Core service. The seven dependency container IDs were unchanged,
  and all eight long-lived services were healthy afterward. Core changed from
  image `sha256:c5fd2bd285be18fe01e3e235cdccd61695d58a1e39f1551c50990791a7758194`
  to the new candidate image above.
- The post-switch API health bridge returns HTTP 200. The worker, retained
  stack, databases, Kratos, storage, and tunnels remain running. No OTP was
  requested or consumed, and no termination command was issued.

## 12:39 IST Candidate v19 Rebound and Parked at the Human Boundary

- Fresh journey `phase1-pilot-golden-v19` is bound to source
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`, runtime-input SHA-256
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`,
  and Core image
  `sha256:d832caa02603ef5bfd26d005b1de0cbf2996ed2dca4d12bb07842cbcb4505a3c`.
  Candidate-runtime passed all six ordered checks and the stage.
- Durable readback `job-20260814T070205048Z-3fd922b5` re-proved the same
  invitation, phone-binding reference, signup attempt, verified handoff,
  bootstrapped owner/tenant/store, and setup outlet without rendering a phone,
  OTP, cookie, or provider payload. The first four owner-bootstrap checks were
  rebound to that persisted product state.
- The journey is intentionally `EXTERNAL_BLOCKED` only at
  `owner-bootstrap/owner-session-resolved`: the owner session requires one
  fresh human-entered OTP, and the human is temporarily unavailable. No login
  send or verify was attempted; the v19 OTP send count remains zero.
- Durable job `job-20260814T070839434Z-52996281` proved the prepared v19
  runtime guard against the exact healthy retained Core image and
  configuration. The one-send owner login/verify runner and the subsequent
  store, staff, upload/parse, mapping, review/publish, and image-visibility
  runners are syntax-checked and staged privately on the running worker.
- The immediate store/outlet chain has no remaining P0-P2 source blocker:
  Core serviceability, commercial configuration, and fulfilment-window
  packages pass; the operator suite passes 104 tests; operator/customer
  typechecks pass; and API drift passes all 9 checks. Picker and rider tests
  pass 12/12 and 13/13 respectively, both typechecks pass, and Core order-root
  and order-lifecycle packages pass.

## 12:55 IST Worker Termination Audit and Ownership Check

- The worker is currently `RUNNING`. Its current controls remain deletion
  protection enabled, standard non-preemptible scheduling, automatic restart
  enabled, and retained lifecycle labeling. No stop, delete, prune, or
  container teardown action was issued during this audit.
- Cloud Audit Logs establish that the 13 August interruption was not a Google
  preemption or host-maintenance termination. A Windows `gcloud 574.0.0`
  invocation authenticated as the project user called
  `gcloud compute instances stop zapna-v2-029-test` at
  `2026-08-13T22:34:16Z`; the operation completed at `22:35:25Z`. A separate
  authenticated start completed at `22:35:54Z`.
- The local gcloud command log independently confirms the exact target,
  project, zone, and `--quiet` stop command. This identifies an accidental
  control-plane request as the cause; the guest, Docker stack, Google
  infrastructure, and preemption policy did not initiate it.
- The current project IAM policy has one human principal with broad instance
  control: the project user. All other bindings are Google/service accounts
  with service-specific roles; there is no second human, group, domain, or
  custom broad compute administrator in the project policy.
- The running golden work will not invoke the wrapper's `stop` action. A
  project-level guarantee against the sole project owner issuing a direct
  stop would require changing that owner's IAM authority and would also remove
  the requested emergency termination path, so no unsafe IAM mutation was
  made. The worker remains reserved for the active journey.

## 13:16 IST Worker Capacity Protected and Downstream Runtime Checked

- A read-only capacity check found the worker at 98% disk use with 5.2 GB
  free. Five exact dangling Docker image IDs, totaling roughly 7 GB of logical
  image size, were proven to have zero container references and not to include
  the active v19 Core image. Only those five reproducible images were removed.
- Six old source snapshots totaling about 2.3 GB were then proven to have no
  active container mount and no reference from the v19 runners. Only those
  exact snapshot directories were removed. No containers, volumes, databases,
  current source snapshots, candidate image, build cache, job receipts, or
  evidence were deleted. Free space is now 8.1 GB.
- All eight retained services remained healthy after cleanup, including the
  exact v19 Core image. The worker remains `RUNNING`.
- Candidate-bound anonymous route probes reached the mounted customer auth,
  address, cart, fulfilment-window, checkout, order, operator-order,
  picker-task, and rider-task endpoints. Every protected route rejected the
  unauthenticated probe, and every empty mutation request was rejected; no
  product or provider state changed.
- Fresh Core order-root, order-lifecycle, and HTTP route tests pass. Picker
  tests remain 12/12 and rider tests 13/13. The selected customer
  address/checkout/order/cart/delivery-window tests passed 96 assertions before
  one additional React-Native hook test hit Bun's unsupported Flow parser;
  that is a test-runner mismatch, not a product assertion failure, and no
  verification-framework repair was started.

## 13:37 IST Remaining Human Login Boundaries Prepared Without Sends

- The exact remaining SMS count is now explicit: five fresh codes are needed
  later, one each for the owner, staff operator, picker, rider, and customer.
  They must be requested and consumed sequentially while the recipient is
  present; no speculative, repeated, or batched send will be used.
- Operator, picker, rider, and customer one-send/one-verify runners were added
  only to the ignored v19 execution workspace. Each runner requires a private
  deployment-owned phone file before it can send, fixes its idempotency and
  device-binding identity before the first request, refuses a second send
  after a valid response exists, consumes the OTP from a mode-restricted file,
  scrubs the code and request bodies, and keeps cookies/native session tokens
  private.
- Verification is actor-specific: operator, picker, and rider must resolve the
  exact actor IDs created by staff provisioning; customer must resolve a new
  customer actor. Every session must match the persisted pilot tenant and its
  device-binding ID, and must contain the exact role capability leaves.
- The two runner files were syntax-checked locally and on the worker, copied
  byte-for-byte with SHA-256
  `81e7a3fdac5d350180a36d6314b3c4ee0da6e2b58b1cefc8aa23314755a95c90`
  and
  `432df47619eab70b5bdea70080ef43255063dd2e7e00a4a478e02be475c111ae`,
  and installed read-only under the private v19 runner root.
- A candidate-bound database read proves zero `login` decisions and zero
  provider-dispatch claims have been created since v19 began. The live Core
  catalog tenant binding exactly matches the server-issued pilot tenant,
  published reads remain enabled, the runtime guard passes, and no OTP was
  requested.

## 13:37 IST Downstream Golden Stages Prepared Without Execution

- The seven stages after `customer-session` now have direct, stage-aligned
  v19 runners: customer address, customer browse/cart, COD admission,
  operator order observation, picker fulfilment, rider delivery, and customer
  final status. They are ignored execution assets, not a new verification
  framework, and none was executed while the required sessions are absent.
- The address runner uses the real Google autocomplete and place-details
  endpoints for the configured Indiranagar pilot location, then persists only
  the server-issued serviceable address, decision, store, outlet, and version
  identifiers. Raw provider address payloads remain in a mode-restricted
  private root and are never rendered as evidence.
- The customer runner exercises the live catalog home query, server search,
  PDP read, and versioned server cart. It selects at least two real,
  image-backed, orderable published listings and constructs a stock-bounded
  cart at or above the configured 50,000-paise minimum. Its planned picker
  decisions include both a picked line and an unavailable line.
- COD admission selects an unexpired server fulfilment slot, obtains a
  candidate-bound checkout quote, admits exactly one COD order with persisted
  idempotency keys, and reads the same order back. Later runners require that
  same server-issued order ID: operator reads it, picker claims and resolves
  every line before packing, rider claims/picks up/navigates/collects the
  exact COD amount/delivers, and customer relaunches the persisted session to
  read the delivered status.
- Final stock reconciliation compares each published listing's live quantity
  with its pre-order quantity: picked quantities must be decremented and the
  unavailable line must be released. No manual database write or identifier
  handoff is present in this chain.
- All seven scripts pass Bash syntax checks locally and on the worker and were
  transferred byte-for-byte to `/var/tmp/zapna-v19-runners` with read-only
  mode. Their SHA-256 values are:
  `cb3342c6d9c5fe1a1eab91c982a4632b4b56c5b50bd12c91e4552b90091ef502`,
  `1ecaeb6884e4f8b851fe0ec3e6c52a2d65a6de875fd80243f8b5ec16fc43e447`,
  `4b0ab8c81bd1411fd85da791e004632b69a6f50a1f5c75240591046257c56d3b`,
  `581ce91fbafb6a35ef8dffd67347bd857f6cb0bf550237c3ba6e385ade9fd031`,
  `042ca87a0696daaec557c2b42eea4b2215df4db27aa334255acae0207c1e0a05`,
  `8947c1b54d33a0e54527e25e0697683f19f21ba21e77bcf0d22e762ed44d2de4`,
  and
  `99ed9a375e2ea8390f62a3488d9be7dbf6ac5b7a1cbf024b93059482a878af2c`.
- The retained candidate still has eight of eight services healthy and the
  exact runtime guard passes. A fresh database read still reports zero login
  send decisions and zero provider-dispatch claims since v19 began. The cloud
  worker remains `RUNNING`; no OTP send, stage mutation, stop, or teardown was
  performed.

## 13:41 IST Expo Go Device Path Prepared Without Authentication

- `agent-device` 0.19.3 found the booted Android emulator `zapna pixel` and the
  installed Expo Go host `host.exp.exponent`. No direct Android bridge command
  was used.
- The picker and rider SDK 54 Metro manifests remain live on ports 8082 and
  8083 and are bound to `http://10.0.2.2:18081`. A fresh customer SDK 54 Metro
  manifest was prepared on port 8084 with the same candidate API binding; the
  older customer Metro process was preserved and not reused because it points
  at an obsolete port.
- Expo Go loaded each real project on `zapna pixel`. Customer reached the
  phone-number screen with its Continue action disabled, picker rendered
  `ZAPNA PICKER` / `Start your picking shift`, and rider rendered
  `ZAPNA RIDER` / `Start your delivery shift`. No phone number was entered and
  no send control was activated.
- The local candidate API bridge still returns HTTP 200 for `/health`, the
  exact v19 runtime guard passes remotely, and the worker still reports
  `RUNNING`. No OTP, session, provider, product, worker lifecycle, or teardown
  mutation occurred.

## 13:44 IST Operator Sign-In Runtime Preserved

- The existing v19 operator-dashboard launcher was reused to serve
  `/operator/sign-in` on the local loopback interface. The route returns HTTP
  200 and its server-rendered response contains the operator sign-in,
  phone/mobile, and verification-code UI contract.
- The desktop browser-control runtime could not initialize because its own
  kernel assets were unavailable. No golden-path repair or framework change
  was started for that unrelated control failure; browser interaction remains
  pending behind the same required owner session.
- No phone value was submitted, no OTP send was attempted, and the retained
  candidate and worker were not changed or stopped.
- The existing 15-minute task heartbeat was corrected from stale v18 bindings
  to the exact v19 candidate, runtime-input digest, Core image, and
  configuration digest. Its instructions now explicitly forbid OTP activity
  while the user is away and forbid stopping, terminating, deleting, pruning,
  recreating, or tearing down the worker/candidate except for the goal's
  explicit terminal or safety conditions.

## 13:50 IST Exact v19 Binding Restored and Runner Inventory Complete

- A fresh `repo:journey:check` found that the local operator-dashboard smoke
  test had generated `.next`, `next-env.d.ts`, and TypeScript build-info
  artifacts inside a deployable-runtime path. This temporarily made the
  otherwise unchanged v19 journey binding stale.
- The local dashboard process was stopped without touching the cloud worker.
  Its generated `.next` tree and the pre-existing build-info file were moved
  recoverably to
  `C:\Users\Joel\AppData\Local\Temp\zapna-v19-local-dashboard-generated-20260814T1348`;
  the tracked `next-env.d.ts` file was restored byte-for-byte to candidate
  source.
- The immediate recheck is clean: `binding.current=true`,
  `classification=exact_candidate`, no changed or dirty paths, and both
  runtime-input digests equal
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The journey is truthfully back at
  `owner-bootstrap/owner-session-resolved`, with zero repair attempts.
- The remote `/var/tmp/zapna-v19-runners` inventory now contains direct v19
  execution assets for runtime guard, owner and all actor logins, store/outlet,
  staff provisioning, workbook upload/parse, mapping, review/publish, image
  visibility, customer address and cart, COD admission, operator observation,
  picker fulfilment, rider delivery, and final customer/stock readback. No
  ordered stage lacks a direct runner.
- The exact runtime guard still passes, the worker is `RUNNING`, and 8.1 GB
  remains free. No OTP or product mutation occurred.

## 13:52 IST Real Asset Readiness and Remaining Human Inputs

- The retained real stock workbook is present at the exact v19 runner path,
  mode 0400, 313,000 bytes, with candidate-expected SHA-256
  `455ea91dbd80ec5db7ad052472b0731831f97e7c4044eb5d1e06a489d1e15c8d`.
- The private product-image asset root is present at mode 0700 with 95 WebP
  assets totaling 2,802,170 bytes. No workbook or image fixture needs to be
  recreated before its ordered stage.
- The owner phone input remains present at mode 0400. The later operator,
  picker, rider, and customer phone inputs do not yet exist, and no
  deployment-owned copies were found in the known local or worker private
  roots. No value was read, hashed, rendered, or inferred.
- Those four inputs remain genuine human identity boundaries; empty files or
  invented numbers were not created. Their one-send/one-verify runners and
  private-directory guards are already installed and will consume real inputs
  only when their ordered stages and human recipients are available.
- The exact v19 journey binding remains current, the runtime guard passes, and
  the worker remains `RUNNING`. No OTP, provider, product-state, or worker
  lifecycle mutation occurred.

## 13:58 IST Two-Listing Image Handoff Prepared

- A read-only XLSX/XML comparison used the workbook's canonical `Item Name`
  column and the image runner's exact Unicode-to-ASCII slug rule. The workbook
  contains 6,141 named rows / 5,834 distinct item names; the 95 approved WebP
  assets provide two exact item-name matches. Counts only were retained.
- The previous v19 image wrapper attached only one matching asset. That was
  sufficient for the image stage itself but contradicted the downstream
  customer-cart runner, which intentionally requires two distinct real,
  image-backed listings.
- The ignored v19 execution wrapper now runs the existing production upload,
  scanner, attachment, customer-list, search, and PDP path twice. It selects a
  distinct second server listing with an exact approved asset, preserves
  separate idempotency/private-state roots, asserts both results belong to the
  same import run, and emits the original single-listing journey evidence
  contract while retaining the second result privately.
- Both roots are v19-specific so stale image-state from earlier candidates
  cannot be reused. The updated runner passes Bash syntax validation and was
  transferred byte-for-byte to the worker at mode 0555 with SHA-256
  `8e030ee594050b8455181253acb42dd9a875b034bbd595da9b71aaf57a15c9b2`.
- The wrapper was not executed out of order. The journey remains
  exact-candidate at `owner-bootstrap/owner-session-resolved`, the runtime
  guard passes, and no OTP, upload, image attachment, product, or worker
  lifecycle mutation occurred.

## 14:00 IST Two-Listing COD Cart Capacity Proven

- The two exact workbook/image matches were evaluated against the real stock
  workbook columns without retaining product names. Both rows are
  sale-enabled, stock-maintained, positively priced, and have positive
  available stock.
- Their server price inputs are 14,500 and 14,000 paise with stock capacities
  of 92 and 8 units. The customer runner's exact quantity algorithm reaches
  the configured 50,000-paise minimum in either possible server listing
  order, producing a 56,500- or 57,500-paise cart while remaining within
  stock.
- This proves that the newly prepared second image attachment is not merely
  visible: the same two real products can satisfy the later server cart and
  COD admission boundary, including one picked and one unavailable line.
- No further cart or asset runner repair was needed. The worker is `RUNNING`,
  the runtime guard passes, and the v19 journey binding remains
  `exact_candidate` at `owner-session-resolved`. No OTP or product mutation
  occurred.

## 14:09 IST Delivery-Window Time-Gap Guard Prepared

- The recurring fulfilment template remains applicable after its
  `effective_from` date, and template creation materializes slots for the
  current and following India service dates. The customer checkout repository,
  however, only reads existing slot rows; it does not extend that horizon.
  That creates a real downstream risk when OTP-dependent stages span multiple
  days.
- The ignored v19 fulfilment runner now binds its idempotency key to the exact
  generated request body inputs: effective date, local start minute, and
  expected version. Exact retries still reuse one key, while a later refresh
  with changed inputs cannot collide with an older request.
- The store runner now invokes that v19-specific fulfilment wrapper. The COD
  runner refreshes the recurring template through the retained owner session
  before requesting customer windows whenever its prior selection is absent
  or stale, then validates the server-issued store/outlet/template receipt.
  It does not write the database directly or synthesize a slot.
- The three installed runner hashes are
  `3fe4eee340849df0e9ee8544f2ae9eed148cd12b1a2fc672715b3d22e1be8789`,
  `2401920cd0d5d8ce3127ec6cadaa47e4dbaf8f1ebccbf3bdfd35caa665663053`,
  and
  `53154bb44c645d599293c2e9d5004f5264fd05efa272dc9469cc7d0ae613f939`.
  Worker-side Bash syntax, rendered insertion, and exact-hash checks passed.
- The worker remains `RUNNING`, the retained eight-service runtime guard
  passes, and v19 remains `exact_candidate` at
  `owner-bootstrap/owner-session-resolved`. No OTP was sent or consumed, no
  product/runtime state was changed, and the worker was not stopped.

## 14:23 IST OTP Flow Expiry and Transport Recovery Prepared

- The v19 owner, operator, picker, rider, and customer login-start runners no
  longer treat any retained flow response as permanently reusable. A flow is
  reused only while its recorded server TTL remains live, with a 15-second
  safety margin. After expiry, the old response and send/verify idempotency
  keys are scrubbed and one new request identity is prepared; the existing
  device proof remains stable for staff/customer device continuity.
- Owner and shared actor send/verify transports now perform at most two
  short, exact-request retries for transient network failures. The same
  idempotency key, proof flow, request body, and device proof are retained
  across those retries, so a lost response cannot cause an extra provider
  send or force a replacement OTP merely because of a brief IAP/HTTP fault.
- No live OTP endpoint was called. Isolated worker probes used a private
  temporary root and an exported no-network curl stub. They proved:
  first execution sends once, an immediate rerun reuses the live flow without
  another send, an expired flow rotates the request key and sends once, and
  the customer device proof remains byte-identical across that rotation.
- Installed runner hashes are:
  owner start
  `1f9dbee97f6cf2e6dbec2986a6db397ea61c41ac5f94562ed3965404ff34fb54`,
  owner verify
  `c686f354ca65cf4c6cfed67e7acc756d09a8ac7aef9cf0fcc4e053cd0f3a2604`,
  shared actor start
  `c4f499c0896da9d5b503ab3760db6f32e809661f51802e83a062b0f5c4424a41`,
  and shared actor verify
  `1f1a2dd145a34c56f2dd4dd7259a40e4ebe6dd50f13b9cbe2b88f75ee9db15cb`.
- The worker remains `RUNNING`, the retained runtime guard passes, and v19 is
  still `exact_candidate` at the externally blocked
  `owner-session-resolved` check. No OTP, raw phone, session token, device
  proof, or provider payload was logged or retained as evidence.

## 14:26 IST Workbook-to-Image State Isolated to v19

- The current legacy import directory is clean, but the workbook, mapping,
  review, and image wrappers were still prepared to create generic or v14
  idempotency keys and confirmation files. A later retry or successor
  candidate could therefore have rebound a changed parse/import request to an
  older key or allowed the image stage to consume an older publication
  receipt.
- The complete workbook state chain is now rooted at
  `/var/tmp/zapna-phase1-pilot-import-v19` with mode-0700 ownership. The exact
  verified workbook is copied there at mode 0400 before execution. Upload,
  finalize, parse, mapping, profile, import, review, approval, apply, and
  published-confirmation state all remain in that candidate-specific root.
- Mapping and review renderings use v19 cookie/idempotency/response names while
  deliberately retaining only the existing server-derived operator workspace
  readback and the reviewed shared step-up library. The two-image runner now
  consumes only the v19 published-confirmation receipt and v19 owner cookie.
- Worker-side rendering and Bash validation proved all four complete generated
  scripts align on the v19 root and names. Installed hashes are:
  upload/parse
  `01d64e86293f103a4805dc6fa29b87710d3d1de3dc0d6195bd3e15f631f87809`,
  mapping
  `a83ee52c1e60d439d9c842c7e8a6a78ee3224fea9d0d4786eb86631b7c301fe2`,
  review/publish
  `fa886c0baf08829ab6cc5df4f6a2d053f4ba09a24c1ae70d3a057dd90c5c805d`,
  and image visibility
  `f4a40b0a88ce14cee870ba19ec2dda85d289991c42e53a6dfbc2088f096fafd0`.
- No workbook upload, mapping, publication, or image mutation was executed out
  of order. The worker remains `RUNNING`, the retained runtime guard passes,
  and the exact candidate is unchanged.

## 14:36 IST Long-Running Review Capacity Confirmed

- The 6,141-row catalogue review was checked against the live candidate
  contract before changing its runner. The preview response deliberately
  excludes each row's internal decision ID, and the only authority-owned
  resolver is the per-row `action-coordinate` read. There is no bulk decision
  or bulk-coordinate route to use. Removing that read would bypass the current
  run/row versions, so the v19 runner keeps the exact read-then-mutate sequence.
- The loop is already restart-safe: accepted rows are skipped on a resumed
  preview, while every outstanding row retains its own idempotency key and
  exact current coordinate. Its private state is bounded well below the
  retained worker's available capacity.
- The retained runtime guard passed again. The worker remains `RUNNING` with
  approximately 8.1 GiB available on `/`, and no prune, restart, or service
  stop was performed.
- Local disk pressure had begun blocking evidence reads. Two clean,
  superseded Zapna worktrees whose commits remain in Git were removed; no
  active, dirty, or candidate-bound worktree was touched. The exact v19
  candidate still passes `repo:journey:check` as `COMPONENT_COMPLETE`,
  `exact_candidate`, with the sole current edge remaining the deferred human
  owner-login OTP.

## 14:43 IST Immediate Post-Owner Stage Hardened

- Reconfirmed the exact v19 binding from a clean successor worktree:
  candidate `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`, runtime input
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The worker is `RUNNING`, the retained runtime guard passes, and the current
  journey edge is still the external `owner-session-resolved` OTP with zero
  repair attempts.
- Inspected the future staff, customer, import, and order roots without reading
  any private values. They are absent, so the later stages cannot accidentally
  trust stale v18/v19 responses. The operator, picker, rider, and customer
  phone inputs are also absent; no identities were invented and no OTP request
  was made.
- Verified the immediate post-owner execution bundle is installed and
  Bash-valid: store/settings plus serviceability, delivery-window
  configuration, and server-owned TOTP enrollment/evidence for commercial
  activation. All three v19 stage receipts and the retained TOTP enrollment
  state are currently absent, giving the stage a clean first execution.
- Added bounded exact-request retries to the v19 store/outlet wrapper. The
  nested mutations already carry their own idempotency keys, so a short lost
  HTTP response can be retried without changing bodies, versions, actor
  authority, or stage order. The installed runner hash is
  `aa8d0d8ea217e75e8ddaaabcd0ac30cded3035085c81727a1f3af53bc375faca`.
- The long catalogue-review runner was likewise installed with bounded
  exact-request retries at hash
  `958e9a2b74ef206151dd07b894dbdbe6a649b3be9e2324260ac42b5dda9a026e`.
  No product route, candidate artifact, database state, or provider flow was
  changed.

## 14:46 IST Expo Go Device Prerequisite Reconfirmed

- Agent Device `0.19.3` sees the required Android emulator `zapna pixel`
  (`emulator-5554`) booted and Expo Go installed as `host.exp.exponent`.
- Two retained v18 Agent Device sessions from earlier rider checks were
  inspected as Expo Go sessions and closed normally. They did not own cloud
  worker or backend lifecycle.
- A clean v19 device session relaunched Expo Go and produced a complete
  accessibility snapshot of the Expo Go home screen, including the manual URL
  entry action. No project URL, phone number, or OTP was entered.
- The v19 device session was closed according to the Agent Device QA contract;
  the emulator remains booted and ready for the candidate-bound customer,
  picker, and rider walkthroughs after their real sessions exist.

## 14:56 IST Operator Dashboard Same-Origin Edge Ready

- Closed a direct later-stage execution gap without changing the candidate.
  The operator dashboard performs browser-side credentialed fetches, while
  the retained Core exposes no CORS middleware and the production Nginx edge
  serves Core/Kratos rather than Next. The prior local-Next/remote-Core shape
  could therefore render a page but could not prove the authenticated
  dashboard journey.
- A private local HTTPS edge now serves the real candidate-bound Next
  dashboard and proxies candidate `/v1` and Kratos paths through the retained
  IAP tunnel under the same browser origin. It uses a short-lived local-only
  certificate; the candidate TLS identity, container graph, runtime inputs,
  secrets, and public edge remain unchanged.
- The edge returned 200 for both the retained candidate `/health` route and
  `/operator/sign-in`; a real Next JavaScript asset returned 200, and the
  protected `/v1/operator/workspace` returned the expected 401 without a
  session. This proves routing and fail-closed authentication without sending
  a phone number, requesting an OTP, or mutating owner state.
- The dashboard and local edge listeners remain available on
  `127.0.0.1:13001` and `127.0.0.1:18444`. The IAP tunnel on
  `127.0.0.1:18443`, device API proxy on `:18081`, retained worker, and
  candidate services were not stopped or restarted.

## 15:05 IST Customer Expo Launch Repaired And Proven

- Found and removed one stale local customer Metro process whose manifest
  advertised `127.0.0.1:8081` to the Android emulator and the retired API
  proxy on `:18080`. Only that verified local Node/Expo process was stopped;
  the cloud worker and candidate runtime were not touched.
- Relaunched the real SDK 54 customer app from the clean successor worktree.
  Its live Expo manifest now binds `hostUri=10.0.2.2:8081` and both Zapna API
  and Kratos origins to the retained candidate proxy at
  `http://10.0.2.2:18081`.
- Agent Device opened the corrected bundle in Expo Go. The React Native log
  reached `Running "main"` with runtime `exposdk:54.0.0`, the deep
  accessibility tree exposed the real login screen and its
  `Log in with phone number` control, and no fatal JavaScript exception was
  present. No phone value was entered and the login control was not pressed.
- The Agent Device app session was closed normally after inspection. The
  corrected Metro remains available for the ordered customer-session stage,
  while picker and rider Metros continue to advertise the same retained
  `:18081` candidate proxy.

## 15:06 IST Picker And Rider Launch Boundaries Proven

- Agent Device separately relaunched the candidate-bound SDK 54 picker and
  rider bundles through `10.0.2.2:8082` and `:8083`. Both manifests already
  pointed at the live retained candidate proxy on `10.0.2.2:18081`.
- Each real app rendered its phone-entry surface with an empty
  `98765 43210` field and a disabled `Send verification code` button. No field
  was filled and neither app issued an OTP request.
- Each Expo Go session was closed normally after its independent snapshot.
  The picker/rider Metros and emulator remain ready for the ordered
  candidate-bound walkthrough once server-issued staff identities and human
  login input exist.

## 15:14 IST Dashboard Harness Isolated From Candidate Inputs

- Next dev generated a `.next` tree under the candidate worktree, and the
  journey binding correctly classified those ignored build products as
  runtime-affecting. The local dashboard and edge listeners were stopped; the
  generated tree was moved recoverably into `.codex-local`, and the one
  auto-generated tracked `next-env.d.ts` line was restored to the exact
  candidate bytes.
- Relaunched the dashboard from an ignored shadow containing exact copies of
  the 60 operator source files (0.51 MiB), exact config files, and read-only
  junctions to the candidate package dependencies. All Next build output now
  stays under the shadow rather than the deployable runtime tree.
- The same-origin HTTPS edge again returns 200 for
  `/operator/sign-in`. A fresh `repo:journey:check` simultaneously reports
  `current=true`, `classification=exact_candidate`, and
  `status=external_blocked`; the only active edge remains the deferred human
  owner login, with no candidate reset or repair consumed.

## 15:18 IST Customer Login Navigation Is Connected

- Agent Device reopened the exact customer SDK 54 bundle and pressed only the
  visible `Log in with phone number` control. The app navigated to its real
  India phone-entry surface, exposing `+91`, an empty `Mobile number` field,
  a back control, and a disabled `Continue` button.
- No phone value was filled, `Continue` remained disabled, and no OTP request
  or provider call occurred. The app session was then closed normally.

## 15:26 IST Successor Execution Chain Rechecked Without Candidate Churn

- Revalidated golden v19 at candidate
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`: the journey remains
  `current=true`, `classification=exact_candidate`, and
  `COMPONENT_COMPLETE`. The sole active stop is still the human
  `owner-session-resolved` edge; no repair attempt or candidate reset was
  consumed.
- The worker remains `RUNNING`. The retained IAP/API/dashboard edges and all
  three SDK 54 Metro listeners remain available; no worker, candidate
  container, emulator, or retained listener was stopped.
- Traced the real customer home, search, PDP, cart, delivery-window, checkout
  preview, and COD admission consumers. The active golden path uses generated
  candidate Core routes. A legacy localhost request observed in the React
  Native log belongs only to an optional cart-offer module that fails closed
  by hiding the offer; it is not used as golden-stage success evidence.
- Confirmed the cart checkout handoff enters the server-authoritative COD
  path: it requires the confirmed address/version, store/outlet, and
  server-issued delivery-window slot/version, then calls checkout preview and
  order admission with stable per-attempt idempotency keys. It does not depend
  on the disconnected legacy payment-method endpoint.
- Ran Bash syntax validation over every `phase1-v19-*.sh` execution runner.
  All 19 owner, store, staff, upload, mapping, publish, image, customer,
  order, picker, rider, final-status, and runtime-guard scripts passed. No
  OTP was requested, read, replayed, or recorded.

## 15:42 IST Candidate Runner Closure Installed On The Retained Worker

- Installed and executed the read-only v19 runtime guard. It passed against
  the live retained Core container, proving the expected image ID, exact
  retained configuration digest, healthy state, pilot catalogue tenant, and
  every golden import/publish/read flag without changing product state.
- Found a direct post-OTP execution-control defect: the worker lacked the
  older scripts delegated to by the v19 owner verifier, store stage, staff
  stage, workbook stage, mapping/review stages, and image stage. In
  particular, a fresh owner OTP would have reached a missing
  `phase1-v14-owner-login-verify.sh`, and the immediate store stage would have
  reached a missing `phase1-v15-store-outlet-stage.sh`.
- Copied only the candidate worktree's reviewed runner dependencies into the
  existing private `/var/tmp/zapna-v19-candidate-runners` control directory.
  The recursive closure is now 30 scripts; all parse successfully, have
  private executable modes, and match the local files byte-for-byte by
  SHA-256. No stage mutation was executed and no candidate repair/reset was
  consumed.
- Rechecked the non-human future inputs. The real sanitized stock workbook is
  still present at exactly 313000 bytes with SHA-256
  `455ea91dbd80ec5db7ad052472b0731831f97e7c4044eb5d1e06a489d1e15c8d`,
  mode 0400, and 96 approved WebP product assets remain available.
- The owner verifier's expected cookie/device-proof files are correctly
  absent while `owner-session-resolved` is stopped. The private
  operator/picker/rider phone intake files are also absent, and no reviewed
  staff-phone Secret Manager resource exists. This is a later human input
  boundary; it does not replace the current first edge or authorize invented
  identities. Phone and OTP values were never read or printed.
- The cloud worker remains `RUNNING`; no VM, container, tunnel, Metro, or
  emulator lifecycle action was taken.

## 15:45 IST Picker And Rider Production Controls Traced

- Traced the real SDK 54 picker task screen from its visible controls through
  the generated client. `Claim this order`, per-line `Picked` /
  `Unavailable`, and `Finish packing` send the exact server actions to
  `/v1/picker/orders/{order_id}/actions`, preserve one idempotency key per
  unresolved action, then refresh the server-owned task projection.
- Traced the rider task screen the same way. Claim, pickup, start delivery,
  exact server COD collection, delivered, and allowlisted failure actions all
  call `/v1/rider/orders/{order_id}/actions`; the UI never accepts a
  user-authored COD amount.
- Fresh picker tests passed 12/12 and rider tests passed 13/13, including
  exact session capabilities, generated task/action routes, COD amount
  binding, safe address projection, SecureStore persistence, and rejection of
  offline high-risk actions. Both app TypeScript checks passed.
- Installed the existing bounded staff-intake helper beside the v19 runners
  without supplying any values. It accepts one private three-role JSON input,
  enforces distinct Indian E.164 numbers different from the owner, writes
  mode-0400 role files, and scrubs its transient request. No staff identity,
  OTP request, or journey stage was created.

## 15:51 IST Final Order Observation Chain Is Connected

- Revalidated golden v19 and the worker before inspecting the terminal chain.
  Candidate `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09` remains
  `current=true`, `classification=exact_candidate`, with runtime-input digest
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The worker remains `RUNNING`; no lifecycle action or authentication request
  was made.
- Traced the real operator board from its protected session bootstrap and
  exact `operator.order.read` check through the generated
  `GET /v1/operator/orders` transport. It renders only returned persisted
  order projections; there is no demo seed or local-success fallback.
- Traced the customer order screen from its store refresh through generated
  `GET /v1/customer/orders`. The screen refreshes immediately and every five
  seconds until the server projection reaches a terminal state, then renders
  the actual delivered or stable failure status rather than deriving progress
  from elapsed device time.
- Rechecked the candidate-bound terminal runner chain. Operator observation,
  picker fulfilment, rider COD/delivery, and customer final status all reuse
  the same server-issued `order_id`. The final readback requires
  `status=delivered`, `delivery_task_state=delivered`, exact COD equality, and
  server listing stock equal to the picked/unavailable line decisions.
- Fresh focused checks passed: customer persisted-order source and tracking
  contracts 6/6, operator generated-client transport 18/18, and operator order
  board states 3/3. No disconnected terminal UI seam or candidate repair was
  found.

## 15:56 IST Commercial Activation Retry Receipt Repaired

- Found one direct post-login runner defect while checking the next executable
  store stage. If TOTP-backed commercial activation committed successfully but
  the runner lost its final receipt, a retry took the already-configured
  branch and omitted `proof_method`. The enclosing store stage then rejected
  its own otherwise valid persisted result after the one-way write.
- Narrowly repaired only that private execution runner. The already-configured
  branch now requires the persisted `owner_totp_enrolled` marker to contain
  `enrolled` and emits the same safe `proof_method=totp` fact as the first
  activation path. A configuration created through an unproven path still
  fails closed.
- The patched runner passed Bash syntax validation and was installed
  byte-for-byte into the retained worker runner closure at SHA-256
  `083d4e7cb3c68271ffba428ea55c22a41a9a6c06af7aa805617f2948642de374`,
  mode 0500. No product route, persisted product state, candidate artifact,
  container, OTP, or worker lifecycle was touched; the candidate worktree
  remains clean.

## 16:00 IST Expired Checkout Quote Resume Path Repaired

- Found a second direct golden-runner resume defect. A previously returned
  checkout preview was accepted solely by identifier/body shape, even after
  its server `expires_at`. Since checkout preview uses stored-response
  idempotency, replaying its old key could only return the same expired quote
  and would stop COD admission after a pause.
- The candidate-bound COD runner now reuses a preview only when its
  server-issued expiry remains at least 30 seconds in the future. After a
  proven expiry it rotates only the private preview idempotency key, preserving
  exact-key replay for response-loss and transient failures while allowing a
  genuinely fresh quote for the same cart/address/window inputs.
- The amended runner passed Bash syntax validation and was installed
  byte-for-byte on the retained worker at SHA-256
  `e811188a3d236e2cd226a731301870617a29dfaf2e284c3a66b6279b451519b8`,
  mode 0500. No checkout call or product mutation was executed.

## 16:00 IST One-OTP Owner Session Resume Made Durable

- Found the execution-control cause that could turn one successful owner OTP
  into a second OTP request. The verifier always required the transient OTP
  file, even when Core had already returned the correct owner identity and
  HttpOnly session cookie and only the subsequent session-context or
  store-shell read had failed.
- The private verifier now recognizes only an exact prior success: the stored
  identity must equal the bootstrapped owner, actor type must be
  `tenant_member`, and the private cookie jar must contain the expected
  session cookie. It then resumes context/store-shell resolution without an
  OTP file or another provider request. An absent, mismatched, or expired
  session still fails closed.
- For a transport-level ambiguous verify result, the mode-0400 OTP file is
  retained for an exact same-key retry and never rendered. It is scrubbed
  after success or definitive provider rejection; timeout/rate-limit/server
  ambiguity remains retryable.
- Two focused worker regressions passed with fake sensitive fixtures: a valid
  verified session completed context/store-shell with no OTP file, and an
  ambiguous verify transport preserved the private retry input while stdout
  and stderr contained no code. The final runner passed Bash syntax validation
  and is installed mode 0500 at SHA-256
  `e690a2c21be791e6197e85b4427acd344b6429bfcafa7f35c38f2c37161882ab`.
  No real OTP was requested or read.

## 16:04 IST Shared Actor Logins Made One-OTP-Safe

- Applied the same bounded resume contract to the shared operator, picker,
  rider, and customer verifier. A prior verify response is reusable only when
  its actor type and server actor ID match the expected provisioned identity;
  operator sessions additionally require the private cookie, while native
  sessions require a bounded private bearer value.
- Once those exact artifacts exist, session-context verification resumes
  without an OTP file or provider call. Transport ambiguity retains the
  private mode-0400 code for exact same-key retry; successful or definitive
  rejected verification scrubs it.
- Fresh worker regressions passed for both authority shapes: operator cookie
  resume without OTP, native customer bearer resume without OTP, and native
  ambiguous transport with no code in stdout/stderr. The installed mode-0500
  runner SHA-256 is
  `d83b05041cdb9a8ab7db9cf9d4156f860339b094116743748616f9d9604dcf19`.
- A safe current-state probe found no retained v14 or v19 owner cookie/verify
  artifact, so the active owner session cannot be resumed today without new
  human input. The probe did not read or print any identity, cookie, token,
  phone, or OTP.

## 16:17 IST Image Runner Rebound To The Reviewed Pack

- Rechecked the retained product-image directory before allowing the golden
  stage to run. The current reviewed pack contains exactly 95 WebP files. An
  earlier observation of 96 was stale, and the temporary v19 transform that
  expected 96 would therefore have stopped before any upload.
- Removed only that incorrect count transform so the v19 wrapper again
  delegates to the reviewed v15 invariant of exactly 95 files. No asset was
  added, removed, renamed, or read as evidence by this correction.
- The corrected runner passed Git Bash syntax validation and was transferred
  and installed byte-for-byte on the retained worker, including the copy
  inside the 30-script candidate runner closure, at SHA-256
  `dfb5c0ad324760ccec6f382686f113114f57b46ca2c1027736a5ebb19592bef4`,
  mode 0500. A remote recheck confirmed the same digest and 95-file inventory.
- The worker remained `RUNNING`. Two intermittent IAP/SSH control attempts
  failed, but no stop, restart, prune, or termination command was issued; the
  control channel recovered and the guarded install completed. No journey
  stage or product mutation was executed.

## 16:23 IST Candidate Runner Closure Re-Attested

- Recomputed a deterministic basename-plus-file-hash manifest across all 31
  files in the candidate runner closure. The local and retained-worker
  manifests match exactly at SHA-256
  `7f5f0cca4914228b55b3a4df681c877c19670a25e946bea0b46d62f3c4b76672`;
  every remote file remains mode 0500.
- All 19 v19 shell entrypoints pass Bash syntax validation locally and on the
  worker. The candidate runtime guard also passed against the retained healthy
  Core image and configuration.
- Re-ran the journey checker after one transient local Git allocation failure.
  It passed with an exact clean candidate at
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09` and unchanged runtime-input
  digest `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The only active stop remains the externally blocked
  `owner-bootstrap/owner-session-resolved` check; repair attempts remain zero.

## 16:28 IST Upload/Parse Success Resume Preserves Server IDs

- Found a direct response-loss hazard in the workbook stage. After a complete
  upload, clean scan, and staged parse, rerunning the all-in-one runner would
  replay the original upload-create response and try its now-expired
  presigned transfer instead of recognizing the durable success.
- Added a narrow success-resume path to the v19 wrapper. It emits the same safe
  stage receipt only when the persisted upload metadata is `ready`, its
  workbook digest and store/outlet scope exactly match, the parse-create
  response binds the same upload and parse-run IDs, and the parse summary is
  `staged` for the same digest and source kind. It otherwise falls through to
  the existing execution path.
- A fresh worker regression used fake, non-sensitive fixtures and proved that
  the exact persisted chain returns the original upload/parse IDs without
  invoking the delegated upload runner. The candidate runner is installed
  mode 0500 at SHA-256
  `4f9455eeb066b8e61f6517e31d006dcce97d58953c5ee902edfcd7ad4ac81e9e`.
- The full 31-file local/worker runner manifest was re-attested after the
  change and matches at SHA-256
  `96184023f5fed2417a75ae38d18a450c604a037378e8f2bc4ddf569d5228403f`.
  No upload, parse, OTP, product mutation, or worker lifecycle action ran.

## 16:32 IST Image Visibility Resume Preserves Both Listings

- Found the equivalent response-loss hazard in the image stage. Its exact
  listing selections survive a successful run, but the wrapper previously
  truncated both success receipts and replayed the old presigned transfers.
- The v19 wrapper now reuses a completed pair only when both selections point
  to existing reviewed WebPs under the retained asset root, both server
  results remain `visible`, their tenant/store/outlet and import-run authority
  match, their listing IDs are distinct, and the originating import remains
  applied with a current confirmed projection. It returns the original first
  listing receipt required by the journey and preserves the second listing
  for the later two-line cart.
- A fresh worker regression proved the exact two-listing chain resumes without
  invoking the delegated upload runner. Both installed invocation copies are
  mode 0500 at SHA-256
  `82de522bfb7b87f95a6fdaf0e45bdfc88d5e7d28a774ad0db7a24c06d127f406`.
- The full local/worker runner closure was re-attested again and matches at
  SHA-256
  `942861989d2d596279cb26edb3ff42009253774d274a0873202d2e6c236d3b29`.
  No upload, attachment, catalog mutation, or journey stage ran.

## 16:37 IST Committed COD Order Resumes Before Quote Expiry Checks

- Found a one-way order-admission retry defect. The runner evaluated quote
  expiry before checking whether that exact quote had already produced a
  confirmed COD order. After a lost final receipt, a later retry could attempt
  to preview an already-consumed cart instead of observing the committed
  order.
- The runner now recognizes durable admission first, but only when the
  persisted preview still binds the exact address, cart, slot, and amounts;
  the persisted admission request names that same quote; and the order
  response is a confirmed COD order with exactly matching totals. It then
  performs the existing authenticated customer-order readback and emits the
  original server order ID.
- A fresh worker regression used an expired fake preview plus a matching
  committed order and proved that neither window refresh nor a new preview or
  admission call occurs. The runner is installed in both invocation paths,
  mode 0500, at SHA-256
  `e7cec97af37c34b43d0905e3827008253c67fc51e957cc5e85614ff42ba44a8c`.
- The complete local/worker runner manifest now matches at SHA-256
  `3922a88844697f6cd9b9400ae8d38f760e08befeadc45e81cf613ddbf63d78bf`.
  No real quote, cart, order, OTP, or product state was touched.

## 16:45 IST Expo Go Surfaces Reconfirmed Without Authentication

- Reopened the existing SDK 54 Metro projects on `zapna_pixel` through Agent
  Device and visually confirmed the real customer, picker, and rider entry
  screens at `exp://10.0.2.2:8081`, `:8082`, and `:8083`.
- Customer rendered `Log in with phone number`; picker rendered
  `Start your picking shift`; rider rendered `Start your delivery shift`.
  No phone number was entered and no OTP, provider request, backend mutation,
  or journey check was attempted.
- Released the Agent Device session after capture. The retained cloud worker
  remains `RUNNING`; no stop, restart, prune, or termination action was sent.
- Re-ran the v19 journey checker. Candidate
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09` remains exact and clean at
  runtime-input digest
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The only active stop remains the human-dependent
  `owner-bootstrap/owner-session-resolved` edge; repair attempts remain zero.

## 16:51 IST Delivery-Window Success Resume Preserves First Template

- Found one immediate-successor retry trap without executing the stage. A
  successful delivery-window create followed by a lost wrapper receipt would
  recompute a later start minute on retry and select a different request body,
  potentially creating another template instead of preserving the first
  server-issued template ID.
- Added a narrow v19 resume path. It accepts the prior response only when all
  fixed delivery-window facts are exact and a fresh authenticated, scoped list
  readback still contains the same template ID and version. A structurally
  invalid prior response falls through to normal execution; a valid prior
  response whose readback cannot be proven fails before any mutation.
- Durable fake-fixture regression
  `job-20260814T111850815Z-a9727d74` passed without calling the delegated base
  runner. The installed runner is mode 0500 at SHA-256
  `549902b4c0ffc802f4f020cda94d13a72341bd3e084ecd0e1ac942b4ecc3018a`.
- Re-attested all 32 local and retained-worker runner files. Their
  basename-plus-file-hash manifests match at SHA-256
  `2fdbec9e8632fdabfc80c5c9015f917c6d6043e8d01a1e803b8fecbf7a76ee2f`;
  all remote files remain mode 0500, all v19 shell scripts pass syntax
  validation, and the retained candidate runtime guard passes. No store,
  window, OTP, provider, or journey mutation ran.

## 16:56 IST Remaining Golden Runners Audited; Human Edge Confirmed

- Audited the staff identity/session, mapping, publish, customer
  address/browse/cart, operator order, picker, rider, and final customer
  runners strictly for persisted-state retry safety. Each uses authoritative
  readback before a one-way transition and either preserves per-action
  idempotency keys or skips already-completed states. No additional
  direct-execution correction was justified.
- Checked for a previously successful owner verification without reading or
  emitting any secret or identifier. Neither a reusable verified owner cookie
  artifact nor matching session/store-shell readbacks exist. The active human
  owner-login edge is therefore genuine, not an unrecorded prior success.
- Confirmed that no stale owner-login OTP file remains on the worker. No OTP
  was requested, replayed, read, logged, or persisted during this audit.
- The local Chrome bridge could not initialize, so no browser interaction was
  attempted and this was not promoted into product or journey work. The three
  Android Expo surfaces remain the current visual readiness evidence.

## 17:01 IST One-Shot Private Actor Phone Intake Prepared

- A safe existence/shape check found that the private operator, picker, rider,
  and customer phone inputs have not yet been supplied. No phone value was
  read into output or retained in logs.
- Added one v19 intake runner so the four real Indian E.164 numbers can be
  supplied together when available. It requires exactly the four named actor
  fields, rejects malformed, duplicate, or owner-equal numbers, caps input at
  4096 bytes, writes only mode-0400 private files, and scrubs its transient
  request on both success and failure. Its output is only
  `actor-private-inputs=ready roles=4`.
- Durable fake-data regression `job-20260814T112940645Z-c27f0049` passed both
  the accepted and duplicate-rejection paths. The installed runner is mode
  0500 at SHA-256
  `2540f8e07a14982baf3c15fdf9268cf2e3b0a4362114b3c86075e898b7f4e3dd`.
- The complete 34-file local/worker runner manifest now matches at SHA-256
  `785921b6ceebafb547927c3b9bc323813432b41b35144f1e5f5b4fa8bee8be96`;
  all remote files are mode 0500 and all v19 scripts pass syntax validation.
  No real number, OTP, identity, or journey state was created.

## 17:07 IST Worker Capacity Protected Without Pruning Runtime State

- The retained worker remained `RUNNING`, but its root disk had reached 97%
  usage with 8.1 GiB free. No Docker prune, container stop, volume removal,
  image removal, or worker lifecycle action was used.
- Identified six historical extracted source snapshots of roughly 1.25 GB
  apparent size each. Before removal, verified their exact resolved paths
  stayed under `/var/tmp/zapna-snapshots`, every corresponding source archive
  remained available, and no running process or container mount referenced
  any target.
- Removed only those six obsolete extracted directories. The current candidate
  `54f30e1c...`, active runtime snapshot `09f48af8...`, retained source
  archives, worker job receipts, Docker images, containers, networks, volumes,
  and secrets were untouched. The snapshots are recoverable from their
  retained archives.
- Free space rose to 8.9 GiB. The small gain indicates shared image/cache
  layers dominate disk use; those were deliberately preserved to avoid
  disturbing other retained evidence or the active stack.
- Rechecked the retained access chain after cleanup: the IAP tunnel still
  listens on 18443, the local same-origin operator edge still listens on
  18444, its dashboard upstream still listens on 13001, and authenticated TLS
  probes return HTTP 200 for both `/health` and `/operator/sign-in`.
- Memory pressure is not a current risk: 8.8 GiB remains available. All eight
  retained-candidate services report healthy. Historical containers were left
  running because no resource emergency justified stopping or mutating them.

## 17:10 IST External Identity Inputs Are The Remaining Hard Stop

- A third consecutive blocked-edge audit still resolves to
  `owner-bootstrap/owner-session-resolved` on exact candidate
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`, runtime digest
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The journey remains component-complete and externally blocked; no product
  repair attempt has been consumed.
- All safe autonomous work directly supporting the next golden execution is
  complete. The retained worker remains `RUNNING`, all eight candidate
  services remain healthy, and no OTP request is currently being sent.
- Resumption requires four distinct real Indian E.164 phone numbers for the
  operator, picker, rider, and customer actors, each distinct from the owner.
  The reviewed one-shot private intake runner is ready and will not expose the
  values in output or evidence.
- Human interaction is then required only when each live verification request
  is active: one fresh owner-login OTP, followed later by one OTP each for the
  operator, picker, rider, and customer. Previously supplied or unsolicited
  codes cannot be reused safely because provider challenges expire and bind to
  one exact verification flow.
- The goal is marked blocked at this external-input boundary after the third
  identical audit. The exact candidate, runtime, durable runner set, retained
  services, and next command boundary are preserved for immediate continuation
  when those inputs are available.

## 17:14 IST Automated Continuation Preserved The Exact Candidate

- Re-ran repository context and the v19 journey checker without initiating an
  authentication flow. Candidate
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09` remains an exact, clean binding
  to runtime digest
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`.
  The checker still reports `COMPONENT_COMPLETE` and the first ordered edge
  remains `owner-bootstrap/owner-session-resolved`, owned by
  `human.owner-login`, with zero repair attempts.
- The retained worker is still `RUNNING`. A metadata-only runtime inspection
  proved all eight candidate services healthy and the running Core container
  bound to image
  `sha256:d832caa02603ef5bfd26d005b1de0cbf2996ed2dca4d12bb07842cbcb4505a3c`.
  The worker has 9 GiB free and 8.8 GiB memory available.
- Local IAP, same-origin edge, and dashboard listeners remain active on ports
  18443, 18444, and 13001. No worker, container, image, volume, candidate,
  provider, identity, session, or journey state was changed.
- No OTP was requested, sent, consumed, replayed, read, or exposed. The
  retained candidate and prepared direct-stage runners remain ready for the
  next live owner verification when the user explicitly becomes available.

## 18:16 IST Worker Preserved And Retained-Health Defect Isolated

- The retained worker remains `RUNNING`; candidate
  `54f30e1c2fd4e6c635e0e58ce28fe335698b3d09`, runtime digest
  `907a1b4cb0cfc442ae8006a2f1287023d16ff3f2fd489989b9bc2d35dd1aaa83`,
  Core image
  `sha256:d832caa02603ef5bfd26d005b1de0cbf2996ed2dca4d12bb07842cbcb4505a3c`,
  persisted identifiers, containers, volumes, and journey evidence were not
  restarted, recreated, stopped, pruned, or mutated.
- Local Cloud SDK operations had failed because the workstation disk reached
  zero free bytes. Removed only an 18.45 GB `node_modules` directory from an
  orphaned historical worktree whose Git worktree registration no longer
  existed. The historical source and `.codex-local` evidence were preserved,
  the active v19 worktree was explicitly excluded, and the dependency cache is
  reproducible with pnpm. Local free space recovered to a safe working margin.
- A metadata-only retained-stack inspection found Kratos reported unhealthy
  even though its public TLS readiness endpoint returned HTTP 200, its
  certificate chain and hostname were valid, and its single live process had
  only nine threads. The container cgroup instead reported 19,127 of 19,128 PID
  accounting slots consumed. Storage ingress showed the same slower pattern.
  Repeated `CMD-SHELL` health probes were leaking child PID accounting until
  Kratos could no longer fork its healthcheck client; no authentication,
  provider, database, or product-state failure was found.
- Prepared the direct runtime correction on isolated branch
  `codex/phase1-healthcheck-pid-exhaustion`, commit
  `3e9cab3f4599f0d8e78047dce579464198906258`. Kratos and storage ingress now
  use shell-free `CMD` health probes; the Compose policy rejects restoring the
  leaking Kratos shell form. The repair was deliberately not deployed because
  v19 must remain byte-exact while owner login awaits human availability.
- Candidate-bound verification job
  `job-20260814T124609061Z-9e484ef4` passed four focused policy and pinned-Caddy
  healthcheck checks with zero failures. An earlier verification job failed
  only because its isolated snapshot omitted the public `node-forge` test
  dependency; the corrected fixture supplied the exact locked dependency and
  did not change runtime inputs.
- Local HTTPS Core health and operator sign-in remained reachable. The golden
  journey is still externally blocked at
  `owner-bootstrap/owner-session-resolved` with zero product repair attempts.
  No OTP was requested, sent, consumed, replayed, read, or exposed.

## 18:41 IST Autonomous Demo Journey Started

- Preserved the real-provider v19 candidate, runtime digest, retained stack,
  persisted identifiers, evidence, and first broken edge without mutation.
  The retained worker remains `RUNNING`.
- Created isolated development branch
  `codex/phase1-autonomous-demo-journey`. Commit
  `59bb0a9562c70b4d3586d637afa5bcd4b76d5a74` adds a file-backed,
  allowlisted fixed-code OTP transport for dedicated demo identities. It is
  rejected in production and leaves the real MSG91 transport as the default.
  The owner signup, actor lookup, Kratos session, device binding, capability,
  and tenant-authority paths remain real.
- Added a separate Compose override for the demo transport. The production
  Compose has no demo enablement, code, phone list, or demo secret mounts.
  Focused Core runtime, MSG91 compatibility, owner signup, OTP send/verify,
  and Compose-isolation checks passed.
- Started candidate-bound development journey
  `phase1-pilot-development-demo-v1` at candidate `59bb0a95`, runtime-input
  digest
  `10d8d80e28d8bf821fa32fa4d74eb9e6aebfee7d8f3645b248429bc1686e82f6`.
  It is at the first ordered `candidate-runtime/source-snapshot` check. This
  development journey will exercise all OTP-dependent features without
  claiming the final real-provider acceptance receipt.
- No real OTP was requested, sent, consumed, replayed, read, or exposed.

## 19:13 IST Demo Candidate Built; First Runtime Edge Is Storage 504

- Built candidate `59bb0a9562c70b4d3586d637afa5bcd4b76d5a74`
  on the retained worker from source archive SHA-256
  `153349946ee93f57b7ec0d004d372e058ffc9dfa2026c9ed76aa4fada43482e0`.
  Durable job `job-20260814T131311618Z-28f69dc1` passed and produced Core
  image
  `sha256:ba5e9202ebe488f4cac51a34521cdeb2ff9c60497175fe8895c10d2084c324a1`.
- The initial isolated stack build attempted to recompile the already-pinned
  SeaweedFS image and was cancelled before containers started when host free
  space approached the safety floor. Only that new build job was cancelled;
  the worker and retained v19 stack remained running. No Docker prune,
  retained-container stop, volume deletion, or candidate mutation occurred.
- Reused the already-present source-provenance-verified SeaweedFS image and
  reached a single first runtime failure after OpenBao provisioning, storage
  policy, Kratos, database baseline, authority cutover, and migration all
  passed: the cache candidate's signed transfer received provider HTTP 504.
  The harness rolled the isolated failed project back; no demo product state
  was retained or recorded green.
- A bounded diagnostic run is in progress to classify only hashed Caddy,
  SeaweedFS, and OpenBao output at the 504 boundary. This remains the first
  ordered candidate-runtime edge. OTP-independent auth implementation and all
  earlier candidate inputs remain green.
- No real OTP was requested, sent, consumed, replayed, read, or exposed.

## 19:43 IST Storage Cause Proven; Bounded Demo Retained Stack Launching

- The 504 was proven to be worker disk-pressure admission, not OTP, TLS,
  credentials, or OpenBao authority. Caddy timed out waiting for SeaweedFS;
  SeaweedFS was reachable, the OpenBao health probe returned 200, and one
  transit encrypt request plus response completed with zero OpenBao errors.
  The SeaweedFS topology exposed zero writable volumes because the 246912 MiB
  worker filesystem had only 1692 MiB free, below its default one-percent
  free-space floor.
- Added a demo-only storage profile that keeps the real SeaweedFS, versioning,
  signed upload, IAM, TLS, and OpenBao KMS paths while bounding this isolated
  development stack to four 128 MiB volumes with a 512 MiB reserve.
  Production Compose defaults remain unchanged. The demo HTTPS edge also uses
  host port 14443 so the retained v19 edge on 443 is not disturbed.
- Candidate-bound development journey `phase1-pilot-development-demo-v2` is
  active at candidate `7cb085e6ac7efabcb5830a1ba9ba613620a0ba70`,
  runtime-input digest
  `5725f88817d8f09cbc0ce97ef63a991f46dae27d7013920c00a29dead50dc161`.
  Source-snapshot job `job-20260814T141050366Z-a26b0dfe` passed. The exact
  Core inputs are unchanged, so it reuses image
  `sha256:ba5e9202ebe488f4cac51a34521cdeb2ff9c60497175fe8895c10d2084c324a1`.
- Durable job `job-20260814T141221997Z-f9ad16ca` is launching the isolated
  retained demo stack with real Postgres, Kratos, SeaweedFS, Caddy, OpenBao,
  ClamAV, database authority/migrations, Core, and variant cache. Demo code
  and synthetic actor phones are private file-backed runtime inputs and are
  not included in logs or evidence.
- The worker and retained v19 candidate remain running and untouched. No
  prune, retained stop, teardown, or real OTP action occurred.

## 19:58 IST Storage Edge Green; Demo Secret Permission Edge Corrected

- Durable job `job-20260814T141221997Z-f9ad16ca` proved the demo-only
  SeaweedFS capacity repair: OpenBao, storage bootstrap, Kratos, database
  baseline/authority/migration, and the signed cache-candidate transfer all
  passed. The ordered edge advanced to Core startup.
- Bounded diagnostic job `job-20260814T141730963Z-6e8476a3` classified the
  Core restart as `demo-code-file-unavailable`. The Compose model contained
  the correct file-backed environment and secret mount; the external file was
  mode `0600` under the worker login UID while Core intentionally runs as UID
  1000.
- Corrected only the isolated fixture boundary: the parent authentication
  directory remains non-traversable at mode `0700`, while the two selected
  bind-mounted files are mode `0644` so UID 1000 can read them. A direct
  candidate-image probe proved the parent/file/container-UID permission
  contract. Production OTP configuration, the candidate image, and v19 were
  not changed.
- Jobs `job-20260814T142622713Z-2963dbe9` and
  `job-20260814T142725798Z-1d59b0c3` stopped before Docker because task-local
  freshness guards found the retained report directory and exact dependency
  symlink. No runtime state changed. The guard now accepts only the verified
  symlink target and uses a fresh report root.
- Relaunch job `job-20260814T142849830Z-24a1e5e8` proved the demo file is now
  readable and advanced Core to a later, still-sanitized configuration
  failure after all preceding stack phases passed. Diagnostic relaunch
  `job-20260814T143303119Z-f6502adb` is classifying that next startup reason.
  No real OTP was requested, sent, consumed, replayed, read, or exposed.

## 20:19 IST Demo Retained Stack and Candidate Preflight Green

- The later Core error was the same permission boundary under the durable
  worker's secure `umask 077`: the requested file mode was reduced back to
  `0600`. Diagnostic job `job-20260814T143747718Z-240fbbc2` proved the exact
  source mode, Core UID 1000, two read-only secret mounts, and failed
  UID-1000 readability without retaining file contents.
- The fixture now explicitly applies mode `0644` after creation while keeping
  the containing directory mode `0700`. This matches the existing synthetic
  fixture contract and is inaccessible through the parent to unrelated host
  users.
- Durable retained launch `job-20260814T144048536Z-a3c1a3a2` passed. Project
  `zapna-v2-029-synthetic-feb36b8b6580` now retains eight healthy services:
  Core, PostgreSQL, Kratos, OpenBao, SeaweedFS, storage ingress, ClamAV, and
  the isolated TLS edge. The signed storage seed, database authority, and
  migration head `202608140035` all passed.
- Candidate preflight job `job-20260814T144545568Z-e57cc606` passed with Core
  and Kratos health, scanner health, TLS HTTP 200, certificate validity
  through `2026-08-21T14:40:59Z`, exact candidate/image/configuration
  bindings, and file-backed demo auth. The real MSG91 path is unchanged.
- Development journey `phase1-pilot-development-demo-v2` now has a complete
  candidate-bound preflight and verdict `INTEGRATION_READY`. Exact SDK 54
  Android exports for customer, picker, and rider are building under durable
  job `job-20260814T144819069Z-7145cadc`.
- The worker and preserved v19 candidate remain running and untouched. No
  real OTP was requested, sent, consumed, replayed, read, or exposed.

## 20:52 IST Live-Google Demo Candidate Retained

- Candidate `b209babdd621875ad84473424a277e5005a6f5cf` adds only the
  isolated demo Compose binding for the real file-backed Google provider and
  an independent host edge on port `15443`. Production MSG91, Google, and
  v19 Compose behavior remain unchanged.
- Source snapshot job `job-20260814T150942919Z-85cbfc06` passed with archive
  digest
  `sha256:0a6aa83cd3d84c8c5a7413851975fad19a5c34d648d5da5296283f8c33f1f47b`
  and runtime-input digest
  `aa5f00c4d48356e987a3b65c03a46e66349197565a20fdfffb33d44ace724d7c`.
  Image-reuse job `job-20260814T151052206Z-370ef5f1` proved every Core build
  input byte-identical to the prior candidate, retaining image
  `sha256:ba5e9202ebe488f4cac51a34521cdeb2ff9c60497175fe8895c10d2084c324a1`.
- The first fresh extraction exposed an established harness boundary: secure
  worker `umask 077` left the bind-mounted OpenBao configuration unreadable
  to UID 100. Job `job-20260814T151941900Z-e6a691bc` applied the repository's
  normal `a+rX` snapshot normalization and proved the complete file-byte
  digest unchanged before and after.
- Retained launch `job-20260814T152030315Z-12968b3d` passed. Project
  `zapna-v2-029-synthetic-4beb688e5446` is healthy with real Postgres,
  Kratos, OpenBao, bounded SeaweedFS, storage ingress, ClamAV, Core, and the
  isolated TLS edge. Its configuration digest is
  `sha256:371f97907f08a787ce1a48fc5803120113006b50501342e60d9d612c96b63ffc`;
  authentication is private file-backed demo transport and Google is the
  real file-backed provider.
- The next ordered check is an actual Google-backed location call before
  provider configuration is recorded green. The preserved production v19
  candidate, the earlier v2 demo stack, and the worker remain running and
  untouched. No real OTP was requested, sent, consumed, replayed, read, or
  exposed.

## 21:20 IST Candidate Runtime Stage Green; Owner Bootstrap Started

- Live provider job `job-20260814T152829736Z-85940138` executed the
  candidate's production Google location provider against Google Places with
  the real file-backed server key. India-only autocomplete returned five
  validated suggestions; the key and provider body were not retained.
- Fresh preflight `job-20260814T153255700Z-78dbee51` passed: all eight
  retained services are healthy, Core and Kratos answer, ClamAV answers,
  database head is `202608140035`, the exact Core image/configuration are
  bound, the TLS edge returns HTTP 200, and the certificate is valid through
  `2026-08-21T15:20:40Z`.
- An SSH-over-IAP loopback bridge exposed only the isolated v3 edge locally.
  On `zapna pixel`, Chrome rendered the v3 Core health response and the real
  Operator sign-in page. Expo Go loaded the SDK 54 customer bundle and
  rendered its real phone-login screen with the same v3 API/Kratos endpoint.
  No authentication request or OTP send was performed.
- Expo and Next generated task-local runtime files during this check. Their
  processes were stopped after evidence capture; three tracked generated
  files were restored byte-for-byte and `.next` was moved outside the
  worktree. The runtime binding is current again.
- All six `candidate-runtime` checks and the stage pass are recorded in
  `phase1-pilot-development-demo-v3`. The journey advanced in order to
  `owner-bootstrap/invite-provisioned`.
- The preserved production v19 stack, the earlier v2 demo stack, and the
  worker remain running. No real OTP was requested, sent, consumed, replayed,
  read, or exposed.

## 22:18 IST Owner Bootstrap Green; Store Configuration Started

- The private demo transport completed the real owner signup APIs without
  sending an SMS. The candidate persisted invitation
  `2e51b09a-2841-4db9-b885-0ef121ce42ec`, signup attempt
  `cc606904-86c9-4550-a06f-70c478eb1daf`, owner
  `ad28f7ee-9e53-4255-83e8-c6cf3a3638ea`, tenant
  `134d9d4e-e185-462a-9744-f928fe564661`, store
  `5f0c626e-183d-4e78-a34a-ea749da5eae9`, and outlet
  `c9efd1eb-4035-4c6a-bb6b-cd3eeb6bb4b5`.
- The first protected owner read exposed a real product seam: its route
  resolver labeled the authenticated browser as `api` and forwarded the whole
  Cookie header instead of the named Core session. Focused red-to-green
  regressions now bind the owner route to `operator_web` and parse
  `zapna_kratos_session` as bearer evidence.
- Disk pressure prevented a second full Go image extraction. No cache or
  retained candidate was pruned. A candidate-bound overlay build compiled the
  changed Core binary in tmpfs and layered it onto the proven image. Candidate
  `7cb75acc70d86a65511b3070a1708e4a1860b898`, image
  `sha256:bfa01e44b1192c441f8d059bab6a23d5e0ef58f1fcbd00f8a83bacaca8329079`,
  and runtime-input digest
  `e7e400b8550a1a7782e99c976f53346b385a9b45dbe572b6aceae487027bcb59`
  are now retained.
- Only Core was recreated. The other seven service container identities and
  health states remained byte-for-byte checkpoint-equivalent. Reusing the
  original private cookie and device proof then returned HTTP 200 from both
  session context and owner store-shell; no OTP resend was required.
- Candidate preflight, all six candidate-runtime checks, and all five
  owner-bootstrap checks are recorded green. The ordered development journey
  has advanced to `store-outlet-configuration/operator-workspace`.
- The worker, preserved production v19 stack, and retained demo stacks remain
  running. No real OTP was requested, sent, consumed, replayed, read, or
  exposed.

## 23:23 IST Store-Settings Database Repair Deployed

- The first settings read succeeded on the persisted owner, store, and outlet,
  but its initial PUT failed closed with HTTP 503 and no partial write.
  Candidate-bound rollback diagnostic
  `job-20260814T170348934Z-8e0e6f49` isolated SQLSTATE `42702`: the
  store-settings function's `ON CONFLICT (tenant_id, store_id, outlet_id)`
  names collided with its `RETURNS TABLE` output variables.
- Commit `370dc9508ce359d5e217d59dc9475a12afa54d31` replaces that target with
  the exact `phase1_store_settings_pkey` constraint in additive migration
  `202608140036_v2_013_store_settings_conflict_repair.sql`. Focused
  serviceability and authority tests pass, and the V2-029 migration gate is
  green 16/16.
- A candidate-bound overlay rebuild retained all unchanged bytes, rebuilt only
  the affected database authority/migration inputs, and normalized five
  task-owned snapshot files to mode `0644` for UID-1000 migration
  readability. Durable image receipt
  `job-20260814T174723169Z-23ab90a4` binds candidate `370dc950` to
  `sha256:6e38d0585b8347ae20af94634ff459af0e76e03959bfe2c90f44b6ed8340b2bf`.
- Durable deployment `job-20260814T175025880Z-a8a731c3` re-attested database
  authority at head `202608140035`, applied migration `202608140036`, and
  rebound Core healthy to the repaired image. The other seven retained
  service container identities and health checkpoint remain unchanged.
- The repaired settings transaction has now returned configured version 1 and
  the same server-issued store/outlet identifiers. Its final sanitized
  evidence verifier is being completed before the journey records this check.
  The worker and production v19 remain running and untouched. No real OTP was
  requested, sent, consumed, replayed, read, or exposed.

## 00:30 IST Serviceability Green; Commercial Authorization Isolated

- Candidate `b639742767be5e91d7c492ed93a679b9bbed3344` now reads the persisted
  setup outlet correctly and has completed the ordered workspace,
  store-settings, and serviceability-policy checks. The development journey is
  at `store-outlet-configuration/commercial-configuration`.
- The first commercial read fails before its handler with
  `system.dependency_unready`. Durable diagnostics
  `job-20260814T184907176Z-36fc9df6` and
  `job-20260814T185659263Z-b4bf9eae` prove that the same candidate, runtime
  role, tenant, store, and outlet can execute the exact commercial snapshot
  reader and correctly return `outlet_exists=true`, `configured=false`.
  The denial is therefore in route authorization, not the commercial
  transaction, database grants, RLS, rate limiting, or persisted product
  state.
- The remaining source mismatch is narrow: the shared operator route resolver
  authenticates browser requests as generic `api`, while the retained owner
  session is authoritatively bound to `operator_web`. The already-proven owner
  resolver uses the correct bound surface. A focused regression and one-line
  resolver correction are the next direct golden-edge repair.
- The worker remains `RUNNING`, all eight retained services remain healthy,
  and the seven non-Core container checkpoint is unchanged. The host disk has
  only about 87 MiB free, so no cache pruning, retained-candidate recreation,
  or speculative build has been attempted.
- The production v19 candidate remains untouched. No real OTP was requested,
  sent, consumed, replayed, read, or exposed; the isolated demo transport
  remains the only SMS substitute for development execution.
