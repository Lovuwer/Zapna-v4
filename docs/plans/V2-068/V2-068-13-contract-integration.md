# V2-068 Route, OpenAPI, And Generated Client Integration Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Publish the already-implemented V2-068 HTTP contract through the single V2-050 route registry, OpenAPI source, storefront filtering, compatibility fixtures, and generated TypeScript client.

**Architecture:** This is a serialized shared-file lane after all product contracts merge. It contains metadata and generation only—no business rules, SQL transaction logic, or runtime construction.

**Tech Stack:** Go route records/OpenAPI, Goose route seed, Redocly, openapi-typescript, TypeScript/Node API gates.

---

## Preconditions, Paths, And Reservation

- Start a fresh designated worktree of the non-deployable `codex/v2-068-integration` branch containing approved Plans 01–12 and the reconciled V2-003/V2-033/V2-050 source truth. Serialize with V2-071 Plan 09, V2-012 contract work, and every other owner of these shared files; do not merge this checkpoint to deployable main.
- Before editing, `git status --short` must be empty. Enumerate paths from `git worktree list --porcelain`, run `git -C <absolute-worktree> status --short` for each, normalize every changed path, and intersect it with the exact modify/create/regenerate allowlist below. Stop on any intersection rather than overwrite it. In particular, serialize after the current `codex/v2-016-plans` edits to `internal/authz/capability.go` and `capability_test.go`, as well as the Plan 00 overlaps.
- Modify: `services/core/internal/api/route_record.go`, `route_record_test.go`, `openapi.go`, `openapi_test.go`, `problem.go`, `problem_test.go`, `services/core/cmd/core/main.go`, `main_test.go`, `services/core/internal/authz/capability.go`, `capability_test.go`, `scripts/repo/api-gate.ts`, `api-gate.test.mjs`, `source-truth-forbidden-scope-gate.ts`, and `source-truth-forbidden-scope-gate.test.mjs`.
- Create: `services/core/migrations/202607240068_v2_068_route_registry_seed.sql`, `services/core/internal/apiversioning/v2_068_route_integration_test.go`, `packages/api-contracts/fixtures/v2-068-problems.valid.json`, `packages/api-contracts/fixtures/v2-068-storefront-visibility.valid.json`, and `packages/api-contracts/fixtures/v2-068-old-client-compatibility.valid.json`.
- Preview-generate only into a canonical external temporary root: the relative paths `packages/api-contracts/openapi/core-service.v1.openapi.json`, `core.v1.json`, `storefront-api.v1.openapi.json`, `packages/api-client-ts/src/generated/core.ts`, and `packages/api-client-ts/openapi-client-manifest.json`. Plan 13 MUST NOT modify or commit those five canonical repository artifacts, because ordinary V2-004/V2-050 baseline generation still represents Runtime and would drift. The three compatibility baselines are read-only. Plan 15, after active runtime registration, regenerates the five canonical artifacts once through the ordinary path.
- Reserved migration `202607240068` is contract metadata only. Re-scan all refs/worktrees; do not add product tables or edit migrations `202607200068` through `202607230068`.
- Required skills: Plan 00 defaults plus `codebase-design`, `golang-testing`, `golang-security`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; Luna `high` (`xhigh` for auth/privacy findings).

## Exact Contract Rules

- Register exactly the fourteen routes, operation IDs, capabilities, idempotency scopes, guards, and problems in Plan 00. Internal fact routes are excluded from storefront OpenAPI/generated client; customer/operator routes appear according to existing visibility rules.
- Add `cart.read`, `cart.write`, `checkout.preview`, `checkout.read`, `order.create`, and the six V2-003 capabilities already published in Plan 00 to the existing V2-026 provisioning model. Also add closed `order.payment_fact.v2_012.apply` plus the three closed fulfilment producer capabilities. The generic fact-route capabilities imply none of these producer capabilities. Do not create another role/capability registry or a new step-up action.
- Route seed rows exactly match code records, include `/v1` lifecycle/ownership metadata, and are idempotent under Goose/application replay.
- Schemas publish UUID/version/cursor constraints, canonical `N.000` quantity strings, integer paise, explicit payment/fulfilment enums, immutable quote/order snapshots, stable problems, and required idempotency headers. Delivery quote/admission schemas require positive `serviceability_version` plus the snapshot; pickup schemas require both properties absent via `oneOf`, matching Plan 09 persistence.
- Both internal fact operations publish one required header parameter `X-Internal-API-Version` with closed string enum `["1"]`. Only those two route records include `api.internal_version_unsupported`; OpenAPI documents its `426` response, and route/OpenAPI/runtime tests prove missing or unsupported versions fail before authorization and idempotency.
- Compatibility remains additive. Existing frozen clients and non-V2-068 routes are byte/schema stable. Forbidden-scope checks reject holds, guest/offline, variable-weight, substitutions, PhonePe, promotions/wallet, and internal fact leakage to storefront clients.

