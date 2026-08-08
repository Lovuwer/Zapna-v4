---
name: zapna-module-discovery
description: Find the existing Zapna module that owns a capability before implementation or review work is dispatched. Use for repository tasks that may add or change API clients, contracts, tenant database access, HTTP routes, catalog imports, uploads, payments, idempotency, OTP notifications, or PII handling.
---

# Zapna Module Discovery

Use the repository-owned catalog to give an agent the relevant supported entry
points, one preferred example, current authority, and focused checks without
making it rediscover the repository.

## Discover the owner

From the repository root, run:

```text
pnpm repo:context --intent "<task description>" --format markdown
```

Add `--spec V2-NNN` when the current specification is known and
`--path <repository-path>` when the likely change location is known. Keep the
default 1,200-token budget unless the task needs a smaller bundle.

Treat the result as a map, then read full source only for the selected
candidate. A `stale_graph` warning means graph enrichment was omitted; the
manifest result is still usable. Never treat stale graph evidence as current.

## Resolve the decision

Declare exactly one action for each affected capability:

- `use`: call the supported entry point without changing the owner.
- `extend`: add behavior inside the existing owner.
- `introduce`: create a genuinely new capability boundary because no current
  owner can be extended; record the reason.

If the result contains `ambiguous_ownership`, inspect the returned authorities
and entry points and resolve the boundary before dispatch. If it contains
`no_match`, search current `docs/specs/` and current code before choosing
`introduce`. Never use root `specs/` as current authority.

## Prepare the agent task

Embed the Markdown context unchanged in a task structured as:

```text
Goal:
Context:
Constraints:
Done-when:
Module decision: use | extend | introduce
```

For an `execution-capsule.v2`, copy the context repository SHA, catalog digest,
intent, selected module IDs, module decisions, and discovery counters into the
capsule. `repo:spec-ready` rejects stale catalog or repository context.
