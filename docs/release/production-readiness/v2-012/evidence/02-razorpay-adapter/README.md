# V2-012 Plan 02 Razorpay Adapter Evidence

Date: 2026-07-20

Scope: `V2-012-02-razorpay-adapter-and-crypto`

Owning foundations: V2-004 request correlation and webhook ingress; Plan 01
store-scoped payment persistence. V2-048, PhonePe, provider SDKs, database
access, routes, and runtime registration are not dependencies.

## Result

- Independent internal review: `REVIEW_CLEAN`
- Production-readiness verdict for the declared Plan 02 scope:
  `APPROVE_PRODUCTION_READY`
- Reviewer: internal read-only sub-agent, as required by the user

The first review found three material defects: provider-account scope was
independently selectable from credentials, collection validation stopped at
the first captured payment, and documented `created` and `refunded` payment
states were rejected as malformed. The repaired adapter binds account scope to
resolved credentials, validates every collection item before accepting capture
proof, and models both states conservatively. The independent re-review was
clean.

## Fresh verification

All Go commands ran on the fixed low-end Zapna cloud worker. The worker used the
retained Go and BuildKit caches; no cache was pruned and no dependency was
added.

| Command | Exit | Summary |
| --- | ---: | --- |
| `go test ./internal/storepayments -count=1` | 0 | Package tests passed in 0.126s. |
| `go test -race ./internal/storepayments -run 'TestRazorpay' -count=1` | 0 | Razorpay tests passed under the race detector in 1.373s. |
| `go vet ./internal/storepayments` | 0 | No diagnostics. |
| `corepack pnpm repo:spec --report json` | 0 | `1` passed, `0` failed, `0` warnings. |
| `corepack pnpm repo:docs --report json` | 0 | `1` passed, `0` failed, `0` warnings. |

The suite proves:

- integer-paise `INR` order creation with one opaque receipt note;
- account scope is bound to resolved credentials and cannot be selected by a
  provider request;
- checkout and exact-raw-body webhook HMAC verification use constant-time
  comparison and bounded inputs;
- provider HTTP requires TLS and a caller deadline, rejects redirects, bounds
  responses, and performs no application retry;
- captured payment proof requires exact account, order, amount, and currency
  facts across the complete returned collection;
- timeouts, resets, rate limits, server errors, malformed responses, missing
  objects, and every refund-submit error remain ambiguous;
- refund success and verified failure require exact returned provider facts;
- request results and fixtures retain no credentials, signatures, raw bodies,
  customer contact data, or provider error descriptions.

## TDD evidence

- `/tmp/v2-012-plan02-crypto-red.log`: missing crypto symbols failed before
  implementation.
- `/tmp/v2-012-plan02-http-red.log`: missing provider-port and HTTP symbols
  failed before implementation.
- `/tmp/v2-012-plan02-http-regression-red.log`: unsafe request correlation and
  malformed-refund classification regressions failed before repair.
- `/tmp/v2-012-plan02-deadline-red.log`: deadline-free provider execution
  failed before the shared preflight fix.
- `/tmp/v2-012-plan02-review-red.log`: account binding and reviewer regression
  tests failed before repair.

## Final artifacts

- `/tmp/v2-012-plan02-package-final.log`
- `/tmp/v2-012-plan02-race-final.log`
- `/tmp/v2-012-plan02-vet-final.log`
- `/tmp/v2-012-plan02-final-summary.log`
- `/tmp/v2-012-plan02-spec-final.json`
- `/tmp/v2-012-plan02-docs-final.json`

These paths are on the fixed V2-012 worker and contain no credentials, raw
provider payloads, or customer PII.
