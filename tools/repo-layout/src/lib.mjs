import { access, readFile, readdir, stat } from "node:fs/promises";
import { join } from "node:path";

export const REQUIRED_PATHS = [
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app",
  "apps/operator-dashboard",
  "apps/admin-dashboard",
  "apps/onboarding-wizard",
  "apps/owner-portal",
  "apps/customer-web",
  "packages/design-tokens",
  "packages/ui-rn",
  "packages/ui-web",
  "packages/feature-flags-ts",
  "packages/eslint-config-zapna",
  "packages/tsconfig",
  "packages/test-utils",
  "packages/release-manifest-schema",
  "packages/api-contracts",
  "packages/api-client-ts",
  "infra",
  "scripts",
  "tools",
  "security",
  "services/core",
];

export const WORKSPACE_PACKAGE_PATHS = [
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app",
  "apps/operator-dashboard",
  "apps/admin-dashboard",
  "apps/onboarding-wizard",
  "apps/owner-portal",
  "apps/customer-web",
  "packages/design-tokens",
  "packages/ui-rn",
  "packages/ui-web",
  "packages/feature-flags-ts",
  "packages/eslint-config-zapna",
  "packages/tsconfig",
  "packages/test-utils",
  "packages/release-manifest-schema",
  "packages/api-contracts",
  "packages/api-client-ts",
  "tools/repo-layout",
  "tools/repo-toolchain",
];

const REQUIRED_PACKAGE_FIELDS = [
  "name",
  "version",
  "private",
  "type",
  "owner",
];

const REQUIRED_PACKAGE_SCRIPTS = [
  "lint",
  "typecheck",
  "test",
  "build",
];

const REQUIRED_CODEOWNERS_PATTERNS = [
  ".github/",
  "infra/",
  "scripts/",
  "tools/",
  "services/core/",
  "packages/api-contracts/",
  "packages/api-client-ts/",
  "packages/release-manifest-schema/",
  "apps/customer-app/app.config.ts",
  "apps/picker-app/app.config.ts",
  "apps/rider-app/app.config.ts",
  "infra/deploy/",
];

const WEB_APPS = [
  "apps/operator-dashboard",
  "apps/admin-dashboard",
  "apps/onboarding-wizard",
  "apps/owner-portal",
  "apps/customer-web",
];

const MOBILE_APPS = [
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app",
];

const DIRECT_TRANSPORT_ALLOWED_PREFIXES = [
  "packages/api-client-ts/",
  "packages/api-contracts/",
];

