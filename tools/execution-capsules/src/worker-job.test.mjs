import assert from "node:assert/strict";
import { test } from "node:test";
import {
  createWorkerJob,
  renderCancelCommand,
  renderLogsCommand,
  renderStatusCommand,
} from "./worker-job.mjs";

test("creates a durable job without embedding the plaintext command in receipts", () => {
  const command = "printf '%s' 'secret-looking-value' && node --test example.test.mjs";
  const job = createWorkerJob({
    command,
    treeSha: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    workerImage: "zapna-fast-worker@sha256:bbbb",
    fixtureDigest: "sha256:cccc",
    now: new Date("2026-08-03T10:00:00.000Z"),
    randomSuffix: "deadbeef",
  });

  assert.match(job.job_id, /^job-20260803T100000000Z-deadbeef$/);
  assert.equal(job.remote_command.includes(command), false);
  assert.equal(job.remote_command.includes("nohup"), true);
  assert.equal(job.remote_command.includes("receipt.json"), true);
  const payloads = [...job.remote_command.matchAll(/'([A-Za-z0-9+/=]+)'/g)]
    .map((match) => Buffer.from(match[1], "base64").toString("utf8"));
  const runner = payloads.find((payload) => payload.includes("duration_ms"));
  assert.equal(typeof runner, "string");
  assert.equal(runner.includes('"passed":'), true);
  assert.equal(runner.includes('"failed":'), true);
  assert.equal(runner.includes('"skipped":'), true);
  assert.equal(job.command_digest.length, 64);
});

test("status, logs and cancel commands validate opaque job identifiers", () => {
  assert.match(renderStatusCommand("job-20260803T100000000Z-deadbeef"), /status\.json/);
  assert.match(renderLogsCommand("job-20260803T100000000Z-deadbeef", 50), /tail -n 50/);
  assert.match(renderCancelCommand("job-20260803T100000000Z-deadbeef"), /kill/);
  assert.throws(() => renderStatusCommand("../../unsafe"), /invalid worker job id/i);
});
