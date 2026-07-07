spec_id: V2-009
title: Store-edge service / in-store hardware gateway
canonical_source: specs/V2-009-store-edge-service-in-store-hardware-gateway.md
contract_status: blocked_for_engineering_start
implementation_scaffold_status: repaired_contract_for_review
production_enablement_status: gated_pending_hardware_operations_security_event_retention_rollout_and_pilot_evidence
generated_at: 2026-06-15

# V2-009 Store-edge Service / In-store Hardware Gateway

## Readiness Verdict

This file is the canonical V2-009 specification. It is no longer an overlay for another source file.

V2-009 is not production-ready and must not be treated as approved for engineering start while shared foundation go/no-go remains `no_go` and the blocked decisions at the end of this spec remain open. This repaired version defines the target contracts required for later local, CI, lab, staging, pilot, and production work; it does not authorize production outlet enablement.

Production remains disabled until all production gates in this spec have owner-approved evidence. No production flag, real-device install, cloud event authority, support-bundle access, Picker local mutation, managed update, or pilot outlet activation may bypass those gates.

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-009 remains active for in-store hardware gateway contracts, but POSNext-specific consumer requirements are future-only and must not block the current BYO ERP pilot path.

## Purpose

V2-009 defines the store-edge gateway that mediates all direct in-store hardware access for one tenant and one outlet. It gives POS, Picker, provisioning, support, update, and Storefront ingest consumers a deterministic local API and evidence trail without making the gateway the business source of truth.

The gateway exists to:

- expose a versioned local `/edge/v1` API for hardware evidence and commands
- isolate device-specific scanner, scale, printer, drawer, display, and label-printer drivers behind adapters
- run deterministic simulator, lab fixture, and real-device preflight checks through the same contract
- persist command, event, idempotency, audit, support, and update state in SQLite WAL with crash recovery
- produce privacy-scoped evidence and events for Storefront edge ingest or fake/staging ingest
- support incident triage, support-bundle generation, observability, and rollback without weakening tenant isolation

## Non-goals and Boundaries

V2-009 must not own or calculate:

- SKU truth, catalog listing authority, stock authority, inventory reservation, substitution policy, or physical reconciliation authority
- price, promotion, tax, invoice number, refund, payment, settlement, or order lifecycle state
- customer preference, preferred-store, QR campaign, merchant acquisition, AI, RAG, or LLM behavior
- public ERP, BYO-ERP, future native Frappe/Tally connector, payment-provider, bank-device, or direct external accounting integration

The only allowed cloud destination for V2-009 events is Storefront edge ingest or a fake/staging equivalent. Any direct public ERP, BYO-ERP, future native Frappe/Tally connector, payment-provider, or bank-device connection must be blocked, audited, and covered by egress tests.

## Personas and Owners

| Persona / owner role | Responsibility | Production gate impact |
|---|---|---|
| Edge gateway implementer | Implements `/edge/v1`, adapters, SQLite persistence, events, and tests. | Cannot start engineering until shared foundation go/no-go permits V2-009 work. |
| Store operations installer | Provides outlet hardware manifest, install evidence, queue forecast, and device validation. | Blocks real-device production enablement until approved evidence exists. |
| Future POSNext consumer | Calls V2-009 APIs and never talks directly to hardware drivers if POSNext scope is reopened. | Future-only; does not block current BYO ERP pilot. |
| Picker consumer | Reads scanner/scale evidence through V2-009. | Production local mutation blocked until V2-016 mTLS evidence or approved V2-016 revision exists. |
| Provisioning / Act 0 consumer | Verifies sealed preflight evidence, nonce replay denial, and tenant/outlet match. | Blocks outlet activation if evidence is missing, stale, or mismatched. |
| Support engineer | Requests redacted support bundles and follows escalation workflow. | Production access blocked until retention/redaction and staffing decisions are approved. |
| Store supervisor | May authorize explicit drawer commands where policy allows. | Drawer commands require reason, audit, and no automatic retry. |
| Update service owner | Stages signed updates, runs update preflight, and executes rollback. | Managed updates blocked until update/rollback evidence passes. |
| SRE / on-call owner | Owns dashboards, alerts, incident runbooks, and support escalation. | Pilot blocked until named owner and coverage are approved. |
| Security / privacy owner | Owns auth strategies, egress, retention, redaction, audit, and tenant isolation review. | Production blocked until approval evidence exists. |

## Source of Truth

| Domain | Source of truth | V2-009 local role | Reconciliation / immutability |
|---|---|---|---|
| Gateway identity and tenant/outlet binding | Provisioning-signed gateway identity plus Storefront activation record for production | Stores the signed identity document locally and rejects mismatched tenant/outlet/gateway claims | Identity rows are append-only; revoked or superseded identity creates a new record and blocks commands until preflight reruns. |
| Hardware manifest | Approved hardware profile manifest for simulator/lab; production approval matrix for real devices | Stores manifest hash, device kind, model, firmware, transport, driver profile, required flag, and queue sizing | Manifest hash is part of preflight evidence. A changed manifest invalidates unsealed runs and requires new preflight. |
| Driver behavior | V2-009 adapter contract and driver profile version | Executes device-specific behavior only through adapters | Adapter result hashes and profile versions are stored with every evidence record. |
| Hardware evidence | Local SQLite WAL event log until acknowledged by ingest | Persists scan, scale, print, drawer, display, health, support, update, and preflight evidence | Evidence is append-only; corrections produce a new event referencing the prior event. |
| Commands | Local SQLite WAL command log | Persists every state-changing local command before execution | Commands are ordered by `(gateway_id, command_sequence)` and replay-safe through edge-local replay key hashes. |
| Preflight run | Local SQLite until sealed; sealed envelope consumed by provisioning/launch | Owns run lifecycle, check results, evidence hashes, and signature | Sealed runs are immutable. Revocation or rejection is recorded as a new status event. |
| Outbox delivery | Local SQLite outbox until Storefront or fake ingest acknowledges | Owns ordering, retry, DLQ, and replay records | Storefront ingest becomes authoritative only after ack. Failed events remain local with DLQ reason. |
| Business facts | Storefront/domain services and their owning specs | Produces evidence only | V2-009 must never overwrite or derive canonical business state. |
| Support bundle | Local support-bundle table and signed manifest until retention policy applies | Generates redacted artifacts and access audit | Production access blocked until V2-052 retention/redaction classes are accepted. |
| Update state | Local update attempt table plus signed update artifact manifest | Owns local staging, preflight, apply, verify, rollback, and support lock | Every transition is audited; failed rollback blocks further updates until support release. |

## Platform and Deployment Constraints

The implementation must declare these values in the hardware manifest or deployment manifest before any lab or production run:

- operating system family and version
- runtime version
- filesystem path for SQLite, support bundles, update artifacts, and rollback bundles
- required filesystem permissions and service account privileges
- allowed bind address and port
- allowed device transports, including USB HID, serial, network printer, or simulated transport
- local TLS certificate source and rotation behavior
- disk capacity available for `required_capacity_events`, support bundles, update bundles, and rollback bundles
- network egress allow-list proving only Storefront edge ingest or fake/staging ingest is reachable

Production must remain gated until the first-outlet production values are approved in the blocked decisions section.

## Hardware Abstraction Contract

All simulator, lab fixture, and real-device implementations must implement the same adapter boundary. Endpoint handlers must depend on these adapters, not on device-specific code.

