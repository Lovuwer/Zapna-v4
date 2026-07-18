import { createHash } from "node:crypto";
import {
  chmodSync,
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  openSync,
  readFileSync,
  realpathSync,
} from "node:fs";
import process from "node:process";
import { basename, dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import {
  parseReleaseStackRunProof,
  requireV2029LiveSmokeArtifact,
  requireV2029LiveSmokeFixture,
  v2029LiveSmokeScenarioAuthority,
} from "./upload-rc-artifacts.ts";
import {
  canonicalExternalRoot,
  requireDistinctNonAncestorRoots,
} from "./upload-rc-external-paths.ts";
import { writeRefuseOverwriteJSONReport } from "./upload-rc-report.ts";
import { parseUniqueJSON } from "./upload-unique-json.ts";

type ExportOptions = {
  artifactRoot: string;
  fixtureRoot: string;
  window: string;
  environment: string;
  actorRole: string;
  repoRoot: string;
  now?: () => Date;
};

type ArtifactSnapshot = {
  value: unknown;
  sha256: string;
};

export function exportV2029LiveSmokeFixtures(options: ExportOptions): {
  schema_version: "v2-029.upload-smoke-export.v1";
  ok: true;
  file_names: string[];
  stack_run_proof_sha256: string;
} {
  if (process.platform === "win32") throw new Error("production ACL proof is unavailable on Windows");
  const artifactRoot = canonicalExternalRoot(options.artifactRoot, options.repoRoot, { mustExist: true });
  const fixtureRoot = canonicalExternalRoot(options.fixtureRoot, options.repoRoot, {
    mustExist: true,
    requireEmpty: true,
  });
  requireDistinctNonAncestorRoots(artifactRoot, fixtureRoot);
  requirePrivateDirectory(artifactRoot, "artifact root");
  requirePrivateDirectory(fixtureRoot, "fixture root");

  const stackReport = readPrivateArtifactSnapshot(join(artifactRoot, "rc-stack-report.json"), 64 * 1024);
  const parsed = parseReleaseStackRunProof(stackReport.value);
  if (options.environment !== "staging" ||
    parsed.proof.core_runtime_proof.environment !== options.environment) {
    throw new Error("live smoke runtime environment is invalid");
  }
  const startedAt = releaseStartedAt(stackReport.value);
  const capturedAt = (options.now ?? (() => new Date()))().toISOString();
  const snapshots = new Map<string, ArtifactSnapshot>();
  for (const authority of Object.values(v2029LiveSmokeScenarioAuthority)) {
    for (const scenario of Object.values(authority)) {
      if (!snapshots.has(scenario.artifact)) {
        snapshots.set(
          scenario.artifact,
          readPrivateArtifactSnapshot(join(artifactRoot, scenario.artifact), 256 * 1024),
        );
      }
      requireV2029LiveSmokeArtifact(
        snapshots.get(scenario.artifact)?.value,
        scenario,
        parsed.proofSHA256,
      );
    }
  }

  const fixtures = Object.entries(v2029LiveSmokeScenarioAuthority).map(([mode, authority]) => {
    const fixture = {
      schema_version: "v2-029.upload-smoke.v2",
      spec_id: "V2-029",
      mode,
      window: options.window,
      environment: options.environment,
      actor_role: options.actorRole,
      evidence_source: "staging_execution_export",
      synthetic: false,
      scrubbed: true,
      execution_id: parsed.proof.stack_run_id,
      captured_at: capturedAt,
      stack_run_proof_sha256: parsed.proofSHA256,
      scenarios: Object.entries(authority).map(([scenario, evidence]) => ({
        scenario,
        result: "passed",
        ...evidence,
        artifact_sha256: snapshots.get(evidence.artifact)?.sha256,
      })),
    };
    requireV2029LiveSmokeFixture(fixture, {
      mode,
      window: options.window,
      environment: options.environment,
      actorRole: options.actorRole,
      stackRunID: parsed.proof.stack_run_id,
      stackRunProofSHA256: parsed.proofSHA256,
      startedAt,
      maximumCapturedAt: capturedAt,
    });
    return { path: join(fixtureRoot, `${mode}.fixture.json`), fixture };
  });

  for (const { path, fixture } of fixtures) {
    writeRefuseOverwriteJSONReport(path, fixture, 64 * 1024);
  }
  return {
    schema_version: "v2-029.upload-smoke-export.v1",
    ok: true,
    file_names: fixtures.map(({ path }) => basename(path)),
    stack_run_proof_sha256: parsed.proofSHA256,
  };
}

function releaseStartedAt(value: unknown): string {
  if (typeof value !== "object" || value === null || !("started_at" in value) ||
    typeof value.started_at !== "string") {
    throw new Error("release start timestamp is invalid");
  }
  return value.started_at;
}

function readPrivateArtifactSnapshot(path: string, maximumBytes: number): ArtifactSnapshot {
  const descriptor = openSync(path, constants.O_RDONLY | constants.O_NOFOLLOW);
  try {
    const before = fstatSync(descriptor);
    const namedBefore = lstatSync(path);
    if (!before.isFile() || before.size < 2 || before.size > maximumBytes ||
      (before.mode & 0o077) !== 0 || namedBefore.isSymbolicLink() || !namedBefore.isFile() ||
      statIdentity(before) !== statIdentity(namedBefore) || realpathSync(path) !== resolve(path)) {
      throw new Error("live smoke source artifact is invalid");
    }
    const bytes = readFileSync(descriptor);
    const after = fstatSync(descriptor);
    const namedAfter = lstatSync(path);
    if (bytes.length !== before.size || statIdentity(before) !== statIdentity(after) ||
      namedAfter.isSymbolicLink() || !namedAfter.isFile() ||
      statIdentity(after) !== statIdentity(namedAfter) || realpathSync(path) !== resolve(path)) {
      throw new Error("live smoke source artifact changed while being read");
    }
    return {
      value: parseUniqueJSON(bytes.toString("utf8")),
      sha256: createHash("sha256").update(bytes).digest("hex"),
    };
  } finally {
    closeSync(descriptor);
  }
}

function requirePrivateDirectory(path: string, label: string): void {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isDirectory() || (stat.mode & 0o077) !== 0 ||
    realpathSync(path) !== resolve(path)) {
    throw new Error(`${label} is invalid`);
  }
}

