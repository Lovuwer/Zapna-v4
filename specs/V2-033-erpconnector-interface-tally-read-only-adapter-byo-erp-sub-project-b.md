spec_id: V2-033
title: Generic ERP/POS Adapter Interface and Phase 1 Read-Only Import Adapters
contract_status: Ready for Disabled Implementation Scaffolding
production_enablement_status: Blocked until production gate evidence and blocked decisions are resolved
source_v2_spec: specs_v2/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md
worker_source: blocked_unblock_work/V2-033
generated_at: 2026-06-13

# V2-033: Generic ERP/POS Adapter Interface and Phase 1 Read-Only Import Adapters

## Status

contract_status: Ready for Disabled Implementation Scaffolding

implementation_status: ready_for_disabled_phase1_scaffolding

production_enablement_status: Blocked - tenant export evidence, adapter certification, upload-service evidence, support ownership, downstream import approval, first tenant/dialect, and support SLA decisions required

phase1_mapping: P1-009

V2-033 is ready only for disabled implementation scaffolding of the generic ERP/POS source adapter interface, Phase 1 manual-export parser package, staging DTOs, checksum and lineage model, deterministic validators, conformance fixtures, and fail-closed control-plane APIs. Production tenant enablement is not approved by this spec and remains blocked until the BLOCKED DECISION section and production gate appendix are satisfied.

## Owner

Integrations owner.

Approvers required for production rollout: catalog owner, inventory owner, security owner, privacy/compliance owner, V2-029 upload owner, V2-024/V2-025 import owners, V2-048 flag owner, V2-051 event owner, V2-052 retention owner, and integrations support owner.

## Summary

This spec defines the generic ERP/POS adapter interface and certification contract. The first stable build implements `generic_csv_xlsx_manual_upload` only. Tally, Marg, and InfoShoppe source-specific templates stay disabled and certification-required until V2-032 registry approval, V2-033 tenant/vendor fixtures, exact product/version/export path evidence, and parser oracle digests exist. Enabled source-specific adapters are V2-032 registry entries with current V2-033 certification evidence. Future local-agent adapters, direct ERP HTTP/API integrations, and Zapna-owned connector catalog distribution must reuse the same adapter certification and source snapshot contracts, but they are not enabled here. The initial certification packet examples are:

- `generic_csv_xlsx_manual_upload` for tenant-provided generic CSV/XLSX sheets uploaded manually through V2-029. This generic manual source class requires field dictionary and fixture coverage, but not source-specific V2-033 adapter certification.
- `tally_file_export`, `marg_file_export`, and `infoshoppe_file_export` as disabled source-specific file export templates. These are `source_kind=file_export_adapter`, `transport_class=manual_upload`, and require current V2-033 certification before any production enablement.

Phase 1 parsing normalizes tenant-uploaded evidence into staging DTOs, records source checksums and lineage, emits deterministic parser and validator errors, and hands accepted staging rows to downstream import/review flows. For any source with `adapter_id`, `dialect_id`, or `adapter_certification_id`, V2-033 is the sole parser and staging DTO owner. Downstream specs consume V2-033 `source_file_id`, `batch_id`, staging refs, and lineage summaries; they do not re-parse raw uploads. Future adapters, regardless of transport, must produce the same safe staging DTOs and read-only source snapshot evidence before V2-035/V2-036/V2-037 can consume them. V2-033 does not call live ERP endpoints, does not write to merchant ERP systems, does not update live checkout state, and does not make an external ERP/POS authoritative for Zapna online commerce.

Official vendor docs used for adapter boundaries, accessed 2026-06-13:

| Vendor | URLs | Contract use |
|---|---|---|
| Tally | https://help.tallysolutions.com/export-data-in-tally/ ; https://help.tallysolutions.com/xml-integration/ ; https://help.tallysolutions.com/pre-requisites-for-integrations/ ; https://help.tallysolutions.com/integration-initiated-from-tpas/ ; https://help.tallysolutions.com/extracting-master-data-to-microsoft-excel-using-odbc-tally/ ; https://help.tallysolutions.com/tally-prime-integration-using-json-1/ | Tally can export data in Excel/XML/JSON/ASCII and supports XML/HTTP and ODBC locally. Phase 1 uses uploaded exports only; live access is deferred to V2-034 or later. |
| Marg | https://care.margcompusoft.com/margerp/data-import-export/477/utils/inffast ; https://care.margcompusoft.com/margerp/international/1932/1/How-to-import-and-export | Marg documents Product Export and A/c Inventory export flows. Public docs do not define stable schemas, so certification requires tenant fixtures. |
| InfoShoppe | No official public export-format docs located on 2026-06-13. | Adapter shell is allowed; production certification requires tenant/vendor evidence and fixtures. |

Additional public research for deferred adapter defaults, accessed 2026-06-15:

| Source | URLs | Contract use |
|---|---|---|
| Tally/TallyPrime XML/HTTP and exports | https://help.tallysolutions.com/xml-integration/ ; https://help.tallysolutions.com/integration-methods-and-technologies/ ; https://help.tallysolutions.com/export-data-in-tally/ | TallyPrime can be configured for XML over HTTP and can export masters/transactions. Any future Tally local-agent candidate must be local merchant-controlled read/export only, with no public endpoint and no ERP writeback. |
| Open-source Tally candidates | https://github.com/Accounting-Companion/TallyConnector ; https://github.com/dhananjay1405/tally-database-loader ; https://pypi.org/project/tally-integration/ | Candidate libraries/tools exist for Tally XML/API access. They are fork/adapt candidates only after license, security, provenance, dependency, tenant-isolation, and write-surface review. |
| ERPNext/Frappe API docs | https://docs.frappe.io/framework/user/en/api/rest | Frappe exposes REST resources and token/session auth. This informs fallback read-only ERP adapter patterns for ERPNext tenants after vendor docs and fixture gates pass. |
| Odoo API docs | https://www.odoo.com/documentation/19.0/developer/reference/external_api.html | Odoo 19 exposes `/json/2` with bearer API-key auth and documents XML-RPC/JSON-RPC deprecation. This informs fallback read-only Odoo adapter patterns and upgrade gates. |

## Deferred Adapter Defaults And Evaluation Gates

Phase 1 remains file/manual export upload. The defaults below apply only to future/deferred adapter work and cannot enable production tenant traffic by themselves.

- Tally candidate path: a future Tally local-agent profile may use a local merchant-controlled Tally/TallyPrime XML/HTTP export/read interface or manual export files where available. The interface must be bound and verified as local/private by V2-034 platform checks before any live agent use. Zapna cloud must not connect to public Tally URLs or collect raw Tally credentials.
- Tally writeback: voucher/order creation, ledger mutation, stock mutation, tax-document push, Import requests, Execute requests, TDL deployment, and generated ERP mutation files are forbidden in MVP. Later writeback requires a separate numbered spec, signed owner/security approval, and a named `erp_writeback_production_gate`.
- Tally open-source candidates: `Accounting-Companion/TallyConnector`, `dhananjay1405/tally-database-loader`, `tally-integration`/`Tally.Py`, and similar packages may be evaluated only as fork/adapt candidates. Candidate status is not production approval; review must cover license, code provenance, dependency tree, maintainer/release history, security posture, tenant isolation, local-only enforcement, logging/redaction, and removal of write-capable APIs.
- ERPNext and Odoo fallback adapters: use official docs as evidence for possible future adapter candidates only. V2-033 does not decide whether these systems should use direct ERP HTTP/API integration or a merchant-local agent, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. That transport decision is future-scope. Read-only operation classes must be explicitly registered before any future implementation. Writeback stays forbidden.
- Zapna-owned connector catalog: V2-033 may certify internal adapter packages and fixture bundles, but Zapna-owned connector catalog listing, third-party connector submission, partner review, connector billing, ratings, and self-serve connector install are future-scope and require a separate accepted spec. V2-033 does not define an Odoo Apps, Frappe Marketplace, TallyShop, or vendor app-store install path.

Every V2-033 adapter certification request must reference a V2-032 source registry entry and include conformance evidence. V2-032 owns registry fields such as source kind, transport class, auth model, distribution channel, future-scope flags, source approval state, certification policy, and current certification refs. V2-033 owns fixture bundles, fixture hashes, parser/validator versions, field dictionary versions, certification status, expiry, and revocation. V2-032 must expose immutable `source_registry_entry_id` as the primary key and unique `source_key` as the natural key; any V2-033 payload carrying both must validate that they map to the same registry entry.

| Field | Requirement |
|---|---|
| `source_registry_entry_id` | Required immutable reference to a V2-032 registry entry. V2-033 must reject unknown, disabled, future-scope, non-read-only, or `source_key`-mismatched entries. |
| `source_key` / `adapter_id` / `dialect_id` | Stable ids from the V2-032 registry and certification request. `source_key` is the V2-032 unique natural key; these are strings, not V2-033-owned enums. |
| `supported_operation_classes_evidence` | Proof that the certification covers only registry-approved read-only operation classes such as `catalog_read`, `price_read`, `inventory_read`, and `reconciliation_read`. |
| `source_stream_profile` | Certification must declare `catalog_price_only`, `catalog_price_inventory`, or `inventory_deferred_local_agent`. Tally manual-upload certification may be catalog/price-only; missing stock is not a certification failure when `stock_unavailable_reason=tally_agent_required` or another approved reason is present. |
| `fixture_set` | Signed sanitized fixture bundle covering sample exports/responses, replay, mapping coverage, and error cases. |
| `parser_version` / `validator_version` / `field_dictionary_version` | Immutable versions used to produce deterministic staging DTOs and parser errors. |
| `certification_scope` | `global_dialect`, `tenant_dialect`, or `sample_only`; production enablement requires a non-expired scope matching the tenant/source rollout. |
| `conformance_result` | Deterministic test result proving DTO stability, redaction, tenant isolation, cursor/retry behavior where relevant, and writeback denial. |
| `certification_status` | `draft`, `fixtures_attached`, `test_running`, `certified`, `failed`, `expired`, or `revoked`. |

Adapter evaluation gates:

1. V2-032 registry evidence identifies the interface, operation classes, auth model, rate/error semantics where available, version scope, and deprecation/upgrade path.
2. Merchant or sanitized sample exports exist for every claimed stream and dialect.
3. Fixture replay proves deterministic parsing, DTO normalization, digest stability, redaction, tenant isolation, and cursor/retry behavior.
4. Mapping coverage proves required V2-024/V2-025/V2-035 fields or routes uncovered fields to review.
5. Rate/error behavior covers auth failure, permission denial, malformed XML/JSON, timeout, unavailable local target, duplicate cursor, stale source, and upstream version drift.
6. Revocation and upgrade plan covers credentials, local access, forked dependency upgrades, adapter version rollback, and tenant consent revocation.

These gates do not close production blockers. Real merchant fixtures, named owner approvals, production credentials, installer/platform evidence, support readiness, and production smoke evidence remain blocked until separately supplied.

Direct ERP HTTP/API integrations and Zapna-owned connector catalog behavior are candidate-only in V2-033. Registry or certification metadata may be scaffolded for future review, but API credential capture, vendor OAuth, polling jobs, ERP webhooks, connector catalog publication, connector installs, or third-party connector runtime loading cannot be enabled by this spec.

## OSS/vendor research and build-vs-fork decision

| Field | Decision |
|---|---|
| Problem area | Generic CSV/XLSX/manual ERP/POS export parsing, staging DTOs, source lineage, adapter certification, and Tally fixture research. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports reviewed Excelize, csvutil, gocsv, DuckDB, Frictionless, Data Contract CLI, Great Expectations, OpenRefine, TallyConnector, tally-database-loader, Tally.Py, tally-mcp-server, Python_Tally, TallyXmlsGenerator, and Tally-Automation. |
| Candidates | Use Excelize for XLSX parsing and csvutil for CSV/TSV mapping behind parser packages. Keep gocsv as fallback only. Use Data Contract CLI/Frictionless as CI gates if useful. DuckDB may be a wrapper-backed profiling tool. Tally OSS projects are fixture/reference candidates only; write-capable or live-local access paths are rejected for MVP. |
| Fork/adapt/build decision | Build the V2-033 adapter/staging contract internally. Use parser dependencies behind `generic_csv_xlsx_manual_upload`. Tally packages may contribute sanitized fixtures or negative examples only after license/provenance review. |
| Reason for rejecting candidates | Live Tally XML/HTTP, MCP, RPA, ODBC, mutation XML, voucher push, Import/Execute requests, and writeback surfaces conflict with Phase 1 manual-upload import. |
| License/legal/security approval | Required before dependency or snippet adoption: license, legal, security, provenance, dependency tree, SBOM, vulnerability, maintainer, tenant-isolation, and write-surface review. |
| Provenance/dependency/SBOM scan requirements | Parser dependencies and any forked fixture helper must be pinned, SBOM-scanned, vulnerability-scanned, license-scanned, and recorded with upstream URL and version. |
| Abstraction boundary/wrapper requirement | SDK/parser use is allowed only inside V2-033 parser packages. Downstream specs receive staging DTOs, digests, parser versions, and safe errors, never raw uploads or library-specific structs. |
| Rollback/replace plan | Disable `erp_import.generic_csv_xlsx_manual_upload_enabled` or a source-specific adapter flag, keep uploaded files quarantined or pending, and swap parser implementation behind the same staging DTO contract. |
| Test fixture/adaptation plan | Golden CSV/XLSX fixtures must cover encoding, formulas, hidden sheets, macros, external links, row limits, duplicate headers, localized headers, invalid money/quantity, PII rejection, digest stability, parser errors, and writeback denial. |
| Owner approval evidence | Integrations owner, V2-029 upload owner, V2-024/V2-025 import owners, security, privacy/compliance, legal, SRE/release, and support owner approval are required before production use. |

## Problem

The integrated V2-033 was blocked because it coupled the first Tally adapter to live connection checks and future merchant-local transport. That blocked safe Phase 1 work and risked making future BYO-ERP support Tally-shaped. The useful MVP path is simpler: merchants can manually export ERP/POS files and upload them for assisted import, while every future ERP/POS source must conform to the same registry and adapter certification contract.

Without a hardened V2-033 import contract, implementation teams could parse files ad hoc, lose source lineage, accept unsafe schemas, treat ERP stock as checkout authority, leak raw merchant data, or accidentally reintroduce direct public ERP access. V2-033 must define the shared adapter boundary for safe file ingestion before V2-024/V2-025/V2-035/V2-036 consume it.

## Goals

- Define one generic source adapter interface for ERP/POS evidence that produces deterministic staging DTOs and source snapshots.
- Implement the first stable parser contract for `generic_csv_xlsx_manual_upload` only.
- Make file upload/manual export the first and default transport.
- Keep Tally, Marg, InfoShoppe, ERPNext, Odoo, and future POS integrations additive under the same adapter registry and certification gates.
- Normalize source files into tenant-scoped staging DTOs with checksums, lineage, parser errors, and deterministic validation results.
- Keep direct public ERP access, live Tally/ODBC access, merchant-local agent transport, and ERP writeback out of Phase 1.
- Define adapter capabilities, source file formats, tenant mapping, secrets policy, permissions, observability, rollout gates, and tests.
- Make production enablement evidence-gated by adapter certification and tenant export evidence.

## Non-Goals

