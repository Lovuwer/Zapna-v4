spec_id: V2-016
title: Picker Expo App Device Pairing, Picking, Substitution, And Handoff
contract_status: phase1_local_ci_lab_staging_implementation_ready_only
production_enablement_status: BLOCKED
readiness_verdict: not_production_ready
generated_at: 2026-06-15

# V2-016 Picker Expo App Device Pairing, Picking, Substitution, And Handoff

## Status

V2-016 is ready only for Phase 1 local, CI, lab, and staging implementation behind disabled production flags. It is not production-ready and must not be used to enable live customer-order mutation, live substitution/customer consent side effects, refund-triggering removals, production handoff completion, broad internal or public distribution, multi-outlet binding, or native mTLS until every blocked decision and production gate in this spec is closed.

The picker app is an Expo Router, React Native, TypeScript app. Scanner, scale, local edge, and offline facts are evidence only. The Zapna backend remains authoritative for barcode acceptance, weight acceptance, substitution policy, pack readiness, handoff confirmation, audit, and recovery.

## Purpose And User Problem

Picker staff need a paired, authorized device that lets them scan products, capture scale evidence, handle unavailable/substitution states, pack orders, and hand off to riders without allowing local devices, offline queues, or store-edge hardware to create unauthorized business state. Store operations and support need redacted diagnostics, recovery paths, audit trails, and rollback controls for stuck pairing, lost devices, conflicts, and handoff failures.

## Phase 1 Scope

Build now for local, CI, lab, and staging:

- `apps/picker-app` Expo Router app with typed routes, guarded navigation, React Native, and TypeScript.
- EAS development and preview profiles with runtimeVersion/channel checks.
- Generated TypeScript API client integration against contract fakes and staging routes once the OpenAPI source is approved.
- Staff auth/session restore, paired-device guard, min-app-version guard, settings, diagnostics, and support bundle export.
- Operator-created pairing QR scan, Storefront API pairing claim, and `picker_device` binding.
- `edge-picker-device-token` local store-edge credential lane for Phase 1 evidence reads.
- `expo-camera` `CameraView` barcode/QR scanning UI for pairing QR, product barcodes, and handoff QR.
- Shared TypeScript barcode parser for EAN-13 price/weight-label preview only.
- Backend barcode validation and backend weight validation clients.
- Store-edge scale evidence read through V2-009 simulator/lab fixtures.
- Unavailable-item reason capture and V2-059 substitution policy/candidate UI against contract fakes.
- QR and OTP handoff UI with live server challenge/confirmation validation.
- SQLite non-secret order cache and dependency-ordered offline queue.
- SecureStore adapter for small auth/device metadata only.
- Device-lab harness for the target Android tablet and optional iOS staff build when approved.
- Redacted logs, metrics, traces, support bundle, alert fixtures, rollback smoke, and event-schema tests.

Keep disabled for production until gates pass:

- Live customer-order mutation.
- Live substitution/customer consent side effects.
- Refund-triggering unavailable removals.
- Production handoff challenge completion.
- Broad internal, MDM, app-store, or public distribution.
- Multi-outlet device binding.
- Native mTLS.
- Any picker workflow that depends on unresolved V2-003, V2-009, V2-015, V2-018, V2-024, V2-026, V2-028, V2-038, V2-039, V2-040, V2-051, V2-052, V2-059, release, hardware, or support gates.

## Expo SDK And Native Module Baseline

The picker app inherits the current Zapna mobile baseline: Expo Router, React Native, TypeScript, EAS, Expo SDK 56, or a later SDK that the release owner explicitly approves and records in the release manifest. Expo SDK and native-module dependencies must be installed through `npx expo install` or an approved workspace wrapper that preserves Expo version compatibility. Direct package-manager additions for SDK/native packages require release-owner approval and a fresh compatibility check.

React Native New Architecture is required. `newArchEnabled: false` is forbidden in picker app config, native config, generated prebuild output, release profiles, and docs snippets. Any native module or config plugin change requires new EAS development and preview builds, runtimeVersion/channel compatibility evidence, exact device-lab validation, and rollback/support notes before it can count toward release readiness.

Scanner and native validation evidence must come from EAS development builds and EAS preview builds on the approved device matrix. Expo Go, Snack, web-only, simulator-only, or JS-only runs may be used for developer smoke, but they are not release-readiness evidence for scanner, SecureStore, SQLite, FileSystem, native permissions, runtimeVersion, or support-bundle behavior.

Barcode and QR scanning must use `expo-camera` (`CameraView` and the current Expo Camera scanner APIs). Do not add or reintroduce `expo-barcode-scanner`; it is treated as scanner-module drift and must be rejected in implementation review.

Prohibited dependency/config drift for V2-016:

- `expo-background-fetch`; picker background work must not depend on deprecated background fetch APIs.
- `sentry-expo`; use the current approved `@sentry/react-native` Expo integration only if observability ownership approves it.
- `react-native-fs`; support-bundle file work must use the approved `expo-file-system` adapter.
- Legacy `expo-file-system` APIs or `expo-file-system/legacy` outside a small support-bundle adapter approved by the mobile/release owner.
- AsyncStorage (`@react-native-async-storage/async-storage`) for queues, caches, idempotency records, auth/session restore, or support-bundle staging unless a later accepted spec or ADR approves the exception.
- Any `newArchEnabled: false` configuration.

## Roles And Permissions

Permissions are capability-based, tenant/outlet/object scoped, route-bound, and audit-emitting. Display role names are not authorization.

