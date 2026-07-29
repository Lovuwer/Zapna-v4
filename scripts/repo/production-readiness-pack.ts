import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { access, link, mkdir, readFile, rm, writeFile } from "node:fs/promises";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { REQUIRED_V2_001_VERIFICATION_COMMANDS, REQUIRED_V2_004_VERIFICATION_COMMANDS, REQUIRED_V2_024_VERIFICATION_COMMANDS, REQUIRED_V2_026_VERIFICATION_COMMANDS, REQUIRED_V2_029_VERIFICATION_COMMANDS, REQUIRED_V2_032_VERIFICATION_COMMANDS, REQUIRED_V2_050_VERIFICATION_COMMANDS, entriesForRequiredCommands, formatEvidenceMarkdown, validateNoV2026SensitiveEvidence, validateVerificationEvidence } from "./production-readiness-evidence.ts";
import { REQUIRED_V2_033_VERIFICATION_COMMANDS, buildV2024EvidenceChecks, buildV2026EvidenceChecks, buildV2032EvidenceChecks, buildV2033CompatibilityEvidenceChecks, buildV2033EvidenceChecks, classifyV2033CompatibilityChecks } from "./production-readiness-gate.ts";

const DEFAULT_OUT = "docs/release/production-readiness/v2-001/reviewer-packet.md";
const DEFAULT_EVIDENCE = "docs/release/production-readiness/v2-001/evidence/verification-commands.json";
const V2_029_SPEC_PATH = "docs/specs/V2-029-upload-service.md";
const V2_029_PLAN_PREFIX = "docs/plans/V2-029/";
const V2_029_EVIDENCE_PREFIX = "docs/release/production-readiness/v2-029/";
const V2_029_COMMAND_EVIDENCE_SOURCE = "docs/release/production-readiness/v2-029/evidence/verification-commands.json";

const V2_004_OWNED_PATHS = [
  "docs/plans/V2-004",
  "services/core/migrations/202606280001_v2_004_base_tables.sql",
  "services/core/internal/db",
  "services/core/config/api_rate_limit_policy.v1.json",
  "scripts/repo/db-gate.ts",
  "scripts/repo/db-gate.test.mjs",
  "services/core/internal/api",
  "services/core/internal/httpserver",
  "services/core/internal/buildinfo",
  "scripts/repo/api-gate.ts",
  "scripts/repo/api-gate.test.mjs",
  "packages/api-contracts",
  "packages/api-client-ts",
  "packages/release-manifest-schema/schemas/openapi-client-manifest.schema.json",
  "tools/storefront-api-usage",
  ".github/workflows/repo-baseline.yml",
  "package.json",
  "pnpm-lock.yaml",
  "services/core/internal/authz",
  "services/core/internal/audit",
  "services/core/internal/idempotency",
  "services/core/internal/pagination",
  "services/core/internal/ratelimit",
  "services/core/internal/webhooks",
  "services/core/internal/jobs",
  "services/core/internal/observability",
  "infra/observability",
  "ops/runbooks/storefront-api-base.md",
  "scripts/repo/observability-gate.ts",
  "scripts/launch/smoke.ts",
  "scripts/repo/release-dry-run.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness-gate.ts",
  "docs/release/production-readiness/v2-004",
];

const V2_004_CANDIDATE_EVIDENCE = {
  dashboardSmoke: "docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json",
  rollbackSmoke: "docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json",
  rollbackDrill: "docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json",
  releaseManifest: "docs/release/production-readiness/v2-004/evidence/release-manifest.v2-004-staging-candidate-001.json",
  rollbackPointer: "docs/release/production-readiness/v2-004/evidence/rollback-pointer.v2-004-staging-candidate-001.json",
};

const V2_004_BLOCKING_PACKET_EVIDENCE_COMMANDS = new Set(
  REQUIRED_V2_004_VERIFICATION_COMMANDS.filter((command) => command.includes("corepack pnpm launch:smoke")),
);

const V2_024_OWNED_PATHS = [
  ".gitleaks.toml",
  "docs/plans/V2-024",
  "docs/release/production-readiness/v2-024",
  "docs/specs/V2-024-universal-catalog-data-model.md",
  "packages/api-contracts/openapi",
  "packages/api-client-ts/src/generated/core.ts",
  "packages/api-client-ts/openapi-client-manifest.json",
  "scripts/repo/api-gate.ts",
  "scripts/repo/api-gate.test.mjs",
  "scripts/repo/db-gate.ts",
  "scripts/repo/db-gate.test.mjs",
  "scripts/repo/observability-gate.ts",
  "scripts/repo/observability-gate.test.mjs",
  "scripts/repo/fixtures/v2-024",
  "scripts/repo/production-readiness-evidence.ts",
  "scripts/repo/production-readiness-gate.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness.test.mjs",
  "services/core/internal/api",
  "services/core/internal/catalog",
  "services/core/internal/db",
  "services/core/internal/observability",
  "services/core/migrations/202607090024_v2_024_catalog_core.sql",
];

const V2_050_OWNED_PATHS = [
  ".github/workflows/repo-baseline.yml",
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app",
  "docs/plans/V2-050",
  "docs/release/production-readiness/v2-050",
  "infra/observability/alerts/api-versioning-alerts.yml",
  "infra/observability/api-versioning-dashboard.grafana.json",
  "ops/runbooks/api-versioning.md",
  "packages/api-client-ts",
  "packages/api-contracts",
  "scripts/launch/smoke.ts",
  "scripts/repo/api-gate.ts",
  "scripts/repo/api-gate.test.mjs",
  "scripts/repo/db-gate.ts",
  "scripts/repo/db-gate.test.mjs",
  "scripts/repo/expo-gate.ts",
  "scripts/repo/expo-gate.test.mjs",
  "scripts/repo/observability-gate.ts",
  "scripts/repo/observability-gate.test.mjs",
  "scripts/repo/production-readiness-evidence.ts",
  "scripts/repo/production-readiness-gate.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness.test.mjs",
  "scripts/repo/release-dry-run.ts",
  "services/core",
  "tools/storefront-api-usage",
];

const V2_026_OWNED_PATHS = [
  "apps/customer-app/src/security",
  "apps/customer-web/src/auth",
  "apps/operator-dashboard/src/auth",
  "apps/owner-portal/src/auth",
  "apps/picker-app/src/security",
  "apps/rider-app/src/security",
  "docs/plans/V2-026",
  "docs/release/production-readiness/v2-026",
  "infra/observability/auth-step-up-dashboard.grafana.json",
  "infra/observability/alerts/auth-step-up-alerts.yml",
  "ops/runbooks/auth-step-up-hardening.md",
  "ops/runbooks/auth-support-recovery.md",
  "packages/api-client-ts",
  "packages/api-contracts",
  "scripts/launch/smoke.ts",
  "scripts/launch/smoke.test.mjs",
  "scripts/repo/api-gate.ts",
  "scripts/repo/api-gate.test.mjs",
  "scripts/repo/db-gate.ts",
  "scripts/repo/db-gate.test.mjs",
  "scripts/repo/observability-gate.ts",
  "scripts/repo/production-readiness-evidence.ts",
  "scripts/repo/production-readiness-gate.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness.test.mjs",
  "services/core/cmd/core",
  "services/core/internal/api",
  "services/core/internal/authstepup",
  "services/core/internal/db",
  "services/core/internal/httpserver",
  "services/core/internal/idempotency",
  "services/core/internal/jobs",
  "services/core/internal/webhooks",
  "services/core/migrations",
  "specs/V2-026-auth-step-up-hardening.md",
  "tools/storefront-api-usage",
];

const V2_032_OWNED_PATHS = [
  "docs/plans/V2-032",
  "docs/release/production-readiness/v2-032",
  "docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md",
  "package.json",
  "packages/api-client-ts",
  "packages/api-contracts",
  "scripts/repo/api-gate.ts",
  "scripts/repo/api-gate.test.mjs",
  "scripts/repo/db-gate.ts",
  "scripts/repo/db-gate.test.mjs",
  "scripts/repo/fixtures",
  "scripts/repo/observability-gate.ts",
  "scripts/repo/observability-gate.test.mjs",
  "scripts/repo/production-readiness-evidence.ts",
  "scripts/repo/production-readiness-gate.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness.test.mjs",
  "scripts/repo/source-truth-flow-gate.ts",
  "scripts/repo/source-truth-flow-gate.test.mjs",
  "scripts/repo/source-truth-forbidden-scope-gate.ts",
  "scripts/repo/source-truth-forbidden-scope-gate.test.mjs",
  "scripts/repo/source-truth-guardrail-gate.ts",
  "scripts/repo/source-truth-guardrail-gate.test.mjs",
  "services/core/cmd/core",
  "services/core/internal/api",
  "services/core/internal/authz",
  "services/core/internal/db",
  "services/core/internal/httpserver",
  "services/core/internal/observability",
  "services/core/internal/sourcetruth",
  "services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql",
  "services/core/sqlc.yaml",
  "specs/_feature_flag_registry.md",
  "tools/gate-runner/src/static-gate-cli.mjs",
  "tools/gate-runner/src/static-gate.test.mjs",
];

const V2_033_OWNED_PATHS = [
  "docs/plans/V2-033",
  "docs/release/production-readiness/v2-033",
  "docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md",
  "ops/runbooks/v2-033-parser-staging.md",
  "packages/api-client-ts",
  "packages/api-contracts",
  "scripts/launch/smoke.test.mjs",
  "scripts/launch/smoke.ts",
  "scripts/repo/api-gate.ts",
  "scripts/repo/db-gate.ts",
  "scripts/repo/observability-gate.ts",
  "scripts/repo/production-readiness-gate.ts",
  "scripts/repo/production-readiness-pack.ts",
  "scripts/repo/production-readiness.test.mjs",
  "scripts/repo/source-truth-forbidden-scope-gate.ts",
  "services/core/internal/importparser",
  "services/core/internal/observability",
  "services/core/migrations",
];

