# V2-068 Unregistered HTTP Adapters Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Implement all V2-068/V2-003 HTTP request/response adapters and security checks without editing central route/OpenAPI/runtime files.

**Architecture:** Thin Huma handlers decode/validate input, derive trusted scope and ownership, call `orderroot.Interface`, and map stable problems. They are constructor-tested but deliberately unregistered until Plan 13/15.

**Tech Stack:** Go, Huma v2 DTOs, V2-004 problems/idempotency middleware context, V2-026 authz predicates.

---

## Scope And Ownership

- Create `cart_http.go`, `checkout_http.go`, `orders_http.go`, `facts_http.go`, `http_types.go`, `http_test.go`, and `http_security_test.go` in `internal/orderroot`.
- Implement exactly the fourteen routes/operation IDs/capabilities/idempotency scopes in Plan 00. Do not register them or edit API/runtime/generated files.
- Required skills: Plan 00 defaults plus `codebase-design`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; Luna `xhigh`.
- Depends on Plan 10 and merged V2-026/V2-050 foundations.

## Handler Contract

- Tenant/store/outlet/customer/workload identities come only from authenticated context. Path/query IDs are object selectors, never trusted scope. Customer order routes apply the existing V2-026 customer-ownership predicate using `order_id`; operator scope comes from assigned outlet/store claims.
- Every mutating endpoint requires the exact idempotency scope and canonical body/path/query hash. GETs reject mutation headers only where existing V2-004 policy requires; they never create idempotency rows.
- DTO validation accepts canonical `N.000`, integer paise only in responses, canonical UUIDs, bounded page sizes/cursors, explicit cart revision/quote/order versions, and enum values from Plan 00/V2-003.
- Order lists reuse `internal/pagination` and the existing runtime cursor secret: default limit `25`, maximum `100`, cursor maximum `2048` bytes, maximum age `24h`, operation IDs from Plan 00, tenant hash from trusted scope, and stable keyset tuple `created_at DESC, order_id DESC`. `FilterHash` binds route audience plus trusted tenant/store/outlet/customer identity; no list filter beyond cursor/limit is introduced. Use `pagination.NormalizeLimit`, `EncodeCursor`, and `DecodeCursor`; never add an unsigned cursor or secret.
- For idempotent mutations, the domain returns `SealedResponse` already stored in the transaction; the handler sets only permitted stable headers and writes its exact status/body without reserialization. GET results and pre-domain validation failures use the same canonical package envelope functions but are not transaction-completed. Domain problems carry safe `current_facts`; unexpected errors become generic internal problems and structured safe logs.
- Internal fact routes authenticate trusted workload capability, require source fact ID/version/type, and reject customer/operator sessions. Raw delivery/receiver/provider payloads never enter log, metric, audit label, or error detail.
- The two internal fact routes require `X-Internal-API-Version: 1` through the existing V2-050 internal-version middleware. Missing or unsupported values return the existing `api.internal_version_unsupported` problem with status `426` before trusted actor/object/capability authorization, strict producer decoding, V2-004 idempotency, or handler execution. Constructor tests wrap both handlers in this exact outer middleware and assert zero resolver, authorizer, `Store.Begin`, audit, or service calls on version failure.

## Tasks

After every operation-specific micro-step below run `Push-Location services/core; go test ./internal/orderroot -run '^TestHTTP_V2068$' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`. `TestHTTP_V2068` is table-driven with the fourteen exact operation IDs, so RED names the current subtest and absent DTO/constructor/validation branch; GREEN is exit `0`. Never accept repository-root `go.mod` failure as RED.

### Exact DTO and adapter content

Create `http_types.go` with these request shapes. Scope fields are intentionally absent. Each body is decoded from `http.MaxBytesReader(w, r.Body, 64<<10)`, permits one JSON value, calls `DisallowUnknownFields`, and requires the next decode to return `io.EOF`.