## Tasks

After each Go route-record/OpenAPI micro-step run `Push-Location services/core; go test ./internal/api ./internal/apiversioning -run 'TestV2068' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; RED must name the missing route/schema assertion and GREEN is exit `0`. After each seed micro-step run `corepack pnpm db:migration:check --report json --spec V2-068`; RED must identify the missing/mismatched route ID and GREEN is exit `0`. After each fixture/gate micro-step run fixed `corepack pnpm api:lint --report json --spec V2-068 --preview-contract-set v2-068`; RED must identify the absent operation/schema and GREEN is exit `0`.

Use route IDs `00000000-0000-0000-0000-000000068201` through `00000000-0000-0000-0000-000000068214` in the Plan 00 table order. Customer rows use namespace `00000000-0000-0000-0000-000000050101`, operator rows `00000000-0000-0000-0000-000000050102`, and internal rows `00000000-0000-0000-0000-000000029102`. Every Plan 13 checkpoint seed row uses API major `1`, schema `1.0.0`, lifecycle `proposed`, force-upgrade false, kill-switch false, and idempotency-required exactly from Plan 00. Plan 15 changes the unlanded seed and code records to `active` in the same source candidate that registers handlers/controls; no proposed checkpoint deploys.

### Exact route-record content

Add contract-only `orderrootRouteRecords()` to `route_record.go` but do not append it to `RuntimeRouteRecords` in this plan. Each record explicitly sets `LifecycleStatus="proposed"`. The literal is the sole metadata source. Refactor the existing OpenAPI builder behind private `buildAPI(info, includeOrderroot bool)` and `buildOpenAPIDocument(info, includeOrderroot bool)` helpers: ordinary `BuildAPI`, `BuildOpenAPIDocument`, runtime `/v1/openapi.json`, and `OpenAPIRouteKeys` pass false and remain Runtime-only; the true branch calls the new `registerOrderrootDocumentationRoutes(app)` and applies examples from a fresh `RuntimeRouteRecords(info)+orderrootRouteRecords()` slice. Add `WriteV2068ContractOpenAPIFile` over the true branch. `cmd/core` accepts temporary closed `--emit-openapi-contract-set v2-068` only together with `--emit-openapi` and calls that writer. The V2-068 `api-gate.ts` path requires the fixed `--preview-contract-set v2-068` option; the tool itself creates a no-follow `mkdtemp` directory under the OS temp root, supplies the core contract-set flag, writes/reads only the five relative preview artifacts there, and emits their canonical paths and hashes in its report. Caller paths are forbidden. It rejects repository resolution, symlinks, traversal, unknown specs/flags, or inability to create a private temp root. This is a generation-only review view, not a second schema source or runtime document, and ordinary V2-004/V2-050 commands remain byte-for-byte unchanged/green. Tests prove ordinary runtime OpenAPI/route keys and Runtime exclude V2-068, the preview view includes every operation once, canonical repository artifacts remain unchanged, and proposed database rows reconcile cleanly. Plan 15 registers the reviewed documentation helper in ordinary `BuildAPI`, appends the route helper to Runtime, removes the temporary flag/writer/true-branch/preview-contract behavior, and regenerates canonical artifacts in the same source commit as handlers/controls. `orderrootAllProblems()` returns the 15 V2-068 codes in Plan 00 followed by the reused `object.version_conflict`, `state.invalid_transition`, `order.cancellation_window_closed`, `order.action_disabled`, and existing `request.validation_failed`, `auth.missing`, `auth.capability_denied`, `object.not_found`, `rate.limit_exceeded`, `idempotency.key_missing`, `idempotency.key_invalid`, `idempotency.in_progress`, `idempotency.key_reuse`, `system.dependency_unready`, and `system.internal` codes. The problem catalogue maps the four lifecycle rejections exactly to Plan 00: version conflict is `409`/retryable and the other three are `409`/non-retryable. No V2-068 alias is permitted.

Object metadata uses only predicates already implemented by V2-026: `none` for customer collection/self-scope routes whose handler derives the authenticated customer, `customer_ownership` for the three `{order_id}` customer routes, `operator_tenant_membership` for operator routes with the handler enforcing assigned outlet, and `service_tenant_scope` for internal fact routes. Plan 15 owns the minimal runtime resolver/extraction extension for `{order_id}`; Plan 13 adds no new predicate. Add the four closed producer-specific capabilities from Plan 00 to the existing capability registry and test that none is implied by its generic route capability.

```go
type orderrootRouteSpec struct {
	method, path, operation, request, response, audience, capability, predicate, scope, rate, audit, tag string
	internal bool
	pagination *PaginationMetadata
}

