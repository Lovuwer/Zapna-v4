# V2-050 V2-033 Required-Response Exception Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the one named, non-emergency V2-050 classifier exception and complete pre-change/old-client proof so V2-033 can later publish server-owned `import_kind` as an atomic required closed-enum response addition.

**Architecture:** V2-050 remains the only API compatibility authority. The ordinary rule that a new required response member is breaking remains unchanged; a canonical synthetic pre-change OpenAPI projection, bound to the exact review-clean V2-033 Plan 27 head and its deterministic digest, proves that only the exact eight-member candidate is additive. At the Plan 09 head the current OpenAPI still lacks `import_kind`, so the exception subset in each live V2-050/V2-033 compatibility report must be `not_applicable`, empty, and ID-free even when ordinary frozen-baseline route additions make the overall report additive; V2-033 Plans 28-29 own the later live exception-subset proof after publishing the field.

**Tech Stack:** Node.js 22.16.0, TypeScript 5.8.3, OpenAPI 3.1 JSON fixtures, Node test runner, existing V2-050 API gate, sealed `@zapna/api-client-ts` 1.0.0 fixture module, separate response-only test adapter.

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
- Existing files/routes/gates extended: active V2-050 spec, API gate and tests, and old-client evidence fixtures.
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
- Create: `packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs`

No other file is owned. In particular, keep `packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs` byte-identical at its fixed pre-Plan-09 SHA-256 `7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a`. Do not modify `services/core`, current OpenAPI artifacts, generated TypeScript, any `*.compat-baseline.json`, `FROZEN_STOREFRONT_COMPAT_BASELINE_SHA256`, `FROZEN_SERVICE_COMPAT_BASELINE_SHA256`, or another frozen/hash constant.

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

  Add tests whose names match `V2-033 import_kind|required-response exception`. They must require a versioned fixture with exactly these top-level fields and no others:

  - `schema_version`, exactly `v2-033-import-kind-required-response-prechange.v1`;
  - `exception_id`, exactly `v2_033_import_kind_required_response_addition_v1`;
  - `plan_27_reviewed_head`, the lowercase 40-hex head read mechanically from the approved Plan 27 review verdict;
  - `projection_sha256`, `sha256:` followed by the lowercase 64-hex digest of the canonical projection described below;
  - `service` and `storefront`, the two canonical OpenAPI projections.

  The executor must read `reviewed_head` and exact
  `slice_scope_verdict: APPROVE_SLICE_SCOPE` from the Plan 27 review verdict
  artifact
  `docs/release/production-readiness/v2-033/reviews/26-import-kind-runtime/finding-resolution.json`.
  Reject a missing/noncanonical head, any other verdict, or a head that is not
  an ancestor of the Plan 09 checkout. Do not read the current working-tree
  OpenAPI as fixture authority. Use Git object reads at that recorded SHA for
  exactly:

  ```text
  packages/api-contracts/openapi/core-service.v1.openapi.json
  packages/api-contracts/openapi/storefront-api.v1.openapi.json
  ```

  Parse those two blobs and deterministically project the exact five service
  and three storefront operations by method, path, and operation ID. For each
  selected operation retain the complete path-item/operation metadata,
  summaries/descriptions/tags/deprecation, security, parameters, request body,
  every response status/envelope/header, and callbacks. Recursively resolve and
  include the complete transitive `$ref` closure for schemas, parameters,
  request bodies, responses, headers, callbacks, examples, links, and security
  schemes; reject a dangling, external, cyclically unresolved, duplicate, or
  ambiguous reference. Preserve array order, sort projection-owned inventory
  keys by Unicode code point, and serialize the final
  `{"service":...,"storefront":...}` value with RFC 8785. Require both parsed
  semantic equality and byte equality between the freshly Git-derived
  canonical projection and the committed fixture projection, then compute
  `projection_sha256` over those canonical bytes. This makes the recorded
  digest non-self-referential and deterministic.

