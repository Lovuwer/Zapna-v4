# V2-068 Cart, Quote, And Payment Methods Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Implement one active server cart, explicit reconciliation, immutable quote calculation, and safe payment-method eligibility as independently testable orderroot behavior.

**Architecture:** Pure decision functions accept authoritative catalog/customer/serviceability/window/config/payment facts; the private `cart_postgres.go` and `quote_postgres.go` adapters perform their owned mutations through `db.WithTenant`. Quote creation does not reserve stock or capacity.

**Tech Stack:** Go, pgx, V2-004 tenant/idempotency, V2-024 snapshot validator, V2-039 three-value commercial contract.

---

## Scope And Dependencies

- Create `services/core/internal/orderroot/cart.go`, `cart_test.go`, `cart_postgres.go`, `cart_postgres_test.go`, `cart_postgres_integration_test.go`, `quote.go`, `quote_test.go`, `quote_postgres.go`, `quote_postgres_test.go`, `quote_postgres_integration_test.go`, `payment_methods.go`, and `payment_methods_test.go`; consume `services/core/internal/orderroot/testdata/v2_068_cart_quote_cases.json` without editing other fixtures.
- No route registration, handler, migration, stock commitment, order admission, provider call, or upstream business algorithm.
- Required skills: Plan 00 defaults plus `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`.
- Depends on Plan 02; Postgres tests also depend on Plan 04. May proceed in parallel with Plans 03/07 but must rebase after Plan 03 before integration tests.
- Delivery cases are compile-time/data-contract blocked until merged V2-067 and V2-014 facts exist. Window selection is blocked until V2-071 merges. Razorpay eligibility is false until V2-012 publishes merged active-provider configuration facts. Pickup/pay-at-pickup may activate only after merged V2-071 selection facts.

## Exact Behavior

- `SetCartLine` locks the active cart, requires expected revision, validates authoritative V2-024 facts for every resulting line, removes zero quantity, caps to current addable whole-pack stock, writes the Plan 01 canonical reconciliation digest, increments revision exactly once, and completes stored idempotency in the same transaction.
- `ReconcileCart` explicitly applies current listing/addability/price/stock facts, removes or caps invalid lines, returns the resulting authoritative cart, and writes its canonical reconciliation digest with the single revision increment; reads never silently mutate. `GetCart` recomputes the digest from current facts without writing and sets `RequiresReconcile` on mismatch.
- `PreviewCheckout` requires reconciled current revision, takes no locks that imply reservation, and after its quote/cart serialization lock acquires the shared `orderroot_lock_commercial_revision` advisory lock before reading or freezing commercial facts. It recomputes the Plan 01 reconciliation digest from authoritative listing/price/stock facts after locking and returns `cart.reconcile_required` on mismatch before quote creation. It then freezes line math/config/address/serviceability/window versions, uses server time, and completes idempotency with the immutable quote response. Because the accepted spec requires expiry but publishes no lifetime, Plan 05 is blocked until a reviewed spec amendment names the exact quote lifetime; do not invent a constant or deployment setting in code.
- Calculation order is line subtotal sum, minimum check, delivery fee rule (pickup zero; delivery free at threshold), then total. Every multiply/add is overflow checked in integer paise.
- `PaymentMethods` revalidates quote expiry/consumption and returns explicit enabled/disabled entries for `razorpay`, `cod`, and `pay_at_pickup`. Mode/guard/provider eligibility is deterministic; it never contacts Razorpay.
- Missing commercial configuration, selected-address/serviceability facts for delivery, or payment-provider eligibility fails closed. No production default is hardcoded.
- Each payment row is `{mode, enabled, disabled_reason}`. `disabled_reason` is empty when enabled and otherwise exactly one of `guard_disabled`, `provider_configuration_unavailable`, `fulfilment_mode_incompatible`, or `quote_stale`.
- Quote `blockers[]` contains `{kind, refetch_required}` with kind exactly one of `cart_reconcile_required`, `minimum_not_met`, `catalog_refetch_required`, `customer_context_refetch_required`, `serviceability_refetch_required`, `window_refetch_required`, or `payment_methods_refetch_required`. No free-text/provider reason crosses the boundary.

## Tasks

