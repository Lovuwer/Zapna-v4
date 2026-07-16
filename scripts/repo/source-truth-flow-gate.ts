import { mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";

const OWNER = "Platform/SRE";

const AUTHORITY_MATRIX_PATH = "services/core/internal/sourcetruth/fixtures/authority_matrix.json";
const CHECKOUT_VALID_FIXTURE_PATH = "scripts/repo/fixtures/v2-032/checkout-from-published.valid.json";
const CHECKOUT_INVALID_FIXTURE_PATH = "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json";
const FULL_SERVICE_OPENAPI_PATH = "packages/api-contracts/openapi/core-service.v1.openapi.json";
const PUBLIC_OPENAPI_PATHS = [
  "packages/api-contracts/openapi/core.v1.json",
  "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
];
const GENERATED_CLIENT_PATH = "packages/api-client-ts/src/generated/core.ts";
const ROUTE_RECORD_PATH = "services/core/internal/api/route_record.go";
const SLICE04_ARTIFACT_DIR = "artifacts/v2-032/slice04";

const REQUIRED_SOURCE_SPECS = ["V2-029", "V2-033", "V2-035", "V2-025", "V2-024"];
const REQUIRED_AUTHORITY_STATES = [
  "source_evidence_uploaded",
  "source_evidence_staged",
  "mapping_suggested",
  "publish_review_pending",
  "publish_approved_not_applied",
  "zapna_published_authority",
  "import_paused",
];
const REQUIRED_PROPOSED_ACTIONS = [
  "checkout_authority",
  "publish_apply",
  "phase2_pos_writeback_failure",
  "feature_flag_update",
];
const REQUIRED_GUARDRAIL_CODES = [
  "guardrail.source_file_not_checkout_authority",
  "guardrail.staged_row_not_checkout_authority",
  "guardrail.ai_not_publish_authority",
  "guardrail.approval_required_before_apply",
  "guardrail.published_catalog_required_for_checkout",
  "guardrail.pending_import_invisible_to_customer",
  "guardrail.phase2_pos_not_phase1_blocker",
  "guardrail.domain_guard_cannot_weaken_security",
];
const SAFE_REF_ALLOWED_EXAMPLES = [
  "upload:upload-001",
  "parse_run:parse-001",
  "mapping_run:map-001",
  "import_run:import-001",
  "listing:listing-001",
  "order:order-001",
  "flag:source_truth.guardrail_checks.enabled",
  "flag:source_truth.pos_writeback",
];
const SAFE_REF_FORBIDDEN_EXAMPLES = [
  "flag:byo_erp.guardrail_checks.enabled",
  "listing:customer-9876543210",
  "listing:pos_payload_export_123",
  "listing:raw_row_001",
  "import_run:prompt_001",
  "listing:reviewpiabc",
  "flag:source_truth.provider_payload",
  "flag:source_truth.customer_phone",
  "flag:source_truth.signed_url",
  "flag:source_truth.object_key",
];
const SAFE_REF_ALLOWED_POLICY_FLAGS = new Set(SAFE_REF_ALLOWED_EXAMPLES.filter((value) => value.startsWith("flag:source_truth.")));
const SAFE_REF_FORBIDDEN_MARKER = /\b(?:pay|payment|pos[-_]?payload|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key|pi)\b/i;
const UUID_TEXT_PATTERN = /\b[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b/gi;

const CUSTOMER_CHECKOUT_FORBIDDEN_AUTHORITY = /\b(?:upload(?:ed|s)?(?:[_ -]?evidence)?|source[_ -]?evidence|parse[_ -]?run|staged[_ -]?rows?|mapping[_ -]?(?:run|suggestions?)|support[_ -]?diagnostics?|support[-/]source[-/]truth|live[_ -]?(?:pos|erp)|pos[_ -]?(?:file|payload|authority)|erp[_ -]?(?:file|payload|authority))\b/i;
const CUSTOMER_CHECKOUT_ROUTE = /\b(?:checkout|cart|order|snapshot|line[_ -]?snapshot)\b/i;
const RAW_EVIDENCE_PATTERNS = [
  { label: "raw_stock_row", pattern: /\b(?:raw[_ -]?stock|raw[_ -]?row|raw_values_json|source_row)\b/i },
  { label: "raw_prompt", pattern: /\b(?:raw[_ -]?prompt|prompt\s*[:=])\b/i },
  { label: "provider_payload", pattern: /\b(?:provider[_ -]?payload|raw[_ -]?provider|request_body|response_body)\b/i },
  { label: "signed_url", pattern: /\b(?:signed[_ -]?url|X-Amz-Signature|X-Goog-Signature)\b/i },
  { label: "object_store_key", pattern: /\b(?:(?:s3|gs|az):\/\/|object[_ -]?store[_ -]?key|storage_ref\s*[:=]|uploads\/[a-z0-9][a-z0-9/-]{8,})\b/i },
  { label: "phone_number", pattern: /(?:^|[^\d])(?:(?:\+?91|0?91)[- ]?0?|0)?[6-9]\d{4}[- ]?\d{5}(?!\d)/ },
  { label: "email_address", pattern: /\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b/i },
  { label: "address", pattern: /\b(?:support[_ -]?address|delivery[_ -]?address|street[_ -]?address|house[_ -]?(?:no|number)|flat[_ -]?(?:no|number)|\d{1,5}\s+(?:m\.?\s*g\.?|main|market|station|brigade|church|link|ring)\s+(?:road|rd|street|st|nagar|lane|layout|colony))\b/i },
  { label: "support_free_text", pattern: /\b(?:support[_ -]?(?:note|notes|message|free[_ -]?text|raw[_ -]?text)|customer[_ -]?(?:note|notes|message|free[_ -]?text|raw[_ -]?text))\b/i },
  { label: "payment_identifier", pattern: /\b(?:pay_[a-z0-9]{8,}|rfnd_[a-z0-9]{8,}|razorpay_payment_id|razorpay_order_id|[a-z0-9][a-z0-9._-]{1,63}@[a-z][a-z0-9]{1,31})\b/i },
  { label: "india_identity_identifier", pattern: /\b(?:\d{4}[\s-]?\d{4}[\s-]?\d{4}|[A-Z]{5}\d{4}[A-Z]|\d{2}[A-Z]{5}\d{4}[A-Z][1-9A-Z]Z[0-9A-Z])\b/i },
];

function pass(code, message, paths = [], metadata = {}) {
  return { code, status: "pass", message, owner: OWNER, action: "No action required.", paths, metadata };
}

function fail(code, message, action, paths = [], metadata = {}) {
  return { code, status: "fail", message, owner: OWNER, action, paths, metadata };
}

function notApplicable(code, message, paths = []) {
  return { code, status: "not_applicable", message, owner: OWNER, action: "No action required.", paths };
}

export function checkAuthorityMatrix(path, matrix) {
  const checks = [];
  if (matrix?.schema_version !== "v2-032.authority-matrix.v1" || !Array.isArray(matrix?.cases)) {
    return [fail(
      "SOURCE-TRUTH-FLOW-AUTHORITY-MATRIX",
      `${path} is not a v2-032 authority matrix fixture.`,
      "Restore the Slice 04 authority matrix fixture schema and cases.",
      [path],
    )];
  }

  const cases = matrix.cases;
  const caseNames = new Set(cases.map((entry) => entry.name));
  const coveredCodes = new Set(cases.map((entry) => entry.want_guardrail_code));
  const requiredNames = [
    "upload evidence cannot become checkout authority",
    "staged parser rows cannot become checkout authority",
    "mapping suggestions cannot publish without approval",
    "approved but unapplied import is invisible to checkout",
    "checkout passes only from V2-024 published records",
    "paused import state cannot become checkout authority",
    "phase 2 POS writeback failure warns but cannot block Phase 1 ordering",
    "domain guard flags cannot weaken protected boundaries",
  ];

  const missingNames = requiredNames.filter((name) => !caseNames.has(name));
  const missingCodes = REQUIRED_GUARDRAIL_CODES.filter((code) => !coveredCodes.has(code));
  const unsafeRows = cases.filter((entry) => rawEvidenceClasses(JSON.stringify(entry)).length > 0);
  const invalidScopeRows = cases.filter((entry) => !uuidLike(matrix.store_id) || !uuidLike(matrix.outlet_id));
  const badLegacyFlags = cases.filter((entry) => JSON.stringify(entry).includes("byo_erp."));

  if (missingNames.length > 0 || missingCodes.length > 0 || unsafeRows.length > 0 || invalidScopeRows.length > 0 || badLegacyFlags.length > 0) {
    checks.push(fail(
      "SOURCE-TRUTH-FLOW-AUTHORITY-MATRIX",
      `${path} is missing Slice 04 coverage or contains unsafe authority evidence.`,
      "Cover every V2-032 guardrail code with UUID-scoped, privacy-safe matrix cases.",
      [path],
      {
        missing_cases: missingNames,
        missing_guardrail_codes: missingCodes,
        unsafe_case_count: unsafeRows.length,
        invalid_scope_count: invalidScopeRows.length,
        legacy_flag_count: badLegacyFlags.length,
      },
    ));
  } else {
    checks.push(pass(
      "SOURCE-TRUTH-FLOW-AUTHORITY-MATRIX",
      `${path} covers upload, staged-row, AI, approval, publish, pause, POS-writeback, and domain-guard authority cases.`,
      [path],
      { covered_guardrail_codes: [...coveredCodes].sort() },
    ));
  }
  return checks;
}

export function checkCheckoutFixture(path, fixture) {
  const checks = [];
  const text = JSON.stringify(fixture);
  const privacyClasses = rawEvidenceClasses(text);
  if (privacyClasses.length > 0) {
    checks.push(fail(
      "SOURCE-TRUTH-FLOW-FIXTURE-PRIVACY",
      `${path} contains forbidden raw V2-032 evidence classes: ${privacyClasses.join(", ")}.`,
      "Replace raw data with safe refs and compact reason codes.",
      [path],
      { privacy_scan_classes: privacyClasses },
    ));
  } else {
    checks.push(pass("SOURCE-TRUTH-FLOW-FIXTURE-PRIVACY", `${path} contains only safe authority evidence references.`, [path]));
  }

  if (path.endsWith(".valid.json")) {
    const valid = fixture.source_spec === "V2-024"
      && fixture.current_state === "zapna_published_authority"
      && fixture.proposed_action === "checkout_authority"
      && fixture.checkout_authority === "zapna_published_catalog_stock"
      && fixture.expected?.result === "passed"
      && fixture.expected?.guardrail_code === "guardrail.published_catalog_required_for_checkout"
      && Array.isArray(fixture.forbidden_authority_sources)
      && fixture.forbidden_authority_sources.includes("staged_row")
      && fixture.forbidden_authority_sources.includes("support_diagnostics");
    checks.push(valid
      ? pass("SOURCE-TRUTH-FLOW-CHECKOUT-FIXTURE", `${path} proves checkout authority comes only from V2-024 published catalog and stock.`, [path])
      : fail("SOURCE-TRUTH-FLOW-CHECKOUT-FIXTURE", `${path} does not prove V2-024-only published checkout authority.`, "Restore the valid checkout authority fixture.", [path]));
    return checks;
  }

  const cases = Array.isArray(fixture.cases) ? fixture.cases : [];
  const stagedBlocked = cases.some((entry) => entry.attempted_authority_source === "staged_row"
    && entry.source_spec === "V2-033"
    && entry.current_state === "source_evidence_staged"
    && entry.proposed_action === "checkout_authority"
    && entry.expected?.result === "blocked"
    && entry.expected?.guardrail_code === "guardrail.staged_row_not_checkout_authority");
  const livePosBlocked = cases.some((entry) => entry.attempted_authority_source === "live_pos_checkout_authority"
    && entry.proposed_action === "feature_flag_update"
    && entry.safe_ref?.startsWith("flag:source_truth.")
    && entry.expected?.result === "blocked"
    && entry.expected?.guardrail_code === "guardrail.domain_guard_cannot_weaken_security");
  checks.push(stagedBlocked && livePosBlocked
    ? pass("SOURCE-TRUTH-FLOW-CHECKOUT-FIXTURE", `${path} proves staged-row and live-POS checkout authority attempts are blocked.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-CHECKOUT-FIXTURE",
      `${path} does not prove both staged-row checkout and live-POS authority attempts are blocked.`,
      "Restore blocked staged-row checkout and live-POS authority fixture cases.",
      [path],
      { staged_blocked: stagedBlocked, live_pos_blocked: livePosBlocked },
    ));
  return checks;
}

export function checkOpenAPIDocument(path, doc) {
  const checks = [];
  const operation = doc?.paths?.["/v1/internal/source-truth/guardrails/check"]?.post;
  if (!operation) {
    return [fail(
      "SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE",
      `${path} is missing POST /v1/internal/source-truth/guardrails/check.`,
      "Restore the internal V2-032 assertion route contract.",
      [path],
    )];
  }

  const requestExamples = sourceTruthAssertionRequestExamples(operation);
  const responseExamples = sourceTruthAssertionResponseExamples(operation);
  const responseExampleFindings = responseExamples.flatMap((example, index) => unsafeExampleFindings(example, index));
  const internalRoute = operation.operationId === "checkSourceTruthGuardrail"
    && operation["x-zapna-namespace-path-prefix"] === "/v1/internal"
    && operation["x-zapna-auth-class"] === "service_token"
    && operation["x-zapna-tenant-source"] === "worker_source"
    && operation["x-zapna-capability"] === "source_truth.guardrail.check"
    && operation["x-zapna-idempotency-scope"] === "source_truth.guardrail.check.v1"
    && requestExamples.length >= 2
    && requestExamples.every(isPublishedCheckoutExample)
    && responseExampleFindings.length === 0;
  checks.push(internalRoute
    ? pass("SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE", `${path} keeps the source-truth assertion route internal, service-token scoped, and V2-024-published in all checkout examples.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-OPENAPI-ASSERTION-ROUTE",
      `${path} assertion route metadata no longer preserves the V2-032 internal authority contract.`,
      "Restore internal service-token route metadata, worker tenant source, idempotency, capability, and V2-024 checkout examples.",
      [path],
      { operation_id: operation.operationId, namespace: operation["x-zapna-namespace-path-prefix"], request_examples: requestExamples, response_example_findings: responseExampleFindings },
    ));

  checks.push(...checkOpenAPISchemas(path, doc));
  checks.push(...checkCustomerFacingOpenAPIAuthority(path, doc));
  return checks;
}

export function checkPublicOpenAPIDocument(path, doc) {
  const internalPath = "/v1/internal/source-truth/guardrails/check";
  const internalPathItem = doc?.paths?.[internalPath];
  const internalSchemas = [
    "SourceTruthGuardrailCheckEnvelope",
    "SourceTruthGuardrailCheckRequest",
    "SourceTruthGuardrailCheckResponse",
  ].filter((schema) => doc?.components?.schemas?.[schema] !== undefined);
  const boundaryClean = internalPathItem === undefined && internalSchemas.length === 0;

  const checks = [boundaryClean
    ? pass(
      "SOURCE-TRUTH-FLOW-OPENAPI-PUBLIC-BOUNDARY",
      `${path} excludes the internal source-truth assertion route and its unreachable schemas from the public contract.`,
      [path],
    )
    : fail(
      "SOURCE-TRUTH-FLOW-OPENAPI-PUBLIC-BOUNDARY",
      `${path} exposes the internal source-truth assertion contract through a public OpenAPI artifact.`,
      "Keep the assertion route in the full service contract and regenerate the visibility-filtered public contract.",
      [path],
      { internal_route_present: internalPathItem !== undefined, internal_schemas: internalSchemas },
    )];
  checks.push(...checkCustomerFacingOpenAPIAuthority(path, doc));
  return checks;
}

function sourceTruthAssertionRequestExamples(operation) {
  const examples = [];
  if (operation?.["x-zapna-example"]) {
    examples.push(operation["x-zapna-example"]);
  }
  for (const media of Object.values(operation?.requestBody?.content ?? {})) {
    examples.push(...mediaExamples(media));
  }
  return examples;
}

function sourceTruthAssertionResponseExamples(operation) {
  const examples = [];
  for (const response of Object.values(operation?.responses ?? {})) {
    for (const media of Object.values(response?.content ?? {})) {
      examples.push(...mediaExamples(media));
    }
  }
  return examples;
}

function mediaExamples(media) {
  const examples = [];
  if (media?.example !== undefined) {
    examples.push(media.example);
  }
  for (const example of Object.values(media?.examples ?? {})) {
    if (example && typeof example === "object" && "value" in example) {
      examples.push(example.value);
    } else if (example && typeof example === "object" && !("$ref" in example)) {
      examples.push(example);
    }
  }
  return examples;
}

function isPublishedCheckoutExample(example) {
  return example?.source_spec === "V2-024"
    && example?.current_state === "zapna_published_authority"
    && example?.proposed_action === "checkout_authority"
    && example?.safe_ref === "listing:listing-001";
}

function unsafeExampleFindings(example, index) {
  const text = JSON.stringify(example ?? {});
  const rawClasses = rawEvidenceClassesFromExampleValue(example);
  const unsafeSafeRefs = safeRefValues(example).filter((value) => !isSafeRefValueSafe(value));
  const unsafeCheckoutTuple = containsUnsafeCheckoutTuple(example);
  const legacyNamespace = text.includes("byo_erp.");
  const findings = [];
  if (rawClasses.length > 0) {
    findings.push({ index, reason: "raw_evidence", classes: rawClasses });
  }
  if (unsafeSafeRefs.length > 0) {
    findings.push({ index, reason: "unsafe_safe_ref", safe_refs: unsafeSafeRefs });
  }
  if (unsafeCheckoutTuple) {
    findings.push({ index, reason: "pre_publish_checkout_authority" });
  }
  if (legacyNamespace) {
    findings.push({ index, reason: "legacy_byo_erp_namespace" });
  }
  return findings;
}

function rawEvidenceClassesFromExampleValue(value) {
  const found = new Set();
  const visit = (node) => {
    if (typeof node === "string") {
      if (!uuidLike(node) && !/^req_example_[0-9a-z_]+$/i.test(node)) {
        for (const label of rawEvidenceClasses(node)) {
          found.add(label);
        }
      }
      return;
    }
    if (Array.isArray(node)) {
      for (const item of node) {
        visit(item);
      }
      return;
    }
    if (node && typeof node === "object") {
      for (const child of Object.values(node)) {
        visit(child);
      }
    }
  };
  visit(value);
  return [...found].sort();
}

function safeRefValues(value) {
  const refs = [];
  const visit = (node) => {
    if (Array.isArray(node)) {
      for (const item of node) {
        visit(item);
      }
      return;
    }
    if (node && typeof node === "object") {
      for (const [key, child] of Object.entries(node)) {
        if (key === "safe_ref" && typeof child === "string") {
          refs.push(child);
        }
        visit(child);
      }
    }
  };
  visit(value);
  return refs;
}

function isSafeRefValueSafe(value) {
  if (typeof value !== "string") {
    return false;
  }
  if (SAFE_REF_ALLOWED_POLICY_FLAGS.has(value)) {
    return true;
  }
  const hasCanonicalPrefix = /^(?:upload|parse_run|mapping_run|import_run|listing|order):[A-Za-z0-9][A-Za-z0-9_-]{0,127}$/.test(value)
    || /^flag:source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$/.test(value);
  if (!hasCanonicalPrefix || value.includes("byo_erp.") || SAFE_REF_FORBIDDEN_MARKER.test(value)) {
    return false;
  }
  return rawEvidenceClasses(value).length === 0;
}

function containsUnsafeCheckoutTuple(value) {
  if (Array.isArray(value)) {
    return value.some(containsUnsafeCheckoutTuple);
  }
  if (!value || typeof value !== "object") {
    return false;
  }
  if (value.proposed_action === "checkout_authority" && value.source_spec !== "V2-024") {
    return true;
  }
  return Object.values(value).some(containsUnsafeCheckoutTuple);
}


function checkOpenAPISchemas(path, doc) {
  const checks = [];
  const schemas = doc?.components?.schemas ?? {};
  const request = schemas.SourceTruthGuardrailCheckRequest;
  const response = schemas.SourceTruthGuardrailCheckResponse;
  const sourceSpecEnum = request?.properties?.source_spec?.enum ?? [];
  const stateEnum = request?.properties?.current_state?.enum ?? [];
  const actionEnum = request?.properties?.proposed_action?.enum ?? [];
  const responseCodes = response?.properties?.guardrail_code?.enum ?? [];
  const safeRefPattern = request?.properties?.safe_ref?.pattern ?? "";

  const missingSourceSpecs = REQUIRED_SOURCE_SPECS.filter((value) => !sourceSpecEnum.includes(value));
  const missingStates = REQUIRED_AUTHORITY_STATES.filter((value) => !stateEnum.includes(value));
  const missingActions = REQUIRED_PROPOSED_ACTIONS.filter((value) => !actionEnum.includes(value));
  const missingCodes = REQUIRED_GUARDRAIL_CODES.filter((value) => !responseCodes.includes(value));
  const safeRefValidation = validateOpenAPISafeRefPattern(safeRefPattern);
  const safeRefOk = safeRefValidation.ok;

  checks.push(missingSourceSpecs.length === 0 && missingStates.length === 0 && missingActions.length === 0 && missingCodes.length === 0 && safeRefOk
    ? pass("SOURCE-TRUTH-FLOW-OPENAPI-SCHEMAS", `${path} exposes the canonical V2-032 source specs, states, actions, safe refs, and guardrail codes.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-OPENAPI-SCHEMAS",
      `${path} source-truth schemas drifted from the V2-032 authority contract.`,
      "Restore canonical V2-032 enums and source_truth.* safe-ref namespace.",
      [path],
      {
        missing_source_specs: missingSourceSpecs,
        missing_states: missingStates,
        missing_actions: missingActions,
        missing_guardrail_codes: missingCodes,
        safe_ref_ok: safeRefOk,
        safe_ref_validation: safeRefValidation,
      },
    ));
  return checks;
}

function validateOpenAPISafeRefPattern(pattern) {
  const failures = [];
  if (typeof pattern !== "string" || pattern.trim() === "") {
    return { ok: false, failures: ["missing_safe_ref_pattern"] };
  }
  if (!pattern.includes("flag:source_truth") || pattern.includes("byo_erp")) {
    failures.push("canonical_source_truth_namespace");
  }
  let regex;
  try {
    regex = new RegExp(pattern);
  } catch (error) {
    return { ok: false, failures: [`invalid_regex:${error.message}`] };
  }
  const missingAllowed = SAFE_REF_ALLOWED_EXAMPLES.filter((value) => !regex.test(value));
  const acceptedForbidden = SAFE_REF_FORBIDDEN_EXAMPLES.filter((value) => regex.test(value));
  if (missingAllowed.length > 0) {
    failures.push("missing_allowed_safe_ref_shapes");
  }
  if (acceptedForbidden.length > 0) {
    failures.push("accepts_raw_or_legacy_safe_ref_shapes");
  }
  return { ok: failures.length === 0, failures, missing_allowed: missingAllowed, accepted_forbidden: acceptedForbidden };
}

function checkCustomerFacingOpenAPIAuthority(path, doc) {
  const findings = [];
  for (const [routePath, methods] of Object.entries(doc?.paths ?? {})) {
    if (!isCustomerFacingPath(routePath)) {
      continue;
    }
    for (const [method, operation] of Object.entries(methods ?? {})) {
      const text = `${routePath} ${method} ${JSON.stringify(operation)}`;
      if (CUSTOMER_CHECKOUT_ROUTE.test(text) && CUSTOMER_CHECKOUT_FORBIDDEN_AUTHORITY.test(text)) {
        findings.push(`${method.toUpperCase()} ${routePath}`);
      }
    }
  }

  return [findings.length === 0
    ? pass("SOURCE-TRUTH-FLOW-OPENAPI-CUSTOMER-AUTHORITY", `${path} has no customer-facing checkout route using upload, staged-row, mapping, POS/ERP, or support diagnostics as authority.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-OPENAPI-CUSTOMER-AUTHORITY",
      `${path} exposes customer-facing checkout authority from forbidden pre-publish or support sources.`,
      "Route checkout through V2-024 published catalog and stock only.",
      [path],
      { routes: findings },
    )];
}

export function checkGeneratedClient(path, text) {
  const checks = [];
  const internalRouteBlock = generatedClientRouteBlock(text, "/v1/internal/source-truth/guardrails/check");
  const internalOperationBlock = generatedClientOperationBlock(text, "checkSourceTruthGuardrail");
  const internalSchemas = [
    "SourceTruthGuardrailCheckEnvelope",
    "SourceTruthGuardrailCheckRequest",
    "SourceTruthGuardrailCheckResponse",
  ].filter((schema) => text.includes(schema));
  const publicBoundaryClean = internalRouteBlock === undefined
    && internalOperationBlock === undefined
    && internalSchemas.length === 0
    && !text.includes("byo_erp.");
  checks.push(publicBoundaryClean
    ? pass("SOURCE-TRUTH-FLOW-GENERATED-CLIENT", `${path} excludes the internal assertion contract and legacy flag namespace from the public generated client.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-GENERATED-CLIENT",
      `${path} exposes the internal V2-032 assertion contract or contains legacy flag namespace drift.`,
      "Regenerate the public client from the visibility-filtered storefront contract.",
      [path],
      { internal_route_present: internalRouteBlock !== undefined, internal_operation_present: internalOperationBlock !== undefined, internal_schemas: internalSchemas },
    ));

  const forbiddenRouteBlocks = generatedClientCustomerRouteBlocks(text).filter((block) => CUSTOMER_CHECKOUT_FORBIDDEN_AUTHORITY.test(block.text));
  checks.push(forbiddenRouteBlocks.length === 0
    ? pass("SOURCE-TRUTH-FLOW-GENERATED-CLIENT-CHECKOUT", `${path} does not expose a generated customer checkout contract sourced from upload, staged-row, mapping, POS/ERP, or support diagnostics evidence.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-GENERATED-CLIENT-CHECKOUT",
      `${path} appears to expose customer checkout authority from forbidden pre-publish or support sources.`,
      "Keep generated checkout clients tied to V2-024 published records only.",
      [path],
      { routes: forbiddenRouteBlocks.map((block) => block.path) },
    ));
  return checks;
}

function generatedClientRouteBlock(text, path) {
  return generatedClientPathBlocks(text).find((block) => block.path === path);
}

function generatedClientOperationBlock(text, operationId) {
  return generatedClientOperationBlocks(text).find((block) => block.operationId === operationId);
}

function generatedClientCustomerRouteBlocks(text) {
  const operations = new Map(generatedClientOperationBlocks(text).map((block) => [block.operationId, block.text]));
  return generatedClientPathBlocks(text)
    .map((block) => {
      const operationRefs = [...block.text.matchAll(/operations\["(?<operationId>[A-Za-z0-9_]+)"\]/g)]
        .map((match) => match.groups?.operationId ?? "")
        .filter(Boolean);
      const operationText = operationRefs.map((operationId) => operations.get(operationId) ?? "").join("\n");
      return { path: block.path, text: `${block.text}\n${operationText}` };
    })
    .filter((block) => isCustomerFacingPath(block.path) && CUSTOMER_CHECKOUT_ROUTE.test(`${block.path} ${block.text}`));
}

function generatedClientPathBlocks(text) {
  const pathSectionStart = text.indexOf("export interface paths");
  const componentSectionStart = text.indexOf("\nexport interface components", pathSectionStart);
  const pathSection = pathSectionStart === -1
    ? text
    : text.slice(pathSectionStart, componentSectionStart === -1 ? text.length : componentSectionStart);
  const matches = [...pathSection.matchAll(/^\s+"(?<path>\/v1\/[^"]+)":\s+\{/gm)];
  const blocks = [];
  for (let index = 0; index < matches.length; index += 1) {
    const match = matches[index];
    const path = match.groups?.path ?? "";
    const start = match.index ?? 0;
    const end = matches[index + 1]?.index ?? pathSection.length;
    const blockText = pathSection.slice(start, end);
    blocks.push({ path, text: blockText });
  }
  return blocks;
}

function generatedClientOperationBlocks(text) {
  const operationSectionStart = text.indexOf("export interface operations");
  if (operationSectionStart === -1) {
    return [];
  }
  const operationSection = text.slice(operationSectionStart);
  const matches = [...operationSection.matchAll(/^ {4}(?<operationId>[A-Za-z0-9_]+):\s+\{/gm)];
  const blocks = [];
  for (let index = 0; index < matches.length; index += 1) {
    const match = matches[index];
    const operationId = match.groups?.operationId ?? "";
    const start = match.index ?? 0;
    const end = matches[index + 1]?.index ?? operationSection.length;
    blocks.push({ operationId, text: operationSection.slice(start, end) });
  }
  return blocks;
}

export function checkRouteMetadataSource(path, text) {
  const internalRouteBlock = goFunctionBlock(text, "sourceTruthGuardrailCheckRouteRecord");
  const valid = internalRouteBlock.includes('"/v1/internal/source-truth/guardrails/check"')
    && internalRouteBlock.includes('"checkSourceTruthGuardrail"')
    && internalRouteBlock.includes('"source_truth.guardrail.check"')
    && internalRouteBlock.includes("TenantSourceWorker")
    && internalRouteBlock.includes("AuthClassServiceToken")
    && internalRouteBlock.includes('"internal-source-truth"')
    && internalRouteBlock.includes('"source_truth.guardrail.check.v1"')
    && internalRouteBlock.includes('"V2-024"')
    && internalRouteBlock.includes('"zapna_published_authority"')
    && internalRouteBlock.includes('"checkout_authority"')
    && internalRouteBlock.includes('"listing:listing-001"');
  const checks = [valid
    ? pass("SOURCE-TRUTH-FLOW-ROUTE-METADATA", `${path} keeps source-truth guardrail checks worker-scoped and published-catalog based.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-ROUTE-METADATA",
      `${path} route metadata no longer proves internal worker-scoped V2-024 checkout authority checks.`,
      "Restore route metadata for internal service-token source-truth assertions.",
      [path],
      { route_block_present: internalRouteBlock.length > 0 },
    )];

  const findings = routeMetadataCustomerAuthorityFindings(text);
  checks.push(findings.length === 0
    ? pass("SOURCE-TRUTH-FLOW-ROUTE-METADATA-CUSTOMER-AUTHORITY", `${path} has no customer-facing route metadata using upload, staged-row, mapping, POS/ERP, or support diagnostics as checkout authority.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-ROUTE-METADATA-CUSTOMER-AUTHORITY",
      `${path} contains customer-facing route metadata that appears to use forbidden pre-publish or support evidence as checkout authority.`,
      "Keep customer checkout route metadata tied to V2-024 published records only.",
      [path],
      { routes: findings },
    ));
  return checks;
}

function goFunctionBlock(text, functionName) {
  const signatureIndex = text.indexOf(`func ${functionName}() RouteRecord`);
  if (signatureIndex === -1) {
    return "";
  }
  const braceStart = text.indexOf("{", signatureIndex);
  if (braceStart === -1) {
    return "";
  }
  let depth = 0;
  for (let index = braceStart; index < text.length; index += 1) {
    const char = text[index];
    if (char === "{") {
      depth += 1;
      continue;
    }
    if (char === "}") {
      depth -= 1;
      if (depth === 0) {
        return text.slice(signatureIndex, index + 1);
      }
    }
  }
  return text.slice(signatureIndex);
}

function routeMetadataCustomerAuthorityFindings(text) {
  const findings = [];
  const matches = [...text.matchAll(/"(?<path>\/v1\/[^"]+)"/g)];
  for (const match of matches) {
    const routePath = match.groups?.path ?? "";
    if (!isCustomerFacingPath(routePath)) {
      continue;
    }
    const index = match.index ?? 0;
    const context = text.slice(Math.max(0, index - 600), Math.min(text.length, index + 1600));
    if (CUSTOMER_CHECKOUT_ROUTE.test(`${routePath} ${context}`) && forbiddenCheckoutAuthorityText(context)) {
      findings.push(routePath);
    }
  }
  return [...new Set(findings)].sort();
}

function forbiddenCheckoutAuthorityText(text) {
  return CUSTOMER_CHECKOUT_ROUTE.test(text) && CUSTOMER_CHECKOUT_FORBIDDEN_AUTHORITY.test(text);
}

export async function collectSourceTruthFlowChecks(root = process.cwd(), spec = "V2-032") {
  if (spec.toUpperCase() !== "V2-032") {
    return [notApplicable("SOURCE-TRUTH-FLOW-SPEC-SCOPE", `source-truth flow gate is scoped to V2-032, not ${spec}.`)];
  }

  const checks = [];
  const checkedPaths = [];

  checks.push(...await readJsonAndCheck(root, AUTHORITY_MATRIX_PATH, checkAuthorityMatrix));
  checkedPaths.push(AUTHORITY_MATRIX_PATH);

  for (const path of [CHECKOUT_VALID_FIXTURE_PATH, CHECKOUT_INVALID_FIXTURE_PATH]) {
    checks.push(...await readJsonAndCheck(root, path, checkCheckoutFixture));
    checkedPaths.push(path);
  }

  checks.push(...await readJsonAndCheck(root, FULL_SERVICE_OPENAPI_PATH, checkOpenAPIDocument));
  checkedPaths.push(FULL_SERVICE_OPENAPI_PATH);

  for (const path of PUBLIC_OPENAPI_PATHS) {
    checks.push(...await readJsonAndCheck(root, path, checkPublicOpenAPIDocument));
    checkedPaths.push(path);
  }

  checks.push(...await readTextAndCheck(root, GENERATED_CLIENT_PATH, checkGeneratedClient));
  checkedPaths.push(GENERATED_CLIENT_PATH);

  checks.push(...await readTextAndCheck(root, ROUTE_RECORD_PATH, checkRouteMetadataSource));
  checkedPaths.push(ROUTE_RECORD_PATH);

  checks.push(...await collectPrivacyArtifactChecks(root, SLICE04_ARTIFACT_DIR));
  checkedPaths.push(`${SLICE04_ARTIFACT_DIR}/*.json`);

  checks.push(pass(
    "SOURCE-TRUTH-FLOW-CHECKED-FILES",
    `source-truth flow gate checked ${checkedPaths.length} matrix, fixture, OpenAPI, generated-client, and route metadata artifact(s).`,
    checkedPaths,
    { checked_files: checkedPaths },
  ));
  return checks;
}

async function collectPrivacyArtifactChecks(root, dirPath) {
  let entries;
  try {
    entries = await readdir(join(root, dirPath), { withFileTypes: true });
  } catch (error) {
    if (error && error.code === "ENOENT") {
      return [notApplicable("SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY", `${dirPath} is not present; no Slice 04 verification artifacts to scan yet.`, [dirPath])];
    }
    throw error;
  }
  const jsonFiles = entries
    .filter((entry) => entry.isFile() && entry.name.endsWith(".json"))
    .map((entry) => `${dirPath}/${entry.name}`)
    .sort();
  if (jsonFiles.length === 0) {
    return [notApplicable("SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY", `${dirPath} contains no JSON Slice 04 verification artifacts to scan.`, [dirPath])];
  }
  const checks = [];
  for (const path of jsonFiles) {
    checks.push(...checkPrivacyArtifactText(path, await readFile(join(root, path), "utf8")));
  }
  return checks;
}

export function checkPrivacyArtifactText(path, text) {
  const privacyClasses = rawEvidenceClassesFromArtifactText(text);
  return [privacyClasses.length === 0
    ? pass("SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY", `${path} contains no raw V2-032 evidence classes.`, [path])
    : fail(
      "SOURCE-TRUTH-FLOW-ARTIFACT-PRIVACY",
      `${path} contains forbidden raw V2-032 evidence classes: ${privacyClasses.join(", ")}.`,
      "Regenerate Slice 04 artifacts without raw support text, addresses, source rows, prompts, provider payloads, signed URLs, object keys, phones, emails, or payment identifiers.",
      [path],
      { privacy_scan_classes: privacyClasses },
    )];
}

async function readJsonAndCheck(root, path, check) {
  const text = await readTextIfExists(root, path);
  if (text === undefined) {
    return [fail(
      "SOURCE-TRUTH-FLOW-FILE-MISSING",
      `${path} is missing from the V2-032 source-truth flow input set.`,
      "Restore the required Slice 04 flow gate input file.",
      [path],
    )];
  }
  try {
    return check(path, JSON.parse(text));
  } catch (error) {
    return [fail(
      "SOURCE-TRUTH-FLOW-JSON-INVALID",
      `${path} is not valid JSON: ${error.message}`,
      "Fix the JSON fixture or contract artifact.",
      [path],
    )];
  }
}

async function readTextAndCheck(root, path, check) {
  const text = await readTextIfExists(root, path);
  if (text === undefined) {
    return [fail(
      "SOURCE-TRUTH-FLOW-FILE-MISSING",
      `${path} is missing from the V2-032 source-truth flow input set.`,
      "Restore the required Slice 04 flow gate input file.",
      [path],
    )];
  }
  return check(path, text);
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch (error) {
    if (error && error.code === "ENOENT") {
      return undefined;
    }
    throw error;
  }
}

function rawEvidenceClasses(text) {
  return RAW_EVIDENCE_PATTERNS
    .filter((entry) => entry.pattern.test(text))
    .map((entry) => entry.label);
}

function rawEvidenceClassesFromArtifactText(text) {
  try {
    return rawEvidenceClassesFromArtifactValue(JSON.parse(text));
  } catch {
    return rawEvidenceClasses(text);
  }
}

function rawEvidenceClassesFromArtifactValue(value) {
  const found = new Set();
  const visit = (node, key = "") => {
    if (!isSafeArtifactMetadataKey(key)) {
      for (const label of rawEvidenceClasses(key)) {
        found.add(label);
      }
    }
    if (typeof node === "string") {
      if (!uuidLike(node) && !isSafeArtifactString(node)) {
        for (const label of rawEvidenceClasses(node)) {
          found.add(label);
        }
      }
      return;
    }
    if (Array.isArray(node)) {
      for (const item of node) {
        visit(item, key);
      }
      return;
    }
    if (node && typeof node === "object") {
      for (const [childKey, childValue] of Object.entries(node)) {
        visit(childValue, childKey);
      }
    }
  };
  visit(value);
  return [...found].sort();
}

function isSafeArtifactMetadataKey(key) {
  return [
    "code",
    "status",
    "message",
    "owner",
    "action",
    "paths",
    "checked_files",
    "required_phrase_groups",
    "forbidden_phrase_classes",
    "privacy_scan_classes",
  ].includes(key);
}

function isSafeArtifactString(value) {
  return RAW_EVIDENCE_PATTERNS.some((entry) => entry.label === value)
    || /^(?:SOURCE-TRUTH-|source-truth:|gate-output\.v1|passed|failed|pass|fail|blocking|internal_operational|local|Platform\/SRE)/.test(value)
    || /^(?:docs|scripts|services|packages|artifacts)\//.test(value);
}

function uuidLike(value) {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

function isCustomerFacingPath(path) {
  return /^\/v1\//.test(path)
    && !path.startsWith("/v1/internal/")
    && !path.startsWith("/v1/support/")
    && !path.startsWith("/v1/operator/")
    && !path.startsWith("/v1/admin/");
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

async function writeOutputIfRequested(output) {
  const outPath = valueAfter("--out");
  if (!outPath) {
    return;
  }
  const fullPath = join(process.cwd(), outPath);
  await mkdir(dirname(fullPath), { recursive: true });
  await writeFile(fullPath, `${JSON.stringify(output, null, 2)}\n`);
}

async function main() {
  const spec = valueAfter("--spec") ?? "V2-032";
  const checks = await collectSourceTruthFlowChecks(process.cwd(), spec);
  const output = formatGateOutput("source-truth:flow", checks, {
    owner: OWNER,
    artifacts: [{ path: "scripts/repo/fixtures/v2-032", privacy_classification: "internal_operational" }],
  });
  await writeOutputIfRequested(output);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("source-truth:flow", [{
      code: "SOURCE-TRUTH-FLOW-GATE-ERROR",
      status: "fail",
      message: error.message,
      owner: OWNER,
      action: "Fix source-truth flow gate execution.",
      paths: ["scripts/repo/source-truth-flow-gate.ts"],
    }], { owner: OWNER });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
