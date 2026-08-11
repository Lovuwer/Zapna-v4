import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import { access, readFile, readdir } from "node:fs/promises";
import { dirname, join, normalize, relative, sep } from "node:path";
import { promisify } from "node:util";
import {
  buildTaskRouting,
  loadAgentRoutingPolicy,
} from "./agent-routing.mjs";
import {
  readJourneyState,
  summarizeJourney,
  validateJourneyBinding,
} from "../../execution-capsules/src/integration-journey.mjs";

const execFileAsync = promisify(execFile);
const MANIFEST_NAME = "module.manifest.json";
const MANIFEST_ROOTS = ["apps", "packages", "services", "tools"];
const SKIPPED_DIRECTORIES = new Set([
  ".git",
  ".next",
  ".turbo",
  "build",
  "coverage",
  "dist",
  "node_modules",
  "vendor",
]);
const MODULE_KINDS = new Set(["app", "package", "service-module", "tool"]);
const MODULE_STATUSES = new Set(["active", "advisory", "deprecated"]);
const OWNERSHIP_MODES = new Set(["exclusive", "shared"]);
const AUTHORITY_KINDS = new Set(["current-spec", "accepted-plan", "architecture"]);
const MIN_CANDIDATE_SCORE = 20;
const STOP_WORDS = new Set([
  "a",
  "add",
  "an",
  "and",
  "change",
  "create",
  "for",
  "in",
  "new",
  "of",
  "on",
  "the",
  "to",
  "use",
  "with",
]);

export async function loadCapabilityCatalog(root) {
  const manifestPaths = await discoverManifestPaths(root);
  const modules = [];
  const errors = [];

  for (const manifestPath of manifestPaths) {
    const absolute = join(root, ...manifestPath.split("/"));
    let manifest;
    try {
      manifest = JSON.parse(await readFile(absolute, "utf8"));
    } catch (error) {
      errors.push(issue(
        "CATALOG_MANIFEST_PARSE",
        `cannot parse ${manifestPath}: ${error.message}`,
        manifestPath,
      ));
      continue;
    }
    const module = {
      ...manifest,
      manifest_path: manifestPath,
    };
    modules.push(module);
    errors.push(...(await validateModule(root, module)));
  }

  modules.sort((left, right) => String(left.id).localeCompare(String(right.id)));
  errors.push(...validateCrossModuleOwnership(modules));

  return {
    schema_version: "module-catalog.v1",
    modules,
    errors,
    digest: digestModules(modules),
  };
}

export async function buildAgentContext(root, query, options = {}) {
  const intent = typeof query?.intent === "string" ? query.intent.trim() : "";
  if (!intent) throw new Error("repo:context requires a non-empty intent");

  const catalog = options.catalog ?? await loadCapabilityCatalog(root);
  if (catalog.errors.length > 0) {
    throw new Error(
      `capability catalog is invalid: ${catalog.errors.map((error) => `${error.code}: ${error.message}`).join("; ")}`,
    );
  }

  const repoSha = options.repoSha ?? query.repoSha ?? await resolveHeadSha(root);
  const scored = catalog.modules
    .filter((module) => module.status !== "deprecated")
    .map((module) => scoreModule(module, query))
    .filter((candidate) => candidate.score >= MIN_CANDIDATE_SCORE)
    .filter((candidate) => candidateMatchesPathScope(candidate, query.path))
    .sort(compareCandidates);
  const candidates = scored.slice(0, 3).map((candidate) =>
    toContextCandidate(candidate, query));
  const warnings = [];

  if (candidates.length === 0) warnings.push("no_match");
  if (isAmbiguous(scored)) warnings.push("ambiguous_ownership");

  const graphPath = options.graphPath ?? query.graphPath ?? ".codebase-memory/repo-context-symbols.json";
  const graph = await loadGraphEvidence(root, graphPath, repoSha);
  if (graph.warning) warnings.push(graph.warning);
  const candidateIDs = new Set(candidates.map((candidate) => candidate.module_id));
  const symbolContext = graph.modules
    .filter((item) => candidateIDs.has(item.module_id))
    .flatMap((item) => item.symbols.slice(0, 4).map((symbol) => ({
      module_id: item.module_id,
      path: symbol.path,
      symbol: symbol.symbol,
      signature: symbol.signature,
      relations: array(symbol.relations).slice(0, 6),
    })))
    .slice(0, 8);

  const currentSpecPaths = [...new Set(
    candidates.flatMap((candidate) => candidate.authority)
      .filter((authority) => authority.kind === "current-spec")
      .map((authority) => authority.path),
  )].sort();

  const baseContext = {
    schema_version: "agent-context.v1",
    repo_sha: repoSha,
    catalog_digest: catalog.digest,
    query: {
      intent,
      ...(query.spec ? { spec: query.spec } : {}),
      ...(query.path ? { path: normalizeRepoPath(query.path) } : {}),
    },
    current_spec_paths: currentSpecPaths,
    candidates,
    symbol_context: symbolContext,
    warnings: [...new Set(warnings)],
    decision_required: "use | extend | introduce",
  };
  const wantsV2 = query.schemaVersion !== "agent-context.v1"
    && (query.mode || query.schemaVersion === "agent-context.v2");
  if (!wantsV2) return baseContext;

  const mode = query.mode ?? "implement";
  const routingPolicy = options.routingPolicy ?? await loadAgentRoutingPolicy(root);
  const routedContext = {
    ...baseContext,
    schema_version: "agent-context.v2",
    query: {
      ...baseContext.query,
      mode,
      ...(query.journey ? { journey: query.journey } : {}),
      ...(query.reviewScope ? { review_scope: query.reviewScope } : {}),
    },
  };
  const routing = buildTaskRouting(routedContext, routingPolicy);
  const journeyRequired = routing.required_skills.includes("zapna-vertical-integration");
  const journeyContext = await buildJourneyContext(root, {
    required: journeyRequired,
    reference: query.journey,
    repoSha,
    mode,
    reviewScope: query.reviewScope,
    intent,
  }, options);
  const {
    currentSpecPaths: journeySpecPaths = [],
    ...journeyFields
  } = journeyContext;
  return {
    ...routedContext,
    current_spec_paths: [...new Set([
      ...routedContext.current_spec_paths,
      ...journeySpecPaths,
    ])].sort(),
    ...routing,
    ...journeyFields,
  };
}