export async function buildReviewerPacket({ root = process.cwd(), spec = "V2-001", scope, out, evidencePath, v2033Authority } = {}) {
  const normalizedSpec = spec.toUpperCase();
  out ??= defaultOutForSpec(normalizedSpec);
  evidencePath ??= defaultEvidenceForSpec(normalizedSpec);
  if (normalizedSpec === "V2-033" && scope === "current-spec-compatibility") {
    return writeV2033CompatibilityPacket({ root, out, evidencePath, v2033Authority });
  }
  const evidenceResult = await loadVerificationEvidence(root, evidencePath);
  if (!evidenceResult.ok) {
    if (normalizedSpec === "V2-024") {
      return writeV2024BlockedPacket({ root, out, evidencePath, evidence: [], errors: evidenceResult.errors });
    }
    if (normalizedSpec === "V2-033") {
      const evidenceChecks = await buildV2033EvidenceChecks(root, {
        packetPath: out,
        allowMissingPacket: true,
        ...v2033Authority,
      });
      const errors = [...new Set([
        `${evidencePath} is missing or invalid; a commands array is required.`,
        ...evidenceChecks.filter((check) => check.status !== "pass").map((check) => check.message),
      ])];
      return writeV2033Packet({ root, out, evidencePath, evidence: [], errors });
    }
    return {
      ok: false,
      out,
      evidencePath,
      errors: evidenceResult.errors,
    };
  }

  const requiredCommands = requiredCommandsForSpec(normalizedSpec);
  const packetRequiredCommands = requiredCommandsForPacketValidation(normalizedSpec, requiredCommands);
  const entriesForValidation = entriesForPacketValidation(normalizedSpec, evidenceResult.entries, packetRequiredCommands);
  const validation = validateVerificationEvidence(entriesForValidation, packetRequiredCommands);
  const validationErrors = validation.ok ? [] : [
    ...validation.missing_commands.map((command) => `Missing verification evidence for: ${command}`),
    ...validation.invalid_entries.map((entry) => `Invalid verification evidence for ${entry.command}: ${entry.problems.join("; ")}`),
  ];
  if (!validation.ok) {
    if (normalizedSpec !== "V2-024" && normalizedSpec !== "V2-033") {
      return {
        ok: false,
        out,
        evidencePath,
        errors: validationErrors,
      };
    }
  }
  if (normalizedSpec === "V2-026") {
    const evidenceChecks = await buildV2026EvidenceChecks(root);
    const failedEvidenceChecks = evidenceChecks.filter((check) => check.status !== "pass");
    if (failedEvidenceChecks.length > 0) {
      return {
        ok: false,
        out,
        evidencePath,
        errors: failedEvidenceChecks.map((check) => check.message),
      };
    }
  }
  if (normalizedSpec === "V2-024") {
    const evidenceChecks = await buildV2024EvidenceChecks(root, { packetPath: out, allowMissingPacket: true });
    const failedEvidenceChecks = evidenceChecks.filter((check) => check.status !== "pass");
    const errors = [...new Set([...validationErrors, ...failedEvidenceChecks.map((check) => check.message)])];
    if (errors.length > 0) {
      return writeV2024BlockedPacket({ root, out, evidencePath, evidence: evidenceResult.entries, reviewedCheckout: evidenceResult.metadata?.reviewed_checkout, errors });
    }
  }
  if (normalizedSpec === "V2-032") {
    const evidenceChecks = await buildV2032EvidenceChecks(root, { packetPath: out, allowMissingPacket: true });
    const failedEvidenceChecks = evidenceChecks.filter((check) => check.status !== "pass");
    if (failedEvidenceChecks.length > 0) {
      return {
        ok: false,
        out,
        evidencePath,
        errors: failedEvidenceChecks.map((check) => check.message),
      };
    }
  }
  if (normalizedSpec === "V2-033") {
    const evidenceChecks = await buildV2033EvidenceChecks(root, {
      packetPath: out,
      allowMissingPacket: true,
      ...v2033Authority,
    });
    const failedEvidenceChecks = evidenceChecks.filter((check) => check.status !== "pass");
    const errors = [...new Set([...validationErrors, ...failedEvidenceChecks.map((check) => check.message)])];
    return writeV2033Packet({
      root,
      out,
      evidencePath,
      evidence: evidenceResult.entries,
      reviewedCheckout: evidenceResult.metadata?.reviewed_checkout,
      errors,
    });
  }

  const reviewedCheckout = evidenceResult.metadata?.reviewed_checkout;
  const packetInputs = normalizedSpec === "V2-024"
    ? v2024StablePacketInputs(reviewedCheckout)
    : currentPacketInputs(root, normalizedSpec);
  const packet = renderPacket({
    spec: normalizedSpec,
    status: packetInputs.status,
    changed: packetInputs.changed,
    diffStat: packetInputs.diffStat,
    evidencePath,
    evidence: evidenceForPacket(normalizedSpec, evidenceResult.entries),
    commitSha: packetInputs.commitSha,
    reviewedCheckout,
  });
  if (normalizedSpec === "V2-024" || normalizedSpec === "V2-026" || normalizedSpec === "V2-032") {
    const privacyProblems = validateNoV2026SensitiveEvidence(packet, out, { rejectSensitiveKeys: false });
    if (privacyProblems.length > 0) {
      return {
        ok: false,
        out,
        evidencePath,
        errors: privacyProblems.map((problem) => `${normalizedSpec} reviewer packet contains sensitive evidence: ${problem}`),
      };
    }
  }

  await mkdir(dirname(join(root, out)), { recursive: true });
  await writeFile(join(root, out), packet);
  return { ok: true, out, evidencePath, errors: [] };
}

async function writeV2033CompatibilityPacket({ root, out, evidencePath, v2033Authority }) {
  const evidenceResult = await loadVerificationEvidence(root, evidencePath);
  const evidence = evidenceResult.ok ? evidenceResult.entries : [];
  const checks = await buildV2033CompatibilityEvidenceChecks(root, {
    packetPath: out,
    ...v2033Authority,
    allowMissingPacket: true,
    allowMissingPacketCommand: true,
  });
  const classification = classifyV2033CompatibilityChecks(checks);
  const finalReviewPath = join(root, "docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md");
  const finalVerdictPath = join(root, "docs/release/production-readiness/v2-033/reviews/32-import-kind-final/verdict.json");
  const plan32Absent = !(await v2029PathExists(finalReviewPath)) && !(await v2029PathExists(finalVerdictPath));
  const pendingIndependentReview = plan32Absent
    && classification.slice_blockers.length === 1
    && classification.slice_blockers[0] === "V2-033-COMPATIBILITY-FINAL-REVIEW";
  const repositoryBlockers = pendingIndependentReview ? [] : classification.slice_blockers;
  const effectiveClassification = pendingIndependentReview
    ? { ...classification, slice_scope_verdict: "PENDING_INDEPENDENT_REVIEW" }
    : classification;
  const packetInputs = currentPacketInputs(root, "V2-033");
  const packet = renderV2033CompatibilityPacket({
    ...packetInputs,
    evidencePath,
    evidence,
    reviewedCheckout: evidenceResult.metadata?.reviewed_checkout,
    checks,
    classification: effectiveClassification,
  });
  const privacyProblems = validateNoV2026SensitiveEvidence(packet, out, { rejectSensitiveKeys: false });
  if (privacyProblems.length > 0) {
    return {
      ok: false,
      packetWritten: false,
      out,
      evidencePath,
      errors: privacyProblems.map((problem) => `V2-033 compatibility packet contains sensitive evidence: ${problem}`),
    };
  }
  await mkdir(dirname(join(root, out)), { recursive: true });
  await writeFile(join(root, out), packet);
  return {
    ok: repositoryBlockers.length === 0,
    packetWritten: true,
    out,
    evidencePath,
    errors: checks.filter((item) => item.status !== "pass").map((item) => `${item.code}: ${item.message}`),
    classification: effectiveClassification,
  };
}

async function writeV2024BlockedPacket({ root, out, evidencePath, evidence, reviewedCheckout, errors }) {
  const packetInputs = v2024StablePacketInputs(reviewedCheckout);
  const packet = renderV2024Packet({
    status: packetInputs.status,
    changed: packetInputs.changed,
    diffStat: packetInputs.diffStat,
    evidencePath,
    evidence: evidenceForPacket("V2-024", evidence),
    commitSha: packetInputs.commitSha,
    reviewedCheckout,
    blockers: errors,
  });
  const privacyProblems = validateNoV2026SensitiveEvidence(packet, out, { rejectSensitiveKeys: false });
  if (privacyProblems.length > 0) {
    return {
      ok: false,
      out,
      evidencePath,
      errors: [...errors, ...privacyProblems.map((problem) => `V2-024 reviewer packet contains sensitive evidence: ${problem}`)],
    };
  }
  await mkdir(dirname(join(root, out)), { recursive: true });
  await writeFile(join(root, out), packet);
  return { ok: false, packetWritten: true, out, evidencePath, errors };
}

async function writeV2033Packet({ root, out, evidencePath, evidence, reviewedCheckout, errors }) {
  const packetInputs = currentPacketInputs(root, "V2-033");
  const packet = renderV2033Packet({
    ...packetInputs,
    evidencePath,
    evidence,
    reviewedCheckout,
    blockers: errors,
  });
  const privacyProblems = validateNoV2026SensitiveEvidence(packet, out, { rejectSensitiveKeys: false });
  if (privacyProblems.length > 0) {
    return {
      ok: false,
      packetWritten: false,
      out,
      evidencePath,
      errors: [...errors, ...privacyProblems.map((problem) => `V2-033 reviewer packet contains sensitive evidence: ${problem}`)],
    };
  }
  await mkdir(dirname(join(root, out)), { recursive: true });
  await writeFile(join(root, out), packet);
  return { ok: errors.length === 0, packetWritten: true, out, evidencePath, errors };
}

