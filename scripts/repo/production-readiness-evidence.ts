import { validateV2029EvidenceArtifact } from "../../tools/gate-runner/src/security-gate.mjs";

export const REQUIRED_V2_001_VERIFICATION_COMMANDS = [
  "corepack enable",
  "corepack pnpm install --frozen-lockfile",
  "corepack pnpm repo:layout --report json",
  "corepack pnpm repo:toolchain --report json",
  "corepack pnpm repo:lint --report json",
  "corepack pnpm api:lint --report json",
  "corepack pnpm api:generate --report json",
  "corepack pnpm api:check-drift --report json",
  "corepack pnpm api:compat --report json",
  "corepack pnpm repo:security --report json",
  "corepack pnpm repo:expo --report json",
  "corepack pnpm repo:release-dry-run --report json",
  "corepack pnpm repo:production-ready:test",
  "go test ./...",
  "corepack pnpm --filter @zapna/api-client-ts typecheck",
  "corepack pnpm --filter @zapna/api-client-ts build",
];

export const REQUIRED_V2_004_VERIFICATION_COMMANDS = [
  "corepack pnpm install --frozen-lockfile",
  "corepack pnpm db:migration:check --report json",
  "Push-Location services/core; go test ./internal/db -run TestTenantContext -count=1; Pop-Location",
  "$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:55443/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/db -run TestRLS -count=1; Pop-Location",
  "Push-Location services/core; go test ./internal/api ./internal/httpserver ./cmd/core -count=1; Pop-Location",
  "corepack pnpm api:lint --report json",
  "corepack pnpm api:generate --report json",
  "corepack pnpm api:check-drift --report json",
  "corepack pnpm api:compat --report json",
  "corepack pnpm storefront-api:usage --report json",
  "corepack pnpm --filter @zapna/api-client-ts typecheck",
  "corepack pnpm --filter @zapna/api-client-ts build",
  "Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/pagination ./internal/ratelimit -count=1; Pop-Location",
  "Push-Location services/core; go test ./internal/webhooks ./internal/jobs -count=1; Pop-Location",
  "Push-Location services/core; go test ./internal/observability -count=1; Pop-Location",
  "Push-Location services/core; go test ./...; Pop-Location",
  "corepack pnpm repo:typecheck --report json",
  "corepack pnpm repo:test:unit --report json",
  "corepack pnpm repo:observability -- --spec V2-004 --report json --out docs/release/production-readiness/v2-004/evidence/observability-gate.json",
  "corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_004_dashboard_001",
  "corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_004_rollback_001",
  "corepack pnpm repo:release-dry-run -- --spec V2-004 --candidate v2-004-staging-candidate-001 --env staging --report json",
];

export const REQUIRED_V2_024_VERIFICATION_COMMANDS = [
  'node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-024"',
  'node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"',
  'node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-024"',
  "corepack pnpm api:generate --report json --spec V2-024",
  "corepack pnpm api:lint --report json --spec V2-024",
  "corepack pnpm api:check-drift --report json --spec V2-024",
  "corepack pnpm api:compat --report json --spec V2-024",
  "corepack pnpm db:migration:check --report json --spec V2-024",
  "corepack pnpm repo:observability -- --spec V2-024 --report json",
  "corepack pnpm repo:security -- --spec V2-024 --report json",
  "corepack pnpm repo:test:unit --report json",
  "corepack pnpm repo:typecheck --report json",
  "corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md",
];

