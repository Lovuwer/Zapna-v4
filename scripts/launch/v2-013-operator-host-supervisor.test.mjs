import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { existsSync } from "node:fs";
import { chmod, mkdir, mkdtemp, readFile, rm, stat, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";

const supervisorURL = new URL("./v2-013-operator-host-supervisor.mjs", import.meta.url);
const supervisorPath = fileURLToPath(supervisorURL);

test("operator host supervisor module exists before process ownership tests run", () => {
  assert.equal(existsSync(supervisorPath), true);
});

test("supervisor journals its process group before spawning and removes the marker on SIGTERM", async () => {
  await mkdir("/var/tmp/zapna-v2-013-operator-host", { recursive: true });
  const root = await mkdtemp("/var/tmp/zapna-v2-013-operator-host/supervisor-");
  const configPath = join(root, "config.json");
  const markerPath = join(root, "dashboard.marker.json");
  const childMarkerPath = join(root, "child-started");
  const logPath = join(root, "dashboard.log");
  const config = {
    schemaVersion: "v2-013.operator-host-supervisor-config.v1",
    runId: "v2-013-operator-host",
    role: "dashboard",
    markerPath,
    command: process.execPath,
    args: ["-e", `require("node:fs").writeFileSync(${JSON.stringify(childMarkerPath)}, "started"); setInterval(() => {}, 1000)`],
    cwd: process.cwd(),
    environment: {},
    logPath
  };
  try {
    await writeFile(configPath, JSON.stringify(config), { mode: 0o600 });
    await chmod(configPath, 0o600);
    const child = spawn(process.execPath, [supervisorPath, configPath], {
      detached: true,
      stdio: "ignore"
    });
    child.unref();
    const marker = await waitForJSON(markerPath);
    assert.equal(marker.schemaVersion, "v2-013.operator-host-supervisor.v1");
    assert.equal(marker.runId, config.runId);
    assert.equal(marker.role, config.role);
    assert.equal(marker.pid, child.pid);
    assert.match(marker.startTime, /^\d+$/);
    assert.match(marker.commandDigest, /^[a-f0-9]{64}$/);
    assert.equal((await stat(markerPath)).mode & 0o777, 0o600);
    await waitForFile(childMarkerPath);
    process.kill(-child.pid, "SIGTERM");
    await waitForMissing(markerPath);
    assert.equal(processExists(child.pid), false);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

async function waitForJSON(path) {
  for (let attempt = 0; attempt < 100; attempt += 1) {
    try {
      return JSON.parse(await readFile(path, "utf8"));
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 25));
    }
  }
  throw new Error("supervisor marker was not written");
}

async function waitForFile(path) {
  for (let attempt = 0; attempt < 100; attempt += 1) {
    if (existsSync(path)) return;
    await new Promise((resolve) => setTimeout(resolve, 25));
  }
  throw new Error("supervised child did not start");
}

async function waitForMissing(path) {
  for (let attempt = 0; attempt < 100; attempt += 1) {
    if (!existsSync(path)) return;
    await new Promise((resolve) => setTimeout(resolve, 25));
  }
  throw new Error("supervisor marker was not removed");
}

function processExists(pid) {
  try {
    process.kill(pid, 0);
    return true;
  } catch {
    return false;
  }
}
