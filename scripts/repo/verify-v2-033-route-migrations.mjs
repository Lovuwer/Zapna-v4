import { spawnSync } from "node:child_process";
import { copyFile, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const migrationsRoot = join(repoRoot, "services/core/migrations");
const migrationFiles = [
  "202606280001_v2_004_base_tables.sql",
  "202606280050_v2_050_api_versioning.sql",
  "202607100030_v2_029_api_namespaces.sql",
  "202607110034_v2_033_parse_route_seed.sql",
  "202607180031_v2_033_route_registry_seed.sql",
];
const container = `zapna-v2-033-route-proof-${process.pid}`;
const database = "zapna_route_test";
const password = "zapna_route_test";
const migrationDir = await mkdtemp(join(tmpdir(), "zapna-v2-033-route-migrations-"));

const reconciliationSQL = String.raw`
\set ON_ERROR_STOP on

DO $proof$
DECLARE
  mismatch_count integer;
  route_count integer;
BEGIN
  WITH expected(namespace_id, method, route_pattern, auth_class, idempotency_required, api_major, schema_version, status) AS (
    VALUES
      ('00000000-0000-0000-0000-000000033101'::uuid, 'POST', '/v1/imports/parse-runs', 'bearer', true, 1, '1.0.0', 'active'),
      ('00000000-0000-0000-0000-000000033101'::uuid, 'GET', '/v1/imports/parse-runs/{parse_run_id}', 'bearer', false, 1, '1.0.0', 'active'),
      ('00000000-0000-0000-0000-000000033101'::uuid, 'GET', '/v1/imports/parse-runs/{parse_run_id}/rows', 'bearer', false, 1, '1.0.0', 'active'),
      ('00000000-0000-0000-0000-000000029102'::uuid, 'GET', '/v1/internal/imports/parse-runs/{parse_run_id}/sample', 'service', false, 1, '1.0.0', 'active'),
      ('00000000-0000-0000-0000-000000029102'::uuid, 'GET', '/v1/internal/imports/parse-runs/{parse_run_id}/handoff', 'service', false, 1, '1.0.0', 'active')
  ),
  actual AS (
    SELECT namespace_id, method, route_pattern, auth_class, idempotency_required, api_major, schema_version, status
    FROM api_route_version
    WHERE route_version_id IN (
      '00000000-0000-0000-0000-000000033201',
      '00000000-0000-0000-0000-000000033202',
      '00000000-0000-0000-0000-000000033203',
      '00000000-0000-0000-0000-000000033204',
      '00000000-0000-0000-0000-000000033205'
    )
  ),
  differences AS (
    (SELECT * FROM expected EXCEPT SELECT * FROM actual)
    UNION ALL
    (SELECT * FROM actual EXCEPT SELECT * FROM expected)
  )
  SELECT count(*) INTO mismatch_count FROM differences;

  SELECT count(*) INTO route_count
  FROM api_route_version
  WHERE route_version_id IN (
    '00000000-0000-0000-0000-000000033201',
    '00000000-0000-0000-0000-000000033202',
    '00000000-0000-0000-0000-000000033203',
    '00000000-0000-0000-0000-000000033204',
    '00000000-0000-0000-0000-000000033205'
  );

  IF mismatch_count <> 0 OR route_count <> 5 THEN
    RAISE EXCEPTION 'V2-033 route reconciliation failed: mismatches=%, routes=%', mismatch_count, route_count;
  END IF;
  RAISE NOTICE 'V2-033_ROUTE_RECONCILIATION_OK: exactly five routes match';
END
$proof$;

SELECT namespace_id, method, route_pattern, auth_class, idempotency_required, api_major, schema_version, status
FROM api_route_version
WHERE route_version_id IN (
  '00000000-0000-0000-0000-000000033201',
  '00000000-0000-0000-0000-000000033202',
  '00000000-0000-0000-0000-000000033203',
  '00000000-0000-0000-0000-000000033204',
  '00000000-0000-0000-0000-000000033205'
)
ORDER BY route_pattern, method;
`;

try {
  for (const file of migrationFiles) {
    await copyFile(join(migrationsRoot, file), join(migrationDir, file));
  }
  run("docker", [
    "run", "--detach", "--name", container,
    "--env", `POSTGRES_PASSWORD=${password}`,
    "--env", `POSTGRES_DB=${database}`,
    "--publish", "127.0.0.1::5432",
    "postgres:16.8-alpine",
  ]);

  await waitForPostgres();
  const portOutput = run("docker", ["port", container, "5432/tcp"], { capture: true });
  const port = portOutput.trim().match(/:(\d+)$/)?.[1];
  if (!port) throw new Error(`could not determine published PostgreSQL port: ${portOutput}`);

  const dsn = `postgres://postgres:${password}@127.0.0.1:${port}/${database}?sslmode=disable`;
  run("go", [
    "run", "github.com/pressly/goose/v3/cmd/goose@v3.27.1",
    "-dir", migrationDir, "postgres", dsn, "up",
  ], { cwd: join(repoRoot, "services/core") });
  run("docker", [
    "exec", "-i", container, "psql",
    "--username", "postgres", "--dbname", database,
  ], { input: reconciliationSQL });
} finally {
  spawnSync("docker", ["rm", "--force", container], { stdio: "inherit" });
  await rm(migrationDir, { recursive: true, force: true });
}

async function waitForPostgres() {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    const result = spawnSync("docker", [
      "exec", container, "pg_isready",
      "--username", "postgres", "--dbname", database,
    ], { stdio: "ignore" });
    if (result.status === 0) return;
    await new Promise((resolveWait) => setTimeout(resolveWait, 500));
  }
  throw new Error("PostgreSQL did not become ready within 30 seconds");
}

function run(command, args, options = {}) {
  const result = spawnSync(command, args, {
    cwd: options.cwd ?? repoRoot,
    input: options.input,
    encoding: "utf8",
    stdio: options.capture ? "pipe" : options.input ? ["pipe", "inherit", "inherit"] : "inherit",
  });
  if (result.error) throw result.error;
  if (result.status !== 0) {
    throw new Error(`${command} exited ${result.status}`);
  }
  return result.stdout ?? "";
}
