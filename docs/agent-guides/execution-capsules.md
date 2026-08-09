# Execution Capsules

`repo:context` decides whether a full capsule is required.
It also decides whether a candidate-bound integration journey is required;
journeys and capsules are independent controls.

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

## Vertical Journeys

For cross-module work, use the journey commands emitted by `repo:context`:

```text
pnpm repo:journey:start --definition <definition> --journey <id> \
  --fixture <safe-ref> --reset-state <state>
pnpm repo:journey:record --journey <id> <stage-or-rebind-options>
pnpm repo:journey:status --journey <id>
pnpm repo:journey:check --journey <id> --claim vertical_slice_green
pnpm repo:journey:check --journey <id> --claim vertical_slice_green \
  --write-receipt docs/agent-evidence/integration-journeys/<id>.json
```

Record candidate preflight from a sanitized JSON object containing
`artifact_digest`, `generated_client_digest`, `migration_head`,
`configuration_digest`, `tls_endpoint`, `tls_valid_until`,
`supervisor_health`, and `evidence`:

```text
pnpm repo:journey:record --journey <id> --preflight <safe-json>
pnpm repo:journey:record --journey <id> --stage <stage> --pass \
  --identifiers <allowlisted-key=value,...> --evidence <safe-ref,...>
pnpm repo:journey:record --journey <id> --stage <stage> --progress \
  --evidence <new-safe-ref,...>
pnpm repo:journey:record --journey <id> --stage <stage> --block \
  --failure-class <class> --expected <safe-text> --observed <safe-text> \
  --owner <module> --repair <bounded-action> --evidence <safe-ref,...>
pnpm repo:journey:record --journey <id> --rebind-candidate <SHA> \
  --regression <safe-ref> --checkpoint-evidence <safe-ref>
pnpm repo:journey:record --journey <id> --authority-gap <missing-rule> \
  --authority-owner <current-owner>
```

Preflight is immutable for a candidate. A repair rebind archives completed
stage evidence against its original SHA, clears the active completed prefix,
and requires the new candidate to replay every ordered stage. Explicit
identifier bindings in the journey definition must remain equal across their
producer and consumer stages; unrelated executions cannot form one green
receipt.

Every edge has a fixed execution budget: two repair attempts, one reset per
attempt, 45 minutes without genuinely new evidence, and 90 minutes total.
Repeating the same failure fingerprint twice stops the journey immediately.
Infrastructure repetition becomes `INFRA_BLOCKED`; unavailable external
dependencies become `EXTERNAL_BLOCKED`; missing product authority becomes
`AUTHORITY_GAP`; other exhausted edges become `STALLED`. These statuses block
implementation through `repo:context`. Starting another plan, repeating the
same command, or silently creating another repair batch does not reset them.

Runtime progress is local. A merge gate trusts only a sanitized green receipt
bound to the exact candidate; later product, configuration, migration, or
generated-client changes invalidate it.
