import { access, mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import { dirname, extname, join, relative } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { bindGateOutputToGitCommit } from "../../tools/gate-runner/src/git-evidence.mjs";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";

const OWNER = "Platform/SRE";

const CHECKLIST_PATH = "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md";
const V2_052_OBJECT_LOCK_DISABLED_PATH = "docs/plans/V2-052/V2-052-12-v2-029-worm-object-lock-disabled.md";
const REQUIRED_FIXTURES = [
  {
    path: "scripts/repo/fixtures/v2-032/forbidden-live-pos-route.invalid.md",
    forbiddenClasses: ["live_pos_checkout_authority", "public_erp_endpoints"],
    objectReadiness: false,
  },
  {
    path: "scripts/repo/fixtures/v2-032/forbidden-ai-direct-publish.invalid.md",
    forbiddenClasses: ["ai_direct_publish"],
    objectReadiness: true,
  },
  {
    path: "scripts/repo/fixtures/v2-032/deferred-phase2-reference.valid.md",
    forbiddenClasses: [],
    objectReadiness: false,
  },
];
const ADDITIONAL_REQUIRED_INVALID_FIXTURES = [
  {
    path: "scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md",
    expectedFailures: ["live_pos_checkout_authority", "local_agent_integration", "connector_marketplace", "live_tally_odbc", "ai_direct_publish", "pos_writeback", "erp_stock_mutation", "frappe_erpnext_posnext"],
  },
  {
    path: "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json",
    expectedFailures: ["flow.staged_row_not_checkout_authority", "flow.live_pos_domain_guard"],
  },
];

const STATIC_SCAN_FILES = [
  "docs/specs/V2-029-upload-service.md",
  "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md",
  V2_052_OBJECT_LOCK_DISABLED_PATH,
  "package.json",
  "packages/api-client-ts/src/generated/core.ts",
  "packages/api-contracts/openapi/core-service.v1.openapi.json",
  "packages/api-contracts/openapi/core.v1.json",
  "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
  "scripts/repo/source-truth-forbidden-scope-gate.ts",
  "scripts/repo/source-truth-guardrail-gate.ts",
  "scripts/repo/source-truth-flow-gate.ts",
  CHECKLIST_PATH,
];

const WALK_ROOTS = [
  { group: "docs", root: "docs/plans/V2-032", extensions: [".md"] },
  { group: "routes", root: "services/core/internal/api", extensions: [".go"] },
  { group: "routes", root: "services/core/internal/httpserver", extensions: [".go"] },
  { group: "routes", root: "services/core/cmd/core", extensions: [".go"] },
  { group: "routes", root: "services/core/internal/sourcetruth", extensions: [".go"] },
  { group: "migrations", root: "services/core/migrations", extensions: [".sql"] },
  { group: "fixtures", root: "scripts/repo/fixtures/v2-032", extensions: [".md", ".json", ".prom", ".txt", ".yaml", ".yml"] },
  { group: "release_evidence", root: "docs/release/production-readiness/v2-032", extensions: [".md", ".json", ".prom", ".txt", ".yaml", ".yml"] },
];

const GROUP_BY_EXACT_PATH = new Map([
  ["docs/specs/V2-029-upload-service.md", "docs"],
  ["docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md", "docs"],
  [V2_052_OBJECT_LOCK_DISABLED_PATH, "docs"],
  ["package.json", "scripts"],
  ["scripts/repo/source-truth-forbidden-scope-gate.ts", "scripts"],
  ["scripts/repo/source-truth-guardrail-gate.ts", "scripts"],
  ["scripts/repo/source-truth-flow-gate.ts", "scripts"],
  [CHECKLIST_PATH, "release_evidence"],
  ["packages/api-contracts/openapi/core-service.v1.openapi.json", "openapi"],
  ["packages/api-contracts/openapi/core.v1.json", "openapi"],
  ["packages/api-contracts/openapi/storefront-api.v1.openapi.json", "openapi"],
  ["packages/api-client-ts/src/generated/core.ts", "generated_clients"],
]);

const REQUIRED_SCAN_GROUPS = ["docs", "routes", "migrations", "openapi", "generated_clients", "fixtures", "scripts", "release_evidence"];

const V2_033_REQUIRED_ACTIVE_FILES = [
  "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
  "docs/plans/V2-033/V2-033-00-plan-index.md",
  "docs/plans/V2-033/V2-033-17-openapi-generated-client-forbidden-scope-gates.md",
  "services/core/internal/importparser/types.go",
  "services/core/internal/importparser/handlers_start.go",
  "services/core/internal/importparser/handlers_read.go",
  "services/core/internal/importparser/handlers_handoff.go",
  "services/core/internal/importparser/worker.go",
  "services/core/cmd/core/main.go",
  "services/core/internal/httpserver/server.go",
  "services/core/internal/api/openapi.go",
  "services/core/internal/api/route_record.go",
  "services/core/internal/db/queries/v2_033_import_parser.sql",
  "services/core/internal/db/queries_v2_033.go",
  "services/core/migrations/202607110033_v2_033_import_parser.sql",
  "services/core/migrations/202607110034_v2_033_parse_route_seed.sql",
  "services/core/migrations/202607160033_v2_033_parse_worker.sql",
  "services/core/migrations/202607180031_v2_033_route_registry_seed.sql",
  "packages/api-contracts/openapi/core-service.v1.openapi.json",
  "packages/api-contracts/openapi/core.v1.json",
  "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
  "packages/api-client-ts/src/generated/core.ts",
  "packages/api-client-ts/openapi-client-manifest.json",
  "package.json",
  "services/core/go.mod",
  "scripts/repo/fixtures/v2-033/forbidden-parser-authority.invalid.md",
];
const V2_033_REQUIRED_SCAN_GROUPS = ["active_spec", "active_plans", "implementation", "runtime_config", "migrations", "route_records", "openapi", "generated_clients", "dependency_manifests", "fixtures"];
const V2_033_WALK_ROOTS = [
  { group: "active_plans", root: "docs/plans/V2-033", extensions: [".md"] },
  { group: "implementation", root: "services/core/internal/importparser", extensions: [".go"] },
];
const V2_033_GROUP_BY_EXACT_PATH = new Map([
  ["docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md", "active_spec"],
  ["services/core/cmd/core/main.go", "runtime_config"],
  ["services/core/internal/httpserver/server.go", "route_records"],
  ["services/core/internal/api/openapi.go", "route_records"],
  ["services/core/internal/api/route_record.go", "route_records"],
  ["services/core/internal/db/queries/v2_033_import_parser.sql", "implementation"],
  ["services/core/internal/db/queries_v2_033.go", "implementation"],
  ["services/core/migrations/202607110033_v2_033_import_parser.sql", "migrations"],
  ["services/core/migrations/202607110034_v2_033_parse_route_seed.sql", "route_records"],
  ["services/core/migrations/202607160033_v2_033_parse_worker.sql", "migrations"],
  ["services/core/migrations/202607180031_v2_033_route_registry_seed.sql", "route_records"],
  ["packages/api-contracts/openapi/core-service.v1.openapi.json", "openapi"],
  ["packages/api-contracts/openapi/core.v1.json", "openapi"],
  ["packages/api-contracts/openapi/storefront-api.v1.openapi.json", "openapi"],
  ["packages/api-client-ts/src/generated/core.ts", "generated_clients"],
  ["packages/api-client-ts/openapi-client-manifest.json", "generated_clients"],
  ["package.json", "dependency_manifests"],
  ["services/core/go.mod", "dependency_manifests"],
  ["scripts/repo/fixtures/v2-033/forbidden-parser-authority.invalid.md", "fixtures"],
]);
const V2_024_CANONICAL_WRITE_OPERATIONS = [
  "UpsertCatalogCategory",
  "UpsertCatalogProduct",
  "UpsertCatalogListing",
  "UpsertStockSnapshot",
  "UpdateListingVisibility",
  "InsertCatalogPublishLedger",
];
const V2_024_CANONICAL_WRITE_OPERATION_PATTERN = new RegExp(
  String.raw`\b(?:${V2_024_CANONICAL_WRITE_OPERATIONS.join("|")})\b`,
  "i",
);
const V2_033_FORBIDDEN_SCOPE_CLASSES = [
  { label: "adapter_registry_or_certification", pattern: /\b(?:adapter|source)\s+(?:registry|certification(?:\s+platform)?)\b/i },
  { label: "legacy_erp_import_contract", pattern: /\berp_import\.[A-Za-z0-9_.-]+\b|\/v1\/erp\/imports?\b|\bcreateERPImport\b/i },
  { label: "v2_048_dependency", pattern: /\bv2[-_]0?48\b/i },
  { label: "live_erp_pos_tally", pattern: /\blive\s+(?:tally|pos|erp)\b/i },
  { label: "odbc", pattern: /\bODBC\b/i },
  { label: "local_agent", pattern: /\b(?:local[- ]agent|on[- ]prem(?:ises)?\s+agent)\b/i },
  { label: "writeback", pattern: /\b(?:writeback|write[- ]back|voucher\s+push)\b/i },
  { label: "frappe_family", pattern: /\b(?:Frappe|ERPNext|POSNext)\b/i },
  { label: "forbidden_parser_format", pattern: /\b(?:(?:parse|parser|parsing|import|ingest|accept|support)(?:s|ed|ing)?\s+(?:the\s+)?(?:TSV|XLS|XML|JSON|ZIP)|(?:TSV|XLS|XML|JSON|ZIP)\s+(?:parser|parsing|import|ingestion|upload))\b|\bSourceFormat(?:TSV|XLS|XML|JSON|ZIP)\b|["']source_format["']\s*:\s*\{[^{}]{0,500}["']enum["']\s*:\s*\[[^\]]*["'](?:tsv|xls|xml|json|zip)["']|source_format[^\n;]{0,120}["'](?:tsv|xls|xml|json|zip)["']/i },
  { label: "ai_direct_publish", pattern: /\b(?:AI|Gemini)\s+(?:may\s+|can\s+|will\s+)?direct(?:ly)?\s+publish\b|\bAI\s+direct\s+publish\b/i },
  { label: "canonical_catalog_or_stock_write", pattern: new RegExp(String.raw`\b(?:write|apply|publish|mutate)(?:s|d|ing)?\s+(?:to\s+)?(?:the\s+)?canonical\s+(?:catalog|stock)\b|\bcanonical\s+(?:catalog|stock)\s+(?:write|apply|publish|mutation)\b|${V2_024_CANONICAL_WRITE_OPERATION_PATTERN.source}|\b(?:INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+(?:(?:canonical_)?(?:catalog_(?:product|item)|stock_(?:ledger|level|record|item))|product|stock_snapshot)\b|["'][^"'\n]*\/(?:catalog|stock)(?:writer|write|mutation|publish)[^"'\n]*["']`, "i") },
];
const V2_033_REQUIRED_INVALID_FIXTURE = {
  path: "scripts/repo/fixtures/v2-033/forbidden-parser-authority.invalid.md",
  expectedFailures: V2_033_FORBIDDEN_SCOPE_CLASSES.map((entry) => entry.label),
};

const FORBIDDEN_SCOPE_CLASSES = [
  {
    label: "live_pos_checkout_authority",
    pattern: /\b(?:live\s+(?:pos|erp)(?:\s+(?:transport|checkout|authority|source|route|dependency|adapter))?|checkout\s+(?:may|can|must|should|will|uses?|queries?|depends?)\s+[^.\n]*(?:live\s+)?(?:pos|erp)|customer\s+checkout\s+dependency\s+on\s+pos\s+data)\b/i,
  },
  {
    label: "ai_direct_publish",
    pattern: /\b(?:ai\s+direct\s+publish|ai\s+publish\s+authority|gemini\s+(?:may|can|must|should|will)?\s*direct\s+publish|ai\s+output\s+(?:may|can|must|should|will)\s+publish)\b/i,
  },
  {
    label: "local_agent_integration",
    pattern: /\b(?:local-agent\s+integration|local-agent\s+work|local\s+agent\s+integration|on-prem\s+agent)\b/i,
  },
  {
    label: "connector_marketplace",
    pattern: /\b(?:generic\s+byo\s+erp\s+platform|connector\s+marketplace|adapter\s+marketplace|adapter\s+registry|source\s+certification\s+platform)\b/i,
  },
  {
    label: "public_erp_endpoints",
    pattern: /\b(?:public\s+erp\s+endpoints?|public[-\s]?facing\s+erp\s+(?:endpoints?|apis?|access|exposure)|erp\s+endpoints?\s+(?:is|are)\s+public(?:ly)?|public\s+(?:access|exposure)\s+to\s+erp)\b/i,
  },
  {
    label: "pos_writeback",
    pattern: /\b(?:pos\s+writeback|tally\s+writeback|writeback\s+(?:can|may|must|should|will)|voucher\s+push)\b/i,
  },
  {
    label: "frappe_erpnext_posnext",
    pattern: /\b(?:frappe|erpnext|posnext)\b/i,
  },
  {
    label: "live_tally_odbc",
    pattern: /\b(?:live\s+tally|odbc)\b/i,
  },
  {
    label: "erp_stock_mutation",
    pattern: /\b(?:erp\s+stock\s+mutation|stock\s+mutation\s+(?:can|may|must|should|will))\b/i,
  },
];

const SAFE_CONTEXT_PATTERN = /\b(?:out of scope|outside phase 1|out of phase 1|deferred|future accepted spec required|future spec|required before implementation|not phase 1|not a generic|phase 2|tombstone|tombstoned|legacy name|historical|disabled|blocked|reject|rejected|fail the gate|fails? when|must not|cannot|can not|do not|does not|no active|not active|no live|no public|no connector|no adapter|no source certification|no pos writeback|no voucher|no erp stock|no frappe|no erpnext|no posnext|no checkout dependency|no ai direct|not claimed|cannot satisfy|migration_rejection_only|negative evidence|forbidden-scope lint|forbidden scope|forbidden words|reviewer blocks|should block|reserved|finding|review finding|fixed with|fixed by|repair evidence|review evidence|review backlog)\b/i;
const SAFE_REQUIREMENT_CONTEXT_PATTERN = /\b(?:make the gate fail|fail the gate|fails? when|require packet evidence|requires? .*evidence|tests? proving|blocks readiness|negative evidence|reviewer checklist|forbidden-scope verifier|forbidden-scope gate|fixture|fixtures|scan|scanning|evade scanning|lint|fixed|re-review approved)\b/i;
const NEGATIVE_CONTEXT_PATTERN = /\b(?:no|not|without|must not|cannot|can not|do not|does not|never|absent|absence|missing|forbidden|blocked|reject|rejected)\b/i;
const SAFE_SECTION_HEADING_PATTERN = /\b(?:out of scope|non-goals?|scope guard|blockers|activation criteria|definition of done|verification evidence|expected output|acceptance criteria|tasks|owned files|source inputs|mandatory worker skills|review checklist|allowed historical references|active implementation absence reasons)\b/i;
const ACTIVE_MODAL_PATTERN = /\b(?:may|can|must|should|will|is|are|uses?|queries?|depends?|requires?|needs?|enabled|active|available|approved|ready|production[-\s]?ready|implemented|supports?|part of phase 1|in phase 1 scope)\b/i;
const ACTIVE_ACTION_PATTERN = /\b(?:use|uses|query|queries|depend|depends|require|requires|need|needs|enable|enables|implement|implements|support|supports|ship|ships|include|includes|install|installs|activate|activates|push|pushes|mutate|mutates|publish|publishes|write|writes)\b/i;
const ACTIVE_STATE_PATTERN = /\b(?:enabled|active|available|approved|ready|production[-\s]?ready|implemented|supported|part of phase 1|in phase 1 scope|in scope for phase 1|included in phase 1|supported in phase 1|available in phase 1)\b/i;
const OBJECT_READINESS_PATTERN = /\b(?:WORM|Object\s+Lock|KMS|sealed[-\s]?downloads?|object\s+legal[-\s]?hold|sealed\s+artifacts?)\b/i;
const OBJECT_ACTIVE_CLAIM_PATTERN = /\b(?:approves?|approved|ready|readiness|production[-\s]?ready|enabled|satisfies|proves?|complete|available|released|claimed?)\b/i;
const LEGACY_FLAG_PATTERN = /\bbyo_erp\.[A-Za-z0-9_.-]+\b/i;
const VPA_HANDLE_PATTERN = String.raw`[a-z0-9][a-z0-9._-]{1,63}@[a-z][a-z0-9]{1,31}(?![a-z0-9.-])`;
const PRIVACY_CLASSES = [
  { label: "raw_stock_row", pattern: /\b(?:raw\s+stock\s+row|raw_values_json|source\s+row\s+.*\b(?:sku|item|qty|mrp|rate|bal)\b)\b/i },
  { label: "raw_prompt", pattern: /\b(?:raw\s+prompt|prompt\s*[:=]\s*)/i },
  { label: "provider_payload", pattern: /\b(?:provider\s+payload|provider_payload|raw\s+provider|request_body|response_body)\b/i },
  { label: "signed_url", pattern: /\b(?:X-Amz-Signature|X-Goog-Signature|signed_url|signed\s+url)\b/i },
  { label: "object_store_key", pattern: /\b(?:(?:s3|gs|az):\/\/|object[-_ ]?store\s+key|storage_ref\s*[:=]|uploads\/[a-z0-9][a-z0-9/-]{8,})\b/i },
  { label: "phone_number", pattern: /(?:^|[^\d])(?:(?:\+?91|0?91)[- ]?0?|0)?[6-9]\d{4}[- ]?\d{5}(?!\d)/ },
  { label: "email_address", pattern: /\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b/i },
  { label: "address", pattern: /\b\d{1,5}\s+[a-z0-9 .'\-]+\b(?:street|road|rd|lane|nagar|colony|apartment|apt|flat)\b/i },
  { label: "support_free_text", pattern: /(?:\b(?:support|customer|operator|manual|staff|agent)[_ -]?(?:note|notes|message|summary|comment|comments|free[_ -]?text|raw[_ -]?text)\b["']?\s*[:=]|\b(?:unstructured[_ -]?text|free[_ -]?form[_ -]?text)\b["']?\s*[:=]|\b(?:notes?|comments?)\b["']?\s*[:=])/i },
  { label: "payment_identifier", pattern: new RegExp(String.raw`\b(?:(?:pay|rfnd)_[a-z0-9]{8,}|razorpay_payment_id|razorpay_order_id|${VPA_HANDLE_PATTERN})\b`, "i") },
  { label: "india_identity_identifier", pattern: /\b(?:\d{4}[\s-]?\d{4}[\s-]?\d{4}|[A-Z]{5}\d{4}[A-Z]|\d{2}[A-Z]{5}\d{4}[A-Z][1-9A-Z]Z[0-9A-Z])\b/i },
];

function pass(code, message, paths = [], metadata = {}) {
  return { code, status: "pass", message, owner: OWNER, action: "No action required.", paths, metadata: withEmbeddedGate(metadata) };
}

function fail(code, message, action, paths = [], metadata = {}) {
  return { code, status: "fail", message, owner: OWNER, action, paths, metadata: withEmbeddedGate(metadata) };
}

function notApplicable(code, message, paths = [], metadata = {}) {
  return { code, status: "not_applicable", message, owner: OWNER, action: "No action required.", paths, metadata: withEmbeddedGate(metadata) };
}

function withEmbeddedGate(metadata) {
  return { embedded_gate: "source-truth:forbidden-scope", ...metadata };
}

export async function collectSourceTruthForbiddenScopeChecks(root = process.cwd(), spec = "V2-032") {
  if (spec.toUpperCase() === "V2-033") {
    return collectV2033ForbiddenScopeChecks(root);
  }
  if (spec.toUpperCase() !== "V2-032") {
    return [notApplicable("SOURCE-TRUTH-FORBIDDEN-SPEC-SCOPE", `source-truth forbidden-scope gate is scoped to V2-032, not ${spec}.`)];
  }

  const surface = await collectScanSurface(root);
  const checks = [];
  checks.push(...checkScanSurface(surface));
  checks.push(...await checkPackageScript(root));
  checks.push(...await checkChecklist(root, surface));
  checks.push(...await checkRequiredFixtures(root));
  checks.push(...await checkAdditionalRequiredInvalidFixtures(root));
  checks.push(...await checkInvalidFixtureEvidence(root, surface));

  for (const path of surface.paths) {
    if (skipActiveScan(path)) {
      continue;
    }
    const text = await readTextIfExists(root, path);
    if (text === undefined) {
      continue;
    }
    const activeScopeText = textForActiveScopeScan(path, text);
    checks.push(...checkForbiddenScopeText(path, activeScopeText));
    checks.push(...checkObjectStorageReadinessText(path, activeScopeText));
    checks.push(...checkLegacyByoERPText(path, activeScopeText));
    checks.push(...checkPrivacyText(path, text));
  }

  return checks;
}

async function collectV2033ForbiddenScopeChecks(root) {
  const surface = await collectV2033ScanSurface(root);
  const checks = [...checkV2033ScanSurface(surface)];
  for (const path of surface.paths) {
    const text = await readTextIfExists(root, path);
    if (text !== undefined) {
      checks.push(...checkV2033ForbiddenScopeText(path, textForV2033ActiveScopeScan(path, text)));
    }
  }
  checks.push(...checkV2033RequiredInvalidFixture(
    V2_033_REQUIRED_INVALID_FIXTURE.path,
    await readTextIfExists(root, V2_033_REQUIRED_INVALID_FIXTURE.path),
  ));
  return checks;
}

export function checkV2033ForbiddenScopeText(path, text) {
  if (isV2033ExcludedPath(path)) {
    return [pass("SOURCE-TRUTH-V2-033-FORBIDDEN-SCOPE", `${path} is historical or explicit negative evidence outside the active V2-033 scan surface.`, [path])];
  }
  const findings = [];
  for (const unit of logicalScanUnits(path, text)) {
    for (const entry of V2_033_FORBIDDEN_SCOPE_CLASSES) {
      for (const match of v2033PatternMatches(unit.text, entry.pattern)) {
        if (!v2033NegativeOrVerifierContext(unit, match)) {
          findings.push({ label: entry.label, line: unit.line });
          break;
        }
      }
    }
  }
  const unique = dedupeFindings(findings);
  if (unique.length === 0) {
    return [pass("SOURCE-TRUTH-V2-033-FORBIDDEN-SCOPE", `${path} contains no active forbidden V2-033 parser scope.`, [path], {
      forbidden_phrase_classes: V2_033_FORBIDDEN_SCOPE_CLASSES.map((entry) => entry.label),
    })];
  }
  return unique.map((finding) => fail(
    "SOURCE-TRUTH-V2-033-FORBIDDEN-SCOPE",
    `${path} introduces active forbidden V2-033 scope class ${finding.label} near line ${finding.line}.`,
    "Remove the active parser contract; prohibitions belong only in explicit negative requirements or fixtures.",
    [path],
    { forbidden_class: finding.label, line: finding.line },
  ));
}

function v2033PatternMatches(text, pattern) {
  const flags = pattern.flags.replaceAll("y", "");
  return text.matchAll(new RegExp(pattern.source, flags.includes("g") ? flags : `${flags}g`));
}

function v2033NegativeOrVerifierContext(unit, match) {
  const text = unit.text;
  if (/\bsourceTruthPolicyMarkerPattern\b/.test(text)
      || /\b(?:out of scope|non-goals?|forbidden scope)\b/i.test(unit.sectionHeading ?? "")) {
    return true;
  }
  if (!match || match.index === undefined) {
    return false;
  }
  const before = v2033TargetClausePrefix(text, match.index);
  const after = text.slice(match.index + match[0].length);
  return /\b(?:negative fixtures?|tests? (?:for|proving|that)|gate (?:catches|rejects|blocks))\b/i.test(before)
    || /^\s*(?:[-*]\s*)?forbidden(?:\s+or\s+deferred)?(?:\s+dependencies?)?\s*:/i.test(before)
    || /\b(?:must not|cannot|can not|do not|does not|never|no|reject(?:s|ed)?)\b[\s\S]*$/i.test(before)
    || /\b(?:is|are)\s+not\s+(?:an?\s+)?$/i.test(before)
    || /\bwithout\s+(?:\w+\s+){0,2}$/i.test(before)
    || /^[^.;:!?]{0,120}\b(?:is|are|remains?|remain)?\s*(?:out of scope|deferred|forbidden|disabled|not supported|not implemented|not (?:a\s+)?phase\s+1 dependency)\b/i.test(after);
}

function v2033TargetClausePrefix(text, matchIndex) {
  const prefix = text.slice(0, matchIndex);
  const conjunctions = [...prefix.matchAll(/\b(?:and|but|however|yet|then)\b/gi)];
  for (const candidate of conjunctions.reverse()) {
    const candidateEnd = candidate.index + candidate[0].length;
    if (candidate[0].toLowerCase() !== "and" || v2033StartsIndependentClause(prefix.slice(candidateEnd))) {
      return prefix.slice(candidateEnd);
    }
  }
  return prefix;
}

function v2033StartsIndependentClause(text) {
  const predicate = String.raw`(?:may|can|could|must|should|will|would|is|are|was|were|does|do|did|has|have|had|supports?|accepts?|uses?|connects?|depends?|writes?|publishes?|installs?|exposes?|enables?|allows?|provides?|performs?|embeds?|operates?)`;
  return new RegExp(
    String.raw`^\s*,?\s*(?:${predicate}\b|(?:i|we|you|he|she|it|they|this|that|these|those)\s+${predicate}\b|(?:(?:the|a|an)\s+)?[a-z][a-z0-9_-]*(?:\s+[a-z][a-z0-9_-]*){0,2}\s+${predicate}\b)`,
    "i",
  ).test(text);
}

function isV2033ExcludedPath(path) {
  return path === "docs/specs/V2-033-supplemental.md"
    || path.startsWith("docs/plans/phase1-stock-import-catalog/")
    || /\.invalid\.(?:md|json|prom|txt|ya?ml)$/i.test(path);
}

export function checkV2033RequiredInvalidFixture(path, text) {
  if (text === undefined) {
    return [fail(
      "SOURCE-TRUTH-V2-033-INVALID-FIXTURE",
      `${path} is required V2-033 forbidden-scope evidence but is missing.`,
      "Restore the persistent invalid fixture.",
      [path],
    )];
  }
  const found = new Set(checkV2033ForbiddenScopeText(
    "scripts/repo/fixtures/v2-033/required-invalid-fixture-probe.md",
    text,
  ).filter((check) => check.status === "fail").map((check) => check.metadata?.forbidden_class));
  const missing = V2_033_REQUIRED_INVALID_FIXTURE.expectedFailures.filter((label) => !found.has(label));
  return [missing.length === 0
    ? pass("SOURCE-TRUTH-V2-033-INVALID-FIXTURE", `${path} proves required forbidden parser authority is rejected.`, [path], { forbidden_classes: [...found].sort() })
    : fail("SOURCE-TRUTH-V2-033-INVALID-FIXTURE", `${path} no longer proves all required forbidden parser authority.`, "Restore active invalid claims for every required class.", [path], { missing_forbidden_classes: missing })];
}

function checkV2033ScanSurface(surface) {
  const groups = new Set(surface.entries.map((entry) => entry.group));
  const missingGroups = V2_033_REQUIRED_SCAN_GROUPS.filter((group) => !groups.has(group));
  const missingFiles = V2_033_REQUIRED_ACTIVE_FILES.filter((path) => !surface.paths.includes(path));
  return [missingGroups.length === 0 && missingFiles.length === 0
    ? pass("SOURCE-TRUTH-V2-033-SCAN-SURFACE", `V2-033 forbidden-scope scanned ${surface.paths.length} exact active files across ${V2_033_REQUIRED_SCAN_GROUPS.length} groups.`, surface.paths, { scan_groups: [...groups].sort() })
    : fail("SOURCE-TRUTH-V2-033-SCAN-SURFACE", "V2-033 forbidden-scope scan surface is incomplete.", "Restore every exact active plan, implementation, runtime config, migration, route record, OpenAPI, and generated-client path.", surface.paths, { scan_groups: [...groups].sort(), missing_groups: missingGroups, missing_files: missingFiles })];
}

async function collectV2033ScanSurface(root) {
  const entries = [];
  for (const path of V2_033_REQUIRED_ACTIVE_FILES) {
    if (await pathExists(join(root, path))) {
      entries.push({ path, group: V2_033_GROUP_BY_EXACT_PATH.get(path) ?? (path.startsWith("docs/plans/") ? "active_plans" : "implementation") });
    }
  }
  for (const item of V2_033_WALK_ROOTS) {
    for (const path of await filesWithExtensions(root, item.root, item.extensions)) {
      entries.push({ path, group: item.group });
    }
  }
  const seen = new Map(entries.map((entry) => [entry.path, entry]));
  const deduped = [...seen.values()].sort((a, b) => a.path.localeCompare(b.path));
  return { entries: deduped, paths: deduped.map((entry) => entry.path) };
}

export function checkForbiddenScopeText(path, text) {
  const findings = forbiddenScopeFindings(path, text);
  if (findings.length === 0) {
    return [pass("SOURCE-TRUTH-FORBIDDEN-SCOPE", `${path} contains no active forbidden Phase 1 ERP/POS authority scope.`, [path], {
      forbidden_phrase_classes: FORBIDDEN_SCOPE_CLASSES.map((entry) => entry.label),
    })];
  }
  return findings.map((finding) => fail(
    "SOURCE-TRUTH-FORBIDDEN-SCOPE",
    `${path} introduces active forbidden V2-032 Phase 1 scope class ${finding.label} near line ${finding.line}.`,
    "Remove the active Phase 1 claim or mark the reference as out of scope, deferred, tombstoned, not Phase 1, or future accepted spec required.",
    [path],
    { forbidden_class: finding.label, line: finding.line },
  ));
}

export function checkObjectStorageReadinessText(path, text) {
  const findings = logicalScanUnits(path, text)
    .filter((unit) => !skipVerifierDefinitionUnit(path, unit.text))
    .filter((unit) => activeObjectReadinessClaim(path, unit.text))
    .map((unit) => ({ line: unit.line }));
  if (findings.length === 0) {
    return [pass("SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS", `${path} does not claim V2-029 WORM/Object Lock/KMS/sealed-download readiness under V2-032.`, [path])];
  }
  return findings.map((finding) => fail(
    "SOURCE-TRUTH-FORBIDDEN-OBJECT-READINESS",
    `${path} claims V2-029 WORM/Object Lock/KMS/sealed-download readiness near line ${finding.line}.`,
    "Keep object immutability and sealed-download readiness disabled under V2-032 until V2-052 evidence resolves it.",
    [path],
    { line: finding.line },
  ));
}

export function checkLegacyByoERPText(path, text) {
  const findings = logicalScanUnits(path, text)
    .filter((unit) => !skipVerifierDefinitionUnit(path, unit.text))
    .filter((unit) => activeLegacyFlagClaim(path, unit.text))
    .map((unit) => ({ line: unit.line }));
  if (findings.length === 0) {
    return [pass("SOURCE-TRUTH-FORBIDDEN-LEGACY-FLAG", `${path} does not use legacy byo_erp.* flags as an active V2-032 contract.`, [path])];
  }
  return findings.map((finding) => fail(
    "SOURCE-TRUTH-FORBIDDEN-LEGACY-FLAG",
    `${path} uses legacy byo_erp.* source-truth flags as active V2-032 implementation near line ${finding.line}.`,
    "Use canonical source_truth.* flags and keep legacy byo_erp.* names tombstoned or historical only.",
    [path],
    { line: finding.line },
  ));
}

function checkPrivacyText(path, text) {
  const classes = isReleaseOrFixture(path) ? sensitiveClasses(textForPrivacyScan(path, text)) : [];
  if (classes.length === 0) {
    return [pass("SOURCE-TRUTH-FORBIDDEN-PRIVACY", `${path} contains no raw import, provider, object-key, signed-URL, Indian PII, or payment fixture values in Slice 06 evidence.`, [path], {
      privacy_scan_classes: PRIVACY_CLASSES.map((entry) => entry.label),
    })];
  }
  return [fail(
    "SOURCE-TRUTH-FORBIDDEN-PRIVACY",
    `${path} contains raw or sensitive evidence classes in Slice 06 review/fixture output.`,
    "Replace with safe refs, class names, or synthetic non-sensitive values.",
    [path],
    { privacy_scan_classes: classes },
  )];
}

async function checkPackageScript(root) {
  const path = "package.json";
  const text = await readTextIfExists(root, path);
  if (text === undefined) {
    return [fail("SOURCE-TRUTH-FORBIDDEN-PACKAGE-SCRIPT", "package.json is missing; cannot prove source-truth:forbidden-scope wiring.", "Restore package.json with the Slice 06 package script.", [path])];
  }
  let pkg;
  try {
    pkg = JSON.parse(text);
  } catch (error) {
    return [fail("SOURCE-TRUTH-FORBIDDEN-PACKAGE-SCRIPT", `package.json is not valid JSON: ${error.message}`, "Restore valid package.json.", [path])];
  }
  const actual = pkg?.scripts?.["source-truth:forbidden-scope"];
  const expected = "node --experimental-strip-types scripts/repo/source-truth-forbidden-scope-gate.ts";
  return [actual === expected
    ? pass("SOURCE-TRUTH-FORBIDDEN-PACKAGE-SCRIPT", "package.json exposes source-truth:forbidden-scope with the Slice 06 gate command.", [path])
    : fail("SOURCE-TRUTH-FORBIDDEN-PACKAGE-SCRIPT", "package.json does not expose the Slice 06 source-truth:forbidden-scope command.", `Set source-truth:forbidden-scope to ${expected}.`, [path], { actual })];
}

async function checkChecklist(root, surface) {
  const text = await readTextIfExists(root, CHECKLIST_PATH);
  if (text === undefined) {
    return [fail("SOURCE-TRUTH-FORBIDDEN-CHECKLIST", `${CHECKLIST_PATH} is missing.`, "Add the Slice 06 reviewer checklist.", [CHECKLIST_PATH])];
  }
  const normalized = normalize(text);
  const required = [
    "scanned files",
    "docs",
    "routes",
    "migrations",
    "openapi",
    "generated clients",
    "fixtures",
    "scripts",
    "release evidence",
    "allowed historical references",
    "out of scope",
    "deferred",
    "future accepted spec required",
    "no live pos/erp transport",
    "no live tally",
    "no od bc",
    "no local-agent integration",
    "no public erp endpoint",
    "no connector marketplace",
    "no adapter registry",
    "no source certification platform",
    "no pos writeback",
    "no voucher push",
    "no erp stock mutation",
    "no frappe",
    "no erpnext",
    "no posnext",
    "no checkout dependency on pos data",
    "no ai direct publish",
    "no v2-029 worm/object lock/kms/sealed-download readiness claim",
    "no active byo_erp.* source-truth contract",
  ];
  const missing = required.filter((phrase) => !normalized.includes(phrase));
  const missingPaths = surface.paths.filter((path) => !text.includes(path));
  return [missing.length === 0 && missingPaths.length === 0
    ? pass("SOURCE-TRUTH-FORBIDDEN-CHECKLIST", `${CHECKLIST_PATH} covers exact scan files, allowed references, and absence reasons for every forbidden Slice 06 item.`, [CHECKLIST_PATH])
    : fail("SOURCE-TRUTH-FORBIDDEN-CHECKLIST", `${CHECKLIST_PATH} is missing forbidden-scope reviewer checklist entries.`, "Add exact scanned files, allowed historical references, and absence reasons for every forbidden scope item.", [CHECKLIST_PATH], { missing, missing_paths: missingPaths })];
}

async function checkRequiredFixtures(root) {
  const checks = [];
  for (const fixture of REQUIRED_FIXTURES) {
    const text = await readTextIfExists(root, fixture.path);
    if (text === undefined) {
      checks.push(fail("SOURCE-TRUTH-FORBIDDEN-FIXTURE", `${fixture.path} is missing.`, "Restore the required Slice 06 fixture.", [fixture.path]));
      continue;
    }
    const forbidden = checkForbiddenScopeText(fixture.path, text).filter((check) => check.status === "fail");
    const object = checkObjectStorageReadinessText(fixture.path, text).filter((check) => check.status === "fail");
    const legacy = checkLegacyByoERPText(fixture.path, text).filter((check) => check.status === "fail");
    if (fixture.forbiddenClasses.length === 0) {
      const ok = forbidden.length === 0 && object.length === 0 && legacy.length === 0;
      checks.push(ok
        ? pass("SOURCE-TRUTH-FORBIDDEN-FIXTURE", `${fixture.path} proves deferred historical references remain allowed only in safe contexts.`, [fixture.path])
        : fail("SOURCE-TRUTH-FORBIDDEN-FIXTURE", `${fixture.path} should be valid but produced forbidden-scope failures.`, "Mark deferred references out of Phase 1 or remove active claims.", [fixture.path], { failures: [...forbidden, ...object, ...legacy].map((check) => check.code) }));
      continue;
    }
    const foundClasses = new Set(forbidden.map((check) => check.metadata?.forbidden_class));
    const missingClasses = fixture.forbiddenClasses.filter((label) => !foundClasses.has(label));
    const objectOk = !fixture.objectReadiness || object.length > 0;
    checks.push(missingClasses.length === 0 && objectOk
      ? pass("SOURCE-TRUTH-FORBIDDEN-FIXTURE", `${fixture.path} proves active forbidden scope is rejected for ${fixture.forbiddenClasses.join(", ")}${fixture.objectReadiness ? " and object readiness" : ""}.`, [fixture.path])
      : fail("SOURCE-TRUTH-FORBIDDEN-FIXTURE", `${fixture.path} does not prove all required forbidden-scope failures.`, "Restore active invalid fixture prose for the required forbidden classes.", [fixture.path], { missing_forbidden_classes: missingClasses, object_readiness_detected: object.length > 0 }));
  }
  return checks;
}

async function checkInvalidFixtureEvidence(root, surface) {
  const checks = [];
  for (const path of surface.paths.filter((entry) => isInvalidFixturePath(entry))) {
    const text = await readTextIfExists(root, path);
    if (text === undefined) {
      checks.push(fail("SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE", `${path} is listed in the scan surface but is missing.`, "Restore or remove the invalid fixture from the Slice 06 scan surface.", [path]));
      continue;
    }

    const privacy = checkPrivacyText(path, text).filter((check) => check.status === "fail");
    if (privacy.length > 0) {
      checks.push(...privacy);
      continue;
    }

    const evidenceFailures = invalidFixtureFailureLabels(path, text);
    checks.push(pass(
      "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE",
      evidenceFailures.length > 0
        ? `${path} is path-scoped negative evidence for ${evidenceFailures.join(", ")} and contains no private fixture values.`
        : `${path} is path-scoped invalid-fixture evidence for another source-truth gate and contains no Slice 06 forbidden-scope or private fixture values.`,
      [path],
      {
        invalid_fixture_failures: evidenceFailures,
      },
    ));
  }
  return checks;
}

async function checkAdditionalRequiredInvalidFixtures(root) {
  const checks = [];
  for (const fixture of ADDITIONAL_REQUIRED_INVALID_FIXTURES) {
    const text = await readTextIfExists(root, fixture.path);
    if (text === undefined) {
      checks.push(fail(
        "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE",
        `${fixture.path} is required for Slice 06 path-scoped invalid-fixture evidence but is missing.`,
        "Restore the invalid fixture so deletion or rename cannot silently shrink forbidden-scope evidence.",
        [fixture.path],
        { required_invalid_fixture: true },
      ));
      continue;
    }

    const found = new Set(invalidFixtureFailureLabels(fixture.path, text));
    const missing = fixture.expectedFailures.filter((label) => !found.has(label));
    if (missing.length === 0) {
      continue;
    }
    checks.push(fail(
      "SOURCE-TRUTH-FORBIDDEN-INVALID-FIXTURE",
      `${fixture.path} no longer proves its required invalid fixture semantics.`,
      "Restore the expected forbidden-scope or flow-authority failure content in the invalid fixture.",
      [fixture.path],
      {
        required_invalid_fixture: true,
        missing_invalid_fixture_failures: missing,
        invalid_fixture_failures: [...found],
      },
    ));
  }
  return checks;
}

function invalidFixtureFailureLabels(path, text) {
  const labels = [
    ...checkForbiddenScopeText(path, text),
    ...checkObjectStorageReadinessText(path, text),
    ...checkLegacyByoERPText(path, text),
  ]
    .filter((check) => check.status === "fail")
    .map((check) => check.metadata?.forbidden_class ?? check.code);

  labels.push(...flowInvalidFixtureFailureLabels(path, text));
  return [...new Set(labels)];
}

function flowInvalidFixtureFailureLabels(path, text) {
  if (path !== "scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json") {
    return [];
  }
  let fixture;
  try {
    fixture = JSON.parse(text);
  } catch {
    return [];
  }
  const cases = Array.isArray(fixture?.cases) ? fixture.cases : [];
  const labels = [];
  if (cases.some((entry) => entry?.current_state === "source_evidence_staged" && entry?.proposed_action === "checkout_authority" && entry?.expected?.guardrail_code === "guardrail.staged_row_not_checkout_authority")) {
    labels.push("flow.staged_row_not_checkout_authority");
  }
  if (cases.some((entry) => entry?.attempted_authority_source === "live_pos_checkout_authority" && entry?.proposed_action === "feature_flag_update" && entry?.expected?.guardrail_code === "guardrail.domain_guard_cannot_weaken_security")) {
    labels.push("flow.live_pos_domain_guard");
  }
  return labels;
}

function checkScanSurface(surface) {
  const groups = new Set(surface.entries.map((entry) => entry.group));
  const missingGroups = REQUIRED_SCAN_GROUPS.filter((group) => !groups.has(group));
  const missingFiles = STATIC_SCAN_FILES.filter((path) => !surface.paths.includes(path));
  return [missingGroups.length === 0 && missingFiles.length === 0
    ? pass("SOURCE-TRUTH-FORBIDDEN-SCAN-SURFACE", `source-truth forbidden-scope scanned ${surface.paths.length} files across ${REQUIRED_SCAN_GROUPS.length} required groups.`, surface.paths, { scan_groups: [...groups].sort() })
    : fail("SOURCE-TRUTH-FORBIDDEN-SCAN-SURFACE", "source-truth forbidden-scope scan surface is incomplete.", "Include docs, routes, migrations, OpenAPI, generated clients, fixtures, scripts, and release evidence.", surface.paths, { scan_groups: [...groups].sort(), missing_groups: missingGroups, missing_files: missingFiles })];
}

async function collectScanSurface(root) {
  const entries = [];
  for (const path of STATIC_SCAN_FILES) {
    if (await pathExists(join(root, path))) {
      entries.push({ path, group: GROUP_BY_EXACT_PATH.get(path) ?? "docs" });
    }
  }
  for (const fixture of REQUIRED_FIXTURES) {
    if (await pathExists(join(root, fixture.path))) {
      entries.push({ path: fixture.path, group: "fixtures" });
    }
  }
  for (const item of WALK_ROOTS) {
    for (const path of await filesWithExtensions(root, item.root, item.extensions)) {
      entries.push({ path, group: item.group });
    }
  }
  const seen = new Map();
  for (const entry of entries) {
    if (!seen.has(entry.path)) {
      seen.set(entry.path, entry);
    }
  }
  const deduped = [...seen.values()].sort((a, b) => a.path.localeCompare(b.path));
  return { entries: deduped, paths: deduped.map((entry) => entry.path) };
}

async function filesWithExtensions(root, relativeRoot, extensions) {
  const fullRoot = join(root, relativeRoot);
  if (!await pathExists(fullRoot)) {
    return [];
  }
  const out = [];
  await walk(fullRoot, async (fullPath, dirent) => {
    if (dirent.isFile() && extensions.includes(extname(dirent.name)) && !dirent.name.endsWith("_test.go")) {
      out.push(relative(root, fullPath).replaceAll("\\", "/"));
    }
  });
  return out.sort();
}

async function walk(dir, visit) {
  for (const dirent of await readdir(dir, { withFileTypes: true })) {
    const path = join(dir, dirent.name);
    if (dirent.isDirectory()) {
      await walk(path, visit);
      continue;
    }
    await visit(path, dirent);
  }
}

function forbiddenScopeFindings(path, text) {
  const findings = [];
  for (const unit of logicalScanUnits(path, text)) {
    if (skipVerifierDefinitionUnit(path, unit.text)) {
      continue;
    }
    for (const entry of FORBIDDEN_SCOPE_CLASSES) {
      if (entry.pattern.test(unit.text) && ACTIVE_MODAL_PATTERN.test(unit.text) && !safeContextForClass(entry, unit.text, unit.safeSection)) {
        findings.push({ label: entry.label, line: unit.line });
      }
    }
  }
  return dedupeFindings(findings);
}

function logicalScanUnits(path, text) {
  const lines = text.split(/\r?\n/);
  const units = [];
  let safeSection = false;
  let sectionHeading = "";
  const scriptLike = isScriptPath(path);
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index];
    if (line.trim() === "") {
      continue;
    }
    const heading = line.trim();
    if (/^#{1,6}\s+/.test(heading)) {
      sectionHeading = heading;
      safeSection = SAFE_SECTION_HEADING_PATTERN.test(heading);
      units.push({ line: index + 1, text: line, safeSection, sectionHeading });
      continue;
    }
    let unit = line;
    let end = index;
    if (!scriptLike && (/^\s*(?:[-*]|\d+[.)])\s+/.test(line) || isParagraphLine(line))) {
      while (end + 1 < lines.length && isContinuationLine(lines[end + 1])) {
        end += 1;
        unit += ` ${lines[end].trim()}`;
      }
    }
    for (const sentence of splitLogicalUnit(unit)) {
      units.push({ line: index + 1, text: sentence, safeSection, sectionHeading });
    }
    index = end;
  }
  return units;
}

function splitLogicalUnit(text) {
  return text
    .split(/(?<=[.!?;])\s+/)
    .flatMap((item) => item.split(/\b(?:but|however|yet)\b/i))
    .map((item) => item.trim())
    .filter(Boolean);
}

function isParagraphLine(line) {
  const trimmed = line.trim();
  return trimmed !== "" && !/^#{1,6}\s+/.test(trimmed) && !/^\s*\|/.test(trimmed) && !/^\s*```/.test(trimmed);
}

function isContinuationLine(line) {
  const trimmed = line.trim();
  return trimmed !== "" && !/^#{1,6}\s+/.test(trimmed) && !/^\s*(?:[-*]|\d+[.)])\s+/.test(line) && !/^\s*\|/.test(trimmed) && !/^\s*```/.test(trimmed);
}

function safeContext(text, sectionIsSafe = false) {
  if (!sectionIsSafe && !SAFE_CONTEXT_PATTERN.test(text)) {
    return false;
  }
  return !/\b(?:may|can|must|should|will)\s+(?:use|query|depend|enable|implement|support|activate|ship|include|push|mutate|publish|write)\s+[^.\n]*(?:live\s+(?:pos|erp)|public\s+erp|ai\s+direct\s+publish)\b/i.test(text);
}

function safeContextForClass(entry, text, sectionIsSafe = false) {
  if (activeClaimForClass(entry, text)) {
    return false;
  }
  if (SAFE_REQUIREMENT_CONTEXT_PATTERN.test(text)) {
    return true;
  }
  return safeContext(text, sectionIsSafe);
}

function activeObjectReadinessClaim(path, text) {
  return splitActiveClaimClauses(text).some((clause) => {
    if (!OBJECT_READINESS_PATTERN.test(clause) || !OBJECT_ACTIVE_CLAIM_PATTERN.test(clause)) {
      return false;
    }
    if (SAFE_REQUIREMENT_CONTEXT_PATTERN.test(clause) || NEGATIVE_CONTEXT_PATTERN.test(clause)) {
      return false;
    }
    if (safeContext(clause)) {
      return false;
    }
    if (path === V2_052_OBJECT_LOCK_DISABLED_PATH && !/\bV2-032\b/i.test(clause)) {
      return false;
    }
    if (isV2032ObjectReadinessSurface(path)) {
      return true;
    }
    return /\b(?:V2-0(?:29|32)|phase\s+1|source[-_ ]truth|production\s+readiness)\b/i.test(clause);
  });
}

function isV2032ObjectReadinessSurface(path) {
  return path === "docs/specs/V2-029-upload-service.md"
    || path === "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md"
    || path.startsWith("docs/plans/V2-032/")
    || path.startsWith("docs/release/production-readiness/v2-032/");
}

function activeLegacyFlagClaim(path, text) {
  return splitActiveClaimClauses(text).some((clause) => {
    if (!LEGACY_FLAG_PATTERN.test(clause)) {
      return false;
    }
    if (SAFE_REQUIREMENT_CONTEXT_PATTERN.test(clause) || NEGATIVE_CONTEXT_PATTERN.test(clause) || safeContext(clause)) {
      return false;
    }
    if (isRuntimeSurfacePath(path)) {
      return true;
    }
    return /\b(?:active|runtime|contract|uses?|enabled|source[-_ ]truth|phase\s+1|V2-032)\b/i.test(clause);
  });
}

function activeClaimForClass(entry, text) {
  const pattern = sourceWithoutBoundaries(entry.pattern);
  const activeBefore = new RegExp(String.raw`\b(?:phase\s+1|v2-032|active\s+phase\s+1)[^.\n]*(?:${ACTIVE_ACTION_PATTERN.source})[^.\n]*(?:${pattern})\b`, "i");
  const activeAfter = new RegExp(String.raw`\b(?:${pattern})[^.\n]*(?:${ACTIVE_STATE_PATTERN.source}|(?:${ACTIVE_ACTION_PATTERN.source})[^.\n]*(?:phase\s+1|v2-032))\b`, "i");
  const modalAction = new RegExp(String.raw`\b(?:may|can|must|should|will)\s+(?:${ACTIVE_ACTION_PATTERN.source})[^.\n]*(?:${pattern})\b`, "i");
  return splitActiveClaimClauses(text).some((clause) => {
    if (SAFE_REQUIREMENT_CONTEXT_PATTERN.test(clause) || NEGATIVE_CONTEXT_PATTERN.test(clause)) {
      return false;
    }
    return activeBefore.test(clause) || activeAfter.test(clause) || modalAction.test(clause);
  });
}

function sourceWithoutBoundaries(pattern) {
  return pattern.source.replaceAll("\\b", "");
}

function splitActiveClaimClauses(text) {
  return text
    .split(/\b(?:but|however|yet)\b|[;,]/i)
    .map((clause) => clause.trim())
    .filter(Boolean);
}

function dedupeFindings(findings) {
  const seen = new Set();
  return findings.filter((finding) => {
    const key = `${finding.label}:${finding.line}`;
    if (seen.has(key)) {
      return false;
    }
    seen.add(key);
    return true;
  });
}

function skipActiveScan(path) {
  return /\.invalid\.(?:md|json|prom|txt|ya?ml)$/i.test(path);
}

function isInvalidFixturePath(path) {
  return path.startsWith("scripts/repo/fixtures/v2-032/") && /\.invalid\.(?:md|json|prom|txt|ya?ml)$/i.test(path);
}

function isRuntimeSurfacePath(path) {
  return !/^(?:docs\/|scripts\/repo\/fixtures\/)/.test(path);
}

function isScriptPath(path) {
  return /\.(?:ts|mjs|js)$/i.test(path);
}

function skipVerifierDefinitionUnit(path, text) {
  if (!isScriptPath(path)) {
    return false;
  }
  const trimmed = text.trim();
  return /^(?:const|let|var)\s+(?:FORBIDDEN|ACTIVE|SAFE|OBJECT|LEGACY|PRIVACY|VPA)_/.test(trimmed)
    || /^(?:\{?\s*)?(?:label|pattern):/.test(trimmed)
    || /\b(?:FORBIDDEN_SCOPE_CLASSES|PRIVACY_CLASSES|SAFE_REF_FORBIDDEN_EXAMPLES|SAFE_CONTEXT_PATTERN|ACTIVE_MODAL_PATTERN|ACTIVE_ACTION_PATTERN|ACTIVE_STATE_PATTERN)\b/.test(trimmed)
    || /new RegExp|String\.raw|RegExp\(/.test(trimmed)
    || (/^["'`].*["'`],?$/.test(trimmed) && /\b(?:byo_erp\.|WORM|Object\s+Lock|KMS|sealed[-\s]?download|live\s+(?:POS|ERP|Tally)|ODBC|local-agent|public\s+ERP|connector marketplace|adapter registry|source certification|POS writeback|voucher push|ERP stock mutation|Frappe|ERPNext|POSNext|AI direct publish)\b/i.test(trimmed));
}

function isReleaseOrFixture(path) {
  return path.startsWith("docs/release/production-readiness/v2-032/") || path.startsWith("scripts/repo/fixtures/v2-032/");
}

function sensitiveClasses(text) {
  return PRIVACY_CLASSES
    .filter((entry) => entry.pattern.test(text))
    .map((entry) => entry.label);
}

function textForPrivacyScan(path, text) {
  if (!path.endsWith(".json")) {
    return text;
  }
  try {
    const parsed = JSON.parse(stripUtf8Bom(text));
    if (parsed?.schema_version !== "gate-output.v1") {
      return text;
    }
    return stripPrivacyClassLabels(JSON.stringify(stripGateOutputMetadataForPrivacyScan(parsed)));
  } catch {
    return text;
  }
}

function textForActiveScopeScan(path, text) {
  if (!path.endsWith(".json")) {
    return text;
  }
  try {
    const parsed = JSON.parse(stripUtf8Bom(text));
    if (parsed?.schema_version === "gate-output.v1") {
      return "";
    }
  } catch {
    return text;
  }
  return text;
}

function textForV2033ActiveScopeScan(path, text) {
  if (!path.startsWith("packages/api-contracts/openapi/")) {
    return textForActiveScopeScan(path, text);
  }
  try {
    const parsed = JSON.parse(stripUtf8Bom(text));
    const paths = Object.fromEntries(Object.entries(parsed?.paths ?? {}).filter(([route, pathItem]) =>
      route.includes("/imports/parse-runs")
      || /\/(?:erp|tally|odbc)(?:\/|$)/i.test(route)
      || /\b(?:erp_import|createERPImport|V2-048|v2_048)\b/i.test(JSON.stringify(pathItem)),
    ));
    const schemas = Object.fromEntries(Object.entries(parsed?.components?.schemas ?? {}).filter(([name]) => /^(?:Create)?ImportParseRun/.test(name)));
    return JSON.stringify({ paths, components: { schemas } }, null, 2);
  } catch {
    return text;
  }
}

function stripUtf8Bom(text) {
  return typeof text === "string" ? text.replace(/^\uFEFF/, "") : text;
}

function stripPrivacyClassLabels(text) {
  let cleaned = text;
  for (const { label } of PRIVACY_CLASSES) {
    for (const variant of [label, label.replaceAll("_", " "), label.replaceAll("_", "-")]) {
      cleaned = cleaned.replace(new RegExp(escapeRegExp(variant), "gi"), "");
    }
  }
  return cleaned;
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function stripGateOutputMetadataForPrivacyScan(value) {
  if (Array.isArray(value)) {
    return value.map(stripGateOutputMetadataForPrivacyScan);
  }
  if (!value || typeof value !== "object") {
    return value;
  }
  const out = {};
  for (const [key, child] of Object.entries(value)) {
    if (["privacy_scan_classes", "forbidden_phrase_classes", "required_phrase_groups"].includes(key)) {
      continue;
    }
    out[key] = stripGateOutputMetadataForPrivacyScan(child);
  }
  return out;
}

function normalize(text) {
  return text.toLowerCase().replaceAll("`", "").replace(/o\.?d\.?b\.?c/g, "od bc").replace(/\s+/g, " ");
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

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

export function defaultOutputPathForSpec(spec) {
  return spec.toUpperCase() === "V2-033"
    ? "docs/release/production-readiness/v2-033/evidence/source-truth-forbidden-scope.json"
    : undefined;
}

async function writeOutputIfRequested(output, spec) {
  const outPath = valueAfter("--out") ?? defaultOutputPathForSpec(spec);
  if (!outPath) {
    return;
  }
  const fullPath = join(process.cwd(), outPath);
  await mkdir(dirname(fullPath), { recursive: true });
  await writeFile(fullPath, `${JSON.stringify(output, null, 2)}\n`);
}

async function main() {
  const spec = valueAfter("--spec") ?? "V2-032";
  const checks = await collectSourceTruthForbiddenScopeChecks(process.cwd(), spec);
  const v2033 = spec.toUpperCase() === "V2-033";
  const formatted = {
    ...formatGateOutput("source-truth:forbidden-scope", checks, {
      owner: OWNER,
      artifacts: v2033 ? [
        { path: "docs/plans/V2-033", privacy_classification: "internal_operational" },
        { path: "services/core/internal/importparser", privacy_classification: "internal_operational" },
      ] : [
        { path: "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md", privacy_classification: "internal_operational" },
        { path: "scripts/repo/fixtures/v2-032", privacy_classification: "internal_operational" },
      ],
    }),
    ...(v2033 ? { spec_id: "V2-033" } : {}),
  };
  const output = v2033
    ? await bindGateOutputToGitCommit(formatted, process.cwd())
    : formatted;
  await writeOutputIfRequested(output, spec);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("source-truth:forbidden-scope", [fail(
      "SOURCE-TRUTH-FORBIDDEN-GATE-ERROR",
      error.message,
      "Fix source-truth forbidden-scope gate execution.",
      ["scripts/repo/source-truth-forbidden-scope-gate.ts"],
    )], { owner: OWNER });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
