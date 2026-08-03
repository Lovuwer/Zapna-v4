#!/usr/bin/env node
import { randomBytes } from "node:crypto";
import {
  createWorkerJob,
  renderCancelCommand,
  renderLogsCommand,
  renderStatusCommand,
} from "./worker-job.mjs";

function main() {
  const args = process.argv.slice(2);
  const action = args[0];
  if (action === "prepare") {
    const command = Buffer.from(requiredFlag(args, "--command-base64"), "base64").toString("utf8");
    const result = createWorkerJob({
      command,
      treeSha: requiredFlag(args, "--tree-sha"),
      workerImage: flag(args, "--worker-image") ?? "unknown",
      fixtureDigest: flag(args, "--fixture-digest") ?? "none",
      now: new Date(),
      randomSuffix: randomBytes(4).toString("hex"),
    });
    console.log(JSON.stringify(result, null, 2));
    return;
  }
  if (action === "status-command") {
    console.log(renderStatusCommand(requiredFlag(args, "--job-id")));
    return;
  }
  if (action === "logs-command") {
    console.log(renderLogsCommand(
      requiredFlag(args, "--job-id"),
      Number.parseInt(flag(args, "--lines") ?? "200", 10),
    ));
    return;
  }
  if (action === "cancel-command") {
    console.log(renderCancelCommand(requiredFlag(args, "--job-id")));
    return;
  }
  throw new Error("usage: worker-job-cli prepare|status-command|logs-command|cancel-command");
}

function requiredFlag(args, name) {
  const value = flag(args, name);
  if (!value) throw new Error(`${name} is required`);
  return value;
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

try {
  main();
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