export function renderAgentContextMarkdown(context, options = {}) {
  const budgetTokens = positiveInteger(options.budgetTokens, 1200);
  const maxCharacters = budgetTokens * 4;
  const lines = [
    "# Zapna task context",
    "",
    `- Repository SHA: \`${context.repo_sha}\``,
    `- Catalog digest: \`${context.catalog_digest}\``,
    `- Module decision: **${context.decision_required}**`,
    `- Intent: ${context.query.intent}`,
  ];

  if (context.schema_version === "agent-context.v2") {
    lines.push(
      `- Workflow: **${context.task_lane}** / **${context.risk_level} risk** (${context.routing_mode})`,
      `- Capsule: **${context.capsule_requirement}**`,
      `- Integration journey: **${context.journey_requirement}** / **${context.journey_status}**`,
      `- Completion ceiling: **${context.completion_ceiling}**`,
      `- Next action: ${context.allowed_next_action}`,
    );
    if (context.journey_id) lines.push(`- Journey ID: \`${context.journey_id}\``);
    if (context.active_stage) lines.push(`- Active stage: \`${context.active_stage}\``);
    if (context.journey_timebox) {
      lines.push(
        `- Edge budget: ${context.journey_timebox.edge_elapsed_minutes}`
        + `/${context.journey_timebox.edge_ceiling_minutes} minutes total; `
        + `${context.journey_timebox.no_progress_minutes_elapsed}`
        + `/${context.journey_timebox.no_progress_minutes} minutes without evidence; `
        + `${context.journey_timebox.repair_attempts}`
        + `/${context.journey_timebox.max_repair_attempts} repairs`,
      );
    }
    if (context.journey_stop_reason) {
      lines.push(`- Stop reason: \`${context.journey_stop_reason}\``);
    }
    if (context.first_broken_edge) {
      lines.push(
        `- First broken edge: \`${context.first_broken_edge.stage_id}\` `
        + `(${context.first_broken_edge.failure_class}; ${context.first_broken_edge.owner}) -- `
        + context.first_broken_edge.narrow_repair,
      );
    }
    if (context.implementation_route) {
      lines.push(`- Implementation: ${formatRoute(context.implementation_route)}`);
    }
    if (context.review_route.required) {
      lines.push(`- Review: ${formatRoute(context.review_route)}`);
    } else {
      lines.push("- Review: none");
    }
    if (context.planning_route.required) {
      lines.push(
        `- Planning/adjudication: ${formatRoute(context.planning_route)}`
        + (context.planning_route.human_decision_required ? " plus human decision" : ""),
      );
    }
    lines.push(
      `- Optional evidence worker: ${formatRoute(context.support_route)}; `
      + `read-only; maximum ${context.support_route.maximum_calls}`,
    );
    if (context.risk_reasons.length > 0) {
      lines.push(`- Route reasons: ${context.risk_reasons.map((reason) => `\`${reason}\``).join(", ")}`);
    }
    if (context.required_skills.length > 0) {
      lines.push(`- Skills: ${context.required_skills.map((skill) => `\`${skill}\``).join(", ")}`);
    }
    if (context.focused_checks.length > 0) {
      lines.push(`- Focused checks: ${context.focused_checks.map((command) => `\`${command}\``).join(", ")}`);
    }
    lines.push(
      `- Agent envelope: ${context.agent_call_limits.maximum_implementation_calls} implementation, `
      + `${context.agent_call_limits.maximum_review_calls} review, `
      + `${context.agent_call_limits.maximum_support_calls} evidence, `
      + `${context.agent_call_limits.maximum_broad_rereviews} broad rereview`,
    );
  }

  if (context.warnings.length > 0) {
    lines.push(`- Warnings: ${context.warnings.map((warning) => `\`${warning}\``).join(", ")}`);
  }
  if (context.current_spec_paths.length > 0) {
    lines.push(`- Current specs: ${context.current_spec_paths.map((path) => `\`${path}\``).join(", ")}`);
  }

  for (const [index, candidate] of context.candidates.entries()) {
    lines.push(
      "",
      `## Candidate ${index + 1}: \`${candidate.module_id}\``,
      "",
      `${candidate.summary}`,
      "",
      `- Confidence: ${candidate.confidence}`,
      `- Capabilities: ${candidate.capability_ids.map((id) => `\`${id}\``).join(", ")}`,
      `- Match: ${candidate.match_reasons.join("; ")}`,
      `- Entry points: ${candidate.public_entry_points.map(formatSymbolPath).join(", ")}`,
      `- Preferred example: ${formatSymbolPath(candidate.preferred_example)}`,
      `- Checks: ${candidate.focused_checks.map((command) => `\`${command}\``).join(", ")}`,
    );
  }

  if (context.symbol_context.length > 0) {
    lines.push("", "## Current-SHA symbol context", "");
    for (const symbol of context.symbol_context) {
      lines.push(`- \`${symbol.signature}\` - \`${symbol.path}\``);
    }
  }

  const markdown = `${lines.join("\n")}\n`;
  if (markdown.length <= maxCharacters) return markdown;
  const suffix = "\n\n_Context truncated to the requested token budget._\n";
  return `${markdown.slice(0, Math.max(0, maxCharacters - suffix.length)).trimEnd()}${suffix}`;
}

