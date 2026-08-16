import { readdir } from "node:fs/promises";
import path from "node:path";
import { runProcess } from "./process.mjs";

const roots = [
  "tools/execution-capsules/src",
  "scripts/repo",
  "scripts/launch",
];

const files = [];
for (const root of roots) {
  for (const entry of await readdir(root, { withFileTypes: true })) {
    if (entry.isFile() && /\.test\.mjs$/.test(entry.name)) files.push(path.join(root, entry.name));
  }
}

await runProcess(process.execPath, ["--experimental-strip-types", "--test", ...files]);
