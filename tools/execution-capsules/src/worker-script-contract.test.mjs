import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";
import { test } from "node:test";

const here = dirname(fileURLToPath(import.meta.url));
const workerScript = join(
  here,
  "..",
  "..",
  "..",
  ".codex",
  "skills",
  "zapna-cloud-worker",
  "scripts",
  "worker.ps1",
);

test("worker wrapper exposes durable job actions and wave-owned lifecycle", async () => {
  const source = await readFile(workerScript, "utf8");
  for (const action of ["submit", "job-status", "job-logs", "job-wait", "job-cancel"]) {
    assert.equal(source.includes(`'${action}'`), true, `missing ${action}`);
  }
  assert.equal(source.includes("execution-wave owner"), true);
  assert.equal(source.includes("New-TemporaryFile"), true);
  assert.equal(source.includes("-replace \"`r\", ''"), true);
});