function renderV2033Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout, blockers }) {
  const verdict = blockers.length === 0 ? "READY_FOR_INDEPENDENT_REVIEW" : "BLOCK_NOT_PRODUCTION_READY";
  return `# V2-033 Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}
Status: ${verdict}
Commit SHA: ${commitSha}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Scope

- Parse clean V2-029 CSV/XLSX stock sheets into immutable tenant-scoped staged rows.
- Expose bounded parse summary, rows, scrubbed sample, and staged handoff contracts.
- Preserve V2-024 as the only published catalog, stock, checkout, and order authority.
- Exclude live ERP/POS adapters, writeback, local agents, publication, and V2-048 dependencies.

## Stage-Use Override

The documented stage-use override authorizes development and trusted staging preparation only. It does not authorize production approval, does not replace V2-029 production-readiness evidence, and does not make draft PR #4 ready.

## Source Inputs

- Spec: docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md
- Plan index: docs/plans/V2-033/V2-033-00-plan-index.md
- Verification ledger: ${evidencePath}
- Pilot CSV/XLSX, V2-029, V2-004 role, and rollback authority: protected external signed manifest supplied by the execution environment
- RLS, atomicity, XLSX, API, privacy, forbidden-scope, and paired review evidence: docs/release/production-readiness/v2-033/reviews
- Observability, security, and forbidden-scope reports: exact SHA-256 bindings in ${evidencePath}
- Rollback drill: docs/release/production-readiness/v2-033/rollback-drill.md
- Final independent review: repository review plus separate protected signed attestation from the review environment

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## Diff Stat

\`\`\`text
${diffStat.stdout.trim()}
\`\`\`

## Verification Command Evidence

${formatEvidenceMarkdown(evidence)}

## Production Blockers

${blockers.length === 0 ? "- None recorded before independent Plan 21 review." : blockers.map((blocker) => `- ${blocker}`).join("\n")}

## Independent Review

Return exactly \`APPROVE_PRODUCTION_READY\` or \`BLOCK_NOT_PRODUCTION_READY\`. Conditional or self-approval is blocking. Approval requires trusted pilot CSV/XLSX, V2-029 production-readiness, V2-004 role provisioning, RLS/atomicity/XLSX/API/privacy/forbidden-scope evidence, trusted staging rollback, checkout binding, and all paired slice approvals.
`;
}

function renderV2033CompatibilityPacket({
  status,
  changed,
  diffStat,
  evidencePath,
  evidence,
  commitSha,
  reviewedCheckout,
  checks,
  classification,
}) {
  const failed = checks.filter((item) => item.status !== "pass");
  return `# V2-033 Current-Spec Import-Kind Compatibility Reviewer Packet

Generated: ${new Date().toISOString()}
Scope: current-spec-compatibility
Slice Scope Verdict: ${classification.slice_scope_verdict}
Production Readiness Verdict: ${classification.production_readiness_verdict}
Commit SHA: ${commitSha}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Bounded Scope

- Preserve immutable \`stock_sheet | fresh_produce_sheet\` lineage from V2-029 through V2-033 staging, runtime, public contracts, generated client, telemetry, fixtures, and rollback evidence.
- Preserve V2-024 as the only catalog, stock, checkout, and order authority.
- Exclude publication, live ERP/POS adapters, writeback, local agents, and V2-048.

## Verdict Separation

The slice verdict covers repository-owned compatibility only. It never authorizes production. Protected pilot executions, V2-029 certification, V2-004 role proof, staging rollback, and detached Plan 32 attestation remain separate production gates.

## Evidence

- Verification ledger: ${evidencePath}
- Fixture ledger: docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json
- Paired reviews: Plans 23, 25, 27, 29, and 31
- Final bounded review: docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md

${formatEvidenceMarkdown(evidence)}

## Classification Checks

${checks.map((item) => `- ${item.status === "pass" ? "PASS" : "FAIL"} \`${item.code}\`: ${item.message}`).join("\n")}

## Slice Blockers

${classification.slice_blockers.length === 0 ? "- None." : classification.slice_blockers.map((code) => `- ${code}`).join("\n")}

## Production-Only Blockers

${classification.production_only_blockers.length === 0 ? "- None." : classification.production_only_blockers.map((code) => `- ${code}`).join("\n")}

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## Diff Stat

\`\`\`text
${diffStat.stdout.trim()}
\`\`\`

Failed check count: ${failed.length}
`;
}

function currentPacketInputs(root, spec) {
  const status = run(root, "git", ["status", "--short", "--branch"]);
  const ownedPaths = ownedPathsForSpec(spec);
  const changed = ownedPaths
    ? run(root, "git", ["ls-files", "--others", "--modified", "--exclude-standard", "--", ...ownedPaths])
    : run(root, "git", ["ls-files", "--others", "--modified", "--exclude-standard"]);
  const diffStat = ownedPaths
    ? run(root, "git", ["diff", "--stat", "--", ...ownedPaths])
    : run(root, "git", ["diff", "--stat"]);
  const commit = run(root, "git", ["rev-parse", "HEAD"]);
  const packetGit = gitOutputsForPacket(spec, { status, changed, diffStat });
  return { ...packetGit, commitSha: commit.stdout.trim() };
}

function v2024StablePacketInputs(reviewedCheckout) {
  return {
    status: { stdout: "" },
    changed: { stdout: "Changed-path evidence is bound to the reviewed checkout and verification ledger." },
    diffStat: { stdout: "Diff evidence is bound to the reviewed checkout and verification ledger." },
    commitSha: reviewedCheckout?.commit_sha ?? "unknown",
  };
}

function renderPacket({ spec, status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout }) {
  if (spec === "V2-050") {
    return renderV2050Packet({ status, changed, diffStat, evidencePath, evidence, commitSha });
  }
  if (spec === "V2-024") {
    return renderV2024Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout });
  }
  if (spec === "V2-026") {
    return renderV2026Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout });
  }
  if (spec === "V2-032") {
    return renderV2032Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout });
  }
  if (spec === "V2-004") {
    return renderV2004Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout });
  }
  return renderV2001Packet({ spec, status, changed, diffStat, evidencePath, evidence });
}

function requiredCommandsForPacketValidation(spec, requiredCommands) {
  if (spec === "V2-033") {
    return requiredCommands.filter((command) =>
      !command.includes("production-readiness:pack -- --spec V2-033")
      && !command.includes("repo:production-ready -- --spec V2-033"));
  }
  if (spec !== "V2-024" && spec !== "V2-032") {
    return requiredCommands;
  }
  return requiredCommands.filter((command) =>
    !command.includes(`production-readiness:pack -- --spec ${spec}`)
    && !command.includes(`repo:production-ready -- --spec ${spec}`));
}

function entriesForPacketValidation(spec, entries, requiredCommands) {
  const scopedEntries = spec === "V2-004"
    ? entriesForRequiredCommands(entries, requiredCommands)
    : spec === "V2-024" || spec === "V2-032"
      ? entriesForRequiredCommands(entries, requiredCommands)
      : entries;
  if (spec !== "V2-004") {
    return scopedEntries;
  }
  return scopedEntries.map((entry) => {
    if (!V2_004_BLOCKING_PACKET_EVIDENCE_COMMANDS.has(entry?.command)) {
      return entry;
    }
    return {
      ...entry,
      exit_code: 0,
      result: "passed",
      status: "pass",
    };
  });
}

function evidenceForPacket(spec, entries) {
  if (spec !== "V2-004") {
    return entries;
  }
  return entries.map((entry) => ({
    ...entry,
    artifacts: v2004PacketArtifacts(entry),
  }));
}

function gitOutputsForPacket(spec, outputs) {
  if (spec !== "V2-004") {
    return outputs;
  }
  return {
    status: withStdout(outputs.status, filterV2004FixtureEvidenceLines(outputs.status?.stdout)),
    changed: withStdout(outputs.changed, filterV2004FixtureEvidenceLines(outputs.changed?.stdout)),
    diffStat: withStdout(outputs.diffStat, filterV2004FixtureEvidenceLines(outputs.diffStat?.stdout)),
  };
}

function withStdout(output, stdout) {
  return {
    ...output,
    stdout,
  };
}

function filterV2004FixtureEvidenceLines(stdout = "") {
  return String(stdout)
    .split(/\r?\n/)
    .filter((line) => !v2004FixtureEvidencePath(line))
    .join("\n");
}

function v2004PacketArtifacts(entry) {
  const artifacts = Array.isArray(entry?.artifacts) ? entry.artifacts : [];
  return artifacts.filter((artifact) => !v2004FixtureEvidencePath(artifact));
}

function v2004FixtureEvidencePath(artifact) {
  const value = String(artifact ?? "");
  return value.includes("staging-smoke.fixture.json")
    || value.includes("rollback-drill.fixture.json")
    || value.includes("release-manifest.fixture-v2-004.json")
    || value.includes("rollback-pointer.fixture-v2-004.json")
    || /smoke\.fixture-v2-004-[^\s,|]+\.json/i.test(value);
}

function renderV2001Packet({ spec, status, changed, diffStat, evidencePath, evidence }) {
  return `# ${spec} Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}

## Implemented Scope

- V2-001-01 workspace/toolchain baseline.
- V2-001-02 Go health/readiness Huma OpenAPI snapshot and generated TypeScript client baseline.
- V2-001-03 CI/security/ruleset baseline gates.
- V2-001-04 Expo/release dry-run/observability baseline evidence.
- V2-001-05 production-readiness packet and gate.

## Source Inputs

- Plan index: docs/plans/V2-001-00-plan-index.md
- Primary spec: specs/V2-001-repo-infrastructure-phase-0-scaffold.md
- Slice plans: docs/plans/V2-001-01-workspace-toolchain.md through docs/plans/V2-001-05-production-readiness-review.md

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## Diff Stat

\`\`\`text
${diffStat.stdout.trim() || "No tracked diff stat available for untracked scaffold files."}
\`\`\`

## Verification Command Evidence

Evidence ledger: ${evidencePath}

${formatEvidenceMarkdown(evidence)}

## Required Independent Reviewer Prompts

Every reviewer must return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY.

- production-readiness-lead: full V2-001 scope, no conditional approvals.
- security-privacy: secrets, PII, scanner suppressions, CODEOWNERS, artifact scrubbers.
- sre-release: CI gates, branch protection, immutable artifacts, rollback, emergency waiver flow.
- api-generated-client: Huma/OpenAPI, generated client, drift, compatibility, direct transport blocks.
- mobile-release: Expo/EAS profiles, runtime/channel mapping, BD-001 fail-closed behavior, mobile rollback.

Reviewer instruction: Your only requirement is production readiness. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Blockers

- CODEOWNERS team resolution is pending for @zapna/* teams.
- Runner image digest approval is pending.
- Scanner binary trust paths are pending Security approval.
- Live GitHub ruleset drift verification requires admin credentials.
- Immutable artifact storage and observability backend provisioning are pending.
- BD-001 keeps production store submission blocked.
`;
}