- [ ] **Step 2: Run the focused Node tests through `zapna-cloud-worker` and record RED.**

  Run the focused command from the final verification block. Expected before implementation: non-zero exit with missing fixture/exception-classifier assertions. Record the exact command, exit, source SHA, and remote log path.

- [ ] **Step 3: Add the canonical bound fixture and validated loader.**

  Create `scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json` only from the two Git blobs and deterministic algorithm above, not from an author-written reduced document or current files. Retain the exact five service and three storefront operations, all relevant operation metadata, statuses, parameters, request schemas, response envelopes, and the complete reachable schema-reference closure. Record and verify the reviewed-head binding and deterministic projection digest. Reject an absent/malformed schema version, wrong exception ID, wrong reviewed head, digest mismatch, semantic mismatch, byte mismatch, dangling or omitted reachable reference, missing or extra operation, wrong operation ID, missing or extra target schema, any pre-existing `import_kind`, or any request/parameter/cursor/job/row `import_kind`.

  Do not copy or refresh a frozen compatibility baseline. The projection digest is evidence binding for this versioned test fixture, not a replacement compatibility-baseline constant.

## Task 3: Implement The Named Classification

- [ ] **Step 1: Add hostile failing tests before classifier code.**

  Starting from a deep clone of the bound canonical projection, create the intended post-change service/storefront candidate documents and run the ordinary comparator from fixture to candidate. Assert:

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

  Prove the entire allowed synthetic diff is exactly the eight `import_kind` additions. Add one mutation per hostile class: one of eight entries absent; service/storefront mismatch; extra target; field optional; non-string field; enum missing, reordered with a different set, open, missing enum mode, or containing a third value; request body field; path/query/header parameter; cursor field; job/River schema field; any row-object field; any removal or type/format/requiredness change to an existing property; any response-status change; route, method, operation ID, security, summary, description, tag, deprecation, or other operation-metadata drift; request-body or parameter drift; any reachable-schema drift; generic exception ID; emergency evidence/environment present; unrelated required response addition; malformed/missing synthetic fixture; reviewed-head mismatch; projection-digest mismatch; or incomplete reference closure. Also add self-consistent-but-source-divergent cases that mutate fixture content and recompute its RFC 8785 digest, and that replace the recorded head plus fixture/digest with a different valid Git object. Both must fail semantic/byte comparison against the two blobs at the approved Plan 27 head. Every mutation must remain `breaking` or fail the gate, and must not emit the named evidence ID.

- [ ] **Step 2: Add an exact-set exception helper.**

  Implement one helper keyed by the literal exception ID. It verifies fixture head/digest/reference closure, runs the ordinary comparator, proves the comparator's entire change set is exactly the eight-entry inventory, proves every field is required `string` with the exact closed enum, proves all forbidden placements absent, and returns either the named evidence or a structured blocking finding. Do not add an author-controlled minimal projection, generic exception registry, wildcard, schema suffix match, environment switch, evidence file, or call to `emergencyExceptionAllowed`.

