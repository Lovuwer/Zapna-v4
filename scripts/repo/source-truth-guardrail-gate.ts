import { access, mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import { dirname, join, relative } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { collectSourceTruthFlowChecks } from "./source-truth-flow-gate.ts";
import { collectSourceTruthForbiddenScopeChecks } from "./source-truth-forbidden-scope-gate.ts";

const OWNER = "Platform/SRE";

const GENERAL_AUTHORITY_PHRASES = [
  {
    label: "zapna_published_catalog_authority",
    alternatives: [
      "Zapna published catalog and stock are the online commerce authority",
      "Zapna published catalog and stock are the checkout authority",
    ],
  },
  {
    label: "non_authority_inputs",
    alternatives: [
      "Uploads, parser rows, Gemini suggestions, POS files, search projections, app caches, and notification hints are not authority",
      "Pending uploads, staged rows, POS files, Gemini suggestions, search documents, and client caches are not checkout authority",
    ],
  },
  {
    label: "approval_required_before_publish",
    alternatives: [
      "Operator/backend approval through V2-025 is the only path to publish",
      "V2-025 is the only Phase 1 publish gate",
      "protected publish pipeline applies approved rows",
    ],
  },
  {
    label: "pending_import_invisible",
    alternatives: [
      "pending imports remain invisible to customers",
      "pending uploads have no customer effect",
      "pending suggestions are invisible",
      "staged rows are invisible to customers",
    ],
  },
  {
    label: "source_evidence_only",
    alternatives: [
      "Source files and staged rows are evidence only",
      "uploaded stock data is import evidence",
      "source files are evidence, not checkout authority",
    ],
  },
];

const AUTHORITY_DOCUMENTS = [
  {
    path: "docs/specs/V2-029-upload-service.md",
    phraseGroups: [
      phrase("upload_metadata_handoff", "hands safe upload references to V2-033 parsing and V2-025 publish review"),
      phrase("upload_not_publish", "V2-029 does not parse stock rows, map columns, approve catalog changes, or publish listings"),
      phrase("upload_pending_not_checkout", "checkout uses already published V2-024 catalog and stock"),
    ],
  },
  {
    path: "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
    phraseGroups: [
      phrase("parser_not_external_authority", "V2-033 does not publish catalog records and does not connect to any external POS or ERP"),
      phrase("staged_not_approved", "staged does not mean approved"),
      phrase("staged_rows_invisible", "staged rows are invisible to customers"),
    ],
  },
  {
    path: "docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md",
    phraseGroups: [
      phrase("gemini_never_source_truth", "Gemini output is never source of truth"),
      phrase("approval_only_publish_path", "Operator/backend approval through V2-025 is the only path to publish catalog, price, or stock changes"),
      phrase("mapping_pending_invisible", "pending suggestions are invisible"),
    ],
  },
  {
    path: "docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md",
    phraseGroups: [
      phrase("only_phase1_publish_gate", "V2-025 is the only Phase 1 publish gate"),
      phrase("inputs_cannot_publish_without_pipeline", "AI suggestions, parser output, source files, and POS data cannot publish without this pipeline"),
      phrase("approved_not_visible_until_apply", "not customer-visible until apply commits"),
    ],
  },
  {
    path: "docs/specs/V2-024-universal-catalog-data-model.md",
    phraseGroups: [
      phrase("catalog_checkout_authority", "Zapna published catalog and stock are the checkout authority for Phase 1"),
      phrase("pending_inputs_not_authority", "Pending uploads, staged rows, POS files, Gemini suggestions, search documents, and client caches are not checkout authority"),
      phrase("checkout_snapshots_published_only", "Checkout snapshots are created from published Zapna records only"),
    ],
  },
  {
    path: "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md",
    phraseGroups: [
      phrase("zapna_online_source_truth", "After approval and publish, Zapna is the online source of truth"),
      phrase("checkout_uses_published_only", "Require checkout to use Zapna published catalog and stock only"),
      phrase("pending_never_checkout_authority", "Pending uploads, staged rows, and AI suggestions are never customer checkout authority"),
    ],
  },
  {
    path: "docs/specs/00-phase1-workflow-map.md",
    phraseGroups: [
      phrase("workflow_online_authority", "Zapna published catalog and stock are the online commerce authority after V2-025 approved apply into V2-024"),
      phrase("workflow_inputs_not_authority", "Uploads, parser rows, Gemini suggestions, POS files, search projections, app caches, and notification hints are not authority"),
      phrase("workflow_checkout_revalidates", "checkout revalidate"),
    ],
  },
];

const ACTIVE_PHASE1_PLAN_ROOTS = [
  "docs/plans/V2-004",
  "docs/plans/V2-024",
  "docs/plans/V2-025",
  "docs/plans/V2-026",
  "docs/plans/V2-029",
  "docs/plans/V2-032",
  "docs/plans/V2-033",
  "docs/plans/V2-035",
  "docs/plans/V2-048-feature-flags-kill-switches",
  "docs/plans/V2-050",
  "docs/plans/phase1-stock-import-catalog",
];

const ACTIVE_PHASE1_SPEC_PATHS = [
  "docs/specs/00-phase1-workflow-map.md",
  "docs/specs/V2-003-reservation-saga.md",
  "docs/specs/V2-010-customer-expo-app-foundation.md",
  "docs/specs/V2-011-notifications-module-msg91-twilio-fcm-mailgun.md",
  "docs/specs/V2-012-razorpay-full-integration.md",
  "docs/specs/V2-013-operator-dashboard-base.md",
  "docs/specs/V2-014-mapmyindia-geocoding-osrm-routing-and-polygon-editor.md",
  "docs/specs/V2-015-rider-expo-app-location-assignment-otp-and-battery-safe-delivery.md",
  "docs/specs/V2-016-picker-expo-app-device-pairing-picking-substitution-and-handoff.md",
  "docs/specs/V2-017-onboarding-acts-1-6-and-reconciliation-gate.md",
  "docs/specs/V2-018-catalog-meilisearch-outbox.md",
  "docs/specs/V2-024-universal-catalog-data-model.md",
  "docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md",
  "docs/specs/V2-028-express-delivery-and-scheduled-delivery.md",
  "docs/specs/V2-029-upload-service.md",
  "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md",
  "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
  "docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md",
  "docs/specs/V2-037-byo-erp-onboarding-act-connect-existing-erp-sub-project-f.md",
];

const RELEASE_EVIDENCE_ROOTS = [
  "docs/release/production-readiness/v2-032",
  "docs/release/v2-032",
];
const FORBIDDEN_SCOPE_CHECKLIST_PATH = "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md";

const ACTIVE_LIVE_POS_CHECKOUT_SOURCE_CLAIM = String.raw`(?:phase\s+1[^.;\n]*(?:will\s+)?(?:use|uses)\s+live\s+(?:pos|erp)[^.;\n]*checkout|phase\s+1[^.;\n]*checkout\s+(?:source|route|dependency|authority)\s+(?:is|uses?|comes\s+from)\s+live\s+(?:pos|erp)|phase\s+1[^.;\n]*checkout\s+(?:rel(?:y|ies)|depends?)\s+on\s+live\s+(?:pos|erp)(?:\s+(?:apis?|endpoints?))?(?:[^.;\n]*publicly)?|phase\s+1[^.;\n]*(?:will\s+)?routes?\s+checkout\s+through\s+live\s+(?:pos|erp)|phase\s+1[^.;\n]*(?:rel(?:y|ies)|depends?)\s+on\s+live\s+(?:pos|erp)[^.;\n]*checkout|phase\s+1[^.;\n]*(?:needs?|requires?)\s+live\s+(?:pos|erp)\s+(?:checkout\s+)?(?:source|route|dependency|authority)(?:\s+for\s+checkout)?|phase\s+1[^.;\n]*(?:includes?|uses?|requires?|needs?)\s+live\s+(?:pos|erp)\s+checkout(?:\s+(?:source|route|dependency|authority))?|phase\s+1[^.;\n]*live\s+(?:pos|erp)\s+checkout(?:\s+(?:source|route|dependency|authority))?\s+(?:is\s+)?(?:in\s+scope|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1)|phase\s+1[^.;\n]*live\s+(?:pos|erp)\s+checkout\s+(?:source|route|dependency|authority)\s+(?:is\s+)?(?:needed|required|necessary|essential)\s+for\s+checkout|phase\s+1[^.;\n]*(?:source|route|dependency|authority)\s+for\s+checkout\s+(?:is|uses?|comes\s+from)\s+live\s+(?:pos|erp)|live\s+(?:pos|erp)\s+checkout\s+(?:source|route|dependency|authority)\s+(?:is\s+)?(?:needed|required|necessary|essential)\s+for\s+phase\s+1)`;
const ACTIVE_PUBLIC_ERP_ENDPOINT_CLAIM = String.raw`(?:phase\s+1[^.;\n]*(?:publicly\s+exposes?\s+erp\s+endpoints?|exposes?\s+erp\s+endpoints?\s+to\s+the\s+public|allows?\s+public\s+erp\s+access|(?:requires?|grants?|needs?)\s+public\s+erp\s+(?:exposure|access)|(?:requires?|needs?)\s+public[-\s]?facing\s+erp\s+(?:endpoints?|apis?|access|exposure)|(?:depends?|rel(?:y|ies))\s+on\s+public\s+erp\s+(?:access|exposure)(?:\s+for\s+checkout)?|includes?\s+public\s+erp\s+(?:access|exposure)|public\s+erp\s+(?:access|exposure)\s+(?:is\s+)?(?:in\s+scope|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1)|public\s+erp\s+(?:access|exposure)\s+(?:is\s+)?(?:needed|required|necessary|essential)\s+for\s+checkout|(?:access|exposure)\s+(?:for|to)\s+public\s+erp(?:\s+checkout)?\s+(?:is\s+)?(?:needed|required|necessary|essential|in\s+scope|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1)|public\s+erp\s+(?:access|exposure)\s+through\s+checkout|erp\s+(?:endpoints?|apis?)\s+(?:is|are)\s+(?:exposed\s+publicly|publicly\s+(?:exposed|accessible)|accessible\s+to\s+the\s+public|public)|public[-\s]?facing\s+erp\s+(?:endpoints?|apis?|access|exposure)\s+(?:is|are)?\s*(?:in\s+scope|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1|(?:needed|required|necessary|essential)\s+for\s+checkout))|public[-\s]?facing\s+erp\s+(?:endpoints?|apis?|access|exposure)\s+(?:is|are)?\s*(?:(?:needed|required|necessary|essential)\s+for\s+phase\s+1|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1)|public\s+(?:access|exposure)\s+to\s+erp\s+endpoints?\s+(?:is\s+)?(?:needed|required|necessary|essential)\s+for\s+phase\s+1|erp\s+endpoints?\s+(?:is|are)\s+public(?:ly)?(?:\s+exposed)?|erp\s+(?:access|exposure)\s+(?:is\s+)?public\s+in\s+phase\s+1|public\s+erp\s+(?:access|exposure)\s+(?:is\s+)?(?:needed|required|necessary|essential)\s+for\s+phase\s+1)`;

const FORBIDDEN_SCOPE_CLASSES = [
  {
    label: "live_pos_checkout_authority",
    pattern: new RegExp(String.raw`\b(?:live\s+(?:pos|erp)\s+checkout\s+authority|checkout\s+(?:may|can|must|should|will|uses?|queries?|depends?)\s+[^.\n]*(?:live\s+)?(?:pos|erp)|customer\s+checkout\s+dependency\s+on\s+pos\s+data|${ACTIVE_LIVE_POS_CHECKOUT_SOURCE_CLAIM})\b`, "i"),
  },
  {
    label: "ai_direct_publish",
    pattern: /\b(?:ai\s+direct\s+publish|gemini\s+(?:may|can|must|should|will)?\s*direct\s+publish|ai\s+publish\s+authority|ai\s+output\s+(?:may|can|must|should|will)\s+publish)\b/i,
  },
  {
    label: "local_agent_integration",
    pattern: /\b(?:local-agent\s+integration|local-agent\s+work|local\s+agent\s+integration|on-prem\s+agent)\b/i,
  },
  {
    label: "connector_marketplace",
    pattern: /\b(?:connector\s+marketplace|adapter\s+marketplace|adapter\s+registry|source\s+certification\s+platform)\b/i,
  },
  {
    label: "public_erp_endpoints",
    pattern: new RegExp(String.raw`\b(?:public\s+erp\s+endpoints?|${ACTIVE_PUBLIC_ERP_ENDPOINT_CLAIM})\b`, "i"),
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
  { label: "payment_identifier", pattern: new RegExp(String.raw`\b(?:(?:pay|rfnd)_[a-z0-9]{8,}|razorpay_payment_id|razorpay_order_id|${VPA_HANDLE_PATTERN})\b`, "i") },
  { label: "india_identity_identifier", pattern: /\b(?:\d{4}[\s-]?\d{4}[\s-]?\d{4}|[A-Z]{5}\d{4}[A-Z]|\d{2}[A-Z]{5}\d{4}[A-Z][1-9A-Z]Z[0-9A-Z])\b/i },
];

const FLAG_REGISTRY_PATH = "specs/_feature_flag_registry.md";
const REQUIRED_SOURCE_TRUTH_FLAGS = [
  {
    key: "source_truth.guardrail_checks.enabled",
    defaultPattern: /default\s+on\s+in\s+tests\/staging/i,
    statusPattern: /phase1_default_on_test_staging/i,
  },
  {
    key: "source_truth.import_emergency_pause",
    defaultPattern: /default\s+off/i,
    statusPattern: /phase1_default_off_implementation/i,
  },
  {
    key: "source_truth.diagnostics.enabled",
    defaultPattern: /default\s+off/i,
    statusPattern: /phase1_default_off_implementation/i,
  },
];
const ACTIVE_LEGACY_BYO_ERP_STATUS_PATTERN = /\|\s*(?:phase1_default_off_implementation|phase1_default_on_test_staging|ready_for_immediate_implementation|dependency_or_open_question_gated)\s*\|?\s*$/i;
const TOMBSTONED_LEGACY_BYO_ERP_PATTERN = /\b(?:tombstoned|legacy name|must not be read|migration_rejection_only|reserved_no_implementation_until_future_spec|no activation allowed)\b/i;

const SAFE_REQUIREMENT_CONTEXT = /\b(?:make the gate fail|fail the gate|fixtures?|negative evidence|matrix tests?|lint|scan|assertion|repro)\b/i;
const SAFE_V2_024_CATALOG_NEGATIVE_TEST_REQUIREMENT = /(?:[-*]\s+)?(?:\[[ x]\]\s+)?add\s+(?:failing\s+)?tests?\s+proving\s+no\s+global\s+dedup,\s+global\s+merge,\s+marketplace\s+moderation,\s+pos\/erp\s+authority,\s+ai\s+direct\s+publish,\s+search\s+authority,\s+order\s+lifecycle,\s+payment,\s+picker,\s+or\s+rider\s+behavior\s+is\s+exposed\s+from\s+\x60?internal\/catalog\x60?\.?/i;
const SAFE_DEFERRED_CONTEXT = /\b(?:out of scope|outside phase 1|phase 1 excludes|excludes|must not|cannot|can not|never|forbidden|deferred|non-blocking|not implement|do not|reserved|disabled|tombstoned|reject|blocked|without enabling|without it|no activation|not current|not define|does not|no live|migration cleanup|not used to block|not a blocker|not a phase 1 blocker|not a phase 1 app dependency|not a phase 1 dependency|phase 2|later|future|before launch|cannot block|not pending|off the phase 1 critical path|preserve future|no writeback|historical comparison|related platform)\b/i;
const ACTIVE_FORBIDDEN_NOUN = String.raw`(?:live\s+(?:pos|erp)\s+checkout(?:\s+(?:authority|source|route|dependency))?|ai\s+direct\s+publish|ai\s+publish\s+authority|local-agent\s+integration|local\s+agent\s+integration|on-prem\s+agent|connector\s+marketplace|adapter\s+marketplace|adapter\s+registry|source\s+certification\s+platform|public\s+erp\s+(?:endpoints?|access|exposure)|pos\s+writeback|tally\s+writeback|voucher\s+push|erp\s+stock\s+mutation|frappe|erpnext|posnext|live\s+tally|odbc)`;
const ACTIVE_FORBIDDEN_ACTION = String.raw`(?:use|query|depend|install|enable|implement|support|activate|ship|include|push|mutate|publish|write)`;
const ACTIVE_FORBIDDEN_PROGRESSIVE_ACTION = String.raw`(?:using|querying|depending|installing|enabling|implementing|supporting|activating|shipping|including|pushing|mutating|publishing|writing)`;
const ACTIVE_FORBIDDEN_PASSIVE_ACTION = String.raw`(?:used|queried|installed|enabled|implemented|supported|activated|shipped|included|pushed|mutated|published|written)`;
const ACTIVE_FORBIDDEN_PROGRESSIVE_CLAIM = String.raw`(?:phase\s+1[^.;\n]*(?:is|are|am|being)\s+${ACTIVE_FORBIDDEN_PROGRESSIVE_ACTION}\s+[^.;\n]*${ACTIVE_FORBIDDEN_NOUN}|(?:is|are|am|being)\s+${ACTIVE_FORBIDDEN_PROGRESSIVE_ACTION}\s+[^.;\n]*${ACTIVE_FORBIDDEN_NOUN}(?![^.;\n]*\b(?:phase\s+2|after\s+phase\s+1)\b)[^.;\n]*phase\s+1)`;
const ACTIVE_FORBIDDEN_PASSIVE_CLAIM = String.raw`${ACTIVE_FORBIDDEN_NOUN}\s+(?:is|are)\s+being\s+${ACTIVE_FORBIDDEN_PASSIVE_ACTION}(?![^.;\n]*\b(?:phase\s+2|after\s+phase\s+1)\b)[^.;\n]*phase\s+1`;
const ACTIVE_FORBIDDEN_AUTHORITY_CLAIM = new RegExp(String.raw`\b(?:checkout\s+uses?\s+[^.\n]*(?:live\s+(?:pos|erp)|customer\s+checkout\s+dependency\s+on\s+pos\s+data)|${ACTIVE_LIVE_POS_CHECKOUT_SOURCE_CLAIM}|${ACTIVE_PUBLIC_ERP_ENDPOINT_CLAIM}|(?:may|can|must|should|will)\s+${ACTIVE_FORBIDDEN_ACTION}\s+[^.\n]*${ACTIVE_FORBIDDEN_NOUN}|${ACTIVE_FORBIDDEN_PROGRESSIVE_CLAIM}|${ACTIVE_FORBIDDEN_PASSIVE_CLAIM}|(?:plan|plans|planning|planned)\s+to\s+(?:implement|enable|support|use|install|activate|ship|include)\s+[^.\n]*${ACTIVE_FORBIDDEN_NOUN}[^.\n]*phase\s+1|available\s+as\s+active|active\s+phase\s+1\s+checkout|${ACTIVE_FORBIDDEN_NOUN}\s+(?:is|are)?\s*(?:enabled|active|available|allowed|required|used|installed|implemented)|${ACTIVE_FORBIDDEN_NOUN}\s+(?:can|may|must|should|will)\s+be\s+(?:used|enabled|installed|implemented|required|available|active|allowed)|${ACTIVE_FORBIDDEN_NOUN}\s+(?:is|are)\s+(?:(?:needed|required|necessary|essential)\s+for\s+phase\s+1|in\s+phase\s+1\s+scope|part\s+of\s+phase\s+1|in\s+scope\s+for\s+phase\s+1|included\s+in\s+phase\s+1|supported\s+in\s+phase\s+1|available\s+in\s+phase\s+1)|(?:we\s+)?(?:need|require)\s+[^.\n]*${ACTIVE_FORBIDDEN_NOUN}[^.\n]*phase\s+1|phase\s+1\s+(?:scope\s+)?(?:includes|uses|requires|supports|enables|needs?)\s+[^.\n]*${ACTIVE_FORBIDDEN_NOUN})\b`, "i");

function phrase(label, ...alternatives) {
  return { label, alternatives };
}

export function checkRequiredAuthorityPhrases(path, text, phraseGroups = GENERAL_AUTHORITY_PHRASES) {
  const normalizedText = normalizeText(text);
  return phraseGroups.map((group) => {
    const present = group.alternatives.some((alternative) => normalizedText.includes(normalizeText(alternative)));
    return {
      code: "SOURCE-TRUTH-AUTHORITY-PHRASE",
      status: present ? "pass" : "fail",
      message: present
        ? `${path} includes required V2-032 authority wording for ${group.label}.`
        : `${path} is missing required V2-032 authority wording for ${group.label}.`,
      owner: OWNER,
      action: present ? "No action required." : "Restore the V2-032 source-truth authority wording for this document.",
      paths: [path],
      metadata: {
        required_phrase: group.label,
        alternatives_checked: group.alternatives.length,
      },
    };
  });
}

export function checkForbiddenScopeText(path, text) {
  const findings = forbiddenScopeFindings(path, text);
  if (findings.length === 0) {
    return [{
      code: "SOURCE-TRUTH-FORBIDDEN-SCOPE",
      status: "pass",
      message: `${path} does not introduce active forbidden Phase 1 ERP/POS authority scope.`,
      owner: OWNER,
      action: "No action required.",
      paths: [path],
      metadata: { forbidden_phrase_classes: FORBIDDEN_SCOPE_CLASSES.map((entry) => entry.label) },
    }];
  }
  return findings.map((finding) => ({
    code: "SOURCE-TRUTH-FORBIDDEN-SCOPE",
    status: "fail",
    message: `${path} introduces forbidden V2-032 Phase 1 scope class ${finding.label} near line ${finding.line}.`,
    owner: OWNER,
    action: "Move this language back to an explicit forbidden/deferred context or remove active Phase 1 authority.",
    paths: [path],
    metadata: {
      forbidden_class: finding.label,
      line: finding.line,
    },
  }));
}

export async function collectSourceTruthGuardrailChecks(root = process.cwd(), spec = "V2-032") {
  if (spec.toUpperCase() !== "V2-032") {
    return [{
      code: "SOURCE-TRUTH-SPEC-SCOPE",
      status: "not_applicable",
      message: `source-truth guardrail gate is scoped to V2-032, not ${spec}.`,
      owner: OWNER,
      action: "Run this gate with --spec V2-032.",
      paths: [],
    }];
  }

  const checks = [];
  const scannedSourcePaths = new Set();
  for (const doc of AUTHORITY_DOCUMENTS) {
    const text = await readTextIfExists(root, doc.path);
    if (text === undefined) {
      checks.push({
        code: "SOURCE-TRUTH-AUTHORITY-DOC",
        status: "fail",
        message: `${doc.path} is missing from the V2-032 authority input set.`,
        owner: OWNER,
        action: "Restore the required V2-032 source input document.",
        paths: [doc.path],
      });
      continue;
    }
    scannedSourcePaths.add(doc.path);
    checks.push(...checkRequiredAuthorityPhrases(doc.path, text, doc.phraseGroups));
  }

  for (const path of await activePhase1MarkdownPaths(root)) {
    if (path.endsWith(".invalid.md")) {
      continue;
    }
    const text = await readTextIfExists(root, path);
    if (text === undefined) {
      continue;
    }
    scannedSourcePaths.add(path);
    checks.push(...checkForbiddenScopeText(path, textForActiveScopeScan(path, text)));
  }

  const privacyChecks = await collectPrivacyChecks(root);
  checks.push(...privacyChecks);
  checks.push(...await collectFlagRegistryChecks(root));
  checks.push(...await collectEmbeddedFlowChecks(root, spec));
  checks.push(...await collectEmbeddedForbiddenScopeChecks(root, spec));

  checks.push({
    code: "SOURCE-TRUTH-CHECKED-FILES",
    status: "pass",
    message: `source-truth guardrail checked ${scannedSourcePaths.size} active V2-032 source files and ${privacyChecks.length} privacy report result(s).`,
    owner: OWNER,
    action: "No action required.",
    paths: [...scannedSourcePaths].sort(),
    metadata: {
      checked_files: [...scannedSourcePaths].sort(),
      required_phrase_groups: AUTHORITY_DOCUMENTS.flatMap((doc) => doc.phraseGroups.map((group) => `${doc.path}:${group.label}`)),
      forbidden_phrase_classes: FORBIDDEN_SCOPE_CLASSES.map((entry) => entry.label),
      privacy_scan_classes: PRIVACY_CLASSES.map((entry) => entry.label),
    },
  });

  return checks;
}

async function collectFlagRegistryChecks(root) {
  const registry = await readTextIfExists(root, FLAG_REGISTRY_PATH);
  if (registry === undefined) {
    return [{
      code: "SOURCE-TRUTH-FLAG-REGISTRY",
      status: "fail",
      message: `${FLAG_REGISTRY_PATH} is missing; V2-032 cannot prove canonical source_truth flag ownership.`,
      owner: OWNER,
      action: "Restore the V2-032 source_truth feature-flag registry rows.",
      paths: [FLAG_REGISTRY_PATH],
    }];
  }

  const checks = [];
  for (const flag of REQUIRED_SOURCE_TRUTH_FLAGS) {
    const row = registryRow(registry, flag.key);
    const ok = row.includes("| V2-032 |")
      && flag.defaultPattern.test(row)
      && flag.statusPattern.test(row)
      && /no bypass flag exists/i.test(row);
    checks.push({
      code: "SOURCE-TRUTH-FLAG-REGISTRY",
      status: ok ? "pass" : "fail",
      message: ok
        ? `${flag.key} is registered with canonical V2-032 default and no-bypass semantics.`
        : `${flag.key} must be registered as a canonical V2-032 source_truth flag with no-bypass semantics.`,
      owner: OWNER,
      action: ok ? "No action required." : "Add or correct the canonical V2-032 source_truth flag row.",
      paths: [FLAG_REGISTRY_PATH],
      metadata: { flag_key: flag.key },
    });
  }

  const legacyRows = registry.split(/\r?\n/)
    .filter((line) => /^\|\s*byo_erp\./i.test(line.trim()) && line.includes("| V2-032 |"));
  const activeLegacyRows = legacyRows.filter((line) => ACTIVE_LEGACY_BYO_ERP_STATUS_PATTERN.test(line) && !TOMBSTONED_LEGACY_BYO_ERP_PATTERN.test(line));
  checks.push({
    code: "SOURCE-TRUTH-FLAG-REGISTRY",
    status: activeLegacyRows.length === 0 ? "pass" : "fail",
    message: activeLegacyRows.length === 0
      ? "Legacy byo_erp.* V2-032 rows are tombstoned or reserved and cannot satisfy active source-truth runtime contracts."
      : "Active V2-032 implementation must not read legacy byo_erp.* source-truth flags.",
    owner: OWNER,
    action: activeLegacyRows.length === 0
      ? "No action required."
      : "Tombstone legacy byo_erp.* V2-032 rows and use canonical source_truth.* flags.",
    paths: [FLAG_REGISTRY_PATH],
    metadata: {
      legacy_v2_032_rows_checked: legacyRows.length,
      active_legacy_rows: activeLegacyRows.length,
    },
  });

  return checks;
}

async function collectEmbeddedFlowChecks(root, spec) {
  if (!await pathExists(join(root, "package.json"))) {
    return [{
      code: "SOURCE-TRUTH-FLOW-GATE",
      status: "not_applicable",
      message: "source-truth flow gate is skipped because this is not a full repository root.",
      owner: OWNER,
      action: "Run from the repository root to include Slice 04 flow checks.",
      paths: ["package.json"],
    }];
  }
  return collectSourceTruthFlowChecks(root, spec);
}

async function collectEmbeddedForbiddenScopeChecks(root, spec) {
  if (!await pathExists(join(root, "package.json"))) {
    return [{
      code: "SOURCE-TRUTH-FORBIDDEN-SCOPE-GATE",
      status: "not_applicable",
      message: "source-truth forbidden-scope gate is skipped because this is not a full repository root.",
      owner: OWNER,
      action: "Run from the repository root to include Slice 06 forbidden-scope checks.",
      paths: ["package.json"],
      metadata: { embedded_gate: "source-truth:forbidden-scope" },
    }];
  }
  return collectSourceTruthForbiddenScopeChecks(root, spec);
}

function registryRow(registry, key) {
  return registry.split(/\r?\n/).find((line) => line.trim().startsWith(`| ${key} |`)) ?? "";
}

async function collectPrivacyChecks(root) {
  const reportPaths = [];
  reportPaths.push(...await releaseEvidencePaths(root));
  if (reportPaths.length === 0) {
    return [{
      code: "SOURCE-TRUTH-PRIVACY-SCAN",
      status: "pass",
      message: "No V2-032 release reports are present; privacy scan has no report files to inspect.",
      owner: OWNER,
      action: "No action required.",
      paths: RELEASE_EVIDENCE_ROOTS,
      metadata: { privacy_scan_classes: PRIVACY_CLASSES.map((entry) => entry.label) },
    }];
  }

  const checks = [];
  for (const path of reportPaths) {
    const text = await readTextIfExists(root, path);
    const classes = sensitiveClasses(textForPrivacyScan(path, text ?? ""));
    checks.push({
      code: "SOURCE-TRUTH-PRIVACY-SCAN",
      status: classes.length === 0 ? "pass" : "fail",
      message: classes.length === 0
        ? `${path} contains no forbidden raw V2-032 report evidence classes.`
        : `${path} contains forbidden raw V2-032 report evidence classes: ${classes.join(", ")}.`,
      owner: OWNER,
      action: classes.length === 0 ? "No action required." : "Remove or scrub raw import, provider, customer, address, payment, object key, and signed URL evidence.",
      paths: [path],
      metadata: { privacy_scan_classes: classes.length === 0 ? PRIVACY_CLASSES.map((entry) => entry.label) : classes },
    });
  }
  return checks;
}

async function activePhase1MarkdownPaths(root) {
  const paths = new Set(AUTHORITY_DOCUMENTS.map((doc) => doc.path));
  for (const path of ACTIVE_PHASE1_SPEC_PATHS) {
    if (await pathExists(join(root, path))) {
      paths.add(path);
    }
  }
  for (const planRoot of ACTIVE_PHASE1_PLAN_ROOTS) {
    for (const path of await markdownAndJsonFiles(root, planRoot, [".md"])) {
      paths.add(path);
    }
  }
  for (const path of await releaseEvidencePaths(root)) {
    if (path !== FORBIDDEN_SCOPE_CHECKLIST_PATH) {
      paths.add(path);
    }
  }
  return [...paths].sort();
}

async function releaseEvidencePaths(root) {
  const paths = [];
  for (const reportRoot of RELEASE_EVIDENCE_ROOTS) {
    paths.push(...await markdownAndJsonFiles(root, reportRoot));
  }
  return paths.sort();
}

async function markdownAndJsonFiles(root, relativeRoot, extensions = [".md", ".json"]) {
  const fullRoot = join(root, relativeRoot);
  if (!await pathExists(fullRoot)) {
    return [];
  }
  const out = [];
  await walk(fullRoot, async (fullPath, dirent) => {
    if (dirent.isFile() && extensions.some((extension) => dirent.name.endsWith(extension))) {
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
  let sectionIsSafe = false;
  const lines = text.split(/\r?\n/);
  const units = logicalScanUnits(lines);
  for (let unitIndex = 0; unitIndex < units.length; unitIndex += 1) {
    const unit = units[unitIndex];
    const trimmed = unit.text.trim();
    if (/^#{1,6}\s+/.test(trimmed)) {
      sectionIsSafe = /\b(?:out of scope|out of phase 1|future features|future lanes|cross-plan rules|review checklist|definition of done|verification evidence|thought experiments|forbidden transitions|requested|request|fails|duplicate write command)\b/i.test(trimmed);
    }
    if (/^(?:phase 1 excludes|retained but out of phase 1|forbidden transitions|out of scope|outside phase 1|non-goals?)\s*:?$/i.test(trimmed)) {
      sectionIsSafe = true;
      continue;
    }
    for (const scanText of scanTextsForUnit(units, unitIndex, lines)) {
      if (safeForbiddenContext(scanText, sectionIsSafe)) {
        continue;
      }
      for (const entry of FORBIDDEN_SCOPE_CLASSES) {
        if (entry.pattern.test(scanText)) {
          findings.push({ label: entry.label, line: unit.line });
        }
      }
    }
  }
  return dedupeFindings(findings);
}

function safeForbiddenContext(text, sectionIsSafe = false) {
  if (ACTIVE_FORBIDDEN_AUTHORITY_CLAIM.test(text)) {
    return false;
  }
  const negativeTestRequirement = SAFE_V2_024_CATALOG_NEGATIVE_TEST_REQUIREMENT.exec(text);
  if (negativeTestRequirement) {
    const residualText = `${text.slice(0, negativeTestRequirement.index)} ${text.slice(negativeTestRequirement.index + negativeTestRequirement[0].length)}`.trim();
    const residualHasForbiddenScope = FORBIDDEN_SCOPE_CLASSES.some((entry) => entry.pattern.test(residualText));
    return residualText === "" || !residualHasForbiddenScope || safeForbiddenContext(residualText, sectionIsSafe);
  }
  if (SAFE_REQUIREMENT_CONTEXT.test(text)) {
    return true;
  }
  return sectionIsSafe || SAFE_DEFERRED_CONTEXT.test(text);
}

function logicalScanUnits(lines) {
  const units = [];
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index];
    if (line.trim() === "") {
      continue;
    }
    if (/^#{1,6}\s+/.test(line.trim())) {
      units.push({ line: index + 1, endLine: index + 1, text: line });
      continue;
    }
    let text = line;
    let end = index;
    if (/^\s*[-*]\s+/.test(line)) {
      while (end + 1 < lines.length && isListContinuationLine(lines[end + 1])) {
        end += 1;
        text += ` ${lines[end].trim()}`;
      }
    } else if (isParagraphLine(line)) {
      while (end + 1 < lines.length && isParagraphLine(lines[end + 1])) {
        end += 1;
        text += ` ${lines[end].trim()}`;
      }
    }
    units.push({ line: index + 1, endLine: end + 1, text });
    index = end;
  }
  return units;
}

function scanTextsForUnit(units, index, lines) {
  const unit = units[index];
  const texts = [unit.text];
  if (!isListItemText(unit.text)) {
    return texts;
  }

  let combined = stripListItemMarker(unit.text);
  let currentEndLine = unit.endLine;
  for (let lookahead = 1; index + lookahead < units.length; lookahead += 1) {
    const next = units[index + lookahead];
    if (!next || !isListItemText(next.text) || !hasOnlyBlankLineGap(lines, currentEndLine, next.line)) {
      break;
    }
    combined = `${combined} ${stripListItemMarker(next.text)}`;
    texts.push(combined);
    currentEndLine = next.endLine;
  }
  return texts;
}

function hasOnlyBlankLineGap(lines, currentEndLine, nextLine) {
  if (nextLine === currentEndLine + 1) {
    return true;
  }
  if (nextLine <= currentEndLine + 1) {
    return false;
  }
  return lines.slice(currentEndLine, nextLine - 1).every((line) => line.trim() === "");
}

function isListItemText(text) {
  return /^\s*[-*]\s+/.test(text);
}

function stripListItemMarker(text) {
  return text.trim().replace(/^[-*]\s+/, "").trim();
}

function isListContinuationLine(line) {
  const trimmed = line.trim();
  return trimmed !== ""
    && !/^#{1,6}\s+/.test(trimmed)
    && !/^\s*[-*]\s+/.test(line)
    && !/^\s*\|/.test(line)
    && !/^\s*```/.test(line);
}

function isParagraphLine(line) {
  const trimmed = line.trim();
  return trimmed !== ""
    && !/^#{1,6}\s+/.test(trimmed)
    && !/^\s*[-*]\s+/.test(line)
    && !/^\s*\|/.test(line)
    && !/^\s*```/.test(line)
    && !/^(?:out of scope|outside phase 1|non-goals?|deferred|later lanes?|later reconciliation)\b/i.test(trimmed);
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

function normalizeText(text) {
  return text
    .toLowerCase()
    .replaceAll("`", "")
    .replace(/[^\S\r\n]+/g, " ")
    .replace(/\s+/g, " ")
    .trim();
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
  const checks = await collectSourceTruthGuardrailChecks(process.cwd(), spec);
  const output = formatGateOutput("source-truth:guardrail", checks, {
    owner: OWNER,
    artifacts: [{ path: "docs/specs", privacy_classification: "internal_operational" }],
  });
  await writeOutputIfRequested(output);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("source-truth:guardrail", [{
      code: "SOURCE-TRUTH-GATE-ERROR",
      status: "fail",
      message: error.message,
      owner: OWNER,
      action: "Fix source-truth guardrail gate execution.",
      paths: ["scripts/repo/source-truth-guardrail-gate.ts"],
    }], { owner: OWNER });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
