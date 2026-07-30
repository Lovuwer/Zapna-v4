# V2-035 Plan 04: Decisions, Profiles, And Product Handlers

## Owned files

- Create mapping-owned decision/profile services and tests.
- Create `services/core/internal/mapping/handlers.go` and direct handler tests.
- Minimal mapping-owned persistence/query changes required by the accepted
  lifecycle are authorized.

Shared route registry, OpenAPI, generated clients, `httpserver`, and central
runtime wiring are forbidden here.

## Tasks

- [ ] Implement accept/edit/reject with expected-version CAS and safe audit
  diffs.
- [ ] Require reviewed suggestions before candidate profile construction.
- [ ] Validate all kind-specific required targets before profile creation.
- [ ] Activate a profile only through the V2-026 protected action; supersede
  the previous same-kind profile atomically.
- [ ] Revoke through the protected action; only an exact reviewed predecessor
  may be restored, with no AI call or mapping edit.
- [ ] Provide an internal, tenant-scoped active-profile read for V2-025.
- [ ] Add product-owned typed handlers for run create/read, suggestion review,
  profile create/activate/read/revoke, and internal worker/profile reads.
- [ ] Use exact V2-026 capability constants and V2-004 idempotency; reject
  auth/scope/malformed input before idempotency/database work.
- [ ] Prove Gemini never runs during review, activation, revoke, or read and
  receives no publish authority.

## Focused verification

```powershell
Push-Location services/core; go test ./internal/mapping -run "Test.*(Decision|Profile|Activate|Revoke|Handler|Idempotency|Authorization|Tenant)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Run through the worker; local `git diff --check`. Commit as
`feat(v2-035): review and activate mapping profiles`.