- No live ERP polling or connection checks.
- No direct HTTP/XML, ODBC, database, screen-scrape, RPA, or public network connection to a merchant ERP.
- No merchant-local agent implementation. V2-034 owns any future local-agent transport.
- No ERP writeback, voucher push, ledger mutation, stock mutation, TDL deployment, Import request, Execute request, or generated file meant to mutate an ERP.
- No canonical catalog/listing/inventory apply. V2-024/V2-025 own approved canonical writes.
- No scheduled sync engine, reconciliation report, cursor scheduling, or read-replica apply. V2-036 owns those after approved import.
- No AI mapping provider call. V2-035 owns optional mapping proposal and profile approval.
- No customer, picker, rider, checkout, payment, invoice, refund, or order behavior.
- No unsupported ERP production certification without tenant export evidence.
- No forked/open-source connector dependency or vendor API adapter is production-approved without the deferred adapter gates above.
- No direct ERP HTTP/API integration, whether vendor-hosted, merchant-hosted, Odoo Online, Odoo.sh, on-prem/self-hosted Odoo, Frappe Cloud, hosted ERPNext/Frappe, and self-hosted ERPNext/Frappe. Vendor OAuth flows, ERP webhook receivers, and polling jobs are future-scope.
- No Zapna-owned connector catalog listing, publication, review, billing, ratings, third-party connector install, dynamic connector loading, or vendor app-store install path. Those are future-scope.

## Users and Personas

| Persona | Need | Boundary |
|---|---|---|
| Tenant owner | Provide ERP/POS exports and approve import lineage. | Can approve upload/import evidence; cannot make ERP live checkout authority through V2-033. |
| Tenant operator | Upload export files and review parser/validator errors. | Needs tenant-scoped permission; cannot approve risky canonical apply unless V2-025 allows it. |
| Integrations specialist | Certify adapter dialects and diagnose parser failures. | Uses sanitized fixtures and digest-linked errors, not raw production payloads by default. |
| Catalog/import worker | Convert parseable rows into staging rows and validation summaries. | One tenant per unit of work; no live ERP or canonical apply side effects. |
| Security/privacy reviewer | Verify no public ERP access, no writeback, and safe raw-file handling. | Requires tests, audit evidence, and redaction proof. |

## Assumptions

- V2-029 provides upload scanning, object ownership, retention, quarantine, finalized upload status, and safe download handles.
- V2-024/V2-025 provide canonical catalog/listing/import apply contracts.
- V2-035 may later provide mapping profiles for non-static adapter dialects, but V2-033 core validators are deterministic and model-free.
- V2-036 may later run read-only reconciliation after an approved import baseline exists.
- Single tenant and single outlet remain Phase 1 defaults unless V2-062 reclassifies multi-outlet.
- Tally/Marg/InfoShoppe export schemas vary by version, configuration, language, custom fields, and tenant data hygiene.
- Old specs and ADRs are historical evidence only unless restated in V2 text or this unblock packet.

## Dependencies

| Dependency | Type | Required before | Contract |
|---|---|---|---|
| V2-029 Upload service | Blocking implementation interface | Parsing tenant files | Upload must be scan-clean, tenant-owned, finalized, size-bounded, and referenced by upload id. |
| V2-024 Catalog model | Upstream schema | DTO validation | Defines canonical product/listing/inventory fields, money/quantity rules, MRP/GST constraints, and tenant/outlet ownership. |
| V2-025 Catalog ingestion/moderation | Downstream apply | Canonical writes | Owns import batch review, moderation, duplicate handling, quarantine, and approved apply. |
| V2-026 Auth step-up/protected-action registry | Blocking implementation interface for protected mutating/admin routes | Connection create, parse start, adapter certification, certification revoke, and any future protected adapter-admin action | Provides canonical `auth_step_up_action` rows/action keys, shared guard, target binding, tenant binding, generated Go or language-neutral handler artifacts plus generated TypeScript client constants for UI/web/Expo, two-person policy, denial/audit coverage, and oasdiff/Spectral route-diff gates through V2-004 route metadata. |
| V2-035 Mapping pipeline | Optional/downstream | Non-static mapping | Owns model-assisted proposals, human approval, and active mapping profiles. Core V2-033 does not require AI. |
| V2-036 Sync/reconciliation | Downstream | Read-only sync and reconciliation after approved import | Owns scheduling, durable cursors, reconciliation reports, stale-source rules, and report exports. |
| V2-048 Feature flags | Release safety | Production exposure | Flags default off and fail closed without bypassing tenant, audit, upload, or validation invariants. |
| V2-050 API versioning | API compatibility | Operator/internal APIs | Routes use `/v1/operator` and `/v1/internal`, with stable problem codes. |
| V2-051 Event registry | Event publication | Production events | Registers import parser/certification events and privacy class. |
| V2-052 Audit retention | Compliance | Production audit claims | Defines retention/redaction for raw source files, lineage, parser errors, certification, and approval evidence. |
| V2-034 merchant-local agent | Optional later | Live ERP transport only | Not needed for Phase 1 implementation. Required before any live local ERP access. |

### Release-Cut Build-Start Patch - 2026-06-16

First stable build-start scope implements `generic_csv_xlsx_manual_upload` only and constrains all generic import semantics to manual-upload generic CSV/XLSX import through V2-029. The old `generic_file_drop` name must not be used for any unattended folder watch, external file-drop service, URL fetch, SFTP pull, cloud drive sync, merchant-local agent handoff, ODBC connection, or direct public ERP transport. Any compatibility alias for historical config must normalize to `generic_csv_xlsx_manual_upload` only after proving the source is a finalized manual upload.

V2-032 public source keys name tenant-facing source classes. V2-033 parser packages name implementation packages. The first stable generic parser package is `generic_csv_xlsx_manual_upload`; it can serve the public V2-032 keys below without creating separate parser packages. For generic manual exports, `adapter_id` and `dialect_id` are server-derived from the registered field dictionary and detected file type, or nullable until detection completes. Certified file-export adapters may still require explicit adapter and dialect ids before production parsing.

| Public V2-032 source key | V2-033 parser package | Adapter/dialect derivation | Certification rule |
|---|---|---|---|
| `manual_export_csv` | `generic_csv_xlsx_manual_upload` | Server derives generic adapter from source key and `transport_class=manual_upload`; dialect is `generic_csv_catalog_v1` or a tenant field-dictionary dialect after detection. Request payloads may carry nullable adapter/dialect hints before detection. | Requires registered field dictionary and generic fixture coverage; no source-specific adapter certification. |
| `manual_export_xlsx` | `generic_csv_xlsx_manual_upload` | Server derives generic adapter from source key and `transport_class=manual_upload`; dialect is `generic_xlsx_catalog_v1` or a tenant field-dictionary dialect after detection. Request payloads may carry nullable adapter/dialect hints before detection. | Requires registered field dictionary and generic fixture coverage; no source-specific adapter certification. |
| `tally_file_export` | `tally_file_export` certification packet | Explicit `adapter_id` and certified `dialect_id` required before production parse. | Disabled until V2-032 approval, tenant/vendor export evidence, exact product/version/export path, fixture oracles, and current V2-033 certification exist. |
| `marg_file_export` | `marg_file_export` certification packet | Explicit `adapter_id` and certified `dialect_id` required before production parse. | Disabled until V2-032 approval, tenant/vendor export evidence, exact product/version/export path, fixture oracles, and current V2-033 certification exist. |
| `infoshoppe_file_export` | `infoshoppe_file_export` certification packet | Explicit `adapter_id` and tenant-certified `dialect_id` required before production parse. | Disabled until tenant/vendor export evidence and current tenant-scoped V2-033 certification exist. |

Tally, Marg, and InfoShoppe source-specific templates are disabled in the first stable build. `tally_file_export`, `marg_file_export`, and `infoshoppe_file_export` may exist only as certification-required registry/template metadata until V2-032 registry approval, tenant/vendor fixture bundles, exact product/version/export path evidence, parser oracle digests, and current V2-033 certification exist.

Encrypted or password-protected exports are rejected in the first stable release unless both V2-029 and the security owner approve a bounded one-time secret-reference path with tenant binding, expiry no longer than 24 hours, single use, non-logging, audit evidence, and cleanup tests. V2-033 must never accept raw passwords, raw secrets, endpoint URLs, DSNs, API keys, or public ERP credentials.

Build-start implementation must not include direct public ERP access, public Tally URLs, ODBC connections, database access, screen scraping, RPA, merchant-local agent transport, live ERP calls, ERP writeback, voucher push, ledger mutation, stock mutation, tax-document push, TDL deployment, Import requests, Execute requests, or generated mutation files. These are production and security invariants, not flag choices.

## User Journeys

### Tenant Uploads a Tally Export

This journey is a certification-gated future path, not first stable build behavior.

1. Operator exports item master, price, GST/HSN when available, and optionally stock evidence from TallyPrime as Excel, XML, JSON, CSV/TXT, or values-only ODBC-derived Excel/CSV on the merchant machine. Stock evidence is not mandatory for Tally onboarding/manual import; if the export does not include usable stock, V2-033 records `source_stream_profile=catalog_price_only` or `inventory_deferred_local_agent` with `stock_unavailable_reason=tally_agent_required`.
2. Operator uploads the file through V2-029 with kind `erp_manual_export`.
3. V2-033 verifies upload ownership, scan-clean status, file size, MIME sniffing, extension, and declared adapter/dialect.
4. Parser computes raw file checksum, extracts rows into staging DTOs, computes normalized checksums, and records parser errors without raw payload leakage.
5. Deterministic validators classify rows as accepted-to-staging, rejected, quarantined, or mapping-required.
6. V2-025/V2-035/V2-036 consume only staging ids and lineage summaries, not raw files.

### Marg Product Export Certification

1. Integrations specialist creates an adapter certification request for `marg_file_export`.
2. A tenant or test company supplies sanitized Product Export and, if needed, A/c Inventory Export files.
3. V2-033 fixture tests validate headers/field positions, MRP/rate/batch options, quantity parsing, encoding, duplicate item identity, and safe errors.
4. Adapter certification is marked `certified_for_tenant` or `certified_global_dialect` only after fixture coverage passes.
5. Production rollout is allowed only for matching export signatures and tenant evidence.

### InfoShoppe Evidence-Gated Adapter

1. Operator declares `infoshoppe_file_export`.
2. If no certified dialect matches, V2-033 accepts a sample only into `certification_required` state.
3. No staging rows can be approved for production apply until integrations certifies the dialect with sanitized fixtures and field dictionary.
4. The absence of public official docs is recorded as a certification caveat.

### Write Attempt Blocked

1. Any caller attempts an ERP write operation or requests a generated file intended to mutate an ERP.
2. V2-033 returns `erp_import.writeback_forbidden`.
3. Audit/event evidence records caller, tenant, adapter, operation, request id, and reason.

## Functional Requirements

### Adapter Interface

Names are normative for implementation.

```ts
export type ErpAdapterId = string;
export type ErpSourceKey = string;
export type ErpDialectId = string;
export type ErpImportTransport = "manual_upload";

export interface ErpWritebackForbiddenRequest {
  tenantId: string;
  adapterId: ErpAdapterId;
  sourceKey: ErpSourceKey;
  attemptedOperation:
    | "voucher_push"
    | "ledger_mutation"
    | "stock_mutation"
    | "tdl_deploy"
    | "import_request"
    | "execute_request"
    | "generated_mutation_file"
    | "other_erp_mutation";
  requestId: string;
}

export interface ErpImportAdapter {
  readonly adapterId: ErpAdapterId;
  readonly sourceKey: ErpSourceKey;
  readonly supportedDialectIds: ErpDialectId[];
  detect(input: ErpImportSourceFile): Promise<ErpImportDetectionResult>;
  parse(input: ErpImportParseRequest): Promise<ErpImportParseResult>;
  validate(rows: ErpImportStagingRow[]): Promise<ErpImportValidationSummary>;
  capabilities(): ErpImportAdapterCapabilities;
  writeback(request: ErpWritebackForbiddenRequest): Promise<never>;
}
```

`adapterId`, `sourceKey`, and `dialectId` are not hard-coded enums in V2-033. They are validated against the V2-032 source registry and the V2-033 certification records active for the tenant, environment, transport, parser version, validator version, and fixture bundle. Seed Tally/Marg/InfoShoppe ids may exist as certification packets, but they are not platform primitives.

`writeback()` exists only as a forbidden method for static and runtime tests. Runtime callers must never receive a successful result from this method. Implementations must reject with `ErpImportWritebackForbiddenError`, which maps to HTTP 403 and the V2-050 problem envelope below:

```json
{
  "type": "https://api.zapna.example/problems/erp_import.writeback_forbidden",
  "code": "erp_import.writeback_forbidden",
  "title": "ERP writeback is forbidden for this interface",
  "status": 403,
  "retryable": false,
  "request_id": "req_...",
  "tenant_id": "ten_...",
  "details": {
    "source_registry_entry_id": "src_reg_...",
    "adapter_id": "adapter_tally_file_export",
    "attempted_operation": "stock_mutation"
  }
}
```

Static tests must fail if an adapter exposes any method named `push*`, `write*`, `mutate*`, `execute*`, `importRequest`, `tdlDeploy`, or any generated file path whose declared purpose is ERP mutation. Runtime tests must call `writeback()` for every adapter and assert the rejection type, the HTTP 403 mapping, `retryable=false`, redacted audit payload, and `erp_import.writeback_blocked.v1` emission. Future writeback requires a new numbered spec and a named `erp_writeback_production_gate`; no writeback, Import request, Execute request, voucher push, TDL deploy, direct ERP mutation, or side-effecting operation can be enabled by V2-033 config.

### Adapter Capabilities

| Capability | Tally seed packet | Marg seed packet | InfoShoppe seed packet | Generic manual sheet |
|---|---|---|---|---|
| Manual upload parse | Required | Required | Certification required | Required |
| Catalog item identity | Required | Required | Certification required | Required |
| Product name | Required | Required | Certification required | Required |
| UOM/pack | Required or mapping-required | Required or mapping-required | Certification required | Required or mapping-required |
| MRP/selling price | Optional but validated when present | Optional but validated when present | Certification required | Optional but validated when present |
| HSN/GST | Optional but validated when present | Optional but validated when present | Certification required | Optional but validated when present |
| Barcode/GTIN | Optional | Optional | Certification required | Optional |
| Stock quantity | Optional stream; may be absent with `stock_unavailable_reason` | Optional stream; may be absent with `stock_unavailable_reason` | Certification required only when `source_stream_profile=catalog_price_inventory` | Optional stream |
| Batch/godown/location | Optional | Optional | Certification required | Optional |
| Live connection check | Forbidden in Phase 1 | Forbidden | Forbidden | Not applicable |
| ERP writeback | Forbidden | Forbidden | Forbidden | Forbidden |

### Source File Formats

| Adapter | Accepted extensions | Accepted MIME/content | Certification notes |
|---|---|---|---|
| Generic manual sheet | `.xlsx`, `.csv`, `.tsv` | Operator-maintained catalog sheet uploaded through V2-029 | First stable build source. Must match a registered field dictionary and sample fixture; does not require source-specific V2-033 adapter certification. |
| Tally | `.xlsx`, `.xls`, `.csv`, `.tsv`, `.txt`, `.xml`, `.json`, `.zip` containing one approved file type | TallyPrime export, XML export, JSON/JSONEX/native JSON export, Excel export, values-only ODBC-derived Excel/CSV export | Disabled/certification-required. XML, JSON/JSONEX/native JSON, and ODBC-derived snapshots are separate evidence families. XML must be parsed with external entities disabled. JSON fixtures must name the exact export/report envelope and product version. `.zip` cannot contain nested archives or executables. |
| Marg | `.xlsx`, `.xls`, `.csv`, `.txt`, `.mtf`, `.zip` containing one approved file type | Product Export or A/c Inventory Export evidence | Disabled/certification-required. Public docs do not define stable schemas; production requires tenant fixture certification. |
| InfoShoppe | `.xlsx`, `.xls`, `.csv`, `.txt`, `.zip` containing one approved file type | Tenant/vendor supplied export only | Disabled/certification-required. No public official docs located. Always starts as certification-required. |