```ts
type EdgeDriverMode = "simulator" | "lab_fixture" | "real_device";
type EdgeDeviceKind =
  | "scanner"
  | "scale"
  | "receipt_printer"
  | "label_printer"
  | "cash_drawer"
  | "customer_display";

type EdgeDriverResult =
  | "success"
  | "retryable_failure"
  | "terminal_failure"
  | "unknown_result";

interface EdgeHardwareAdapter {
  readonly kind: EdgeDeviceKind;
  readonly mode: EdgeDriverMode;
  readonly driver_profile_id: string;
  readonly driver_profile_version: string;

  discover(): Promise<DiscoveredEdgeDevice[]>;
  health(device_id: string): Promise<EdgeDeviceHealth>;
  runPreflight(input: EdgePreflightCheckInput): Promise<EdgePreflightCheckResult>;
  redactIdentity(input: DeviceIdentity): RedactedDeviceIdentity;
}
```

Device-specific adapters extend this boundary:

- `ScannerAdapter`: emits `scan_observed` evidence with debounce metadata and raw value hash.
- `ScaleAdapter`: emits stable or unstable gram readings, tare command result, calibration status, and sequence.
- `PrinterAdapter`: accepts structured print jobs, returns spool and print status, and guarantees duplicate-safe replay.
- `CashDrawerAdapter`: executes explicit drawer commands only through authorized print or supervisor policy.
- `CustomerDisplayAdapter`: publishes latest display state only and never stores historical bill streams.
- `LabelPrinterAdapter`: accepts structured label jobs and rejects raw device-language payloads unless the driver profile explicitly owns translation.

No adapter may calculate SKU truth, stock authority, price, tax, invoice number, refund, payment, or order state.

## Driver Modes

| Mode | Allowed environments | Purpose | Production use |
|---|---|---|---|
| `simulator` | local, CI, staging | Deterministic contract tests without physical hardware. | Forbidden for production outlet enablement. |
| `lab_fixture` | lab, staging | Same adapter contract against real bench devices and captured fixtures. | Evidence source only; cannot by itself enable an outlet. |
| `real_device` | pilot/production install candidate | Actual outlet hardware profile. | Disabled until all production gates pass. |

Simulator mode must support controlled success, retryable failure, terminal failure, unknown result, latency, disconnect, duplicate scan, unstable scale, printer timeout after spool, disk pressure, cloud outage, auth denial, egress denial, and power-loss recovery scenarios.

Lab fixture mode must record model, firmware, transport, driver profile, adapter version, fixture manifest hash, observed result hash, and redacted serial/hash evidence.

## Deterministic Device Behavior

| Device kind | Required units / payload | Timing and replay rules | Failure classification |
|---|---|---|---|
| Scanner | `value_type`, normalized `value`, `raw_value_hash`, `device_sequence`, `observed_at` | Duplicate evidence uses key `(edge_gateway_id, edge_device_id, raw_value_hash, device_sequence)`. Simulator duplicate debounce window is 300 ms. Driver profiles may narrow the window but may not exceed 1000 ms without a profile-specific test. | Disconnect or transport timeout is `retryable_failure`; unsupported symbology is `terminal_failure`; duplicate within debounce returns prior evidence id. |
| Scale | Integer `grams`, `stable`, `tare_id`, `calibration_status`, `device_sequence` | Stable reading requires either simulator fixture declaration or three consecutive readings within 2 grams over 500 ms. Unstable timeout fixture is 3000 ms. | Unstable timeout is `retryable_failure`; calibration expired is `terminal_failure`; transport ambiguity is `unknown_result`. |
| Receipt printer | Structured `print_job_id`, `template_type`, `payload_hash`, `copy_policy`, no raw ESC/POS from clients | Idempotency key is `(edge_gateway_id, print_job_id)`. Timeout after spool returns `unknown_result` and must not auto-reprint. | Paper-out before spool is `retryable_failure`; invalid template is `terminal_failure`; timeout after spool is `unknown_result`. |
| Label printer | Structured `label_job_id`, `label_profile_id`, `payload_hash` | Idempotency key is `(edge_gateway_id, label_job_id)`. Duplicate replay returns prior status. | Unsupported label profile is `terminal_failure`; printer unavailable is `retryable_failure`. |
| Cash drawer | `drawer_command_id`, `reason_code`, optional `linked_print_job_id`, actor id | No automatic retry. A duplicate command id returns the original result and never kicks the drawer twice. | Policy denial is `terminal_failure`; transport timeout is `unknown_result`; disconnected drawer is `retryable_failure`. |
| Customer display | `display_state_id`, `payload_hash`, `ttl_seconds`, latest state only | Last-write-wins by monotonic `display_sequence`. TTL expiry clears the display state without preserving bill history. | Unsupported payload is `terminal_failure`; disconnected display is `retryable_failure`. |

All device evidence must include `tenant_id`, `outlet_id`, `edge_gateway_id`, `edge_device_id`, `device_kind`, `driver_profile_id`, `driver_profile_version`, `mode`, `result`, `evidence_hash`, `privacy_class`, and `recorded_at`.

## Hardware Profile Manifest

Every simulator, lab fixture, and production install candidate must be described by a manifest checked into test evidence or uploaded as sealed launch evidence.

```json
{
  "manifest_version": 1,
  "edge_gateway_id": "edge_gw_fixture_001",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "mode": "simulator",
  "driver_bundle_version": "0.1.0",
  "platform": {
    "os": "fixture-os",
    "runtime": "fixture-runtime",
    "bind_address": "127.0.0.1",
    "port": 18443,
    "sqlite_path": "/var/lib/zapna-edge/edge.db",
    "allowed_egress": ["fake-storefront-edge-ingest"]
  },
  "devices": [
    {
      "edge_device_id": "scanner_fixture_001",
      "kind": "scanner",
      "driver_profile_id": "hid.keyboard.scanner.v1",
      "driver_profile_version": "0.1.0",
      "model": "simulated-usb-hid",
      "firmware": "fixture",
      "transport": "simulated_hid",
      "serial_hash": "sha256:redacted",
      "required_for_preflight": true
    }
  ],
  "queue_sizing": {
    "forecast_events_per_hour": 0,
    "required_capacity_events": 100000,
    "required_offline_hours": 72
  }
}
```

Production manifests must replace simulated values with exact approved model, firmware, transport, driver profile, OS/runtime, filesystem, privilege, egress, disk, and fixture evidence. Production manifests must be signed by the hardware approval owner and referenced by the launch go/no-go record.

## Queue Sizing Rule

The required capacity rule is:

```text
required_capacity_events = max(100000, ceil(72 * forecast_events_per_hour))
```

If `forecast_events_per_hour` is unknown, lab and staging must use `100000` events as the minimum capacity and mark production enablement as gated. Production requires a forecast owner, forecast value, disk-capacity proof, and a drain/retention test result for the actual outlet.

## SQLite Data Model

All local persistence must use SQLite in WAL mode. The gateway must fsync committed state before acknowledging any state-changing API call. Schema migrations must be forward-only for production and reversible for simulator/lab fixtures.

