# V2-013 Plan 03: Import Control Room Review And Walkthrough

## Goal

Independently review the rendered control room, repair material defects, and
operate the real bounded flow through Computer Use against isolated test data.

## Design review

- [ ] Invoke `design-review` on the rendered page and every material state.
- [ ] Audit 375px, 768px, 1024px, and 1440px.
- [ ] Capture screenshots to the skill-prescribed artifact directory.
- [ ] Repair every valid high/medium visual, responsive, accessibility, or
  interaction defect; rerun the affected review until clear.

## Independent implementation reviews

Run read-only reviewers concurrently:

- `codex-auto-review` at `xhigh`: frontend security, secret/PII exposure,
  capability/step-up use, stale response behavior, accessibility, error paths,
  tests, and evidence.
- Terra at `xhigh`: thin-adapter boundary, generated-client-only transport,
  V2-013/V2-025/V2-026/V2-039/V2-050 authority, and bounded readiness.

Reproduce proposed P0-P2 before repair. Repair confirmed P0-P2, rerun affected
worker gates, and repeat affected reviews. Record P3 without blocking.

## Computer Use walkthrough

After all backend, client, runtime, and design work is integrated:

- [ ] Read the complete `computer-use:computer-use` skill and confirmation
  rules.
- [ ] Start the real isolated test stack only through `zapna-cloud-worker` and
  establish secure local tunnels.
- [ ] Use a test operator and non-production tenant/outlet.
- [ ] Upload a safe fresh-produce fixture and visibly operate:
  scan, parse/stage, deterministic suggestions and either reviewed
  real-Gemini suggestions or the explicit backend-owned provider-unavailable
  state, mapping edits,
  accept/reject, failed validation and correction, preview, protected approval,
  atomic apply, and published catalog/stock confirmation.
- [ ] Refresh/restart and prove backend-owned state persists.
- [ ] Check keyboard navigation, responsive layouts, console/network failures,
  bounded errors, and absence of secret leakage.
- [ ] Capture safe screenshots/evidence, shut down tunnels/services, and prove
  the worker `TERMINATED`.

## External provider evidence

Real Gemini project/credential access is `external_evidence`. Deterministic,
fake-provider, provider-unavailable, and UI recovery coverage is mandatory for
the repository slice. If the restricted credential is available, the same
walkthrough must also exercise real Gemini before provider enablement. If it is
unavailable, record the blocker and retain `BLOCK_NOT_PRODUCTION_READY` for
Gemini-enabled operation without blocking the review-clean default-off
dashboard slice.

## Focused and final verification

Run the real focused import tests (never the historical report-only deferred
gate), all plan-required dashboard typecheck/build/accessibility checks,
and exactly one final combined milestone gate through the worker. The root
coordinator runs the following single command once from the final candidate:

```powershell
Push-Location services/core; go test ./internal/mapping ./internal/catalogimport ./internal/commercialconfig ./internal/catalog ./internal/db ./internal/httpserver ./cmd/core -run "Test.*(Mapping|CatalogImport|Commercial|Publish|Stock|OperatorImport|Route|Runtime|Composition)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }; corepack pnpm api:lint --report json --spec V2-025; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm api:check-drift --report json --spec V2-025; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm api:compat --report json --spec V2-025; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm --filter @zapna/api-client-ts test; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm --filter @zapna/operator-dashboard test:imports; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm --filter @zapna/operator-dashboard test:imports:accessibility; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm --filter @zapna/operator-dashboard typecheck; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm --filter @zapna/operator-dashboard build; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm repo:spec; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }; corepack pnpm repo:docs
```

Every selected focused suite must execute at least one test and report zero
skips. Record exact exit, selected/pass/fail/skip counts, duration, and report
paths for every sub-gate. Required commands that do not run are blockers.

Final slice verdict is `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`. Terra also
returns `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` for this
bounded surface. This plan never claims full V2-013 or all-Zapna readiness.