| Actor | Required capability | Allowed actions | Forbidden actions | Audit event |
|---|---|---|---|---|
| Operator | `picker_pairing_session:create` scoped to tenant/outlet | Create and revoke pairing sessions for approved devices | Claim a QR for another staff user, bypass expiry, bind multi-outlet devices | `picker_pairing_session_created`, `picker_pairing_session_revoked` |
| Picker staff | `picker_app:use`, `picker_device:claim`, assigned order scope | Claim own pairing QR, view assigned orders, capture scan/scale evidence, submit allowed picking drafts, request handoff confirmation | Mutate inventory/pricing/payment/refund, complete handoff offline, access unassigned orders | `picker_device_pairing_claimed`, `picker_line_scan_validated`, `picker_handoff_confirmed` |
| Store ops supervisor | `picker_conflict:review`, `picker_device:revoke` scoped to outlet | Revoke lost devices, review queue conflicts, request canonical recovery actions | Directly override customer consent, refunds, invoice, inventory, or order saga states outside owning APIs | `picker_recovery_action_requested` |
| Support agent | `support_case:picker_read` case scoped | View redacted diagnostics, generate support bundle, see safe lookup keys and current state | View raw secrets, raw OTPs, payment data, raw customer contact details not needed for picking, or mutate order state | `picker_support_bundle_generated` |
| Support lead / break-glass approver | `support_case:picker_recovery_approve` plus fresh step-up | Approve runbook-backed recovery when owner policy allows it | Single-person refund/customer-impacting recovery unless Finance/Ops policy approves | `picker_break_glass_approved` |
| SRE / release owner | `picker_release:operate` | Enable/disable flags, rollback EAS update, validate dashboards and smoke | Bypass go/no-go gates or publish without manifest/signing evidence | `picker_release_rollback_started` |
| Security / privacy owner | `picker_security:approve`, `retention:approve` | Approve QR/token policy, mTLS decision, retention class, redaction tests | Allow raw secrets or unclassified PII in logs, SQLite, events, or support bundles | `picker_security_policy_approved` |

## Source Of Truth

| Domain | Source of truth | V2-016 role | Write path | Rollback/support visibility |
|---|---|---|---|---|
| Staff identity, session, OTP, step-up, device posture | V2-026 identity/auth/device-binding authority | Consume staff session and posture result | Storefront API auth endpoints only | Auth/audit dashboard; fail closed when unavailable |
| Pairing session and `picker_device` | Storefront API database | Claim QR and store non-secret local metadata | Storefront API pairing endpoints | Revoke session/device; support sees redacted device state |
| Local edge health, scanner events, scale readings, print evidence | V2-009 store-edge | Read evidence only | `/edge/v1` evidence endpoints using scoped token | Edge dashboard/logs; no business rollback authority |
| Catalog/listing/barcode/inventory facts | V2-024 with V2-018 barcode/catalog alignment | Display and submit evidence for backend validation | Storefront API validation endpoints | Inventory mismatches create support/recovery cases only |
| Order lifecycle, reservation, fulfillment, terminal line states | V2-003 canonical order saga | Display assigned orders and submit allowed picker actions | Storefront API order/picking endpoints | Recovery through V2-003-approved actions only |
| Pricing, tax, refund, invoice effects | V2-039/V2-040 and refund/exception owners | No direct authority | Disabled in Phase 1 production | Refund/recovery authority is a blocked decision |
| Substitution policy and customer consent state | V2-059 | Render candidates and consent state; block pack/handoff until resolved | Storefront API substitution endpoints | Policy owner runbook; no offline customer-notifying mutation |
| Handoff challenge and confirmation | Storefront API aligned with V2-015 and V2-028 | Scan/enter challenge evidence and show server result | Storefront API handoff endpoints | Reset/reissue only through support runbook |
| Offline queue/conflict cache | Local SQLite | Temporary non-secret pending operations | Replay endpoint with idempotency and expected versions | Conflict review route; never overwrites newer server state |
| Audit/events/retention/redaction | V2-051 event registry and V2-052 retention classes | Emit registered safe events and support bundles | Event gateway/audit writer | Redacted support/admin views; event schema rejects block release |

## Storefront API Contract

All Storefront API calls use HTTPS, staff auth, tenant/outlet/object authorization, generated TypeScript clients, schema validation, generated/returned request and correlation IDs, idempotency for state-changing calls, safe error codes, and V2-052 retention classes. Optional `X-Request-Id`, `X-Correlation-Id`, and client operation headers are correlation only and excluded from idempotency scope, request hash, replay, and conflict authority. State-changing endpoints emit audit and product events listed in this spec. Responses must never include raw secrets except the one-time edge token response body, which must be excluded from logs, support bundles, analytics, and SQLite.

OpenAPI/generated-client source is a production blocker until approved; see `BD-API-001`.