| Table | Key | Required fields | Mutability and retention |
|---|---|---|---|
| `edge_gateway_identity` | `identity_id` | `tenant_id`, `outlet_id`, `edge_gateway_id`, `identity_doc_hash`, `signed_by`, `valid_from`, `valid_until`, `revoked_at` | Append-only. Current identity selected by validity and no revocation. |
| `edge_hardware_manifest` | `manifest_hash` | platform, devices, queue sizing, driver bundle, signature, approval status | Immutable by hash. New manifest invalidates unsealed preflight runs. |
| `edge_device` | `edge_device_id` | `kind`, `driver_profile_id`, `driver_profile_version`, `mode`, `manifest_hash`, `last_health_status` | Upsert only from discovery or manifest application. |
| `edge_preflight_run` | `preflight_run_id` | mode, state, tenant/outlet/gateway, manifest hash, required checks, nonce, result, sealed hash, signature | Mutable until sealed. Sealed rows immutable except external rejection/revocation status event. |
| `edge_preflight_check_result` | `(preflight_run_id, check_id, attempt)` | device kind, driver profile, result, evidence hash, remediation code, started/finished timestamps | Append-only per attempt. Current result is latest non-superseded attempt. |
| `edge_command_log` | `command_sequence` | command type, actor, capability, edge-local replay key hash, request hash, result, reason, linked device/job | Append-only. Required before command execution. |
| `edge_event_log` | `event_sequence` | event type, aggregate id, schema version, payload hash, privacy class, produced at | Append-only. Source for outbox production. |
| `edge_outbox` | `event_id` | event type, aggregate id, sequence, delivery state, attempt count, next retry, last error, dlq reason, ack id | Mutable delivery state only. Payload hash immutable. |
| `edge_replay_cache` | `(tenant_id, edge_gateway_id, scope, idempotency_key_hash)` | request hash, response hash, status code, actor, expires at, optional `idempotency_record_ref_hash` | Edge-local replay cache for LAN/offline commands only. Returns original response on local replay with same hash; rejects hash mismatch; does not own platform HTTP replay authority. |
| `edge_support_bundle` | `bundle_id` | request actor, reason, approval, manifest hash, redaction result, generated path, retention deadline, access count | Production rows blocked until V2-052. Access is audited. |
| `edge_update_attempt` | `update_attempt_id` | artifact hash, prior version, target version, rollback bundle hash, state, failure reason | Mutable only by state machine. Terminal failure requires support action. |
| `edge_audit_log` | `audit_id` | actor, capability, route, subject, decision, reason, request id, idempotency_key_hash or idempotency_record_ref_hash, denial code, timestamp | Append-only. Must be queryable by support/admin tooling. |

Crash recovery requirements:

- On startup, replay committed `edge_command_log` rows without a terminal result and complete them according to idempotency rules.
- Rebuild outbox delivery state from `edge_event_log` and `edge_outbox` without losing order.
- Preserve per-aggregate ordering by `(aggregate_id, event_sequence)` while allowing parallel delivery across aggregates.
- Route events to DLQ after the configured retry budget is exhausted, tenant/outlet mismatch is detected, schema validation fails, or Storefront/fake ingest rejects the event as non-retryable.
- Never delete audit, command, preflight, support, or event rows before the accepted retention class permits deletion.

## Authentication and Authorization

V2-009 must implement local auth as a strategy interface so tests and production lanes can use different credential proofs without changing endpoint semantics.

| Strategy | Allowed use | Notes |
|---|---|---|
| `edge-pos-token` | POS local API in lab/staging/production after POS gates pass | Audience `edge-pos`, gateway/tenant/outlet/session scoped, offline verification allowed within configured grace rules. |
| `edge-picker-token-fixture` | local, CI, lab, staging only | Device-bound bearer-token fixture for simulator and lab tests. Must be rejected when production environment is enabled. |
| `edge-picker-mtls` | production Picker lane when V2-016 evidence passes | Client certificate validation, revocation, tenant/outlet/device match, and native key evidence remain V2-016 production gates. |
| `edge-provisioning-token` | provisioning/Act 0 and launch gate consumers | May create/read/seal preflight only for matching tenant/outlet/gateway. |
| `edge-support-token` | support bundle generation and read access | Requires reason, ticket, approval, retention class, and redaction pass. |
| `edge-supervisor-token` | explicit cash drawer command only | Requires `drawer_command:execute`, reason, and outlet match. |
| `edge-update-token` | signed update preflight/apply/rollback | Requires signed artifact manifest and update capability. |

The gateway must reject Picker production mutations when neither `edge-picker-mtls` nor an explicit security-approved V2-016 revision is active.

## Role, Capability, Permission, and Audit Matrix

Every state-changing operation must authenticate the actor, verify tenant/outlet/gateway match, verify capability, persist an audit decision, and enforce idempotency where required.

| Operation | Allowed actor / strategy | Capability | Reason required | Idempotency | Audit fields | Denial behavior |
|---|---|---|---|---|---|---|
| Create preflight run | Provisioning, support, update, simulator harness | `preflight:create` | Yes outside CI | Required | actor, strategy, tenant/outlet/gateway, mode, manifest hash, reason, request id | 401 unauthenticated, 403 capability or tenant mismatch, 422 invalid manifest |
| Run preflight check | Provisioning, support, update, simulator harness | `preflight:run_check` | Yes outside CI | Required | check id, attempt, device/profile, result, remediation code | 409 sealed/expired/wrong state, 503 device unavailable |
| Seal preflight evidence | Provisioning or launch gate | `preflight:seal` | Yes | Required | run id, result, payload hash, signature, nonce | 409 incomplete/already sealed, 412 failed required checks |
| Read preflight evidence | Provisioning, launch gate, support | `preflight:read_evidence` | Support only | Not required | manifest hash, privacy class, redaction status | 403 tenant mismatch, 404 unknown, 409 not sealed |
| Submit scanner evidence | POS, Picker fixture, Picker mTLS | `scanner:evidence:create` | No | Required | device id, profile, result, evidence hash | 403 Picker fixture in production, 503 disconnected |
| Submit/read scale evidence | POS, Picker fixture, Picker mTLS | `scale:evidence:create` | No | Required | grams hash, stable flag, profile, result | 403 Picker fixture in production, 409 unstable timeout |
| Create print job | POS | `printer:job:create` | No | Required | job id, payload hash, result, unknown-status flag | 409 idempotency conflict, 503 printer unavailable |
| Execute drawer command | POS-linked print policy or supervisor | `drawer_command:execute` | Yes | Required | drawer command id, linked print job, reason, result | 403 policy denial, 409 duplicate returns original |
| Update customer display | POS | `display_state:update` | No | Required | display state id, ttl, payload hash | 403 Picker/support denied, 422 invalid payload |
| Create support bundle | Support | `support_bundle:create` | Yes | Required | ticket, approval, retention class, redaction result | 403 no approval, 412 retention class missing, 409 production gated |
| Access support bundle | Support | `support_bundle:read` | Yes | Not required | bundle id, access count, purpose, redaction manifest | 403 no approval, 410 expired |
| Stage/apply update | Update service | `update:apply` | Yes | Required | artifact hash, target version, preflight result | 412 preflight failed, 409 update locked |
| Trigger rollback | Update service or support escalation | `update:rollback` | Yes | Required | attempt id, rollback bundle hash, state transition | 409 no rollback bundle, 423 support locked |
| Outbox delivery attempt | Gateway runtime | `outbox:deliver` | System reason | System idempotent by event id | event id, attempt, result, ack or DLQ reason | DLQ non-retryable errors, retry retryable errors |

Offline verification is allowed only for locally scoped tokens whose public verification material is already provisioned on the gateway. Offline verification must fail closed after configured key expiry, revoked identity, tenant/outlet mismatch, missing audit sink, or clock uncertainty beyond the accepted skew.

