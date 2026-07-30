# V2-068 Current-Head And Migration-Authority Audit Plan

**Goal:** Prove the legal source and migration path before any V2-068
implementation or SQL is written.

**Architecture:** Treat Git ancestry and every authoritative database/release
ledger as separate facts. Local absence is not proof of non-application.
Produce one immutable audit decision and block on ambiguity.

## Read-only audit commands

Run and record exact output/exit code:

```powershell
git status --short
git rev-parse HEAD
git worktree list --porcelain
git branch -avv
git merge-base main codex/v2-068-integration
git log --oneline main..codex/v2-068-integration
git diff --name-status main...codex/v2-068-integration
git for-each-ref --format='%(refname)'
```

Enumerate migration names through every ref with `git ls-tree`, then every
worktree with read-only filesystem listing. Query the accepted release
manifest, shared/persistent/deployable environment Goose ledgers, and migration
evidence store through the V2-004 authority workflow. Never infer application
state from a disposable test database.

## Questions that require explicit answers

1. Is `202607200068` in accepted trunk or any release candidate?
2. Was it applied to any persistent, shared, staging, preview, or deployable
   database?
3. Are its exact bytes/hash recorded by any authoritative ledger?
4. Are V2-004 dedicated migration authority Plans 08/09 implemented, verified,
   reviewed, merged, and recorded by the dependency owner?
5. Has the V2-068 owner explicitly accepted the current spec's all-tenant
   account-coverage proposal and exact source hash?
6. Does `202607300068` collide in any accepted reservation/ref/worktree?
7. Which reviewed stale artifacts remain semantically compatible with current
   V2-024/V2-025/V2-039 and which are rejected?

## Decision matrix

- If `202607200068` is accepted or applied anywhere authoritative, its bytes
  are immutable. Use only the new forward migration and include an
  environment-specific reconciliation/forward-repair plan before deploy.
- If it is conclusively absent/unapplied, still prefer the new focused forward
  migration on current main; do not resurrect the full stale branch migration.
- If application state is unknown, block deployment and application to every
  persistent/shared/deployable database. Source development may continue only
  with the newly reserved forward-only migration, disposable databases, and
  an explicit release blocker; neither `IF NOT EXISTS` nor an editable old
  migration resolves the environment reconciliation requirement.
- If V2-004 authority or explicit V2-068 owner acceptance is missing, Plan 02
  is blocked.

## Audit artifact

Record a secret-safe candidate-addressed JSON artifact under the established
V2-068 production-readiness evidence convention with:

- schema version;
- audit timestamp;
- accepted-main/base/stale-branch full SHAs;
- all three spec hashes;
- old/new migration names and exact source hash when present;
- ref/worktree collision result;
- authoritative environment categories checked, never URLs/names/secrets;
- `old_migration_state` as `absent`, `applied`, or `unknown`;
- V2-004 authority decision/reference;
- V2-068 owner-acceptance decision/reference;
- selected path and blocker list;
- commands, exit codes, and artifact hashes.

`unknown` is always blocking for deployment. It does not block bounded source
development of the newly reserved forward-only migration when the audit
records the external release blocker and the migration is valid for both old
states. Review the artifact independently before Plan 02. This plan writes no
migration or production code.