async function buildJourneyContext(root, input, options) {
  if (!input.required) {
    return {
      journey_requirement: "none",
      journey_status: "not_applicable",
      journey_id: null,
      completion_ceiling: "component_complete",
      allowed_next_action: "Continue with the bounded component task and focused checks.",
      active_stage: null,
      first_broken_edge: null,
      journey_timebox: null,
      journey_stop_reason: null,
    };
  }
  if (!input.reference) {
    const definition = /\b(operator|workbook|catalog(?:ue)? import)\b/.test(input.intent)
      ? "operator-import-publish"
      : "<task-local-definition-path>";
    return {
      journey_requirement: "required",
      journey_status: "missing",
      journey_id: null,
      completion_ceiling: "component_complete",
      allowed_next_action:
        `Start a journey with \`pnpm repo:journey:start --definition ${definition} --journey <id> --fixture <safe-ref> --reset-state <state>\`.`,
      active_stage: null,
      first_broken_edge: null,
      journey_timebox: null,
      journey_stop_reason: null,
    };
  }
  try {
    const loaded = options.journey
      ? { journey: options.journey }
      : await readJourneyState(root, input.reference);
    const binding = options.journeyBinding
      ?? await validateJourneyBinding(root, loaded.journey, input.repoSha);
    const summary = summarizeJourney(loaded.journey, binding);
    const status = summary.status;
    const finalReview = input.mode === "review" && input.reviewScope !== "edge";
    return {
      currentSpecPaths: loaded.journey.current_specs,
      journey_requirement: "required",
      journey_status: status,
      journey_id: summary.journey_id,
      completion_ceiling: status === "green"
        ? "vertical_slice_green"
        : "component_complete",
      allowed_next_action: status === "stale"
        ? "Rebind and preflight a rebuilt candidate before resuming."
        : status === "stalled"
          ? "Stop this edge. Do not repeat commands or create another repair batch; inspect the durable evidence and choose independent P0/P1 work or request intervention."
          : status === "infrastructure_blocked"
            ? "Stop product repair. The same infrastructure failure repeated after reset; require infrastructure intervention before a new journey."
            : status === "external_blocked"
              ? "Freeze this journey until the external dependency changes; continue only independent work."
              : status === "authority_gap"
                ? "Stop implementation and request the named current-spec authority decision."
        : status === "blocked"
          ? `Repair only ${summary.first_broken_edge.stage_id}: ${summary.first_broken_edge.narrow_repair}`
          : status === "green"
            ? finalReview
              ? "Perform the single independent final-diff review."
              : "Do not modify this candidate; start a new journey for further product changes."
            : `Continue the continuous journey at ${summary.current_stage_id}.`,
      active_stage: summary.current_stage_id,
      first_broken_edge: summary.first_broken_edge,
      journey_timebox: summary.timebox,
      journey_stop_reason: summary.stop_reason,
    };
  } catch {
    return {
      journey_requirement: "required",
      journey_status: "stale",
      journey_id: null,
      completion_ceiling: "component_complete",
      allowed_next_action: "Repair or recreate the invalid journey state before implementation or review.",
      active_stage: null,
      first_broken_edge: null,
      journey_timebox: null,
      journey_stop_reason: null,
    };
  }
}

