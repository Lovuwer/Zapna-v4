import { access, readdir } from "node:fs/promises";
import { basename, dirname, join, normalize, relative, sep } from "node:path";
import { loadCapabilityCatalog } from "../../repo-layout/src/capability-catalog.mjs";

const SHA_PATTERN = /^[0-9a-f]{40}$/;
const DIGEST_PATTERN = /^[0-9a-f]{64}$/;
const MIGRATION_ID_PATTERN = /^\d{12}$/;
const CAPSULE_SCHEMAS = new Set(["execution-capsule.v1", "execution-capsule.v2"]);
const MODULE_ACTIONS = new Set(["use", "extend", "introduce"]);
const FOCUSED_COMMAND_PATTERNS = [
  /\s-run(?:=|\s+)/,
  /--test-name-pattern(?:=|\s+)/,
  /(?:^|\s)[^\s]+(?:\.test|_test)\.[a-z0-9]+(?:\s|$)/i,
  /(?:^|\s)-k(?:=|\s+)/,
];

export async function compileCapsuleReadiness(capsule, options) {
  const root = options.root;
  const git = options.git;
  const headSha = options.headSha;
  const missing = [];

  checkIdentity(capsule, missing);
  await checkSpecAndPlan(capsule, root, missing);
  await checkGitInputs(capsule, git, headSha, missing);
  await checkOwnedFiles(capsule, root, missing);
  await checkMigrations(capsule, root, missing);
  checkSharedContracts(capsule, missing);
  checkExternalEvidence(capsule, missing);
  await checkFixtures(capsule, root, missing);
  checkGates(capsule, missing);
  if (capsule?.schema_version === "execution-capsule.v2") {
    await checkModuleContext(capsule, root, headSha, missing);
  }

  return {
    schema_version: "spec-readiness.v1",
    spec_id: capsule?.spec_id ?? null,
    capsule_id: capsule?.capsule_id ?? null,
    head_sha: headSha ?? null,
    status: missing.length === 0 ? "READY" : "NOT_READY",
    missing,
    summary: {
      authority: capsule?.authority ?? null,
      production_files: array(capsule?.production_files).length,
      migrations: array(capsule?.migrations).length,
      shared_contracts: array(capsule?.shared_contracts).length,
      dependencies: array(capsule?.dependencies).length,
      edit_gates: array(capsule?.gates?.edit).length,
      capsule_gates: array(capsule?.gates?.capsule).length,
      batch_gates: array(capsule?.gates?.batch).length,
      milestone_gates: array(capsule?.gates?.milestone).length,
      selected_modules: array(capsule?.context?.selected_modules).length,
      module_decisions: array(capsule?.module_decisions).length,
    },
  };
}

function checkIdentity(capsule, missing) {
  if (!CAPSULE_SCHEMAS.has(capsule?.schema_version)) {
    add(
      missing,
      "CAPSULE_SCHEMA_UNSUPPORTED",
      "schema_version must be execution-capsule.v1 or execution-capsule.v2",
    );
  }
  if (!/^V2-\d{3}$/.test(capsule?.spec_id ?? "")) {
    add(missing, "CAPSULE_SPEC_ID_INVALID", "spec_id must use canonical V2-NNN form");
  }
  if (!/^[A-Za-z0-9][A-Za-z0-9._-]*$/.test(capsule?.capsule_id ?? "")) {
    add(missing, "CAPSULE_ID_INVALID", "capsule_id must be a stable opaque identifier");
  }
  if (typeof capsule?.authority !== "string" || capsule.authority.trim() === "") {
    add(missing, "CAPSULE_AUTHORITY_MISSING", "exactly one owning authority is required");
  }
}

async function checkSpecAndPlan(capsule, root, missing) {
  if (/^V2-\d{3}$/.test(capsule?.spec_id ?? "")) {
    const specsDir = join(root, "docs", "specs");
    const specs = await listNames(specsDir);
    if (!specs.some((name) => name.startsWith(`${capsule.spec_id}-`) && name.endsWith(".md"))) {
      add(missing, "CAPSULE_SPEC_NOT_FOUND", `no specification under docs/specs matches ${capsule.spec_id}`);
    }
  }

  if (!isSafeRelativePath(capsule?.plan_path)) {
    add(missing, "CAPSULE_PLAN_PATH_INVALID", "plan_path must be a safe repository-relative path");
  } else if (!(await exists(join(root, capsule.plan_path)))) {
    add(missing, "CAPSULE_PLAN_NOT_FOUND", `plan does not exist: ${capsule.plan_path}`);
  }
}