```go
type SetCartLineRequest struct { Quantity string `json:"quantity"`; ExpectedCartRevision uint64 `json:"expected_cart_revision"` }
type ReconcileCartRequest struct { ExpectedCartRevision uint64 `json:"expected_cart_revision"` }
type PreviewCheckoutRequest struct {
	ExpectedCartRevision uint64 `json:"expected_cart_revision"`
	CustomerContextVersion uint64 `json:"customer_context_version"`
	FulfilmentMode string `json:"fulfilment_mode"`
	SlotID string `json:"slot_id"`
	SlotVersion uint64 `json:"slot_version"`
}
type AdmitOrderRequest struct { QuoteID string `json:"quote_id"`; SlotID string `json:"slot_id"`; ExpectedQuoteVersion uint64 `json:"expected_quote_version"`; PaymentMode string `json:"payment_mode"`; CustomerContextVersion uint64 `json:"customer_context_version"`; ServiceabilityVersion *uint64 `json:"serviceability_version,omitempty"`; SlotVersion uint64 `json:"slot_version"` }
type CancelOrderRequest struct { ExpectedOrderVersion uint64 `json:"expected_order_version"` }
type ReorderRequest struct { ExpectedCartRevision uint64 `json:"expected_cart_revision"` }
type FactInput struct { SourceFactID string `json:"source_fact_id"`; SourceAggregateID string `json:"source_aggregate_id"`; SourceVersion uint64 `json:"source_version"`; ExpectedOrderVersion uint64 `json:"expected_order_version"`; OccurredAt time.Time `json:"occurred_at"`; VerifiedAt *time.Time `json:"verified_at,omitempty"`; ReasonCode string `json:"reason_code,omitempty"` }
type PaymentFactInput struct { Kind orderlifecycle.PaymentFactKind `json:"kind"`; AmountPaise int64 `json:"amount_paise"`; RefundedPaise int64 `json:"refunded_paise"` }
type ApplyPaymentFactRequest struct { FactInput; Fact PaymentFactInput `json:"fact"` }
type PickingFactInput struct { Kind orderlifecycle.PickingFactKind `json:"kind"`; LineID string `json:"line_id,omitempty"`; Revision uint64 `json:"revision,omitempty"` }
type DeliveryFactInput struct { Kind orderlifecycle.DeliveryFactKind `json:"kind"` }
type PickupFactInput struct { Kind orderlifecycle.PickupFactKind `json:"kind"` }
type ApplyFulfilmentFactRequest struct { FactInput; Picking *PickingFactInput `json:"picking,omitempty"`; Delivery *DeliveryFactInput `json:"delivery,omitempty"`; Pickup *PickupFactInput `json:"pickup,omitempty"` }
type HTTPDependencies struct {
	Service Interface
	ResolveCustomer func(*http.Request) (CustomerScope,error)
	ResolveOperator func(*http.Request) (Scope,error)
	ResolveWorkload func(*http.Request) (Scope,error)
	Authorize func(context.Context,string,string) error
	PaginationSecret []byte
}
```

Create one returned handler per operation ID with this exact constructor surface; Plan 15 registers these values and nothing else:

