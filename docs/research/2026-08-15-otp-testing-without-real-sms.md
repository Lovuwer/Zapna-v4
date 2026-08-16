# Testing Zapna OTP authentication without a real user's SMS code

Research date: 2026-08-15

## Verdict

Zapna does not need a real user's OTP for routine product development or for
most of the 16-stage candidate journey.

MSG91 officially supports fixed **Demo Credentials** in its OTP Widget. For a
configured demo identity, MSG91 sends no OTP; the configured credential is used
for app testing and review instead. MSG91 still returns a verification result,
and its normal Widget integration requires the resulting access token to be
sent to the application server and verified server-side. See
[MSG91's OTP Widget integration guide](https://msg91.com/help/sendotp/how-to-integrate-the-new-login-with-otp-widget).

The safe Zapna design is therefore an isolated demo verification boundary that
replaces only SMS delivery and OTP proof. Successful demo verification must
enter the same production post-verification path: identity binding, Ory Kratos
session issuance, device binding, tenant and capability resolution, database
writes, and all downstream product stages. A real MSG91 delivery check remains
a small, final acceptance/conformance test; it must not block building the rest
of the product.

## What the official sources establish

### MSG91

- MSG91's Widget has fixed demo name/mobile/email/OTP credentials specifically
  for testing and app review. For those credentials, no OTP is sent. This is a
  first-party no-SMS test facility, not a workaround.
- The Widget separates client proof from server trust: after client
  verification it produces an access token, which the application sends to its
  server and verifies through MSG91's server-side integration.
- The Widget's browser token is distinct from the account auth key; MSG91 says
  this avoids making the auth key public.
- The Widget exposes send, retry, and verify operations and supports resend
  limits, resend timing, expiry, CAPTCHA, country restrictions, and logs. Demo
  mode should preserve equivalent public abuse-control behaviour.
- MSG91's direct
  [SendOTP API](https://docs.msg91.com/otp/sendotp) documents a real send
  endpoint requiring a template, mobile identifier, and auth key. The reviewed
  direct-API page does not document a sandbox. The official no-send mechanism
  found in this research is the Widget's Demo Credentials; Zapna must not
  silently assume that arbitrary direct-API test numbers are free or
  non-delivering.
- For production SMS to Indian numbers, MSG91 documents DLT entity
  registration, approved sender/header registration, and approved content
  templates. Demo success is not evidence that the production DLT path works.
  See MSG91's
  [DLT implementation guide](https://msg91.com/help/dlt-registration-in-india/step-by-step-guide-to-implement-dlt-in-sms).

### Ory Kratos

Ory documents authentication and session management as separate boundaries:
successful authentication yields either a browser session cookie or a native
session token, and `/sessions/whoami` returns the session and embedded identity.
An active session is the proof used for subsequent authenticated requests. See
[Ory's session overview](https://www.ory.com/docs/kratos/session-management/overview)
and [login flow documentation](https://www.ory.com/docs/kratos/self-service/flows/user-login).

This separation is exactly what Zapna needs: demo OTP proof can be isolated at
the delivery/verifier seam while retaining a real Kratos session and the real
authorization and product stack after it.

## Recommended Zapna architecture

1. Keep one application-owned OTP boundary with `send` and `verify`
   operations. Select its implementation only in the deployment composition
   root, never from a request header, query parameter, mobile build flag, or
   user input.
2. Production selects only the MSG91 implementation. Startup must fail closed
   if the demo implementation or demo Widget credentials are configured for a
   production environment.
3. Candidate/local automation selects either:
   - a separate MSG91 Widget configured with provider-native Demo Credentials;
     or
   - when Zapna's backend API path cannot use the Widget, a Zapna demo adapter
     restricted to pre-seeded synthetic identities.
4. The demo adapter must still create a server-side challenge with expiry,
   attempt limits, cooldown, one-time consumption, and replay rejection. Store
   only a hash of the configured demo proof. Never return or log the proof,
   phone number, provider token, session token, cookie, or full provider
   payload.
5. On successful verification, call the exact same application service used
   after production MSG91 verification. Do not mint a parallel “test session,”
   inject capabilities, skip device binding, or bypass tenant resolution.
6. Validate the resulting real Kratos cookie/token with `/sessions/whoami`,
   then run the real database, capability, upload, catalogue, fulfilment,
   checkout, order, and UI journey.
7. Keep provider conformance separate: a bounded test against a controlled test
   identity proves MSG91 delivery, server-side token verification, DLT
   metadata, expiry, and resend behaviour. The user's final acceptance run can
   exercise the real SMS edge once; routine builds should not repeatedly
   consume their OTP.

## Required negative checks

- Production refuses to start with demo auth enabled.
- Demo auth accepts only allowlisted synthetic identities and never calls the
  external SMS provider.
- Unknown identities receive the same public response shape as known ones.
- Wrong, expired, over-attempted, replayed, and already-consumed proofs fail.
- Rate limits and cooldowns run before identity-dependent disclosure.
- Logs and evidence contain stable request/challenge references only, never
  OTPs, raw phone numbers, access tokens, cookies, or device proofs.
- Demo success cannot directly grant a tenant or capability; those must come
  from the normal persisted authorization path.
- A real Kratos session can be read after demo proof, and revocation/expiry is
  enforced normally.
- Production MSG91 configuration still fails closed when DLT sender or template
  metadata is missing.

## Scope boundary

The MSG91 source establishes that no-send demo verification is a supported
testing pattern. The environment isolation, fail-closed wiring, synthetic
identity restriction, and shared post-verification path are Zapna security
recommendations derived from that capability; they are not claims that MSG91
enforces Zapna's deployment separation.