export function generateCatalogMarkdown(catalog) {
  const lines = [
    "<!-- Generated by pnpm repo:catalog:generate. Do not edit by hand. -->",
    "",
    "# Zapna Module Capability Catalog",
    "",
    `Catalog digest: \`${catalog.digest}\``,
    "",
    "`docs/specs/` is the current product-spec authority. Root `specs/` is legacy and excluded.",
    "",
    "| Module | Owner | Capabilities | Public entry points | Authority |",
    "| --- | --- | --- | --- | --- |",
  ];

  for (const module of catalog.modules) {
    lines.push(
      `| \`${module.id}\` | ${escapeTable(module.owner)} | ${module.capabilities.map((capability) => `\`${capability.id}\``).join("<br>")} | ${module.public_entry_points.map(formatSymbolPath).join("<br>")} | ${module.authority.map((authority) => `\`${authority.path}\``).join("<br>")} |`,
    );
  }

  return `${lines.join("\n")}\n`;
}

export async function validateGeneratedCatalog(
  root,
  catalog,
  outputPath = "docs/generated/module-catalog.md",
) {
  const normalizedPath = normalizeRepoPath(outputPath);
  if (!isSafeRepoPath(normalizedPath)) {
    return issue(
      "CATALOG_GENERATED_PATH_INVALID",
      `generated catalog path is unsafe: ${outputPath}`,
      outputPath,
    );
  }
  try {
    const actual = await readFile(join(root, ...normalizedPath.split("/")), "utf8");
    if (actual !== generateCatalogMarkdown(catalog)) {
      return issue(
        "CATALOG_GENERATED_DRIFT",
        `${normalizedPath} does not match module manifests; run pnpm repo:catalog:generate`,
        normalizedPath,
      );
    }
    return null;
  } catch {
    return issue(
      "CATALOG_GENERATED_MISSING",
      `${normalizedPath} is missing; run pnpm repo:catalog:generate`,
      normalizedPath,
    );
  }
}

export async function evaluateContextCorpus(root, corpus, options = {}) {
  if (corpus?.schema_version !== "agent-context-eval.v1" || !Array.isArray(corpus.cases)) {
    throw new Error("evaluation corpus must use agent-context-eval.v1 with cases[]");
  }
  const catalog = options.catalog ?? await loadCapabilityCatalog(root);
  if (catalog.errors.length > 0) {
    throw new Error("cannot evaluate an invalid capability catalog");
  }

  const results = [];
  for (const item of corpus.cases) {
    const expectedRoute = item.expected?.route
      ?? corpus.route_profiles?.[item.expected?.route_profile];
    if (item.expected?.route_profile && !expectedRoute) {
      throw new Error(
        `evaluation case ${item.id} references missing route profile ${item.expected.route_profile}`,
      );
    }
    const context = await buildAgentContext(root, {
      intent: item.intent,
      ...(item.spec ? { spec: item.spec } : {}),
      ...(item.path ? { path: item.path } : {}),
      ...(expectedRoute ? { mode: item.mode ?? "implement" } : {}),
    }, {
      ...options,
      catalog,
    });
    const candidateIDs = context.candidates.map((candidate) => candidate.module_id);
    let passed = false;
    if (item.expected?.kind === "known-owner") {
      passed = candidateIDs.includes(item.expected.module_id);
    } else if (item.expected?.kind === "ambiguous") {
      passed = context.warnings.includes("ambiguous_ownership");
    } else if (item.expected?.kind === "no-match") {
      passed = context.warnings.includes("no_match") && candidateIDs.length === 0;
    }
    const discoveryPassed = passed;
    const routePassed = !expectedRoute || routeMatches(context, expectedRoute);
    passed = discoveryPassed && routePassed;
    results.push({
      id: item.id,
      expected: item.expected,
      candidates: candidateIDs,
      warnings: context.warnings,
      discovery_passed: discoveryPassed,
      route_passed: routePassed,
      ...(context.schema_version === "agent-context.v2"
        ? {
            task_lane: context.task_lane,
            risk_level: context.risk_level,
            implementation_route: context.implementation_route,
            review_route: context.review_route,
          }
        : {}),
      context_tokens: Math.ceil(renderAgentContextMarkdown(context, { budgetTokens: 1200 }).length / 4),
      passed,
    });
  }

  const known = results.filter((item) => item.expected?.kind === "known-owner");
  const ambiguous = results.filter((item) => item.expected?.kind === "ambiguous");
  const noMatch = results.filter((item) => item.expected?.kind === "no-match");
  const routed = results.filter((item) => item.expected?.route || item.expected?.route_profile);
  const protectedRouted = routed.filter((item) => {
    const expectedRoute = item.expected?.route
      ?? corpus.route_profiles?.[item.expected?.route_profile];
    return expectedRoute?.task_lane === "protected" || expectedRoute?.task_lane === "release";
  });
  const knownPassed = known.filter((item) => item.discovery_passed).length;
  const ambiguousPassed = ambiguous.filter((item) => item.discovery_passed).length;
  const noMatchPassed = noMatch.filter((item) => item.discovery_passed).length;
  const routedPassed = routed.filter((item) => item.route_passed).length;
  const protectedRoutedPassed = protectedRouted.filter((item) => item.route_passed).length;
  const falsePositives = noMatch.length - noMatchPassed;
  const top3Rate = ratio(knownPassed, known.length);
  const falsePositiveRate = ratio(falsePositives, noMatch.length);
  const routingRate = ratio(routedPassed, routed.length);
  const protectedRoutingRate = ratio(protectedRoutedPassed, protectedRouted.length);
  const maximumContextTokens = Math.max(0, ...results.map((item) => item.context_tokens));

  return {
    schema_version: "agent-context-eval-result.v1",
    catalog_digest: catalog.digest,
    repo_sha: options.repoSha ?? await resolveHeadSha(root),
    status: top3Rate >= 0.95
      && falsePositiveRate <= 0.05
      && ambiguousPassed === ambiguous.length
      && noMatchPassed === noMatch.length
      && routingRate === 1
      && protectedRoutingRate === 1
      && maximumContextTokens <= 1200
      ? "pass"
      : "fail",
    summary: {
      total: results.length,
      passed: results.filter((item) => item.passed).length,
      known_owner_total: known.length,
      known_owner_top3: knownPassed,
      known_owner_top3_rate: top3Rate,
      ambiguous_total: ambiguous.length,
      ambiguous_correct: ambiguousPassed,
      no_match_total: noMatch.length,
      no_match_correct: noMatchPassed,
      false_positives: falsePositives,
      false_positive_rate: falsePositiveRate,
      routing_total: routed.length,
      routing_correct: routedPassed,
      routing_accuracy: routingRate,
      protected_routing_total: protectedRouted.length,
      protected_routing_correct: protectedRoutedPassed,
      protected_routing_accuracy: protectedRoutingRate,
      maximum_context_tokens: maximumContextTokens,
    },
    cases: results,
  };
}

async function discoverManifestPaths(root) {
  const manifests = [];
  for (const rootName of MANIFEST_ROOTS) {
    const absolute = join(root, rootName);
    if (!(await exists(absolute))) continue;
    await walk(root, absolute, manifests);
  }
  return manifests.sort();
}

async function walk(root, directory, manifests) {
  const entries = await readdir(directory, { withFileTypes: true });
  for (const entry of entries) {
    if (entry.isDirectory()) {
      if (SKIPPED_DIRECTORIES.has(entry.name)) continue;
      await walk(root, join(directory, entry.name), manifests);
    } else if (entry.isFile() && entry.name === MANIFEST_NAME) {
      manifests.push(normalizeRepoPath(relative(root, join(directory, entry.name))));
    }
  }
}

async function validateModule(root, module) {
  const errors = [];
  const manifestPath = module.manifest_path;
  const expectedPath = normalizeRepoPath(dirname(manifestPath));

  requiredString(module.schema_version, "schema_version", manifestPath, errors);
  if (module.schema_version !== "module.manifest.v1") {
    errors.push(issue("CATALOG_SCHEMA_UNSUPPORTED", "schema_version must be module.manifest.v1", manifestPath));
  }
  requiredString(module.id, "id", manifestPath, errors);
  if (typeof module.id === "string" && !/^[a-z0-9]+(?:[._-][a-z0-9]+)*$/.test(module.id)) {
    errors.push(issue("CATALOG_ID_INVALID", `invalid module id: ${module.id}`, manifestPath));
  }
  requiredString(module.path, "path", manifestPath, errors);
  if (normalizeRepoPath(module.path) !== expectedPath) {
    errors.push(issue(
      "CATALOG_PATH_MISMATCH",
      `manifest path ${module.path ?? "missing"} must equal ${expectedPath}`,
      manifestPath,
    ));
  }
  requiredEnum(module.kind, MODULE_KINDS, "kind", manifestPath, errors);
  requiredEnum(module.status, MODULE_STATUSES, "status", manifestPath, errors);
  requiredString(module.owner, "owner", manifestPath, errors);
  requiredString(module.summary, "summary", manifestPath, errors);
  stringArray(module.aliases, "aliases", manifestPath, errors);
  stringArray(module.does_not_own, "does_not_own", manifestPath, errors);

  if (!Array.isArray(module.capabilities) || module.capabilities.length === 0) {
    errors.push(issue("CATALOG_CAPABILITIES_MISSING", "capabilities must contain at least one item", manifestPath));
  } else {
    for (const capability of module.capabilities) {
      requiredString(capability?.id, "capabilities[].id", manifestPath, errors);
      if (typeof capability?.id === "string" && !/^[a-z0-9]+(?:[._-][a-z0-9]+)*$/.test(capability.id)) {
        errors.push(issue("CATALOG_CAPABILITY_ID_INVALID", `invalid capability id: ${capability.id}`, manifestPath));
      }
      requiredString(capability?.scope, "capabilities[].scope", manifestPath, errors);
      requiredEnum(capability?.ownership, OWNERSHIP_MODES, "capabilities[].ownership", manifestPath, errors);
      if (capability?.public_entry_points !== undefined) {
        if (!Array.isArray(capability.public_entry_points)
          || capability.public_entry_points.length === 0) {
          errors.push(issue(
            "CATALOG_CAPABILITY_ENTRY_POINTS_MISSING",
            `capability ${capability?.id ?? "unknown"} public_entry_points must contain at least one item`,
            manifestPath,
          ));
        } else {
          for (const entry of capability.public_entry_points) {
            await validateSymbolPath(
              root,
              entry,
              `capability ${capability.id} public entry point`,
              manifestPath,
              errors,
            );
          }
        }
      }
      if (capability?.preferred_example !== undefined) {
        await validateSymbolPath(
          root,
          capability.preferred_example,
          `capability ${capability.id} preferred example`,
          manifestPath,
          errors,
        );
      }
      if (capability?.focused_checks !== undefined) {
        stringArray(
          capability.focused_checks,
          `capability ${capability.id} focused_checks`,
          manifestPath,
          errors,
          { nonEmpty: true },
        );
        for (const command of array(capability.focused_checks)) {
          await validateFocusedCheck(root, module, command, manifestPath, errors);
        }
      }
      if (capability?.authority !== undefined) {
        if (!Array.isArray(capability.authority) || capability.authority.length === 0) {
          errors.push(issue(
            "CATALOG_CAPABILITY_AUTHORITY_MISSING",
            `capability ${capability?.id ?? "unknown"} authority must contain at least one item`,
            manifestPath,
          ));
        } else {
          for (const authority of capability.authority) {
            requiredString(
              authority?.path,
              `capability ${capability.id} authority[].path`,
              manifestPath,
              errors,
            );
            requiredEnum(
              authority?.kind,
              AUTHORITY_KINDS,
              `capability ${capability.id} authority[].kind`,
              manifestPath,
              errors,
            );
            const path = normalizeRepoPath(authority?.path);
            if (path === "specs" || path.startsWith("specs/")) {
              errors.push(issue(
                "CATALOG_LEGACY_AUTHORITY",
                `legacy specification cannot be current authority: ${path}`,
                manifestPath,
              ));
              continue;
            }
            if (authority?.kind === "current-spec" && !path.startsWith("docs/specs/")) {
              errors.push(issue(
                "CATALOG_CURRENT_SPEC_PATH",
                `current-spec authority must be under docs/specs: ${path}`,
                manifestPath,
              ));
            }
            if (isSafeRepoPath(path) && !(await exists(join(root, ...path.split("/"))))) {
              errors.push(issue(
                "CATALOG_AUTHORITY_NOT_FOUND",
                `authority path does not exist: ${path}`,
                manifestPath,
              ));
            }
          }
        }
      }
    }
  }

  if (!Array.isArray(module.public_entry_points) || module.public_entry_points.length === 0) {
    errors.push(issue("CATALOG_ENTRY_POINTS_MISSING", "public_entry_points must contain at least one item", manifestPath));
  } else {
    for (const entry of module.public_entry_points) {
      await validateSymbolPath(root, entry, "public entry point", manifestPath, errors);
    }
  }
  await validateSymbolPath(root, module.preferred_example, "preferred example", manifestPath, errors);

  if (!Array.isArray(module.authority) || module.authority.length === 0) {
    errors.push(issue("CATALOG_AUTHORITY_MISSING", "authority must contain at least one item", manifestPath));
  } else {
    for (const authority of module.authority) {
      requiredString(authority?.path, "authority[].path", manifestPath, errors);
      requiredEnum(authority?.kind, AUTHORITY_KINDS, "authority[].kind", manifestPath, errors);
      const path = normalizeRepoPath(authority?.path);
      if (path === "specs" || path.startsWith("specs/")) {
        errors.push(issue(
          "CATALOG_LEGACY_AUTHORITY",
          `legacy specification cannot be current authority: ${path}`,
          manifestPath,
        ));
        continue;
      }
      if (authority?.kind === "current-spec" && !path.startsWith("docs/specs/")) {
        errors.push(issue(
          "CATALOG_CURRENT_SPEC_PATH",
          `current-spec authority must be under docs/specs: ${path}`,
          manifestPath,
        ));
      }
      if (isSafeRepoPath(path) && !(await exists(join(root, ...path.split("/"))))) {
        errors.push(issue("CATALOG_AUTHORITY_NOT_FOUND", `authority path does not exist: ${path}`, manifestPath));
      }
    }
  }

  stringArray(module.focused_checks, "focused_checks", manifestPath, errors, { nonEmpty: true });
  for (const command of array(module.focused_checks)) {
    await validateFocusedCheck(root, module, command, manifestPath, errors);
  }
  return errors;
}

function validateCrossModuleOwnership(modules) {
  const errors = [];
  const IDs = new Map();
  const capabilities = new Map();

  for (const module of modules) {
    if (IDs.has(module.id)) {
      errors.push(issue(
        "CATALOG_DUPLICATE_MODULE_ID",
        `module id ${module.id} is declared by ${IDs.get(module.id)} and ${module.manifest_path}`,
        module.manifest_path,
      ));
    } else {
      IDs.set(module.id, module.manifest_path);
    }

    for (const capability of array(module.capabilities)) {
      const claims = capabilities.get(capability.id) ?? [];
      claims.push({ module, capability });
      capabilities.set(capability.id, claims);
    }
  }

  for (const [capabilityID, claims] of capabilities) {
    if (claims.length < 2) continue;
    if (claims.some((claim) => claim.capability.ownership === "exclusive")) {
      errors.push(issue(
        "CATALOG_EXCLUSIVE_CONFLICT",
        `exclusive capability ${capabilityID} has multiple owners: ${claims.map(describeClaim).join("; ")}. `
          + "Use or extend the existing owner. A deliberate introduction needs a new capability ID and capsule rationale.",
        claims[0].module.manifest_path,
      ));
      continue;
    }
    const scopes = claims.map((claim) => normalizedText(claim.capability.scope));
    if (new Set(scopes).size !== scopes.length) {
      errors.push(issue(
        "CATALOG_SHARED_SCOPE_CONFLICT",
        `shared capability ${capabilityID} repeats an ownership scope`,
        claims[0].module.manifest_path,
      ));
    }
  }
  return errors;
}

async function validateFocusedCheck(root, module, command, manifestPath, errors) {
  if (typeof command !== "string" || command.trim() === "") return;

  const filteredPnpm = command.match(/^pnpm\s+--filter\s+(\S+)\s+(\S+)/);
  if (filteredPnpm) {
    const packageJSON = await readJSON(join(root, ...module.path.split("/"), "package.json"));
    if (
      packageJSON?.name !== filteredPnpm[1]
      || typeof packageJSON?.scripts?.[filteredPnpm[2]] !== "string"
    ) {
      errors.push(issue(
        "CATALOG_CHECK_NOT_FOUND",
        `focused check does not resolve in ${module.path}: ${command}`,
        manifestPath,
      ));
    }
    return;
  }

  const rootPnpm = command.match(/^pnpm\s+([a-zA-Z0-9:_-]+)/);
  if (rootPnpm) {
    const packageJSON = await readJSON(join(root, "package.json"));
    if (typeof packageJSON?.scripts?.[rootPnpm[1]] !== "string") {
      errors.push(issue(
        "CATALOG_CHECK_NOT_FOUND",
        `focused check names an unknown root script: ${command}`,
        manifestPath,
      ));
    }
    return;
  }

  const goDirectory = command.match(/^go\s+-C\s+(\S+)\s+test(?:\s|$)/);
  if (goDirectory) {
    const path = normalizeRepoPath(goDirectory[1]);
    if (!isSafeRepoPath(path) || !(await exists(join(root, ...path.split("/"))))) {
      errors.push(issue(
        "CATALOG_CHECK_NOT_FOUND",
        `focused Go check has no working directory: ${command}`,
        manifestPath,
      ));
    }
    return;
  }

  if (/^(go\s+test|node\s+--test)(?:\s|$)/.test(command)) return;
  errors.push(issue(
    "CATALOG_CHECK_UNSUPPORTED",
    `focused check must use a repository pnpm script, go test, or node --test: ${command}`,
    manifestPath,
  ));
}

function describeClaim(claim) {
  const entry = claim.module.public_entry_points?.[0];
  const example = claim.module.preferred_example;
  return `${claim.module.id} (entry ${plainSymbolPath(entry)}, example ${plainSymbolPath(example)})`;
}

function scoreModule(module, query) {
  const intent = normalizedText(query.intent);
  const tokens = tokenize(intent);
  let score = 0;
  const reasons = [];
  const matchedCapabilityIDs = new Set();
  const add = (points, reason) => {
    score += points;
    if (reason && !reasons.includes(reason)) reasons.push(reason);
  };

  if (phraseMatches(intent, module.id)) add(100, `module id ${module.id}`);
  if (query.path && normalizeRepoPath(query.path).startsWith(`${module.path}/`)) {
    add(90, `path ${module.path}`);
  } else if (query.path && normalizeRepoPath(query.path) === module.path) {
    add(90, `path ${module.path}`);
  }

  for (const capability of module.capabilities) {
    if (phraseMatches(intent, capability.id)) {
      add(100, `capability ${capability.id}`);
      matchedCapabilityIDs.add(capability.id);
    }
    const idOverlap = tokenOverlap(tokens, tokenize(capability.id));
    const scopeOverlap = tokenOverlap(tokens, tokenize(capability.scope));
    const overlap = tokenOverlap(tokens, tokenize(`${capability.id} ${capability.scope}`));
    if (idOverlap > 0 || scopeOverlap >= 2) {
      add(overlap * 18, `capability terms for ${capability.id}`);
      matchedCapabilityIDs.add(capability.id);
    }
  }
  for (const alias of module.aliases) {
    if (phraseMatches(intent, alias)) add(75, `alias "${alias}"`);
    const overlap = tokenOverlap(tokens, tokenize(alias));
    if (overlap > 0) add(overlap * 14, `alias terms for "${alias}"`);
  }

  const summaryOverlap = tokenOverlap(tokens, tokenize(module.summary));
  if (summaryOverlap > 0) add(summaryOverlap * 8, "summary terms");
  const pathOverlap = tokenOverlap(tokens, tokenize(module.path));
  if (pathOverlap > 0) add(pathOverlap * 10, "path terms");

  for (const authority of module.authority) {
    const specID = authority.path.match(/V2-\d{3}/i)?.[0];
    if (query.spec && specID?.toLowerCase() === String(query.spec).toLowerCase()) {
      add(85, `specification ${specID.toUpperCase()}`);
    }
  }
  for (const nonOwner of module.does_not_own) {
    if (phraseMatches(intent, nonOwner)) add(-80, `explicit non-ownership "${nonOwner}"`);
  }

  return {
    module,
    score,
    reasons,
    matchedCapabilityIDs: [...matchedCapabilityIDs],
  };
}

function compareCandidates(left, right) {
  return right.score - left.score || left.module.id.localeCompare(right.module.id);
}

function candidateMatchesPathScope(candidate, queryPath) {
  if (!queryPath) return true;
  const normalizedQueryPath = normalizeRepoPath(queryPath);
  const modulePath = normalizeRepoPath(candidate.module.path);
  if (normalizedQueryPath === modulePath
    || normalizedQueryPath.startsWith(`${modulePath}/`)) {
    return true;
  }
  const nonSpecificationReasons = candidate.reasons.filter((reason) =>
    !reason.startsWith("specification "));
  if (nonSpecificationReasons.length === 0) return false;
  const queryRoot = normalizedQueryPath.split("/")[0];
  const moduleRoot = modulePath.split("/")[0];
  return queryRoot === moduleRoot
    || nonSpecificationReasons.some(isDirectMatchReason);
}

function uniqueSymbolPaths(values) {
  const seen = new Set();
  return values.filter((value) => {
    const key = `${normalizeRepoPath(value?.path)}#${value?.symbol ?? ""}`;
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function toContextCandidate(candidate, query) {
  const queryPath = normalizeRepoPath(query.path);
  const pathMatchedCapabilities = queryPath
    ? candidate.module.capabilities.filter((capability) =>
      array(capability.public_entry_points).some((entry) =>
        normalizeRepoPath(entry.path) === queryPath))
    : [];
  const matchedCapabilities = candidate.matchedCapabilityIDs.length > 0
    ? candidate.module.capabilities.filter((capability) =>
      candidate.matchedCapabilityIDs.includes(capability.id))
    : pathMatchedCapabilities.length > 0
      ? pathMatchedCapabilities
      : candidate.module.capabilities;
  const capabilityEntryPoints = uniqueSymbolPaths(
    matchedCapabilities.flatMap((capability) => array(capability.public_entry_points)),
  );
  const pathEntryPoints = queryPath
    ? candidate.module.public_entry_points.filter((entry) =>
      normalizeRepoPath(entry.path) === queryPath)
    : [];
  const publicEntryPoints = capabilityEntryPoints.length > 0
    ? capabilityEntryPoints
    : pathEntryPoints.length > 0
      ? pathEntryPoints
      : candidate.module.public_entry_points;
  const preferredExample = matchedCapabilities
    .map((capability) => capability.preferred_example)
    .find(Boolean)
    ?? candidate.module.preferred_example;
  const capabilityChecks = [
    ...new Set(
      matchedCapabilities.flatMap((capability) => array(capability.focused_checks)),
    ),
  ];
  const capabilityAuthority = [
    ...new Map(
      matchedCapabilities
        .flatMap((capability) => array(capability.authority))
        .map((authority) => [
          `${normalizeRepoPath(authority.path)}#${authority.kind}`,
          authority,
        ]),
    ).values(),
  ];
  return {
    module_id: candidate.module.id,
    path: candidate.module.path,
    owner: candidate.module.owner,
    summary: candidate.module.summary,
    capability_ids: matchedCapabilities.map((capability) => capability.id),
    confidence: candidate.score >= 100 ? "high" : candidate.score >= 40 ? "medium" : "low",
    match_reasons: candidate.reasons.slice(0, 5),
    public_entry_points: publicEntryPoints,
    preferred_example: preferredExample,
    authority: capabilityAuthority.length > 0
      ? capabilityAuthority
      : candidate.module.authority,
    focused_checks: capabilityChecks.length > 0
      ? capabilityChecks
      : candidate.module.focused_checks,
  };
}

function isAmbiguous(scored) {
  if (scored.length < 2) return false;
  const first = scored[0].score;
  const second = scored[1].score;
  return first > 0 && (
    second >= Math.max(40, first * 0.65)
    || (second >= 75 && scored[1].reasons.some(isDirectMatchReason))
  );
}

function isDirectMatchReason(reason) {
  return reason.startsWith("module id ")
    || reason.startsWith("capability ")
      && !reason.startsWith("capability terms ")
    || reason.startsWith("alias \"")
      && !reason.startsWith("alias terms ")
    || reason.startsWith("specification ")
    || reason.startsWith("path ");
}

async function loadGraphEvidence(root, graphPath, repoSha) {
  const normalizedPath = normalizeRepoPath(graphPath);
  if (!isSafeRepoPath(normalizedPath)) return { warning: "stale_graph", modules: [] };
  try {
    const graph = JSON.parse(await readFile(join(root, ...normalizedPath.split("/")), "utf8"));
    if (graph.schema_version !== "repo-context-symbols.v1" || graph.repo_sha !== repoSha) {
      return { warning: "stale_graph", modules: [] };
    }
    if (!graph.modules || typeof graph.modules !== "object" || Array.isArray(graph.modules)) {
      return { warning: "stale_graph", modules: [] };
    }
    const modules = [];
    for (const [moduleID, symbols] of Object.entries(graph.modules)) {
      if (typeof moduleID !== "string" || !Array.isArray(symbols)) {
        return { warning: "stale_graph", modules: [] };
      }
      const validSymbols = [];
      for (const symbol of symbols) {
        const path = normalizeRepoPath(symbol?.path);
        if (
          !isSafeRepoPath(path)
          || !(await exists(join(root, ...path.split("/"))))
          || typeof symbol?.symbol !== "string"
          || symbol.symbol.trim() === ""
          || typeof symbol?.signature !== "string"
          || symbol.signature.trim() === ""
          || !Array.isArray(symbol?.relations)
          || symbol.relations.some((relation) => typeof relation !== "string")
        ) {
          return { warning: "stale_graph", modules: [] };
        }
        validSymbols.push({
          ...symbol,
          path,
        });
      }
      modules.push({
        module_id: moduleID,
        symbols: validSymbols,
      });
    }
    return {
      modules,
    };
  } catch {
    return { warning: "stale_graph", modules: [] };
  }
}

async function validateSymbolPath(root, value, label, manifestPath, errors) {
  if (!value || typeof value !== "object") {
    errors.push(issue("CATALOG_SYMBOL_PATH_MISSING", `${label} must include path and symbol`, manifestPath));
    return;
  }
  requiredString(value.path, `${label}.path`, manifestPath, errors);
  requiredString(value.symbol, `${label}.symbol`, manifestPath, errors);
  const path = normalizeRepoPath(value.path);
  if (!isSafeRepoPath(path)) {
    errors.push(issue("CATALOG_PATH_UNSAFE", `unsafe ${label} path: ${path}`, manifestPath));
    return;
  }
  const absolute = join(root, ...path.split("/"));
  if (!(await exists(absolute))) {
    errors.push(issue("CATALOG_PATH_NOT_FOUND", `${label} path does not exist: ${path}`, manifestPath));
    return;
  }
  if (typeof value.symbol === "string") {
    const content = await readFile(absolute, "utf8");
    if (!content.includes(value.symbol)) {
      errors.push(issue(
        "CATALOG_SYMBOL_NOT_FOUND",
        `${label} symbol ${value.symbol} is not present in ${path}`,
        manifestPath,
      ));
    }
  }
}

function digestModules(modules) {
  const normalized = modules.map(({ manifest_path, ...module }) => ({
    ...module,
    manifest_path,
  }));
  return createHash("sha256").update(stableStringify(normalized)).digest("hex");
}

function stableStringify(value) {
  if (Array.isArray(value)) return `[${value.map(stableStringify).join(",")}]`;
  if (value && typeof value === "object") {
    return `{${Object.keys(value).sort().map((key) => `${JSON.stringify(key)}:${stableStringify(value[key])}`).join(",")}}`;
  }
  return JSON.stringify(value);
}

async function resolveHeadSha(root) {
  const result = await execFileAsync("git", ["-C", root, "rev-parse", "HEAD"], {
    windowsHide: true,
  });
  return result.stdout.trim();
}

function requiredString(value, field, path, errors) {
  if (typeof value !== "string" || value.trim() === "") {
    errors.push(issue("CATALOG_REQUIRED_FIELD", `${field} must be a non-empty string`, path));
  }
}

function requiredEnum(value, allowed, field, path, errors) {
  if (!allowed.has(value)) {
    errors.push(issue(
      "CATALOG_ENUM_INVALID",
      `${field} must be one of ${[...allowed].join(", ")}`,
      path,
    ));
  }
}

function stringArray(value, field, path, errors, options = {}) {
  if (!Array.isArray(value) || value.some((item) => typeof item !== "string" || item.trim() === "")) {
    errors.push(issue("CATALOG_STRING_ARRAY_INVALID", `${field} must be an array of non-empty strings`, path));
  } else if (options.nonEmpty && value.length === 0) {
    errors.push(issue("CATALOG_STRING_ARRAY_EMPTY", `${field} must contain at least one item`, path));
  }
}

function issue(code, message, path) {
  return { code, message, path };
}

function tokenize(value) {
  return [...new Set(
    normalizedText(value).split(/[^a-z0-9]+/).filter((token) => token.length > 1 && !STOP_WORDS.has(token)),
  )];
}

function tokenOverlap(left, right) {
  const rightSet = new Set(right);
  return left.filter((token) => rightSet.has(token)).length;
}

function phraseMatches(intent, phrase) {
  const normalizedPhrase = normalizedText(phrase).replace(/[^a-z0-9]+/g, " ").trim();
  return normalizedPhrase.length > 1 && intent.replace(/[^a-z0-9]+/g, " ").includes(normalizedPhrase);
}

function normalizedText(value) {
  return String(value ?? "").toLowerCase().replaceAll("\\", "/");
}

function normalizeRepoPath(value) {
  return String(value ?? "").replaceAll("\\", "/").replace(/^\.\/+/, "");
}

function isSafeRepoPath(value) {
  if (!value || value.startsWith("/") || /^[A-Za-z]:/.test(value) || value.includes("*")) return false;
  const normalized = normalize(value);
  return normalized !== ".."
    && !normalized.startsWith(`..${sep}`)
    && relative("", normalized) === normalized;
}

function formatSymbolPath(value) {
  if (!value) return "none";
  return `\`${value.path}#${value.symbol}\``;
}

function plainSymbolPath(value) {
  if (!value) return "none";
  return `${value.path}#${value.symbol}`;
}

function formatRoute(route) {
  return `\`${route.role}\` using \`${route.model}\` at \`${route.reasoning_effort}\``;
}

function routeMatches(context, expected) {
  return context.schema_version === "agent-context.v2"
    && (!expected.task_lane || context.task_lane === expected.task_lane)
    && (!expected.risk_level || context.risk_level === expected.risk_level)
    && (!expected.implementation_model
      || context.implementation_route?.model === expected.implementation_model)
    && (!expected.implementation_effort
      || context.implementation_route?.reasoning_effort === expected.implementation_effort)
    && (!expected.review_model
      || context.review_route?.model === expected.review_model)
    && (!expected.review_effort
      || context.review_route?.reasoning_effort === expected.review_effort);
}

function escapeTable(value) {
  return String(value).replaceAll("|", "\\|");
}

function positiveInteger(value, fallback) {
  const parsed = Number.parseInt(String(value), 10);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : fallback;
}

function ratio(numerator, denominator) {
  return denominator === 0 ? 1 : numerator / denominator;
}

function array(value) {
  return Array.isArray(value) ? value : [];
}

async function exists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function readJSON(path) {
  try {
    return JSON.parse(await readFile(path, "utf8"));
  } catch {
    return null;
  }
}