function statIdentity(stat: {
  dev: number | bigint;
  ino: number | bigint;
  mode: number;
  nlink: number;
  size: number;
  mtimeMs: number;
  ctimeMs: number;
}): string {
  return [stat.dev, stat.ino, stat.mode, stat.nlink, stat.size, stat.mtimeMs, stat.ctimeMs].join(":");
}

function valueAfter(args: string[], name: string): string | undefined {
  const index = args.indexOf(name);
  return index >= 0 ? args[index + 1] : undefined;
}

function repoRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const args = process.argv.slice(2);
  const exact = args.length === 12 &&
    args[0] === "--artifact-root" && args[2] === "--fixture-root" &&
    args[4] === "--window" && args[6] === "--environment" &&
    args[8] === "--actor-role" && args[10] === "--report" && args[11] === "json";
  try {
    if (!exact) throw new Error("smoke export arguments are invalid");
    const result = exportV2029LiveSmokeFixtures({
      artifactRoot: valueAfter(args, "--artifact-root") ?? "",
      fixtureRoot: valueAfter(args, "--fixture-root") ?? "",
      window: valueAfter(args, "--window") ?? "",
      environment: valueAfter(args, "--environment") ?? "",
      actorRole: valueAfter(args, "--actor-role") ?? "",
      repoRoot: repoRoot(),
    });
    process.stdout.write(`${JSON.stringify(result)}\n`);
  } catch {
    process.stdout.write(`${JSON.stringify({
      schema_version: "v2-029.upload-smoke-export.v1",
      ok: false,
      failed_phase_ids: ["smoke.export"],
    })}\n`);
    process.exitCode = 1;
  }
}
