import { access, readFile } from "node:fs/promises";
import { join } from "node:path";

const EXPECTED = {
  node: "22.16.0",
  go: "1.26.4",
  pnpm: "pnpm@10.12.1",
  typescript: "5.8.3",
  runner: "ubuntu-24.04",
  runnerImageName: "ghcr.io/zapna/ci-go-node",
  runnerImageTag: "2026.06.15",
  dockerEngine: "27.5.1",
  dockerCompose: "2.32.4",
  postgres: "16.8",
  redis: "7.4.2",
};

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
  const reportOnlyFailure = summary.failed > 0 && checks.filter((check) => check.status === "fail").every((check) => check.report_only);
  const status = summary.failed === 0 ? "pass" : reportOnlyFailure ? "report_only_failure" : "fail";
  const generatedAt = new Date().toISOString();
  return {
    schema_version: "gate-output.v1",
    gate,
    gate_id: gate.replaceAll(":", "-"),
    status_check_name: gate.replaceAll(":", "-"),
    command: process.argv.join(" "),
    exit_code: status === "fail" ? 40 : 0,
    result: status === "pass" ? "passed" : status === "report_only_failure" ? "report_only_failed" : "failed",
    mode: reportOnlyFailure ? "report-only" : options.mode ?? "blocking",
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
    owner_resolution_pending: checks.some((check) => check.owner_resolution_pending),
    summary,
    checks: checks.map(({ owner_resolution_pending: _ownerResolutionPending, ...check }) => check),
  };
}

export async function collectToolchainChecks(root) {
  const checks = [];
  checks.push(await checkTextFile(root, ".node-version", EXPECTED.node, "TOOLCHAIN-NODE-VERSION", "Platform/SRE"));
  checks.push(await checkTextFile(root, ".go-version", EXPECTED.go, "TOOLCHAIN-GO-VERSION", "Backend/SRE"));
  checks.push(await checkLockfile(root));
  checks.push(...(await checkPackageJson(root)));
  checks.push(...(await checkRunnerLock(root)));
  checks.push(...(await checkServicesLock(root)));
  return checks;
}

export function getTypeScriptCliInvocation(root) {
  return {
    command: process.execPath,
    args: [`${root.replaceAll("\\", "/")}/node_modules/typescript/bin/tsc`, "-p", "tsconfig.base.json", "--noEmit"],
  };
}

async function checkTextFile(root, relativePath, expected, code, owner) {
  const path = join(root, relativePath);
  if (!(await pathExists(path))) {
    return {
      code,
      status: "fail",
      message: `${relativePath} is missing.`,
      owner,
      action: `Create ${relativePath} with ${expected}.`,
      paths: [relativePath],
    };
  }

  const actual = (await readFile(path, "utf8")).trim();
  return {
    code,
    status: actual === expected ? "pass" : "fail",
    message: actual === expected ? `${relativePath} pins ${expected}.` : `${relativePath} pins ${actual}; expected ${expected}.`,
    owner,
    action: actual === expected ? "No action required." : `Set ${relativePath} to ${expected}.`,
    paths: [relativePath],
  };
}

async function checkLockfile(root) {
  const relativePath = "pnpm-lock.yaml";
  const exists = await pathExists(join(root, relativePath));
  return {
    code: "TOOLCHAIN-PNPM-LOCKFILE",
    status: exists ? "pass" : "fail",
    message: exists ? "pnpm-lock.yaml exists." : "pnpm-lock.yaml is missing.",
    owner: "Platform/SRE",
    action: exists ? "No action required." : "Run corepack pnpm install to produce the lockfile.",
    paths: [relativePath],
  };
}