- [ ] **Step 3: Integrate with V2-050/V2-033 compatibility output.**

  Keep the ordinary schema comparator unchanged for all other changes. When and only when the helper proves the complete synthetic candidate set, replace those eight required-response breaking records with additive records carrying the named evidence. Expose:

  - `required_response_exception_state`;
  - sorted unique `required_response_exception_ids`; and
  - `required_response_exception_changes`, derived only from the synthetic
    fixture-to-candidate comparison.

  The exception-change array must contain exactly eight location-preserving
  additions and every entry must carry
  `required_response_exception_id:
  "v2_033_import_kind_required_response_addition_v1"`. Never derive this array
  from the frozen-baseline comparison or use it to hide ordinary changes.
  Preserve frozen-baseline route/schema additions separately as
  `ordinary_compatibility_changes`; at the Plan 09 head record the exact
  canonical sorted V2-050 and V2-033 ordinary sets and their SHA-256 digests in
  the two compatibility evidence artifacts. The verification ledger records
  their exact remote paths as
  `/var/tmp/v2-050-plan09/api-compat-v2-050.json` and
  `/var/tmp/v2-050-plan09/api-compat-v2-033.json`; Plan 10 transcribes the exact
  ordinary arrays, canonical digests, source head, and those paths into its
  committed `verification-commands.json` so Plan 28 does not depend on retained
  worker state. Include the synthetic projection, old-client JSON fixture,
  sealed-client module, and response adapter in report paths.

  At the Plan 09 implementation head, the repository's current OpenAPI has none
  of the eight additions. Therefore both live `api:compat --spec V2-050` and
  `--spec V2-033` runs must pass with
  `required_response_exception_state: "not_applicable"`,
  `required_response_exception_ids: []`, and
  `required_response_exception_changes: []`. The overall live report may still
  be `additive` because the three frozen baselines predate the parse routes;
  those ordinary additions remain in `ordinary_compatibility_changes` and must
  equal the recorded pre-Plan-28 set with no unrelated drift. Emitting the named
  ID or an exception-tagged live change is a failure. V2-033 Plan 28 owns the
  first live candidate containing all eight additions and Plan 29 owns review
  of the resulting exception subset.

  If the synthetic applicable set is incomplete or hostile, `DRIFT-API-COMPAT` fails even if an emergency evidence file or `Api-Change: breaking` trailer exists. This plan has no emergency path.

## Task 4: Prove Frozen Old-Client Parsing

- [ ] **Step 1: Add three current-response fixtures.**

  Extend `old-client-compatibility.v1.json` with category `v2_033_required_response_additions`. Add exactly three synthetic public response cases for `createImportParseRun`, `getImportParseRun`, and `listImportParseRunRows`. Each response includes a valid `import_kind`, preserves all fields the frozen client already knows, and contains no real row/raw value, PII, filename authority, object key, signed URL, or publish instruction.

- [ ] **Step 2: Exercise the sealed generated client through a test-only adapter.**

  Create `packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs`. It supplies only synthetic current response payloads and a fake transport while invoking/observing the public behavior exported by the sealed `api-client-ts-1.0.0.mjs`; it cannot replace the client's request builder, response parser, exports, or asserted behavior. Update `old-client-compatibility.v1.json` with exactly three evidence cases and adapter metadata, but do not edit the sealed module or its `OLD_GENERATED_CLIENT_SNAPSHOT`.

  The aggregate test name must contain `old-client fixture parses all V2-033` and must prove the fixture set equals the exact three public operation IDs. It must fail when a case is missing, `import_kind` is absent/invalid, the runner reads `import_kind` as required old-client knowledge, or any old-client request sends `import_kind`.

- [ ] **Step 3: Keep old-client identity honest.**

  Verify `api-client-ts-1.0.0.mjs` stays byte-identical at SHA-256 `7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a`. Do not regenerate, rewrite, or relabel it; its package name, package version, API major, required public exports, and `generated_core_sha256` remain exact, including generated hash `sha256:81a2df961a24fe624a9a6561019fea8212cdb2657bd2c62b6e5692eb47c61b2b`. Its request semantics, parser semantics, and declared exercised behaviors also remain exact. Tests must prove the adapter cannot intercept/replace the request builder or parser, cannot make a request contain `import_kind`, cannot make the old client require/read `import_kind`, and only controls the fake transport response bytes.

## Task 5: Verification And Commit