Rejected sources:

- Password-protected files unless a one-time password handoff is approved, expires within 24 hours, and stores no password in logs or tables.
- Macros, executable content, nested archives, remote links, external workbook links, formulas that must be evaluated, or files that fail V2-029 scan.
- Any URL, host, DSN, ODBC connection string, API key, or endpoint submitted as a transport.
- Voucher-line, payment, customer, payroll, staff, or accounting-ledger files unless a future spec adds explicit scope.
- ODBC-derived workbooks that contain ODBC connections, refresh queries, DSNs, connection strings, macros, formulas, or live links. If ODBC-derived Tally evidence is later approved, it must be a values-only CSV/XLSX snapshot after all external data connections are broken.

Tally certification must not rely on an ambiguous generic `tally_json` fixture. Tally XML exports, values-only ODBC-derived Excel/CSV snapshots, TallyPrime JSON/JSONEX exports, and any native JSON fixture format must be certified as distinct dialect evidence with explicit fixture ids, export/report names, product version, parser paths, and oracle digests. A `tallyprime_json_export_v1` certification proves only the named JSON-family fixture shapes in its manifest; it does not certify every Tally JSON-like export format.

### File and Parser Resource Limits

These limits are normative for Phase 1 and are part of the acceptance test oracle for `erp_import.file_too_large`, `erp_import.archive_unsafe`, and parser resource exhaustion behavior.

| Limit | Value | Failure code |
|---|---:|---|
| Single uncompressed source file bytes | 50 MiB | `erp_import.file_too_large` |
| Zip compressed bytes | 25 MiB | `erp_import.file_too_large` |
| Zip expanded bytes | 100 MiB | `erp_import.archive_unsafe` |
| Zip expansion ratio | 10:1 maximum | `erp_import.archive_unsafe` |
| Files per archive | 1 approved data file plus optional manifest only | `erp_import.archive_unsafe` |
| Nested archive depth | 0 | `erp_import.archive_unsafe` |
| Workbook sheets parsed | 10 maximum; configured dictionary selects sheets | `erp_import.file_too_large` |
| Workbook rows parsed per source | 50,000 maximum | `erp_import.file_too_large` |
| Workbook cells inspected per source | 1,000,000 maximum | `erp_import.file_too_large` |
| CSV/TSV/TXT rows parsed | 50,000 maximum | `erp_import.file_too_large` |
| XML elements inspected | 2,000,000 maximum | `erp_import.file_too_large` |
| JSON nodes inspected | 2,000,000 maximum | `erp_import.file_too_large` |
| Parser wall-clock per batch | 300 seconds hard timeout | `erp_import.row_parse_failed` for partial row failures or file-level `parse_failed` |
| Worker memory target | 512 MiB soft cap per parse worker | worker cancels current batch and records `parse_failed` |

The parser must enforce limits before staging writes where possible. If a streaming parser discovers a limit after rows have been buffered, the current parser run is marked `parse_failed`, buffered rows are discarded by `parser_run_id`, and no downstream handoff is allowed.

### Normative Parser Dialect Contracts

Every supported dialect must have a versioned `field_dictionary_version`, deterministic detection signature, canonicalization algorithm, certification fixture manifest, expected normalized DTO oracle, expected error oracle, and digest oracle. A dialect is not production-certified until all required fixture oracle fields contain actual SHA-256 values and signed certification evidence. Placeholder, empty, or wildcard digest values are certification failures.

#### Common Canonicalization Rules

The following rules apply before dialect-specific mapping:

- Decode using declared BOM when present; otherwise try UTF-8, UTF-16LE, UTF-16BE, Windows-1252, then ISO-8859-1. Unsupported or lossy decoding fails with `erp_import.encoding_unsupported`.
- Normalize text to Unicode NFC, trim leading/trailing whitespace, collapse internal ASCII whitespace to one space, preserve non-English item text, and remove control characters except tab/newline during CSV parsing.
- Treat empty strings, `-`, `--`, `N/A`, `NA`, `null`, and blank cells as absent unless the field dictionary marks the value as meaningful.
- Parse money as decimal text into integer paise using base-10 arithmetic. More than two decimal places, currency symbols that cannot be stripped safely, or negative prices fail with `erp_import.money_invalid`.
- Parse quantities as decimal text into signed milliunits. Invalid text fails with `erp_import.quantity_invalid`; missing optional stock remains absent and never becomes zero.
- Canonical source row serialization is a JSON object with sorted keys, canonical string values, omitted absent fields, and no raw unrecognized columns. `row_raw_digest` is SHA-256 of that canonical source row serialization.
- Canonical staging DTO serialization is JSON with sorted keys, schemaVersion `1`, canonical field order independent of input order, and no volatile timestamps except `adapterObservedAt` rounded to the parser-run timestamp. `row_normalized_digest` is SHA-256 of that serialization.

#### Common Staging Field Dictionary

| Canonical DTO field | Required for accepted row | Validation and aliases |
|---|---|---|
| `erpItemCode` | Yes, unless certified fallback key is used | Aliases: item code, stock item, product code, item no, SKU, barcode fallback. Trimmed; max 128 chars. |
| `itemName` | Yes | Aliases: item name, stock item name, product name, description. Trimmed; 1 to 256 chars; PII patterns reject. |
| `aliases` | No | Aliases, alternate names, print name. Split only on certified delimiter. |
| `brandHint` | No | Brand, manufacturer, company. Raw company names are fingerprinted when they identify tenant/company rather than product brand. |
| `categoryHint` | No | Category, group, item group, stock group, department. |
| `baseUnit` | Required or mapping-required | Unit, UOM, base units, packing unit. Unknown values become `mapping_required`, not accepted. |
| `packSizeText` | No | Pack, packing, pack size, contents. Free text, max 128 chars. |
| `barcodeValues` | No | Barcode, EAN, GTIN, UPC. Multiple values split only by certified delimiter and validated when type is known. |
| `hsnCode` | No | HSN, HSN/SAC, commodity code. Numeric shape validation when present. |
| `gstRatePct` | No | GST, tax rate, IGST, output GST. Allowed percentage set is owned by tax/catalog rules; unresolved values quarantine. |
| `mrpPaise` | No | MRP, list price, retail price. Money rules apply. |
| `sellingPricePaise` | No | Sale rate, selling price, rate, price. Money rules apply. |
| `stockQuantityMilliunits` | No | Closing stock, stock, balance qty, available qty. Negative stock is evidence only and never checkout-available. |
| `stockUnit` | No | Stock UOM, stock unit. Must match or map to `baseUnit`. |
| `stockUnavailableReason` | Required when stock quantity is absent for a source profile that does not support inventory. Allowed Phase 1 values include `tally_agent_required`, `source_export_does_not_include_stock`, and `merchant_inventory_not_ready`. |
| `batchKey` | No | Batch, batch no, godown, location. Fingerprint if it can identify a tenant location. |
| `active` | No | Active, inactive, discontinued. Unknown values default absent, not active. |
| `sourceObservedAt` | No | Export timestamp, report date, as of date. Must parse to ISO-8601 date/time or remain absent. |

#### Dialect Field Dictionaries and Detection

| Dialect | Required detection signature | Required fields | Optional fields | Certification fixture ids |
|---|---|---|---|---|
| `tallyprime_excel_export_v1` | `.xlsx`/`.xls` workbook or CSV/TSV/TXT with a Tally stock-item export shape: at least two of `Name`/`Stock Item`, `Parent`/`Stock Group`, `Base Units`, `GST Applicable`, `HSN/SAC`, `Closing Balance`, `Standard Selling Price`, or `MRP`; no voucher/payment/customer/payroll markers. | `erpItemCode` from `Name` or certified item-code alias; `itemName`; `baseUnit` or `mapping_required`. | aliases, group/category, barcode, HSN/GST, MRP, selling price, stock quantity, godown/batch. | `tally_excel_minimal_accept`, `tally_excel_missing_identity`, `tally_excel_invalid_money`, `tally_excel_pii_reject`, `tally_excel_localized_headers` |
| `tallyprime_xml_export_v1` | XML root/envelope contains stock item master/report records and no Import/Execute request shape; parser sees stock-item paths certified in the dictionary. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | aliases, group/category, barcode, HSN/GST, MRP, selling price, stock quantity, godown/batch. | `tally_xml_minimal_accept`, `tally_xml_xxe_blocked`, `tally_xml_import_request_rejected`, `tally_xml_utf16_accept` |
| `tallyprime_json_export_v1` | JSON/JSONEX/native JSON fixture family explicitly named in the certification manifest contains Tally stock item export records with certified item-name and unit paths; no write/import/execute envelope. This dialect does not imply universal support for all Tally JSON-like exports. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | aliases, group/category, barcode, HSN/GST, MRP, selling price, stock quantity, godown/batch. | `tallyprime_native_json_stock_item_accept`, `tallyprime_jsonex_stock_item_schema_drift`, `tallyprime_native_json_invalid_quantity` |
| `tally_odbc_excel_export_v1` | Uploaded values-only Excel/CSV snapshot generated by tenant-side ODBC export after all external data connections are broken; must contain certification metadata proving Zapna did not open ODBC. Reject any workbook containing ODBC connections, refresh queries, DSNs, connection strings, macros, formulas, or live links. Header aliases are the same as Tally Excel plus ODBC column labels supplied in fixture manifest. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | aliases, group/category, barcode, HSN/GST, MRP, selling price, stock quantity, godown/batch. | `tally_odbc_excel_accept`, `tally_odbc_excel_type_coercion`, `tally_odbc_static_values_only`, `tally_odbc_no_connection_string` |
| `marg_product_export_v1` | `.xlsx`/`.xls`/CSV/TXT/`.mtf` product export shape with at least item code/name plus rate/MRP/packing/tax headers certified from tenant fixture; no account ledger/voucher-only shape. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | barcode, HSN/GST, MRP, sale rate, batch, stock quantity. | `marg_product_accept`, `marg_product_mtf_accept`, `marg_product_xls_legacy_accept`, `marg_product_missing_header`, `marg_product_rate_invalid` |
| `marg_ac_inventory_export_v1` | Marg A/c Inventory export with certified item identity and quantity/rate columns; account-only, voucher-only, customer, supplier, or ledger records are rejected. | `erpItemCode`, `itemName`, `stockQuantityMilliunits` or row is `mapping_required`. | base unit, rate, MRP, tax, batch/godown. | `marg_ac_inventory_accept`, `marg_ac_inventory_ledger_reject`, `marg_ac_inventory_negative_stock` |
| `infoshoppe_tenant_certified_v1` | No global signature is allowed. Tenant/vendor fixture manifest must provide exact header aliases, sheet names, export path, and row oracles before any production parse. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | Determined only by tenant certification manifest. | `infoshoppe_tenant_accept` and `infoshoppe_tenant_schema_drift` once tenant evidence exists |
| `generic_csv_catalog_v1` | CSV/TSV with exact canonical headers or tenant-registered aliases for `erpItemCode`, `itemName`, and `baseUnit`; no formulas or hidden workbook features. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | all common staging fields. | `generic_csv_accept`, `generic_csv_missing_required`, `generic_csv_duplicate_code` |
| `generic_xlsx_catalog_v1` | `.xlsx` with a visible sheet selected by manifest and exact canonical headers or tenant-registered aliases for `erpItemCode`, `itemName`, and `baseUnit`; formulas are rejected. | `erpItemCode`, `itemName`, `baseUnit` or `mapping_required`. | all common staging fields. | `generic_xlsx_accept`, `generic_xlsx_formula_reject`, `generic_xlsx_hidden_sheet_ignore` |

#### Certification Fixture Manifest Schema

Every adapter certification request must include a manifest matching this schema. The manifest is the exact parser oracle; certification fails if any expected row, expected error, digest, count, or parser version differs from the actual run.

```json
{
  "schema_version": 1,
  "source_registry_entry_id": "src_reg_...",
  "source_key": "tally_file_export",
  "adapter_id": "adapter_tally_file_export",
  "dialect_id": "tallyprime_excel_export_v1",
  "field_dictionary_version": "tallyprime_excel_export_v1.1",
  "fixture_id": "tally_excel_minimal_accept",
  "fixture_source": {
    "vendor": "Tally",
    "product_version": "tenant_supplied_or_sanitized",
    "export_menu_path": "tenant supplied evidence",
    "capture_date": "2026-06-13",
    "scrub_status": "sanitized_no_customer_person_data",
    "raw_sha256": "sha256:<64 lowercase hex>",
    "normalized_file_sha256": "sha256:<64 lowercase hex>",
    "byte_size": 0,
    "row_count": 0
  },
  "expected_detection": {
    "matched": true,
    "confidence": "certified_signature",
    "dialect_id": "tallyprime_excel_export_v1",
    "detected_mime": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
  },
  "expected_rows": [
    {
      "source_row_ref": "Sheet1!2",
      "validationStatus": "accepted_to_staging",
      "dto": {
        "schemaVersion": 1,
        "sourceRegistryEntryId": "src_reg_...",
        "adapterId": "adapter_tally_file_export",
        "dialectId": "tallyprime_excel_export_v1",
        "erpItemCode": "fixture_item_code",
        "itemName": "fixture_item_name",
        "aliases": [],
        "barcodeValues": [],
        "baseUnit": "pcs",
        "adapterObservedAt": "fixture_parser_run_timestamp"
      },
      "row_raw_digest": "sha256:<64 lowercase hex>",
      "row_normalized_digest": "sha256:<64 lowercase hex>"
    }
  ],
  "expected_errors": [
    {
      "source_row_ref": "Sheet1!3",
      "code": "erp_import.money_invalid",
      "field": "mrpPaise",
      "row_digest": "sha256:<64 lowercase hex>"
    }
  ],
  "expected_summary": {
    "accepted_count": 1,
    "mapping_required_count": 0,
    "rejected_count": 1,
    "quarantined_count": 0
  }
}
```

`fixture_item_code`, `fixture_item_name`, and zero counts above are schema examples only and cannot be used as production certification values. Production certification evidence must contain real sanitized fixture values and real digests. Tally, Marg, and InfoShoppe remain disabled/certification-required until tenant/vendor evidence supplies this manifest and V2-032 approves the source registry entry for rollout. ODBC-derived Tally evidence remains blocked for production until the BLOCKED DECISION for ODBC-derived exports is resolved; if approved, the fixture must prove values-only static files with no retained external data connections.

### Checksums and Import Lineage

Every parse run records:

- `raw_sha256`: SHA-256 of exact uploaded bytes.
- `normalized_file_sha256`: SHA-256 of canonicalized parse input after safe decoding and workbook sheet extraction.
- `parser_fingerprint`: adapter key, dialect, parser version, validator version, field dictionary version, and dependency versions.
- `row_source_ref`: sheet name/hash, row number, XML path, JSON pointer, or CSV line number.
- `row_raw_digest`: SHA-256 of normalized source row.
- `row_normalized_digest`: SHA-256 of normalized DTO row.
- `staging_ref_set_hash`: SHA-256 of the canonical JSON array of sorted tenant-scoped staging refs exposed by the internal handoff. Raw `staging_ref_set` stays internal-service only; analytics/events/support use this hash plus counts and safe lineage summary.
- `import_lineage_id`: stable link across source file, import batch, staging row, mapping profile, validation result, review decision, and downstream apply/reconciliation ids.

