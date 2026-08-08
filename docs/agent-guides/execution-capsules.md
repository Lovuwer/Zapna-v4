# Execution Capsules

`repo:context` decides whether a full capsule is required.

| Task lane | Capsule |
| --- | --- |
| `trivial` | none |
| `standard` | none |
| `protected` | full `execution-capsule.v2` |
| `release` | full `execution-capsule.v2` |

Protected work includes cataloged capability boundaries, migrations, public
contracts, new shared capabilities, and cross-spec dependencies. Existing v1
capsules remain readable.

## Full Capsule Workflow

1. Generate task context with the current intent, spec, and likely path.
2. Copy its repository SHA, catalog digest, selected modules, and
   `use`/`extend`/`introduce` decisions into the capsule.
3. Run:

   ```text
   pnpm repo:spec-ready <SPEC_ID> --capsule <capsule.json>
   ```

4. Stop on `NOT_READY`; schedule the missing prerequisite under its owner.
5. Implement and run the emitted focused checks.
6. Obtain the emitted independent final-diff review.
7. Report repository completion separately from release or external E2E
   blockers.

Capsules remain bounded to 12 production/test files, one migration, one shared
contract surface, one focused unit gate, and one focused integration gate.

## Verification

Use:

```text
pnpm repo:verify:changed --base <SHA>
```

Implementation owners run edit and focused capsule checks. Batch checks run
once at integration; milestone and provider checks run once at release.

Before repeating an expensive or disconnected command, run:

```text
pnpm repo:evidence-decision --input <decision-input.json>
```

Matching command, relevant source/tests, dependencies, generated artifacts,
migration head, fixtures, worker image, and tools preserve evidence. A
documentation or unrelated source edit does not invalidate matching evidence.

Local resume state remains available through `pnpm repo:run-state`; it is not
release evidence.