- [ ] **Step 1: Run focused and full implementation verification on the cloud worker.**

  Use only `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand` for Node/pnpm/hash commands. Bind evidence to the exact source snapshot and run:

  ```powershell
  $ErrorActionPreference = "Stop"
  $compatEvidenceRoot = "/var/tmp/v2-050-plan09"
  New-Item -ItemType Directory -Force $compatEvidenceRoot | Out-Null

  function Invoke-CompatReport {
    param(
      [Parameter(Mandatory = $true)][string]$Spec,
      [Parameter(Mandatory = $true)][string]$Path
    )

    corepack pnpm --silent api:compat --report json --spec $Spec |
      Tee-Object -FilePath $Path |
      Out-Host
    $commandExit = $LASTEXITCODE
    if ($commandExit -ne 0) {
      throw "api:compat failed for $Spec with exit $commandExit"
    }
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
      throw "api:compat did not create $Path"
    }

    try {
      $null = Get-Content -Raw -LiteralPath $Path | ConvertFrom-Json
    }
    catch {
      throw "api:compat artifact is not valid JSON: $Path"
    }

    $digest = (Get-FileHash -Algorithm SHA256 -LiteralPath $Path).Hash.ToLowerInvariant()
    [pscustomobject]@{
      spec = $Spec
      path = $Path
      sha256 = "sha256:$digest"
      exit_code = $commandExit
    }
  }

  node --experimental-strip-types --test --test-name-pattern "V2-033 import_kind|required-response exception|old-client fixture parses all V2-033" scripts/repo/api-gate.test.mjs
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

  $compatArtifacts = @()
  $compatArtifacts += Invoke-CompatReport `
    -Spec "V2-050" `
    -Path "$compatEvidenceRoot/api-compat-v2-050.json"
  $compatArtifacts += Invoke-CompatReport `
    -Spec "V2-033" `
    -Path "$compatEvidenceRoot/api-compat-v2-033.json"
  $compatArtifacts |
    ConvertTo-Json -Depth 4 |
    Set-Content -Encoding utf8NoBOM -LiteralPath "$compatEvidenceRoot/report-sha256.json"

  corepack pnpm api:check-drift --report json --spec V2-050
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  corepack pnpm repo:spec
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  corepack pnpm repo:docs
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  sha256sum packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs
  if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  sha256sum packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json packages/api-contracts/openapi/core-service.v1.compat-baseline.json packages/api-contracts/openapi/core.v1.compat-baseline.json
  exit $LASTEXITCODE
  ```

  Run this PowerShell block on the cloud worker. Expected: every command exits `0`; both exact compatibility artifact paths exist, parse as JSON, and have their paths/SHA-256 digests recorded in `/var/tmp/v2-050-plan09/report-sha256.json`; synthetic candidate tests classify exactly eight entries in `required_response_exception_changes` as `additive` and tag each only with `v2_033_import_kind_required_response_addition_v1`; both live compatibility reports pass with `required_response_exception_state: "not_applicable"`, `required_response_exception_ids: []`, and `required_response_exception_changes: []` because current OpenAPI has no `import_kind`; ordinary frozen-baseline changes remain separately recorded and digest-bound; old-client execution through the adapter covers all three public V2-033 responses while the sealed module hash equals the fixed value; drift passes; the three baseline hashes equal their pre-Plan-09 values.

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
- [ ] Git-object derivation from the exact Plan 27 head, semantic/byte equality, and the ordinary comparator prove the exact eight-member synthetic candidate subset is `additive` with the exact named evidence ID; live Plan 09 exception subsets are `not_applicable` and empty.
- [ ] Ordinary frozen-baseline changes remain separately visible, equal their recorded canonical pre-Plan-28 sets, and contain no unrelated drift.
- [ ] Hostile negative tests prove existing-property, response-status, route/method/operation/security/metadata, request, parameter, reachable-schema, cursor, job, row, generic, partial, over-broad, and emergency drift cannot use the exception.
- [ ] The byte-identical frozen old generated client parses all three affected storefront responses through a separate response adapter without sending or depending on `import_kind`.
- [ ] All three frozen baselines and every frozen/SHA constant are unchanged.
- [ ] No runtime, current OpenAPI, generated-client, route, database, emergency, or production-enable behavior is implemented.
