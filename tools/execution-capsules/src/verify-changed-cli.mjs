#!/usr/bin/env node
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { planChangedVerification } from "./verification-plan.mjs";
import { checkChangedJourneyEvidence } from "./integration-journey.mjs";

const execFileAsync = promisify(execFile);

async function main() {
  const args = process.argv.slice(2);
  const base = flag(args, "--base");
  const root = flag(args, "--root") ?? process.cwd();
  if (!base) throw new Error("usage: repo:verify:changed --base SHA [--root PATH]");

  const { stdout } = await execFileAsync(
    "git",
    ["-C", root, "diff", "--name-status", "--diff-filter=ACMRD", `${base}...HEAD`],
    { windowsHide: true, maxBuffer: 8 * 1024 * 1024 },
  );
  const changes = stdout.split(/\r?\n/).filter(Boolean).map((line) => {
    const [status, ...parts] = line.split("\t");
    return { status: status[0], path: parts.at(-1).replaceAll("\\", "/") };
  });
  const paths = changes.map((change) => change.path);
  const head = (await execFileAsync(
    "git",
    ["-C", root, "rev-parse", "HEAD"],
    { windowsHide: true },
  )).stdout.trim();
  const journeyCheck = await checkChangedJourneyEvidence({
    root,
    base,
    head,
    paths,
    added_paths: changes.filter((change) => change.status === "A").map((change) => change.path),
  });
  console.log(JSON.stringify({
    ...planChangedVerification(paths),
    journey_check: journeyCheck,
  }, null, 2));
  if (!journeyCheck.passed) process.exitCode = 1;
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