```go
type HTTPAdapters map[string]http.Handler
func NewHTTPAdapters(d HTTPDependencies) (HTTPAdapters,error) {
	if d.Service==nil || d.ResolveCustomer==nil || d.ResolveOperator==nil || d.ResolveWorkload==nil || d.Authorize==nil || len(d.PaginationSecret)==0 { return nil,errors.New("orderroot HTTP dependency missing") }
	a:=HTTPAdapters{}
	a["getCustomerCart"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"cart.read",""); if !ok{return}; v,e:=d.Service.GetCart(r.Context(),GetCartQuery{CustomerScope:s}); writeRead(w,r,v,e) })
	a["setCustomerCartLine"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"cart.write",""); if !ok{return}; var b SetCartLineRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.SetCartLine(r.Context(),SetCartLineCommand{CustomerScope:s,ListingID:chi.URLParam(r,"listing_id"),Quantity:b.Quantity,ExpectedCartRevision:b.ExpectedCartRevision}); writeCartMutation(w,r,v,e) })
	a["reconcileCustomerCart"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"cart.write",""); if !ok{return}; var b ReconcileCartRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.ReconcileCart(r.Context(),ReconcileCartCommand{CustomerScope:s,ExpectedCartRevision:b.ExpectedCartRevision}); writeCartMutation(w,r,v,e) })
	a["previewCustomerCheckout"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"checkout.preview",""); if !ok{return}; var b PreviewCheckoutRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.PreviewCheckout(r.Context(),PreviewCheckoutCommand{CustomerScope:s,ExpectedCartRevision:b.ExpectedCartRevision,CustomerContextVersion:b.CustomerContextVersion,FulfilmentMode:b.FulfilmentMode,SlotID:b.SlotID,SlotVersion:b.SlotVersion}); writeQuoteMutation(w,r,v,e) })
	a["getCustomerCheckoutPaymentMethods"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"checkout.read",""); if !ok{return}; v,e:=d.Service.PaymentMethods(r.Context(),PaymentMethodsQuery{CustomerScope:s,QuoteID:r.URL.Query().Get("quote_id")}); writeRead(w,r,v,e) })
	a["createCustomerOrder"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"order.create",""); if !ok{return}; var b AdmitOrderRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.AdmitOrder(r.Context(),AdmitOrderCommand{CustomerScope:s,QuoteID:b.QuoteID,SlotID:b.SlotID,PaymentMode:b.PaymentMode,ExpectedQuoteVersion:b.ExpectedQuoteVersion,CustomerContextVersion:b.CustomerContextVersion,ServiceabilityVersion:b.ServiceabilityVersion,SlotVersion:b.SlotVersion}); writeAdmitMutation(w,r,v,e) })
	a["listCustomerOrders"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=customerScope(w,r,d,"order.read",""); if !ok{return}; q,ok:=orderListQuery(w,r,s.Scope,"customer:"+s.CustomerID,d.PaginationSecret); if !ok{return}; q.CustomerScope=s; v,e:=d.Service.ListOrders(r.Context(),q); writeRead(w,r,v,e) })
	a["getCustomerOrder"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=customerScope(w,r,d,"order.read",id); if !ok{return}; v,e:=d.Service.GetOrder(r.Context(),GetOrderQuery{CustomerScope:s,OrderID:id}); writeRead(w,r,v,e) })
	a["cancelCustomerOrder"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=customerScope(w,r,d,"order.cancel",id); if !ok{return}; var b CancelOrderRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.CancelOrder(r.Context(),CancelOrderCommand{CustomerScope:s,OrderID:id,ExpectedOrderVersion:b.ExpectedOrderVersion}); writeOrderMutation(w,r,v,e) })
	a["reorderCustomerOrder"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=customerScope(w,r,d,"order.reorder",id); if !ok{return}; var b ReorderRequest; if !decodeBody(w,r,&b){return}; v,e:=d.Service.Reorder(r.Context(),ReorderCommand{CustomerScope:s,OrderID:id,ExpectedCartRevision:b.ExpectedCartRevision}); writeCartMutation(w,r,v,e) })
	a["listOperatorOrders"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ s,ok:=operatorScope(w,r,d,"order.operator.read",""); if !ok{return}; q,ok:=orderListQuery(w,r,s,"operator",d.PaginationSecret); if !ok{return}; q.CustomerScope=CustomerScope{Scope:s}; q.Operator=true; v,e:=d.Service.ListOrders(r.Context(),q); writeRead(w,r,v,e) })
	a["getOperatorOrder"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=operatorScope(w,r,d,"order.operator.read",id); if !ok{return}; v,e:=d.Service.GetOrder(r.Context(),GetOrderQuery{CustomerScope:CustomerScope{Scope:s},OrderID:id,Operator:true}); writeRead(w,r,v,e) })
	a["applyInternalOrderPaymentFact"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=workloadScope(w,r,d,"order.payment_fact.apply",id); if !ok{return}; var b ApplyPaymentFactRequest; if !decodeBody(w,r,&b){return}; if !requireAuthorizedPaymentProducerContext(r,s,id,b){return}; meta:=paymentMetadata(s,b.FactInput); fact:=orderlifecycle.PaymentFact{Kind:b.Fact.Kind,AmountPaise:b.Fact.AmountPaise,RefundedPaise:b.Fact.RefundedPaise}; v,e:=d.Service.ApplyPaymentFact(r.Context(),ApplyPaymentFactCommand{Scope:s,OrderID:id,Fact:orderlifecycle.PaymentCommand{Kind:orderlifecycle.PaymentApplyFact,Meta:meta,Fact:&fact}}); writeOrderMutation(w,r,v,e) })
	a["applyInternalOrderFulfilmentFact"]=http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){ id:=chi.URLParam(r,"order_id"); s,ok:=workloadScope(w,r,d,"order.fulfilment_fact.apply",id); if !ok{return}; var b ApplyFulfilmentFactRequest; if !decodeBody(w,r,&b) || !exactlyOneFulfilment(b) { writeCanonicalProblem(w,r,400,"request.validation_failed",nil); return }; producer:=producerV2016Picking; if b.Delivery!=nil { producer=producerV2028Delivery } else if b.Pickup!=nil { producer=producerV2016Pickup }; if !requireAuthorizedFulfilmentProducerContext(r,s,id,producer,b) { return }; meta:=fulfilmentMetadata(s,b.FactInput,producer); cmd:=ApplyFulfilmentFactCommand{Scope:s,OrderID:id}; if b.Picking!=nil { cmd.Picking=&orderlifecycle.PickingCommand{Meta:meta,Fact:orderlifecycle.PickingFact{Kind:b.Picking.Kind,LineID:b.Picking.LineID,Revision:b.Picking.Revision}} } else { f:=orderlifecycle.FulfilmentCommand{Meta:meta}; if b.Delivery!=nil { f.Delivery=&orderlifecycle.DeliveryFact{Kind:b.Delivery.Kind} } else { f.Pickup=&orderlifecycle.PickupFact{Kind:b.Pickup.Kind} }; cmd.Fulfilment=&f }; v,e:=d.Service.ApplyFulfilmentFact(r.Context(),cmd); writeOrderMutation(w,r,v,e) })
	return a,nil
}
func exactlyOneFulfilment(b ApplyFulfilmentFactRequest) bool { n:=0; if b.Picking!=nil{n++}; if b.Delivery!=nil{n++}; if b.Pickup!=nil{n++}; return n==1 }
```