func orderrootRouteRecords() []RouteRecord {
	page := &PaginationMetadata{CursorFields: []string{"created_at", "order_id"}, DefaultSort: "created_at DESC, order_id DESC", MaxLimit: 100, AllowedFilters: []string{}}
	specs := []orderrootRouteSpec{
		{http.MethodGet,"/v1/customer/cart","getCustomerCart","EmptyRequest","CartEnvelope","customer","cart.read","none","","customer.read.default.v1","orderroot.cart.read","orderroot",false,nil},
		{http.MethodPut,"/v1/customer/cart/lines/{listing_id}","setCustomerCartLine","SetCartLineRequest","CartEnvelope","customer","cart.write","none","cart.line.set.v1","orderroot.customer.cart.put.v1","orderroot.cart.line_set","orderroot",false,nil},
		{http.MethodPost,"/v1/customer/cart/reconcile","reconcileCustomerCart","ReconcileCartRequest","CartEnvelope","customer","cart.write","none","cart.reconcile.v1","customer.mutation.default.v1","orderroot.cart.reconciled","orderroot",false,nil},
		{http.MethodPost,"/v1/customer/checkout/preview","previewCustomerCheckout","PreviewCheckoutRequest","CheckoutQuoteEnvelope","customer","checkout.preview","none","checkout.preview.v1","customer.mutation.default.v1","orderroot.quote.created","orderroot",false,nil},
		{http.MethodGet,"/v1/customer/checkout/payment-methods","getCustomerCheckoutPaymentMethods","PaymentMethodsQuery","PaymentMethodsEnvelope","customer","checkout.read","none","","customer.read.default.v1","orderroot.payment_methods.read","orderroot",false,nil},
		{http.MethodPost,"/v1/customer/orders","createCustomerOrder","AdmitOrderRequest","OrderEnvelope","customer","order.create","none","orders.create.v1","customer.mutation.default.v1","orderroot.order.admitted","orderroot",false,nil},
		{http.MethodGet,"/v1/customer/orders","listCustomerOrders","OrderListQuery","OrderPageEnvelope","customer","order.read","none","","customer.read.default.v1","orderroot.order.listed","orderroot",false,page},
		{http.MethodGet,"/v1/customer/orders/{order_id}","getCustomerOrder","OrderPath","OrderEnvelope","customer","order.read","customer_ownership","","customer.read.default.v1","orderroot.order.read","orderroot",false,nil},
		{http.MethodPost,"/v1/customer/orders/{order_id}/cancel","cancelCustomerOrder","CancelOrderRequest","OrderEnvelope","customer","order.cancel","customer_ownership","orders.cancel.v1","customer.mutation.default.v1","orderroot.order.cancelled","orderroot",false,nil},
		{http.MethodPost,"/v1/customer/orders/{order_id}/reorder","reorderCustomerOrder","ReorderRequest","CartEnvelope","customer","order.reorder","customer_ownership","orders.reorder.v1","customer.mutation.default.v1","orderroot.order.reordered","orderroot",false,nil},
		{http.MethodGet,"/v1/operator/orders","listOperatorOrders","OrderListQuery","OrderPageEnvelope","operator","order.operator.read","operator_tenant_membership","","operator.read.default.v1","orderroot.operator_orders.listed","orderroot",false,page},
		{http.MethodGet,"/v1/operator/orders/{order_id}","getOperatorOrder","OrderPath","OrderEnvelope","operator","order.operator.read","operator_tenant_membership","","operator.read.default.v1","orderroot.operator_order.read","orderroot",false,nil},
		{http.MethodPost,"/v1/internal/orders/{order_id}/payment-facts","applyInternalOrderPaymentFact","ApplyPaymentFactRequest","OrderEnvelope","internal","order.payment_fact.apply","service_tenant_scope","orders.payment_fact.apply.v1","system.worker.default.v1","orderroot.payment_fact.applied","orderroot-internal",true,nil},
		{http.MethodPost,"/v1/internal/orders/{order_id}/fulfilment-facts","applyInternalOrderFulfilmentFact","ApplyFulfilmentFactRequest","OrderEnvelope","internal","order.fulfilment_fact.apply","service_tenant_scope","orders.fulfilment_fact.apply.v1","system.worker.default.v1","orderroot.fulfilment_fact.applied","orderroot-internal",true,nil},
	}
	out := make([]RouteRecord, 0, len(specs))
	for _, s := range specs {
		r := baseRouteRecord(s.method,s.path,s.operation,s.capability,AuthClassBearer,s.audience,s.internal)
		r.LifecycleStatus="proposed"
		if s.internal { r.AuthClass=AuthClassServiceToken; r.TenantSource=TenantSourceWorkerSource } else { r.AuthAdapter="ZapnaAuthAdapter"; r.TenantSource=TenantSourceJWTMembership }
		r.RequestSchema=s.request; r.ResponseSchema=s.response; r.Example=map[string]any{"spec_id":"V2-068"}
		r.ObjectPredicate=s.predicate; r.IdempotencyScope=s.scope; r.RateLimitPolicyKey=s.rate; r.AuditEvent=s.audit
		r.GeneratedClientTag=s.tag; r.PackageExportName=s.operation; r.Pagination=s.pagination; r.ErrorCodes=orderrootAllProblems()
		if s.internal { r.ErrorCodes=append(r.ErrorCodes,"api.internal_version_unsupported") }
		if s.scope!="" { r.IdempotencyStrategy=IdempotencyStrategyStoredResponse }
		out=append(out,normalizeRouteRecord(r))
	}
	return out
}
```

The route seed is exact and deliberately contains no business schema:

```sql
-- +goose Up
INSERT INTO api_route_version(route_version_id,namespace_id,route_pattern,method,api_major,schema_version,status,auth_class,idempotency_required,force_upgrade_allowed,kill_switch_allowed,mobile_impact_matrix,sunset_gate_evidence)
VALUES
('00000000-0000-0000-0000-000000068201','00000000-0000-0000-0000-000000050101','/v1/customer/cart','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068202','00000000-0000-0000-0000-000000050101','/v1/customer/cart/lines/{listing_id}','PUT',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068203','00000000-0000-0000-0000-000000050101','/v1/customer/cart/reconcile','POST',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068204','00000000-0000-0000-0000-000000050101','/v1/customer/checkout/preview','POST',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068205','00000000-0000-0000-0000-000000050101','/v1/customer/checkout/payment-methods','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068206','00000000-0000-0000-0000-000000050101','/v1/customer/orders','POST',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068207','00000000-0000-0000-0000-000000050101','/v1/customer/orders','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068208','00000000-0000-0000-0000-000000050101','/v1/customer/orders/{order_id}','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068209','00000000-0000-0000-0000-000000050101','/v1/customer/orders/{order_id}/cancel','POST',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068210','00000000-0000-0000-0000-000000050101','/v1/customer/orders/{order_id}/reorder','POST',1,'1.0.0','proposed','bearer',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068211','00000000-0000-0000-0000-000000050102','/v1/operator/orders','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068212','00000000-0000-0000-0000-000000050102','/v1/operator/orders/{order_id}','GET',1,'1.0.0','proposed','bearer',false,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068213','00000000-0000-0000-0000-000000029102','/v1/internal/orders/{order_id}/payment-facts','POST',1,'1.0.0','proposed','service',true,false,false,'{}','{}'),
('00000000-0000-0000-0000-000000068214','00000000-0000-0000-0000-000000029102','/v1/internal/orders/{order_id}/fulfilment-facts','POST',1,'1.0.0','proposed','service',true,false,false,'{}','{}')
ON CONFLICT(route_pattern,method,api_major) DO UPDATE SET namespace_id=EXCLUDED.namespace_id,schema_version=EXCLUDED.schema_version,status=CASE WHEN api_route_version.status='proposed' THEN EXCLUDED.status ELSE api_route_version.status END,auth_class=EXCLUDED.auth_class,idempotency_required=EXCLUDED.idempotency_required,force_upgrade_allowed=false,kill_switch_allowed=false,updated_at=now();
-- +goose Down
-- Expand-only route registry evidence is intentionally retained.
```

Create the three fixtures with these complete bodies:

```json
{"spec_id":"V2-068","problem_codes":["cart.revision_conflict","cart.listing_not_addable","cart.quantity_capped","cart.reconcile_required","checkout.quote_stale","checkout.quote_expired","checkout.quote_consumed","checkout.minimum_not_met","checkout.unserviceable","checkout.payment_mode_unavailable","checkout.stock_changed","fulfilment_window.full","fulfilment_window.cutoff_passed","stock.commitment_conflict","stock.rebase_overcommitted","object.version_conflict","state.invalid_transition","order.cancellation_window_closed","order.action_disabled"]}
```

```json
{"spec_id":"V2-068","storefront_operations":["getCustomerCart","setCustomerCartLine","reconcileCustomerCart","previewCustomerCheckout","getCustomerCheckoutPaymentMethods","createCustomerOrder","listCustomerOrders","getCustomerOrder","cancelCustomerOrder","reorderCustomerOrder","listOperatorOrders","getOperatorOrder"],"excluded_operations":["applyInternalOrderPaymentFact","applyInternalOrderFulfilmentFact"]}
```

```json
{"spec_id":"V2-068","baseline_files":["core-service.v1.compat-baseline.json","core.v1.compat-baseline.json","storefront-api.v1.compat-baseline.json"],"required_result":"unchanged","new_contract_is_additive":true}
```

- [ ] Add the first route-record table test for `getCustomerCart`; run RED; add exactly one `RouteRecord`; run GREEN.
- [ ] Repeat record RED/GREEN separately for each remaining operation ID. After each, assert method/path, audience/class, tenant source, capability, object predicate, idempotency strategy/scope, rate key, errors, pagination, generated-client tag, and visibility.
- [ ] Add one capability constant/provisioning assertion at a time; run RED; add only that constant/matrix cell; run GREEN. Do not add step-up rows.
- [ ] Add one migration-contract assertion per route ID; run RED; add one seed tuple; run GREEN. Use `ON CONFLICT (route_pattern, method, api_major)` and retain expand-only down evidence.
- [ ] Add one OpenAPI schema assertion per DTO field or exact problem code; for each of the four reused lifecycle rejections assert service code, HTTP status/retryability, route `ErrorCodes`, OpenAPI problem catalogue, and generated fixture in one table row; run RED; extend existing `openapi.go` mapping minimally; run GREEN. For each internal fact operation separately assert required `X-Internal-API-Version` closed enum `1`, route-only `api.internal_version_unsupported`, and documented `426`; prove customer/operator routes do not inherit either internal contract.
- [ ] Add storefront exclusion tests for each internal fact route before generation; run RED then set existing visibility metadata; run GREEN.
- [ ] Add one exact valid fixture file at a time, run its gate RED, fill only the expected operations/problems, rerun GREEN.
- [ ] Run the fixed `api:generate --spec V2-068 --preview-contract-set v2-068`; inspect only the five reported preview artifacts/hashes; run again and require identical content hashes plus an empty repository diff. Run ordinary V2-004/V2-050 generation/drift commands and require canonical artifacts stay green.
- [ ] Add V2-068 arrays/checks to `api-gate.ts` and forbidden-scope gate one assertion at a time, always RED before the minimal constant/check and GREEN after.
- [ ] Run every verification command separately, record each literal command/exit and the preview report's resolved paths/hashes, then commit the exact shared-lane paths.

- [ ] **Task 1: Add failing route/source-truth tests.** Assert exact contract metadata and adapter parity for all fourteen routes, storefront visibility, capability/object predicate, idempotency, guard, problem set, and proposed route seed rows. Assert `RuntimeRouteRecords`, ordinary runtime OpenAPI, and `OpenAPIRouteKeys` do not yet contain V2-068; run nonlocal reconciliation with the migration applied to prove proposed DB-only rows do not emit a registry/OpenAPI missing-runtime mismatch or fail startup. Transition one test row to active, replay the proposed seed, and prove lifecycle cannot regress.
- [ ] **Task 2: Add the contract-only route records/capabilities/seed.** Follow the existing V2-050/V2-026 extension pattern; use only `none`, `customer_ownership`, `operator_tenant_membership`, and `service_tenant_scope`. Set every record/seed lifecycle to `proposed`. Add exactly the payment producer capability and three fulfilment producer capabilities from Plan 00 with no implication edges from either generic fact-route capability; do not append the records to runtime or refactor central registries while adding rows.
- [ ] **Task 3: Add failing OpenAPI/generation/compatibility tests.** Add the exact `buildAPI`/`buildOpenAPIDocument` generation-only branch, `registerOrderrootDocumentationRoutes`, temporary writer, and closed CLI flag above. Assert every DTO constraint and response/problem, internal route filtering, old-client execution, no forbidden public operation, ordinary Runtime/OpenAPI/route-key exclusion, generation-only exactly-once inclusion, and invalid flag rejection through `cmd/core`.
- [ ] **Task 4: Preview-generate through repository commands.** Make fixed `api:generate --spec V2-068 --preview-contract-set v2-068` create its own private OS-temp root, pass the temporary core contract-set flag, and route every read/write there. Never hand-edit JSON/TypeScript. Review the reported preview for expected operations/schemas, record resolved paths/hashes as artifacts rather than command text, and prove the repository's canonical artifacts have no diff. Re-run ordinary V2-004/V2-050 generate/drift gates unchanged.
- [ ] **Task 5: Extend gates minimally.** Add V2-068 constants/fixtures to existing gate tables. Avoid a parallel V2-068-only generator or parser.
- [ ] **Task 6: Verify and commit a non-deployable checkpoint.** Commit all and only the shared contract diff with `git commit -m "feat(v2-068): publish orderroot api contract"`, integrate it only into `codex/v2-068-integration`, and do not merge/deploy/apply its migration independently. Plan 15 must be present before the first deployable candidate even though proposed DB-only rows are fail-closed-safe.

## Verification

```powershell
corepack pnpm db:migration:check --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-068 --preview-contract-set v2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-068 --preview-contract-set v2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-068 --preview-contract-set v2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-068 --preview-contract-set v2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-004
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-004
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --exit-code -- packages/api-contracts/openapi/core-service.v1.openapi.json packages/api-contracts/openapi/core.v1.json packages/api-contracts/openapi/storefront-api.v1.openapi.json packages/api-client-ts/src/generated/core.ts packages/api-client-ts/openapi-client-manifest.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm source-truth:forbidden-scope -- --spec V2-068 --report json --preview-contract-set v2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/api ./internal/authz ./internal/apiversioning ./internal/orderroot -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

Expected: all exit `0`, regeneration is clean on a second run, old clients pass, internal fact routes are absent from storefront output, and no product behavior changed. Plan 14 must approve.
