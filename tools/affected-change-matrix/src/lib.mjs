const FULL_RUN_GATES = [
  "repo:layout",
  "repo:catalog:validate",
  "repo:toolchain",
  "repo:format",
  "repo:lint",
  "repo:typecheck",
  "repo:test:unit",
  "api:check-drift",
  "db:migration:check",
];

const RULES = [
  { pattern: /(^|\/)module\.manifest\.json$/, gates: ["repo:catalog:validate"] },
  { pattern: /^docs\/generated\/module-catalog\.md$/, gates: ["repo:catalog:validate"] },
  {
    pattern: /^tools\/repo-layout\//,
    gates: ["repo:layout", "repo:catalog:validate", "repo:test:unit"],
  },
  { pattern: /^services\/core\/migrations\//, gates: ["db:migration:check"] },
  { pattern: /^services\/core\//, gates: ["repo:test:unit"] },
  { pattern: /^packages\/api-contracts\//, gates: ["api:check-drift"] },
  { pattern: /^packages\/api-client-ts\//, gates: ["api:check-drift", "repo:typecheck", "repo:test:unit"] },
  { pattern: /^apps\//, gates: ["repo:typecheck"] },
  { pattern: /^packages\/design-tokens\//, gates: ["tokens:check-drift", "repo:typecheck"] },
  { pattern: /^packages\//, gates: ["repo:typecheck", "repo:test:unit"] },
  { pattern: /^\.github\//, gates: ["repo:format"] },
  { pattern: /^(tools|scripts)\//, gates: ["repo:layout", "repo:test:unit"] },
  { pattern: /^infra\//, gates: ["repo:test:unit"] },
  { pattern: /^security\//, gates: ["repo:security"] },
  { pattern: /^\.codex\/skills\//, gates: ["repo:format"] },
  { pattern: /^docs\//, gates: ["repo:format"] },
  { pattern: /^specs\//, gates: ["repo:spec"] },
  { pattern: /^(package\.json|pnpm-lock\.yaml|pnpm-workspace\.yaml|tsconfig\.base\.json|CODEOWNERS|\.node-version|\.go-version)$/, gates: ["repo:layout", "repo:toolchain", "repo:typecheck"] },
];

export function detectAffectedChanges(paths, options = {}) {
  if (options.timeout || options.parseError || options.providerError) {
    return fullRun(options.timeout ? "detector_timeout" : options.parseError ? "parse_error" : "provider_error");
  }

  const gates = new Set();
  for (const rawPath of paths) {
    const path = rawPath.replaceAll("\\", "/");
    const rule = RULES.find((candidate) => candidate.pattern.test(path));
    if (!rule) return fullRun("unknown_file_type");
    for (const gate of rule.gates) gates.add(gate);
  }
  if (gates.size === 0) return fullRun("no_paths");
  return {
    affected_detection_result: "selected",
    reason: "path_rules",
    gates: [...gates],
  };
}

export function detectVerticalChange(paths) {
  const boundaryGroups = new Set();
  const reasons = [];
  for (const rawPath of paths) {
    const path = normalizePath(rawPath);
    if (isJourneyEvidence(path)) continue;
    if (isCompletionClaim(path)) reasons.push(`completion_claim:${path}`);
    if (path.startsWith("docs/specs/")) {
      reasons.push(`current_spec_authority_change:${path}`);
      boundaryGroups.add("authority:current-specs");
    }
    if (isNonProductionPath(path)) continue;
    const group = integrationBoundaryGroup(path);
    if (group) boundaryGroups.add(group);
  }
  if (boundaryGroups.size >= 2) {
    reasons.push(`cross_boundary:${[...boundaryGroups].sort().join(",")}`);
  }
  return {
    required: reasons.length > 0,
    reasons: [...new Set(reasons)],
    boundary_groups: [...boundaryGroups].sort(),
  };
}

function fullRun(reason) {
  return {
    affected_detection_result: "full_run",
    reason,
    gates: FULL_RUN_GATES,
  };
}

function integrationBoundaryGroup(path) {
  if (path.startsWith("services/core/migrations/")) return "core:migrations";
  const coreModule = path.match(/^services\/core\/internal\/([^/]+)\//)?.[1];
  if (coreModule) return `core:${coreModule}`;
  const app = path.match(/^apps\/(customer-app|customer-web|operator-dashboard|picker-app|rider-app)\//)?.[1];
  if (app) return `app:${app}`;
  if (path.startsWith("packages/api-contracts/")) return "api:contracts";
  if (path.startsWith("packages/api-client-ts/")) return "api:generated-client";
  if (path.startsWith("scripts/launch/")) return "runtime:launch";
  if (path.startsWith("infra/")) return "runtime:infra";
  return null;
}

function isNonProductionPath(path) {
  return path.startsWith("docs/")
    || path.startsWith("tools/")
    || path.startsWith(".github/")
    || path.includes("/testdata/")
    || path.includes("/fixtures/")
    || path.includes("/__tests__/")
    || /(?:^|\/)[^/]+_test\.go$/.test(path)
    || /(?:\.test|\.spec)\.[cm]?[jt]sx?$/.test(path)
    || path.endsWith(".md");
}

function isCompletionClaim(path) {
  return path.startsWith("docs/release/")
    || path.startsWith("scripts/repo/production-readiness");
}

function isJourneyEvidence(path) {
  return path.startsWith("docs/agent-evidence/integration-journeys/");
}

function normalizePath(value) {
  return String(value ?? "").replaceAll("\\", "/").replace(/^\.\/+/, "");
}
