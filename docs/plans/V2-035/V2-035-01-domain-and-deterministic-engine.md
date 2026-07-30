# V2-035 Plan 01: Domain And Deterministic Mapping

> **For agentic workers:** Use `executing-plans`,
> `verification-before-completion`, `zapna-cloud-worker`, and Ponytail at
> `full`.

## Owned files

- Create `services/core/internal/mapping/types.go`
- Create `services/core/internal/mapping/targets.go`
- Create `services/core/internal/mapping/states.go`
- Create `services/core/internal/mapping/validation.go`
- Create `services/core/internal/mapping/deterministic.go`
- Create focused tests and scrubbed fixtures beside those files.

## Tasks

- [ ] Define closed mapping-run, suggestion-review, profile, provider-outcome,
  and failure states with stable safe error/reason codes.
- [ ] Define an allowlisted target vocabulary compatible with V2-024 while
  importing V2-033’s existing candidate keys/normalizers rather than copying
  them.
- [ ] Derive immutable `import_kind` only from the trusted V2-033 sample.
- [ ] Define separate `stock_sheet` and `fresh_produce_sheet` profile
  requirements. Preserve fresh-produce optional MRP and kind-specific
  quantity/UOM/pack hints; leave whole-pack conversion to V2-025.
- [ ] Implement deterministic suggestions from normalized headers and the
  scrubbed sample only. Cover ambiguous name/price headers, category/display,
  pack/UOM, suspicious rows, confidence, safe reasons, and stable ordering.
- [ ] Prove byte-stable repeatability for identical snapshot/rules versions and
  distinct kind-specific results.
- [ ] Prove the package has no catalog publisher, stock writer, provider call,
  profile activation, or V2-048 dependency.

## Focused verification

Run through the cloud worker:

```powershell
Push-Location services/core; go test ./internal/mapping -run "Test.*(Target|Validation|ProfileKind|Deterministic|Stable|ImportKind)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go vet ./internal/mapping; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Run `git diff --check` locally. Commit as
`feat(v2-035): add deterministic mapping engine`.
