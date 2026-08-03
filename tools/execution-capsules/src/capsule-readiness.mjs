import { access, readdir } from "node:fs/promises";
import { basename, dirname, join, normalize, relative, sep } from "node:path";

const SHA_PATTERN = /^[0-9a-f]{40}$/;
const MIGRATION_ID_PATTERN = /^\d{12}$/;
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
    },
  };
}

function checkIdentity(capsule, missing) {
  if (capsule?.schema_version !== "execution-capsule.v1") {
    add(missing, "CAPSULE_SCHEMA_UNSUPPORTED", "schema_version must be execution-capsule.v1");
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
