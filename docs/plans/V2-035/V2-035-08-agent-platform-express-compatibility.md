# V2-035 Plan 08: Agent Platform Express Compatibility

## Goal and authority

Move the already accepted optional Gemini provider boundary from the Google AI
Studio Generative Language endpoint to Google Cloud Agent Platform Express
mode. This is a V2-035 provider-transport compatibility amendment only. It
does not change mapping persistence, public APIs, generated clients, runtime
composition, approval/apply authority, or provider enablement defaults.

The operator dashboard still consumes backend-owned advisory suggestions.
V2-025 remains the only approval/apply authority, V2-024 owns catalog
publication, and V2-068 owns stock locks/rebase. V2-048 is forbidden.

## Endpoint and credential contract

- Use exactly
  `POST https://aiplatform.googleapis.com/v1/publishers/google/models/{allowlisted_model}:generateContent`.
- Send the opaque Express API key only in `x-goog-api-key`.
- Keep the endpoint hardcoded. Reject alternate hosts, ports, versions,
  userinfo, query strings, fragments, encoded paths, model traversal, redirects,
  proxy use, private/link-local/multicast DNS answers, and non-443 dials.
- Do not infer key format from a prefix and do not place the key in URLs,
  source, Git, browser state, logs, errors, screenshots, or evidence.
- Preserve the existing 30-second maximum deadline and one-megabyte response
  bound.

## Provider invariants

- Preserve deterministic-first behavior and both import-kind profiles.
- Send only the already scrubbed, allowlisted column metadata required by the
  provider boundary.
- Preserve prompt-injection rejection, response MIME/schema constraints,
  target/source allowlists, strict structured-output decoding, and safe
  provider-unavailable fallback.
- Gemini remains advisory and has no validation, approval, apply, catalog,
  stock, publication, transaction, or browser authority.

## Implementation and tests

1. Update the V2-035 provider's canonical host and fully qualified publisher
   model path without adding a configurable endpoint or new dependency.
2. Update hostile endpoint tests and assert the exact method, host, path,
   empty query/fragment, and header-only credential transport.
3. Run the focused provider unit gate through `zapna-cloud-worker`.
4. Use the authorized Secret Manager version only through an ephemeral
   backend-only worker file/environment. Run one bounded synthetic real smoke
   against Agent Platform Express and record only model, outcome, suggestion
   count, safe digest prefixes, schema/rules versions, and latency.
5. Remove the worker secret file after the smoke.

## Independent review and acceptance

A separate `gpt-5.6-luna` reviewer at reasoning effort `max` reviews endpoint
pinning, SSRF/DNS/redirect defenses, key containment, prompt privacy, strict
output validation, failure behavior, tests, and safe evidence. Reproduce and
repair every confirmed P0-P2, rerun the focused gate, and obtain fresh review.

Acceptance requires:

- focused mapping tests pass with zero selected-test skips;
- the direct Agent Platform Express smoke passes using only synthetic data;
- no secret or raw prompt/response appears in repository or evidence;
- `git diff --check` passes; and
- the provider remains default-off and incapable of publication.

An unavailable credential or Agent Platform service blocks only live
provider enablement/readiness, not the default-off review-clean mapping slice.