## `/edge/v1` API Contract

The local API must be exposed as HTTPS on an approved local bind address. Production must not bind to a public interface. Clients must send:

- `Authorization`
- `X-Edge-Api-Version: 2026-06-15`
- `X-Edge-Request-Id`
- `Idempotency-Key` for every state-changing request

Responses must use:

```json
{
  "request_id": "req_fixture_001",
  "edge_gateway_id": "edge_gw_fixture_001",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "result": "success",
  "data": {},
  "error": null
}
```

Errors must use:

```json
{
  "request_id": "req_fixture_001",
  "edge_gateway_id": "edge_gw_fixture_001",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "result": "error",
  "data": null,
  "error": {
    "code": "EDGE_VALIDATION_FAILED",
    "message": "Validation failed.",
    "retryable": false,
    "field_errors": [
      {"field": "manifest_hash", "reason": "required"}
    ],
    "remediation_code": "provide_manifest_hash"
  }
}
```

Required common status and error behavior:

| HTTP status | Error code | Meaning |
|---:|---|---|
| 400 | `EDGE_BAD_REQUEST` | Malformed JSON, missing headers, or invalid content type. |
| 401 | `EDGE_AUTH_REQUIRED` | Missing or invalid authentication. |
| 403 | `EDGE_FORBIDDEN` | Capability denial, tenant/outlet mismatch, production fixture-token denial, egress denial, or blocked mode. |
| 404 | `EDGE_NOT_FOUND` | Unknown route, run, device, bundle, job, or update attempt. |
| 409 | `EDGE_STATE_CONFLICT` | Sealed, expired, duplicate command, idempotency conflict, unsupported state transition, or update lock. |
| 412 | `EDGE_PRECONDITION_FAILED` | Required preflight, manifest, retention class, rollback bundle, or queue proof missing. |
| 422 | `EDGE_VALIDATION_FAILED` | Schema-valid request with invalid domain value. |
| 423 | `EDGE_SUPPORT_LOCKED` | Update or device path requires support release after failure. |
| 426 | `EDGE_UNSUPPORTED_VERSION` | Unsupported `X-Edge-Api-Version`. |
| 429 | `EDGE_RATE_LIMITED` | Local rate limit exceeded. |
| 503 | `EDGE_DEVICE_UNAVAILABLE` | Device, disk, ingest, or dependency unavailable. |

Idempotency behavior:

- Same `Idempotency-Key`, same actor scope, and same request hash must return the original status and response body.
- Same key with a different request hash must return 409 `EDGE_IDEMPOTENCY_CONFLICT`.
- Edge replay-cache rows must retain at least as long as the matching command/event retention class.
- The edge cache is compatible with, but subordinate to, V2-004: every outbound Storefront/Bridge mutation or event ingest uses the `Idempotency-Key` header and the shared central `idempotency_record (tenant_id, scope, key)` with server `request_hash`. Local edge cache rows store hashes/references only and are not a separate platform HTTP idempotency authority.
- A command persisted but not fully executed before crash must resume or return `unknown_result` according to the device behavior table.

Versioning behavior:

- `2026-06-15` is the required version for this repaired contract.
- Additive response fields are allowed.
- Removing fields, changing enum meaning, changing idempotency behavior, or changing auth requirements requires a new API version and generated-client update.

## Required Endpoints

| Method | Path | Purpose | Auth / capability | Success | Error notes |
|---|---|---|---|---|---|
| `GET` | `/edge/v1/health` | Gateway health, platform, disk, WAL, outbox, mode, and update lock state. | Any authenticated local client with tenant/outlet match | 200 `EdgeHealthResponse` | 503 if database unavailable or identity invalid. |
| `GET` | `/edge/v1/devices` | List discovered and manifest devices. | POS, Picker, provisioning, support | 200 `EdgeDeviceListResponse` | 403 tenant/outlet mismatch. |
| `GET` | `/edge/v1/devices/{edge_device_id}/health` | Read one device health. | POS, Picker, provisioning, support | 200 `EdgeDeviceHealthResponse` | 404 unknown, 503 disconnected. |
| `POST` | `/edge/v1/scanner/evidence` | Persist scanner evidence from adapter. | POS, Picker fixture in non-prod, Picker mTLS in prod | 201 `ScannerEvidenceResponse` | 403 fixture token in prod, 409 duplicate replay returns original. |
| `POST` | `/edge/v1/scale/readings` | Persist scale reading evidence. | POS, Picker fixture in non-prod, Picker mTLS in prod | 201 `ScaleEvidenceResponse` | 409 unstable timeout, 503 device unavailable. |
| `POST` | `/edge/v1/print/jobs` | Submit structured receipt or label print job. | POS | 202 `PrintJobResponse` | 422 raw ESC/POS from client, 503 printer unavailable. |
| `GET` | `/edge/v1/print/jobs/{print_job_id}` | Read print job status. | POS, support | 200 `PrintJobResponse` | 404 unknown. |
| `POST` | `/edge/v1/cash-drawer/commands` | Execute explicit drawer command. | POS-linked policy or supervisor | 202 `DrawerCommandResponse` | 403 policy denial, 409 duplicate returns original. |
| `PUT` | `/edge/v1/customer-display/state` | Set latest customer display state. | POS | 200 `DisplayStateResponse` | 403 Picker/support denied, 422 invalid payload. |
| `POST` | `/edge/v1/preflight/runs` | Create preflight run. | Provisioning, support, update, simulator harness | 201 `PreflightRunResponse` | 422 invalid manifest, 403 blocked mode. |
| `GET` | `/edge/v1/preflight/runs/{preflight_run_id}` | Read run state and failures. | Provisioning, support, update, simulator harness | 200 `PreflightRunResponse` | 404 unknown. |
| `POST` | `/edge/v1/preflight/runs/{preflight_run_id}/checks/{check_id}/run` | Execute one check idempotently. | Provisioning, support, update, simulator harness | 200 `PreflightCheckResponse` | 409 sealed/expired/wrong state. |
| `POST` | `/edge/v1/preflight/runs/{preflight_run_id}/seal` | Seal evidence and compute result hashes. | Provisioning or launch gate | 200 `SealedPreflightResult` | 412 incomplete or failed required checks, 409 already sealed. |
| `GET` | `/edge/v1/preflight/runs/{preflight_run_id}/evidence` | Return redacted sealed evidence manifest. | Provisioning, launch gate, support | 200 `SealedPreflightResult` | 409 not sealed, 403 support lacks reason. |
| `POST` | `/edge/v1/support/bundles` | Generate redacted support bundle. | Support | 202 `SupportBundleResponse` | 409 production gated, 412 retention class missing. |
| `GET` | `/edge/v1/support/bundles/{bundle_id}` | Read bundle manifest and retrieval state. | Support | 200 `SupportBundleResponse` | 410 expired, 403 approval missing. |
| `POST` | `/edge/v1/updates/attempts` | Stage signed update and run update preflight. | Update service | 202 `UpdateAttemptResponse` | 412 missing rollback bundle or failed preflight. |
| `GET` | `/edge/v1/updates/attempts/{update_attempt_id}` | Read update state. | Update service, support | 200 `UpdateAttemptResponse` | 404 unknown. |
| `POST` | `/edge/v1/updates/attempts/{update_attempt_id}/rollback` | Trigger rollback. | Update service or support escalation | 202 `UpdateAttemptResponse` | 409 invalid state, 423 support locked. |