export const REQUIRED_V2_050_VERIFICATION_COMMANDS = [
  "$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code",
  "corepack pnpm db:migration:check --report json --spec V2-050",
  "corepack pnpm api:lint --report json --spec V2-050",
  "corepack pnpm api:generate --report json",
  "corepack pnpm api:check-drift --report json --spec V2-050",
  "corepack pnpm api:compat --report json --spec V2-050",
  "$env:GITHUB_ACTIONS='true'; $env:API_GATE_BASE_REF=(git rev-parse HEAD~1); $env:API_GATE_HEAD_REF='HEAD'; corepack pnpm api:compat --report json --spec V2-050; $code=$LASTEXITCODE; Remove-Item Env:GITHUB_ACTIONS -ErrorAction SilentlyContinue; Remove-Item Env:API_GATE_BASE_REF -ErrorAction SilentlyContinue; Remove-Item Env:API_GATE_HEAD_REF -ErrorAction SilentlyContinue; exit $code",
  "corepack pnpm storefront-api:usage --report json --spec V2-050",
  "corepack pnpm repo:expo -- --spec V2-050 --report json",
  "corepack pnpm --filter @zapna/api-client-ts typecheck",
  "corepack pnpm --filter @zapna/customer-app typecheck",
  "corepack pnpm --filter @zapna/picker-app typecheck",
  "corepack pnpm --filter @zapna/rider-app typecheck",
  "corepack pnpm --filter @zapna/customer-app eas:validate",
  "corepack pnpm --filter @zapna/picker-app eas:validate",
  "corepack pnpm --filter @zapna/rider-app eas:validate",
  "corepack pnpm repo:observability -- --spec V2-050 --report json",
  "corepack pnpm repo:typecheck --report json",
  "corepack pnpm repo:test:unit --report json",
  "corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_050_dashboard_001",
  "corepack pnpm launch:smoke -- --spec V2-050 --window v2-050-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_050_rollback_001",
  "node --experimental-strip-types --test scripts/repo/production-readiness.test.mjs",
  "corepack pnpm repo:release-dry-run -- --spec V2-050 --candidate v2-050-staging-candidate-001 --env staging --report json",
];

export const REQUIRED_V2_026_VERIFICATION_COMMANDS = [
  "corepack enable",
  "corepack pnpm install --frozen-lockfile",
  "Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }",
  "corepack pnpm db:migration:check --report json --spec V2-026",
  "corepack pnpm api:lint --report json --spec V2-026",
  "corepack pnpm api:generate --report json --spec V2-026",
  "corepack pnpm api:check-drift --report json --spec V2-026",
  "corepack pnpm api:compat --report json --spec V2-026",
  "corepack pnpm storefront-api:usage --report json --spec V2-026",
  "corepack pnpm repo:observability -- --spec V2-026 --report json",
  "corepack pnpm repo:security -- --spec V2-026 --report json",
  "corepack pnpm repo:typecheck --report json",
  "corepack pnpm repo:test:unit --report json",
  "corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-e2e --actor-role role:sre_oncall --request-id req_v2_026_e2e_001",
  "corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rate-limit-capacity --actor-role role:sre_oncall --request-id req_v2_026_rate_limit_capacity_001",
  "corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-provider-outage --actor-role role:sre_oncall --request-id req_v2_026_provider_outage_001",
  "corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rollback --actor-role role:sre_oncall --request-id req_v2_026_rollback_001",
];

export const REQUIRED_V2_032_VERIFICATION_COMMANDS = [
  "Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }",
  "corepack pnpm source-truth:guardrail -- --spec V2-032 --report json",
  "corepack pnpm source-truth:flow -- --spec V2-032 --report json",
  "corepack pnpm source-truth:forbidden-scope -- --spec V2-032 --report json",
  "corepack pnpm db:migration:check --report json --spec V2-032",
  "corepack pnpm repo:spec",
  "corepack pnpm flags:contract",
  "corepack pnpm api:lint --report json --spec V2-032",
  "corepack pnpm api:check-drift --report json --spec V2-032",
  "corepack pnpm api:compat --report json --spec V2-032",
  "corepack pnpm repo:observability -- --spec V2-032 --report json",
  "corepack pnpm repo:security -- --spec V2-032 --report json",
  "corepack pnpm repo:production-ready:test",
  "corepack pnpm production-readiness:pack -- --spec V2-032 --out docs/release/production-readiness/v2-032/reviewer-packet.md",
  "corepack pnpm repo:production-ready -- --spec V2-032 --packet docs/release/production-readiness/v2-032/reviewer-packet.md --report json",
];