| Operation | Method/path | Auth | Request schema | Success schema | Status and error behavior | Idempotency/retry/versioning |
|---|---|---|---|---|---|---|
| Create pairing session | `POST /staff/picker/pairing-sessions` | Operator capability, tenant/outlet scoped | `CreatePickerPairingSessionRequest`: `tenant_id`, `outlet_id`, `device_label`, optional `staff_user_id`, `expires_in_seconds <= 600` | `PickerPairingSession`: `pairing_session_id`, signed `qr_payload`, `issuer`, `kid`, `expires_at`, `state` | `201`; `400 INVALID_REQUEST`; `401 UNAUTHENTICATED`; `403 FORBIDDEN`; `409 DUPLICATE_LABEL`; `422 UNSUPPORTED_OUTLET` | Required `Idempotency-Key` header; retry `408/429/5xx` with backoff; API version header required |
| Revoke pairing session | `POST /staff/picker/pairing-sessions/{pairing_session_id}/revoke` | Operator or support lead | `RevokePairingSessionRequest`: `reason_code`, `support_case_id` when support-initiated | `PickerPairingSession` with `state=revoked` | `200`; `403`; `404`; `409 ALREADY_CLAIMED_OR_EXPIRED` | Required `Idempotency-Key` header; emits audit |
| Claim pairing QR | `POST /staff/picker/device-pairing/claim` | Staff session plus signed QR | `ClaimPickerDeviceRequest`: `pairing_session_id`, QR `nonce`, `qr_signature`, `device_facts`, `platform`, `app_version`, `push_mode`, `posture_evidence` | `PickerDeviceBootstrap`: `picker_device_id`, `tenant_id`, `outlet_id`, `device_state`, `allowed_edge_credential_mode`, `server_time` | `201`; `400`; `401 QR_SIGNATURE_INVALID`; `403 STAFF_SCOPE_DENIED`; `409 QR_ALREADY_CLAIMED`; `410 QR_EXPIRED`; `422 POSTURE_FAILED`; concurrent claims allow exactly one success | Required `Idempotency-Key` header; one-time claim transaction; retry only when server confirms unknown result |
| Issue edge token | `POST /staff/picker/device-token` | Staff session and active paired device | `IssueEdgePickerDeviceTokenRequest`: `picker_device_id`, `edge_gateway_id`, `assignment_scope`, `device_posture`, `app_version` | `EdgePickerDeviceTokenResponse`: bearer token, `exp`, `scopes`, `jti`, `gateway_id` | `200`; `401`; `403 DEVICE_REVOKED`; `403 WRONG_OUTLET`; `403 MISSING_SCOPE`; `409 POSTURE_STALE`; `423 PRODUCTION_DISABLED` | No client-side retry on denial; token body never logged; max lifetime 8 hours or V2-026 stricter |
| List picker assignments | `GET /staff/picker/assignments?outlet_id=&since_version=` | Picker staff capability | Query only | `PickerAssignmentsResponse`: assigned orders, line display state, `order_version`, stale timestamp | `200`; `401`; `403`; `409 DEVICE_NOT_PAIRED`; `426 APP_VERSION_UNSUPPORTED` | Safe retry; response version required |
| Validate barcode | `POST /staff/picker/orders/{order_id}/lines/{line_id}/scan-validations` | Assigned picker and paired device | `ValidateBarcodeRequest`: `barcode_hash`, safe parsed fields, optional raw barcode only if V2-052 approved, `listing_version`, `order_version`, evidence IDs | `ScanValidationResult`: `matched`, `weigh_required`, `rejected`, `reason_code`, `next_required_action`, `new_order_version` | `200`; `400`; `403`; `404`; `409 ORDER_VERSION_CONFLICT`; `422 WRONG_ITEM`; `422 STALE_LABEL`; `423 PRODUCTION_DISABLED` | Required `Idempotency-Key` header; retry unknown `5xx`; must not advance line without success |
| Validate weight | `POST /staff/picker/orders/{order_id}/lines/{line_id}/weight-validations` | Assigned picker and paired device | `ValidateWeightRequest`: `scale_id`, `reading_id`, `reading_grams`, `stable`, `timestamp`, `calibration_status`, `edge_gateway_id`, `edge_request_id`, `order_version` | `WeightValidationResult`: `accepted`, `rejected`, `reason_code`, MAV/tolerance decision, `new_order_version` | `200`; `409`; `422 SCALE_UNSTABLE`; `422 CALIBRATION_STALE`; `422 MAV_REJECTED`; `423 PRODUCTION_DISABLED` | Required `Idempotency-Key` header; no blanket 5 percent tolerance |
| Mark unavailable | `POST /staff/picker/orders/{order_id}/lines/{line_id}/unavailable` | Assigned picker | `MarkUnavailableRequest`: server enum `reason_code`, evidence IDs, `order_version` | `UnavailableResult`: `state`, `required_next_action`, `new_order_version` | `200`; `403`; `409`; `422 INVALID_REASON`; `423 PRODUCTION_DISABLED` for live customer/refund effects | Required `Idempotency-Key` header; offline draft only until replay accepted |
| Resolve substitution policy | `POST /staff/picker/orders/{order_id}/lines/{line_id}/substitution-policy-resolutions` | Assigned picker | `SubstitutionPolicyRequest`: unavailable state, candidate IDs, evidence IDs, `order_version` | `SubstitutionPolicyResult`: ranked candidates, consent state, blocked reason, `new_order_version` | `200`; `409`; `422 POLICY_UNAVAILABLE`; `423 V2_059_GATE_CLOSED` | Safe retry; customer-notifying mutation cannot be queued offline |
| Submit pack | `POST /staff/picker/orders/{order_id}/pack` | Assigned picker | `PackSubmitRequest`: bag count, seal IDs, line terminal-state version, evidence IDs, `order_version` | `PackResult`: `accepted` or `rejected`, `pack_state`, `new_order_version` | `200`; `409 ORDER_VERSION_CONFLICT`; `422 NON_TERMINAL_LINES`; `422 SEAL_ID_INVALID`; `423 PRODUCTION_DISABLED` | Required `Idempotency-Key` header; no offline finalization |
| Create handoff challenge | `POST /staff/picker/orders/{order_id}/handoff-challenges` | Assigned picker, packed order | `CreateHandoffChallengeRequest`: `handoff_mode=qr|otp`, rider assignment ID when known, `order_version` | `HandoffChallenge`: `challenge_id`, signed QR or OTP metadata, TTL, `state` | `201`; `403`; `409`; `422 ORDER_NOT_PACKED`; `423 PRODUCTION_DISABLED` | Required `Idempotency-Key` header; signed challenge; no raw OTP in logs |
| Confirm handoff | `POST /staff/picker/orders/{order_id}/handoff-confirmations` | Assigned picker and rider assignment validation | `ConfirmHandoffRequest`: `challenge_id`, signed QR proof or OTP value, rider proof, `order_version` | `HandoffResult`: `confirmed`, `rejected`, `expired`, `conflict`, `new_order_version` | `200`; `401 OTP_INVALID`; `403 WRONG_RIDER`; `409 DUPLICATE_DIFFERENT_PAYLOAD`; `410 CHALLENGE_EXPIRED`; `423 PRODUCTION_DISABLED` | Required `Idempotency-Key` header; duplicate same header/request hash is idempotent |
| Replay offline queue | `POST /staff/picker/offline-replay` | Picker staff, paired device | `OfflineReplayRequest`: ordered operations, dependency graph, payload hashes, expected versions | `OfflineReplayResult`: accepted receipts, stopped operation, conflict IDs | `200`; `207 PARTIAL_STOPPED`; `409 VERSION_CONFLICT`; `422 NON_QUEUEABLE_OPERATION` | Replay request uses its own `Idempotency-Key` header; per-operation body idempotency keys are forbidden; stop at first dependency/version conflict |
| Request recovery action | `POST /admin/picker/recovery-actions` | Case-scoped support lead or store ops supervisor | `PickerRecoveryActionRequest`: `case_id`, object type/id, reason code, desired action, evidence links, approver IDs | `PickerRecoveryActionResult`: accepted, rejected, escalation required, audit ID | `202`; `403`; `409 OWNER_GATE_CLOSED`; `422 UNSUPPORTED_ACTION` | Required `Idempotency-Key` header; no direct refund/order mutation unless owning policy permits |
| Generate support bundle | `POST /admin/picker/support-bundles` | Case-scoped support agent | `PickerSupportBundleRequest`: `case_id`, order/device IDs, time range, redaction profile | `PickerSupportBundle`: artifact ID, redaction manifest, expiry | `202`; `403`; `404`; `422 REDACTION_PROFILE_MISSING` | Safe retry; artifact retention class required |

