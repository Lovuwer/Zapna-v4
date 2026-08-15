#!/usr/bin/env node
import { randomBytes, randomUUID } from "node:crypto";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { runProcess } from "./process.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const image =
  "postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1";

export function disposableResourceNames(suffix) {
  if (!/^[a-f0-9]{12}$/.test(suffix)) throw new Error("invalid disposable Postgres suffix");
  const container = `zapna-phase1-integration-${suffix}`;
  return { container, volume: `${container}-data` };
}

export async function runDisposablePostgres(argv = process.argv.slice(2)) {
  const suffix = randomUUID().replaceAll("-", "").slice(0, 12);
  const { container, volume } = disposableResourceNames(suffix);
  const password = randomBytes(32).toString("base64url");
  const commandSeparator = argv.indexOf("--");
  const requested = commandSeparator >= 0 ? argv.slice(commandSeparator + 1) : [];
  while (requested[0] === "--") requested.shift();
  const testCommand = requested[0] ?? "go";
  const testArgs = requested.length > 0
    ? requested.slice(1)
    : ["test", "-tags=integration", "./internal/testsupport/integrationdb", "./internal/catalogimport"];

  let containerCreated = false;
  let volumeCreated = false;
  try {
    await runProcess("docker", ["volume", "create", volume], { capture: true });
    volumeCreated = true;
    await runProcess("docker", [
      "run",
      "--detach",
      "--name", container,
      "--publish", "127.0.0.1::5432",
      "--mount", `type=volume,source=${volume},target=/var/lib/postgresql/data`,
      "--env", "POSTGRES_PASSWORD",
      "--env", "POSTGRES_USER=postgres",
      "--env", "POSTGRES_DB=postgres",
      image,
    ], {
      capture: true,
      env: { ...process.env, POSTGRES_PASSWORD: password },
    });
    containerCreated = true;

    await waitForPostgres(container);
    const portResult = await runProcess("docker", ["port", container, "5432/tcp"], { capture: true });
    const port = portResult.stdout.trim().match(/:(\d+)$/)?.[1];
    if (!port) throw new Error("disposable Postgres did not publish a local port");

    const clusterURL = `postgres://postgres:${password}@127.0.0.1:${port}/postgres?sslmode=disable`;
    const integrationEnvironment = {
      ...process.env,
      ZAPNA_AUTHORITY_TEST_CLUSTER_URL: clusterURL,
      ZAPNA_REQUIRE_INTEGRATION_DB: "1",
    };
    const coreRoot = path.join(repoRoot, "services", "core");
    await runProcess("go", [
      "test",
      "-tags=integration",
      "./internal/testsupport/integrationdb",
      "-run",
      "^TestOpenMigratedHeadAppliesRepositoryHeadAndCleansUniqueFixture$",
      "-count=1",
    ], {
      cwd: coreRoot,
      env: integrationEnvironment,
    });
    await runProcess(testCommand, testArgs, {
      cwd: coreRoot,
      env: integrationEnvironment,
    });
  } finally {
    if (containerCreated) {
      await runProcess("docker", ["rm", "--force", container], { capture: true, allowExitCodes: [0, 1] });
    }
    if (volumeCreated) {
      await runProcess("docker", ["volume", "rm", volume], { capture: true, allowExitCodes: [0, 1] });
    }
  }
}

async function waitForPostgres(containerName) {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    const result = await runProcess(
      "docker",
      ["exec", containerName, "pg_isready", "--username", "postgres", "--dbname", "postgres"],
      { capture: true, allowExitCodes: [0, 1, 2] },
    );
    if (result.exitCode === 0) return;
    await new Promise((resolve) => setTimeout(resolve, 500));
  }
  throw new Error("disposable Postgres did not become ready");
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await runDisposablePostgres();
}