const DIRECT_TRANSPORT_PATTERNS = [
  { name: "fetch", pattern: /\bfetch\s*\(/ },
  { name: "XMLHttpRequest", pattern: /\bXMLHttpRequest\b/ },
  { name: "axios", pattern: /\b(?:from\s+["']axios["']|require\(["']axios["']\))/ },
  { name: "openapi-fetch", pattern: /\b(?:from\s+["']openapi-fetch["']|require\(["']openapi-fetch["']\))/ },
];

export function summarizeChecks(checks) {
  return checks.reduce(
    (summary, check) => {
      if (check.status === "pass") summary.passed += 1;
      if (check.status === "fail") summary.failed += 1;
      if (check.status === "warn") summary.warnings += 1;
      return summary;
    },
    { passed: 0, failed: 0, warnings: 0 },
  );
}

export function formatGateOutput(gate, checks, options = {}) {
  const summary = summarizeChecks(checks);
  const mode = options.mode ?? "blocking";
  const status = summary.failed === 0 ? (checks.every((check) => check.status === "not_applicable") ? "not_applicable" : "pass") : checks.filter((check) => check.status === "fail").every((check) => check.report_only) ? "report_only_failure" : "fail";
  const generatedAt = new Date().toISOString();
  const ownerResolutionPending = checks.some(
    (check) => check.code.includes("OWNER-RESOLUTION") || check.owner_resolution_pending,
  );
  const reportOnlyFailure = summary.failed > 0 && checks.filter((check) => check.status === "fail").every((check) => check.report_only);

  return {
    schema_version: "gate-output.v1",
    gate,
    gate_id: gate.replaceAll(":", "-"),
    status_check_name: gate.replaceAll(":", "-"),
    command: process.argv.join(" "),
    exit_code: status === "fail" ? 10 : 0,
    result: status === "pass" ? "passed" : status === "not_applicable" ? "not_applicable" : status === "report_only_failure" ? "report_only_failed" : "failed",
    mode: reportOnlyFailure ? "report-only" : mode,
    status,
    generated_at: generatedAt,
    started_at: generatedAt,
    ended_at: generatedAt,
    duration_ms: 0,
    commit_sha: process.env.GITHUB_SHA ?? "local-uncommitted",
    branch: process.env.GITHUB_REF_NAME ?? "local",
    ci_run_id: process.env.GITHUB_RUN_ID ?? "local",
    correlation_id: process.env.GITHUB_RUN_ID ? `github-${process.env.GITHUB_RUN_ID}-${gate}` : `local-${gate}`,
    owner: options.owner ?? checks.find((check) => check.owner)?.owner ?? "Platform/SRE",
    artifacts: options.artifacts ?? [],
    errors: checks.filter((check) => check.status === "fail").map((check) => ({ code: check.code, message: check.message, paths: check.paths ?? [] })),
    privacy_classification: options.privacy_classification ?? "internal_operational",
    owner_resolution_pending: ownerResolutionPending,
    summary,
    checks: checks.map(({ owner_resolution_pending: _ownerResolutionPending, ...check }) => check),
  };
}

export async function collectLayoutChecks(root) {
  const checks = [];
  checks.push(...(await checkRequiredPaths(root)));
  checks.push(...(await checkWorkspaceDiscovery(root)));
  checks.push(...(await checkPackageManifests(root)));
  checks.push(...(await checkServiceManifest(root)));
  checks.push(...(await checkCodeowners(root)));
  return checks;
}

export async function collectDirectTransportChecks(root) {
  const violations = [];
  for (const scanRoot of ["apps", "packages"]) {
    const absolute = join(root, scanRoot);
    if (!(await pathExists(absolute))) continue;
    for (const file of await listSourceFiles(root, scanRoot)) {
      if (DIRECT_TRANSPORT_ALLOWED_PREFIXES.some((prefix) => file.startsWith(prefix))) continue;
      const content = await readFile(join(root, file), "utf8");
      const matched = DIRECT_TRANSPORT_PATTERNS.filter((item) => item.pattern.test(content)).map((item) => item.name);
      if (matched.length > 0) {
        violations.push({ file, matched });
      }
    }
  }

  if (violations.length === 0) {
    return [
      {
        code: "V2-001-POLICY-DIRECT-TRANSPORT",
        status: "pass",
        message: "No direct network transport usage found outside @zapna/api-client-ts.",
        owner: "Backend/Web/Mobile",
        action: "No action required.",
        paths: ["apps", "packages/api-client-ts"],
      },
    ];
  }

  return violations.map((violation) => ({
    code: "V2-001-POLICY-DIRECT-TRANSPORT",
    status: "fail",
    message: `${violation.file} uses direct transport (${violation.matched.join(", ")}).`,
    owner: "Backend/Web/Mobile",
    action: "Route API calls through packages/api-client-ts generated-client adapters.",
    paths: [violation.file],
  }));
}

export async function collectWorkspaceProjects(root) {
  const projects = [];
  for (const relativePath of await findWorkspacePackages(root)) {
    const manifest = await readJson(join(root, relativePath, "package.json"));
    projects.push({
      name: manifest.name,
      version: manifest.version,
      private: manifest.private,
      relativePath,
      path: join(root, relativePath),
    });
  }
  return projects.sort((left, right) => left.relativePath.localeCompare(right.relativePath));
}

async function checkRequiredPaths(root) {
  const checks = [];
  for (const path of REQUIRED_PATHS) {
    const exists = await pathExists(join(root, path));
    checks.push({
      code: "V2-001-POLICY-MISSING-PATH",
      status: exists ? "pass" : "fail",
      message: exists ? `${path} exists.` : `${path} is missing.`,
      owner: "Platform/SRE",
      action: exists ? "No action required." : "Create the required V2-001 ownership path.",
      paths: [path],
    });
  }
  return checks;
}

async function checkWorkspaceDiscovery(root) {
  const workspacePath = join(root, "pnpm-workspace.yaml");
  if (!(await pathExists(workspacePath))) {
    return [
      {
        code: "V2-001-POLICY-WORKSPACE-DISCOVERY",
        status: "fail",
        message: "pnpm-workspace.yaml is missing.",
        owner: "Platform/SRE",
        action: "Create pnpm workspace discovery for apps/*, packages/*, and tools/*.",
        paths: ["pnpm-workspace.yaml"],
      },
    ];
  }

  const content = await readFile(workspacePath, "utf8");
  const normalized = content.replaceAll("\\", "/");
  const requiredGlobs = ["apps/*", "packages/*", "tools/*"];
  const checks = requiredGlobs.map((glob) => ({
    code: "V2-001-POLICY-WORKSPACE-DISCOVERY",
    status: normalized.includes(glob) ? "pass" : "fail",
    message: normalized.includes(glob) ? `${glob} is included in pnpm workspace discovery.` : `${glob} is missing from pnpm workspace discovery.`,
    owner: "Platform/SRE",
    action: normalized.includes(glob) ? "No action required." : "Add the missing workspace glob.",
    paths: ["pnpm-workspace.yaml"],
  }));

  const serviceIncluded = /services\/core|services\/\*/.test(normalized);
  checks.push({
    code: "V2-001-POLICY-SERVICES-CORE-PNPM",
    status: serviceIncluded ? "fail" : "pass",
    message: serviceIncluded ? "services/core is included in pnpm workspace discovery." : "services/core is excluded from pnpm workspace discovery.",
    owner: "Platform/SRE",
    action: serviceIncluded ? "Remove services/core from pnpm-workspace.yaml; it is Go-owned." : "No action required.",
    paths: ["pnpm-workspace.yaml", "services/core"],
  });

  return checks;
}

async function checkPackageManifests(root) {
  const checks = [];
  const workspacePackages = await findWorkspacePackages(root);
  const expectedPackages = new Set([...WORKSPACE_PACKAGE_PATHS, ...workspacePackages]);

  for (const path of expectedPackages) {
    const manifestPath = join(root, path, "package.json");
    if (!(await pathExists(manifestPath))) {
      checks.push({
        code: "V2-001-POLICY-PACKAGE-MANIFEST",
        status: "fail",
        message: `${path}/package.json is missing.`,
        owner: "Platform/SRE",
        action: "Add a package manifest with required V2-001 baseline fields.",
        paths: [path],
      });
      continue;
    }

    const manifest = await readJson(manifestPath);
    const missingFields = REQUIRED_PACKAGE_FIELDS.filter((field) => manifest[field] === undefined || manifest[field] === "");
    const missingScripts = REQUIRED_PACKAGE_SCRIPTS.filter((script) => manifest.scripts?.[script] === undefined);
    const expectedName = `@zapna/${path.split("/").at(-1)}`;
    const nameMatches = manifest.name === expectedName;
    const typeMatches = manifest.type === "module";
    const privateMatches = manifest.private === true;

    const failures = [
      ...missingFields.map((field) => `field:${field}`),
      ...missingScripts.map((script) => `script:${script}`),
      ...(nameMatches ? [] : [`name:${expectedName}`]),
      ...(typeMatches ? [] : ["type:module"]),
      ...(privateMatches ? [] : ["private:true"]),
    ];

    checks.push({
      code: "V2-001-POLICY-PACKAGE-MANIFEST",
      status: failures.length === 0 ? "pass" : "fail",
      message: failures.length === 0 ? `${path}/package.json has required baseline fields.` : `${path}/package.json is missing or mismatching: ${failures.join(", ")}.`,
      owner: manifest.owner ?? "Platform/SRE",
      action: failures.length === 0 ? "No action required." : "Update the package manifest to match the V2-001 Package and App Baseline.",
      paths: [path, `${path}/package.json`],
    });

    if (WEB_APPS.includes(path)) {
      checks.push(checkWebBaseline(path, manifest));
    }
    if (MOBILE_APPS.includes(path)) {
      checks.push(checkMobileBaseline(path, manifest));
    }
  }

  return checks;
}

function checkWebBaseline(path, manifest) {
  const baseline = manifest.zapna?.baseline ?? {};
  const failures = [];
  if (baseline.next !== "15.3.3") failures.push("next:15.3.3");
  if (baseline.react !== "19.1.0") failures.push("react:19.1.0");
  if (baseline.reactDom !== "19.1.0") failures.push("reactDom:19.1.0");

  return {
    code: "V2-001-POLICY-WEB-BASELINE",
    status: failures.length === 0 ? "pass" : "fail",
    message: failures.length === 0 ? `${path} records the V2-001 web baseline.` : `${path} is missing web baseline metadata: ${failures.join(", ")}.`,
    owner: manifest.owner ?? "Web",
    action: failures.length === 0 ? "No action required." : "Record the Next.js, React, and React DOM baseline pins in package metadata.",
    paths: [path, `${path}/package.json`],
  };
}

function checkMobileBaseline(path, manifest) {
  const baseline = manifest.zapna?.baseline ?? {};
  const failures = [];
  if (baseline.expoSdk !== "56") failures.push("expoSdk:56");
  if (baseline.react !== "19.2.0") failures.push("react:19.2.0");
  if (baseline.reactNative !== "0.85") failures.push("reactNative:0.85");
  if (baseline.newArchitecture !== true) failures.push("newArchitecture:true");

  return {
    code: "V2-001-POLICY-EXPO-BASELINE",
    status: failures.length === 0 ? "pass" : "fail",
    message: failures.length === 0 ? `${path} records the V2-001 Expo baseline.` : `${path} is missing Expo baseline metadata: ${failures.join(", ")}.`,
    owner: manifest.owner ?? "Mobile",
    action: failures.length === 0 ? "No action required." : "Record the Expo SDK, React Native, React, and New Architecture baseline pins in package metadata.",
    paths: [path, `${path}/package.json`],
  };
}

async function checkServiceManifest(root) {
  const manifestPath = join(root, "services/core/service.manifest.json");
  if (!(await pathExists(manifestPath))) {
    return [
      {
        code: "V2-001-POLICY-SERVICE-MANIFEST",
        status: "fail",
        message: "services/core/service.manifest.json is missing.",
        owner: "Backend/SRE",
        action: "Add a Go-owned service manifest for services/core.",
        paths: ["services/core/service.manifest.json"],
      },
    ];
  }

  const manifest = await readJson(manifestPath);
  const failures = [];
  if (manifest.runtime !== "go") failures.push("runtime:go");
  if (manifest.pnpm_workspace !== false) failures.push("pnpm_workspace:false");
  if (!manifest.owner) failures.push("owner");

  return [
    {
      code: "V2-001-POLICY-SERVICE-MANIFEST",
      status: failures.length === 0 ? "pass" : "fail",
      message: failures.length === 0 ? "services/core service manifest marks the path as Go-owned." : `services/core service manifest is missing: ${failures.join(", ")}.`,
      owner: manifest.owner ?? "Backend/SRE",
      action: failures.length === 0 ? "No action required." : "Update service.manifest.json with the required Go ownership metadata.",
      paths: ["services/core/service.manifest.json"],
    },
  ];
}

async function checkCodeowners(root) {
  const codeownersPath = join(root, "CODEOWNERS");
  if (!(await pathExists(codeownersPath))) {
    return [
      {
        code: "V2-001-POLICY-CODEOWNERS-COVERAGE",
        status: "fail",
        message: "CODEOWNERS is missing.",
        owner: "Security/Platform",
        action: "Add CODEOWNERS coverage for V2-001 required paths.",
        paths: ["CODEOWNERS"],
      },
    ];
  }

  const entries = parseCodeowners(await readFile(codeownersPath, "utf8"));
  const checks = REQUIRED_CODEOWNERS_PATTERNS.map((pattern) => {
    const covered = entries.some((entry) => coversPattern(entry.pattern, pattern));
    return {
      code: "V2-001-POLICY-CODEOWNERS-COVERAGE",
      status: covered ? "pass" : "fail",
      message: covered ? `${pattern} has CODEOWNERS coverage.` : `${pattern} lacks CODEOWNERS coverage.`,
      owner: "Security/Platform",
      action: covered ? "No action required." : "Add CODEOWNERS coverage for the required path.",
      paths: ["CODEOWNERS", pattern],
    };
  });

  if (entries.some((entry) => entry.owners.some((owner) => owner.startsWith("@zapna/")))) {
    checks.push({
      code: "V2-001-POLICY-OWNER-RESOLUTION",
      status: "warn",
      message: "CODEOWNERS uses @zapna/* team placeholders until real GitHub teams are confirmed.",
      owner: "Security/Platform",
      action: "Resolve placeholder teams before promoting CODEOWNERS gates from report-only to blocking.",
      paths: ["CODEOWNERS"],
      owner_resolution_pending: true,
    });
  }

  return checks;
}

function parseCodeowners(content) {
  return content
    .split(/\r?\n/)
    .map((line) => line.trim())
    .filter((line) => line && !line.startsWith("#"))
    .map((line) => {
      const [pattern, ...owners] = line.split(/\s+/);
      return {
        pattern: normalizePattern(pattern),
        owners,
      };
    });
}

function coversPattern(ownerPattern, requiredPattern) {
  const owner = normalizePattern(ownerPattern);
  const required = normalizePattern(requiredPattern);
  return owner === required || required.startsWith(owner) || owner.startsWith(required);
}

function normalizePattern(pattern) {
  return pattern.replaceAll("\\", "/").replace(/^\/+/, "");
}

async function findWorkspacePackages(root) {
  const packagePaths = [];
  for (const base of ["apps", "packages", "tools"]) {
    const basePath = join(root, base);
    if (!(await pathExists(basePath))) continue;
    const entries = await readdir(basePath, { withFileTypes: true });
    for (const entry of entries) {
      if (!entry.isDirectory()) continue;
      const candidate = `${base}/${entry.name}`;
      if (await pathExists(join(root, candidate, "package.json"))) {
        packagePaths.push(candidate);
      }
    }
  }
  return packagePaths;
}

async function listSourceFiles(root, relativeDir) {
  const files = [];
  const absoluteDir = join(root, relativeDir);
  const entries = await readdir(absoluteDir, { withFileTypes: true });
  for (const entry of entries) {
    const relativePath = `${relativeDir}/${entry.name}`;
    if (entry.isDirectory()) {
      if (["node_modules", ".expo", "dist", "build", ".next"].includes(entry.name)) continue;
      files.push(...(await listSourceFiles(root, relativePath)));
      continue;
    }
    if (!/\.(?:cjs|js|jsx|mjs|ts|tsx)$/.test(entry.name)) continue;
    if (relativePath.includes("/src/generated/")) continue;
    files.push(relativePath);
  }
  return files;
}

async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

export async function isDirectory(path) {
  try {
    return (await stat(path)).isDirectory();
  } catch {
    return false;
  }
}