## V2-009 Store-Edge Contract

V2-009 owns drivers, local `/edge/v1`, hardware preflight, durable local logs, simulator/lab/real-device modes, and hardware authority. V2-016 owns picker-client behavior only. Local endpoints return evidence and device/gateway state, never business acceptance.

| Operation | Method/path | Credential | Request/response | Error behavior | Retry/versioning |
|---|---|---|---|---|---|
| Health | `GET /edge/v1/health` | `edge-picker-device-token` with `edge.health:read` | Returns gateway ID, tenant/outlet, clock, mode, hardware summary, log watermark | `401/403` for token problems; `503 EDGE_UNAVAILABLE`; wrong outlet/gateway denied | Safe retry with backoff; app must surface local health degraded |
| Hardware list | `GET /edge/v1/hardware` | `edge.hardware:read` | Returns scanner/scale/printer IDs, capabilities, calibration status, firmware, readiness | `403 MISSING_SCOPE`; `503 HARDWARE_DRIVER_UNAVAILABLE` | Safe retry; no local mutation |
| Scanner events | `GET /edge/v1/scanner/events?since=` | `edge.scanner:read` | Returns event IDs, barcode type, barcode hash or raw only when approved, timestamp, scanner ID | `422 UNSUPPORTED_BARCODE`; local evidence does not advance line | Client deduplicates by event ID |
| Scale latest reading | `GET /edge/v1/scale/readings/latest?scale_id=` | `edge.scale:read` | Returns `scale_id`, `reading_id`, grams, stable flag, timestamp, calibration status | `422 SCALE_UNSTABLE`; `422 CALIBRATION_STALE`; `503 SCALE_OFFLINE` | Client may cache pending evidence only |
| Label/packing slip print, if enabled | `POST /edge/v1/print/jobs` | `edge.print:create` explicit scope | Backend-owned print payload ID, printer ID, `Idempotency-Key` header | `403 MISSING_SCOPE`; `409 DUPLICATE_JOB`; `422 PAYLOAD_NOT_BACKEND_SIGNED` | Physical side effect only; payload truth owned by backend |

Picker clients are denied cash drawer, customer display mutation, hardware pairing, device replacement, gateway update, DLQ replay, direct ERP, Frappe, Tally, BYO-ERP, payment-provider, and bank-device access.

## State Machines And Acceptance Rules

| State machine | Source of truth | Allowed states | Required transitions and gates | Rejected transitions |
|---|---|---|---|---|
| Pairing session | Storefront API | `created`, `claimed`, `expired`, `revoked` | `created -> claimed` only once inside TTL and signature/issuer validation; `created -> expired` after TTL; `created -> revoked` by authorized operator/support | Claim after expiry, replay, forged issuer/signature, second claimant, wrong tenant/outlet |
| Picker device | Storefront API | `paired`, `active`, `suspended`, `revoked`, `replaced` | Claim creates `paired`; token issue requires `active`; lost device goes `revoked`; replacement requires new pairing | Multi-outlet binding, local-only activation, active token after revocation |
| Picker authorization | V2-026 plus Storefront API | `unauthenticated`, `staff_authenticated`, `paired_device_verified`, `assignment_active`, `denied` | Every picker route requires staff session, paired active device, tenant/outlet scope, assignment, posture, min app version | POS token use, unassigned order access, stale posture, unsupported app version |
| Pick line | V2-003/Storefront API | `assigned`, `scan_pending`, `scan_evidence_captured`, `server_validating`, `matched`, `weigh_required`, `unavailable_pending`, `substitution_pending`, `picked`, `removed`, `substituted`, `rejected`, `conflict` | Only backend validation can move to `matched`, `weigh_required`, or terminal line states; pack requires all lines terminal | Client parser advancing state, offline accepted completion, overwrite newer order version |
| Substitution consent | V2-059/Storefront API | `not_required`, `pending`, `accepted`, `rejected`, `expired`, `operator_override_required`, `resolved` | UI displays server-ranked candidates and consent state; pack/handoff blocked until server returns terminal/resolved outcome | Hardcoded auto-substitution, customer silence as consent, offline customer-notifying proposal |
| Pack | Storefront API/V2-003 | `not_ready`, `ready`, `submitted`, `accepted`, `rejected`, `conflict` | `ready` requires every line server terminal; `accepted` requires current order version, bag count, seal IDs, unresolved-exception check | Pack finalization offline, pack with pending consent, pack with stale order version |
| Handoff | Storefront API aligned with V2-015/V2-028 | `not_started`, `challenge_created`, `proof_captured`, `server_validating`, `confirmed`, `expired`, `rejected`, `conflict` | Challenge must be server-minted, assignment-bound, TTL-bound, one-time; confirmation requires live server validation | Offline confirmation, wrong rider, captured/reused QR after confirmation, brute-force OTP |
| Offline queue | Local SQLite plus Storefront API replay | `empty`, `enqueued`, `replaying`, `accepted`, `retryable_failed`, `conflict`, `terminal_failed` | Queue stores only allowed operations, dependency order, `Idempotency-Key` header hashes by default, payload hash, expected version; raw replay header values require the narrow storage exception below; stop on conflict | Queueing accepted barcode/weight completion, pack finalization, handoff confirmation, secrets, customer-notifying mutation |
| Conflict review/recovery | Storefront API/admin support | `created`, `triaged`, `owner_required`, `approved`, `applied`, `closed`, `rejected` | Case-scoped actor chooses owner-approved action; immutable audit and support case required | Direct refund/inventory/order mutation without owning spec approval |
| Audit | V2-051/V2-052 | `emitted`, `accepted`, `schema_rejected`, `redaction_failed`, `retained`, `expired` | All protected/state-changing actions emit schema-registered safe audit; redaction failure blocks release | Dropping audit on success path, logging raw tokens/OTPs/secrets |

