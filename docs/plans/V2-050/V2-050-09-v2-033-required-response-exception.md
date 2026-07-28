# V2-050 V2-033 Required-Response Exception Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the one named, non-emergency V2-050 classifier exception that permits V2-033 to publish server-owned `import_kind` as an atomic required closed-enum response addition while proving supported old clients still parse every affected storefront response.

**Architecture:** V2-050 remains the only API compatibility authority. The ordinary rule that a new required response member is breaking remains unchanged; a bounded synthetic pre-change OpenAPI fixture supplies comparison authority because all three frozen compatibility baselines predate the V2-033 parse routes, and the classifier reclassifies only the exact complete V2-033 member set as additive with evidence ID `v2_033_import_kind_required_response_addition_v1`.

**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, OpenAPI 3.1 JSON fixtures, Node test runner, existing V2-050 API gate, existing frozen `@zapna/api-client-ts` 1.0.0 fixture runner.

---

> **Source authority and gate:** This plan owns a required amendment to `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`. It may start only after V2-033 Plan 27 records `slice_scope_verdict: APPROVE_SLICE_SCOPE` against the exact runtime head, and V2-033 Plan 28 may not start until Plan 10 approves the exact Plan 09 commit.

## Foundation Usage Evidence

- Owning product/spec slice: V2-050 API compatibility policy; V2-033 owns only the downstream parser response fact.
- Foundation dependencies read: `docs/agent-guides/v2-foundation-spec-usage.md`, active V2-050 spec, V2-050 Plans 00 and 03, active V2-033 spec, and V2-033 Plans 27-29.
- Foundation owner for API/runtime/RLS: V2-004 remains unchanged; this plan adds no runtime route, handler, RLS, or database behavior.
- Foundation owner for auth/capability/audit: V2-026 remains unchanged.
- Foundation owner for OpenAPI/generated clients: V2-050, extended through the existing `scripts/repo/api-gate.ts`.
- Foundation owner for release evidence/gates: V2-001/V2-050 existing repo and API gates.
- Forbidden or deferred specs considered: V2-048 and every live ERP/POS/local-agent/writeback surface remain forbidden dependencies.
- Existing files/routes/gates extended: active V2-050 spec, API gate and tests, old-client fixture and runner.
- New foundation introduced: No.
- If any new foundation is proposed, accepted spec that reopens the scope: Not applicable; stop rather than introduce one.

## Exact Contract Inventory

The exception applies only when the full applicable set below changes together. Every member is a required JSON string with `enum: ["stock_sheet", "fresh_produce_sheet"]` and `x-zapna-enum-mode: "closed"`.

| Artifact boundary | Operation ID | Response member |
| --- | --- | --- |
| Full service | `createImportParseRun` | `ImportParseRunCreated.import_kind` |
| Full service | `getImportParseRun` | `ImportParseRunSummary.import_kind` |
| Full service | `listImportParseRunRows` | `ImportParseRunRowsData.import_kind` |
| Full service | `getImportParseRunSample` | `ImportParseRunSample.import_kind` |
| Full service | `getImportParseRunHandoff` | `ImportParseRunHandoff.import_kind` |
| Storefront | `createImportParseRun` | `ImportParseRunCreated.import_kind` |
| Storefront | `getImportParseRun` | `ImportParseRunSummary.import_kind` |
| Storefront | `listImportParseRunRows` | `ImportParseRunRowsData.import_kind` |

The service set is exactly five operations/members and the storefront set is exactly three operations/members. Partial application, an extra application, or disagreement between the shared three members is a blocking failure. The exception never applies to `CreateImportParseRunRequest`, any path/query/header parameter, cursor data, River/job input or payload, `ImportParseRunRow`, `ImportParseRunSampleRow`, `ImportParseRunHandoffRow`, or a generic "required response property" pattern.

## Owned Files