`writeCartMutation`, `writeQuoteMutation`, `writeOrderMutation`, and `writeAdmitMutation` all call this one byte-preserving primitive; do not retain the older undefined `mapOrderrootError` fragment:

```go
func writeSealed(w http.ResponseWriter,r *http.Request,sealed SealedResponse,err error) {
	if err!=nil { writeDomainProblem(w,r,err); return }
	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(sealed.StatusCode)
	_,_=w.Write(sealed.Body)
}
func writeDomainProblem(w http.ResponseWriter,r *http.Request,err error) {
	var p *DomainError
	if !errors.As(err,&p) { writeCanonicalProblem(w,r,500,"system.internal",nil); return }
	writeCanonicalProblem(w,r,p.StatusCode,p.Code,p.SafeFacts)
}
```

The outer runtime chain resolves trusted claims and calls `Authorize(ctx, capability, objectID)` before V2-004. The four handler scope helpers only consume the immutable `AuthorizedRouteContext` established by that chain and verify its exact operation, actor, tenant/store/outlet/customer or workload scope, capability, object ID, and resolver result; they never call a mutable external authorizer after idempotency begins. Missing authentication emits `auth.missing`, capability denial emits `auth.capability_denied`, and ownership concealment emits `object.not_found` from the outer chain. Plan 11 constructor tests wrap handlers in that exact pre-idempotency authorization harness. `writeDomainProblem` preserves the domain mapping table exactly: `object.version_conflict=409` with retryable true, and `state.invalid_transition`, `order.cancellation_window_closed`, and `order.action_disabled` each equal `409` and non-retryable. Table-driven tests pass each V2-003 rejection through the real service adapter and assert code, status, safe facts, route metadata, and no accidental `500`. `orderListQuery` uses `pagination.NormalizeLimit(raw,25,100)`, rejects cursor length above `2048`, computes `pagination.FilterHash` from audience plus trusted tenant/store/outlet/customer IDs, and calls existing `DecodeCursor` with maximum age `24*time.Hour`; its encoder uses the last row's `CreatedAt` and `ID`. These exact calls are asserted in `http_security_test.go` rather than reimplemented.

