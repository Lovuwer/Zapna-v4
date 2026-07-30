# V2-013 Plan 02: Operator Import Control Room UI

## Goal

Translate the approved reference into the existing operator-dashboard
framework at `/operator/imports`, using only Plan 01 adapters and generated
V2-050 clients.

## Prerequisites

- Review-clean V2-035, V2-025, V2-024 Plan 14, focused V2-068, V2-026 Plan 24,
  and V2-039 Plans 09-10.
- Serialized V2-050 routes/OpenAPI/client/runtime integration is generated,
  drift-free, and merged.
- Run `design-html` and save the finalized self-contained reference page in
  the approved user artifact directory. Do not add Pretext to production only
  for the prototype.

## Owned files

- Modify the existing operator-dashboard router, navigation, auth shell, styles,
  package manifest, and test configuration only as minimally required.
- Create the framework-native `/operator/imports` route and components under
  `apps/operator-dashboard/src/imports/`.
- Create the concrete import-control-room adapter over the newly generated
  V2-050 client and extend the existing `src/api-client.ts` wrapper minimally.
- Create focused component, accessibility, interaction, and responsive tests.

Product services, SQL, backend state machines, shared OpenAPI, generated
clients, and central runtime wiring are forbidden.

## Tasks

### Task 1: Build the route shell

- [ ] Implement Plan 01’s port exclusively through the generated V2-050 client;
  add no URL strings, `fetch`, Axios instance, or parallel transport layer.
- [ ] Render and page mapping suggestions only through Plan 01's typed
  suggestion-list method; never infer the feed from the mapping-run summary.
- [ ] Reuse existing auth/routing/query/error/component patterns.
- [ ] Add only the minimum navigation needed to reach `/operator/imports`.
- [ ] Use semantic landmarks and a clear page heading; provide skip link and
  deterministic focus restoration.

### Task 2: Render every backend-owned state

- [ ] Loading and empty.
- [ ] Uploaded/scanning and retryable scan failure.
- [ ] Parsed/staged for `stock_sheet` and `fresh_produce_sheet`.
- [ ] Deterministic/Gemini suggestions with provider-safe metadata.
- [ ] Operator mapping and row accept/reject/edit decisions.
- [ ] Validation preview, blocked validation, and partial acceptance.
- [ ] Protected approval.
- [ ] Applying and repair-required.
- [ ] Published V2-024 catalog/stock confirmation.

The UI never infers success, mutates business state optimistically, or displays
raw prompts/responses, secrets, signed URLs, or unnecessary sensitive rows.

### Task 3: Implement interaction safety

- [ ] Carry explicit server expected versions, idempotency keys, target hashes,
  and step-up proofs through typed adapters.
- [ ] Disable an action only from backend capability/state facts.
- [ ] Keep validation errors adjacent to affected rows and summarized.
- [ ] Announce material state/error changes through an accessible live region.
- [ ] Preserve keyboard operation, focus visibility, contrast, reduced motion,
  44px touch targets, and responsive behavior at 375/768/1024/1440px.

### Task 4: Verify and commit

- [ ] Run these exact commands through `zapna-cloud-worker` from repository
  root; the focused suite must select real tests and report zero skips:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard test:imports:accessibility
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
```

- [ ] The implementation owns adding the focused `test:imports` and
  `test:imports:accessibility` scripts and their smallest existing-framework
  test dependencies if they do not yet exist. Report exit codes, selected
  counts, pass/fail/skip counts, durations, and artifacts.
- [ ] Run `git diff --check` locally.
- [ ] Commit as `feat(v2-013): build operator import control room`.
- [ ] Continue directly to Plan 03.