Lineage is immutable. Reparse creates a new parser run linked to the same source file.

### Staging DTOs

```ts
export interface ErpImportCatalogStagingRow {
  schemaVersion: 1;
  tenantId: string;
  outletId?: string;
  sourceRegistryEntryId: string;
  sourceKey: ErpSourceKey;
  adapterId: ErpAdapterId;
  dialectId: ErpDialectId;
  importBatchId: string;
  importLineageId: string;
  sourceFileId: string;
  sourceRowRef: string;
  sourceCompanyFingerprint?: string;
  sourceLocationFingerprint?: string;
  erpItemCode: string;
  itemName: string;
  aliases: string[];
  brandHint?: string;
  categoryHint?: string;
  baseUnit?: string;
  packSizeText?: string;
  barcodeValues: string[];
  hsnCode?: string;
  gstRatePct?: string;
  mrpPaise?: string;
  sellingPricePaise?: string;
  stockQuantityMilliunits?: string;
  stockUnit?: string;
  batchKey?: string;
  active?: boolean;
  sourceObservedAt?: string;
  adapterObservedAt: string;
  rawDigest: string;
  normalizedDigest: string;
  validationStatus: "accepted_to_staging" | "mapping_required" | "rejected" | "quarantined";
}
```

Staging rows are not customer-visible and are not checkout authority.

### Parser Errors

| Code | Retryable | Meaning |
|---|---|---|
| `erp_import.upload_not_finalized` | true | Upload is not scan-clean/finalized in V2-029. |
| `erp_import.file_too_large` | false | File exceeds configured adapter limit. |
| `erp_import.file_type_unsupported` | false | Extension/MIME/content signature is not allowed. |
| `erp_import.archive_unsafe` | false | Archive contains nested archive, executable, path traversal, or too many files. |
| `erp_import.checksum_mismatch` | false | Stored upload checksum differs from parser input checksum. |
| `erp_import.encoding_unsupported` | false | Parser cannot safely decode content. |
| `erp_import.schema_unrecognized` | false | Headers/XML/JSON shape do not match a certified dialect. |
| `erp_import.required_header_missing` | false | Required field/header is missing. |
| `erp_import.row_parse_failed` | false | Row cannot be parsed into source DTO. |
| `erp_import.money_invalid` | false | Price/MRP cannot be converted to integer paise without loss. |
| `erp_import.quantity_invalid` | false | Quantity cannot be converted to signed milliunits. |
| `erp_import.tax_invalid` | false | GST/HSN/tax class fails deterministic validation. |
| `erp_import.uom_unmapped` | false | Unit or pack cannot be deterministically mapped. |
| `erp_import.duplicate_source_item` | false | Duplicate ERP item identity conflicts within file/batch. |
| `erp_import.pii_detected` | false | Raw row appears to contain disallowed personal data. |
| `erp_import.certification_required` | false | Adapter/dialect lacks certification for this source shape. |
| `erp_import.writeback_forbidden` | false | Caller attempted an ERP writeback or mutation. |

Errors expose safe row refs, digest ids, field names, and reason codes only.

### Deterministic Validators

Validators must be pure functions over normalized row, field dictionary, tenant mapping, and validator version. They must not call AI providers or live ERP systems.

Required validators:

- Required item identity: non-empty ERP item code or certified fallback key.
- Product name: non-empty, length-bounded, no disallowed PII pattern.
- Barcode/GTIN: numeric format and check-digit validation where type is known.
- HSN/GST: valid shape and allowed GST percentage when present; legal/tax unresolved cases quarantine.
- Money: decimal parse to integer paise, no floating point, no negative MRP/selling price, selling price cannot exceed MRP unless an approved V2-024 exception applies.
- Quantity: decimal parse to signed milliunits; invalid does not become zero.
- UOM/pack: accepted known unit or `mapping_required`.
- Restricted/cold-chain category signals: quarantine unless owning specs allow.
- Duplicate keys: same adapter/source/company/item code must resolve deterministically.
- PII scrub: phone, email, Aadhaar-like, UPI, address-like, payroll, and customer fields block or redact per V2-052.

### Tenant Mapping

| Entity | Required fields | Constraints |
|---|---|---|
| `erp_import_connection` | `id`, `tenant_id`, `source_registry_entry_id`, `source_key`, `adapter_id`, `declared_erp_name`, `transport_type`, `status`, `created_by_actor_id`, `created_at`, `updated_at`, `disabled_at` | `transport_type = manual_upload` in Phase 1. The V2-032 registry entry defines whether uniqueness is per tenant, outlet, source, or adapter; default is one active connection per `(tenant_id, source_registry_entry_id)`. |
| `erp_import_tenant_mapping` | `id`, `tenant_id`, `connection_id`, `default_outlet_id`, `source_company_fingerprint`, `source_location_fingerprint`, `field_dictionary_version`, `mapping_profile_id`, `mapping_profile_version`, `status` | Raw company/location names are not logged. Mapping profile may be null only for static certified dialects. |
| `erp_import_source_file` | `id`, `tenant_id`, `connection_id`, `upload_id`, `source_registry_entry_id`, `source_key`, `adapter_id`, `dialect_id`, `raw_sha256`, `detected_mime`, `byte_size`, `certification_status`, `uploaded_by_actor_id`, `created_at` | One source file per V2-029 upload id; immutable after parse starts. `source_key` must match the V2-032 entry referenced by `source_registry_entry_id`. Generic manual source rows may have nullable adapter/dialect hints until detection derives the generic adapter and field-dictionary dialect. |
| `erp_import_batch` | `id`, `tenant_id`, `connection_id`, `source_file_id`, `status`, `parser_version`, `validator_version`, `row_count`, `accepted_count`, `rejected_count`, `quarantined_count`, `started_at`, `finished_at` | Reparse creates a new batch. |
| `erp_import_staging_row` | `id`, `tenant_id`, `batch_id`, `import_lineage_id`, `source_row_ref`, `row_raw_digest`, `row_normalized_digest`, `payload_json`, `validation_status` | RLS enforced. Payload contains normalized catalog/price evidence and optional stock evidence. For catalog/price-only Tally rows, payload must carry `stockUnavailableReason` instead of inventing zero stock. |
| `erp_import_parser_error` | `id`, `tenant_id`, `batch_id`, `staging_row_id`, `source_row_ref`, `code`, `field`, `safe_message`, `row_digest`, `created_at` | No raw row payload. |
| `erp_import_adapter_certification` | `id`, `source_registry_entry_id`, `source_key`, `adapter_id`, `dialect_id`, `certification_scope`, `fixture_bundle_hash`, `parser_version`, `validator_version`, `certified_by_actor_id`, `certified_at`, `expires_at`, `revoked_at`, `revocation_reason_code`, `status` | `certification_scope` is `global_dialect`, `tenant_dialect`, or `sample_only`. Certification cannot create or mutate V2-032 registry ownership fields, and `source_key` must match the V2-032 entry referenced by `source_registry_entry_id`. |

## Non-Functional Requirements

- Parser p95 runtime must be <= 120 seconds for 50,000-row CSV/XLSX fixtures in staging volume tests, excluding upload scan time.
- Parser memory usage must be bounded by streaming/chunking for CSV/XML/JSON and sheet-window processing for workbooks.
- Every worker processes one tenant per unit and clears tenant context after completion.
- No metric label may include tenant id, item name, company name, GSTIN, phone, email, address, raw file path, upload URL, or source row value.
- Parser output must be deterministic: same source bytes, adapter, dialect, parser version, validator version, and field dictionary produce identical staging rows and digests.
- Feature flag backend outage fails closed to no new parse starts.
- Raw source files remain in V2-029 storage; V2-033 tables store references, hashes, and normalized safe rows only.

## Domain Invariants

- File/manual export is the only Phase 1 transport.
- External ERP/POS data is source evidence, not live authority.
- Zapna canonical backend remains online commerce authority after approved import.
- No V2-033 output is customer-visible until downstream import/review/apply gates pass.
- Unknown, unavailable, stale, failed, invalid, negative, or unreviewed stock is not checkout-available. For Tally manual-upload profiles, unavailable stock with an approved `stock_unavailable_reason` is a valid import state and must not block catalog/price parsing or downstream review.
- A parser error cannot be suppressed by a feature flag.
- A certified adapter can lose certification if fixture drift, tenant evidence drift, or parser regression appears.
- Direct public ERP access and writeback are security invariants, not rollout choices.

## Data Model

The Tenant Mapping section defines the core tables. Implementation may merge physical tables with V2-025 import tables only if these invariants remain explicit:

- immutable source file identity and raw checksum
- immutable parser run and parser version
- immutable row digest and source row reference
- tenant-scoped RLS on all rows
- certification scope and expiry
- separate parser errors from downstream moderation/review errors
- no raw secrets and no raw file bytes in V2-033 tables

Indexes:

- Unique `erp_import_source_file(upload_id)`.
- Unique active `erp_import_connection(tenant_id, source_registry_entry_id)` unless the V2-032 registry entry defines a narrower tenant/outlet/source uniqueness rule.
- Unique `erp_import_staging_row(tenant_id, batch_id, source_row_ref, row_normalized_digest)`.
- Lookup `erp_import_parser_error(tenant_id, batch_id, code)`.
- Lookup `erp_import_adapter_certification(source_registry_entry_id, adapter_id, dialect_id, status, expires_at)`.

### Source of Truth and Read/Write Paths

| Data | Source of truth | V2-033 read path | V2-033 write path | Downstream visibility |
|---|---|---|---|---|
| Raw uploaded bytes | V2-029 upload service | Signed internal download handle after ownership, finalization, checksum, and scan-clean checks | None; V2-033 never stores raw bytes | Never exposed by V2-033 APIs |
| Upload ownership/status | V2-029 | `upload_id` lookup by tenant and status | None | Safe status summary only |
| Adapter connection | V2-033 | Operator/admin APIs with tenant RLS | `POST /connections`, disable-only updates | Operator/admin support views |
| Source file reference and raw checksum | V2-033 | Operator/admin APIs and worker jobs | `POST /source-files`; immutable after parse start | Safe ids, checksum prefixes, and status only |
| Parser run, staging rows, parser errors | V2-033 | Operator/admin APIs, internal parse worker, downstream handoff by id | Parse worker appends by `parser_run_id`; no in-place row mutation | Staging refs and safe summaries only |
| Canonical catalog/listing/inventory | V2-024/V2-025 | V2-033 does not read canonical apply state except validation contracts | None | V2-025 consumes staging ids only after its approval gates |
| Mapping proposals/profiles | V2-035 | Optional scrubbed handoff by staging id | None in V2-033 | V2-035 owns AI/model behavior and approvals |
| Reconciliation/sync reports | V2-036 | None in Phase 1 | None | V2-036 consumes approved baselines later |
| Audit logs | V2-052 audit system | Audit lookup by request id/case id | V2-033 emits audit events for every state-changing action and support read | Support/admin only with case gating |

All V2-033 state-changing writes must carry `tenant_id`, `actor_id` or service identity, `request_id`, a header-derived safe idempotency audit reference (`idempotency_record_scope` plus `idempotency_key_hash` or `idempotency_record_ref_hash`), previous state, new state, reason, and audit event id. All mutating HTTP routes require the `Idempotency-Key` header and use the shared `idempotency_record` primary key `(tenant_id, scope, key)` as the only replay/hash/response authority; request payloads and audit events must not carry raw idempotency keys. Unique upload/provenance constraints such as `erp_import_source_file(upload_id)` remain separate from idempotency and must not replace `idempotency_record`. Feature flags can block new writes, but cannot bypass RLS, upload finalization, checksum verification, certification checks, audit, or writeback denial.

V2-033 owns parsing and staging for every source that carries `adapter_id`, `dialect_id`, or `adapter_certification_id`. Downstream V2-025/V2-035/V2-036 paths receive `source_file_id`, `batch_id`, staging refs, and lineage summaries from V2-033 internal APIs and event-safe notifications; they must not re-parse raw V2-029 uploads or fork parser ownership. Raw `staging_ref_set` values are exposed only through the tenant-scoped internal handoff response below. Events, analytics, support exports, metrics, and dashboards may carry only `staging_ref_set_hash`, counts, and safe lineage summaries.

## API Contract

All client-visible APIs are operator/admin control-plane APIs. Internal parse APIs are service-only. No customer API is introduced. All schemas below are normative JSON-schema fragments for OpenAPI publication under V2-050. Unknown request fields are rejected with `erp_import.schema_unrecognized`.

Protected state-changing routes must consume V2-026 through the shared guard instead of local step-up checks. For every protected V2-033 route, V2-004 route metadata and the OpenAPI artifact must declare `x-zapna-protected-action`, `x-zapna-action-key`, `x-zapna-capability`, `x-zapna-target-binding`, `x-zapna-tenant-binding`, `x-zapna-step-up-required`, and `x-zapna-two-person-policy` where applicable. Go backend handlers must consume generated Go or language-neutral protected-action artifacts; UI/web/Expo surfaces keep generated TypeScript client constants. The oasdiff plus Spectral route-diff/route-drift gates must fail when a protected route lacks a matching V2-026 `auth_step_up_action` registry row, required generated server/client artifact, route pattern, denial/audit fixture, or target/tenant binding fixture.

### API Ownership, Authz, and Idempotency

| Method | Path | Producer/owner | Consumer | Required capability | Idempotency scope | Primary errors |
|---|---|---|---|---|---|---|
| POST | `/v1/operator/erp-imports/connections` | V2-033 integrations API | Tenant owner/operator UI | `erp_import.connection.write` | `scope=erp_import.connection.create`, `Idempotency-Key`, tenant, actor, source registry entry, adapter for 24h | `erp_import.file_type_unsupported`, `authz.forbidden`, `idempotency.key_reuse` |
| POST | `/v1/operator/erp-imports/source-files` | V2-033 integrations API | Tenant owner/operator UI, detection worker | `erp_import.source_file.write` | `scope=erp_import.source_file.register`, `Idempotency-Key`, tenant, upload, connection for 24h | `erp_import.upload_not_finalized`, `erp_import.checksum_mismatch`, `erp_import.file_too_large`, `idempotency.key_reuse` |
| POST | `/v1/operator/erp-imports/batches/{source_file_id}/parse` | V2-033 integrations API | Tenant owner/operator UI, parse worker | `erp_import.batch.parse` | `scope=erp_import.batch.parse`, `Idempotency-Key`, tenant, source file, parser, validator for 24h | `erp_import.certification_required`, `erp_import.schema_unrecognized`, `idempotency.key_reuse` |
| GET | `/v1/operator/erp-imports/batches/{batch_id}` | V2-033 integrations API | Tenant owner/operator/support case UI | `erp_import.batch.read` | none | `authz.not_found_or_forbidden` |
| GET | `/v1/operator/erp-imports/batches/{batch_id}/errors` | V2-033 integrations API | Tenant owner/operator/support case UI | `erp_import.error.read` | cursor token from response | `authz.not_found_or_forbidden`, `pagination.cursor_invalid` |
| POST | `/v1/admin/erp-import-adapters/certifications` | V2-033 admin API | Integrations/security admin | `erp_import.adapter.certify` | `scope=erp_import.adapter.certify`, `Idempotency-Key`, source registry entry, adapter, dialect, fixture bundle, parser, validator | `erp_import.certification_required`, `approval.two_person_required`, `idempotency.key_reuse` |
| POST | `/v1/admin/erp-import-adapters/certifications/{certification_id}/revoke` | V2-033 admin API | Integrations/security admin | `erp_import.adapter.certify` | `scope=erp_import.adapter.certification_revoke`, `Idempotency-Key`, certification, source registry entry, adapter, dialect, reason | `authz.not_found_or_forbidden`, `approval.two_person_required`, `idempotency.key_reuse` |
| POST | `/v1/internal/erp-import-adapter/parse` | V2-033 internal API | Parse worker only | service identity `erp_import.parse_worker` | `scope=erp_import.internal_parse`, service `Idempotency-Key`, tenant, source file, parser run | same parser errors plus `worker.lease_lost`, `idempotency.key_reuse` |
| GET | `/v1/internal/erp-import-adapter/batches/{batch_id}/staging-handoff` | V2-033 internal API | V2-025/V2-035/V2-036 service clients only | service identity `erp_import.downstream_reader` plus tenant scope | none; tenant, service identity, and purpose are audited | `authz.not_found_or_forbidden`, `erp_import.downstream_blocked` |