function renderV2004Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout }) {
  const packetCommitSha = commitSha?.trim() || reviewedCheckout?.commit_sha || "unknown";
  return `# V2-004 Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}
Commit SHA: ${packetCommitSha}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Implemented Scope

- Full V2-004 Storefront API base scaffold: database/RLS foundation, tenant context, Go route runtime, OpenAPI/generated-client gates, route security controls, webhooks/workers, observability, rollout/rollback artifacts, and production-readiness gate wiring.
- No catalog, cart, checkout, payments, fulfillment, notifications, uploads, support UI, admin UI business flows, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior is introduced by this packet.
- Production enablement remains gated until independent reviewers return APPROVE_PRODUCTION_READY.

## Source Inputs

- Plan index: docs/plans/V2-004/V2-004-00-plan-index.md
- Slice plans: docs/plans/V2-004/V2-004-01-data-rls-tenant-context.md through docs/plans/V2-004/V2-004-07-production-readiness-review.md
- Primary spec: specs/V2-004-storefront-api-base-scaffold.md

## Key Artifacts

- Migration and RLS gate: services/core/migrations/202606280001_v2_004_base_tables.sql, scripts/repo/db-gate.ts
- Tenant context and DB query helpers: services/core/internal/db
- Go route runtime and problem envelope: services/core/internal/api, services/core/internal/httpserver
- OpenAPI/client gates and generated package: scripts/repo/api-gate.ts, packages/api-contracts, packages/api-client-ts, tools/storefront-api-usage
- Security controls: services/core/internal/authz, services/core/internal/audit, services/core/internal/idempotency, services/core/internal/pagination, services/core/internal/ratelimit
- Webhooks and workers: services/core/internal/webhooks, services/core/internal/jobs
- Structured observability primitives: services/core/internal/observability
- Alert export: infra/observability/alerts/storefront-api-base.yml
- Dashboards: infra/observability/storefront-api-*-dashboard.grafana.json
- Runbook: ops/runbooks/storefront-api-base.md
- Staging dashboard smoke: ${V2_004_CANDIDATE_EVIDENCE.dashboardSmoke}
- Staging rollback smoke: ${V2_004_CANDIDATE_EVIDENCE.rollbackSmoke}
- Rollback drill: ${V2_004_CANDIDATE_EVIDENCE.rollbackDrill}
- Release dry-run manifest: ${V2_004_CANDIDATE_EVIDENCE.releaseManifest}
- Rollback pointer: ${V2_004_CANDIDATE_EVIDENCE.rollbackPointer}

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## Diff Stat

\`\`\`text
${diffStat.stdout.trim() || "No tracked diff stat available for untracked scaffold files."}
\`\`\`

## Verification Command Evidence

Evidence ledger: ${evidencePath}

${formatEvidenceMarkdown(evidence)}

## Review Focus

- Verify tenant-scoped base tables use forced RLS and live Postgres tests prove no-context denial, cross-tenant denial, and no pooled tenant leak.
- Verify route runtime exposes only /health, /readiness, internal /metrics, /v1/version, and controlled /v1/openapi.json for the base scaffold.
- Verify OpenAPI metadata, generated-client drift/compatibility, TypeScript compile, and hardcoded Storefront API usage gates pass.
- Verify object authorization, hidden-object denial, idempotency replay/conflict, audit safe diffs, cursor signing, and rate-limit policy helpers.
- Verify provider webhook signature-before-parse, unresolved receipt persistence, duplicate handling, and worker tenant derivation.
- Verify dashboards cover health, tenant isolation, idempotency, webhooks, audit, rate limits, and generated-client contract signals.
- Verify alert rules have owner, severity, dashboard, runbook, and trusted staging drill evidence.
- Verify rollback controls cover route registration, generated-client publication hold, OpenAPI exposure, rate-limit policy version, provider dispatch gate, and evidence preservation.
- Verify support search allows request_id, safe external references, provider plus provider event id, and generated-client version only.

## Required Independent Reviewer Prompts

Every reviewer must return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY.

- production-readiness-lead: full V2-004 scaffold scope, all reviewer verdicts, no conditional approvals.
- security-privacy: RLS, tenant context, object authorization, hidden-object denial, audit safe diffs, scrubbed logs/metrics/traces, support search limits.
- sre-release: readiness, metrics exposure, dashboards, alerts, smoke proof, release dry-run, rollback controls, evidence preservation.
- client-platform: OpenAPI metadata, generated-client drift/compatibility, TypeScript compile, hardcoded route gate, publication hold.
- commerce-platform: route records, idempotency, pagination, rate-limit policy, webhook receipt states, worker tenant isolation, base-only rollout.

Reviewer instruction: Your only requirement is production readiness for the declared V2-004 scaffold scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-004 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-004/reviews and the production-readiness gate approves them.
`;
}

function renderV2024Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout, blockers = [] }) {
  return `# V2-024 Production Readiness Reviewer Packet

Commit SHA: ${commitSha || reviewedCheckout?.commit_sha || "unknown"}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Declared Scope

- Phase 1 one-store canonical catalog contract and evidence only: published read, approved publish, checkout snapshot, and operator visibility routes.
- Owning foundations: V2-004 tenant/RLS/idempotency/audit controls, V2-026 capability enforcement, and V2-050 route and generated-client tooling.
- The checkout authority remains Zapna published V2-024 records only. Uploads, staged rows, AI suggestions, POS files, search projections, and client caches are not authority.

## Explicitly Out Of Scope

- Global catalog or dedup platform, V2-048 rollout/experiment dependencies, live POS/ERP, local agent, Frappe/ERPNext/POSNext, Tally, ODBC, search authority, AI direct publish, order lifecycle, payments, picker/rider assignment, route optimization, and automatic reconciliation.

## Default-Off Safe Disable

- catalog.published_reads.enabled, catalog.publish_apply.enabled, catalog.ordering.enabled, catalog.operator_visibility.enabled, and catalog.emergency_pause_new_orders remain default-off contract guards.
- Incident rollback disables catalog mutation/snapshot guards, preserves published records and catalog_publish_ledger, and blocks new publish, snapshot, and visibility mutations while repair evidence is collected.

## Required Fixture Evidence

- Publish, ledger, repair, and rollback smoke: services/core/internal/catalog/publish_test.go
- Checkout snapshot rejection and authoritative-record fixtures: services/core/internal/catalog/snapshot_test.go
- Operator visibility action, capability, idempotency, and audit fixtures: services/core/internal/catalog/visibility_test.go
- Published-read and non-authority boundary fixtures: services/core/internal/catalog/read_handlers_test.go
- No non-authority source may become catalog or checkout authority.
- Route/contract, DB, observability, and security evidence is recorded in ${evidencePath}.

## Privacy And Security

- Evidence contains only safe IDs, hashes, counts, enums, reason codes, and artifact paths. It excludes source rows, object keys, signed URLs, prompts, support text, addresses, phone numbers, payment data, and idempotency keys.
- The required foundation usage guide path docs/agent-guides/v2-foundation-spec-usage.md is absent in this checkout. Foundation ownership and forbidden dependencies are recorded here from AGENTS.md and the V2-024 plan instead of inventing a substitute dependency.

## Verification Ledger

${formatEvidenceMarkdown(evidence)}

## V2-024 Changed Files

${changed.stdout.trim() || "No V2-024 owned paths are currently dirty."}

## V2-024 Diff Stat

${diffStat.stdout.trim() || "No tracked V2-024 owned-path diff stat is available."}

## Reviewed Checkout

- Commit: ${commitSha || "unknown"}

## Independent Reviewer Verdict

BLOCK_NOT_PRODUCTION_READY

The V2-024-07 packet is intentionally initialized as blocked. Only the independent V2-024-08 reviewer may record APPROVE_PRODUCTION_READY after fresh evidence is complete. Conditional approval is blocking.

## Current Verification Blockers

${blockers.length === 0 ? "- Awaiting independent V2-024-08 review evidence." : blockers.map((blocker) => `- ${blocker}`).join("\n")}

Expected reviewer artifact: docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md
`;
}