## Core Schemas

### `PreflightRunRequest`

```json
{
  "mode": "simulator",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "edge_gateway_id": "edge_gw_fixture_001",
  "manifest_hash": "sha256:fixture-manifest",
  "required_device_kinds": ["scanner", "scale", "receipt_printer"],
  "nonce": "nonce_fixture_001",
  "reason": "staging-contract-test"
}
```

### `SealedPreflightResult`

```json
{
  "preflight_run_id": "pf_01J00000000000000000000000",
  "edge_gateway_id": "edge_gw_fixture_001",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "mode": "lab_fixture",
  "state": "sealed_passed",
  "result": "passed",
  "production_enablement_status": "gated_pending_hardware_operations_security_event_retention_rollout_and_pilot_evidence",
  "checks": [
    {
      "check_id": "scanner_decode",
      "device_kind": "scanner",
      "driver_profile_id": "hid.keyboard.scanner.v1",
      "driver_profile_version": "0.1.0",
      "result": "passed",
      "evidence_hash": "sha256:redacted",
      "remediation_code": null
    }
  ],
  "queue_sizing": {
    "forecast_events_per_hour": 0,
    "required_capacity_events": 100000,
    "observed_capacity_events": 100000,
    "oldest_unsynced_age_seconds_tested": 259200,
    "passed": true
  },
  "sealed_at": "2026-06-15T00:00:00Z",
  "payload_hash": "sha256:redacted",
  "signature": "ed25519:redacted"
}
```

### `DeviceEvidence`

```json
{
  "event_id": "evt_fixture_001",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "edge_gateway_id": "edge_gw_fixture_001",
  "edge_device_id": "scanner_fixture_001",
  "device_kind": "scanner",
  "driver_profile_id": "hid.keyboard.scanner.v1",
  "driver_profile_version": "0.1.0",
  "mode": "simulator",
  "result": "success",
  "evidence_hash": "sha256:redacted",
  "privacy_class": "edge_device_evidence_redacted",
  "recorded_at": "2026-06-15T00:00:00Z"
}
```

### `OutboxEventEnvelope`

```json
{
  "event_id": "evt_fixture_001",
  "event_type": "edge.preflight.run_created",
  "schema_version": "2026-06-15",
  "producer": "V2-009-store-edge-gateway",
  "consumer": "Storefront edge ingest or fake/staging ingest",
  "tenant_id": "tenant_fixture",
  "outlet_id": "outlet_fixture",
  "edge_gateway_id": "edge_gw_fixture_001",
  "aggregate_id": "pf_01J00000000000000000000000",
  "aggregate_sequence": 1,
  "idempotency_key_hash": "sha256:redacted",
  "payload_hash": "sha256:redacted",
  "privacy_class": "edge_operational_metadata",
  "produced_at": "2026-06-15T00:00:00Z",
  "payload": {}
}
```

## Preflight State Machine

| State | Allowed transitions | Trigger | Required checks / side effects |
|---|---|---|---|
| `created` | `running`, `expired`, `aborted` | Create run | Persist run, nonce, manifest hash, required checks, and audit record. |
| `running` | `blocked_remediation`, `checks_complete`, `failed`, `expired`, `aborted` | Run checks | Persist each check attempt and emit lifecycle event. |
| `blocked_remediation` | `running`, `failed`, `expired`, `aborted` | Retry after safe remediation | Store remediation code; no hidden operator action. |
| `checks_complete` | `sealed_passed`, `sealed_failed`, `expired`, `aborted` | Seal request | Verify required checks, queue proof, redaction, and manifest hash. |
| `failed` | `sealed_failed`, `aborted` | Required check terminal failure | Sealable only as failed evidence. |
| `sealed_passed` | external rejection/revocation event only | Seal success | Immutable payload hash and signature. |
| `sealed_failed` | external rejection/revocation event only | Seal failed run | Immutable payload hash and signature. |
| `expired` | none | TTL exceeded before seal | Commands rejected; new run required. |
| `aborted` | none | Authorized abort | Audit reason required; new run required. |

Required preflight checks:

| Check | Simulator | Lab fixture | Production install candidate |
|---|---:|---:|---:|
| Gateway identity bound to tenant/outlet | Required | Required | Required |
| LAN bind and public/WAN denial fixture | Required | Required | Required |
| Storefront outbound reachability or fake ingest | Required | Required | Required |
| Durable SQLite WAL command/event persistence | Required | Required | Required |
| Crash recovery and outbox replay ordering | Required | Required | Required |
| Offline queue capacity rule | Required with default | Required with manifest | Required with outlet forecast |
| Scanner decode and duplicate debounce | Required if scanner needed | Required on exact lab device | Required on outlet device |
| Stable scale read and unstable timeout | Required if scale needed | Required on exact lab device/profile | Required if scale is enabled |
| Receipt printer structured print job | Required if printer needed | Required on exact lab device | Required on outlet printer |
| Printer timeout/unknown-status behavior | Required | Required | Required |
| Cash drawer no-auto-retry policy | Required if drawer enabled | Required if drawer enabled | Required if drawer enabled |
| Customer display latest-state replay | Required if display enabled | Required if display enabled | Required if display enabled |
| Label printer profile | Optional | Required only if enabled | Required only if enabled |
| Support bundle redaction | Required | Required | Required before support access |
| Signed update preflight and rollback | Required | Required | Required before managed updates |
| Egress deny-list and allow-list enforcement | Required | Required | Required |
| Metrics/logs/traces/dashboard/alert fixtures | Required | Required | Required before pilot |

## Update and Rollback State Machine

Managed updates are disabled in production until signed update artifacts, rollback bundles, support escalation, monitoring, and pilot evidence are approved.

| State | Allowed transitions | Trigger | Required operator / system behavior |
|---|---|---|---|
| `idle` | `update_preflight_requested` | Authorized update attempt | Persist artifact hash, target version, prior version, rollback bundle hash, actor, reason. |
| `update_preflight_requested` | `update_preflight_passed`, `update_preflight_failed` | Run update preflight | Validate disk, manifest compatibility, identity, support lock, rollback bundle, and no pending DLQ above threshold. |
| `update_preflight_failed` | `idle`, `support_locked` | Failure classification | Emit alert and require support reason before retry when failure is terminal. |
| `update_preflight_passed` | `update_staged` | Stage artifact | Verify signature and write artifact to durable path. |
| `update_staged` | `applying`, `rollback_required` | Apply start or staging failure | Record power-loss recovery marker before apply. |
| `applying` | `verifying`, `rollback_required`, `support_locked` | Apply completes, fails, or power-loss recovery fails | Do not accept new device commands except health/read-only while applying. |
| `verifying` | `active`, `rollback_required` | Post-update health, preflight subset, and version check | Emit `edge.update.verify_passed` or failure event. |
| `active` | `idle` | Attempt complete | Clear update lock and emit success metrics. |
| `rollback_required` | `rollback_applying`, `support_locked` | Automatic or operator-triggered rollback | Use persisted rollback bundle only. |
| `rollback_applying` | `rolled_back`, `rollback_failed`, `support_locked` | Rollback completes/fails | Continue health endpoint; block commands that could produce ambiguous hardware state. |
| `rolled_back` | `idle` | Support or update service confirms stable version | Emit rollback completed and attach evidence. |
| `rollback_failed` | `support_locked` | Rollback cannot restore prior version | Page on-call and block managed updates. |
| `support_locked` | `idle` | Approved support release action | Audit release reason, owner, and evidence. |

