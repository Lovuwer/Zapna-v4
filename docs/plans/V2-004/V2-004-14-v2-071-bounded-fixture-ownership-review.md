# V2-071 Bounded Migration Fixture Ownership Plan

> **Owner/reviewer mode:** V2-071 owner only. Use `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, `golang-database`,
> `golang-testing`, `golang-security`, `zapna-with-tenant`,
> `verification-before-completion`, `requesting-code-review`, and an
> independent read-only Luna `xhigh` reviewer. All tests/diagnostics run on
> `zapna-cloud-worker`.

**Goal:** Make V2-071—not retroactive Plan 08 prose—repair, own, and review its
private baseline-plus-V2-071 exact-head fixture.

**Architecture:** Keep the fixture private in `store_integration_test.go`:
explicit 39-file manifest, literal `UpTo(...,39)`, exact rollback boundary, no
V2-012/V2-068. Replace its unsafe schema-only allocation because baseline
migrations execute explicitly qualified `public.*` DDL. Use the existing
authority-test cluster seam to create a cryptographically unique disposable
database, a distinct NOBYPASS fixture owner, and a NOBYPASS non-owner runtime;
run the entire manifest in that database's `public`, then drop the database and
both roles.

---

## Exact Files

Decision records:

- `docs/plans/V2-071/V2-071-03-schema-and-store.md`
- `docs/plans/V2-071/V2-071-04-schema-and-store-review.md`

Required source repair:

- `services/core/internal/fulfilmentwindows/store_integration_test.go`

No migration, production store, policy fixture, orderroot, Plan 08/spec,
evidence, allocator, AST gate, OpenAPI, SQLC, generated client, or runtime file
may change.

## Task 1: Review the existing fixture as V2-071 owner

- [ ] Create the Plan 10 V2-071 worktree from the fixed base; verify exact
  HEAD/branch and clean status.
- [ ] Read V2-071 spec, Plans 00/03/04, V2-004 Plans 08/10/14, the exact
  source diff, and Plan 11's AST expectations.
- [ ] Confirm the manifest:
  - has exactly 39 explicit entries;
  - ends at `00039_v2_071_fulfilment_windows.sql`;
  - contains the accepted 38-file baseline through `202607190050`;
  - excludes V2-012, V2-068, repository-head discovery, and future migrations.
- [ ] Record the confirmed P1: schema-only isolation is invalid because the
  baseline contains explicitly qualified `public.*` DDL.
- [ ] Replace only that allocation/cleanup seam:
  - consume only `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`;
  - require and attest the three fixed NOLOGIN/NOBYPASS prerequisite groups
    provisioned once by the Plan 10 coordinator; do not mutate or drop them;
  - create a cryptographically unique database plus distinct fixture-owner and
    runtime logins, all role attributes NOBYPASS/non-superuser/no-create-role/
    no-create-database;
  - run all 39 staged migrations against that database's `public` as the
    fixture owner;
  - grant the runtime only the exact schema/relation privileges required by the
    two existing tests;
  - assert distinct sessions, no direct/transitive membership or `SET ROLE`
    path to owner/migrator/superuser/BYPASS roles, no schema `CREATE`, and exact
    effective relation privileges;
  - add `TestV2071FixtureRejectsRuntimeSetRoleReachability`, which injects a
    direct `WITH SET TRUE` path in its isolated allocation and proves the
    opener rejects it before returning a runtime pool;
  - close connections, force-drop that database, and drop only its two unique
    roles in cleanup.
- [ ] Preserve literal 39, the deliberate wrong-boundary 38 assertion, exact
  rollback behavior, RLS enabled/forced, and all cross-tenant/store/outlet
  assertions.

## Task 2: Run the exact V2-071 focused command

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/fulfilmentwindows -run '^(TestV2071MigrationUpDownUpAndTenantIsolation|TestV2071MigrationFixtureIsBounded|TestV2071FixtureRejectsRuntimeSetRoleReachability)$' -count=1"
```

- [ ] Expected: all three pass, zero fail, zero skip.
- [ ] Do not run V2-071 package-wide/race/orderroot/full repository tests for
  this ownership decision.
- [ ] Repair only the confirmed isolation defect in the one allowed source
  file. Any additional source path requires a new owner/coordinator decision.

## Task 3: Record owner and review decisions

- [ ] Amend Plan 03's Exact Files/fixture section to state that V2-071 owns the
  private bounded fixture already present in
  `store_integration_test.go`; it is not V2-004 production authority.
- [ ] Amend Plan 04 to record:
  - reviewed base SHA and the exact source-repair commit SHA;
  - exact focused command, exit, and result;
  - reviewer model role `GPT-5.6 Luna`, effort `xhigh`, read-only;
  - findings/resolutions;
  - `slice_scope_verdict`;
  - `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Explicitly forbid restoring full-head `goose.Up`, V2-012/V2-068
  inclusion, variable head, a caller-supplied/shared database, schema-only
  isolation, or allocator widening.
- [ ] Do not call the path approved merely because Plan 08 says so.

## Task 4: Commit and hand off

- [ ] Run `gofmt` remotely only if the Go file changed; run
  `git diff --check`.
- [ ] First commit only the repaired test file:
  `test(v2-071): isolate bounded migration fixture`.
- [ ] Verify and review that immutable source commit. Then commit only the two
  owner plans, which cite the source commit:
  `docs(v2-071): own bounded migration fixture`.
- [ ] Hand both the source-repair SHA and the later owner-decision SHA plus the
  verdict to Plan 15. The plan never attempts to embed its own resulting SHA.

## Acceptance Criteria

- [ ] V2-071 owns the fixture through its Plan 03/04 decision.
- [ ] The two existing tests and hostile membership test pass unskipped on
  PostgreSQL.
- [ ] Fixture cannot discover V2-012, V2-068, or future migrations.
- [ ] All DDL is contained in one disposable database and cleanup removes that
  database and its two roles.
- [ ] No production behavior/authority or unrelated path changes.
- [ ] Scoped approval is explicit; production remains blocked.