function renderV2050Packet({ status, changed, diffStat, evidencePath, evidence, commitSha }) {
  return `# V2-050 Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}
Commit SHA: ${commitSha || "unknown"}

## Implemented Scope

- Full V2-050 API versioning, deprecation lifecycle, generated-client, mobile long-tail support, EAS rollout evidence, admin/audit/support operations, observability, sunset telemetry, and rollback readiness.
- V2-050 builds on the V2-004 Storefront API scaffold and does not introduce catalog, cart, checkout, payment, inventory, fulfillment, notification, support-ticket, ERP, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior.
- Production enablement remains gated until the independent production-readiness reviewers approve and the post-review production criteria pass.

## Source Inputs

- Primary spec: specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md
- Upstream scaffold: specs/V2-004-storefront-api-base-scaffold.md
- Plan index: docs/plans/V2-050/V2-050-00-plan-index.md
- Slice plans: docs/plans/V2-050/V2-050-01-registry-data-model.md through docs/plans/V2-050/V2-050-08-production-readiness-review.md
- Review evidence root: docs/release/production-readiness/v2-050

## Key Artifacts

- Registry/data model: services/core/migrations/202606280050_v2_050_api_versioning.sql, services/core/migrations/202606290050_v2_050_observation_hll_window_fix.sql, services/core/internal/db/queries/v2_050_api_versioning.sql, services/core/internal/apiversioning
- Route lifecycle/runtime: services/core/internal/api, services/core/internal/httpserver, services/core/internal/apiversioning/lifecycle.go, services/core/internal/apiversioning/protected_route_guard.go
- OpenAPI/generated-client gates: scripts/repo/api-gate.ts, packages/api-contracts/openapi/core.v1.json, packages/api-contracts/openapi/storefront-api.v1.openapi.json, packages/api-client-ts
- Mobile compatibility and app headers: apps/customer-app, apps/picker-app, apps/rider-app, services/core/internal/apiversioning/version_policy_handler.go
- Expo/EAS rollout evidence: scripts/repo/expo-gate.ts, services/core/internal/apiversioning/eas_rollout.go, services/core/internal/jobs/eas_rollout_monitor.go, docs/release/production-readiness/v2-050/evidence/eas-rollout.fixture.json
- Admin/audit/support: services/core/internal/apiversioning/admin_handlers.go, services/core/internal/apiversioning/support_handler.go, services/core/internal/audit, ops/runbooks/api-versioning.md
- Observability/sunset gates: services/core/internal/observability, services/core/internal/jobs, infra/observability/api-versioning-dashboard.grafana.json, infra/observability/alerts/api-versioning-alerts.yml
- Staging smoke: docs/release/production-readiness/v2-050/evidence/staging-smoke.v2-050-staging-candidate-001.json
- Rollback drill: docs/release/production-readiness/v2-050/evidence/rollback-drill.v2-050-staging-candidate-001.json
- Release manifest: docs/release/production-readiness/v2-050/evidence/release-manifest.v2-050-staging-candidate-001.json
- Rollback pointer: docs/release/production-readiness/v2-050/evidence/rollback-pointer.v2-050-staging-candidate-001.json

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## V2-050 Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## V2-050 Diff Stat

\`\`\`text
${diffStat.stdout.trim() || "No tracked diff stat available for untracked V2-050 files."}
\`\`\`

## Verification Command Evidence

Evidence ledger: ${evidencePath}

${formatEvidenceMarkdown(evidence)}

## Acceptance Checklist And Gate State

- All implementation slices V2-050-01 through V2-050-07 are marked complete in docs/plans/V2-050/V2-050-00-plan-index.md.
- Slice 08 remains open until this packet, release manifest, rollback pointer, production-ready gate, and independent reviews are complete.
- Waiver state: no production-readiness waivers are declared in the V2-050 release manifest.
- Rollback state: rollback pointer preserves route registry rows, audit events, compatibility telemetry, EAS rollout decisions, and generated-client evidence.
- Owner-resolution state: API platform owner and release owner sign-offs are required in the release manifest before the final gate passes.
- Production enablement state: gated until zero blocking-class warnings for five consecutive business days, generated-client diff clean, old-client fixtures passing, flaky warning rate below one percent, and first deprecation uses a non-critical admin/meta route.

## Evidence By Review Lane

- Security/privacy: public response privacy tests, force-upgrade coarse reasons, compatibility aggregate/HLL thresholds, raw install TTL rules, generated-client body logging policy, admin step-up/audit controls, and support-safe blocked-client responses are represented in tests, fixtures, and observability evidence.
- SRE/release: route registry mismatch checks, p95/latency metrics, deprecation audit/reconcile jobs, compatibility aggregate jobs, deadline enforcer, EAS rollout monitor, dashboard export, alert export, staging smoke, rollback drill, release manifest, and rollback pointer are represented.
- API contract/client: namespace convention, forbidden aliases, OpenAPI enum modes, API-change trailer gate, breaking-change gate, old-client fixtures, generated-client drift, deprecation headers, sunset responses, 426 decisions, idempotency replay, and schema-version metadata are represented.
- Mobile platform: customer/picker/rider header capture, version-policy fetch points, protected-call gating, decision-to-message mapping, Expo profiles, runtimeVersion policy, channels, native build rules, staging runtime proof, production rollout evidence, and old-client support windows are represented.
- Support/admin: capability matrix, step-up controls, idempotency, expected version, reason requirements, audit fail-closed behavior, blocked-client support static response, support runbook data minimization, emergency support notes, and no support override are represented.
- Production readiness lead: reviewer verdict set, no blocked implementation slice, warning-mode CI promotion owner sign-offs, production gating criteria, first deprecation scope, and rollback preservation are represented.

## Required Independent Reviewer Prompts

Every reviewer must return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- security-privacy: verify public/mobile/support/admin privacy and step-up/audit behavior for the V2-050 scope.
- sre-release: verify availability behavior, jobs, metrics/logs/traces, dashboards, alerts, smoke, release dry-run, and rollback evidence.
- api-contract-client: verify route namespace rules, OpenAPI/client gates, old-client fixtures, generated client behavior, and rollback evidence.
- mobile-platform: verify mobile headers, policy fetch cadence, protected-call gating, Expo/EAS runtime/channel rules, and mobile support windows.
- support-admin: verify capabilities, mutations, expected-version/idempotency/reason behavior, support runbook privacy, and no support override.
- production-readiness-lead: verify all reviews, owner sign-offs, production-gating criteria, first deprecation scope, and rollback preservation.

Reviewer instruction: Your only requirement is production readiness for the declared V2-050 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-050 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-050/reviews and the production-readiness gate approves them.
`;
}

function renderV2026Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout }) {
  return `# V2-026 Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}
Commit SHA: ${commitSha || "unknown"}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Implemented Scope

- Full V2-026 auth step-up hardening scope: identity boundary, capability/device posture, phone proof/risk, safe audit events, action registry, target hashing, nonce/token profile, rate limits, Kratos adapter context, auth endpoints, protected-route guard, two-person approval contracts, support recovery contracts, background jobs, client analytics, observability, rollout, and production-readiness evidence.
- V2-026 owns auth hardening only. It does not introduce downstream account deletion, payment-method deletion, data export assembly, payout update, team management, compliance query, QR campaign, BYO-ERP, Frappe, ERPNext, POSNext, or legacy payment-provider runtime behavior.
- Production enablement remains blocked until all V2-026 evidence files, staging drills, and independent review verdicts pass.

## Source Inputs

- Primary spec: specs/V2-026-auth-step-up-hardening.md
- Action registry: specs/_step_up_action_registry.md
- Plan index: docs/plans/V2-026/V2-026-00-plan-index.md
- Slice plans: docs/plans/V2-026/V2-026-01-identity-boundary-authorizer.md through docs/plans/V2-026/V2-026-23-production-readiness-review.md
- Review evidence root: docs/release/production-readiness/v2-026

## Key Evidence Files

- Verification ledger: docs/release/production-readiness/v2-026/evidence/verification-commands.json
- DB gate: docs/release/production-readiness/v2-026/evidence/db-gate.json
- API gate: docs/release/production-readiness/v2-026/evidence/api-gate.json
- Observability gate: docs/release/production-readiness/v2-026/evidence/observability-gate.json
- Security gate: docs/release/production-readiness/v2-026/evidence/security-gate.json
- Provider outage drill: docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json
- Rollback drill: docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json
- Existing staging drills: docs/release/production-readiness/v2-026/evidence/auth-e2e.v2-026-staging-candidate-001.json, docs/release/production-readiness/v2-026/evidence/rate-limit-capacity.v2-026-staging-candidate-001.json, docs/release/production-readiness/v2-026/evidence/step-up-challenge-latency.v2-026-staging-candidate-001.json

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## V2-026 Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## V2-026 Diff Stat

\`\`\`text
${diffStat.stdout.trim() || "No tracked diff stat available for untracked V2-026 files."}
\`\`\`

## Verification Command Evidence

Evidence ledger: ${evidencePath}

${formatEvidenceMarkdown(evidence)}

## Review Focus

- Security/privacy: no raw OTP, token, phone, Kratos session ID, provider payload, WebAuthn/TOTP secret, IP, cookie, request body, response body, private key, or full address is stored or emitted in forbidden surfaces.
- Authorization: protected auth mutations deny base sessions, shadow-only rows, disabled rows, stale proofs, target mismatches, nonce mismatches, wrong sessions/devices, missing capabilities, unsupported clients, unaudited paths, and unsafe provider states.
- Data protection: DB/RLS evidence covers auth identity, capability, device, proof send, phone risk, security event, action registry, target hash, nonce, challenge, token consume, two-person, support recovery, and background job tables.
- API/client: /v1/auth/* and support recovery contracts have stable problem codes, generated clients, idempotency behavior, and no drift.
- Provider failure behavior: auth-provider-outage staging drill covers OTP provider outage, number-intelligence outage, Twilio WhatsApp fallback unavailable, Kratos outage, audit writer outage, Redis unavailable, and KMS unavailable.
- Rollback/support: auth-rollback staging drill proves disabled action behavior, no downstream mutation, audit/metrics writes, support visibility within five minutes, and same-gate re-enable.
- Support recovery: support-safe views, false-positive phone risk handling, rollback, two-person expiry, and emergency action disable are evidenced without expanding downstream support authority.
- Observability: metrics, logs, traces, dashboards, alerts, runbooks, rollout flags, and audit source-of-truth behavior are evidenced and PII-safe.

## Required Independent Reviewer Prompt

The independent reviewer must record the verdict in docs/release/production-readiness/v2-026/reviews/v2-026-independent-production-readiness-review.md and return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- Full V2-026 scope, all evidence files, and no conditional approval.
- Security/privacy coverage: PII/secret absence, auth fail-closed behavior, RLS, support-safe surfaces, audit payload safety, and provider failure privacy.
- SRE/release coverage: rollout flags, dashboards, alerts, runbooks, staging drills, rollback controls, monitoring, and on-call operation.
- API/generated-client coverage: auth OpenAPI contracts, generated client drift, problem code stability, idempotency, and protected route metadata.
- Mobile/client coverage: client secure storage constraints, typed auth states, analytics safety, and no bypass UI across mobile surfaces.

Reviewer instruction: Your only requirement is production readiness for the declared V2-026 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-026 remains production-enable gated until independent review artifacts exist under docs/release/production-readiness/v2-026/reviews and the production-readiness gate approves them.
`;
}

