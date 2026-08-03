import { createHash } from "node:crypto";

const JOB_ID_PATTERN = /^job-\d{8}T\d{9}Z-[0-9a-f]{8}$/;
const JOB_ROOT = "/var/tmp/zapna-worker-jobs";

export function createWorkerJob(input) {
  if (typeof input.command !== "string" || input.command.trim() === "") {
    throw new Error("worker command is required");
  }
  for (const [name, value] of [
    ["treeSha", input.treeSha],
    ["workerImage", input.workerImage],
    ["fixtureDigest", input.fixtureDigest],
  ]) {
    if (typeof value !== "string" || /[\r\n]/.test(value)) {
      throw new Error(`${name} must be a single-line string`);
    }
  }
  if (!/^[0-9a-f]{8}$/.test(input.randomSuffix ?? "")) {
    throw new Error("randomSuffix must be eight lowercase hexadecimal characters");
  }

  const timestamp = input.now.toISOString().replace(/[-:.]/g, "");
  const jobID = `job-${timestamp}-${input.randomSuffix}`;
  const commandDigest = createHash("sha256").update(input.command).digest("hex");
  const commandBase64 = Buffer.from(input.command, "utf8").toString("base64");
  const receiptPath = `${JOB_ROOT}/${jobID}/receipt.json`;
  const runner = renderRunner({
    jobID,
    commandDigest,
    treeSha: input.treeSha,
    workerImage: input.workerImage,
    fixtureDigest: input.fixtureDigest,
  });
  const submit = [
    "set -eu",
    "umask 077",
    `job_dir=${shellQuote(`${JOB_ROOT}/${jobID}`)}`,
    'mkdir -p "$job_dir"',
    `printf '%s' ${shellQuote(commandBase64)} | base64 --decode > "$job_dir/command.sh"`,
    `printf '%s' ${shellQuote(Buffer.from(runner, "utf8").toString("base64"))} | base64 --decode > "$job_dir/runner.sh"`,
    'chmod 700 "$job_dir/command.sh" "$job_dir/runner.sh"',
    `printf '%s\\n' ${shellQuote(JSON.stringify({
      schema_version: "worker-job-status.v1",
      job_id: jobID,
      status: "submitted",
    }))} > "$job_dir/status.json"`,
    'nohup setsid bash "$job_dir/runner.sh" >/dev/null 2>&1 &',
    'printf "%s\\n" "$!" > "$job_dir/pid"',
    `printf '%s\\n' ${shellQuote(JSON.stringify({
      schema_version: "worker-job-submission.v1",
      job_id: jobID,
      command_digest: commandDigest,
      receipt_path: receiptPath,
      status: "submitted",
    }))}`,
  ].join("\n");

  return {
    schema_version: "worker-job-submission.v1",
    job_id: jobID,
    command_digest: commandDigest,
    receipt_path: receiptPath,
    remote_command: submit,
  };
}

export function renderStatusCommand(jobID) {
  validateJobID(jobID);
  const dir = `${JOB_ROOT}/${jobID}`;
  return [
    "set -eu",
    `job_dir=${shellQuote(dir)}`,
    'if [ -f "$job_dir/receipt.json" ]; then cat "$job_dir/receipt.json";',
    'elif [ -f "$job_dir/status.json" ]; then cat "$job_dir/status.json";',
    `else printf '%s\\n' ${shellQuote(JSON.stringify({
      schema_version: "worker-job-status.v1",
      job_id: jobID,
      status: "missing",
    }))}; fi`,
  ].join("\n");
}

export function renderLogsCommand(jobID, lines = 200) {
  validateJobID(jobID);
  if (!Number.isInteger(lines) || lines < 1 || lines > 5000) {
    throw new Error("log lines must be an integer between 1 and 5000");
  }
  const dir = `${JOB_ROOT}/${jobID}`;
  return [
    "set -eu",
    `job_dir=${shellQuote(dir)}`,
    `if [ -f "$job_dir/stdout.log" ]; then tail -n ${lines} "$job_dir/stdout.log"; fi`,
    `if [ -f "$job_dir/stderr.log" ]; then tail -n ${lines} "$job_dir/stderr.log" >&2; fi`,
  ].join("\n");
}

