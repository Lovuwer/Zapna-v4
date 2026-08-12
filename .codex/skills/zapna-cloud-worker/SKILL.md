---
name: zapna-cloud-worker
description: Run Zapna builds, tests, Docker workflows, and durable verification jobs on cached GCP workers without making fragile SSH sessions carry long-running commands.
---

# Zapna Cloud Worker

Use the local computer for source inspection/editing, Git, and GCP
orchestration. Run builds, tests, Docker, migrations, scanners, provider smoke,
and E2E workflows on the assigned worker.

## Execution-wave ownership

One root coordinator is the **execution-wave owner** for worker lifecycle.
Capsule agents must not start or stop the worker. The wave owner starts it
once and keeps it warm across useful implementation, review, and candidate
rebinding work. Stop it only when the goal is green, the user explicitly asks,
a safety incident requires it, or an extended idle period is genuinely unusable.
Record the lifecycle decision and its reason. A capsule report records its job
IDs; it does not prove `TERMINATED`.

The default worker remains:

- Project: `project-af259118-12be-4c1f-ad9`
- Zone: `asia-south1-a`
- Instance: `zapna-v2-029-test`
- Durable job root: `/var/tmp/zapna-worker-jobs`

Use the repository-owned
`.codex/skills/zapna-cloud-worker/scripts/worker.ps1`.

## Durable jobs

Long commands must be submitted as durable jobs:

```powershell
$worker = ".codex/skills/zapna-cloud-worker/scripts/worker.ps1"

& $worker submit `
  -RemoteCommand "node --test tools/execution-capsules/src/*.test.mjs" `
  -TreeSha (git rev-parse HEAD) `
  -WorkerImage "zapna-fast-worker@sha256:..." `
  -FixtureDigest "none"

& $worker job-status -JobId "job-..."
& $worker job-logs -JobId "job-..." -Lines 200
& $worker job-wait -JobId "job-..." -TimeoutSeconds 900
```

Submission writes a mode-0600 command file, returns immediately, and runs the
command independently of the IAP SSH session. Completion produces
`receipt.json` containing the tree SHA, command digest, worker image, fixture
digest, timestamps, duration, exit code, status, detected test counts, and
stdout/stderr hashes. Test counts are `null` when the command emits no supported
TAP or verbose Go summary. Raw command text is not copied into the receipt.

Use `run` only for short diagnostics or job submission/inspection. Do not
carry a build, migration, Docker stack, scanner, or test suite in a foreground
SSH session.

## Worker lanes

Until a second VM is provisioned, use two logical queues on the fixed worker:

- `fast`: format, compile, focused unit tests, lint, typecheck and generation;
- `integration`: PostgreSQL, Docker, migrations, security, provider and E2E.

Fast jobs may overlap only when independent. Integration jobs sharing ports,
containers, volumes, databases, fixtures, provider accounts, or evidence
directories remain serialized. When a second worker becomes available, move
the queues to separate instances without changing the job receipt interface.

## Source and cache rules

- Reuse source snapshots only when tree SHA or a complete source manifest
  matches.
- Cache snapshots by tree SHA instead of copying the repository for each
  command.
- Keep pnpm, Go, scanner, package, compiler and BuildKit caches warm.
- Inspect/bootstrap BuildKit once per worker boot, not per capsule.
- Never relabel or rewrite a receipt. Reuse it directly when tree SHA, command
  digest, worker image and fixture digest all match. When only unrelated files
  or history changed, use `repo:evidence-decision` to prove equivalence from
  relevant source, test, dependency, generated, migration, fixture and
  toolchain hashes; retain the original receipt and record the new evidence
  key. Rerun when equivalence cannot be proven.
- Never put secrets in commands, receipts, filenames or logs.

## Verification tiers

- During edits: focused format/compile/unit checks with normal caches.
- At capsule completion: one focused unit gate and one focused integration
  gate.
- At integration batch: full migration, security, OpenAPI/generated-client
  and combined-package gates once.
- At milestone/release: full Docker, provider smoke, browser walkthrough and
  production-readiness evidence once.

Reviewers reuse receipts and run only focused reproducers for confirmed
material findings. A docs-only change does not invalidate a PostgreSQL receipt
when none of its keyed inputs changed.

## Lifecycle

The execution-wave owner uses:

```powershell
& $worker status
& $worker start
& $worker stop
```

Do not prune caches, delete the VM/disk, or delete another capsule's job
directory. Do not stop merely because one capsule completes, a review is
pending, or a candidate needs rebinding. When the current task owns the entire
execution wave, stop only for a green goal, explicit user request, safety
incident, or genuinely extended unusable idle; record which reason applied.