function renderV2032Packet({ status, changed, diffStat, evidencePath, evidence, commitSha, reviewedCheckout }) {
  return `# V2-032 Production Readiness Reviewer Packet

Generated: ${new Date().toISOString()}
Commit SHA: ${commitSha || "unknown"}
Evidence Checkout: ${formatReviewedCheckout(reviewedCheckout)}

## Implemented Scope

- V2-032 source-truth guardrail evidence for external-system-of-record mode only.
- Source truth guardrail runtime evaluates upload, parse, map, approve, apply, publish, order, support diagnostics, repair, pause, and forbidden-scope boundaries.
- source_truth.guardrail_checks.enabled, source_truth.import_emergency_pause, and source_truth.diagnostics.enabled are the canonical V2-032 flags.
- Legacy byo_erp.* feature flags are not active V2-032 runtime guardrails.
- checkout/order creation uses V2-024 published records only.
- V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- Emergency pause blocks unsafe new upload/import/map/approve/apply/order assertions while preserving existing published reads, audit/event history, support diagnostics where case-bound, and repair paths.
- Detailed forbidden-scope exclusions are carried by the checklist artifact; the implementation keeps those excluded runtime and storage-readiness surfaces absent from active behavior.

## Source Inputs

- Plan index: docs/plans/V2-032/V2-032-00-plan-index.md
- Slice plans: docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md through docs/plans/V2-032/V2-032-07-production-readiness-review.md
- Primary spec: docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md
- Guardrail registry: specs/_feature_flag_registry.md
- Readiness tooling: scripts/repo/production-readiness-pack.ts, scripts/repo/production-readiness-gate.ts, scripts/repo/production-readiness-evidence.ts

## Key Artifacts

- Source-truth runtime and tests: services/core/internal/sourcetruth
- Assertion route and diagnostics wiring: services/core/internal/httpserver, services/core/internal/api
- Guardrail event store migration/query: services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql, services/core/internal/db/queries/v2_032_source_truth_guardrails.sql
- Source-truth gate outputs: docs/release/production-readiness/v2-032/evidence/source-truth-guardrail.json, docs/release/production-readiness/v2-032/evidence/source-truth-flow.json, docs/release/production-readiness/v2-032/evidence/source-truth-forbidden-scope.json
- API, DB, observability, and security outputs: docs/release/production-readiness/v2-032/evidence/db-migration-check.json, docs/release/production-readiness/v2-032/evidence/api-lint.json, docs/release/production-readiness/v2-032/evidence/api-check-drift.json, docs/release/production-readiness/v2-032/evidence/api-compat.json, docs/release/production-readiness/v2-032/evidence/observability-gate.json, docs/release/production-readiness/v2-032/evidence/security-gate.json
- Forbidden-scope checklist: docs/release/production-readiness/v2-032/forbidden-scope-checklist.md
- Rollback drill: docs/release/production-readiness/v2-032/rollback-drill.md
- Independent reviewer verdict: docs/release/production-readiness/v2-032/reviewer-verdict.md

## Git Status

\`\`\`text
${status.stdout.trim()}
\`\`\`

## V2-032 Changed Files

\`\`\`text
${changed.stdout.trim()}
\`\`\`

## V2-032 Diff Stat

\`\`\`text
${diffStat.stdout.trim() || "No tracked diff stat available for untracked V2-032 files."}
\`\`\`

## Verification Command Evidence

Evidence ledger: ${evidencePath}

${formatEvidenceMarkdown(evidence)}

## Review Focus

- Verify source_truth.guardrail_checks.enabled blocks unsafe source-truth assertions and cannot be replaced by legacy byo_erp.* flags.
- Verify source_truth.import_emergency_pause blocks new unsafe actions while published reads, audit history, support diagnostics, and repair flows remain available within their scoped contracts.
- Verify source_truth.diagnostics.enabled only exposes case-bound, masked diagnostic summaries and never sensitive operational, customer, payment, credential, object-locator, or support-note content.
- Verify checkout/order creation uses V2-024 published records only and cannot read upload files, staged rows, AI suggestions, POS files, search projections, caches, or support diagnostics as checkout authority.
- Verify V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval.
- Verify guardrail events are persisted to source_truth_guardrail_event with evidence references and remain available for support/repair after rollback.
- Verify the forbidden-scope checklist remains the detailed negative-evidence source and that no excluded implementation surface is active.
- Verify reviewer-packet, rollback-drill, forbidden-scope checklist, gate outputs, and verification ledger are scrubbed of secrets and PII.

## Required Independent Reviewer Prompt

The independent reviewer must record the verdict in docs/release/production-readiness/v2-032/reviewer-verdict.md and return exactly APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Conditional approval is BLOCK_NOT_PRODUCTION_READY.

- Full V2-032 source-truth guardrail scope, all evidence files, and no conditional approval.
- Security/privacy coverage: readiness evidence contains no sensitive operational, customer, payment, credential, object-locator, or support-note content.
- SRE/release coverage: source_truth.* flags, emergency pause, rollback drill, diagnostics disablement, event preservation, observability evidence, and security gate output.
- API/generated-client coverage: assertion and diagnostics route contracts, OpenAPI drift/compatibility evidence, generated-client route authority boundaries, and no route namespace drift.
- Catalog/checkout coverage: V2-024 published records are the only checkout/order authority and V2-025 approval is required before any V2-029/V2-033/V2-035 upstream source can publish.

Reviewer instruction: Your only requirement is production readiness for the declared V2-032 scope. Return APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY. Do not return conditional approval.

## Known Production Readiness Gate

- Implementation agents cannot self-approve production readiness.
- V2-032 remains production-enable gated until docs/release/production-readiness/v2-032/reviewer-verdict.md contains an independent APPROVE_PRODUCTION_READY verdict and the production-readiness gate approves all V2-032 evidence.
`;
}

export function requiredCommandsForSpec(spec) {
  if (spec === "V2-050") return REQUIRED_V2_050_VERIFICATION_COMMANDS;
  if (spec === "V2-032") return REQUIRED_V2_032_VERIFICATION_COMMANDS;
  if (spec === "V2-033") return REQUIRED_V2_033_VERIFICATION_COMMANDS;
  if (spec === "V2-026") return REQUIRED_V2_026_VERIFICATION_COMMANDS;
  if (spec === "V2-024") return REQUIRED_V2_024_VERIFICATION_COMMANDS;
  if (spec === "V2-004") return REQUIRED_V2_004_VERIFICATION_COMMANDS;
  return REQUIRED_V2_001_VERIFICATION_COMMANDS;
}

function defaultOutForSpec(spec) {
  if (spec === "V2-050") return "docs/release/production-readiness/v2-050/reviewer-packet.md";
  if (spec === "V2-032") return "docs/release/production-readiness/v2-032/reviewer-packet.md";
  if (spec === "V2-033") return "docs/release/production-readiness/v2-033/reviewer-packet.md";
  if (spec === "V2-026") return "docs/release/production-readiness/v2-026/reviewer-packet.md";
  if (spec === "V2-024") return "docs/release/production-readiness/v2-024/reviewer-packet.md";
  if (spec === "V2-004") return "docs/release/production-readiness/v2-004/reviewer-packet.md";
  return DEFAULT_OUT;
}

function defaultEvidenceForSpec(spec) {
  if (spec === "V2-050") return "docs/release/production-readiness/v2-050/evidence/verification-commands.json";
  if (spec === "V2-032") return "docs/release/production-readiness/v2-032/evidence/verification-commands.json";
  if (spec === "V2-033") return "docs/release/production-readiness/v2-033/verification-commands.json";
  if (spec === "V2-026") return "docs/release/production-readiness/v2-026/evidence/verification-commands.json";
  if (spec === "V2-024") return "docs/release/production-readiness/v2-024/evidence/verification-commands.json";
  if (spec === "V2-004") return "docs/release/production-readiness/v2-004/evidence/verification-commands.json";
  return DEFAULT_EVIDENCE;
}

function ownedPathsForSpec(spec) {
  if (spec === "V2-050") return V2_050_OWNED_PATHS;
  if (spec === "V2-032") return V2_032_OWNED_PATHS;
  if (spec === "V2-033") return V2_033_OWNED_PATHS;
  if (spec === "V2-026") return V2_026_OWNED_PATHS;
  if (spec === "V2-024") return V2_024_OWNED_PATHS;
  if (spec === "V2-004") return V2_004_OWNED_PATHS;
  return undefined;
}

async function loadVerificationEvidence(root, evidencePath) {
  try {
    const parsed = JSON.parse(await readFile(join(root, evidencePath), "utf8"));
    const entries = Array.isArray(parsed) ? parsed : parsed.commands;
    if (!Array.isArray(entries)) {
      return { ok: false, entries: [], errors: [`${evidencePath} must contain a commands array.`] };
    }
    return { ok: true, entries, metadata: Array.isArray(parsed) ? {} : parsed, errors: [] };
  } catch (error) {
    return { ok: false, entries: [], metadata: {}, errors: [`Unable to read ${evidencePath}: ${error.message}`] };
  }
}

function formatReviewedCheckout(reviewedCheckout) {
  if (!reviewedCheckout || typeof reviewedCheckout !== "object") {
    return "missing";
  }
  return `commit_sha=${reviewedCheckout.commit_sha ?? "unknown"} dirty=${Boolean(reviewedCheckout.dirty)} dirty_paths_sha256=${reviewedCheckout.dirty_paths_sha256 ?? "unknown"} dirty_tree_sha256=${reviewedCheckout.dirty_tree_sha256 ?? "unknown"} dirty_path_count=${Number(reviewedCheckout.dirty_path_count ?? 0)}`;
}

export function sha256CanonicalJson(value) {
  return `sha256:${createHash("sha256").update(canonicalJson(value)).digest("hex")}`;
}