The pre-idempotency producer middleware invokes the existing V2-026 authorizer for closed capability `order.payment_fact.v2_012.apply` against the trusted actor/order after strict decode; the generic `order.payment_fact.apply` capability never implies it. Only then does `paymentMetadata` fix `Producer="v2-012"`. `fulfilmentMetadata` receives an exact enum derived before the call (`producerV2016Picking`, `producerV2016Pickup`, or `producerV2028Delivery`), never a boolean; it fixes the matching producer string. The middleware maps those enums respectively to `order.fulfilment_fact.picking.apply`, `order.fulfilment_fact.pickup.apply`, and `order.fulfilment_fact.delivery.apply`, then invokes the existing V2-026 authorizer against the trusted actor/order. It is the sole mutable external producer authorizer; denial emits `auth.capability_denied` before V2-004 and uses the existing V2-026 route-authorization audit writer to record exactly one protected `authorization.route.denied` event with the trusted operation/object/capability classification and its required trusted `security.Actor.ID` in `audit.Entry.ActorID`. That protected audit field remains under the foundation retention/access policy and is never substituted with the orderroot actor digest. Actor ID is forbidden from the HTTP response, application logs, and audit `SafeDiff`; request body, source fact, raw idempotency key, and provider data are forbidden from every denial surface. The path never emits a mutation-success/domain audit. Denial never calls `ApplyPaymentFact` or `ApplyFulfilmentFact`. The already-completed ordinary object resolver may have made its required scoped `GetOrder` read first. Both metadata helpers construct the command's one nested authoritative value from the single `FactInput`: source ID/version, order version, times, reason, and trusted `Scope.ActorType`/`ActorIDDigest`; neither accepts producer, actor, request, tenant, store, outlet, or a second metadata object from JSON. Tests reject a generic-only or non-V2-012 payment workload; picker-as-delivery, rider-as-picking, rider-as-pickup, and generic-only fulfilment workloads; more or fewer than one fulfilment payload; missing verified payment time; mismatched source aggregate/order path; and spoofed metadata keys as unknown fields.

Because V2-004 may return completed stored bytes without invoking the handler, expose `FactRouteProducerAuthorizationMiddleware(operationID,deps)` from the same orderroot HTTP package and install it in Plan 15 after ordinary trusted object/capability authorization but before idempotency. It applies only to `applyInternalOrderPaymentFact` and `applyInternalOrderFulfilmentFact`. Using the existing bounded request-body limit, it reads the exact raw body bytes once, rejects oversize/non-JSON/unknown fields/trailing JSON, strictly decodes the matching DTO, derives the fixed payment producer or exactly-one fulfilment producer solely from that DTO, authorizes the corresponding closed producer capability against the already trusted actor and resolved order, then restores the exact original bytes for V2-004 request hashing and handler decoding. On success it stores immutable `AuthorizedFactRouteContext` `{operation_id,actor_digest,tenant_id,store_id,outlet_id,order_id,generic_capability,producer,producer_capability,body_sha256}`; it never stores raw body bytes, accepts a caller-selected capability, or changes the canonical request hash. The generic and producer middlewares jointly validate the complete context before `Store.Begin` or idempotency lookup; the required prior resolver `GetOrder` is permitted. The handler decodes the restored business DTO once and consumes that immutable context to construct metadata; it does not re-call any external authorizer or make a second denial decision after V2-004 begins. `requireAuthorizedPaymentProducerContext` and `requireAuthorizedFulfilmentProducerContext` are typed context accessors whose operation/producer/body type is fixed by construction, not response-writing authorization checks. Thus first execution and every completed replay re-evaluate all current external authorization before stored bytes can short-circuit, while domain coordinate/version validation remains inside the mutation transaction.

```go
type factProducer string
const ( producerV2016Picking factProducer="v2-016:picking"; producerV2016Pickup factProducer="v2-016:pickup"; producerV2028Delivery factProducer="v2-028:delivery" )
func lifecycleMetadata(s Scope,in FactInput,producer string) orderlifecycle.FactMetadata { return orderlifecycle.FactMetadata{FactID:in.SourceFactID,Producer:producer,SourceAggregateID:in.SourceAggregateID,SourceVersion:in.SourceVersion,ExpectedOrderVersion:in.ExpectedOrderVersion,OccurredAt:in.OccurredAt,VerifiedAt:in.VerifiedAt,ActorKind:s.ActorType,ActorIDDigest:s.ActorIDDigest,ReasonCode:in.ReasonCode} }
func paymentMetadata(s Scope,in FactInput) orderlifecycle.FactMetadata { return lifecycleMetadata(s,in,"v2-012") }
func fulfilmentMetadata(s Scope,in FactInput,p factProducer) orderlifecycle.FactMetadata { producer:="v2-016"; if p==producerV2028Delivery { producer="v2-028" }; return lifecycleMetadata(s,in,producer) }
```