async function checkGitInputs(capsule, git, headSha, missing) {
  if (!SHA_PATTERN.test(capsule?.base_sha ?? "")) {
    add(missing, "CAPSULE_BASE_SHA_INVALID", "base_sha must be a full 40-character SHA");
  } else if (!(await git.hasObject(capsule.base_sha))) {
    add(missing, "CAPSULE_BASE_SHA_MISSING", `base SHA is unavailable: ${capsule.base_sha}`);
  } else if (headSha && !(await git.isAncestor(capsule.base_sha, headSha))) {
    add(missing, "CAPSULE_BASE_NOT_ANCESTOR", `base SHA is not an ancestor of ${headSha}`);
  }

  for (const dependency of array(capsule?.dependencies)) {
    if (!SHA_PATTERN.test(dependency?.sha ?? "")) {
      add(missing, "CAPSULE_DEPENDENCY_SHA_INVALID", `dependency ${dependency?.spec_id ?? "unknown"} lacks a full SHA`);
      continue;
    }
    if (!(await git.hasObject(dependency.sha))) {
      add(missing, "CAPSULE_DEPENDENCY_MISSING", `dependency object is unavailable: ${dependency.sha}`);
      continue;
    }
    if (headSha && !(await git.isAncestor(dependency.sha, headSha))) {
      add(
        missing,
        "CAPSULE_DEPENDENCY_NOT_ANCESTOR",
        `dependency ${dependency.spec_id ?? dependency.sha} is not an ancestor of ${headSha}`,
      );
    }
  }
}

async function checkOwnedFiles(capsule, root, missing) {
  const files = array(capsule?.production_files);
  if (files.length === 0) {
    add(missing, "CAPSULE_PRODUCTION_FILES_MISSING", "production_files must list every owned source or test file");
  }
  if (files.length > 12) {
    add(missing, "CAPSULE_TOO_MANY_PRODUCTION_FILES", `capsule owns ${files.length} files; maximum is 12`);
  }
  if (new Set(files).size !== files.length) {
    add(missing, "CAPSULE_DUPLICATE_PRODUCTION_FILE", "production_files contains duplicates");
  }
  for (const path of files) {
    if (!isSafeRelativePath(path)) {
      add(missing, "CAPSULE_PRODUCTION_FILE_INVALID", `unsafe production file path: ${path}`);
      continue;
    }
    const absolute = join(root, path);
    if (!(await exists(absolute)) && !(await nearestExistingParentIsInside(root, absolute))) {
      add(missing, "CAPSULE_PRODUCTION_PARENT_MISSING", `no repository parent exists for ${path}`);
    }
  }
}

async function checkMigrations(capsule, root, missing) {
  const migrations = array(capsule?.migrations);
  if (migrations.length > 1) {
    add(missing, "CAPSULE_TOO_MANY_MIGRATIONS", `capsule reserves ${migrations.length} migrations; maximum is one`);
  }
  const migrationDir = join(root, "services", "core", "migrations");
  const existing = await listNames(migrationDir);
  for (const migration of migrations) {
    if (!MIGRATION_ID_PATTERN.test(migration?.id ?? "")) {
      add(missing, "CAPSULE_MIGRATION_ID_INVALID", `invalid migration identifier: ${migration?.id ?? "missing"}`);
      continue;
    }
    if (!isSafeRelativePath(migration?.path)) {
      add(missing, "CAPSULE_MIGRATION_PATH_INVALID", `unsafe migration path: ${migration?.path ?? "missing"}`);
      continue;
    }
    const declaredName = basename(migration.path);
    const collisions = existing.filter(
      (name) => name.startsWith(`${migration.id}_`) && name !== declaredName,
    );
    if (collisions.length > 0) {
      add(
        missing,
        "CAPSULE_MIGRATION_ID_COLLISION",
        `migration ${migration.id} is already used by ${collisions.join(", ")}`,
      );
    }
  }
}

function checkSharedContracts(capsule, missing) {
  const contracts = array(capsule?.shared_contracts);
  if (contracts.length > 1) {
    add(
      missing,
      "CAPSULE_TOO_MANY_SHARED_CONTRACTS",
      `capsule owns ${contracts.length} shared contract surfaces; maximum is one`,
    );
  }
  for (const contract of contracts) {
    if (!contract?.name || !contract?.owner) {
      add(missing, "CAPSULE_SHARED_CONTRACT_OWNER_MISSING", "every shared contract needs a name and owner");
    }
  }
}

function checkExternalEvidence(capsule, missing) {
  for (const evidence of array(capsule?.external_evidence)) {
    if (!["batch", "milestone", "release"].includes(evidence?.tier)) {
      add(
        missing,
        "CAPSULE_EXTERNAL_EVIDENCE_WRONG_TIER",
        `${evidence?.name ?? "external evidence"} must not block edit or capsule completion`,
      );
    }
  }
}