## QR, Token, OTP, And Device Security

Pairing QR payload format:

- Canonical signed payload fields: `v`, `issuer`, `aud=picker-app`, `kid`, `pairing_session_id`, `tenant_hint`, `outlet_hint`, `nonce`, `iat`, `exp`, `signature`.
- `tenant_hint` and `outlet_hint` are display/routing hints only; Storefront API derives authoritative tenant/outlet from `pairing_session_id`.
- QR TTL must be at most 10 minutes in Phase 1.
- `nonce` must provide at least 128 bits of entropy and be generated server-side.
- Signature/MAC verification must validate canonicalization, issuer, audience, key ID, expiry, nonce, revocation, and one-time session state before any device record is created.
- Forged payload, issuer mismatch, unknown key, bad canonicalization, expired QR, revoked QR, replayed QR, and concurrent second claim must fail closed and emit denial audit.
- Claim race handling must be a single transaction or equivalent compare-and-set update where exactly one claimant wins and all losers receive deterministic `409 QR_ALREADY_CLAIMED`.
- Signed QR payloads are revocable by session ID and must not be accepted after key rotation invalidates the signing key.

Edge token requirements:

- Issued only by Storefront API after staff auth, active paired device, tenant/outlet, gateway, assignment, posture, min app version, and flag checks.
- Audience `edge-picker`.
- Claims include `tenant_id`, `outlet_id`, `edge_gateway_id`, `picker_device_id`, `staff_user_id`, `assignment_scope`, `scopes`, `jti`, `iat`, and `exp`.
- Max lifetime is 8 hours or the stricter V2-026 policy.
- Revocation is checked by Storefront API and synced to V2-009 at least once per minute while online.
- V2-009 rejects expired, revoked, wrong-audience, wrong-gateway, wrong-outlet, wrong-scope, malformed, and production-disallowed token credentials.
- Token body is kept only in SecureStore/session memory according to V2-026 policy and is forbidden in SQLite, analytics, logs, support bundles, or crash reports.

Handoff QR and OTP requirements:

- Handoff QR is server-minted, signed, assignment-bound, order-version-bound, TTL-bound, one-time, and cannot confirm offline.
- Captured or reused handoff QR after confirmation returns deterministic `409` or `410` and emits abuse telemetry.
- OTP is server-generated, server-verified, never stored in SQLite, never emitted in logs/events/support bundles, and rate-limited per challenge, staff device, rider assignment, and outlet.
- Exact OTP attempt and lockout thresholds are blocked for production; see `BD-SEC-003`. Contract tests must include brute-force denial and lockout behavior using the approved threshold before production.

Optional native mTLS:

- Native mTLS is not in Phase 1 production scope.
- If later selected, it requires a custom Expo native module/config plugin, new EAS builds, runtimeVersion compatibility, hardware/device tests, revocation tests, reinstall/update tests, and support runbooks.
- Phase 1 must not store PEM private keys, raw cert keys, or large cert payloads in JavaScript-readable storage.
- If mTLS is later enabled, endpoint semantics stay unchanged; only credential proof changes.

## Offline Queue And Local Storage

SecureStore is for small auth/device/edge secret material only: access/session/refresh material if V2-026 allows local storage, paired-device secret metadata, and the short-lived edge token body while valid. SecureStore must not be used as a queue, cache, support-bundle staging area, or large payload store.

SQLite may store non-secret operational data only:

- Assigned order cache with stale timestamp.
- Line display state.
- Safe parsed barcode evidence and barcode hash.
- Scale evidence IDs.
- Offline operation records.
- Idempotency key hashes by default.
- Expected versions.
- Payload hashes.
- Dependency graph.
- Replay receipts.
- Conflict records.

Raw opaque replay `Idempotency-Key` header values may be stored only when the owning API contract explicitly requires replay of the original header value and no derived replay token is available. This exception must be short-lived, redacted from diagnostics, excluded from support bundles, forbidden in analytics/crash reports, and purged immediately after accepted replay, rejected replay, or terminal failure. Hashes remain the default support, event, and conflict-reference surface.

SQLite must not store access tokens, refresh tokens, OTPs, private keys, raw certificate material, edge token bodies, raw customer contact details not required for picking, payment data, provider secrets, or raw barcode values unless V2-052 explicitly approves raw retention. SQLite is non-secret operational storage only.

Queueable Phase 1 operations are start-pick draft when the backend contract fake permits it, safe scan evidence capture, safe scale evidence capture, draft unavailable reason, draft bag count, and retryable sync acknowledgement. Non-queueable offline completions are accepted barcode line completion, accepted weight completion, customer-notifying substitution proposal, auto-substitution commit, refund-triggering removal, pack finalization, and handoff confirmation.

Replay preserves dependency order, sets the required `Idempotency-Key` header, includes payload hash, stops on version conflict, never overwrites newer server state, and surfaces the conflict review route. Replay uses only idempotency key hashes unless the owning API contract requires the original raw header value under the narrow exception above.

## Analytics, Events, Monitoring, And Privacy

Every API/event/dashboard requirement must name producer, consumer, schema/payload, error behavior, ownership, and privacy constraints. V2-016 events are blocked from production until V2-051 registry acceptance and V2-052 retention/redaction classes are assigned.