Inside `FactRouteProducerAuthorizationMiddleware`, payment authorization is the fixed one-line `Authorize(ctx,"order.payment_fact.v2_012.apply",orderID)` call; it accepts no producer string or body-selected capability. The handler-side typed accessors never call `Authorize`.

Checkout/admission validation requires `serviceability_version != nil && *serviceability_version > 0` and a quote `serviceability` snapshot for delivery; pickup requires both absent. OpenAPI uses `oneOf`/conditional examples for those two modes and does not serialize a zero placeholder.

For each of the fourteen routes, repeat these five micro-steps before starting the next route:

- [ ] Add one named metadata/DTO test in `http_test.go`; run the self-contained command above and record undefined-handler RED.
- [ ] Add only that request/response DTO and constructor in its exact route-family file; rerun the named test until decode/validation GREEN.
- [ ] Add one trusted-scope/capability/object-ownership rejection in `http_security_test.go`; run RED; add only the existing V2-026 predicate/context mapping; run GREEN. For each internal fact operation add pre-idempotency middleware cases for strict decode, exact raw-body restoration/hash, immutable authorization context, handler revalidation, and zero `Store.Begin` on denial.
- [ ] Add idempotency scope/fingerprint assertion for mutations or signed pagination assertion for list routes; run RED; wire the existing foundation primitive; run GREEN.
- [ ] Add exact sealed-response byte assertion for mutations (or canonical read envelope for GET); implement only the final write and rerun GREEN.

- [ ] Add pagination RED/GREEN cases for default/max limit, 2049-byte cursor rejection, signature tamper, tenant/audience/filter mismatch, 24h expiry boundary, and duplicate-free `(created_at, order_id)` pages.
- [ ] Run the full HTTP/security/stored-response group, vet, security gate, and diff check separately before commit.

- [ ] **Task 1: Add table-driven failing adapter tests.** For each route assert method/path/operation ID metadata, DTO validation, trusted-context mapping, capability/object predicate, idempotency scope, status/problem, response schema, and no service call on rejected input.
- [ ] **Task 2: Implement DTOs and thin handlers.** One constructor per route family receives `orderroot.Interface`; no handler owns SQL, transaction, business decision, clock, provider, retry, or success serializer. For mutations call the interface, then write `SealedResponse.StatusCode` and `.Body` unchanged.
- [ ] **Task 3: Add adversarial security/privacy tests.** Attempt body tenant/customer/store override, another customer's order, operator outside assigned outlet, replay with changed body/path, invalid quantity/version/cursor, internal fact from customer token, and PII-bearing injected errors. For both first execution and completed stored-response replay, revoke or substitute the closed V2-012 payment capability and each V2-016 picking/pickup and V2-028 delivery capability while leaving the generic capability present; permit exactly the required prior scoped resolver `GetOrder`, then assert denial, exactly one protected pre-idempotency `authorization.route.denied` audit using the existing writer and required trusted `ActorID`, zero `Store.Begin`/`ApplyPaymentFact`/`ApplyFulfilmentFact`/domain-success audit, and no stored bytes returned. Assert ActorID is absent from response/log/`SafeDiff`, and request/source fact, raw idempotency key, and provider content are absent from every denial surface.
- [ ] **Task 4: Prove adapter/domain byte identity.** Use the existing V2-004 middleware harness to verify first success and replay return identical status/body and identical application headers after removing the explicit replay-only set. The first response must omit `X-Zapna-Idempotency-Replayed`/`Idempotency-Replayed`; replay must set both to `true` and may add only headers returned by configured `ReplayHeaders`. Assert no other header differs.
- [ ] **Task 5: Verify and commit.** Commit only `internal/orderroot/*http*` files with `git commit -m "feat(v2-068): add orderroot http adapters"`.

## Verification

```powershell
Push-Location services/core
go test ./internal/orderroot -run 'TestHTTP|TestRouteAdapter|TestHandlerSecurity|TestStoredResponse' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/orderroot
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-068 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
```

Expected: exit `0`, fourteen adapters exist but no runtime route is registered, security tests fail closed, and no sensitive value appears. Plan 12 must approve.