async function checkPackageJson(root) {
  const relativePath = "package.json";
  const path = join(root, relativePath);
  if (!(await pathExists(path))) {
    return [
      {
        code: "TOOLCHAIN-PACKAGE-JSON",
        status: "fail",
        message: "Root package.json is missing.",
        owner: "Platform/SRE",
        action: "Create the V2-001 root package manifest.",
        paths: [relativePath],
      },
    ];
  }

  const manifest = await readJson(path);
  return [
    exactCheck("TOOLCHAIN-PNPM-VERSION", manifest.packageManager, EXPECTED.pnpm, "Root packageManager pins pnpm 10.12.1.", "Set packageManager to pnpm@10.12.1.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-NODE-ENGINE", manifest.engines?.node, EXPECTED.node, "Root engines.node pins Node 22.16.0.", "Set engines.node to 22.16.0.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-TYPESCRIPT-VERSION", manifest.devDependencies?.typescript, EXPECTED.typescript, "Root devDependencies pins TypeScript 5.8.3.", "Set devDependencies.typescript to 5.8.3.", relativePath, "Platform/SRE"),
  ];
}

async function checkRunnerLock(root) {
  const relativePath = ".github/ci/runner-images.lock.json";
  const path = join(root, relativePath);
  if (!(await pathExists(path))) {
    return [
      {
        code: "TOOLCHAIN-RUNNER-LOCK",
        status: "fail",
        message: "Runner image lock file is missing.",
        owner: "Platform/SRE",
        action: "Create .github/ci/runner-images.lock.json.",
        paths: [relativePath],
      },
    ];
  }

  const lock = await readJson(path);
  const digest = lock.image?.digest;
  return [
    exactCheck("TOOLCHAIN-RUNNER-IMAGE", lock.runner, EXPECTED.runner, "Runner pins ubuntu-24.04.", "Set runner to ubuntu-24.04.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-RUNNER-IMAGE", lock.image?.name, EXPECTED.runnerImageName, "Runner image name is pinned.", "Set runner image name to ghcr.io/zapna/ci-go-node.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-RUNNER-IMAGE", lock.image?.tag, EXPECTED.runnerImageTag, "Runner image tag is pinned.", "Set runner image tag to 2026.06.15.", relativePath, "Platform/SRE"),
    {
      code: "TOOLCHAIN-RUNNER-DIGEST",
      status: /^sha256:[a-f0-9]{64}$/i.test(digest ?? "") ? "pass" : "fail",
      message: /^sha256:[a-f0-9]{64}$/i.test(digest ?? "") ? "Runner image digest is immutable." : "Runner image digest is not approved yet.",
      owner: "Platform/SRE",
      action: /^sha256:[a-f0-9]{64}$/i.test(digest ?? "") ? "No action required." : "Approve and record the immutable image digest before making repo:toolchain blocking.",
      paths: [relativePath],
      report_only: true,
      owner_resolution_pending: !/^sha256:[a-f0-9]{64}$/i.test(digest ?? ""),
    },
  ];
}

async function checkServicesLock(root) {
  const relativePath = ".github/ci/services.lock.json";
  const path = join(root, relativePath);
  if (!(await pathExists(path))) {
    return [
      {
        code: "TOOLCHAIN-SERVICES-LOCK",
        status: "fail",
        message: "CI services lock file is missing.",
        owner: "Platform/SRE",
        action: "Create .github/ci/services.lock.json.",
        paths: [relativePath],
      },
    ];
  }

  const lock = await readJson(path);
  return [
    exactCheck("TOOLCHAIN-DOCKER-ENGINE", lock.docker?.engine, EXPECTED.dockerEngine, "Docker Engine pin is present.", "Set Docker Engine to 27.5.1.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-DOCKER-COMPOSE", lock.docker?.compose, EXPECTED.dockerCompose, "Docker Compose pin is present.", "Set Docker Compose to 2.32.4.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-POSTGRES", lock.services?.postgres, EXPECTED.postgres, "Postgres fixture pin is present.", "Set Postgres to 16.8.", relativePath, "Platform/SRE"),
    exactCheck("TOOLCHAIN-REDIS", lock.services?.redis, EXPECTED.redis, "Redis fixture pin is present.", "Set Redis to 7.4.2.", relativePath, "Platform/SRE"),
  ];
}

function exactCheck(code, actual, expected, passMessage, failAction, path, owner) {
  return {
    code,
    status: actual === expected ? "pass" : "fail",
    message: actual === expected ? passMessage : `${path} has ${actual ?? "missing"}; expected ${expected}.`,
    owner,
    action: actual === expected ? "No action required." : failAction,
    paths: [path],
  };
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