Idempotent POST replay returns the original status code and response body when the same `(tenant_id, scope, key)` resolves to the same server canonical `request_hash` in the shared `idempotency_record`. If that key is reused with a different server canonical `request_hash`, return the V2-004 HTTP 409 problem code `idempotency.key_reuse`; V2-033 must not emit BYO-specific HTTP idempotency conflict codes. Idempotency records contain `request_hash`, response hash, status code, created_at, expires_at, and safe actor/tenant ids only. Payloads that include both `source_registry_entry_id` and `source_key` must validate the immutable V2-032 PK-to-natural-key mapping before idempotency side effects are committed.

### V2-026 Protected-Action Registry Rows

These protected-action rows are required before the corresponding routes merge. Initial rows may stay `enabled=false` or `enforcement_mode=shadow` for local build-start, but production execution requires V2-026 enforce mode and the shared guard.

| Protected action | Action key | Route pattern | Capability | Target binding | Tenant binding | Step-up and approval policy | Required coverage |
|---|---|---|---|---|---|---|---|
| Create import connection | `erp_import_connection_create` | `POST /v1/operator/erp-imports/connections` | `erp_import.connection.write` | `tenant` plus `source_registry_entry_id` in target hash | Route/session tenant must match connection tenant and registry rollout scope | Owner/operator step-up; no two-person unless security policy marks source credential-adjacent | Generated constant, V2-004 route metadata, missing-token denial, target mismatch denial, tenant mismatch denial, audit event, route-diff fixture. |
| Start parse | `erp_import_batch_parse_start` | `POST /v1/operator/erp-imports/batches/{source_file_id}/parse` | `erp_import.batch.parse` | `resource` = tenant-scoped `source_file_id`/batch candidate | Tenant loaded from source file before token consume | Human callers require step-up; import worker uses service identity and cannot mint user proof | Generated constant, target/source-file binding fixture, tenant binding fixture, certification-required denial, audit event, oasdiff/Spectral route-diff fixture. |
| Certify adapter dialect | `erp_import_adapter_certify` | `POST /v1/admin/erp-import-adapters/certifications` | `erp_import.adapter.certify` | `resource` = `source_registry_entry_id + adapter_id + dialect_id + certification_scope` | Required for `tenant_dialect`; global scope requires platform case/reason and no tenant RLS bypass | Staff strong proof; two-person required for global certification | Generated constant, two-person fixture, same-actor denial, route metadata, registry row, audit event, denial coverage. |
| Revoke adapter certification | `erp_import_adapter_certification_revoke` | `POST /v1/admin/erp-import-adapters/certifications/{certification_id}/revoke` | `erp_import.adapter.certify` | `resource` = `certification_id` plus registry/adapter/dialect hash | Tenant loaded for tenant-scoped certification; global revoke requires platform case/reason | Staff strong proof; two-person unless emergency revoke policy explicitly allows immediate disable with post-incident review | Generated constant, certification target binding fixture, affected-batch containment audit, denial coverage, V2-004 metadata, route-diff fixture. |

### Common Problem Envelope

All errors use this V2-050 problem envelope shape. `safe_context` must not contain raw row values, file paths, company names, person data, credentials, upload URLs, or item descriptions.

```json
{
  "type": "https://api.zapna.example/problems/erp_import.schema_unrecognized",
  "code": "erp_import.schema_unrecognized",
  "title": "Schema unrecognized",
  "status": 422,
  "retryable": false,
  "request_id": "req_...",
  "tenant_id": "ten_...",
  "safe_context": {
    "source_file_id": "esf_...",
    "batch_id": "eib_...",
    "source_registry_entry_id": "src_reg_...",
    "adapter_id": "adapter_...",
    "dialect_id": "dialect_...",
    "field": "itemName",
    "source_row_ref": "Sheet1!2",
    "row_digest_prefix": "ab12cd34"
  }
}
```

### Request and Response Schemas

`POST /v1/operator/erp-imports/connections` request:

Required headers: `Idempotency-Key`.

```json
{
  "type": "object",
  "required": ["source_registry_entry_id", "source_key", "adapter_id", "declared_erp_name", "transport_type", "reason"],
  "additionalProperties": false,
  "properties": {
    "source_registry_entry_id": {"type": "string"},
    "source_key": {"type": "string", "minLength": 1, "maxLength": 80},
    "adapter_id": {"type": ["string", "null"], "minLength": 1, "maxLength": 120},
    "declared_erp_name": {"type": "string", "minLength": 1, "maxLength": 80},
    "transport_type": {"const": "manual_upload"},
    "default_outlet_id": {"type": "string", "maxLength": 80},
    "reason": {"type": "string", "minLength": 8, "maxLength": 256}
  }
}
```

Response:

```json
{
  "type": "object",
  "required": ["connection_id", "tenant_id", "source_registry_entry_id", "source_key", "adapter_id", "transport_type", "status", "created_at"],
  "additionalProperties": false,
  "properties": {
    "connection_id": {"type": "string"},
    "tenant_id": {"type": "string"},
    "source_registry_entry_id": {"type": "string"},
    "source_key": {"type": "string"},
    "adapter_id": {"type": "string"},
    "transport_type": {"const": "manual_upload"},
    "status": {"enum": ["active", "disabled"]},
    "created_at": {"type": "string", "format": "date-time"}
  }
}
```

`POST /v1/operator/erp-imports/source-files` request:

Required headers: `Idempotency-Key`.

```json
{
  "type": "object",
  "required": ["connection_id", "upload_id", "declared_dialect_id", "expected_upload_sha256", "reason"],
  "additionalProperties": false,
  "properties": {
    "connection_id": {"type": "string"},
    "upload_id": {"type": "string"},
    "declared_dialect_id": {"type": ["string", "null"]},
    "expected_upload_sha256": {"type": "string", "pattern": "^sha256:[0-9a-f]{64}$"},
    "reason": {"type": "string", "minLength": 8, "maxLength": 256}
  }
}
```

Response:

```json
{
  "type": "object",
  "required": ["source_file_id", "upload_id", "source_registry_entry_id", "source_key", "adapter_id", "declared_dialect_id", "raw_sha256", "status", "detection_status"],
  "additionalProperties": false,
  "properties": {
    "source_file_id": {"type": "string"},
    "upload_id": {"type": "string"},
    "source_registry_entry_id": {"type": "string"},
    "source_key": {"type": "string"},
    "adapter_id": {"type": "string"},
    "declared_dialect_id": {"type": ["string", "null"]},
    "raw_sha256": {"type": "string", "pattern": "^sha256:[0-9a-f]{64}$"},
    "status": {"enum": ["uploaded_pending_scan", "scan_clean", "detecting", "detected", "certification_required", "detect_failed"]},
    "detection_status": {"enum": ["not_started", "matched", "certification_required", "failed"]}
  }
}
```

`POST /v1/operator/erp-imports/batches/{source_file_id}/parse` request:

Required headers: `Idempotency-Key`.

```json
{
  "type": "object",
  "required": ["parser_version", "validator_version", "field_dictionary_version", "expected_source_file_version", "reason"],
  "additionalProperties": false,
  "properties": {
    "parser_version": {"type": "string", "minLength": 1, "maxLength": 64},
    "validator_version": {"type": "string", "minLength": 1, "maxLength": 64},
    "field_dictionary_version": {"type": "string", "minLength": 1, "maxLength": 96},
    "expected_source_file_version": {"type": "integer", "minimum": 1},
    "dry_run": {"type": "boolean", "default": false},
    "reason": {"type": "string", "minLength": 8, "maxLength": 256}
  }
}
```

Response:

```json
{
  "type": "object",
  "required": ["batch_id", "source_file_id", "parser_run_id", "status", "queued_at"],
  "additionalProperties": false,
  "properties": {
    "batch_id": {"type": "string"},
    "source_file_id": {"type": "string"},
    "parser_run_id": {"type": "string"},
    "status": {"enum": ["parse_queued", "parsing", "parsed", "parse_failed", "cancelled"]},
    "queued_at": {"type": "string", "format": "date-time"}
  }
}
```

`GET /v1/operator/erp-imports/batches/{batch_id}` response:

```json
{
  "type": "object",
  "required": ["batch_id", "source_file_id", "status", "counts", "parser_fingerprint", "safe_lineage_summary"],
  "additionalProperties": false,
  "properties": {
    "batch_id": {"type": "string"},
    "source_file_id": {"type": "string"},
    "status": {"type": "string"},
    "counts": {
      "type": "object",
      "required": ["accepted", "mapping_required", "rejected", "quarantined"],
      "properties": {
        "accepted": {"type": "integer", "minimum": 0},
        "mapping_required": {"type": "integer", "minimum": 0},
        "rejected": {"type": "integer", "minimum": 0},
        "quarantined": {"type": "integer", "minimum": 0}
      }
    },
    "parser_fingerprint": {"type": "string"},
    "safe_lineage_summary": {"type": "array", "items": {"type": "string"}}
  }
}
```

`GET /v1/internal/erp-import-adapter/batches/{batch_id}/staging-handoff` response:

This response is tenant-scoped and service-only. The caller must present a service identity, tenant context, purpose (`v2_025_import_apply`, `v2_035_mapping`, or `v2_036_reconciliation_baseline`), and audit reason. It is the only V2-033 contract that exposes raw `staging_ref_set`; operator APIs, support exports, events, metrics, and analytics receive only the hash, counts, and safe lineage summary.

```json
{
  "type": "object",
  "required": ["tenant_id", "batch_id", "source_file_id", "parser_run_id", "status", "staging_ref_set", "staging_ref_set_hash", "counts", "safe_lineage_summary"],
  "additionalProperties": false,
  "properties": {
    "tenant_id": {"type": "string"},
    "batch_id": {"type": "string"},
    "source_file_id": {"type": "string"},
    "parser_run_id": {"type": "string"},
    "status": {"const": "parsed"},
    "staging_ref_set": {
      "type": "array",
      "items": {"type": "string"},
      "description": "Tenant-scoped raw staging row refs for accepted and mapping-required rows only."
    },
    "staging_ref_set_hash": {"type": "string", "pattern": "^sha256:[0-9a-f]{64}$"},
    "counts": {
      "type": "object",
      "required": ["accepted", "mapping_required", "rejected", "quarantined"],
      "additionalProperties": false,
      "properties": {
        "accepted": {"type": "integer", "minimum": 0},
        "mapping_required": {"type": "integer", "minimum": 0},
        "rejected": {"type": "integer", "minimum": 0},
        "quarantined": {"type": "integer", "minimum": 0}
      }
    },
    "safe_lineage_summary": {"type": "array", "items": {"type": "string"}}
  }
}
```

`GET /v1/operator/erp-imports/batches/{batch_id}/errors` response:

```json
{
  "type": "object",
  "required": ["items", "next_cursor"],
  "additionalProperties": false,
  "properties": {
    "items": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["error_id", "code", "retryable", "source_row_ref", "field", "safe_message", "row_digest_prefix"],
        "properties": {
          "error_id": {"type": "string"},
          "code": {"type": "string"},
          "retryable": {"type": "boolean"},
          "source_row_ref": {"type": "string"},
          "field": {"type": "string"},
          "safe_message": {"type": "string"},
          "row_digest_prefix": {"type": "string", "pattern": "^[0-9a-f]{8,16}$"}
        }
      }
    },
    "next_cursor": {"type": ["string", "null"]}
  }
}
```

`POST /v1/admin/erp-import-adapters/certifications` request:

Required headers: `Idempotency-Key`.

```json
{
  "type": "object",
  "required": ["source_registry_entry_id", "source_key", "adapter_id", "dialect_id", "certification_scope", "fixture_manifest", "parser_version", "validator_version", "approver_actor_ids", "reason"],
  "additionalProperties": false,
  "properties": {
    "source_registry_entry_id": {"type": "string"},
    "source_key": {"type": "string"},
    "adapter_id": {"type": "string"},
    "dialect_id": {"type": "string"},
    "certification_scope": {"enum": ["global_dialect", "tenant_dialect", "sample_only"]},
    "tenant_id": {"type": "string"},
    "fixture_manifest": {"type": "object"},
    "parser_version": {"type": "string"},
    "validator_version": {"type": "string"},
    "approver_actor_ids": {"type": "array", "minItems": 1, "items": {"type": "string"}},
    "reason": {"type": "string", "minLength": 8, "maxLength": 256}
  }
}
```

Response:

```json
{
  "type": "object",
  "required": ["certification_id", "source_registry_entry_id", "source_key", "adapter_id", "dialect_id", "certification_scope", "fixture_bundle_hash", "status", "expires_at"],
  "additionalProperties": false,
  "properties": {
    "certification_id": {"type": "string"},
    "source_registry_entry_id": {"type": "string"},
    "source_key": {"type": "string"},
    "adapter_id": {"type": "string"},
    "dialect_id": {"type": "string"},
    "certification_scope": {"type": "string"},
    "fixture_bundle_hash": {"type": "string", "pattern": "^sha256:[0-9a-f]{64}$"},
    "status": {"enum": ["draft", "fixtures_attached", "test_running", "certified", "failed", "expired", "revoked"]},
    "expires_at": {"type": "string", "format": "date-time"}
  }
}
```

`POST /v1/internal/erp-import-adapter/parse` request:

Required headers: service-generated `Idempotency-Key`.

```json
{
  "type": "object",
  "required": ["source_file_id", "parser_run_id", "parser_version", "validator_version", "field_dictionary_version", "worker_lease_id"],
  "additionalProperties": false,
  "properties": {
    "source_file_id": {"type": "string"},
    "parser_run_id": {"type": "string"},
    "parser_version": {"type": "string"},
    "validator_version": {"type": "string"},
    "field_dictionary_version": {"type": "string"},
    "worker_lease_id": {"type": "string"}
  }
}
```

Response:

```json
{
  "type": "object",
  "required": ["batch_id", "parser_run_id", "status", "counts", "normalized_file_sha256"],
  "additionalProperties": false,
  "properties": {
    "batch_id": {"type": "string"},
    "parser_run_id": {"type": "string"},
    "status": {"enum": ["parsed", "parse_failed", "cancelled"]},
    "counts": {"type": "object"},
    "normalized_file_sha256": {"type": "string", "pattern": "^sha256:[0-9a-f]{64}$"}
  }
}
```

## State Machines

### Source File State

