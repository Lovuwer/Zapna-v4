# V2-035 Plan 02: Provider Safety And Gemini Boundary

## Owned files

- Create `services/core/internal/mapping/prompt_safety.go`
- Create `services/core/internal/mapping/structured_output.go`
- Create `services/core/internal/mapping/provider.go`
- Create `services/core/internal/mapping/provider_fake.go`
- Create `services/core/internal/mapping/provider_gemini.go`
- Create focused tests and synthetic scrubbed fixtures.

## Tasks

- [ ] Reject instruction override, tool-use, browsing/retrieval, exfiltration,
  encoded instructions, write actions, and other suspicious sample content
  before provider invocation.
- [ ] Accept only one versioned structured-output schema. Use
  `json.Decoder.DisallowUnknownFields`, enforce EOF, validate the full response
  before accepting any suggestion, and reject prose/trailing tokens,
  duplicates, foreign source refs, unknown targets, invalid confidence, and
  unsafe values.
- [ ] Define closed providers `none|fake|gemini` with one model allowlist.
- [ ] Implement a deterministic fake provider with success, timeout,
  unavailable, malformed, unknown-field, injection, and schema-drift cases.
- [ ] Implement Gemini through an injected bounded `net/http` client:
  HTTPS-only configured endpoint, no redirects, deadline, response-size limit,
  credential in header only, and no secret in URL/error/log.
- [ ] Ensure raw provider bytes exist only until centralized validation and are
  never persisted or emitted.
- [ ] Prove requests contain only scrubbed headers/values, opaque row/column
  refs, allowed targets, import kind, and schema/rules versions—never raw
  upload, customer/order/payment/staff data, object keys, signed URLs, secrets,
  or unnecessary rows.

## Focused verification

```powershell
Push-Location services/core; go test ./internal/mapping -run "Test.*(PromptSafety|StructuredOutput|FakeProvider|GeminiProvider|Redact|Injection|Schema)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Run through the worker, then local `git diff --check`. Commit as
`feat(v2-035): add safe mapping provider boundary`.
