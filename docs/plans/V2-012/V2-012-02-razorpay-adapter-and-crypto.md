# V2-012 Razorpay Adapter And Crypto Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-security`, `golang-testing`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`. Use the Go standard library; do not add a Razorpay SDK or a generic multi-provider framework.

**Goal:** Implement a narrow Razorpay port with production HTTP and deterministic fake adapters, exact checkout/webhook signature verification, opaque receipts, safe notes, and ambiguity-aware result types.

**Bounded scope:** No database, route, V2-004 receipt mutation, order state change, generated client, runtime registration, or live credential provisioning.

**Architecture:** `RazorpayClient` is the one external-provider port because it has two real consumers for design validation: a standard-library HTTP adapter and a deterministic fake. Credentials are provided per call as already-resolved secret bytes and are never cached globally or logged. Transport outcomes distinguish definitive provider rejection from ambiguous timeout/reset.

**Foundation evidence:** V2-004 supplies request IDs, logging scrubbers, and webhook ingress interfaces. Existing generic `webhooks.HMACVerifier` signs a timestamped payload and is not Razorpay-compatible, so this plan adds Razorpay crypto in `storepayments` rather than changing the generic verifier. V2-048 and PhonePe are forbidden.

**Owning files:**

- Create `services/core/internal/storepayments/razorpay.go`
- Create `services/core/internal/storepayments/razorpay_http.go`
- Create `services/core/internal/storepayments/razorpay_signature.go`
- Create `services/core/internal/storepayments/razorpay_receipt.go`
- Create `services/core/internal/storepayments/razorpay_fake_test.go`
- Create `services/core/internal/storepayments/razorpay_http_test.go`
- Create `services/core/internal/storepayments/razorpay_signature_test.go`
- Create `services/core/internal/storepayments/razorpay_receipt_test.go`
- Create `services/core/internal/storepayments/testdata/razorpay/order-created.json`
- Create `services/core/internal/storepayments/testdata/razorpay/payment-authorized.json`
- Create `services/core/internal/storepayments/testdata/razorpay/payment-captured.json`
- Create `services/core/internal/storepayments/testdata/razorpay/payment-failed.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-pending.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-processed.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-failed.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-concurrent-operation.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-not-found.json`
- Create `services/core/internal/storepayments/testdata/razorpay/refund-duplicate-idempotency.json`
- Create `services/core/internal/storepayments/testdata/razorpay/malformed.json`
- Create `services/core/internal/storepayments/testdata/razorpay/mismatched-facts.json`

## Published Provider Interface

Keep methods limited to the active flows:

- `CreateOrder`
- `FindOrdersByReceipt`
- `FetchOrderPayments`
- `FetchPayment`
- `CreateRefund`
- `FetchRefund`

The HTTP adapter uses Basic Auth over TLS; `POST /v1/orders`; `GET /v1/orders?receipt=...`; `GET /v1/orders/{id}/payments`; `GET /v1/payments/{id}`; `POST /v1/payments/{id}/refund`; and `GET /v1/refunds/{id}`. Refund submission sends a stable `X-Refund-Idempotency` value. Bound response bodies and timeouts using injected `http.Client`; provider HTTP never retries inside the adapter.

Protocol tests must be checked against Razorpay's official [create order](https://razorpay.com/docs/api/orders/create/), [fetch orders by receipt](https://razorpay.com/docs/api/orders/fetch-all/), [fetch order payments](https://razorpay.com/docs/api/orders/fetch-payments/), [fetch payment](https://razorpay.com/docs/api/payments/fetch-with-id/), [Checkout signature](https://razorpay.com/docs/payments/payment-gateway/web-integration/standard/integration-steps/), [webhook signature and duplicate-event](https://razorpay.com/docs/webhooks/validate-test/), [normal refund](https://razorpay.com/docs/api/refunds/create-normal/), and [idempotent refund](https://razorpay.com/docs/api/refunds/normal-refunds-idempotent/?preferred-country=IN) documentation. Pin captured fixtures in this repository so later provider-document drift cannot silently change behavior.

## Task 1: Lock The Provider Contract With Tests

- [ ] Write failing tests for integer subunit amount, `INR`, `partial_payment=false`, unique receipt, one opaque note, account-scoped object refs, and rejection of unknown currency/status.
- [ ] Write failing tests distinguishing `DefinitiveFailure`, `AmbiguousOutcome`, and `VerifiedResult`.
- [ ] Write fixtures for created order, authorized payment, captured payment, failed payment, processed/pending/failed refund, malformed JSON, mismatched account/order/amount/currency, 429, 5xx, timeout, and connection reset.
- [ ] Implement only the narrow data types and fake adapter needed to pass.

## Task 2: Implement Opaque Identity And Signatures

- [ ] Generate receipt as `zpn_` plus the first 32 lowercase hex characters of SHA-256 over `tenant_id + NUL + store_id + NUL + order_id`; assert length 36 and database uniqueness.
- [ ] Put only that receipt in the single provider note `zapna_ref`; never place customer, address, phone, email, tenant name, or raw order ID in notes.
- [ ] Verify checkout signature over `razorpay_order_id + "|" + razorpay_payment_id` with HMAC-SHA256 and `hmac.Equal`.
- [ ] Verify webhook signature over the exact bounded raw body with the configured webhook secret and `hmac.Equal`.
- [ ] Reject missing/malformed/oversized signatures without including signatures or bodies in errors.
- [ ] Generate refund idempotency key from obligation ID and attempt number using a stable opaque digest.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(Receipt|Signature|Idempotency)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 3: Implement The HTTP Adapter

- [ ] Build requests with bounded JSON encoders/decoders, explicit content type, request timeout through context, and no automatic application retry.
- [ ] Classify outcomes per operation and parsed provider proof, never by status code alone. Create-order validation/auth rejection with a complete documented error may be definitive; 408/429/5xx, deadline, EOF, reset, fetch 404, malformed response, and every refund-submit non-success remain ambiguous until query/idempotent replay proves an object state.
- [ ] Release no refund reservation from an HTTP error alone. Only a fetched/provider-returned refund object in the exact terminal `failed` state is `verified_failed`; pending/not-found stays unknown.
- [ ] Require capture proof from fetched payment fields; authorization is never success.
- [ ] On unknown create outcome expose receipt lookup for reconciliation; on unknown refund expose fetch/same-idempotency reconciliation without allocating a new attempt.
- [ ] Scrub all errors to provider status class, operation, request ID, and safe error code. Never log auth headers, secrets, signatures, raw bodies, notes, payment IDs, or refund IDs.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments -run 'TestRazorpayHTTP' -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test ./internal/storepayments -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: fake-server tests prove exact endpoints/headers/body, bounded decoding, signature behavior, ambiguity classification, and zero retries.

## Task 4: Independent Review

- [ ] Ask an independent `gpt-5.6 Luna` reviewer with `xhigh` reasoning to review crypto correctness, constant-time comparison, secret lifetime, HTTP ambiguity, refund idempotency, bounded bodies, PII scrubbing, dependency count, and forbidden provider scope.
- [ ] Fix all valid P0–P2 findings, rerun tests, and record the final `REVIEW_CLEAN` evidence under `docs/release/production-readiness/v2-012/evidence/02-razorpay-adapter/`.

**Acceptance criteria:** All fake-provider tests pass; provider calls cannot occur in a database transaction because the adapter has no transaction dependency; only captured payment is accepted; timeout does not imply failure; no new dependency is added; no sensitive value enters logs or fixtures.

**Dependencies and concurrency:** May run concurrently with Plan 01. Plan 03, Plan 04, and Plan 05 consume the merged port and result types.
