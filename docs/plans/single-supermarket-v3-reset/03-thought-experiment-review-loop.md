# Thought-Experiment Review Loop

## Purpose

This is the review stage for the one-supermarket reset. Every rewritten spec must survive the same end-to-end flow before it is handed to implementation planning.

The loop is deliberately strict: if a thought experiment exposes a contradiction, fix the spec text and run the loop again. Do not explain around contradictions in summaries.

## Review Loop

1. Build the spec map.
   - Every spec must be classified as `keep foundation`, `rewrite for Phase 1`, `preserve long-term app vision`, `merge into another Phase 1 spec`, `defer Phase 2`, `future reference`, or `reject active scope`.
2. Build the flow map.
   - Stock upload -> parse/stage -> Gemini suggestions -> operator approval -> publish catalog/stock -> customer order -> manual/Razorpay payment -> picker -> rider -> operator board.
3. For each rewritten spec, mark owned records, APIs, roles, flags, app surfaces, verification evidence, and explicit non-goals.
4. Check the invariants.
5. Run the thought experiments.
6. Fix contradictions in specs.
7. Repeat until every thought experiment has one clear answer.
8. Send to independent review. Conditional approval is a block.

## Invariants

- Completed foundation stays active: `V2-001`, `V2-004`, `V2-050`, and `V2-026`. V2-048 remains partial/non-default and is not a Phase 1 dependency.
- Phase 1 is a one-supermarket vertical slice.
- Mobile app long-term vision is preserved.
- Customer, picker, rider, and operator surfaces are Phase 1 surfaces.
- Checkout uses Zapna published catalog and stock.
- POS/source files are import evidence, not checkout authority.
- Gemini suggestions never publish directly.
- Backend owns order, payment, assignment, pick, pack, delivery, and publish state.
- Apps use generated clients and request transitions; they do not invent state.
- Razorpay naming is active for prepaid; PhonePe and multi-provider naming are inactive.
- Manual fallback is allowed when the operator flow owns it clearly.
- Phase 2 POS read/writeback is deferred and cannot block Phase 1.
- Flags can disable unsafe new actions but cannot weaken tenant isolation, RLS, auth, audit, idempotency, or privacy.
- No placeholders or vague future promises in production-facing spec text.

## Required Thought Experiments

1. A supermarket uploads an Excel sheet with duplicate item names, missing barcodes, mixed languages, stale quantities, and columns named `Rate`, `Bal`, and `ItemDesc`.
2. Gemini maps `Dove 100g` to the wrong unit, category, or duplicate SKU.
3. Operator rejects half the staged rows and publishes only accepted rows.
4. Published stock says four units, but customer tries to order five.
5. Customer places an order while a new stock import is being reviewed.
6. Razorpay client callback is delayed, duplicated, or arrives after the webhook.
7. Manual/cash payment mode is selected instead of prepaid.
8. Customer app, picker app, and rider app disagree about the order state.
9. Picker cannot find one paid item after fulfillment starts.
10. Picker adds a manual substitution note without full substitution automation.
11. Rider is unavailable after order is packed.
12. Operator pauses new ordering while existing orders must remain visible and recoverable.
13. Address is outside the service area or on the boundary of a delivery area.
14. Search returns a stale, hidden, or out-of-stock listing.
15. Customer, operator, picker, rider, owner, or support actor attempts a forbidden action.
16. Phase 2 POS writeback fails after Zapna order succeeds.
17. A rewritten spec accidentally reintroduces Frappe, ERPNext, POSNext, generic BYO ERP, connector marketplace, ONDC, 3PL, or legacy payment-provider naming.
18. A feature flag is disabled during an incident and must stop new unsafe actions without hiding existing orders, audit trails, support visibility, or repair paths.

## Review Output Shape

```text
Findings
- [P0/P1/P2] spec-path - Finding title
  Class: phase1_contradiction | deferred_scope_leak | missing_thought_experiment | foundation_regression | app_vision_regression | verification_gap
  Evidence: exact spec section or plan line
  Required fix: ...

Thought Experiments
- TE-01 messy stock sheet: pass/block, notes
- TE-02 wrong Gemini mapping: pass/block, notes
...

Verdict
production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY
```

## Local Self-Check Before Independent Review

- [ ] No app spec reduces `V2-010`, `V2-015`, or `V2-016` long-term product scope.
- [ ] Phase 1 still proves upload through delivered order.
- [ ] No Phase 2 POS writeback requirement blocks customer ordering.
- [ ] No old lean-MVP text still says picker/rider/payment are deferred for the current reset.
- [ ] Every mutating flow has an idempotency owner.
- [ ] Every human action has a role/capability owner.
- [ ] Every AI suggestion has a human/backend approval gate.
- [ ] Every payment state transition is backend-owned.
- [ ] Every app state conflict resolves from backend state.
- [ ] Every deferred feature is named as deferred, not vaguely promised.