async function checkFixtures(capsule, root, missing) {
  for (const fixture of array(capsule?.fixtures)) {
    if (!isSafeRelativePath(fixture?.path)) {
      add(missing, "CAPSULE_FIXTURE_PATH_INVALID", `unsafe fixture path: ${fixture?.path ?? "missing"}`);
      continue;
    }
    if (["edit", "capsule"].includes(fixture?.tier) && !(await exists(join(root, fixture.path)))) {
      add(missing, "CAPSULE_FIXTURE_MISSING", `required ${fixture.tier} fixture is missing: ${fixture.path}`);
    }
  }
}

function checkGates(capsule, missing) {
  const edit = array(capsule?.gates?.edit);
  const capsuleGates = array(capsule?.gates?.capsule);
  if (edit.length === 0) {
    add(missing, "CAPSULE_EDIT_GATE_MISSING", "at least one edit gate is required");
  }
  if (!capsuleGates.some((gate) => gate.kind === "unit")) {
    add(missing, "CAPSULE_UNIT_GATE_MISSING", "one focused unit gate is required");
  }
  if (!capsuleGates.some((gate) => gate.kind === "integration")) {
    add(missing, "CAPSULE_INTEGRATION_GATE_MISSING", "one focused integration gate is required");
  }

  for (const [tier, gates] of Object.entries(capsule?.gates ?? {})) {
    for (const gate of array(gates)) {
      if (!gate?.id || typeof gate?.command !== "string" || gate.command.trim() === "") {
        add(missing, "CAPSULE_GATE_INVALID", `${tier} gate must include id and exact command`);
        continue;
      }
      if (tier === "capsule" && ["unit", "integration"].includes(gate.kind)) {
        if (gate.allow_zero_tests === true || !FOCUSED_COMMAND_PATTERNS.some((pattern) => pattern.test(gate.command))) {
          add(missing, "CAPSULE_GATE_NOT_FOCUSED", `${gate.id} must select explicit tests and fail on zero selection`);
        }
      }
    }
  }
}

async function checkModuleContext(capsule, root, headSha, missing) {
  const context = capsule?.context;
  if (!context || typeof context !== "object" || Array.isArray(context)) {
    add(missing, "CAPSULE_CONTEXT_MISSING", "execution-capsule.v2 requires context");
    return;
  }

  if (!SHA_PATTERN.test(context.repo_sha ?? "")) {
    add(missing, "CAPSULE_CONTEXT_SHA_INVALID", "context.repo_sha must be a full 40-character SHA");
  } else if (headSha && context.repo_sha !== headSha) {
    add(
      missing,
      "CAPSULE_CONTEXT_SHA_STALE",
      `context repository SHA ${context.repo_sha} does not match ${headSha}`,
    );
  }
  if (!DIGEST_PATTERN.test(context.catalog_digest ?? "")) {
    add(missing, "CAPSULE_CATALOG_DIGEST_INVALID", "context.catalog_digest must be a SHA-256 digest");
  }
  if (typeof context.intent !== "string" || context.intent.trim() === "") {
    add(missing, "CAPSULE_CONTEXT_INTENT_MISSING", "context.intent must record the discovery query");
  }
  if (!Array.isArray(context.selected_modules)) {
    add(missing, "CAPSULE_SELECTED_MODULES_INVALID", "context.selected_modules must be an array");
  }

  const catalog = await loadCapabilityCatalog(root);
  if (catalog.errors.length > 0) {
    add(
      missing,
      "CAPSULE_CATALOG_INVALID",
      `capability catalog has ${catalog.errors.length} validation error(s)`,
    );
    return;
  }
  if (DIGEST_PATTERN.test(context.catalog_digest ?? "") && context.catalog_digest !== catalog.digest) {
    add(
      missing,
      "CAPSULE_CATALOG_DIGEST_STALE",
      `context catalog digest ${context.catalog_digest} does not match ${catalog.digest}`,
    );
  }

  const modules = new Map(catalog.modules.map((module) => [module.id, module]));
  const selectedModules = array(context.selected_modules);
  for (const moduleID of selectedModules) {
    if (typeof moduleID !== "string" || !modules.has(moduleID)) {
      add(missing, "CAPSULE_SELECTED_MODULE_UNKNOWN", `selected catalog module is unknown: ${moduleID}`);
    }
  }
  if (new Set(selectedModules).size !== selectedModules.length) {
    add(missing, "CAPSULE_SELECTED_MODULE_DUPLICATE", "context.selected_modules contains duplicates");
  }

  const decisions = array(capsule?.module_decisions);
  if (decisions.length === 0) {
    add(missing, "CAPSULE_MODULE_DECISION_MISSING", "execution-capsule.v2 requires a module decision");
  }
  for (const decision of decisions) {
    checkModuleDecision(decision, modules, new Set(selectedModules), missing);
  }
  checkDiscoveryEvidence(capsule?.discovery_evidence, missing);
}