export const REQUIRED_V2_033_COMPATIBILITY_COMMANDS = [
  'go test ./internal/importparser ./internal/db ./internal/jobs ./internal/api ./internal/apiversioning ./internal/httpserver ./internal/observability ./cmd/core -run "Test.*V2033|Test.*ImportKind|Test.*ParseRun.*(Start|Worker|Summary|Rows|Sample|Handoff|Runtime|Replay|Retry)" -count=1',
  'go test -tags=integration ./internal/importparser ./internal/db ./cmd/core -run "Test.*V2033.*(ImportKind|RLS|Migration)|Test.*ParseRun.*(Postgres|Atomic|Retry|Tenant|ExactRun|Summary|Sample|Handoff|Runtime)" -count=1',
  "corepack pnpm db:migration:check --report json --spec V2-033",
  "corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json",
  "corepack pnpm api:generate --report json --spec V2-033",
  "corepack pnpm api:lint --report json --spec V2-033",
  "corepack pnpm api:check-drift --report json --spec V2-033",
  "corepack pnpm api:compat --report json --spec V2-033",
  "corepack pnpm repo:observability -- --spec V2-033 --report json",
  "corepack pnpm repo:security -- --spec V2-033 --report json",
  "corepack pnpm repo:spec --report json",
  "corepack pnpm repo:docs --report json",
  "corepack pnpm production-readiness:pack -- --spec V2-033 --scope current-spec-compatibility --out docs/release/production-readiness/v2-033/reviewer-packet.md",
];
export const REQUIRED_V2_033_COMPATIBILITY_PRE_PACKET_COMMANDS =
  REQUIRED_V2_033_COMPATIBILITY_COMMANDS.slice(0, -1);

export const REQUIRED_V2_029_VERIFICATION_COMMANDS = [
  'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/observability-gate.test.mjs',
  'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/launch/smoke.test.mjs',
  'node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/production-readiness.test.mjs',
  'node --test --test-name-pattern "V2-029" tools/gate-runner/src/security-gate.test.mjs',
  'Push-Location services/core; go test ./internal/uploads ./internal/jobs ./internal/observability ./cmd/core ./cmd/upload-access-provision -run "Test.*Upload|Test.*Observability|Test.*Scrub|Test.*Metric|Test.*Trace|Test.*Provision" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
  'Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
  "corepack pnpm repo:observability -- --spec V2-029 --report json",
  "corepack pnpm repo:security -- --spec V2-029 --report json",
  "docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet",
  "docker compose -f infra/v2-029-upload-evidence/compose.yaml build",
  "docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -count=1",
  "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-provider-contract --actor-role role:sre_oncall --request-id req_v2_029_provider_001",
  "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-scanner-outage --actor-role role:sre_oncall --request-id req_v2_029_scanner_outage_001",
  "corepack pnpm launch:smoke -- --spec V2-029 --window v2-029-staging-candidate-001 --env staging --mode upload-rollback --actor-role role:sre_oncall --request-id req_v2_029_rollback_001",
];

const V2_029_COMMAND_EVIDENCE_KEYS = new Set([
  "command", "exit_code", "result", "status", "summary", "started_at", "ended_at",
  "actor", "tool", "artifacts", "artifact_sha256", "reviewed_implementation_sha",
]);