Required event schemas:

| Event | Producer | Consumer/owner | Payload | Error behavior | Privacy/retention |
|---|---|---|---|---|---|
| `picker_pairing_session_created` | Storefront API | Ops, audit | tenant/outlet, session ID, device label hash, issuer, expiry, actor ID, trace ID | Schema reject blocks QR display | No raw QR secret; audit retention |
| `picker_device_pairing_claimed` | Storefront API | Ops, security, audit | picker device ID, staff ID, tenant/outlet, platform, app version, posture result, trace ID | Claim fails if audit unavailable in production | No hardware serial unless classified |
| `picker_device_pairing_denied` | Storefront API | Security dashboard | reason code, issuer/kid, tenant/outlet hint, device fingerprint hash, trace ID | Denial still emits best-effort local error; production alert on emit failure | No raw signature/token |
| `edge_picker_device_token_issued` | Storefront API | Security, edge ops | token `jti`, picker device ID, gateway, scopes, expiry, actor ID | Token not issued if audit unavailable in production | Token body forbidden |
| `edge_picker_device_token_denied` | Storefront API/V2-009 | Security, support | denial reason, device/gateway IDs, tenant/outlet, trace ID | Denial is user-visible and support-correlatable | No token body |
| `picker_scan_validation_completed` | Storefront API | Ops, catalog/inventory owner | order/line IDs, barcode hash, validation result, reason, order version | Validation failure must not advance line | Raw barcode only if V2-052 approved |
| `picker_weight_validation_completed` | Storefront API | Ops, hardware/legal metrology owner | order/line IDs, scale/reading IDs, grams, stable flag, calibration status, result, reason | Rejection leaves line non-terminal | No customer PII |
| `picker_substitution_state_changed` | Storefront API/V2-059 | Ops, substitution owner | order/line IDs, previous/new consent state, policy version, candidate IDs, reason | Pack/handoff stays blocked on emit/schema failure in production | No raw customer contact |
| `picker_queue_operation_enqueued` | Picker app | Ops/support | operation type, dependency count, expected version, payload hash, local queue age | Emit failure is captured in support bundle; no server mutation | No secrets or raw payload |
| `picker_queue_operation_replayed` | Storefront API | Ops/support | client operation reference, `idempotency_record_ref_hash`, result, version, conflict ID | Stops at first conflict | Payload hash only |
| `picker_pack_submitted` | Storefront API | Ops/order owner | order ID, bag count, seal ID hashes, terminal-state version, result | Rejection keeps pack not accepted | Seal IDs hashed in analytics |
| `picker_handoff_challenge_created` | Storefront API | Ops/rider owner/security | order ID, challenge ID, mode, rider assignment ID, expiry | Production challenge disabled if audit unavailable | No OTP value |
| `picker_handoff_confirmed` | Storefront API | Ops/rider/order owner | order ID, challenge ID, rider assignment ID, result, order version | Wrong rider/replay emits denial event | No OTP value |
| `picker_support_bundle_generated` | Support API | Support/privacy | case ID, artifact ID, redaction profile, expiry, actor ID | Generation fails on redaction-profile error | Redacted artifact retention class |
| `picker_recovery_action_requested` | Support API | Support/Ops/audit | case ID, object ID/type, action, reason, approvers, owner gate | Unsupported actions return `422`/`409` | Case-scoped, masked views |
| `picker_release_rollback_started` | Release tooling | SRE, support, product | release ID, runtimeVersion, channel, flags, trigger, owner, validation result | Rollback must leave audit/history/read paths intact | No user PII |
| `picker_redaction_validation_failed` | Tests/support tooling | Privacy/SRE release gate | artifact type, field class, failing rule, trace ID | Any production failure blocks release | No leaking field value in event |

Operational metrics and alerts:

| Metric/dashboard | Owner | Threshold for alert or release block | Required drill |
|---|---|---|---|
| Pairing claim denial rate by outlet/reason | Security/Ops | Warn >5% in 15 minutes; page on QR signature/issuer failures >3 per outlet in 15 minutes | Forged, expired, replayed, and concurrent claim drill |
| Edge token denial/revocation lag | Security/V2-009 owner | Warn >5% token denials in 15 minutes; page revocation sync lag >60 seconds | Lost-device revoke drill |
| Barcode validation latency/error | Storefront API owner | Warn p95 >1000 ms or `5xx` >2% for 15 minutes | Wrong item/stale label fixture drill |
| Weight validation latency/rejection reason | Hardware/legal metrology owner | Warn p95 >1500 ms; release block on calibration-stale accepted result | Calibration-stale drill |
| Offline queue age/conflicts | Mobile/Ops | Warn oldest queue item >15 minutes online; page conflicts >10 per outlet/hour | Version conflict replay drill |
| Handoff failure/OTP lockout | Rider/Ops/Security | Warn handoff rejection >2% in 15 minutes; page brute-force lockouts above approved threshold | Wrong rider/reused QR/OTP brute-force drill |
| Support bundle and redaction validation | Support/Privacy | Release block on any token/OTP/private key/raw contact leak | Bundle generation and redaction failure drill |
| Event schema reject rate | Data/V2-051 owner | Release block on any required event schema rejection in smoke | Event contract smoke |
| Rollback smoke | SRE/release owner | Release block on failed flag rollback or EAS update rollback validation | Feature rollback and EAS rollback drill |

Traces must carry `trace_id`, `request_id`, `tenant_id`, `outlet_id`, safe actor ID, picker device ID, and support case ID where applicable. Support correlation IDs must link app logs, Storefront API events, V2-009 edge evidence, and support bundles without exposing secrets.

## Support, Admin Recovery, And Runbooks

Support/admin operations are production-blocked until case-scoped authorization, masked views, reason codes, escalation owner, two-person/DPO/Finance approval where applicable, immutable audit, safe lookup keys, and runbook-backed SLAs are approved.

Required runbooks and recovery criteria:

