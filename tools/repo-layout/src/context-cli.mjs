#!/usr/bin/env node
import {
  buildAgentContext,
  renderAgentContextMarkdown,
} from "./capability-catalog.mjs";

const args = process.argv.slice(2);
const intent = flag(args, "--intent");
if (!intent) {
  throw new Error(
    "usage: repo:context --intent \"task\" [--mode plan|implement|review] [--spec V2-NNN] "
      + "[--path path] [--journey id|path] [--review-scope final|edge] "
      + "[--format markdown|json] [--schema-version v1|v2] [--budget-tokens 1200]",
  );
}

const root = flag(args, "--root") ?? process.cwd();
const format = flag(args, "--format") ?? "markdown";
const mode = flag(args, "--mode") ?? "implement";
const schemaVersion = flag(args, "--schema-version") ?? "v2";
const budgetTokens = Number.parseInt(flag(args, "--budget-tokens") ?? "1200", 10);
if (!["markdown", "json"].includes(format)) {
  throw new Error("--format must be markdown or json");
}
if (!["plan", "implement", "review"].includes(mode)) {
  throw new Error("--mode must be plan, implement, or review");
}
if (!["v1", "v2"].includes(schemaVersion)) {
  throw new Error("--schema-version must be v1 or v2");
}
const reviewScope = flag(args, "--review-scope") ?? "final";
if (!["final", "edge"].includes(reviewScope)) {
  throw new Error("--review-scope must be final or edge");
}
if (reviewScope === "edge" && mode !== "review") {
  throw new Error("--review-scope edge is valid only with --mode review");
}
if (!Number.isInteger(budgetTokens) || budgetTokens < 64) {
  throw new Error("--budget-tokens must be an integer of at least 64");
}

const contextQuery = {
  intent,
  ...(schemaVersion === "v2"
    ? { mode, schemaVersion: "agent-context.v2" }
    : { schemaVersion: "agent-context.v1" }),
  spec: flag(args, "--spec"),
  path: flag(args, "--path"),
  journey: flag(args, "--journey"),
  reviewScope,
  graphPath: flag(args, "--graph") ?? undefined,
};
const context = await buildAgentContext(root, contextQuery);

if (format === "json") {
  console.log(JSON.stringify(context, null, 2));
} else {
  process.stdout.write(renderAgentContextMarkdown(context, { budgetTokens }));
}
const enforcementContext = schemaVersion === "v2"
  ? context
  : await buildAgentContext(root, {
      ...contextQuery,
      mode,
      schemaVersion: "agent-context.v2",
    });
enforceJourneyGate(enforcementContext);

function flag(values, name) {
  const index = values.indexOf(name);
  return index === -1 ? undefined : values[index + 1];
}

function enforceJourneyGate(context) {
  if (context.schema_version !== "agent-context.v2"
    || context.journey_requirement !== "required"
    || context.query.mode === "plan") {
    return;
  }
  if (["missing", "stale"].includes(context.journey_status)) {
    fail(context.journey_status === "missing" ? "JOURNEY_REQUIRED" : "JOURNEY_STALE", 2);
    return;
  }
  if ([
    "stalled",
    "infrastructure_blocked",
    "external_blocked",
    "authority_gap",
  ].includes(context.journey_status)) {
    fail("JOURNEY_STOPPED", 4);
    return;
  }
  if (context.query.mode === "implement" && context.journey_status === "green") {
    fail("JOURNEY_ALREADY_GREEN", 2);
    return;
  }
  if (context.query.mode === "review") {
    const edgeReview = context.query.review_scope === "edge";
    const edgeAllowed = edgeReview
      && context.journey_status === "blocked"
      && context.risk_level === "high"
      && context.first_broken_edge;
    if (!edgeAllowed && context.journey_status !== "green") {
      fail("JOURNEY_REVIEW_BLOCKED", 3);
    }
  }
}

function fail(code, exitCode) {
  const detail = code === "JOURNEY_REVIEW_BLOCKED"
    ? "broad review requires a green journey; only a bounded high-risk broken-edge review is allowed"
    : code === "JOURNEY_STOPPED"
      ? "the active edge exceeded its evidence, attempt, or dependency budget; inspect journey status instead of repeating work"
      : "a current candidate-bound integration journey is required";
  console.error(`${code}: ${detail}`);
  process.exitCode = exitCode;
}
