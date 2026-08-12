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
