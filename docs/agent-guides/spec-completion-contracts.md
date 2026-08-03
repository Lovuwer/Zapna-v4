# Spec Completion Contracts

Spec Completion Contracts are Zapna's durable implementation memory. Future
agents read one small packet before code discovery instead of reconstructing
accepted interfaces, authority rules, SHAs, tests, and blockers from chat,
branches, and evidence prose.

## Files And Lifecycle

Each execution capsule emits:

```text
docs/specs/_completion/fragments/<SPEC_ID>/<CAPSULE_ID>.json
```

The spec integration owner aggregates sorted fragments into:

```text
docs/specs/_completion/contracts/<SPEC_ID>.json
```

and registers the contract path/hash in:

```text
docs/specs/_completion/registry.json
```

These paths are contract-only until an enabling implementation plan reserves
them. This specification package provides schemas/examples, not generated
completion claims for unfinished work.

### Existing Accepted Specifications

Do not replay history. For a specification accepted before this workflow, the
first owning integration/coordinator capsule may publish one bootstrap contract
from its accepted source head, current public symbols, existing test receipts,
and independent-review evidence. Historical per-capsule fragments are not
required. Do not rerun implementation, tests, or reviews solely to populate the
contract. Missing evidence is recorded accurately; it does not turn accepted
source back into unfinished code or block unrelated ready work.

## Minimal Useful Content

A fragment records only the capsule's:

- spec/capsule ID, authority, base/head SHA, capsule hash, and owned paths;
- changed/public routes, commands, interfaces, facts, fixtures, problem codes,
  migrations, and generated outputs;
- dependency heads and ancestry result;
- edit/capsule gate results and machine receipt references;
- independent reviewer identity/model/effort/verdict/head;
- exact blockers and completion state.

The aggregate adds the canonical spec hash, sorted source fragments, all capsule
heads, authority map, published contracts, gate counts, evidence decisions,
remaining blockers, and final repository state.

Do not copy implementation prose, raw logs, secrets, PII, or entire test
ledgers. Paths, symbols, hashes, status, and concise consumer notes are enough.

## Context Workflow

The future command is:

```text
pnpm repo:spec-context --spec V2-NNN --strict --json
```

It is **CONTRACT_ONLY / NOT_IMPLEMENTED** until its own ready capsule lands.
Until then:

1. read the dependency contract from the registry;
2. validate it against the schema;
3. recompute its content hash;
4. prove every dependency head is an ancestor of the working head;
5. use `published_contracts.location`/`symbol` with codebase-memory
   `get_code_snippet`/`trace_path` for targeted discovery; and
6. inspect broader code only when the contract is missing, stale, or the task
   changes that authority.

This direct-JSON fallback is the same deterministic context packet, not a reason
to rediscover the whole spec.

## Determinism And Hashing

- Sort fragment paths, capsules, dependencies, published contracts, authorities,
  blockers, and receipt references by their stable IDs/paths.
- Canonicalize JSON with UTF-8, LF, sorted object keys, and no insignificant
  whitespace.
- Compute `contract_sha256` over the canonical object with
  `contract_sha256` and `generated_at` omitted.
- `generated_at` is optional metadata and never changes the content identity.
- Reject duplicate IDs, unknown states, missing source files, hash mismatch,
  non-ancestor dependency heads, self-referential hashes, and a
  `REPO_COMPLETE` state with pending capsule/batch gates.

## Regeneration And Evidence Reuse

Regenerate when behavior, a published/shared contract, authority, dependency
head, capsule ownership, gate command, migration, generated artifact, fixture,
or evidence input changes.

Documentation-only edits, review prose, unrelated files, commit messages, or a
new commit with identical relevant hashes do not invalidate receipts. Use
`repo:evidence-decision` and retain the original receipt reference.

The completion contract never grants production readiness. Valid states are:

- `PLAN_ONLY`
- `IN_PROGRESS`
- `REPO_COMPLETE`
- `RELEASE_BLOCKED`
- `EXTERNAL_E2E_BLOCKED`

Missing staging/rollback/telemetry or provider evidence may change the last
state without reopening repository-complete source.

## Completion Rule

A spec cannot be reported `REPO_COMPLETE` until:

- every required capsule is review-clean and represented by a valid fragment;
- its required edit/capsule/batch gates pass or have valid reused evidence;
- published contracts and dependency heads are complete;
- the aggregate hash and registry entry validate; and
- unresolved items are correctly classified as release/external blockers rather
  than hidden source work.
