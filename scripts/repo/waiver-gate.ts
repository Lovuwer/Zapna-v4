import { readdir } from "node:fs/promises";
import { join } from "node:path";
import { formatGateOutput, readJson } from "../../tools/gate-runner/src/lib.mjs";

const ledger = valueAfter("--ledger") ?? "docs/release/waivers";
const dir = join(process.cwd(), ledger);
const entries = (await readdir(dir)).filter((file) => file.endsWith(".json"));
const checks = [];
for (const file of entries) {
  const waiver = await readJson(join(dir, file));
  const expired = Date.parse(waiver.expires_at) <= Date.now();
  checks.push({ code: "EVIDENCE-WAIVER-EXPIRY", status: expired ? "fail" : "pass", message: expired ? `${file} is expired.` : `${file} is active.`, owner: "Release/Security", action: expired ? "Remove expired waiver." : "No action required.", paths: [`${ledger}/${file}`] });
}
if (checks.length === 0) {
  checks.push({ code: "EVIDENCE-WAIVER-LEDGER", status: "pass", message: "No active V2-001 waivers are present.", owner: "Release/Security", action: "No action required.", paths: [ledger] });
}
const output = formatGateOutput("repo:waiver", checks, { owner: "Release/Security" });
console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}
