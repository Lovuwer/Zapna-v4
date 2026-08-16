---
name: zapna-vertical-integration
description: Prove Zapna workflows as candidate-bound vertical slices across current specifications and capability owners. Use when work crosses two or more modules or specs, changes route/client/worker/auth/database composition, repairs an integration seam, uses a retained or remote host, exercises a critical end-to-end journey, or claims milestone, system, or release completion.
---

# Zapna Vertical Integration

Prove composition separately from component correctness. Do not infer a
working system from individually passing modules.

## Establish the journey

1. Run `pnpm repo:context` for the full journey and follow its authorities,
   module decisions, required skills, checks, capsule requirement, and agent
   envelope.
2. Use only current specifications under `docs/specs/`; root `specs/` remains
   legacy. Load accepted plans and public entry points named by the task brief.
3. Bind the journey to an exact base/head SHA, computed deployable-runtime
   input digest, built artifact, generated client, migration head,
   configuration, fixture, entry condition, and observable terminal condition.
   A repository commit is provenance; it is not by itself the candidate.
4. Read [the integration contract template](references/integration-contract-template.md)
   and create or validate the smallest task-local contract that covers every
   boundary in the journey.
5. When `repo:context` emits `journey_requirement: required`, do not implement
   or review until the journey exists. Use:

   ```text
   pnpm repo:journey:start --definition <definition> --journey <id> \
     --fixture <safe-ref> --reset-state <state>
   pnpm repo:journey:status --journey <id>
   ```

Do not create a new repository plan by default. Reuse an accepted matrix when
one exists; otherwise keep the task-local contract in execution evidence until
a missing product acceptance rule genuinely requires an authorized current-spec
amendment. Never paste skill invocation instructions into product specs:
`repo:context` owns skill routing.

Do not introduce a new product owner or alternate transport merely to close a
gap. Record a missing edge as `BLOCKED_EDGE` and route it to the current owner.

## Prove every boundary

For each edge, record:

```text
producer output
  -> transport, transformation, and guard
  -> consumer input and state precondition
```

Include the exact identifier, state, route or operation, capability, target,
session/device/step-up proof where applicable, expected version, idempotency
scope, success result, stable failure, fixture, and probe.

Treat similar names, chronological proximity, component tests, and a running
process as insufficient evidence. Distinguish mapping-run IDs from profile
IDs, request acceptance from durable completion, and a published write from a
read that confirms the customer-visible result.

For stages with ordered checks, bind every check to its artifact, exact
identifiers, evidence, and next command:

```text
pnpm repo:journey:record --journey <id> --stage <stage> \
  --check <check> --check-pass --identifiers <allowlisted-key=value,...> \
  --evidence <safe-ref,...> --resume-command <exact-next-command>
```

Resume at the first incomplete check. Do not replay a proved check merely to
rediscover its output.

## Preflight the candidate

Before the expensive journey, verify:

- repository and source snapshot SHA;
- built artifact and generated-client digest;
- migration head and database authority;
- configuration and feature-flag digest;
- certificate validity and endpoint identity;
- fixture version and reset state;
- supervisor, child-process, dependency, and health status.

Classify a mismatch as infrastructure, fixture, contract, product, or evidence
failure. A retained host is not healthy merely because its wrapper process is
running.

## Execute in layers

Run the cheapest discriminating checks first:

1. Registry, schema, generated-client, configuration, and contract parity.
2. Boundary tests between adjacent owners, including unhappy paths.
3. One real critical journey through the candidate and its real deployment
   dependencies.

Keep the full journey continuous. Preserve safe checkpoints, correlation IDs,
and stage results. Do not start a broad planning or review loop between stages.

When the journey fails:

1. Stop at the first broken edge.
2. Record the blocked stage with `pnpm repo:journey:record`; capture expected
   and observed values without secrets or PII.
3. Prove the owning module and failure class.
4. Repair only the bounded seam through its owner.
5. Add a regression test at the lowest layer that can reproduce the defect.
6. Rebuild one deployable candidate per runtime repair batch, rebind it with the regression and
   checkpoint evidence, rerun candidate preflight, then replay the ordered
   journey from its first stage. Prior stage evidence remains archived against
   its original SHA and never counts toward a green verdict for the new
   candidate.

## Classify descendants and enforce the edge budget

Repository descendants are classified mechanically:

- `runtime_affecting`: product source, current specifications, migrations,
  generated clients, dependencies, and deploy configuration;
- `verification_only`: tests, fixtures, diagnostics, repository tooling,
  agent profiles, and skills;
- `evidence_only`: progress, sanitized receipts, research, and documentation.

Verification/evidence descendants remain bound only when the computed
deployable-runtime digest is byte-identical. They never make changed runtime
code current. Dirty runtime paths invalidate journey start and record commands;
use a clean source snapshot or disposable worktree for candidate proof.

Each distinct failure fingerprint receives two runtime repair attempts. A
different independently evidenced seam at the same broad stage has its own
bounded counter. Every attempt receives one reset; the active edge still has 45
minutes without new evidence and 90 minutes total. Record legitimate progress
with:

```text
pnpm repo:journey:record --journey <id> --stage <stage> --progress \
  --evidence <new-safe-ref,...>
```

Repeated evidence does not extend the timer. The second occurrence of the same
failure fingerprint stops the journey. A repeated infrastructure failure is
`INFRA_BLOCKED`; an unavailable dependency is `EXTERNAL_BLOCKED`; missing
product authority is `AUTHORITY_GAP`; exhausted time or repair attempts are
`STALLED`.

A fixture, verification/evidence harness, or explicitly control-only
infrastructure stop may continue autonomously only when tooling proves the
deployable-runtime digest is unchanged, the recorded product-state/identifier
checkpoint digest matches a fresh durable readback, and no runtime path changed.
Free-form state assertions are not sufficient. Use the separately
capped `--continue-verification` operation and retain the original failure
ledger. Product, contract, authority, unsafe ambiguity, and external stops do
not qualify. Otherwise preserve the stopped result and work only on an
independent task until intervention changes the condition.

## Issue a precise verdict

- `COMPONENT_COMPLETE`: local owner checks pass; composition is unproven.
- `INTEGRATION_READY`: every matrix edge and candidate preflight resolves.
- `VERTICAL_SLICE_GREEN`: the exact candidate completes the real terminal
  condition with stage evidence.
- `RELEASE_READY`: independent release gates pass and the human release owner
  approves. An agent never self-assigns this verdict.
- `BLOCKED_EDGE`: name the first unresolved producer-to-consumer edge, owner,
  evidence, and narrow next action.

Only `pnpm repo:journey:check --claim vertical_slice_green` may issue
`VERTICAL_SLICE_GREEN`. A broad review before that verdict must refuse the task;
only an explicitly bounded high-risk first-edge review may run earlier.

Report:

```text
Journey:
Candidate:
Status:
First broken edge:
Stage evidence:
Regression added:
Remaining release gates:
```

An integration implementer may own harness and composition glue but may not
weaken tenant, auth, payment, privacy, persistence, or domain-owner contracts.
Use the independent review route emitted by `repo:context`; never approve your
own integration work.