Power-loss recovery must resume from the last durable state marker. If recovery cannot determine whether hardware output occurred, the result must be `unknown_result` and operator remediation must be required.

## Events, Analytics, and Metrics

V2-009 produces operational events only. V2-051 remains the production-blocking authority for accepted platform event schemas. Until V2-051 is accepted, cloud authority is limited to fake/staging ingest and production cloud delivery must stay disabled.

| Event / metric family | Producer | Consumer | Required payload | Error behavior | Owner | Privacy constraints |
|---|---|---|---|---|---|---|
| `edge.preflight.run_created` | Gateway preflight API | Storefront/fake ingest, dashboards | run id, tenant/outlet/gateway, mode, manifest hash, actor strategy, reason class | DLQ on schema or tenant mismatch | Edge gateway owner + Platform events | No raw serials, tokens, or device payloads. |
| `edge.preflight.check_started` | Preflight runner | Dashboards | run id, check id, device kind/profile, attempt | Retry local emit on transient outbox failure | Edge gateway owner | Operational metadata only. |
| `edge.preflight.check_passed` | Preflight runner | Storefront/fake ingest, dashboards | run id, check id, result, evidence hash, duration ms | DLQ non-retryable validation failure | Edge gateway owner | Evidence hash only. |
| `edge.preflight.check_failed` | Preflight runner | Dashboards, support | run id, check id, failure class, remediation code | Alert on required check failure | Edge gateway owner + Support | No secrets or raw payloads. |
| `edge.preflight.run_sealed` | Preflight API | Provisioning/launch gate, dashboards | run id, result, sealed hash, signature, nonce hash | Reject stale/replayed nonce | Provisioning + Edge gateway owner | Redacted evidence manifest only. |
| `edge.preflight.evidence_uploaded` | Outbox/ingest client | Provisioning/launch gate | run id, ack id, payload hash | Retry/DLQ by ingest response | Platform events | Redacted evidence only. |
| `edge.hardware.health_observed` | Device adapters | Dashboards/support | device kind, profile, mode, health status, latency, result | Alert on repeated disconnect | SRE + Edge gateway owner | Redacted device identity. |
| `edge.hardware.failure_observed` | Device adapters | Dashboards/support | device kind, result, failure class, remediation code | Alert by threshold | SRE + Support | No raw serials. |
| `edge.outbox.delivery_attempted` | Outbox worker | Dashboards | event id, event type, attempt, queue depth, oldest age | Retry retryable failures | Platform events | Payload hash only. |
| `edge.outbox.delivered` | Outbox worker | Dashboards | event id, ack id, latency, drain rate | None | Platform events | Payload hash only. |
| `edge.outbox.dlq` | Outbox worker | Dashboards/support | event id, event type, reason, tenant mismatch flag | Page if DLQ threshold exceeded | SRE | Payload hash only. |
| `edge.support_bundle.generated` | Support bundle service | Support dashboard/audit | bundle id, ticket, manifest hash, redaction status, retention deadline | Block access if redaction fails | Support + Privacy | Redacted artifacts only. |
| `edge.support_bundle.accessed` | Support bundle service | Audit/support dashboard | bundle id, actor, reason, access count | Deny expired or unapproved access | Support + Privacy | No bundle payload in event. |
| `edge.update.preflight_started` | Update service | Dashboards | attempt id, target version, artifact hash | Alert if preflight fails | Update owner + SRE | Operational metadata only. |
| `edge.update.applied` | Update service | Dashboards | attempt id, prior/target version, result | Rollback on verify failure | Update owner | Operational metadata only. |
| `edge.update.rollback_started` | Update service | Dashboards/support | attempt id, rollback bundle hash, reason | Page support | Update owner + SRE | Operational metadata only. |
| `edge.update.rollback_completed` | Update service | Dashboards | attempt id, restored version | None | Update owner | Operational metadata only. |
| `edge.update.rollback_failed` | Update service | Dashboards/support | attempt id, failure class | Page on-call and support lock | SRE + Support | Operational metadata only. |
| `edge.auth.denied` | Auth middleware | Security dashboard/audit | strategy, route, capability, denial code, tenant/outlet/gateway hash | Alert on spike | Security | No token material. |
| `edge.egress.blocked` | Egress guard | Security dashboard/audit | attempted destination class, route, actor, reason | Alert on any production attempt | Security + SRE | Destination class only unless approved for security evidence. |

Required metrics:

- `edge_preflight_run_total{mode,result,tenant_id,outlet_id,edge_gateway_id}`
- `edge_preflight_check_duration_ms{check_id,device_kind,driver_profile_id,mode,result}`
- `edge_hardware_health_status{device_kind,driver_profile_id,driver_profile_version,mode,result}`
- `edge_hardware_failure_total{device_kind,driver_profile_id,mode,failure_class,result}`
- `edge_outbox_queue_depth{tenant_id,outlet_id,edge_gateway_id}`
- `edge_outbox_oldest_unsynced_age_seconds{tenant_id,outlet_id,edge_gateway_id}`
- `edge_outbox_required_capacity_events{tenant_id,outlet_id,edge_gateway_id}`
- `edge_outbox_drain_rate_events_per_minute{tenant_id,outlet_id,edge_gateway_id}`
- `edge_outbox_duplicate_delivery_total{tenant_id,outlet_id,edge_gateway_id}`
- `edge_outbox_dlq_total{tenant_id,outlet_id,edge_gateway_id,reason}`
- `edge_outbox_tenant_mismatch_total{tenant_id,outlet_id,edge_gateway_id}`
- `edge_support_bundle_generated_total{result,redaction_result,privacy_class}`
- `edge_support_bundle_access_total{result,privacy_class}`
- `edge_update_attempt_total{from_version,to_version,result}`
- `edge_update_rollback_total{from_version,to_version,result}`
- `edge_auth_denied_total{strategy,route,denial_code}`
- `edge_egress_blocked_total{destination_class,route}`

Dashboard fixtures must include gateway health, device health, preflight readiness, outbox/offline capacity, support bundles, update/rollback, auth denials, and egress denials.

## Security and Privacy

Security requirements:

- Bind only to approved local addresses. Production public/WAN binding is forbidden.
- Use local HTTPS with approved certificate material and rotation behavior.
- Validate tenant, outlet, gateway, actor, capability, route, and environment on every request.
- Fail closed when identity proof, auth provider, audit persistence, SQLite proof, registry proof, retention class, or clock certainty is unavailable.
- Reject fixture Picker tokens in production.
- Reject raw device-language payloads from POS/Picker clients unless an approved driver profile owns translation.
- Persist audit decisions for both allowed and denied state-changing operations.
- Enforce egress allow-list at runtime and in tests.
- Redact private keys, bearer tokens, raw certificates, raw serials, payment data, forbidden PII, and raw customer display payloads from logs, events, traces, and support bundles.

Privacy requirements:

- Hardware evidence uses hashes and redacted identities by default.
- Support bundles must include a manifest listing every artifact, privacy class, redaction result, retention deadline, and access audit id.
- Production support-bundle access is blocked until V2-052 retention/redaction classes are accepted.
- Non-production support bundles must use synthetic or redacted fixtures unless a privacy owner approves real evidence.
- No merchant/customer analytics may expose per-customer behavior from V2-009 hardware events.

