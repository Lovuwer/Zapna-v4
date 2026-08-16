import { readFile } from "node:fs/promises";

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
  const status = summary.failed === 0 ? (checks.every((check) => check.status === "not_applicable") ? "not_applicable" : "pass") : reportOnlyFailure ? "report_only_failure" : "fail";
  const generatedAt = new Date().toISOString();
  const mode = reportOnlyFailure ? "report-only" : options.mode ?? "blocking";
  return {
    schema_version: "gate-output.v1",
    gate,
    gate_id: gate.replaceAll(":", "-"),
    status_check_name: gate.replaceAll(":", "-"),
    command: process.argv.join(" "),
    exit_code: status === "fail" && mode !== "warning" ? options.failure_exit_code ?? 10 : 0,
    result: status === "pass" ? "passed" : status === "not_applicable" ? "not_applicable" : status === "report_only_failure" ? "report_only_failed" : "failed",
    mode,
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

export async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

export function requiredKeysPresent(value, keys) {
  return keys.filter((key) => value[key] === undefined);
}