| State | Meaning | Allowed transitions |
|---|---|---|
| `uploaded_pending_scan` | V2-029 upload exists but is not finalized. | `scan_clean`, `scan_failed`, `discarded` |
| `scan_clean` | Upload can be parsed. | `detecting`, `discarded` |
| `detecting` | Adapter detection is running. | `detected`, `certification_required`, `detect_failed` |
| `detected` | Dialect matched. | `parse_queued`, `discarded` |
| `certification_required` | No certified dialect match. | `detected` after certification, `discarded` |
| `parse_queued` | Parser job queued. | `parsing`, `cancelled` |
| `parsing` | Parser job running. | `parsed`, `parse_failed` |
| `parsed` | Staging rows/errors created. | terminal for that parser run |
| `parse_failed` | Fatal file-level parse failure. | `parse_queued` with same source and new run |
| `scan_failed`, `detect_failed`, `cancelled`, `discarded` | Terminal or operator-managed stop states. | terminal |

### Adapter Certification State

| State | Meaning | Allowed transitions |
|---|---|---|
| `draft` | Certification request created. | `fixtures_attached`, `revoked` |
| `fixtures_attached` | Sanitized fixtures and metadata exist. | `test_running`, `revoked` |
| `test_running` | Certification suite executing. | `certified`, `failed`, `revoked` |
| `certified` | Dialect can be used in configured scope. | `expired`, `revoked`, `test_running` for renewal |
| `failed` | Certification suite failed. | `fixtures_attached`, `revoked` |
| `expired` | Time-limited certification elapsed. | `test_running`, `revoked` |
| `revoked` | Certification removed. | terminal |

### Parser Run Recovery State

Each parse request creates one immutable `parser_run_id`. Staging rows and parser errors are written with that `parser_run_id` into worker-owned buffers first, then committed by a single `finalize_parser_run` transaction.

| State | Entry condition | Recovery behavior | Exit |
|---|---|---|---|
| `lease_acquired` | Worker owns a time-bounded lease for `parser_run_id`. | If worker dies before first checkpoint, another worker may retry after lease expiry. | `normalizing` or `cancelled` |
| `normalizing` | Source stream opened and safe decoder selected. | Checkpoints record byte offset or row index only, not raw values. Retry resumes from last checkpoint when parser supports it; otherwise restarts from byte zero with same `parser_run_id`. | `buffering_rows`, `parse_failed`, or `cancelled` |
| `buffering_rows` | Rows/errors are being written to `erp_import_staging_row_buffer` and `erp_import_parser_error_buffer`. | Buffer rows are invisible to APIs and downstream handoff. On retry, stale buffers for the same `parser_run_id` are deleted before replay. | `finalizing`, `parse_failed`, or `cancelled` |
| `finalizing` | Worker holds DB transaction to move buffers into final tables and update batch counts. | If transaction commits, batch is `parsed`. If transaction aborts, no partial final rows are visible and retry returns to `buffering_rows`. | `parsed` or `parse_failed` |
| `parsed` | Final rows/errors and counts committed atomically. | Terminal. Later certification revoke can mark batch `downstream_blocked`, but cannot mutate parsed evidence. | terminal |
| `parse_failed` | Fatal file-level error, timeout, checksum mismatch, resource limit, or unrecoverable worker error. | Buffers are deleted, safe parser error summary is committed, downstream handoff remains blocked. | terminal for this run |
| `cancelled` | Operator cancellation, flag disabled before parsing starts, lease revoked, or emergency rollback. | Buffers are deleted, source file can be requeued only with a new parse request and audit reason. | terminal for this run |

### Retry, Flag, Certification, and Rollback Rules

| Scenario | Deterministic rule | Audit/event evidence |
|---|---|---|
| Worker crash before finalization | Retry up to 3 attempts with backoff 1m, 5m, 15m. After third failure, mark `parse_failed` and require a new parse request. | `erp_import.batch.parse_retry.v1`, then `erp_import.batch.parsed.v1` or `erp_import.batch.parse_failed.v1` |
| Partial staging writes | Final tables are append-only inside `finalize_parser_run`; visible partial rows are a release-blocking bug. Buffer cleanup must be idempotent by `parser_run_id`. | Audit includes buffer cleanup count and parser run id. |
| Feature flag outage | No new source registration, detection, parse, or certification starts. In-flight `normalizing` or `buffering_rows` runs continue only if `erp_import.enabled` was true at lease acquisition; next checkpoint rechecks emergency-stop flag. | `erp_import.batch.cancelled.v1` if emergency stop cancels. |
| Flag disabled mid-run | Non-emergency disable lets the current tenant unit finish; emergency disable cancels at next checkpoint and deletes buffers. All next runs are blocked. | Audit records flag version seen at lease acquisition and checkpoint. |
| Certification expires before parse starts | Parse request is rejected with `erp_import.certification_required`. | `erp_import.batch.parse_rejected.v1` |
| Certification revoked mid-run | Current run is cancelled at next checkpoint unless it is already in `finalizing`; finalized rows are marked `downstream_blocked` and require V2-025 re-approval before any handoff. | `erp_import.adapter.revoked.v1` and `erp_import.batch.downstream_blocked.v1` |
| Checksum mismatch | Batch moves to `parse_failed`; no staging rows are visible. | `erp_import.checksum_mismatch_total` and safe audit. |
| Rollback after parsed batch | Disable parse-start flags, revoke affected certification if parser-specific, mark affected batch ids `downstream_blocked`, notify V2-025/V2-035/V2-036 consumers, and preserve lineage evidence. | Incident id, owner, batch list, certification id, and rollback reason. |

Downstream affected-batch containment is mandatory whenever parser regression, fixture drift, unsafe event payload, PII leakage, or certification revoke is confirmed. Contained batches cannot be consumed by V2-025/V2-035/V2-036 until a new parser run with certified fixtures supersedes them.

## Background Jobs and Async Work

| Job | Trigger | Behavior |
|---|---|---|
| `erp_import_detect_source_file` | Source file create | Validates upload status, computes raw checksum, MIME/content signature, adapter hints, and dialect candidate. |
| `erp_import_parse_source_file` | Parse request | Streams file, normalizes rows, writes staging rows/errors, and records parser summary. |
| `erp_import_certification_suite` | Certification request | Replays fixture bundle through parser/validator tests and stores certification result. |
| `erp_import_source_retention_sweep` | V2-052/V2-029 retention schedule | Confirms source refs obey retention; never deletes lineage without retention policy. |

No job calls a live ERP, opens a merchant network connection, invokes AI, writes canonical catalog rows, or creates checkout/order/payment side effects.

## Permissions Matrix

| Action | Capability | Allowed actors | Denied actors | Step-up | Audit event |
|---|---|---|---|---|---|
| Create import connection | `erp_import.connection.write` | Tenant owner, delegated operator | Customer, picker, rider, support without case | Required for owner/operator | `erp_import.connection.changed.v1` |
| Register source upload | `erp_import.source_file.write` | Tenant owner, delegated operator | Cross-tenant actor, public user | Required | `erp_import.source_file.registered.v1` |
| Start parse | `erp_import.batch.parse` | Tenant owner, delegated operator, import worker | Support without tenant approval | Human callers require step-up | `erp_import.batch.parse_requested.v1` |
| View parse summary | `erp_import.batch.read` | Tenant owner, delegated operator, support with case | Cross-tenant actor | Support only | `erp_import.batch.viewed.v1` |
| View parser errors | `erp_import.error.read` | Tenant owner, delegated operator, support with case | Customer, picker, rider | Support only | `erp_import.errors.viewed.v1` |
| Certify adapter dialect | `erp_import.adapter.certify` | Integrations owner, security-approved specialist | Tenant staff, support | Required; two-person for global certification | `erp_import.adapter.certified.v1` |
| Revoke adapter certification | `erp_import.adapter.certify` | Integrations owner, security owner | Tenant staff | Required; two-person unless emergency revoke | `erp_import.adapter.revoked.v1` |
| Any ERP writeback | none | Nobody | Everybody, including system | Not available | `erp_import.writeback_blocked.v1` |

Every action in this matrix marked "Required" step-up and every two-person certification action must resolve to a V2-026 registry row above. The shared guard must deny missing `auth_step_up_action` rows, disabled rows, action-key mismatch, route-pattern mismatch, target mismatch, tenant mismatch, stale proof, missing generated Go/language-neutral handler artifacts, missing required TypeScript client constants, and missing audit writer before V2-033 business logic runs.

## Security and Privacy

- Direct public ERP access is forbidden.
- V2-033 accepts upload ids and file references only from V2-029; it never accepts raw file paths, URLs, DSNs, or endpoint config as transport.
- XML parsers disable external entities, DTD fetches, remote network access, and expansion bombs.
- Workbook parsers do not execute macros, external links, formulas, scripts, or embedded objects.
- Archives are extracted in a bounded sandbox with path traversal rejection and maximum file count/size limits.
- Raw source files are not copied into V2-033 tables.
- Logs, traces, metrics, events, and audit payloads exclude raw ERP rows, raw XML/JSON, raw company names, raw file paths, customer/person data, credentials, upload URLs, and full item descriptions.
- Raw tenant, actor, upload, source file, batch, certification, and incident ids appear only in access-controlled audit logs and tenant-scoped operational APIs. Analytics events, event payloads, metrics, support exports, and debug bundles use hashed ids or digest prefixes only.
- Row diagnostics use digest ids, field names, stable reason codes, and safe row refs.
- Password-protected exports are rejected unless a one-time secret handoff is explicitly enabled, audited, expires, and is never logged.
- Feature flags cannot disable RLS, tenant checks, upload finalization, checksum verification, parser sandboxing, audit, or writeback denial.

### Field-Level Privacy Rules

| Input class | Parser behavior | Stored in V2-033 | Logs/events/metrics |
|---|---|---|---|
| Product item code, product name, pack, unit, HSN, GST, MRP, selling price | Normalize when valid | Staging DTO if accepted or mapping-required | Digest prefix and field name only |
| Stock quantity, stock unit, batch/godown/location | Normalize as evidence only | Staging DTO or fingerprint when location-identifying | Aggregate status only |
| Tenant company/location name | HMAC fingerprint with tenant-scoped key reference | Fingerprint only | Never raw |
| Customer/person name, phone, email, Aadhaar-like, UPI, address, payroll/staff fields | Reject or quarantine row with `erp_import.pii_detected` | Code, field, row digest, safe ref only | Code and aggregate count only |
| Raw XML/JSON/workbook row, raw file path, upload URL, secret/password | Never persisted by V2-033 | Never | Never |

PII detection is deterministic and runs before row acceptance. If a field dictionary intentionally maps a value to product data but the value matches a disallowed PII pattern, the row is `quarantined` unless the privacy/compliance owner signs a V2-052 exception. No row containing known customer/person data can be sent to V2-035 AI/mapping.

### Retention, Deletion, and DSAR Behavior

V2-033 stores `retention_policy_ref` on `erp_import_source_file`, `erp_import_batch`, `erp_import_staging_row`, `erp_import_parser_error`, and `erp_import_adapter_certification`. Production enablement is blocked until V2-052 supplies exact retention periods for raw source references, parser errors, staging rows, certification evidence, audit logs, and approval evidence.

Local behavior before V2-052 production signoff:

- Non-production fixture data must be sanitized and must not contain known customer/person data.
- Raw uploaded bytes remain only in V2-029; V2-033 can delete or tombstone its source references without deleting raw bytes directly.
- A DSAR/delete request routed from V2-052 must search by tenant, upload id, source file id, parser batch id, row digest, and audit request id. V2-033 deletes safe parser diagnostics when allowed, tombstones immutable lineage ids when deletion would break audit integrity, and emits a deletion/tombstone audit record.
- Certification fixture manifests that contain only sanitized product data may be retained as certification evidence; any manifest found to contain personal data is revoked and contained as a privacy incident.

### One-Time Password Handoff

Password-protected files are rejected by default. The optional one-time password exception is disabled until the security owner and V2-029 owner approve it for a tenant.

If enabled, the only allowed flow is:

1. Tenant operator uploads the encrypted file through V2-029.
2. Operator submits a password reference through an approved secret-handoff UI owned by V2-029, not through V2-033 APIs.
3. The reference is scoped to `tenant_id`, `upload_id`, `source_file_id`, `actor_id`, and one parser run, expires in <= 24 hours, and cannot be reused.
4. V2-033 receives only `one_time_secret_ref`, never the password value.
5. Parser resolves the secret in memory, suppresses it from logs/traces/errors, and destroys it after parse or failure.
6. Audit records actor, tenant, upload id, source file id, secret reference id, expiry, success/failure, and request id, but not the password.

Tests must prove expiry, reuse rejection, wrong-tenant rejection, non-logging, audit emission, and default rejection when the password exception flag is off.

## Secrets If Any

Phase 1 requires no persistent ERP credentials.

Allowed secret-like materials:

- V2-029 signed upload/download internals, owned by V2-029.
- Tenant-scoped hash salt or HMAC key reference for company/location/source fingerprints.
- Optional one-time export archive password reference, if approved by security and V2-029 owners, with expiry <= 24 hours and no reuse.

Forbidden:

- Tally HTTP endpoint credentials.
- ODBC DSNs or passwords.
- Marg or InfoShoppe application credentials.
- ERP database credentials.
- Stored raw file passwords.
- Credential references that imply a future live transport without V2-034 approval.

## Failure Modes

| Failure | Required behavior | Test |
|---|---|---|
| Upload not scan-clean | Reject parse with `erp_import.upload_not_finalized`. | V2-029 fake pending/quarantine upload. |
| File type spoofing | Reject based on content signature/MIME mismatch. | `.xlsx` extension with executable body. |
| Unsafe archive | Reject nested archive/path traversal/executable. | Zip traversal fixture. |
| Malformed XML/JSON/workbook | File-level or row-level parser errors, no partial canonical apply. | Broken XML/JSON/XLSX fixtures. |
| Schema drift | Return `erp_import.schema_unrecognized` or `certification_required`. | Missing/renamed header fixture. |
| Invalid money | Reject/quarantine row; no float rounding. | Sub-paise and text money fixtures. |
| Invalid quantity | Reject/quarantine row; never coerce to zero. | Blank/unit-suffixed/unparseable quantity fixtures. |
| Duplicate item identity | Deterministic conflict error. | Duplicate ERP code fixture. |
| PII detected | Redact or reject per field policy and emit digest-only evidence. | Phone/email/address fixtures. |
| Certification expired | Reject production parse for that dialect. | Expired certification row. |
| Worker crash before finalization | Retry with 1m/5m/15m backoff; no visible partial rows; third failure marks `parse_failed`. | Crash/retry fixture with buffer cleanup assertion. |
| Partial staging write attempt | Buffer rows only; final tables change atomically in `finalize_parser_run`. | Transaction abort test proves no visible rows. |
| Flag disabled mid-run | Non-emergency disable lets current tenant unit finish; emergency disable cancels at next checkpoint and deletes buffers; block next run. | Flag flip and emergency-stop tests. |
| Certification revoked mid-run | Cancel before finalization or mark already finalized batch `downstream_blocked`. | Revocation-at-checkpoint test and downstream containment assertion. |
| Parser regression after handoff | Disable parse-start flags, mark affected batches `downstream_blocked`, notify V2-025/V2-035/V2-036. | Rollback containment test with affected-batch list. |
| Writeback attempted | Return `erp_import.writeback_forbidden`; emit audit. | Runtime and static tests enumerate forbidden ops. |

## Edge Cases

