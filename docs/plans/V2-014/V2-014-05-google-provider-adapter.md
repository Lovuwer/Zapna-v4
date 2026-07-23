# V2-014 Plan 05: Google Location Provider Adapter

> **For agentic workers:** REQUIRED SUB-SKILL: use `test-driven-development`, Ponytail full, `golang-context`, `golang-security`, `golang-testing`, `golang-observability`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Publish a hardened Google adapter that converts untrusted provider responses into bounded normalized candidates and has no serviceability-decision authority.

**Files:**

- Create: `services/core/internal/serviceability/provider.go`
- Create: `services/core/internal/serviceability/google.go`
- Create: `services/core/internal/serviceability/google_test.go`
- Create: `services/core/internal/serviceability/testdata/google/autocomplete_success.json`
- Create: `services/core/internal/serviceability/testdata/google/place_details_success.json`
- Create: `services/core/internal/serviceability/testdata/google/reverse_success.json`
- Create: `services/core/internal/serviceability/testdata/google/provider_error.json`
- Create: `services/core/internal/serviceability/testdata/google/oversized_or_hostile_cases.json`
- Create: `services/core/internal/serviceability/testdata/google/README.md`

Fixtures use synthetic Indian addresses, tokens, IDs, and coordinates. They contain no real customer data or credential. The README records the retrieval date and official Google Places API (New) Autocomplete/Place Details and Geocoding API v4 reverse-geocode documentation URLs, fixed field masks, and the deliberate synthetic transformations; raw production responses are forbidden.

## Task 1: Freeze provider-neutral normalized candidates

- [ ] Define separate `Search`, `PlaceDetails`, and `ReverseGeocode` methods accepting `context.Context`.
- [ ] Define normalized candidates with bounded display text/address components, E7 coordinate, provider/product/operation/observation time, and opaque provider reference.
- [ ] Add compile-time tests proving candidates have no `Allowed`, `Serviceable`, radius, override, decision ID, or decision reason field.
- [ ] Validate search, session-token, coordinate, language/country, and maximum-result contracts before transport.
- [ ] Test 36-character URL-/filename-safe base64 session tokens as valid and 37-character or non-safe tokens as `location.provider_input_invalid` with zero transport calls for both autocomplete and place details.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestLocationProviderContract|TestProviderInputValidation" -count=1'
```

Expected RED before provider types; GREEN exits 0 without a network call for invalid input.

## Task 2: Harden construction and transport

- [ ] Hard-code the three Plan 00 Google Places API (New)/Geocoding API v4 host, method, path, body/query, field-mask, and `X-Goog-Api-Key` templates. Production construction accepts typed time/body/candidate limits and the secret value, not a base URL, host, path, credential header name, language, or region.
- [ ] Permit a package-private fake transport endpoint only in tests; prove no production input can select it. Reject path-escaping place IDs and any URL-carried key.
- [ ] Clone the supplied HTTP client, disable redirects, require caller deadline, apply a maximum 2-second child deadline, and cap bodies at 256 KiB.
- [ ] Put credentials only in `X-Goog-Api-Key`. Ensure error values and request-recording tests redact it.
- [ ] Set deterministic `Accept`, `Content-Type` where needed, language `en`, and country `IN`; do not accept these from customer input.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestGoogleClientConstruction|TestGoogleRequestContract|TestGoogleRedirects" -count=1'
```

Expected RED before the adapter; GREEN exits 0.

## Task 3: Treat every response as hostile

- [ ] Parse only capped response bytes and validate status, JSON types, provider status, required fields, string/component counts and lengths, candidate maxima, reference length, coordinate E7 conversion/range, and ambiguous/missing result cases.
- [ ] Deliberately ignore unknown fields; never retain raw JSON.
- [ ] Map `429` to quota exhausted with a parsed/clamped `Retry-After` of `0..300` seconds, `5xx`/transport to unavailable, deadline to timeout, and malformed success to response invalid.
- [ ] Perform no automatic retry and no provider call from any decision method.
- [ ] Test invalid UTF-8/JSON, nesting/body bomb, too many candidates/components, missing/duplicate required fields, extreme numbers, redirects, slow body, cancellation, 429, 5xx, and credential/query/body absence from errors and observer events.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestGoogleResponseValidation|TestGoogleFailureMapping|TestGoogleRedaction" -count=1'
```

Expected RED before validation; GREEN exits 0 and the fake server records exactly one request per call.

## Task 4: Focused provider verification

- [ ] Run without live Google credentials:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "Provider|Google" -count=1'
Invoke-V2014Worker 'cd services/core && go test -race ./internal/serviceability -run "Provider|Google" -count=1'
```

- [ ] Record commands, exits, test summary, fixture hashes, credential-scan result, and worker snapshot under `docs/release/production-readiness/v2-014/reviews/05-google-provider/`.
- [ ] Commit only Plan 05 files/evidence, then invoke Plan 06.
