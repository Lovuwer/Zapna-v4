# Agent Context and Capability Reuse

## Purpose

Zapna agents must discover existing capability owners before creating or
extending shared clients, routes, storage adapters, database access, or domain
workflows. The repository provides a small task-specific context bundle instead
of loading a complete architecture manual into every agent run.

The design follows the compact-map and progressive-retrieval patterns described
in [OpenAI's harness engineering
guide](https://openai.com/index/harness-engineering/) and [Aider's repository
map](https://aider.chat/docs/repomap.html). The catalog stays repository-owned
and deterministic; no hosted memory service is an authority.

## Authority

Authority is resolved in this order:

1. Current product specifications under `docs/specs/`.
2. Accepted current architecture and implementation plans.
3. Checked-in `module.manifest.json` files.
4. Current code, route registries, schemas, and generated artifacts.
5. Code-graph evidence bound to the current Git SHA.

Root `specs/` is legacy reference material. It is not current implementation
authority and must never appear in an agent-context result.

The legacy V2-001 specification remains untouched. Its implemented layout,
ownership, affected-change, client-generation, and gate machinery is reused as
the substrate for this system.

## Capability Ownership

A module manifest records only durable public facts:

- the capability boundary and owner;
- searchable aliases and explicit non-ownership;
- supported entry points and one preferred example;
- current authority references; and
- focused verification commands.

An exclusive capability has one owner. Shared capabilities require distinct
scopes. Ambiguous ownership is reported and remains advisory; tooling must not
guess an owner.

Call relationships, internal dependencies, and symbol neighborhoods are
derived evidence. They are not duplicated in manifests.

## Task Context

`pnpm repo:context --intent "<task>" --mode plan|implement|review` returns at
most three candidate modules, their match reasons, entry points, example,
authority, and focused checks. `agent-context.v2` also returns a deterministic
task lane, risk reasons, proportional capsule requirement, model route,
conditional skills, and call envelope. The default Markdown bundle is limited
to 1,200 approximate tokens. Explicit v1 output remains available during
migration.

Model and effort selection is owned by
`tools/repo-layout/config/agent-routing.v1.json`; guides and prompts do not
maintain another routing table. Ambiguity selects the safer lane. Luna routes
are evidence-only and read-only.

Graph signatures are included only when a `repo-context-symbols.v1` snapshot
matches the current Git SHA. Missing, invalid, or stale graph evidence is
omitted and reported as `stale_graph`.

Every protected capability task records one decision:

- `use`: consume the existing public boundary;
- `extend`: change the existing owner; or
- `introduce`: create a new owner with a concrete rationale.

Trivial and standard work does not require a full capsule. Protected capability
boundaries, migrations, public contracts, cross-spec dependencies, and release
work require `execution-capsule.v2`.

The operator-facing prompts and dispatch workflow are documented in
[`docs/agent-guides/module-discovery-playbook.md`](../agent-guides/module-discovery-playbook.md).

## Enforcement

Catalog structure, conflicting manifest claims, and generated documentation
drift are blocking repository checks. Detectors for uncataloged parallel
implementations remain advisory until their capability-specific evaluation
reaches the committed thresholds and at least 25 advisory capsules complete
without a material false block.

Blocking is promoted per capability, never globally. Uncatalogued and unresolved
capabilities remain advisory.

Model routing is also advisory until the capped replay corpus and at least 25
real task records meet the promotion thresholds. Routing records use
`agent-routing-evidence.v1`; repository code validates call limits but cannot
read live weekly allowance.