const V2_026_SENSITIVE_KEY_PATTERN = /(?:^|_)(?:raw_)?(?:otp|phone|token|refresh_token|bearer_token|cookie|cookies|kratos_session_id|raw_kratos_session|webauthn_payload|totp_secret|provider_secret|private_key|payment_identifier|payment_id|razorpay_payment_id|upi_id|vpa|full_address|address_line1|address_line2|provider_payload|request_body|response_body)(?:$|_)/i;
const V2_026_SENSITIVE_VALUE_PATTERNS = [
  { label: "raw phone", pattern: /\+91[- ]?[6-9][0-9]{9}\b/i },
  { label: "raw OTP", pattern: /\botp(?:\s*[:=_-]\s*|\s+)[0-9]{4,8}\b/i },
  { label: "JWT token", pattern: /\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\b/ },
  { label: "bearer token", pattern: /\bbearer\s+[A-Za-z0-9._~+/=-]{8,}/i },
  { label: "cookie header", pattern: /\bcookie\s*[:=]\s*[^;\s]+=[^;\s]+/i },
  { label: "private key", pattern: /-----BEGIN [A-Z ]*PRIVATE KEY-----/ },
  { label: "payment identifier", pattern: /\b(?:pay|order|rfnd|card|upi)_(?:test_)?[A-Za-z0-9]{10,}\b/i },
  { label: "address-looking value", pattern: /\b\d{1,5}\s+[A-Za-z0-9 .'-]{2,}\s(?:Road|Rd|Street|St|Nagar|Layout|Bengaluru|Mumbai|Delhi|Chennai|Hyderabad|Pune|Kolkata)\b/i },
];

export function validateVerificationEvidence(entries, requiredCommands = REQUIRED_V2_001_VERIFICATION_COMMANDS) {
  const validateSensitiveEvidence = requiredCommands === REQUIRED_V2_024_VERIFICATION_COMMANDS
    || requiredCommands === REQUIRED_V2_026_VERIFICATION_COMMANDS
    || requiredCommands === REQUIRED_V2_032_VERIFICATION_COMMANDS
    || requiredCommands === REQUIRED_V2_029_VERIFICATION_COMMANDS;
  const validateV2029Evidence = requiredCommands === REQUIRED_V2_029_VERIFICATION_COMMANDS;
  const evidenceByCommand = new Map(entries.map((entry) => [entry.command, entry]));
  const missing_commands = requiredCommands.filter((command) => !evidenceByCommand.has(command));
  const invalid_entries = entries
    .map((entry, index) => ({ entry, index, problems: invalidEvidenceProblems(entry, { validateSensitiveEvidence, validateV2029Evidence }) }))
    .filter((item) => item.problems.length > 0)
    .map((item) => ({
      index: item.index,
      command: item.entry?.command ?? "<missing command>",
      problems: item.problems,
    }));

  return {
    ok: missing_commands.length === 0 && invalid_entries.length === 0,
    missing_commands,
    invalid_entries,
  };
}

export function entriesForRequiredCommands(entries, requiredCommands) {
  const required = new Set(requiredCommands);
  return entries.filter((entry) => required.has(entry?.command));
}

export function formatEvidenceMarkdown(entries) {
  const lines = [
    "| Command | Exit | Result | Summary | Artifacts | Artifact SHA-256 |",
    "| --- | ---: | --- | --- | --- | --- |",
  ];
  for (const entry of entries) {
    lines.push(`| \`${escapeTable(entry.command)}\` | ${entry.exit_code} | ${escapeTable(entry.result ?? "")} | ${escapeTable(entry.summary)} | ${escapeTable((entry.artifacts ?? []).join(", ") || "none")} | ${escapeTable(entry.artifact_sha256 ?? "none")} |`);
  }
  return lines.join("\n");
}

export function validateNoV2026SensitiveEvidence(value, path = "evidence", options = {}) {
  const rejectSensitiveKeys = options.rejectSensitiveKeys !== false;
  const allowLoopbackIp = options.allowLoopbackIp === true;
  const problems = [];
  collectV2026SensitiveEvidenceProblems(value, path, problems, { rejectSensitiveKeys, allowLoopbackIp });
  return problems;
}

export function validateV2029VerificationArtifact(value, path = "evidence") {
  return validateV2029EvidenceArtifact(value, path);
}

function invalidEvidenceProblems(entry, { validateSensitiveEvidence = false, validateV2029Evidence = false } = {}) {
  const problems = [];
  if (!entry || typeof entry !== "object") {
    return ["entry must be an object"];
  }
  if (validateV2029Evidence) {
    for (const key of Object.keys(entry)) {
      if (!V2_029_COMMAND_EVIDENCE_KEYS.has(key)) problems.push(`unknown V2-029 command-evidence key: ${key}`);
    }
  }
  if (typeof entry.command !== "string" || entry.command.length === 0) {
    problems.push("command must be a non-empty string");
  }
  if (typeof entry.exit_code !== "number") {
    problems.push("exit_code must be a number");
  } else if (entry.exit_code !== 0) {
    problems.push("exit_code must be 0");
  }
  if (entry.result !== undefined && entry.result !== "passed") {
    problems.push("result must be passed");
  }
  if (entry.status !== undefined && entry.status !== "pass" && entry.status !== "passed") {
    problems.push("status must be pass");
  }
  if (typeof entry.started_at !== "string" || !validISOTimestamp(entry.started_at)) {
    problems.push("started_at must be an ISO timestamp");
  }
  if (typeof entry.ended_at !== "string" || !validISOTimestamp(entry.ended_at)) {
    problems.push("ended_at must be an ISO timestamp");
  }
  if (typeof entry.summary !== "string" || entry.summary.length === 0) {
    problems.push("summary must be a non-empty string");
  } else if (validateSensitiveEvidence) {
    const failedMatch = entry.summary.match(/\bfailed=(\d+)\b/i);
    if (failedMatch && Number(failedMatch[1]) !== 0) {
      problems.push("summary failed count must be 0");
    }
    const summaryProblems = validateNoV2026SensitiveEvidence(entry.summary, "summary", { rejectSensitiveKeys: false });
    if (summaryProblems.length > 0) {
      problems.push(`summary contains sensitive evidence: ${summaryProblems.join("; ")}`);
    }
  }
  if (validateSensitiveEvidence) {
    if (typeof entry.actor !== "string" || entry.actor.trim().length === 0) {
      problems.push("actor must be a non-empty string");
    }
    if (typeof entry.tool !== "string" || entry.tool.trim().length === 0) {
      problems.push("tool must be a non-empty string");
    }
  }
  if (!Array.isArray(entry.artifacts)) {
    problems.push("artifacts must be an array");
  } else if (entry.artifacts.some((artifact) => typeof artifact !== "string" || artifact.trim().length === 0)) {
    problems.push("artifacts must contain only non-empty strings");
  } else if (validateSensitiveEvidence) {
    const artifactProblems = validateNoV2026SensitiveEvidence(entry.artifacts, "artifacts", { rejectSensitiveKeys: false });
    if (artifactProblems.length > 0) {
      problems.push(`artifacts contain sensitive evidence: ${artifactProblems.join("; ")}`);
    }
  }
  return problems;
}

function collectV2026SensitiveEvidenceProblems(value, path, problems, { rejectSensitiveKeys, allowLoopbackIp }) {
  if (value === null || value === undefined) {
    return;
  }
  if (typeof value === "string") {
    for (const { label, pattern } of V2_026_SENSITIVE_VALUE_PATTERNS) {
      if (pattern.test(value)) {
        problems.push(`${path} contains ${label}`);
      }
    }
    const fullIP = firstFullIPv4(value, { allowLoopbackIp });
    if (fullIP) {
      problems.push(`${path} contains full IP ${fullIP}`);
    }
    return;
  }
  if (typeof value !== "object") {
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectV2026SensitiveEvidenceProblems(item, `${path}[${index}]`, problems, { rejectSensitiveKeys, allowLoopbackIp }));
    return;
  }
  for (const [key, child] of Object.entries(value)) {
    const childPath = `${path}.${key}`;
    if (rejectSensitiveKeys && V2_026_SENSITIVE_KEY_PATTERN.test(key)) {
      problems.push(`${childPath} uses forbidden sensitive key`);
    }
    collectV2026SensitiveEvidenceProblems(child, childPath, problems, { rejectSensitiveKeys, allowLoopbackIp });
  }
}

function firstFullIPv4(value, { allowLoopbackIp = false } = {}) {
  for (const match of value.matchAll(/\b(?:\d{1,3}\.){3}\d{1,3}\b/g)) {
    const parts = match[0].split(".").map(Number);
    if (parts.every((part) => Number.isInteger(part) && part >= 0 && part <= 255)) {
      if (allowLoopbackIp && parts[0] === 127) {
        continue;
      }
      return match[0];
    }
  }
  return undefined;
}

function validISOTimestamp(value) {
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) && value.includes("T");
}

function escapeTable(value) {
  return String(value).replaceAll("|", "\\|").replaceAll("\n", " ");
}