## Monitoring, Support, and Debug Workflow

Required alerts before pilot:

| Alert | Threshold | Action |
|---|---|---|
| Gateway down | No health heartbeat for 2 minutes during store hours | Page on-call and open support incident. |
| Device disconnected | Required device unhealthy for 2 consecutive health intervals | Notify store support; block passing preflight. |
| Outbox saturation | Queue depth above 80 percent of required capacity or oldest unsynced age above 15 minutes in production | Page SRE; pause production promotion. |
| DLQ growth | Any tenant mismatch DLQ or more than 10 non-retryable DLQ events in 10 minutes | Page SRE and Platform events. |
| Disk pressure | Free disk cannot satisfy remaining queue/support/update capacity | Block updates and new production activation. |
| Cloud outage | Storefront ingest unreachable beyond retry window | Continue local persistence; alert SRE. |
| Update failure | Any failed update preflight, rollback start, rollback failure, or support lock | Page update owner and SRE. |
| Auth denial spike | Denials exceed baseline or fixture token appears in production | Page Security. |
| Egress blocked | Any forbidden ERP/payment/bank-device destination attempt in production | Page Security and SRE. |
| Redaction failure | Support bundle redaction fails any forbidden fixture | Block bundle access and page Privacy/Support. |

Support workflow:

1. Support creates a bundle request with ticket, reason, tenant/outlet/gateway, and requested time window.
2. Gateway verifies support capability, approval, retention class, and production gate status.
3. Gateway gathers only allowed logs, metrics, manifests, event hashes, state-machine snapshots, and redacted device identities.
4. Redaction scanner must pass private-key, token, raw certificate, raw serial, payment data, forbidden PII, and display-payload fixtures.
5. Gateway writes a signed manifest with artifact hashes, privacy class, retention deadline, requester, approver, and audit ids.
6. Access to the bundle is denied after retention expiry or approval revocation.

Debug workflow:

- First use dashboards and health endpoints.
- If device behavior is ambiguous, run the matching simulator fixture and lab fixture before changing a driver profile.
- If local state is inconsistent after crash recovery, freeze command execution, export a redacted support bundle, and require support release before resuming.
- If outbox has DLQ tenant mismatch, stop cloud delivery and require Platform events review.

## Rollout, Rollback, and Release Gates

All production flags default to disabled and must be scoped by environment, tenant, outlet, and gateway. Flag changes require `changed_by`, `approved_by`, `reason`, `ticket`, `scope`, `old_value`, `new_value`, `expires_at` where temporary, and audit id.

| Flag | Default | Scope | Kill-switch behavior |
|---|---|---|---|
| `edge_gateway_runtime_enabled` | false in production | env, tenant, outlet, gateway | Disables state-changing endpoints except health/support-safe read paths. |
| `edge_gateway_simulator_enabled` | true only in local/CI/staging | env | Denied in production. |
| `edge_gateway_lab_fixture_enabled` | false | env, lab, gateway | Prevents lab fixture runs. |
| `edge_gateway_real_device_enabled` | false | tenant, outlet, gateway | Blocks real-device mode. |
| `edge_gateway_cloud_ingest_enabled` | false | tenant, outlet, gateway | Keeps events local/fake ingest only. |
| `edge_gateway_picker_fixture_auth_enabled` | false in production | env, gateway | Denies fixture Picker tokens. |
| `edge_gateway_picker_mtls_enabled` | false | tenant, outlet, gateway | Blocks production Picker local mutations until V2-016 gate passes. |
| `edge_gateway_support_bundle_enabled` | false in production | tenant, outlet, gateway | Blocks support bundle creation/access. |
| `edge_gateway_managed_update_enabled` | false in production | tenant, outlet, gateway | Blocks update apply/rollback except support-approved recovery. |
| `edge_gateway_kill_switch` | false | env, tenant, outlet, gateway | When true, all state-changing commands are denied and outbox delivery pauses except support-approved diagnostics. |

Release phases:

| Phase | Allowed work | Promotion criteria |
|---|---|---|
| Local contract | API/schema design, simulator fixtures, unit tests | Shared foundation go/no-go permits V2-009 engineering; OpenAPI and generated clients validate. |
| CI | Simulator contract tests, auth matrix, storage crash tests, egress tests, redaction fixtures | All deterministic tests pass without physical hardware. |
| Lab | Lab fixture devices run same contract tests | Exact model/firmware/transport/profile evidence recorded; no endpoint semantic changes from simulator. |
| Staging | Fake Storefront ingest, provisioning consumer, POS and Picker fixture flows | Outbox replay, DLQ, auth, dashboards, alerts, update/rollback, and support bundle fixtures pass. |
| Pilot | One approved tenant/outlet with real-device manifest | Blocked decisions closed; V2-016, V2-048, V2-051, V2-052, V2-023 gates pass; support/on-call staffed; queue forecast and disk proof accepted. |
| Production expansion | Additional outlets | Pilot evidence, rollback drill, support runbook, hardware matrix, and release go/no-go records accepted per outlet. |

Rollback requirements:

- `edge_gateway_kill_switch` must disable state-changing hardware commands without deleting local evidence.
- Failed update must use the update/rollback state machine and produce support evidence.
- Failed event schema or cloud ingest rollout must disable `edge_gateway_cloud_ingest_enabled`, keep outbox local, and stop promotion.
- Failed support privacy review must disable `edge_gateway_support_bundle_enabled` and revoke existing bundle access.
- Failed hardware profile must disable `edge_gateway_real_device_enabled` for the affected gateway and require new preflight.

## Consumer Contracts

Future POSNext consumers are constrained to V2-009 APIs and must not include a direct POS hardware driver path if POSNext scope is reopened. This is not a current V2-009 pilot blocker. Future required implementation test: POS simulator flow scans, validates server-side through Storefront/domain services, submits structured print, handles printer timeout after spool as `unknown_result`, and never renders ESC/POS bytes in POSNext.

Picker is constrained to scanner/scale evidence and cannot update display or kick cash drawer. Production Picker local mutation access remains gated by V2-016 native mTLS evidence or an approved V2-016 security revision. Required implementation test: Picker simulator flow reads scanner/scale evidence, submits evidence to Storefront validation, is denied display/drawer commands, and is rejected in production when using `edge-picker-token-fixture`.

Act 0/provisioning consumes the sealed preflight result envelope and must not redefine driver behavior. Required implementation test: consumer verifies signature, nonce replay denial, tenant/outlet mismatch denial, manifest hash, queue proof, support-deferred state, and production gate status.

Storefront edge ingest consumes outbox events only through V2-051-accepted schemas or fake/staging equivalents. Required implementation test: fake ingest accepts duplicate delivery idempotently, rejects tenant mismatch into DLQ, and preserves aggregate ordering.

## Testing and QA Fixtures

The test suite must include these deterministic fixtures and pass/fail oracles before the spec can be considered implementation-ready for any later authorized engineering phase.