| Scenario | Allowed action | Owner/permission | Audit and support visibility | Engineering gate |
|---|---|---|---|---|
| Stuck pairing session | Revoke session; issue new session; preserve denial evidence | Operator or support lead with case | Session state, actor, reason, trace ID | QR revoke/expiry/replay tests pass |
| Lost or revoked device | Revoke `picker_device`; invalidate token `jti`; sync revocation to V2-009 | Store ops supervisor/support lead | Device safe ID, staff ID, reason, revocation lag | Revocation lag dashboard and drill pass |
| Stuck order or offline conflict | Create recovery case; replay allowed operations or reject unsupported operation through canonical owner API | Store ops supervisor with order owner gate | Conflict ID, `idempotency_record_ref_hash`, expected/current version | V2-003 owner-approved recovery action exists |
| Inventory mismatch | Create inventory support case with evidence; no picker/support inventory mutation | Inventory owner/V2-024 gate | Barcode hash, listing version, reason, evidence IDs | V2-024/V2-018 contract accepted |
| Substitution recovery | Re-run or cancel substitution only through V2-059 policy/owner action | Substitution policy owner | Consent state, policy version, candidate IDs | V2-059 production gate accepted |
| Handoff recovery | Expire/reissue challenge or escalate wrong-rider case; no offline confirmation | Rider/Ops owner with case | Challenge ID, rider assignment, reason, actor | V2-015/V2-028 alignment accepted |
| Refund/recovery authority | No refund-triggering action from V2-016 until Finance/Ops owner approves authority | Finance/Ops blocked decision | Case, approvers, order owner result | `BD-SUP-002` closed |
| Break-glass | Fresh step-up, reason code, separate approver when customer-impacting | Support lead plus owner-specific approver | Immutable audit, DPO/Finance where needed | Break-glass test and audit retention pass |

## Testing And Acceptance Criteria

Phase 1 implementation acceptance requires all tests below to exist and pass against contract fakes, local/CI, lab, and staging as applicable:

- Expo route guard tests for unauthenticated, unpaired, revoked-device, wrong-outlet, unsupported-app-version, and unassigned-order denial.
- SecureStore adapter tests prove tokens/metadata are stored only in approved locations and never copied to SQLite/logs/events/support bundles.
- SQLite queue reducer/repository tests prove dependency order, `Idempotency-Key` hash storage by default, the narrow raw-header replay exception and purge path when contract-required, payload hash, expected version, queue age, conflict stop, and non-secret storage.
- Barcode parser fixtures for EAN-13 prefixes 20-29, EAN-8, UPC-A, UPC-E, Code 128, unsupported barcode, malformed payload, stale label, and wrong outlet.
- Camera permission denied and permanently denied flows.
- QR security tests for forged payload, bad canonicalization, issuer mismatch, unknown key, nonce entropy, expired QR, revoked QR, replayed QR, and concurrent one-time claim race where exactly one claim succeeds.
- V2-009 simulator/lab health, scanner, scale, print-if-enabled, wrong gateway, wrong outlet, missing scope, expired token, revoked token, and edge unavailable tests.
- Backend barcode validation fixtures for matched, weigh required, wrong item, wrong outlet, restricted line, stale label, order version conflict, and supervisor-required result.
- Backend weight validation fixtures for accepted, unstable, calibration stale, Legal Metrology MAV rejection, order version conflict, wrong outlet, and stale edge evidence.
- Unavailable/substitution policy fixtures for all server enum reasons, `not_required`, `pending`, `accepted`, `rejected`, `expired`, `operator_override_required`, cold-chain gated classes, and pack/handoff blocking while unresolved.
- Handoff QR/OTP tests for live confirmation required, wrong rider, duplicate same header/request-hash idempotency, duplicate different payload conflict, expired challenge, captured/reused QR, OTP brute force, rate limit, and lockout.
- Offline queue replay tests for accepted replay, partial stop, version conflict, non-queueable operation rejection, app killed/restarted with pending queue, and newer server state preservation.
- Admin/support runbook tests for stuck pairing, lost/revoked device, stuck order, inventory mismatch, substitution recovery, handoff recovery, refund-authority denial, break-glass audit, and redacted support bundle generation.
- Observability tests for every required event schema, dashboard metric, alert threshold, trace correlation, support correlation ID, redaction validation failure, support bundle artifact retention, feature rollback alert, and EAS update rollback alert.
- Exact launch hardware matrix execution for barcode, camera permission, storage behavior, battery/charging behavior, managed-device policy, scanner/scale models, V2-009 sealed lab/real-device evidence, EAS development build, and EAS preview build.

Production enablement acceptance additionally requires every blocked decision below to be resolved, all dependency gates accepted, exact fixtures with expected payloads/status codes committed to the contract suite, all alerts/dashboards live, support staffing approved for store hours, rollout/rollback drills passed, and a go/no-go record signed by Product, Engineering, Security, Privacy, Support, Ops, and Release.

## Rollout, Rollback, Monitoring, And Support Gates

Production rollout is disabled by default. The initial eligible rollout, after all gates pass, is a single supervised pilot tenant/outlet with multi-outlet binding disabled, customer-impacting side effects controlled by owning specs, support staffed during store hours, and rollback owners on call.

Required rollout artifacts:

- Exact Android tablet model(s), OS versions, camera behavior, storage behavior, battery/charging setup, managed-device policy, scanner model(s), scale model(s), optional iOS device list, and V2-009 sealed-lab or real-device evidence.
- EAS project identifiers, bundle/package identifiers, signing credentials owner, profiles, runtimeVersion policy, channels, update group policy, staged rollout plan, rollback plan, release-owner approvals, and release manifest.
- Apple Developer, Google Play, TestFlight/closed/internal track, MDM/internal distribution, and testing-track decisions.
- Pilot tenant/outlet, POS coexistence, COD handling, store-count limit, multi-outlet exclusion, operating hours, support staffing, and escalation paths.
- Pilot smoke, supervised internal store drill, support bundle drill, alert drill, feature-flag rollback, EAS update rollback, and go/no-go record.

