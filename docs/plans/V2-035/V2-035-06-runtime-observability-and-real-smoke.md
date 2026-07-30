# V2-035 Plan 06: Runtime, Observability, And Real Gemini Smoke

## Runtime handoff

After Plan 05, only the combined V2-050 integration lane may modify:

- `services/core/internal/httpserver/**`
- `services/core/cmd/core/**`
- shared job registration
- `services/core/internal/observability/**`
- secure backend configuration/secret injection path

The V2-035 product checkpoint supplies typed constructors/config validation,
provider behavior, safe event types, and job handler. It does not register
routes/jobs or edit central composition.

## Tasks

- [ ] Hand the mapping store/service/worker constructors and distinct V2-035
  service identity to the combined lane; prove that lane composes them once.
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

Run focused runtime, worker, cancellation, observability, secret-leak, config,
and smoke-harness tests through the worker, plus:

```powershell
corepack pnpm repo:observability -- --spec V2-035 --report json
corepack pnpm repo:security -- --spec V2-035 --report json
```

Commit runtime and safe smoke evidence separately.