- Tally export includes localized headers or non-English item names.
- Tally XML response uses UTF-16, ASCII, or mixed encodings.
- Tally exported stock item lacks GST/HSN/MRP because company configuration does not track it.
- ODBC-derived Excel has changed column labels or Excel type coercion.
- Marg Product Export includes MRP/rate/batch options inconsistently across tenants.
- Marg A/c Inventory export includes vouchers or ledgers that are outside Phase 1 item-master scope.
- InfoShoppe tenant export has no official schema and must enter certification.
- Same barcode maps to two ERP item codes.
- Same item code appears in multiple company/location exports.
- Workbook contains formulas instead of static values.
- File contains person/customer/accounting fields that must not enter model prompts or logs.
- Tenant uploads a new file while a prior parse is pending.

## UI/UX Requirements

V2-033 owns backend contracts and safe operator data shapes, not a full UI. Any V2-013/V2-030/V2-037 UI must show:

- Adapter, dialect, source filename hash, upload id, raw checksum prefix, parser version, and certification status.
- Parse status with accepted, rejected, quarantined, and mapping-required counts.
- Stable parser error codes grouped by field and row reference.
- Clear copy: "This import reads ERP/POS export files into staging. It does not connect to or write to your ERP."
- Clear copy: "Stock from an upload is optional and never checkout-available until downstream approval and reconciliation gates pass. If stock is unavailable, catalog and price import may continue with an approved stock-unavailable reason."
- No raw XML/JSON/workbook cell dumps by default.

## Support and Admin Visibility

Support access is case-gated and read-only. Support cannot create connections, register source files, start parses, certify adapters, revoke certifications, view raw files, view raw rows, retrieve one-time passwords, or trigger downstream apply.

Allowed support views:

- Batch summary: tenant id, source file id, batch id, adapter, dialect, status, parser/validator/field dictionary versions, counts, and digest prefixes.
- Parser errors: code, field, safe row ref, row digest prefix, retryable, safe message, and created_at.
- Certification summary: adapter, dialect, scope, status, fixture bundle hash, parser/validator versions, expiry, and approver role ids.
- Rollback/containment summary: incident id, affected batch ids, certification id, flag version, owner role, and current containment state.

Safe debug bundle schema:

```json
{
  "schema_version": 1,
  "case_id": "case_...",
  "tenant_id": "ten_...",
  "source_file_id": "esf_...",
  "batch_id": "eib_...",
  "source_registry_entry_id": "src_reg_...",
  "adapter_id": "adapter_tally_file_export",
  "dialect_id": "tallyprime_excel_export_v1",
  "parser_fingerprint": "adapter=...;parser=...;validator=...;dictionary=...",
  "counts": {
    "accepted": 0,
    "mapping_required": 0,
    "rejected": 0,
    "quarantined": 0
  },
  "error_codes": [
    {
      "code": "erp_import.money_invalid",
      "count": 1,
      "sample_row_digest_prefixes": ["ab12cd34"]
    }
  ],
  "event_ids": ["evt_..."],
  "audit_ids": ["aud_..."],
  "raw_payload_included": false
}
```

Raw-file debug requires a separate privacy-approved V2-029/V2-052 process outside V2-033. Production support hours and escalation SLA are BLOCKED DECISION items; until they are resolved, production tenant enablement remains blocked.

## Observability

Metrics must not label by tenant id, upload id, source file id, batch id, item name, company name, GSTIN, phone, email, address, raw file path, upload URL, or source row value. Maximum expected label cardinality per metric is 4 adapters x 16 dialect/status/result/code values unless stated otherwise.

| Metric | Type | Labels | Cardinality budget | Alert threshold |
|---|---|---|---:|---|
| `erp_import_source_files_total` | counter | `adapter`, `dialect`, `result` | <= 256 | registration failure ratio > 5% for 15m |
| `erp_import_parse_duration_seconds` | histogram | `adapter`, `dialect` | <= 64 | p95 > 120s for 30m or p99 > 300s for 10m |
| `erp_import_rows_total` | counter | `adapter`, `dialect`, `status` | <= 256 | rejected + quarantined ratio > 25% for a certified dialect for 30m |
| `erp_import_parser_errors_total` | counter | `adapter`, `dialect`, `code` | <= 512 | `schema_unrecognized` > 10% of rows for 15m |
| `erp_import_certification_total` | counter | `adapter`, `dialect`, `result`, `scope` | <= 256 | any global certification failure or revoke |
| `erp_import_writeback_blocked_total` | counter | `adapter`, `operation`, `caller_type` | <= 128 | any non-test writeback attempt in production |
| `erp_import_pii_detected_total` | counter | `adapter`, `field_class` | <= 64 | any production PII detection triggers privacy review |
| `erp_import_checksum_mismatch_total` | counter | `adapter`, `dialect` | <= 64 | any production checksum mismatch |
| `erp_import_worker_retries_total` | counter | `adapter`, `dialect`, `result` | <= 128 | retry rate > 2% for 30m |
| `erp_import_downstream_blocked_batches_total` | counter | `adapter`, `dialect`, `reason` | <= 128 | any production downstream block opens incident |

Restricted service logs may include request id, tenant id, connection id, source file id, batch id, adapter, dialect, parser version, validator version, status, safe error code, duration, and digest prefixes. Access-controlled audit logs may include raw ids required for legal traceability. Analytics events, support exports, public dashboards, and metrics use hashed ids or aggregate counts only; tenant id must never appear as a metric label or public analytics dimension.

### Operational Funnel

| Funnel step | Success condition | Failure condition | Owner |
|---|---|---|---|
| Source registered | `erp_import.source_file.registered.v1` emitted and source state is `scan_clean` or `detecting` | upload not finalized, wrong tenant, checksum mismatch, file limit exceeded | Integrations API owner with V2-029 owner |
| Dialect detected | `erp_import.source_file.detected.v1` emitted with `matched=true` | `certification_required` or `detect_failed` | Adapter owner |
| Parse requested | batch state is `parse_queued` with parser_run_id | certification expired/revoked, flag disabled, V2-004 `idempotency.key_reuse` conflict | Integrations API owner |
| Parse finalized | `erp_import.batch.parsed.v1` emitted and counts committed atomically | `parse_failed` or `cancelled` | Parse worker owner |
| Downstream handoff allowed | V2-025 handoff flag enabled and batch not `downstream_blocked` | certification revoke, parser regression, privacy incident, rollback | V2-025 plus integrations owners |
| Certification completed | adapter certification state is `certified` with fixture bundle hash and expiry | fixture mismatch, missing approver, missing digest, unsafe fixture | Integrations/security owners |

### Event Payload Contracts

Event ownership is split: V2-051 owns the event platform registry and schema enforcement, the V2-033 producer owner owns payload correctness and publish behavior, and the privacy approver owns privacy class approval. All events are produced by V2-033, registered in V2-051 before production, consumed by audit/support/analytics and downstream owners as listed, and carry only privacy-safe hashed ids and digests. Event payloads must include `event_id`, `event_name`, `event_version`, `occurred_at`, `producer`, `tenant_id_hash`, `request_id_hash`, `actor_type`, `actor_id_hash`, and `privacy_class`. Raw ids belong only in access-controlled audit logs; downstream handoff requiring raw `source_file_id` or `batch_id` must use tenant-scoped service APIs, not analytics/event payloads.

| Event | Producer | Consumers | Additional payload fields | Privacy class | Error behavior |
|---|---|---|---|---|---|
| `erp_import.source_file.registered.v1` | Operator API | Audit, support, analytics, detection worker | `source_file_id_hash`, `connection_id_hash`, `source_registry_entry_id_hash`, `source_key`, `adapter_id`, `declared_dialect_id`, `raw_sha256_prefix`, `upload_id_hash`, `status` | tenant operational, no raw PII | publish failure blocks registration commit |
| `erp_import.source_file.detected.v1` | Detection worker | Audit, support, analytics | `source_file_id_hash`, `matched`, `dialect_id`, `field_dictionary_version`, `certification_status`, `safe_reason_code` | tenant operational | publish retry 3 times then mark `detect_failed` |
| `erp_import.batch.parse_requested.v1` | Operator API | Audit, support, parse worker, analytics | `batch_id_hash`, `source_file_id_hash`, `parser_run_id_hash`, `parser_version`, `validator_version`, `field_dictionary_version`, `idempotency_replay` | tenant operational | publish failure blocks parse enqueue |
| `erp_import.batch.parsed.v1` | Parse worker | Audit, support, analytics, V2-025/V2-035/V2-036 | `batch_id_hash`, `source_file_id_hash`, `parser_run_id_hash`, `staging_ref_set_hash`, `counts`, `safe_lineage_summary`, `normalized_file_sha256_prefix`, `duration_ms` | aggregate only | publish failure keeps batch `parsed_event_pending` and blocks downstream handoff |
| `erp_import.batch.parse_failed.v1` | Parse worker | Audit, support, analytics | `batch_id_hash`, `source_file_id_hash`, `parser_run_id_hash`, `safe_error_code`, `retry_count` | aggregate only | publish retry required before terminal state visible |
| `erp_import.batch.cancelled.v1` | Parse worker/API | Audit, support, analytics | `batch_id_hash`, `parser_run_id_hash`, `cancel_reason`, `flag_version` | tenant operational | publish retry required before terminal state visible |
| `erp_import.row.rejected.v1` | Parse worker | Audit, support, analytics | `batch_id_hash`, `source_row_ref_hash`, `field`, `code`, `row_digest_prefix` | digest only | aggregate event allowed; raw row forbidden |
| `erp_import.row.quarantined.v1` | Parse worker | Audit, support, privacy, analytics | `batch_id_hash`, `source_row_ref_hash`, `field`, `code`, `row_digest_prefix`, `privacy_reason` | digest only, privacy-sensitive reason | privacy queue publish failure blocks finalization |
| `erp_import.adapter.certified.v1` | Admin API/certification job | Audit, support, analytics, parser API | `certification_id_hash`, `source_registry_entry_id_hash`, `source_key`, `adapter_id`, `dialect_id`, `scope`, `fixture_bundle_hash`, `parser_version`, `validator_version`, `expires_at`, `approver_actor_id_hashes` | admin operational | publish failure blocks certification state change |
| `erp_import.adapter.revoked.v1` | Admin API/security owner | Audit, support, analytics, V2-025/V2-035/V2-036 | `certification_id_hash`, `source_registry_entry_id_hash`, `source_key`, `adapter_id`, `dialect_id`, `scope`, `reason_code`, `affected_batch_count`, `incident_id_hash` | admin operational | publish failure blocks revoke completion and opens incident |
| `erp_import.batch.downstream_blocked.v1` | Rollback worker | Audit, support, V2-025/V2-035/V2-036 | `batch_id_hash`, `source_file_id_hash`, `reason_code`, `incident_id_hash`, `certification_id_hash` | tenant operational | publish failure keeps handoff disabled |
| `erp_import.writeback_blocked.v1` | API/adapter runtime | Audit, security, support, analytics | `source_registry_entry_id_hash`, `source_key`, `adapter_id`, `attempted_operation`, `caller_type`, `source_component`, `request_id_hash` | security operational, no raw PII | publish failure does not allow writeback; security incident if production |

## Testing Plan

### Unit Tests

- Adapter compile tests for the first stable `generic_csv_xlsx_manual_upload` implementation and disabled metadata tests for source-specific templates.
- File type sniffing tests for CSV/TSV/XLSX/XLS/XML/JSON/ZIP and spoofed files.
- XML parser tests disable external entity/network behavior.
- Workbook parser tests reject macros, external links, formula-only values, and unsafe sheets.
- Money parser tests use decimal/integer math and reject precision loss.
- Quantity parser tests cover integer, fractional, negative, blank, and unit-suffixed values.
- Checksum tests prove raw and normalized digest stability.
- File/resource limit tests cover bytes, rows, cells, sheets, XML/JSON node counts, zip expansion ratio, nested archive depth, and timeout behavior.
- Legacy `.xls` tests cover old BIFF parsing, type coercion, hidden sheets, formulas, macros, and unsupported embedded objects.
- Marg `.mtf` certification-fixture tests remain disabled until tenant/vendor evidence exists; when enabled, they cover encoding detection, deterministic field extraction, product export acceptance, account/voucher rejection, and malformed record rejection.
- Writeback tests prove `writeback()` rejects with `ErpImportWritebackForbiddenError`, maps to HTTP 403, emits `erp_import.writeback_blocked.v1`, and never resolves.

### Fixture and Contract Tests

- Generic CSV/XLSX field dictionary fixtures for the first stable build.
- Tally Excel, XML, JSON, values-only ODBC-derived Excel, Marg Product Export, Marg A/c Inventory Export, and InfoShoppe fixtures are disabled certification packets until tenant/vendor evidence exists.
- Malformed, drifted, localized header, encoding, and large-file fixtures.
- Every certified fixture has a manifest with expected detection, expected normalized DTOs, expected errors, expected validation statuses, raw checksum, normalized file checksum, row raw digests, row normalized digests, parser version, validator version, field dictionary version, and exact summary counts.
- Certification tests fail on missing digest, wildcard digest, placeholder fixture values, unexpected accepted rows, unexpected errors, count mismatch, or parser output drift.
- Fixture metadata includes vendor, product/version when known, export menu/path, capture date, scrub status, expected row counts, and checksum.

### Integration Tests

- V2-029 fake upload states: pending, scan-clean, quarantined, wrong tenant, deleted.
- Database/RLS tests for source files, batches, staging rows, parser errors, and certification rows.
- API contract tests validate every request/response schema, unknown-field rejection, V2-050 problem envelopes, authz semantics, idempotency replay, V2-004 `idempotency.key_reuse` conflicts for reused keys with a different server canonical `request_hash`, pagination cursor errors, and checksum mismatch handling.
- Protected-action contract tests validate V2-026 registry rows/action keys, generated Go/language-neutral handler artifacts, generated TypeScript client constants where a UI/web/Expo surface uses the action, target binding, tenant binding, step-up denial, two-person denial, V2-004 route metadata, and route-diff inventory for connection create, parse start, adapter certification, and certification revoke.
- Event contract tests validate every `erp_import.*` payload schema, producer/consumer registration, publish failure behavior, PII-safe fields, and V2-051 registry compatibility.
- Recovery tests cover worker crash before finalization, retry/backoff exhaustion, partial buffer cleanup, transaction abort, flag outage, flag disable mid-run, emergency stop, certification expiry, certification revoke mid-run, and downstream affected-batch containment.
- V2-025 handoff test proves only staging refs and safe summaries are passed.
- V2-035 handoff test proves AI/mapping receives scrubbed sample snapshots only when explicitly invoked downstream.
- V2-036 handoff test proves raw `staging_ref_set` plus `staging_ref_set_hash` are returned only from the tenant-scoped internal service response, while events, analytics, and support exports carry only hashes, counts, and safe lineage summaries.

### Security and Permission Tests

- Cross-tenant source file read/write denied without existence leak.
- Support without case cannot read parse details.
- Raw file path, raw row payload, company name, phone, email, GSTIN, and secret values absent from logs/events/metrics.
- Direct ERP URL/DSN/API credential rejected as transport.
- Certification global approval requires two-person control.
- oasdiff plus Spectral route-diff gates fail when protected V2-033 routes are missing V2-026 registry metadata, V2-004 route metadata, generated Go/language-neutral action artifacts for handlers, required TypeScript client constants for UI/web/Expo, target/tenant binding fixtures, or denial/audit coverage.
- One-time password tests prove default rejection, approved secret-reference use, <= 24h expiry, single-use enforcement, wrong-tenant rejection, no password persistence, no logging, audit payload shape, and cleanup after failure.
- Retention/DSAR tests prove `retention_policy_ref` is required, V2-052 delete/tombstone callbacks are honored, privacy incident fixtures revoke certification, and raw source deletion is delegated to V2-029.