- Modify: `specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Create: `scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json`
- Modify: `packages/api-contracts/fixtures/old-client-compatibility.v1.json`
- Modify: `packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs`

No other file is owned. In particular, do not modify `services/core`, current OpenAPI artifacts, generated TypeScript, any `*.compat-baseline.json`, `FROZEN_STOREFRONT_COMPAT_BASELINE_SHA256`, `FROZEN_SERVICE_COMPAT_BASELINE_SHA256`, or another frozen/hash constant.

## Task 1: Amend The V2-050 Source Contract

- [ ] **Step 1: Add the bounded rule to FR-050-003.**

  Immediately after the ordinary classification table, specify that required response additions remain breaking by default. Add a subsection named `V2-033 required-response addition v1` containing:

  ```text
  exception_id: v2_033_import_kind_required_response_addition_v1
  exception_kind: named_non_emergency_additive_response
  owning_specs: V2-050,V2-033
  allowed_member: import_kind
  allowed_type: string
  allowed_enum: stock_sheet|fresh_produce_sheet
  enum_mode: closed
  application: atomic_full_applicable_set
  emergency_exception_allowed: false
  ```

  Name the five full-service and three storefront operation/schema members from the inventory above. State that the rule is valid only after executable old-client proof and that it does not change the general required-response or closed-enum policies.

- [ ] **Step 2: Add failure and test authority.**

  Extend the V2-050 testing/failure-mode text so missing, partial, over-broad, wrong-type, optional, open-enum, unknown-enum, request/parameter/cursor/job/row placement, absent old-client proof, or emergency/generic authorization fails `api:compat`. State that the synthetic fixture is test authority only and cannot become a released compatibility baseline.

- [ ] **Step 3: Verify the amendment does not reopen forbidden scope.**

  Confirm the amendment adds no route, request control, upload authority, catalog/stock authority, ERP/POS transport, V2-048 dependency, emergency action, or production-ready claim.

## Task 2: Create Synthetic Pre-Change Authority

- [ ] **Step 1: Write failing fixture-loader and inventory tests.**

  Add tests whose names match `V2-033 import_kind|required-response exception`. They must require a versioned fixture with this top-level contract:

  ```json
  {
    "schema_version": "v2-033-import-kind-required-response-prechange.v1",
    "exception_id": "v2_033_import_kind_required_response_addition_v1",
    "service": {},
    "storefront": {}
  }
  ```

  `service` is a minimal valid OpenAPI 3.1 document containing the exact five operations and pre-change response schemas; `storefront` contains the exact three public operations and pre-change response schemas. Neither document contains `import_kind`. Operations and schemas must be resolved by method/path/operation ID and response-member location, not array position or a broad name regex.

- [ ] **Step 2: Run the focused Node tests through `zapna-cloud-worker` and record RED.**

  Run the focused command from the final verification block. Expected before implementation: non-zero exit with missing fixture/exception-classifier assertions. Record the exact command, exit, source SHA, and remote log path.

- [ ] **Step 3: Add the minimal fixture and validated loader.**

  Create `scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json` with only the exact pre-change service/storefront operations, response envelopes, lineage schemas, and references needed for comparison. Reject an absent/malformed schema version, wrong exception ID, missing or extra operation, wrong operation ID, missing or extra target schema, any pre-existing `import_kind`, or any request/parameter/cursor/job/row `import_kind`.

  Do not copy or refresh a frozen compatibility baseline. Do not add a SHA constant for the synthetic fixture; validate its semantic inventory directly.

## Task 3: Implement The Named Classification

- [ ] **Step 1: Add hostile failing tests before classifier code.**

  Starting from a deep clone of the synthetic fixture, create the intended post-change service/storefront documents and assert:

  ```js
  assert.equal(result.change_class, "additive");
  assert.deepEqual(result.required_response_exception_ids, [
    "v2_033_import_kind_required_response_addition_v1",
  ]);
  ```

  Require each reclassified change record to retain the exact location and include:

  ```js
  {
    change_class: "additive",
    required_response_exception_id:
      "v2_033_import_kind_required_response_addition_v1"
  }
  ```

  Add one mutation per hostile class: one of eight entries absent; service/storefront mismatch; extra target; field optional; non-string field; enum missing, reordered with a different set, open, missing enum mode, or containing a third value; request body field; path/query/header parameter; cursor field; job/River schema field; any row-object field; different operation ID; generic exception ID; emergency evidence/environment present; unrelated required response addition; malformed/missing synthetic fixture. Every mutation must remain `breaking` or fail the gate, and must not emit the named evidence ID.

- [ ] **Step 2: Add an exact-set exception helper.**

  Implement one helper keyed by the literal exception ID. It receives the pre-change fixture plus service/storefront current documents, proves equality to the eight-entry inventory, proves every field is required `string` with the exact closed enum, proves all forbidden placements absent, and returns either the named evidence or a structured blocking finding. Do not add a generic exception registry, wildcard, schema suffix match, environment switch, evidence file, or call to `emergencyExceptionAllowed`.

- [ ] **Step 3: Integrate with V2-050/V2-033 compatibility output.**

  Keep the ordinary schema comparator unchanged for all other changes. When and only when the helper proves the complete set, replace those eight required-response breaking records with additive records carrying the named evidence. Expose the sorted unique `required_response_exception_ids` array in the compatibility report and include the synthetic fixture plus old-client fixture/runner in report paths. Both `--spec V2-050` and `--spec V2-033` must produce the same named evidence for this addition.

  If the applicable set is incomplete or hostile, `DRIFT-API-COMPAT` fails even if an emergency evidence file or `Api-Change: breaking` trailer exists. This plan has no emergency path.

## Task 4: Prove Frozen Old-Client Parsing

- [ ] **Step 1: Add three current-response fixtures.**

  Extend `old-client-compatibility.v1.json` with category `v2_033_required_response_additions`. Add exactly three synthetic public response cases for `createImportParseRun`, `getImportParseRun`, and `listImportParseRunRows`. Each response includes a valid `import_kind`, preserves all fields the frozen client already knows, and contains no real row/raw value, PII, filename authority, object key, signed URL, or publish instruction.

- [ ] **Step 2: Exercise the frozen generated-client runner.**

  Add `v2_033_required_response_additions` to `OLD_GENERATED_CLIENT_SNAPSHOT.exercised_behaviors`. Extend `createOldGeneratedClientFixtureRunner()` and its fake response routing so the unchanged old-client request surface parses each of the three current responses and returns only known pre-change fields. Add three entries to `supported_old_clients[0].fixtures`.

  The aggregate test name must contain `old-client fixture parses all V2-033` and must prove the fixture set equals the exact three public operation IDs. It must fail when a case is missing, `import_kind` is absent/invalid, the runner reads `import_kind` as required old-client knowledge, or any old-client request sends `import_kind`.

- [ ] **Step 3: Keep old-client identity honest.**

  Do not regenerate or relabel the frozen client as a new version. Do not change its package name, package version, API major, required public exports, or `generated_core_sha256`; only the fixture runner and declared exercised behavior change.

## Task 5: Verification And Commit

- [ ] **Step 1: Run focused and full implementation verification on the cloud worker.**

  Use only `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand` for Node/pnpm/hash commands. Bind evidence to the exact source snapshot and run:

  ```powershell
  node --experimental-strip-types --test --test-name-pattern "V2-033 import_kind|required-response exception|old-client fixture parses all V2-033" scripts/repo/api-gate.test.mjs
  node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
  corepack pnpm api:compat --report json --spec V2-050
  corepack pnpm api:compat --report json --spec V2-033
  corepack pnpm api:check-drift --report json --spec V2-050
  corepack pnpm repo:spec
  corepack pnpm repo:docs
  sha256sum packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json packages/api-contracts/openapi/core-service.v1.compat-baseline.json packages/api-contracts/openapi/core.v1.compat-baseline.json
  ```

  Expected: every command exits `0`; both compatibility reports classify the exact exception as additive and emit only `v2_033_import_kind_required_response_addition_v1`; old-client execution covers all three public V2-033 responses; drift passes; the three baseline hashes equal their pre-Plan-09 values.

- [ ] **Step 2: Run local non-build verification.**

  Run `git diff --check`, inspect `git diff --stat` and `git diff --` for the six owned paths, and confirm `git status --short` contains no unintended file. Record exact exit codes and summaries.

- [ ] **Step 3: Commit only the owned files.**

  ```text
  docs(v2-050): implement required import kind response exception

  Api-Change: additive
  ```

  Record the commit SHA and evidence paths. Do not claim production readiness or start V2-033 Plan 28; hand the exact commit to Plan 10.

## Acceptance Criteria

- [ ] The active V2-050 spec owns the precise exception and preserves the default breaking rule.
- [ ] The exact five service and three storefront response members are required closed two-value strings and are accepted only atomically.
- [ ] The classifier emits `additive` plus the exact named evidence ID for both V2-050 and V2-033.
- [ ] Hostile negative tests prove request, parameter, cursor, job, row, generic, partial, over-broad, and emergency paths cannot use the exception.
- [ ] An executable frozen old generated client parses all three affected storefront responses without sending or depending on `import_kind`.
- [ ] All three frozen baselines and every frozen/SHA constant are unchanged.
- [ ] No runtime, current OpenAPI, generated-client, route, database, emergency, or production-enable behavior is implemented.
