#!/usr/bin/env node
import {
  buildAgentContext,
  renderAgentContextMarkdown,
} from "./capability-catalog.mjs";

const args = process.argv.slice(2);
const intent = flag(args, "--intent");
if (!intent) {
  throw new Error(
    "usage: repo:context --intent \"task\" [--spec V2-NNN] [--path path] [--format markdown|json] [--budget-tokens 1200]",
  );
}

const root = flag(args, "--root") ?? process.cwd();
const format = flag(args, "--format") ?? "markdown";
const budgetTokens = Number.parseInt(flag(args, "--budget-tokens") ?? "1200", 10);
if (!["markdown", "json"].includes(format)) {
  throw new Error("--format must be markdown or json");
}
if (!Number.isInteger(budgetTokens) || budgetTokens < 64) {
  throw new Error("--budget-tokens must be an integer of at least 64");
}

const context = await buildAgentContext(root, {
  intent,
  spec: flag(args, "--spec"),
  path: flag(args, "--path"),
  graphPath: flag(args, "--graph") ?? undefined,
});

if (format === "json") {
  console.log(JSON.stringify(context, null, 2));
} else {
  process.stdout.write(renderAgentContextMarkdown(context, { budgetTokens }));
}

function flag(values, name) {
  const index = values.indexOf(name);
  return index === -1 ? undefined : values[index + 1];
}