| Test area | Required cases | Expected result |
|---|---|---|
| API contract | Every endpoint success, malformed JSON, missing headers, unsupported version, validation failure, unauthorized, forbidden, tenant/outlet mismatch, idempotent replay, idempotency conflict, stale state, sealed state, concurrent duplicate commands | Responses match status/error contract; audit decisions persisted. |
| Auth matrix | POS token, Picker fixture token, Picker mTLS, provisioning, support, supervisor drawer command, update actor, gateway runtime | Only listed capabilities pass; fixture Picker token denied in production. |
| Scanner simulator | Success scan, duplicate within 300 ms, duplicate outside debounce, disconnected scanner, unsupported symbology | Duplicate inside debounce returns original evidence id; failures classified. |
| Scale simulator | Stable grams, unstable timeout, tare, calibration expired, transport ambiguity | Units are integer grams; stable and failure behavior match device table. |
| Printer simulator | Structured receipt, label job, raw ESC/POS rejection, timeout before spool, timeout after spool, duplicate replay | Unknown after spool does not auto-reprint; duplicate returns original. |
| Drawer/display | Authorized drawer command, duplicate drawer command, policy denial, display latest-state update, display TTL expiry, Picker display denial | No automatic drawer retry; display keeps latest state only. |
| SQLite/WAL | Power loss after command persist, after adapter call, before outbox ack, during migration, disk pressure | Crash recovery preserves order and returns deterministic prior/unknown result. |
| Outbox/DLQ | Duplicate delivery, retryable ingest outage, non-retryable schema failure, tenant mismatch, queue saturation, drain after outage | Retry/DLQ behavior and metrics match contract. |
| Egress | Allowed fake/staging ingest, allowed Storefront ingest, blocked ERP, blocked future native Frappe/Tally connector, blocked payment-provider, blocked bank-device | Forbidden destinations blocked, audited, and alerted. |
| Support bundle | Generate with allowed fixtures, private-key fixture, token fixture, raw certificate fixture, raw serial fixture, payment data fixture, forbidden PII fixture, expired access | Redaction failures block access; access events audited. |
| Update/rollback | Failed preflight, missing rollback bundle, partial update, power loss during apply, verify failure, rollback success, rollback failure, support release | State machine transitions and alerts match contract. |
| Observability | Disconnect, queue saturation, DLQ, disk pressure, cloud outage, update failure, auth denial, egress denial, redaction failure | Metrics, logs, traces, dashboards, and alerts fire with required labels. |
| Lab fixture | At least one real scanner, scale, printer, and enabled drawer/display profile when available | Same contract tests pass without endpoint semantic changes. |

Required fixture payloads:

- `scanner_duplicate_300ms.json`: two identical scan observations within 300 ms; expected one evidence id and one duplicate replay.
- `scale_unstable_timeout.json`: unstable readings for 3000 ms; expected `retryable_failure` and remediation code.
- `printer_timeout_after_spool.json`: print job spooled then status unknown; expected `unknown_result` and no automatic reprint.
- `drawer_duplicate_command.json`: same drawer command replay; expected original response and no second hardware kick.
- `outbox_tenant_mismatch.json`: event tenant differs from gateway identity; expected DLQ with tenant mismatch metric.
- `support_bundle_secret_fixture.json`: contains private key/token/raw serial/payment/PII markers; expected redaction failure and denied access.
- `update_power_loss_apply.json`: crash after apply marker; expected recovery to `rollback_required` or `support_locked`.

## Acceptance Criteria

V2-009 repaired contract acceptance requires all of the following to be present in implementation artifacts when engineering is later authorized:

- Complete `/edge/v1` OpenAPI generated from the endpoints, schemas, status codes, errors, auth rules, idempotency semantics, validation rules, and versioning rules in this spec.
- Generated POS, Picker, provisioning, support, and update clients using the same API version.
- Deterministic adapter contracts and fixtures for scanner, scale, receipt printer, label printer, cash drawer, and customer display behavior.
- SQLite WAL schema, migrations, crash recovery, outbox ordering, DLQ, retention hooks, and reconciliation tests.
- Role/capability/audit matrix enforced for every state-changing operation.
- Preflight and update/rollback state machines implemented with the exact transitions, failure states, operator actions, and monitoring hooks defined here.
- Event and metric production for the analytics families defined here, with V2-051 blocking production cloud authority until accepted.
- Support bundle generation, access, redaction, retention hook, and audit behavior, with V2-052 blocking production support access until accepted.
- SRE dashboard, alert, and runbook fixtures for health, device, queue, DLQ, disk, cloud outage, update, auth denial, egress, and redaction failures.
- Rollout flags default-off in production, audited by scope, and wired to kill-switch behavior.
- Network egress tests proving only Storefront edge ingest or fake/staging ingest is reachable.
- Release checklist tying local, CI, lab, staging, pilot, and production phase promotion to owner-approved evidence.

Production enablement additionally requires every blocked decision in this file to be closed with owner-approved evidence. Until then, production status remains gated.

## BLOCKED DECISIONS

### BD-001 Production Hardware and Platform Approval

- Owner: Hardware operations owner with Security and SRE approval.
- Required decision: Exact first-outlet hardware model, firmware, transport, driver profile, OS/runtime, filesystem paths, service privileges, local bind address/port, certificate source, disk sizing, and approved hardware lifecycle.
- Engineering gate: No `real_device` production mode, pilot install, or production manifest approval until this decision is recorded.

### BD-002 Picker Production Authentication

- Owner: V2-016 mobile/security owner.
- Required decision: Accepted Picker production mTLS evidence or formal V2-016 security-approved revision for local Picker mutations.
- Engineering gate: No production Picker local mutation access and no `edge_gateway_picker_mtls_enabled` production enablement until closed.

### BD-003 Canonical Edge Event Schemas

- Owner: V2-051 platform events owner.
- Required decision: Accepted production schemas, retry semantics, DLQ contract, privacy classes, and ingest ack behavior for all V2-009 events.
- Engineering gate: No production cloud event authority or `edge_gateway_cloud_ingest_enabled` production enablement until closed.

### BD-004 Support Bundle Retention and Redaction

- Owner: V2-052 privacy/retention owner with Support approval.
- Required decision: Accepted retention classes, redaction classes, access approval rules, deletion behavior, and audit requirements for production support bundles.
- Engineering gate: No production support bundle generation/access and no `edge_gateway_support_bundle_enabled` production enablement until closed.

### BD-005 Store-hours Support and On-call Coverage

- Owner: Support operations owner with SRE and launch owner approval.
- Required decision: Named on-call owner, store-hours coverage window, escalation path, support staffing, manual intervention authority, and support release authority.
- Engineering gate: No pilot outlet activation until closed.

### BD-006 Production Queue Forecast and Disk Proof

- Owner: Store operations owner with SRE approval.
- Required decision: Per-outlet `forecast_events_per_hour`, required capacity, disk proof, drain-rate proof, offline duration proof, and retention test artifact.
- Engineering gate: No production queue sizing approval or pilot activation until closed.

### BD-007 Audited Rollout Control Integration

- Owner: V2-048 release/feature-flag owner.
- Required decision: Accepted audited flag implementation, scoping, default-off behavior, kill switch, rollback controls, and audit record schema for V2-009 flags.
- Engineering gate: No production flag flip or staged production rollout until closed.

### BD-008 Pilot Launch Go/No-go

- Owner: V2-023 launch owner with Store operations, Support, SRE, Security, and Privacy approval; future POSNext approval is required only if POSNext scope is reopened.
- Required decision: Pilot launch record covering launch MVP boundary, active hardware/store-edge scope, store count, rollback drill, support staffing, hardware evidence, event/retention approvals, and go/no-go signoff. Future POS coexistence is included only if reopened.
- Engineering gate: No customer-facing pilot traffic or production outlet enablement until closed.