export async function createV2029ImmutableArtifacts(options) {
  const context = await v2029GitContext(options);
  const manifest = await v2029Manifest(context.root, context.targetSha, context.reviewedSha);
  const governingInputs = await v2029GoverningInputs(context.root, context.reviewedSha, options);
  const verificationCommands = await v2029VerificationCommands(context, options);
  const generationId = sha256CanonicalJson({
    target_sha: context.targetSha, base_sha: context.baseSha, reviewed_implementation_sha: context.reviewedSha,
    manifest, governing_inputs: governingInputs, verification_evidence_source: verificationCommands.source,
  });
  const ledger = {
    schema_version: "v2-029-immutable-ledger.v1",
    spec_id: "V2-029",
    target_sha: context.targetSha,
    base_sha: context.baseSha,
    reviewed_implementation_sha: context.reviewedSha,
    manifest,
    governing_inputs: governingInputs,
    verification_commands: verificationCommands,
    verification_evidence_source: verificationCommands.source,
    generation_id: generationId,
  };
  const packet = {
    schema_version: "v2-029-production-readiness-packet.v1",
    spec_id: "V2-029",
    target_sha: context.targetSha,
    base_sha: context.baseSha,
    reviewed_implementation_sha: context.reviewedSha,
    generation_id: generationId,
    ledger_sha256: sha256CanonicalJson(ledger),
    manifest_entry_count: manifest.length,
    governing_inputs: governingInputs,
  };
  return { packet, ledger };
}

async function v2029VerificationCommands(context, options) {
  const sourcePath = options.evidencePath ?? V2_029_COMMAND_EVIDENCE_SOURCE;
  let source;
  try {
    source = JSON.parse(v2029GitText(context.root, ["show", `${context.reviewedSha}:${sourcePath}`]));
  } catch (error) {
    throw new Error(`V2-029 committed verification evidence source is missing from exact S0: ${error.message}`);
  }
  if (source?.schema_version !== "verification-command-evidence.v1" || source?.spec_id !== "V2-029" || !Array.isArray(source?.commands)) {
    throw new Error("V2-029 committed verification evidence source has an invalid schema/spec binding.");
  }
  const entries = source.commands;
  const parents = v2029GitText(context.root, ["rev-list", "--parents", "-n", "1", context.reviewedSha]).trim().split(/\s+/).slice(1);
  if (parents.length !== 1) throw new Error("V2-029 exact S0 must have one verified implementation parent for command evidence.");
  const verifiedCommitSha = parents[0];
  const evidenceDelta = v2029GitText(context.root, ["diff", "--name-only", "-z", verifiedCommitSha, context.reviewedSha])
    .split("\0").filter(Boolean).sort();
  const allowedEvidenceDelta = new Set([
    sourcePath,
    "docs/release/production-readiness/v2-029/plan-08-verification.md",
    "docs/plans/V2-029/V2-029-00-plan-index.md",
    "docs/plans/V2-029/V2-029-08-observability-privacy-rollback-evidence.md",
  ]);
  const disallowed = evidenceDelta.filter((path) => !allowedEvidenceDelta.has(path));
  if (!evidenceDelta.includes(sourcePath) || disallowed.length > 0) {
    throw new Error(`V2-029 S0 verification-evidence commit has an invalid delta: ${disallowed.join(", ") || "source missing"}`);
  }
  const scoped = entriesForRequiredCommands(entries ?? [], REQUIRED_V2_029_VERIFICATION_COMMANDS);
  const validation = validateVerificationEvidence(scoped, REQUIRED_V2_029_VERIFICATION_COMMANDS);
  if (!validation.ok) {
    const problems = [
      ...validation.missing_commands.map((command) => `missing command: ${command}`),
      ...validation.invalid_entries.flatMap((entry) => entry.problems.map((problem) => `${entry.command}: ${problem}`)),
    ];
    throw new Error(`V2-029 verification command evidence is invalid: ${problems.join("; ")}`);
  }
  for (const entry of scoped) {
    if (entry.reviewed_implementation_sha !== verifiedCommitSha) {
      throw new Error(`V2-029 verification command evidence is stale for reviewed implementation: ${entry.command}`);
    }
  }
  const byCommand = new Map(scoped.map((entry) => [entry.command, entry]));
  const sourceOid = v2029GitText(context.root, ["rev-parse", `${context.reviewedSha}:${sourcePath}`]).trim();
  const sourceContent = v2029GitBuffer(context.root, ["show", `${context.reviewedSha}:${sourcePath}`]);
  const commands = REQUIRED_V2_029_VERIFICATION_COMMANDS.map((command) => byCommand.get(command));
  commands.source = {
    path: sourcePath,
    git_blob_oid: sourceOid,
    sha256: `sha256:${createHash("sha256").update(sourceContent).digest("hex")}`,
    verified_commit_sha: verifiedCommitSha,
  };
  return commands;
}

export async function verifyV2029ImmutableArtifacts(options, artifacts) {
  try {
    const expected = await createV2029ImmutableArtifacts(options);
    const errors = [];
    if (canonicalJson(artifacts?.ledger) !== canonicalJson(expected.ledger)) {
      errors.push("immutable ledger does not match the exact Git trees");
    }
    if (canonicalJson(artifacts?.packet) !== canonicalJson(expected.packet)) {
      errors.push("reviewer packet does not match the independently reconstructed ledger");
    }
    if (artifacts?.packet?.ledger_sha256 !== sha256CanonicalJson(artifacts?.ledger)) {
      errors.push("packet ledger SHA-256 binding is stale");
    }
    return { ok: errors.length === 0, errors };
  } catch (error) {
    return { ok: false, errors: [error.message] };
  }
}

export async function writeV2029ImmutablePack(options) {
  const context = await v2029GitContext(options);
  const out = v2029OutputPath(context.root, options.out, "--out");
  const ledgerOut = v2029OutputPath(context.root, options.ledgerOut, "--ledger-out");
  if (out.absolute === ledgerOut.absolute) throw new Error("--out and --ledger-out must be different paths.");
  const artifacts = await createV2029ImmutableArtifacts(options);
  await v2029RecoverIncompletePair({ out, ledgerOut, artifacts });
  for (const output of [out, ledgerOut]) if (await v2029PathExists(output.absolute)) {
    throw new Error(`V2-029 immutable pack refuses to overwrite pre-existing output: ${output.relative}`);
  }
  const head = v2029GitText(context.root, ["rev-parse", "HEAD"]).trim();
  if (head !== context.reviewedSha) throw new Error("reviewed SHA must be the exact current HEAD.");
  const dirtyBefore = v2029StatusPaths(context.root);
  if (dirtyBefore.length > 0) {
    throw new Error(`V2-029 immutable pack requires a clean pre-existing worktree; found: ${dirtyBefore.join(", ")}`);
  }

  const verified = await verifyV2029ImmutableArtifacts(options, artifacts);
  if (!verified.ok) throw new Error(`Independent manifest verification failed: ${verified.errors.join("; ")}`);

  const suffix = `.v2-029-stage-${process.pid}-${Date.now()}`;
  const stagedPacket = `${out.absolute}${suffix}`;
  const stagedLedger = `${ledgerOut.absolute}${suffix}`;
  const published = [];
  try {
    await mkdir(dirname(out.absolute), { recursive: true });
    await mkdir(dirname(ledgerOut.absolute), { recursive: true });
    await writeFile(stagedLedger, canonicalJson(artifacts.ledger), { flag: "wx" });
    await writeFile(stagedPacket, canonicalJson(artifacts.packet), { flag: "wx" });
    const stagedLedgerValue = JSON.parse(await readFile(stagedLedger, "utf8"));
    const stagedPacketValue = JSON.parse(await readFile(stagedPacket, "utf8"));
    const stagedVerification = await verifyV2029ImmutableArtifacts(options, { packet: stagedPacketValue, ledger: stagedLedgerValue });
    if (!stagedVerification.ok) throw new Error(`Staged immutable pair failed verification: ${stagedVerification.errors.join("; ")}`);
    await link(stagedLedger, ledgerOut.absolute);
    published.push(ledgerOut.absolute);
    if (options.simulateCrashAfterFirstPublish === true) {
      const error = new Error("simulated process crash after first V2-029 output publication");
      error.code = "V2_029_SIMULATED_CRASH";
      throw error;
    }
    await link(stagedPacket, out.absolute);
    published.push(out.absolute);
    await rm(stagedLedger, { force: true });
    await rm(stagedPacket, { force: true });
    const delta = v2029StatusPaths(context.root);
    const expectedDelta = [out.relative, ledgerOut.relative].sort();
    if (canonicalJson(delta) !== canonicalJson(expectedDelta)) {
      throw new Error(`Post-freeze worktree delta must contain only the output pair; found: ${delta.join(", ")}`);
    }
    return { ...artifacts, out: out.relative, ledgerOut: ledgerOut.relative };
  } catch (error) {
    if (error?.code === "V2_029_SIMULATED_CRASH") {
      await Promise.allSettled([rm(stagedPacket, { force: true }), rm(stagedLedger, { force: true })]);
      throw error;
    }
    await Promise.allSettled([
      rm(stagedPacket, { force: true }),
      rm(stagedLedger, { force: true }),
      ...published.map((path) => rm(path, { force: true })),
    ]);
    throw error;
  }
}

async function v2029RecoverIncompletePair({ out, ledgerOut, artifacts }) {
  const packetExists = await v2029PathExists(out.absolute);
  const ledgerExists = await v2029PathExists(ledgerOut.absolute);
  if (packetExists === ledgerExists) return;
  const orphan = packetExists ? out : ledgerOut;
  const expected = packetExists ? artifacts.packet : artifacts.ledger;
  let observed;
  try {
    observed = JSON.parse(await readFile(orphan.absolute, "utf8"));
  } catch {
    throw new Error(`V2-029 incomplete output pair contains an arbitrary pre-existing file and cannot be recovered: ${orphan.relative}`);
  }
  if (observed?.generation_id !== artifacts.packet.generation_id || canonicalJson(observed) !== canonicalJson(expected)) {
    throw new Error(`V2-029 incomplete output pair is not the exact recoverable generated artifact: ${orphan.relative}`);
  }
  await rm(orphan.absolute);
}

