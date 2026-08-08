# Zapna Module Discovery Playbook

## What you need to do

After this change is merged, agents started inside the Zapna repository receive
the discovery instruction from `AGENTS.md` and can load the repository
`zapna-module-discovery` skill.

You do not need to change a product specification merely to use discovery.
Change `docs/specs/` only when product behavior or requirements change. Root
`specs/` remains legacy and must not be used as current authority.

## Simplest owner prompt

For an implementation task, this is enough:

```text
Use $zapna-module-discovery before editing.

Implement: <task description>
Current spec: <V2-NNN, if known>
Likely path: <repository path, if known>

Reuse or extend the existing capability owner. Introduce a new module only
when repo:context returns no match and current code cannot be extended.
State your use, extend, or introduce decision before implementation.
```

For review work:

```text
Use $zapna-module-discovery before reviewing this change.
Verify that the implementation reuses the cataloged capability owner and its
public entry point. Report an unjustified parallel implementation as a finding.
```

The spec and path hints are optional. The task description is required.

## Coordinator workflow

When you or a coordinator prepares a spawned agent task:

1. Run discovery from the repository root:

   ```text
   pnpm repo:context --intent "<task description>" --format markdown
   ```

2. Add `--spec V2-NNN` and `--path <repository-path>` when known.
3. Paste the returned Markdown into the spawned task without rewriting it.
4. Require one module decision for every affected capability.
5. Use `execution-capsule.v2` for cataloged capability work so discovery
   measurements accumulate.

Use this task shape:

```text
Goal:
<the requested outcome>

Context:
<paste the complete repo:context Markdown result>

Constraints:
- docs/specs/ is the current product authority.
- Root specs/ is legacy and excluded.
- Read full source only after selecting a candidate.
- Do not create a parallel client, adapter, route stack, database boundary,
  provider integration, or shared workflow.

Done-when:
<behavioral acceptance criteria and focused checks>

Module decision:
Declare use, extend, or introduce with the capability ID, module ID, and
rationale before editing.
```

## Interpreting the result

### `use`

Choose `use` when the supported public entry point already provides the needed
behavior. Do not add another facade or adapter merely to rename it.

### `extend`

Choose `extend` when the capability exists but needs additional behavior.
Make the change inside the cataloged owner and update its supported entry point
only when the public reuse surface changes.

### `introduce`

Choose `introduce` only when discovery returns `no_match`, current
`docs/specs/` supports the new boundary, and no existing module can reasonably
own it. Record that reasoning in `execution-capsule.v2` and add a manifest for
the new first-class capability boundary.

### `ambiguous_ownership`

Do not let the spawned agent guess. Compare the returned scopes, authorities,
entry points, and examples. Resolve which module owns each part of the task,
then dispatch with the selected module IDs.

### `stale_graph`

Continue with the manifest candidates. This warning means optional graph
enrichment was omitted; it does not make the catalog stale. Never paste old
graph relationships as current evidence.

## When to use discovery

Always use it before implementation or review involving:

- generated API clients or API contracts;
- tenant/outlet or database access;
- HTTP route registration and transport boundaries;
- catalog import, validation, approval, or publishing;
- upload and storage handling;
- Razorpay payments;
- request idempotency;
- OTP notifications; or
- PII scrubbing and operational logging.

It is also appropriate whenever an agent is unsure whether a shared module
already exists. It is unnecessary for isolated prose edits that cannot alter a
capability boundary.

## What maintainers update

Ordinary internal code changes require no manifest edit. Update a manifest only
when one of these durable facts changes:

- capability ownership or scope;
- a supported public entry point;
- the preferred example;
- current authority; or
- the focused verification command.

After a manifest change, run:

```text
pnpm repo:catalog:generate
pnpm repo:catalog:validate --report json
pnpm repo:context:eval
```

Do not manually edit `docs/generated/module-catalog.md`.

## Rollout rule

Manifest validity, conflicting ownership declarations, catalog drift, and the
retrieval evaluation are blocking checks. Detection of uncataloged parallel
implementations remains advisory until at least 25 real V2 discovery capsules
meet the recorded promotion thresholds.