Rollback requirements:

- Owner: SRE/release owner with Product/Ops approval for customer-visible rollback.
- Trigger: failed smoke, event schema rejection, redaction leak, auth/device security incident, stuck queue breach, handoff failure spike, support unstaffed period, hardware matrix failure, or production gate regression.
- Command/toggle: disable V2-016 production flags first; rollback EAS update/channel only when client runtime is the cause; revoke edge tokens/devices when security is implicated.
- Validation: assigned orders remain readable through server surfaces; audit/history/read paths remain available; offline queue cannot replay disabled production mutations; support dashboard shows rollback state; `picker_release_rollback_started` event emitted.
- Communication: support/Ops receive case-safe runbook note with affected tenant/outlet, flags, release ID, validation result, and customer-impacting limitations.

## Feature Flags

Register these V2-016 flags in V2-048 before implementation exposure:

- `picker.expo.enabled`
- `picker.device_pairing.enabled`
- `picker.edge_device_token.enabled`
- `picker.native_mtls.required`
- `picker.scan_validation.enabled`
- `picker.weight_capture.enabled`
- `picker.substitution.enabled`
- `picker.offline_queue.enabled`
- `picker.handoff_qr.enabled`
- `picker.handoff_otp_fallback.enabled`

Defaults:

- All user-facing picker entry flags are disabled for production until gates pass.
- `picker.native_mtls.required=false` for Phase 1 unless Security/Product explicitly enables the later mTLS gate.
- Disabling any picker flag must not weaken tenant isolation, auth, audit, idempotency, redaction, support visibility, rollback, or server authority.

## Dependencies And Production Gates

These dependencies are implementation or production gates and must be tracked explicitly:

- V2-009 store-edge simulator/lab/real-device evidence and local endpoint behavior: production gate.
- V2-003 order/fulfillment state contract: production gate.
- V2-024 and V2-018 catalog/barcode/inventory authority: production gate.
- V2-059 substitution and cold-chain policy: production gate.
- V2-026 auth/device posture/capabilities: production gate.
- V2-015 and V2-028 handoff alignment: production gate.
- V2-051 event schema acceptance: production gate.
- V2-052 audit/retention/redaction: production gate.
- V2-048 feature flag registry: implementation dependency.
- V2-001, V2-010, V2-023 release ownership and EAS distribution: production gate.
- OQ-010, OQ-011, OQ-013 app-store/internal track, pilot boundaries, and operations support: production gate.

## BLOCKED DECISION

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| BD-OWN-001 | Product and engineering leadership | Name one directly accountable V2-016 spec/implementation owner and backup. | No production go/no-go or support handoff until owner is recorded in release manifest and dashboards. |
| BD-API-001 | API platform/V2-050 owner | Approve canonical OpenAPI file path, versioning policy, generated TypeScript client source, and contract fixture location for every Storefront API and V2-009 call above. | No implementation beyond fakes/staging until generated clients and fixture tests are wired to the approved source. |
| BD-STATE-001 | V2-003 order lifecycle owner | Approve picker line, pack, replay, conflict, and recovery transitions against the canonical order saga. | No live order mutation or pack finalization until state compatibility tests pass. |
| BD-HW-001 | Mobile platform owner and V2-009 hardware owner | Approve exact Android tablet model/OS, optional iOS scope, scanner/scale models, storage/battery/charging assumptions, camera behavior, and managed-device policy. | No production or pilot device certification until the matrix passes sealed lab or real-device tests. |
| BD-SEC-001 | Security/V2-026 owner | Approve production credential policy: edge token only, native mTLS required, or staged mTLS later; approve QR signing/MAC algorithm, key rotation, issuer registry, and revocation handling. | No production pairing/token issue until QR/token security tests and revocation drills pass. |
| BD-SEC-003 | Security/Ops owner | Approve exact OTP attempt, rate-limit, and lockout thresholds for handoff. | No production OTP fallback until brute-force and lockout tests use the approved thresholds. |
| BD-SUB-001 | V2-059 owner with Product/Legal/Ops | Approve substitution policy versions, cold-chain classes, customer consent outcomes, operator override rules, and production side-effect boundaries. | No live substitution/customer notification/refund effect until V2-059 fixtures pass. |
| BD-HANDOFF-001 | V2-015/V2-028 logistics owners | Approve rider-side QR compatibility, assignment proof, challenge payload, duplicate semantics, and handoff recovery flow. | No production handoff confirmation until cross-app compatibility smoke passes. |
| BD-DATA-001 | V2-051/V2-052 data, privacy, and analytics owners | Register every event schema, metric, dashboard, retention class, PII classification, support bundle redaction profile, and raw barcode retention rule. | No production telemetry or support bundle until schema/retention/redaction tests pass. |
| BD-REL-001 | Release owner/V2-001/V2-010/V2-023 | Approve EAS identifiers, signing credentials, profiles, runtimeVersion policy, channels, staged rollout, rollback commands, app-store/internal track, and release manifest attachments. | No pilot or broad distribution until release smoke and rollback drill pass. |
| BD-PILOT-001 | Launch/Ops owner | Approve pilot tenant/outlet, POS coexistence, COD handling, store-count limit, multi-outlet exclusion, operating hours, and support staffing. | No supervised pilot until support, alert, bundle, and go/no-go drills pass. |
| BD-SUP-002 | Support/Ops/Finance owner | Approve store-hours support staffing, refund/recovery authority, break-glass approval matrix, SLAs, escalation paths, and recovery runbooks. | No production support/admin recovery until runbook tests and audit retention tests pass. |

## Minimum Ready Version

The minimum production-ready version must close every blocked decision, pass all production gates, use approved generated API clients and event schemas, prove QR/token/OTP security, prove role-scoped support recovery, prove retention/redaction, certify exact hardware/distribution matrix, and pass rollout/rollback/monitoring/support drills. Until then V2-016 remains Phase 1 local/CI/lab/staging implementation-ready only with production flags disabled.
