#!/usr/bin/env node
import { execFile } from "node:child_process";
import { readFile } from "node:fs/promises";
import { promisify } from "node:util";
import { compileCapsuleReadiness } from "./capsule-readiness.mjs";

const execFileAsync = promisify(execFile);

async function main() {
  const args = process.argv.slice(2);
  if (args.includes("--self-test")) {
    console.log("execution-capsule readiness compiler loaded");
    return;
  }

  const specID = positional(args)[0];
  const capsulePath = flag(args, "--capsule");
  const root = flag(args, "--root") ?? process.cwd();
  const json = args.includes("--json");
  if (!specID || !capsulePath) {
    throw new Error("usage: repo:spec-ready V2-NNN --capsule path/to/capsule.json [--json]");
  }

  const capsule = JSON.parse(await readFile(capsulePath, "utf8"));
  if (capsule.spec_id !== specID) {
    throw new Error(`capsule spec_id ${capsule.spec_id ?? "missing"} does not match ${specID}`);
  }
  const headSha = (await git(root, ["rev-parse", "HEAD"])).trim();
  const result = await compileCapsuleReadiness(capsule, {
    root,
    headSha,
    git: {
      hasObject: async (sha) => {
        try {
          await git(root, ["cat-file", "-e", `${sha}^{commit}`]);
          return true;
        } catch {
          return false;
        }
      },
      isAncestor: async (ancestor, descendant) => {
        try {
          await git(root, ["merge-base", "--is-ancestor", ancestor, descendant]);
          return true;
        } catch {
          return false;
        }
      },
    },
  });

  if (json) {
    console.log(JSON.stringify(result, null, 2));
  } else if (result.status === "READY") {
    console.log("READY");
  } else {
    console.log("NOT_READY");
    console.log("missing:");
    for (const item of result.missing) console.log(`  - ${item.code}: ${item.message}`);
  }
  process.exitCode = result.status === "READY" ? 0 : 2;
}

async function git(root, args) {
  const result = await execFileAsync("git", ["-C", root, ...args], {
    windowsHide: true,
    maxBuffer: 8 * 1024 * 1024,
  });
  return result.stdout;
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

function positional(args) {
  const values = [];
  for (let index = 0; index < args.length; index += 1) {
    if (args[index].startsWith("--")) {
      if (!["--json", "--self-test"].includes(args[index])) index += 1;
      continue;
    }
    values.push(args[index]);
  }
  return values;
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