## Acceptance Criteria

- Adapter interface, source file model, checksum model, lineage model, parser errors, validators, tenant mapping, source-of-truth table, flags, permissions, audit, events, metrics, and tests are implemented as specified.
- Per-dialect field dictionaries, detection signatures, canonicalization rules, fixture manifests, expected DTO oracles, expected error oracles, and digest oracles exist for every certified dialect. Certification fails on placeholders, missing digests, or output drift.
- Concrete file and archive limits are enforced and tested for bytes, rows, cells, sheets, XML/JSON nodes, expansion ratio, nested archives, and timeout.
- All API request/response/problem schemas are published in OpenAPI, reject unknown fields, enforce authz, and pass schema-level contract tests.
- Protected connection create, parse start, adapter certification, and certification revoke routes have V2-026 `auth_step_up_action` rows/action keys, generated Go/language-neutral handler artifacts, generated TypeScript client constants where exposed to UI/web/Expo, V2-004 route metadata, target binding, tenant binding, denial/audit coverage, and passing oasdiff/Spectral route-diff gates.
- Idempotency replay returns the original response for the same `(tenant_id, scope, key)` with the same server canonical `request_hash`; reusing that key with a different server canonical `request_hash` returns HTTP 409 `idempotency.key_reuse` under V2-004.
- Tenant-scoped internal handoff exposes raw `staging_ref_set` and `staging_ref_set_hash` to approved V2-025/V2-035/V2-036 service clients only; operator APIs, events, analytics, metrics, dashboards, and support exports expose only hashes, counts, and safe lineage summaries.
- All `erp_import.*` events are registered in V2-051 with producer, consumer, payload schema, publish-failure behavior, and privacy class before production.
- Metrics respect cardinality budgets, privacy constraints, and alert thresholds; operational funnel success/failure definitions are dashboarded.
- File/manual upload is the only enabled Phase 1 transport; direct URL, host, DSN, ODBC connection string, API key, live ERP call, or merchant-local agent path is rejected.
- Source rows normalize into staging only; no live checkout/order/payment/invoice/refund/canonical apply side effect exists in V2-033.
- Direct public ERP access is absent from code and configuration.
- ERP writeback attempts are statically and dynamically denied through the exact `ErpImportWritebackForbiddenError` and HTTP 403 problem envelope.
- Worker crash, retry/backoff, partial staging write cleanup, flag outage, flag flip mid-run, certification expiry/revoke, rollback, and downstream affected-batch containment behave according to the recovery state machine.
- One-time password handoff is rejected by default and, if approved, uses V2-029 secret references only with <= 24h expiry, single use, audit, non-logging, and cleanup tests.
- PII detection, retention references, DSAR/delete/tombstone behavior, support case gating, and safe debug bundles pass security/privacy tests.
- Production rollout for source-specific adapters cannot proceed unless tenant export evidence, adapter certification evidence, dependency approvals, named approver artifacts, support ownership/SLA, event registry, retention policy, alert monitors, and rollback runbook all pass.
- At least one registry-backed generic CSV/XLSX manual-upload fixture packet passes the conformance suite. Named Tally, Marg, InfoShoppe, ERPNext, Odoo, or POS vendor packets are optional follow-on artifacts and remain disabled unless selected by a signed rollout gate.

## Rollout Plan

1. Implement parser package, source file tables, staging DTOs, parser error tables, certification tables, flags, and tests.
2. Seed all flags disabled.
3. Add at least one registry-backed generic CSV/XLSX manual-upload fixture bundle before enabling the first stable parser in staging.
4. Keep vendor-specific certification packets disabled until tenant/vendor evidence exists and the V2-032 registry entry is approved for the current rollout phase.
5. Run parser, validator, RLS, idempotency, redaction, fixture, and certification suites in CI.
6. Deploy disabled code to staging.
7. Enable one internal tenant and one adapter dialect with synthetic/sanitized files only.
8. Run staging production-readiness dry run with signed upload evidence, fixture certification evidence, event registry evidence, retention evidence, support evidence, rollback drill evidence, and downstream handoff denial evidence.
9. Do not enable tenant production import until every production gate below is signed and every BLOCKED DECISION item with production impact is resolved.
10. Rollback disables parse-start flags, revokes adapter certification if needed, preserves source lineage and parser evidence, marks affected batches `downstream_blocked`, and prevents downstream apply of affected batches.

## Production Readiness Gate Appendix

Production tenant enablement is blocked until every artifact in this appendix exists with non-placeholder values, named approver actor ids, timestamps, and audit ids. Role names are not enough for production signoff.

### Tenant Export Evidence Schema

```json
{
  "schema_version": 1,
  "tenant_id": "ten_...",
  "outlet_id": "out_...",
  "source_registry_entry_id": "src_reg_...",
  "source_key": "tally_file_export",
  "adapter_id": "adapter_tally_file_export",
  "dialect_id": "tallyprime_excel_export_v1",
  "erp_product_version": "tenant supplied",
  "export_menu_path": "tenant supplied",
  "export_generated_at": "2026-06-15T00:00:00Z",
  "upload_id": "upl_...",
  "raw_sha256": "sha256:<64 lowercase hex>",
  "scan_clean_evidence_id": "v2_029_...",
  "tenant_operator_actor_id": "act_...",
  "integrations_reviewer_actor_id": "act_...",
  "privacy_review_evidence_id": "v2_052_...",
  "support_case_or_launch_ticket_id": "case_..."
}
```

### Adapter Certification Evidence Schema

```json
{
  "schema_version": 1,
  "certification_id": "cert_...",
  "source_registry_entry_id": "src_reg_...",
  "source_key": "tally_file_export",
  "adapter_id": "adapter_tally_file_export",
  "dialect_id": "tallyprime_excel_export_v1",
  "certification_scope": "tenant_dialect",
  "fixture_bundle_hash": "sha256:<64 lowercase hex>",
  "field_dictionary_version": "tallyprime_excel_export_v1.1",
  "parser_version": "1.0.0",
  "validator_version": "1.0.0",
  "fixture_manifest_ids": ["tally_excel_minimal_accept"],
  "expected_output_oracle_hash": "sha256:<64 lowercase hex>",
  "test_run_id": "ci_...",
  "approver_actor_ids": ["act_integrations", "act_security"],
  "certification_status": "certified",
  "certified_at": "2026-06-15T00:00:00Z",
  "expires_at": "2026-09-13T00:00:00Z",
  "revoked_at": null,
  "revocation_reason_code": null
}
```

### Required Production Gate Artifacts

| Gate | Artifact | Required approvers | Blocks production if missing |
|---|---|---|---|
| First tenant and dialect selected | Signed launch ticket with `tenant_id`, `outlet_id`, source registry entry, adapter id, dialect id, support case, and rollout window | Product owner, integrations owner, tenant success owner | Yes |
| V2-029 upload evidence | Scan-clean upload proof, object ownership proof, checksum proof, retention reference, safe download handle proof | V2-029 owner, security owner | Yes |
| Adapter certification | Certification evidence schema above with real fixture digests and CI run | Integrations owner, security owner; two-person for global scope | Yes |
| V2-026 protected-action route gates | Registry seed rows/action keys, generated Go/language-neutral handler artifacts, generated TypeScript client constants where exposed to UI/web/Expo, V2-004 route metadata, target/tenant binding tests, denial/audit fixtures, and oasdiff/Spectral route-diff output for every protected V2-033 route | Security owner, integrations owner, V2-026 owner | Yes |
| V2-024/V2-025 downstream gate | Written proof that staging ids only are consumed and canonical writes remain disabled until V2-025 approval | Catalog owner, import owner | Yes |
| V2-048 flags | Flag defaults, flag owners, emergency-stop flag, rollout segment, and rollback command evidence | Flag owner, integrations owner | Yes |
| V2-051 events | Registry entries for all `erp_import.*` events, schemas, privacy class, consumers, and publish failure rules | V2-051 event-platform owner, V2-033 producer owner, privacy approver | Yes |
| V2-052 retention/privacy | Retention periods, audit retention, DSAR/delete behavior, privacy exception process, and raw-file access policy | Privacy/compliance owner, security owner | Yes |
| Support ownership/SLA | Named incident owner, support hours, first-response SLA, escalation path, debug bundle approval, and tenant communication template | Integrations support owner, tenant success owner | Yes |
| Monitoring | Metrics dashboards, alerts, on-call route, alert thresholds, and runbook links | SRE/ops owner, integrations owner | Yes |
| Rollback drill | Evidence of staging rollback drill covering flag disable, certification revoke, affected-batch containment, and downstream notifications | Integrations owner, V2-025 owner, support owner | Yes |

### Rollback Triggers and Incident Ownership

| Trigger | Immediate action | Incident owner |
|---|---|---|
| Any production writeback attempt | Keep writeback denied, page security, open incident, inspect caller, preserve audit | Security owner |
| Any production checksum mismatch | Disable parse starts for affected adapter/dialect, mark batch `parse_failed`, open incident | Integrations owner |
| Any production PII detection in parser output/log/event | Disable affected adapter/dialect, revoke certification if fixture gap, open privacy incident | Privacy/compliance owner |
| Parser regression or fixture oracle drift | Disable parse starts, revoke/expire certification, mark affected batches `downstream_blocked` | Integrations owner |
| Event publish failure for parsed/certified/revoked event | Keep downstream handoff disabled until event publishes or incident exception is signed | Event owner |
| Rejected/quarantined ratio > 25% for certified dialect for 30m | Pause tenant rollout, inspect fixture drift, notify support | Integrations support owner |
| Parse p95 > 120s for 30m or p99 > 300s for 10m | Stop new parse starts for affected adapter/dialect, inspect resource limits | SRE/ops owner |
| Support SLA breach during pilot | Freeze further tenant enablement until support staffing decision is resolved | Integrations support owner |

## Feature Flags

| Flag | Default | Owner | Effect |
|---|---|---|---|
| `erp_import.enabled` | Off | Integrations owner | Enables ERP import source registration and parse APIs. |
| `erp_import.tally_file_enabled` | Off | Integrations owner | Enables certified Tally file export parsing. |
| `erp_import.marg_file_enabled` | Off | Integrations owner | Enables certified Marg file export parsing. |
| `erp_import.infoshoppe_file_enabled` | Off | Integrations owner | Enables certified InfoShoppe file export parsing. |
| `erp_import.generic_csv_xlsx_manual_upload_enabled` | Off | Integrations owner | Enables manual-upload generic CSV/XLSX field-dictionary import only after V2-029 finalized-upload evidence. |
| `erp_import.adapter_certification_enabled` | Off | Integrations owner | Enables certification APIs and jobs. |
| `erp_import.production_apply_handoff_enabled` | Off | V2-025 plus integrations owner | Allows V2-025 to consume accepted staging refs for approved import apply. |
| `erp_import.one_time_password_handoff_enabled` | Off | Security owner plus V2-029 owner | Allows approved one-time secret references for encrypted files. Blocks by default. |
| `erp_import.emergency_stop` | Off | Security owner plus integrations owner | Cancels in-flight runs at checkpoint and blocks all new V2-033 writes when on. |

## Implementation Notes

- Prefer streaming parsers and stable canonicalization utilities over ad hoc row string manipulation.
- Treat all files as hostile until V2-029 scan and local parser safety checks pass.
- Keep adapter-specific field dictionaries versioned and fixture-backed.
- Certification should be data-driven: a parser/dialect is certified by fixture bundle hash plus parser/validator version, not by a human note alone.
- V2-033 should expose only staging refs to V2-025/V2-035/V2-036. Raw payload access belongs to V2-029 retention and a separate support/privacy process.
- Existing V2-033 live Tally interface text is removed from Phase 1 implementation. Live Tally reads, connection checks, catalog pulls, stock pulls, ODBC connections, and local-agent work units belong only to V2-034/future local-agent work and remain reserved until a future accepted spec enables them.

## BLOCKED DECISION

The following decisions are unknowable from this spec, the repair packet, and the shared contract. They block production tenant enablement or optional production paths, but do not block disabled implementation scaffolding.

| Owner | Required decision | Engineering gate |
|---|---|---|
| Product owner plus integrations owner | Select first production tenant, outlet, source registry entry, adapter id, dialect id, rollout window, and launch ticket. | No production tenant flag can be enabled until this is signed with concrete ids. |
| Integrations support owner plus tenant success owner | Define production support hours, first-response SLA, escalation path, incident owner, and tenant communication template. | Production rollout is blocked; support case-gated debug views may be implemented disabled. |
| V2-052 privacy/compliance owner | Provide exact retention durations for source references, staging rows, parser errors, certification evidence, approval evidence, audit logs, and DSAR/delete/tombstone policy. | Production parse and support/debug access are blocked until retention policy refs are valid. |
| V2-029 upload owner plus security owner | Approve or reject one-time password handoff for encrypted exports, including secret-reference UI, lifecycle, audit, expiry, and cleanup. | Password-protected exports remain rejected unless approved; tests must cover both rejection and approved flow if enabled. |
| Integrations owner plus tenant/vendor representative | Supply InfoShoppe tenant/vendor export documentation, sanitized fixtures, header aliases, fixture oracle digests, and certification evidence. | `infoshoppe_tenant_certified_v1` remains `certification_required`; no production parse or downstream apply. |
| Integrations owner plus security owner | Decide whether ODBC-derived Tally exports are acceptable production evidence when generated by the tenant outside Zapna. Zapna direct ODBC remains forbidden. | `tally_odbc_excel_export_v1` can be scaffolded and tested with sanitized fixtures, but production certification is blocked. |
| V2-024/V2-025 owners | Sign downstream handoff contract proving V2-033 staging ids do not perform canonical catalog/listing/inventory writes without V2-025 approval. | `erp_import.production_apply_handoff_enabled` remains off. |
| V2-051 event-platform owner plus V2-033 producer owner plus privacy approver | Register every `erp_import.*` event with schema, consumer list, privacy class, and publish-failure behavior. | Production events and downstream handoff remain blocked. |

## Open Questions

No open question blocks disabled Phase 1 implementation scaffolding of the parser/staging/certification contract.

Production and optional-feature gates remain:

- Which tenant and ERP export dialect is first production candidate?
- Which integrations support hours and escalation SLA apply?
- Whether InfoShoppe vendor or tenant documentation can be supplied for certification.
- Whether ODBC-derived Tally exports are allowed for tenant production evidence; Zapna direct ODBC remains forbidden.
- Whether future V2-034 agent samples need additional consent and support runbooks.

## Definition of Done

- V2-033 readiness is represented as disabled implementation scaffolding only, with production explicitly blocked until gate evidence and BLOCKED DECISION items are resolved.
- Resolved spec includes adapter capabilities, source formats, file/resource limits, parser dialect contracts, fixture oracle manifests, checksums, lineage, parser errors, deterministic validators, tenant mapping, source of truth, secrets policy, permissions, API schemas, event schemas, analytics, tests, support/debug rules, recovery, rollback, and production gates.
- No shared specs, unrelated specs, or unrelated worker directories are edited.
- Worker note JSON parses successfully.
- Production certification evidence rejects placeholder, empty, wildcard, or missing fixture values and digests.