After every pure/unit micro-step run `Push-Location services/core; go test ./internal/orderroot -run 'TestCart|TestQuote|TestPayment|TestReconcile' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; after every persistence micro-step run `Push-Location services/core; go test -tags=integration ./internal/orderroot -run 'TestCart|TestQuote|TestPayment|TestReconcile' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`. RED must name the just-missing rule/store behavior; GREEN is exit `0`.

Quote preview preserves one current quote per cart. After V2-004 idempotency, select the current quote for the cart `FOR UPDATE`; if it exists and its complete canonical input fingerprint plus expiry are unchanged, replay it. Otherwise lock the cart, re-read the current-quote row, allocate the replacement ID, transition the old row null-to-superseded with that ID, and then insert the replacement in the same transaction. The self-FK is deferred so commit validates the target after the partial unique index has been freed; rollback restores the old current row. If no current row existed, the cart lock serializes competing creators before the second lookup/insert. The partial unique index `checkout_quote_one_current_per_cart_idx` is the final invariant. Tests cover two concurrent first previews, changed-fact replacement, unchanged replay, expired replacement, deferred-FK commit, and rollback leaving the prior quote current.

Implement these exact pure seams and drive one case at a time:

```go
func DecideCartLine(current Cart, command SetCartLineCommand, listing CatalogListingFact) (CartDecision, error)
func DecideReconciliation(current Cart, listings []CatalogListingFact) (ReconcileDecision, error)
func ReconciliationDigest(current Cart, listings []CatalogListingFact) ([32]byte, error)
func CalculateQuote(facts QuoteFacts) (CheckoutQuote, error)
func DecidePaymentMethods(facts PaymentMethodFacts) PaymentMethods
```

- [ ] Add `TestDecideCartLine_RevisionConflict`; run RED; add only expected-revision comparison; run GREEN.
- [ ] Add/remove-zero/non-addable/cap cases one test at a time; after each RED add one branch and rerun that named case.
- [ ] Add `TestDecideReconciliation` subcases price-change, cap, removal, no-change separately; implement one delta kind per GREEN.
- [ ] Add canonical reconciliation-digest cases one at a time: empty cart, input-order independence, each exact field change, MRP absent/present separation, missing/duplicate listing facts, and malformed/overflowing values. Implement only the Plan 01 length-prefixed SHA-256 encoder, never JSON or delimiter concatenation.
- [ ] Add quote arithmetic cases minimum-below, threshold-below, threshold-equal, pickup-zero-fee, absent-MRP, add-overflow, multiply-overflow separately. Add only checked integer operations needed by each case.
- [ ] Add one test for each exact blocker/refetch enum and each payment disabled reason; implement closed switches with no default free text.
- [ ] Add one TTL-boundary RED only after the spec amendment supplies the duration; encode the duration as one typed constructor argument and reject zero/negative. Do not read process environment in pure code.
- [ ] In `cart_postgres_test.go`, add one fake transaction event assertion at a time: V2-004 idempotency row lock, cart/quote row lock, shared commercial advisory lock for preview, mutation, audit, sealed response, idempotency completion, commit/publication. The idempotency lock is the first SQL statement for `SetCartLine`, `ReconcileCart`, and `PreviewCheckout`; preview then serializes the quote/cart and calls `orderroot_lock_commercial_revision` before reading commercial facts. Add one exact trace test per command and reject any transaction whose order differs. Implement the corresponding private method and rerun.
- [ ] In `cart_postgres_integration_test.go`, create barrier-controlled same-key replay and different-key revision races; in `quote_postgres_integration_test.go`, create same-key replay, different-key preview, and exact `TestPostgresQuoteCommercialActivationVersusPreview`. Run RED; add V2-004-first locking followed by the owned cart/quote `FOR UPDATE` and preview's shared commercial advisory lock before its commercial read; rerun GREEN. Assert one same-key winner/replay with identical bytes, one different-key domain winner, no lock inversion, and no partial write. The named activation-versus-preview test proves either the revision-N quote commits before activation or preview freezes revision N+1; an already-stale newly committed quote is forbidden. Add read/preview digest-drift cases for listing addability, price/MRP, catalog version, stock version, and quantity; reads set `RequiresReconcile` without mutation and preview returns `cart.reconcile_required` without inserting a quote. Repeat quote immutability and completion-failure rollback in the quote file.
- [ ] Gofmt, run focused tests, run the live group, then full package test; record each exit before commit.

- [ ] **Task 1: Add failing fixture-driven pure tests.** Cover active-cart uniqueness, revision conflicts, removal, quantity cap, non-addable listing, explicit reconciliation deltas, exact quote math at/free/below thresholds, overflow, the amended exact expiry boundary, each guard/mode combination, and all stable problems.
- [ ] **Task 2: Implement pure decisions.** Add only functions required by tests: `DecideCartLine`, `DecideReconciliation`, `ReconciliationDigest`, `CalculateQuote`, `DecidePaymentMethods`. Consume the merged V2-024 eligibility/checked-whole-pack seam; accept upstream facts rather than reproduce them.
- [ ] **Task 3: Add failing Postgres transaction tests.** Prove tenant/customer ownership, authoritative reconciliation-digest storage/recomputation, read-only drift signaling, preview drift rejection, V2-004 idempotency row as the first SQL lock for every mutation, preview's quote/cart-then-commercial-advisory-lock order, exact `TestPostgresQuoteCommercialActivationVersusPreview` execution, two concurrent expected revisions (one success/one `cart.revision_conflict`), same-key concurrent replay byte identity, quote immutability, and rollback when idempotency completion fails.
- [ ] **Task 4: Implement private Postgres adapters.** Use one `db.WithTenant` per mutation; acquire the already-started V2-004 idempotency row lock first, then the cart/quote row with `FOR UPDATE`; preview next calls the shared `orderroot_lock_commercial_revision` function before reading commercial facts. Call `PrepareStoredResponseCompletion`, `CompleteStoredResponseTx`, commit, then `CommitStoredResponseCompletion`. Reads use tenant scope and never mutate.
- [ ] **Task 5: Verify and commit.** Commit only Plan 05 files with `git commit -m "feat(v2-068): add cart and quote decisions"`.

## Verification

```powershell
Push-Location services/core
go test ./internal/orderroot -run 'Test(Cart|Reconcile|Quote|PaymentMethods)' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/orderroot -run 'TestPostgres(Cart|Quote)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

Expected: all exit `0`; money/quantity boundaries and concurrent revisions are deterministic; no quote creates a hold, commitment, booking, or provider request. Plan 06 must approve the slice.