export function renderCancelCommand(jobID) {
  validateJobID(jobID);
  const dir = `${JOB_ROOT}/${jobID}`;
  const cancelled = JSON.stringify({
    schema_version: "worker-job-status.v1",
    job_id: jobID,
    status: "cancelled",
  });
  return [
    "set -eu",
    `job_dir=${shellQuote(dir)}`,
    'test -f "$job_dir/pid"',
    'pid="$(cat "$job_dir/pid")"',
    'kill -TERM -- "-$pid" 2>/dev/null || kill -TERM "$pid" 2>/dev/null || true',
    `printf '%s\\n' ${shellQuote(cancelled)} > "$job_dir/status.json"`,
    'cat "$job_dir/status.json"',
  ].join("\n");
}

function renderRunner(input) {
  const running = JSON.stringify({
    schema_version: "worker-job-status.v1",
    job_id: input.jobID,
    status: "running",
  });
  return [
    "set -u",
    "umask 077",
    `job_dir=${shellQuote(`${JOB_ROOT}/${input.jobID}`)}`,
    'started_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"',
    'started_epoch_ms="$(date -u +%s%3N)"',
    `printf '%s\\n' ${shellQuote(running)} > "$job_dir/status.json"`,
    "set +e",
    'bash "$job_dir/command.sh" >"$job_dir/stdout.log" 2>"$job_dir/stderr.log"',
    'exit_code="$?"',
    "set -e",
    'ended_at="$(date -u +%Y-%m-%dT%H:%M:%SZ)"',
    'ended_epoch_ms="$(date -u +%s%3N)"',
    'duration_ms="$((ended_epoch_ms - started_epoch_ms))"',
    'stdout_sha256="$(sha256sum "$job_dir/stdout.log" | cut -d " " -f 1)"',
    'stderr_sha256="$(sha256sum "$job_dir/stderr.log" | cut -d " " -f 1)"',
    `passed="$(awk 'BEGIN { total=0; seen=0 } /^# pass [0-9]+$/ { total += $3; seen=1 } /^--- PASS:/ { total += 1; seen=1 } END { if (seen) print total; else print "null" }' "$job_dir/stdout.log")"`,
    `failed="$(awk 'BEGIN { total=0; seen=0 } /^# fail [0-9]+$/ { total += $3; seen=1 } /^--- FAIL:/ { total += 1; seen=1 } END { if (seen) print total; else print "null" }' "$job_dir/stdout.log")"`,
    `skipped="$(awk 'BEGIN { total=0; seen=0 } /^# skipped [0-9]+$/ { total += $3; seen=1 } /^--- SKIP:/ { total += 1; seen=1 } END { if (seen) print total; else print "null" }' "$job_dir/stdout.log")"`,
    "status=failed",
    'if [ "$exit_code" -eq 0 ]; then status=passed; fi',
    "printf '%s\\n' \\",
    `  '{"schema_version":"worker-command-receipt.v1","job_id":${JSON.stringify(input.jobID)},"tree_sha":${JSON.stringify(input.treeSha)},"command_digest":${JSON.stringify(input.commandDigest)},"worker_image":${JSON.stringify(input.workerImage)},"fixture_digest":${JSON.stringify(input.fixtureDigest)},"started_at":"'"$started_at"'","ended_at":"'"$ended_at"'","duration_ms":'"$duration_ms"',"exit_code":'"$exit_code"',"status":"'"$status"'","passed":'"$passed"',"failed":'"$failed"',"skipped":'"$skipped"',"stdout_sha256":"'"$stdout_sha256"'","stderr_sha256":"'"$stderr_sha256"'"}' \\`,
    '  > "$job_dir/receipt.json.tmp"',
    'mv "$job_dir/receipt.json.tmp" "$job_dir/receipt.json"',
    'cp "$job_dir/receipt.json" "$job_dir/status.json"',
    'exit "$exit_code"',
  ].join("\n");
}

function validateJobID(jobID) {
  if (!JOB_ID_PATTERN.test(jobID ?? "")) throw new Error(`invalid worker job id: ${jobID}`);
}

function shellQuote(value) {
  return `'${String(value).replaceAll("'", `'\"'\"'`)}'`;
}
