# V2-035 Plan 06: Runtime, Observability, And Real Gemini Smoke

## Post-integration boundary

Plan 05 first supplies a review-clean product/runtime contract. The combined
V2-050 integration lane then composes it and is the only lane that may modify:

- `services/core/internal/httpserver/**`
- `services/core/cmd/core/**`
- shared job registration
- `services/core/internal/observability/**`
- secure backend configuration/secret injection path

This plan starts only after that combined checkpoint is merged and
review-clean. It verifies composition and runs the product-owned harness; it
does not reopen shared files.

## Tasks

- [ ] Prove the combined lane composes the reviewed mapping
  store/service/worker constructors and distinct V2-035 service identity once.
- [ ] Keep provider/model/endpoint configuration backend-owned, guard default
  off, deadlines bounded, cancellation propagated, and provider I/O outside
  transactions.
- [ ] Emit bounded metrics and safe logs containing only provider/model ID,
  schema/rules versions, safe run refs/digest prefixes, outcome, latency, and
  retry class.
- [ ] Prove no credential, raw prompt/response, raw row, signed URL, or
  sensitive value reaches logs, metrics, API responses, generated client, or
  frontend bundle.
- [ ] Add a product-owned bounded smoke harness using a synthetic scrubbed
  fixture; register/invoke it only after the combined runtime checkpoint.

## Real Gemini evidence

After fake-provider review is clean:

1. Inspect authenticated Google Cloud configuration and identify the
   authoritative Zapna application project; do not assume the worker project.
2. Prefer an existing appropriately restricted key in the established secret
   store. If none exists, create exactly one key in that project, enable only
   the required Generative Language API, and apply supported server/API
   restrictions.
3. Never place or print the key in Git, source, plan, CLI output, logs,
   screenshots, evidence, browser storage, URLs, or API responses.
4. Inject it through the established secret path or ephemeral backend-only
   environment and run one synthetic smoke that forces the provider path.
5. Record only provider/model, schema version, status, safe hashes, latency,
   and pass/fail.

Unavailable GCP/billing/key authority blocks provider enablement and real-smoke
readiness only; it does not block the disabled fake-verified repository slice.

## Verification

Run through `zapna-cloud-worker` from repository root. The first command must
select at least one test and may not skip:

```powershell
Push-Location services/core; go test ./internal/mapping ./internal/httpserver ./cmd/core -run "Test.*(Runtime|Worker|Cancellation|Observability|Secret|Config|Smoke|Composition)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:observability -- --spec V2-035 --report json
corepack pnpm repo:security -- --spec V2-035 --report json
```

Record exact exits, selected/pass/fail/skip counts (zero skips required),
durations, and report paths. Run the fake-provider smoke unconditionally.
Run the real-provider smoke only when the external credential gate is
available; an unavailable real credential is recorded as external evidence,
never as a fake pass. Commit post-composition verification and safe smoke
evidence separately.