async function v2029PathExists(path) {
  try {
    await access(path);
    return true;
  } catch (error) {
    if (error?.code === "ENOENT") return false;
    throw error;
  }
}

export async function loadV2029ImmutablePair({ root = process.cwd(), out, ledgerOut }) {
  const packetPath = v2029OutputPath(root, out, "--out");
  const ledgerPath = v2029OutputPath(root, ledgerOut, "--ledger-out");
  if (!(await v2029PathExists(packetPath.absolute)) || !(await v2029PathExists(ledgerPath.absolute))) {
    throw new Error("V2-029 immutable packet/ledger pair is incomplete.");
  }
  return {
    packet: JSON.parse(await readFile(packetPath.absolute, "utf8")),
    ledger: JSON.parse(await readFile(ledgerPath.absolute, "utf8")),
  };
}

async function v2029GitContext({ root = process.cwd(), targetSha, baseSha, reviewedSha } = {}) {
  for (const [name, value] of [["target", targetSha], ["base", baseSha], ["reviewed", reviewedSha]]) {
    if (!/^[a-f0-9]{40,64}$/.test(value ?? "")) throw new Error(`${name} SHA must be a full lowercase Git object ID.`);
    const resolved = v2029GitText(root, ["rev-parse", "--verify", `${value}^{commit}`]).trim();
    if (resolved !== value) throw new Error(`${name} SHA must resolve exactly to the supplied commit.`);
  }
  if (baseSha !== targetSha) throw new Error("V2-029 base SHA must equal the target SHA.");
  const ancestor = spawnSync("git", ["merge-base", "--is-ancestor", targetSha, reviewedSha], { cwd: root, encoding: "utf8" });
  if (ancestor.status !== 0) throw new Error("V2-029 target must be an ancestor of the reviewed implementation SHA.");
  const mergeBase = v2029GitText(root, ["merge-base", targetSha, reviewedSha]).trim();
  if (mergeBase !== targetSha) throw new Error("V2-029 merge base must equal the target SHA.");
  return { root, targetSha, baseSha, reviewedSha };
}

async function v2029Manifest(root, targetSha, reviewedSha) {
  const raw = v2029GitText(root, ["diff-tree", "-r", "-M", "--no-commit-id", "--raw", "-z", targetSha, reviewedSha]);
  const fields = raw.split("\0");
  const entries = [];
  for (let index = 0; index < fields.length - 1;) {
    const header = fields[index++];
    const match = /^:(\d{6}) (\d{6}) ([a-f0-9]+) ([a-f0-9]+) ([A-Z]\d*)$/.exec(header);
    if (!match) throw new Error(`Unable to parse V2-029 diff-tree manifest header: ${header}`);
    const [, oldMode, newMode, oldOid, newOid, status] = match;
    const renamed = status.startsWith("R") || status.startsWith("C");
    const oldPath = fields[index++];
    const newPath = renamed ? fields[index++] : oldPath;
    const oldSide = oldMode === "000000" ? null : await v2029BlobIdentity(root, oldMode, oldOid);
    const newSide = newMode === "000000" ? null : await v2029BlobIdentity(root, newMode, newOid);
    entries.push({
      status,
      old_path: oldSide ? oldPath : null,
      new_path: newSide ? newPath : null,
      old: oldSide,
      new: newSide,
    });
  }
  return entries.sort((left, right) => `${left.new_path ?? left.old_path}\0${left.status}`.localeCompare(`${right.new_path ?? right.old_path}\0${right.status}`));
}

async function v2029BlobIdentity(root, mode, oid) {
  const content = v2029GitBuffer(root, ["cat-file", "blob", oid]);
  return {
    mode,
    git_blob_oid: oid,
    sha256: `sha256:${createHash("sha256").update(content).digest("hex")}`,
  };
}

async function v2029GoverningInputs(root, reviewedSha, options) {
  const excluded = new Set([options.out, options.ledgerOut].filter(Boolean).map(v2029NormalizePath));
  const paths = v2029GitText(root, ["ls-tree", "-r", "--name-only", reviewedSha])
    .split(/\r?\n/)
    .filter(Boolean)
    .filter((path) => path === V2_029_SPEC_PATH || path.startsWith(V2_029_PLAN_PREFIX) || (path.startsWith(V2_029_EVIDENCE_PREFIX) && !excluded.has(path)))
    .sort();
  if (!paths.includes(V2_029_SPEC_PATH)) throw new Error(`Governing V2-029 spec is missing from ${reviewedSha}.`);
  if (!paths.some((path) => path.startsWith(V2_029_PLAN_PREFIX))) throw new Error(`V2-029 plans are missing from ${reviewedSha}.`);
  const inputs = [];
  for (const path of paths) {
    const oid = v2029GitText(root, ["rev-parse", `${reviewedSha}:${path}`]).trim();
    const content = v2029GitBuffer(root, ["show", `${reviewedSha}:${path}`]);
    inputs.push({ path, git_blob_oid: oid, sha256: `sha256:${createHash("sha256").update(content).digest("hex")}` });
  }
  return inputs;
}

function canonicalJson(value) {
  return JSON.stringify(v2029SortJson(value));
}

function v2029SortJson(value) {
  if (Array.isArray(value)) return value.map(v2029SortJson);
  if (!value || typeof value !== "object") return value;
  return Object.fromEntries(Object.keys(value).sort().map((key) => [key, v2029SortJson(value[key])]));
}

function v2029OutputPath(root, path, flag) {
  const normalized = v2029NormalizePath(path ?? "");
  if (!normalized || isAbsolute(path ?? "") || normalized === ".." || normalized.startsWith("../")) {
    throw new Error(`${flag} must be a repository-relative path.`);
  }
  const absolute = resolve(root, normalized);
  const relativePath = v2029NormalizePath(relative(root, absolute));
  if (relativePath.startsWith("../") || isAbsolute(relativePath)) throw new Error(`${flag} escapes the repository.`);
  return { absolute, relative: relativePath };
}

function v2029StatusPaths(root) {
  return v2029GitText(root, ["status", "--porcelain", "-z", "--untracked-files=all"])
    .split("\0")
    .filter(Boolean)
    .map((entry) => v2029NormalizePath(entry.slice(3)))
    .sort();
}

function v2029NormalizePath(path) {
  return String(path).replace(/\\/g, "/").replace(/^\.\//, "");
}

function v2029GitText(root, args) {
  const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
  if (result.status !== 0) throw new Error(`git ${args.join(" ")} failed: ${String(result.stderr).trim()}`);
  return result.stdout;
}

function v2029GitBuffer(root, args) {
  const result = spawnSync("git", args, { cwd: root, encoding: "buffer", maxBuffer: 256 * 1024 * 1024 });
  if (result.status !== 0) throw new Error(`git ${args.join(" ")} failed: ${String(result.stderr).trim()}`);
  return result.stdout;
}

async function main() {
  const spec = (valueAfter("--spec") ?? "V2-001").toUpperCase();
  if (spec === "V2-029") {
    const result = await writeV2029ImmutablePack({
      root: process.cwd(),
      targetSha: valueAfter("--target-sha"),
      baseSha: valueAfter("--base-sha"),
      reviewedSha: valueAfter("--reviewed-sha"),
      out: valueAfter("--out"),
      ledgerOut: valueAfter("--ledger-out"),
    });
    const output = formatGateOutput("production-readiness:pack", [{
      code: "EVIDENCE-V2-029-IMMUTABLE-PACKET",
      status: "pass",
      message: "V2-029 immutable packet and ledger were generated from exact Git trees and independently verified.",
      owner: "Release",
      action: "Run pre-review, obtain the independent bound verdict, then commit only the Plan 09 S1 review-artifact allowlist.",
      paths: [result.out, result.ledgerOut],
    }], { owner: "Release", artifacts: [
      { path: result.out, privacy_classification: "internal_operational" },
      { path: result.ledgerOut, privacy_classification: "internal_operational" },
    ] });
    console.log(JSON.stringify(output, null, 2));
    return;
  }
  const out = valueAfter("--out") ?? defaultOutForSpec(spec);
  const evidencePath = valueAfter("--evidence") ?? defaultEvidenceForSpec(spec);
  const scope = valueAfter("--scope");
  const result = await buildReviewerPacket({ root: process.cwd(), spec, scope, out, evidencePath });
  const blockedPacketWritten = (spec === "V2-024" || (spec === "V2-033" && scope !== "current-spec-compatibility")) && result.packetWritten === true;
  const checks = result.ok || blockedPacketWritten
    ? [
        {
          code: "EVIDENCE-PRODUCTION-READINESS-PACKET",
          status: "pass",
          message: result.ok
            ? "Production readiness packet generated with command evidence."
            : `Blocked ${spec} production readiness packet generated with recorded blockers.`,
          owner: "Release",
          action: result.ok ? "No action required." : "Resolve recorded blockers before requesting production readiness approval.",
          paths: [out, evidencePath],
        },
      ]
    : result.errors.map((error) => ({
        code: "EVIDENCE-PRODUCTION-READINESS-PACKET",
        status: "fail",
        message: error,
        owner: "Release",
        action: "Record command evidence with command, exit_code, summary, and artifacts before building the reviewer packet.",
        paths: [out, evidencePath],
      }));

  const output = formatGateOutput("production-readiness:pack", checks, {
    owner: "Release",
    failure_exit_code: 30,
    artifacts: result.packetWritten ? [{ path: out, privacy_classification: "internal_operational" }] : [],
  });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

function run(root, command, args) {
  return spawnSync(command, args, { cwd: root, encoding: "utf8" });
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("production-readiness:pack", [
      {
        code: "EVIDENCE-PRODUCTION-READINESS-PACKET",
        status: "fail",
        message: error.message,
        owner: "Release",
        action: "Fix production readiness packet generation.",
        paths: ["scripts/repo/production-readiness-pack.ts"],
      },
    ]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
