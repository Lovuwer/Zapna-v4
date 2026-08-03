#!/usr/bin/env node
import { execFile } from "node:child_process";
import { promisify } from "node:util";
import { planChangedVerification } from "./verification-plan.mjs";

const execFileAsync = promisify(execFile);

async function main() {
  const args = process.argv.slice(2);
  const base = flag(args, "--base");
  const root = flag(args, "--root") ?? process.cwd();
  if (!base) throw new Error("usage: repo:verify:changed --base SHA [--root PATH]");

  const { stdout } = await execFileAsync(
    "git",
    ["-C", root, "diff", "--name-only", "--diff-filter=ACMR", `${base}...HEAD`],
    { windowsHide: true, maxBuffer: 8 * 1024 * 1024 },
  );
  const paths = stdout.split(/\r?\n/).filter(Boolean);
  console.log(JSON.stringify(planChangedVerification(paths), null, 2));
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
