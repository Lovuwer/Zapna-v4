# V2-013 Plan 07: Device-Binding Host Compatibility

## Goal and boundary

Repair the bounded `/operator/imports` transport mismatch between the
deployment-owned device-binding callback and V2-026 route authentication.
Session bootstrap already supplied an opaque proof in its request body, but
subsequent generated-client import operations did not forward the required
`X-Device-Binding-Proof` header.

This plan does not create a browser credential store, relax V2-026, invent a
test login, or change any backend auth, persistence, OpenAPI, or generated
client authority.

## Implementation

- Extend only the V2-013 operator facade factory with an async transient
  device-proof source.
- At request time, call that source with the active abort signal and add the
  trimmed opaque value as `X-Device-Binding-Proof` to non-auth requests.
- Do not cache, log, return, persist, serialize, or place the proof in URLs,
  query parameters, response state, DOM, screenshots, or evidence.
- Keep session-context and step-up routes on their existing body-bound
  generated contracts; do not make the proof source run twice for those calls.
- Compose the facade from the same deployment-owned
  `deviceBindingProofSource` used by bootstrap. A missing or rejected callback
  continues to fail closed.

## Deployment-host evidence

A full walkthrough additionally requires a real non-production deployment
host that provides:

- a valid Kratos operator session and `operator_web` device binding;
- an opaque device proof for each request;
- a configured TOTP/WebAuthn/passkey factor and fresh challenge-bound evidence
  for protected actions; and
- an opaque V2-025 approval evidence reference bound to the current run,
  version, preview hash, operator review, and tenant scope.

Those values remain deployment-owned and must never be synthesized by the
screen. The Gemini API key is unrelated to these auth contracts and must not
enter the browser.

## Verification and review

Run through `zapna-cloud-worker`:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard typecheck
```

The focused tests must prove ordinary import requests carry the transient
header, auth requests do not duplicate proof acquisition, missing proof fails
closed, and no generated file is edited. A separate Luna-max reviewer checks
credential containment, origin/credentials behavior, abort/failure paths,
V2-026 alignment, tests, and deployment constructibility. Confirmed P0-P2
findings require focused reproduction, repair, verification, and fresh review.