function checkModuleDecision(decision, modules, selectedModules, missing) {
  const capability = typeof decision?.capability === "string" ? decision.capability.trim() : "";
  if (!capability) {
    add(missing, "CAPSULE_DECISION_CAPABILITY_MISSING", "each module decision requires a capability");
  }
  if (!MODULE_ACTIONS.has(decision?.action)) {
    add(missing, "CAPSULE_DECISION_ACTION_INVALID", "module decision action must be use, extend, or introduce");
    return;
  }

  if (decision.action === "introduce") {
    if (typeof decision.rationale !== "string" || decision.rationale.trim() === "") {
      add(
        missing,
        "CAPSULE_INTRODUCE_RATIONALE_MISSING",
        `introducing ${capability || "a capability"} requires a rationale`,
      );
    }
    if (
      capability
      && [...modules.values()].some((module) =>
        array(module.capabilities).some((claim) => claim.id === capability))
    ) {
      add(
        missing,
        "CAPSULE_INTRODUCE_EXISTING_CAPABILITY",
        `${capability} already has a catalog owner; use or extend it`,
      );
    }
    return;
  }

  const module = modules.get(decision?.module_id);
  if (!module) {
    add(
      missing,
      "CAPSULE_DECISION_MODULE_UNKNOWN",
      `${decision.action} decision names an unknown module: ${decision?.module_id ?? "missing"}`,
    );
    return;
  }
  if (!selectedModules.has(module.id)) {
    add(
      missing,
      "CAPSULE_DECISION_MODULE_NOT_SELECTED",
      `${module.id} must also appear in context.selected_modules`,
    );
  }
  if (capability && !array(module.capabilities).some((claim) => claim.id === capability)) {
    add(
      missing,
      "CAPSULE_DECISION_CAPABILITY_NOT_OWNED",
      `${module.id} does not own ${capability}`,
    );
  }
}

function checkDiscoveryEvidence(evidence, missing) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    add(missing, "CAPSULE_DISCOVERY_EVIDENCE_MISSING", "execution-capsule.v2 requires discovery_evidence");
    return;
  }
  for (const field of ["context_tokens", "candidate_count", "commands_before_relevant_file"]) {
    if (!Number.isInteger(evidence[field]) || evidence[field] < 0) {
      add(missing, "CAPSULE_DISCOVERY_EVIDENCE_INVALID", `${field} must be a non-negative integer`);
    }
  }
  if (Number.isInteger(evidence.candidate_count) && evidence.candidate_count > 3) {
    add(missing, "CAPSULE_DISCOVERY_CANDIDATE_COUNT_INVALID", "candidate_count cannot exceed three");
  }
  if (
    evidence.selected_candidate_rank !== null
    && (!Number.isInteger(evidence.selected_candidate_rank) || evidence.selected_candidate_rank < 1)
  ) {
    add(
      missing,
      "CAPSULE_DISCOVERY_RANK_INVALID",
      "selected_candidate_rank must be null or a positive integer",
    );
  } else if (
    Number.isInteger(evidence.selected_candidate_rank)
    && Number.isInteger(evidence.candidate_count)
    && evidence.selected_candidate_rank > evidence.candidate_count
  ) {
    add(
      missing,
      "CAPSULE_DISCOVERY_RANK_INVALID",
      "selected_candidate_rank cannot exceed candidate_count",
    );
  }
}

function add(missing, code, message) {
  missing.push({ code, message });
}

function array(value) {
  return Array.isArray(value) ? value : [];
}

function isSafeRelativePath(path) {
  if (typeof path !== "string" || path.trim() === "") return false;
  const normalized = normalize(path);
  return !normalized.startsWith(`..${sep}`)
    && normalized !== ".."
    && !normalized.includes("*")
    && relative("", normalized) === normalized;
}

async function nearestExistingParentIsInside(root, absolute) {
  let current = dirname(absolute);
  while (current !== dirname(current)) {
    if (await exists(current)) {
      return relative(root, current).split(sep)[0] !== "..";
    }
    current = dirname(current);
  }
  return false;
}

async function exists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function listNames(path) {
  try {
    return await readdir(path);
  } catch (error) {
    if (error?.code === "ENOENT") return [];
    throw error;
  }
}
