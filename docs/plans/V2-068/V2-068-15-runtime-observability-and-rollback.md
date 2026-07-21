# V2-068 Runtime, Observability, And Rollback Integration Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Wire the reviewed orderroot into the core runtime, expiry/outbox flows, local guards, telemetry, smoke tests, rollback runbook, and release evidence without adding business rules.

**Architecture:** This final serialized integration lane constructs existing adapters and registers reviewed handlers/jobs. Operational code invokes the deep interface; it does not query order tables directly or own transaction policy.

**Tech Stack:** Go core/httpserver/jobs/observability/ratelimit, pnpm repository gates, staging smoke/evidence tooling.

---

## Preconditions And Owned Shared Files

- Requires Plan 14 approval; merged V2-025 observation/projection, V2-071 capacity, V2-067/V2-014 delivery, V2-038 refund, V2-016 picker-fact, V2-028 rider, and V2-012 provider contracts; and a merged V2-013 writer that calls `orderroot_lock_commercial_revision` before activation. If any in-scope dependency is absent, its path stays disabled and final readiness is blocked. V2-040 consumption remains out of scope. No ad hoc commercial writer is permitted.
- Use one clean designated runtime worktree and serialize with every owner of the exact shared paths below. Repeat Plan 13's per-worktree `git -C <path> status --short` changed-path intersection before editing; do not rely on `git worktree list --porcelain` as a dirty check.
- Modify: `package.json`, the still-unlanded `services/core/migrations/202607240068_v2_068_route_registry_seed.sql`, `services/core/internal/api/route_record.go`, `route_record_test.go`, `openapi.go`, `openapi_test.go`, `services/core/cmd/core/main.go`, `main_test.go`, `services/core/internal/httpserver/server.go`, `server_test.go`, `route_authorization.go`, `route_authorization_test.go`, `services/core/config/api_rate_limit_policy.v1.json`, `services/core/internal/ratelimit/policy.go`, `ratelimit_test.go`, `services/core/internal/observability/metrics.go`, `logging.go`, `tracing.go`, `observability_test.go`, `scripts/repo/api-gate.ts`, `api-gate.test.mjs`, `source-truth-forbidden-scope-gate.ts`, `source-truth-forbidden-scope-gate.test.mjs`, `observability-gate.ts`, `observability-gate.test.mjs`, `production-readiness-evidence.ts`, `production-readiness-evidence.test.mjs`, `production-readiness-gate.ts`, `production-readiness.test.mjs`, `production-readiness-pack.ts`, `scripts/launch/smoke.ts`, `smoke.test.mjs`, `tools/gate-runner/src/security-cli.mjs`, and `tools/gate-runner/src/security-gate.test.mjs`.
- Regenerate only after the lifecycle transition: `packages/api-contracts/openapi/core-service.v1.openapi.json`, `core.v1.json`, `storefront-api.v1.openapi.json`, `packages/api-client-ts/src/generated/core.ts`, and `packages/api-client-ts/openapi-client-manifest.json`. The three compatibility baselines remain read-only.
- Create: `services/core/internal/httpserver/orderroot_route_security.go`, `orderroot_route_security_test.go`, `services/core/internal/jobs/orderroot_payment_expiry.go`, `orderroot_payment_expiry_test.go`, `orderroot_outbox_dispatch.go`, `orderroot_outbox_dispatch_test.go`, `services/core/internal/orderroot/runtime_integration_test.go`, `scripts/repo/v2-068-verification.ts`, `v2-068-verification.test.mjs`, `infra/observability/v2-068-orderroot-dashboard.grafana.json`, `infra/observability/alerts/v2-068-orderroot-alerts.yml`, `docs/runbooks/v2-068-orderroot.md`, `docs/release/production-readiness/v2-068/reviewer-packet.md`, `docs/release/production-readiness/v2-068/evidence/candidate.json`, `docs/release/production-readiness/v2-068/evidence/verification-commands.pre-review.json`, `docs/release/production-readiness/v2-068/evidence/verification-commands.json`, and generated evidence only under that evidence directory. Do not create an alternative server, worker host, scheduler, metrics registry, predicate, or flag platform.
- Required skills: Plan 00 defaults plus `codebase-design`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `review-failure-invariants`; Luna `xhigh`.

## Runtime And Operational Contract

- Construct one `orderroot.Interface` from the existing DB pool, clock, audit/idempotency infrastructure, merged upstream fact adapters, Plan 09 telemetry adapter, and typed default-off guards. In one Plan 15 source commit, change every Plan 13 code record and the still-unlanded `202607240068` seed row from `proposed` to `active`; append `orderrootRouteRecords()` to `RuntimeRouteRecords`; register `registerOrderrootDocumentationRoutes` in ordinary `BuildAPI`; delete the temporary `includeOrderroot` branch, `WriteV2068ContractOpenAPIFile`, and `--emit-openapi-contract-set`; restore `api-gate.ts` to the ordinary emitter; remove the temporary `--preview-contract-set v2-068` branch from both API and forbidden-scope gates and make that flag reject after activation; register all fourteen handlers once; install every route control/rate policy; regenerate only the five named artifacts; and run `httpserver`/`cmd/core` construction, nonlocal registry-reconciliation, second-generation drift, compatibility, and ordinary active forbidden-scope tests. Every V2-068 operation must occur exactly once in Runtime and ordinary generated/runtime OpenAPI, code/database lifecycle must both be `active`, and no commit contains a V2-068 runtime record without its handler and controls. Extend `routeSecurityObjectID` to extract canonical `{order_id}` before its generic fallback. `NewOrderrootRouteSecurityResolver` wraps the existing authenticated actor/tenant resolver: collection/self routes return trusted scope only; `{order_id}` routes call the deep `GetOrder` read with trusted customer/operator/service scope and return `authz.Object{ID,Type:"order",TenantID,StoreID,OutletID,Exists:true}`. For a successful customer-scoped read only, set `OwnerActorID` to the trusted authenticated `Actor.ID` after the resolver has proved that actor's mapped `CustomerScope.CustomerID` owns the row; never assume database customer ID equals auth subject. Concealed/not-found becomes `Exists:false` with no leaked scope. It uses only existing `none`, `customer_ownership`, `operator_tenant_membership`, and `service_tenant_scope` predicates. Handler-level customer/outlet/workload checks remain mandatory defense in depth.
- Install an orderroot-specific `orderrootRouteLifecycleGate(record, reconciledStatus)` immediately after request/problem wrapping. It proceeds only when compiled and reconciled database status are both `active`; proposed or mismatched status returns concealed `object.not_found` before auth, rate limiting, idempotency, resolver lookup, or handler execution. Startup nonlocal reconciliation also fails on mismatch. This defense prevents any accidentally deployed partial checkpoint from becoming callable; the matched-active Plan 15 candidate proceeds to its default-off entry guards.
- Split the existing combined route-authorization wrapper for V2-068 without changing its decisions: after request/problem and lifecycle-parity wrapping, the two internal fact routes first enforce the existing `X-Internal-API-Version: 1` middleware; then trusted actor/tenant authentication, rate, `orderrootEntryGuard(guards, operationID)`, object resolution/generic capability authorization, Plan 11's strict body-derived producer-capability middleware for the two internal fact routes, V2-004 idempotency, and handler. A missing/unsupported internal version returns `api.internal_version_unsupported` (`426`) before actor resolution/authorization, rate, guard, producer decode, `Store.Begin`, audit, or handler; public routes never use this middleware. The entry guard maps `getCustomerCart`, `setCustomerCartLine`, `reconcileCustomerCart`, and `reorderCustomerOrder` to `Guards.Cart`; `previewCustomerCheckout` to `Guards.CheckoutPreview`; and `createCustomerOrder` to `Guards.OrderAdmission`. Its key-set test requires exactly those six canonical operation IDs. Disabled returns concealed `object.not_found` after trusted authentication but without object resolution, `GetOrder`, producer decode/authorization, `Store.Begin`, audit, or handler execution; Service retains its retryable `system.dependency_unready` check as defense in depth for non-HTTP/direct calls. All other orderroot operations pass this entry guard and rely on existing authorization plus Plan 09 rules. Tests prove every disabled guarded operation makes zero `GetOrder`/DB, zero `Store.Begin`/audit, and zero idempotency calls; the identical key succeeds after enablement. Object and producer authorization stay outside idempotency so a completed replay rechecks current existence/ownership/scope and the currently required V2-012/V2-016/V2-028 closed capability before returning stored bytes. The guard middleware reads only the immutable typed runtime snapshot and operation metadata, never a request header/body-selected guard; producer classification is the sole narrowly scoped body-derived authorization described in Plan 11 and restores byte-identical input for hashing/handling.
- Register `ExpireAwaitingPayment` with the existing jobs framework. Capture one UTC cutoff at run start; process at most one bounded page per scope and at most 1,000 orders for the whole run. The scope provider returns canonical `(tenant,store,outlet)` order; rotate its starting index by `(cutoff.Unix()/30) % len(scopes)` so a persistent backlog cannot starve later tenants, and stop when the global budget is exhausted. The next scheduled run resumes from the domain's oldest still-due row; it never chases facts becoming due after the captured cutoff. Each order uses a deterministic `orders.payment_expire.v1` key before its order lock; concurrent schedulers rely on V2-004 idempotency plus row locks, with no new lease/heartbeat schema. The job never edits order/window/stock tables itself.
- Register `orders.outbox_dispatch` in the same jobs framework. Capture one UTC time only for the rotation bucket, canonically sort `(tenant,store,outlet)` scopes, rotate the starting scope by that 30-second bucket, and enforce a global maximum of 1,000 claimed events with per-scope limit `100`. Read a fresh UTC scheduling time immediately before each scope call; Plan 09 uses fresh PostgreSQL clocks for claim expiry and failure backoff. Its job supplies a unique claim owner and 30-second claim duration to `Interface.DispatchOutbox`; all claim/publish/ack/retry behavior remains in the reviewed Plan 09 orderroot method. A tenant-local publish/ack/corrupt-row error is accumulated and processing continues with later scopes; context cancellation/deadline or the closed typed global-publisher-dependency error stops immediately. A failed scope conservatively consumes its requested budget. The job returns joined safe tenant-local errors only after the bounded pass, so a persistently failing early tenant cannot starve later scopes across repeated runs. The runtime injects the merged message/worker enqueue adapter as `OutboxPublisher`; it never injects a Razorpay/provider client and downstream consumers never receive database access.
- After Plan 14, require the approved V2-012 spec amendment and independently reviewed orderroot bridge from Plan 00 to be integrated into `codex/v2-068-integration`; reject V2-012's stale direct-command dependency. Plan 15 does not edit the V2-012 worker: it verifies the already-integrated bridge contract, including event-first/route-first convergence on one V2-012 provider-order attempt, and limits its own wiring to the owned runtime composition that supplies committed `orderroot.payment_initiation.authorize.v1` facts through `OutboxPublisher`. The V2-012-owned consumer remains event-ID-idempotent, verifies payload hash/aggregate coordinates and the provider-issuance switch outside orderroot transactions, and sends verified outcomes through the exact internal payment-fact DTO/route. Unknown outcomes remain retry/manual-review facts owned by V2-012; do not mark an order paid without verified fact application.
- V2-012 workload issuance grants both `order.payment_fact.apply` and closed `order.payment_fact.v2_012.apply`; no other workload receives the closed capability, and the generic capability has no implication edge to it.
- Publish low-cardinality metrics: `zapna_orderroot_admission_total{outcome,mode,problem_code}`, `zapna_orderroot_admission_duration_seconds`, `zapna_orderroot_lock_wait_seconds{resource}`, `zapna_orderroot_transaction_abort_total{sqlstate}`, `zapna_orderroot_commitment_release_total{reason,outcome}`, `zapna_orderroot_stock_overcommitment_total`, `zapna_orderroot_quote_total{outcome}`, `zapna_orderroot_expiry_backlog_age_seconds`, and `zapna_orderroot_outbox_lag_seconds{fact_type}`. The Plan 15 adapter consumes Plan 09's internal telemetry callbacks and derives age gauges only from `ExpiryBatchResult.OldestDueAt` and `OutboxBatchResult.Lag`; it never queries order/outbox tables. For one job run, aggregate the earliest non-nil timestamp (maximum age at the captured run time) across every visited scope and publish each global gauge once after the run; outbox aggregation is independently earliest per closed fact type. A fully completed enumeration with no due fact publishes zero. If the global cap, cancellation, dependency error, or shutdown leaves any scope unvisited/incomplete, observed older values may raise a gauge but the adapter must not lower or clear its prior value; only a later complete enumeration may do so. IDs, address, phone, coordinates, raw keys, and provider data are forbidden labels/logs.
- Dashboard panels show admission system-failure ratio separately from domain rejection, p50/p95 admission/lock time, overcommitments, expiry backlog age, release outcomes, and outbox lag. Alerts are exact: warning at at least 20 admissions and system-failure ratio `>1%` for 5 minutes; critical `>5%` for 5 minutes; critical on any new overcommitment exception for 5 minutes; warning when oldest expired-awaiting-payment backlog is `>120s` for 10 minutes; warning when authorization outbox lag is `>60s` for 10 minutes and critical at `>300s` for 5 minutes; warning when p95 lock wait is `>1s` for 10 minutes.
- Rollback order: first disable the merged V2-012 provider-issuance switch `payments.razorpay.order_create.enabled`, whose worker must retain/retry already committed authorization events without any provider call while disabled; then disable `commerce.razorpay.enabled`, order admission, and checkout preview. The first switch, not the commerce eligibility guard, is the authoritative stop boundary for queued provider work. Disable `commerce.cart.enabled` only for a cart defect because it stops both cart reads and mutations. Keep accepted-order reads, expiry, cancellation, exact-once release, audit, and repair running. The rollback smoke queues an authorization event before disabling issuance, proves zero provider calls while the event remains recoverable, and proves expiry/cancellation/release continue. No migration down/drop is part of incident rollback.
- `smoke.ts` adds a closed `V2_068_SMOKE_SCENARIOS` map with modes `pickup-cod`, `pickup-pay-at-pickup`, `delivery-cod`, `razorpay-capture`, `razorpay-expiry`, `last-stock`, `last-capacity`, `import-admission`, `cancel-release-replay`, `cross-tenant-denial`, and `rollback`. Each mode requires exactly one same-named passing scenario; unknown, missing, or duplicate scenarios fail. There is no generic V2-068 fallback.
- Raw smoke fixtures are never repository-authored. `launch:smoke` requires `ZAPNA_STAGING_EVIDENCE_ROOT` to be a canonical absolute directory outside the repository and reads a private external execution export plus `rc-stack-report.json` from one execution subdirectory. The exact fixture/output fields are `schema_version`, `spec_id`, `candidate_sha`, `deployment_candidate_sha`, `mode`, `window`, `environment`, `actor_role`, `evidence_source:"staging_execution_export"`, `synthetic:false`, `scrubbed:true`, `execution_id`, `stack_run_id`, `stack_run_proof_sha256`, `producer_attestation`, `captured_at`, `executed_at`, `scenarios[{name,status,expected_problem,artifacts:[{path,sha256}]}]`, and scrubbed `summary`. `producer_attestation` is exact `{authority:"github-actions-protected-environment",repository,workflow_path,workflow_blob_sha,run_id,run_attempt,artifact_id,artifact_name,artifact_digest,environment,deployment_id,candidate_sha,stack_run_proof_sha256,artifact_manifest_sha256}`. The private stack proof is the existing release-stack proof shape extended by its external producer with `core_runtime_proof.candidate_sha`; its recomputed hash, stack/execution IDs, environment, and candidate SHA must equal the fixture, attestation, and manifest. Only the scrubbed validated output is written to `docs/release/production-readiness/v2-068/evidence/smoke/<mode>.v2-068-staging-candidate-001.json`.
- Trust comes from live protected-CI authority, not those self-declared strings. Reuse the repository's V2-029 GitHub-API attestation pattern: fetch the run, workflow blob, artifact, protected staging environment/deployment, and artifact digest; require the approved repository/workflow path and trusted workflow blob SHA, non-expired artifact, successful protected-environment deployment, run head SHA/candidate/attempt, deployment/execution/stack-proof IDs, and canonical artifact-manifest digest all match. A local JSON, self-selected public key, offline attestation, unprotected workflow/environment, or unavailable API verification is a blocker.
- Resolve every raw fixture/artifact with no-follow semantics under that one external execution root; reject symlinks, reparse points, path aliases, traversal, duplicate canonical paths, repository/local/mock/self-attested sources, cross-session IDs, stale capture/execution times, and artifacts outside the root. Before hashing, stream every referenced artifact through the repository PII scrubber and reject unsafe content; then recompute its SHA-256 and the canonical manifest SHA and bind both to the same verified CI artifact/deployment proof. Gate tests mock the GitHub API and cover wrong/untrusted workflow blob, run/candidate/attempt, protected environment/deployment, expired/wrong artifact/digest, candidate/deployment/stack hash, fabricated source, local/repo fixture, synthetic/scrubbed flags, stale/cross-session proof, unsafe/symlink/out-of-root/duplicate artifacts, unknown fields, missing hashes, PII, and duplicate scenarios. Missing trusted external staging evidence blocks rather than falling back to fixtures.

## Tasks

Run the owning focused command after every micro-step: composition/registration `Push-Location services/core; go test ./cmd/core ./internal/httpserver ./internal/ratelimit -run 'Test.*Orderroot|Test.*V2068' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; jobs `Push-Location services/core; go test ./internal/jobs -run 'TestPaymentExpiryJob|TestOrderrootOutboxDispatchJob' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; metrics `Push-Location services/core; go test ./internal/observability -run 'Test.*Orderroot' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; scripts `node --test scripts/repo/v2-068-verification.test.mjs`; and smoke `node --test --test-name-pattern='V2-068' scripts/launch/smoke.test.mjs`. RED must name the just-absent registration/descriptor/rule/mode; GREEN is exit `0`. The final verification block enumerates the eleven staging invocations without metavariables.

### Exact runtime additions

Append this job descriptor in `RequiredBaseJobDescriptors`, and implement the job in the created file. The only storage call is the deep-interface batch command; there is no expiry repository in `jobs`:

```go
{Name: "orders.payment_expire", RiverKind: "orders.payment_expire", Trigger: "scheduled/30s"},
{Name: "orders.outbox_dispatch", RiverKind: "orders.outbox_dispatch", Trigger: "continuous/backoff"},

type PaymentExpiryJob struct {
	Orderroot orderroot.Interface
	Scopes func(context.Context) ([]orderroot.Scope, error)
	Now func() time.Time
	Limit int
	MaxOrdersPerRun int
}
func (j PaymentExpiryJob) Run(ctx context.Context) error {
	if j.Orderroot == nil || j.Scopes == nil { return errors.New("orderroot expiry dependency missing") }
	if j.Now == nil { j.Now = func() time.Time { return time.Now().UTC() } }
	if j.Limit <= 0 || j.Limit > 100 { j.Limit = 100 }
	if j.MaxOrdersPerRun <= 0 || j.MaxOrdersPerRun > 1000 { j.MaxOrdersPerRun = 1000 }
	cutoff := j.Now().UTC()
	scopes, err := j.Scopes(ctx); if err != nil { return err }
	slices.SortFunc(scopes, compareScope)
	if len(scopes) == 0 { return nil }
	start := int((cutoff.Unix()/30) % int64(len(scopes)))
	remaining := j.MaxOrdersPerRun
	for i := 0; i < len(scopes) && remaining > 0; i++ {
		scope := scopes[(start+i)%len(scopes)]
		limit := min(j.Limit, remaining)
		result, err := j.Orderroot.ExpireAwaitingPayment(ctx, orderroot.ExpireAwaitingPaymentCommand{Scope:scope,Before:cutoff,Limit:limit,Cursor:""})
		if err != nil { return err }
		remaining -= result.Examined
	}
	return nil
}

func compareScope(a,b orderroot.Scope) int {
	if c:=cmp.Compare(a.TenantID,b.TenantID); c!=0{return c}
	if c:=cmp.Compare(a.StoreID,b.StoreID); c!=0{return c}
	return cmp.Compare(a.OutletID,b.OutletID)
}

type OrderrootOutboxDispatchJob struct { Orderroot orderroot.Interface; Scopes func(context.Context)([]orderroot.Scope,error); Now func()time.Time; NewID func()string; Limit int; MaxEventsPerRun int }
func (j OrderrootOutboxDispatchJob) Run(ctx context.Context) error {
	if j.Orderroot==nil || j.Scopes==nil || j.Now==nil || j.NewID==nil { return errors.New("orderroot outbox dependency missing") }
	scopes,err:=j.Scopes(ctx); if err!=nil{return err}
	if j.Limit<=0 || j.Limit>100 { j.Limit=100 }; if j.MaxEventsPerRun<=0 || j.MaxEventsPerRun>1000 { j.MaxEventsPerRun=1000 }
	slices.SortFunc(scopes,compareScope); if len(scopes)==0{return nil}; bucketAt:=j.Now().UTC(); start:=int((bucketAt.Unix()/30)%int64(len(scopes)))
	owner:="orders.outbox_dispatch:"+j.NewID()
	remaining:=j.MaxEventsPerRun; var tenantErrors []error
	for i:=0;i<len(scopes)&&remaining>0;i++ { scope:=scopes[(start+i)%len(scopes)]; limit:=min(j.Limit,remaining); claimNow:=j.Now().UTC(); result,err:=j.Orderroot.DispatchOutbox(ctx,orderroot.DispatchOutboxCommand{Scope:scope,Now:claimNow,Limit:limit,ClaimOwner:owner,ClaimDuration:30*time.Second}); if err!=nil { remaining-=limit; if errors.Is(err,context.Canceled)||errors.Is(err,context.DeadlineExceeded)||errors.Is(err,orderroot.ErrOutboxPublisherDependency){return err}; tenantErrors=append(tenantErrors,errors.New("tenant outbox dispatch failed")); continue }; if result.Claimed<0||result.Claimed>limit{return errors.New("orderroot outbox invalid claimed count")}; remaining-=result.Claimed }
	return errors.Join(tenantErrors...)
}
```

Append these exact descriptors to `requiredMetrics`; the metric validator's existing forbidden-label set remains authoritative:

```go
{Name:"zapna_orderroot_admission_total",Type:"counter",Description:"Order-root admissions by bounded outcome, mode, and stable problem code.",Labels:[]string{"outcome","mode","problem_code"},Owner:"Commerce Platform"},
{Name:"zapna_orderroot_admission_duration_seconds",Type:"histogram",Description:"Order-root admission duration.",Labels:[]string{},Owner:"Commerce Platform/SRE"},
{Name:"zapna_orderroot_lock_wait_seconds",Type:"histogram",Description:"Order-root lock wait by bounded resource class.",Labels:[]string{"resource"},Owner:"Commerce Platform/SRE"},
{Name:"zapna_orderroot_transaction_abort_total",Type:"counter",Description:"Order-root transaction aborts by bounded SQLSTATE.",Labels:[]string{"sqlstate"},Owner:"Commerce Platform/SRE"},
{Name:"zapna_orderroot_commitment_release_total",Type:"counter",Description:"Commitment releases by bounded reason and outcome.",Labels:[]string{"reason","outcome"},Owner:"Commerce Platform"},
{Name:"zapna_orderroot_stock_overcommitment_total",Type:"counter",Description:"Detected stock overcommitment exceptions.",Labels:[]string{},Owner:"Commerce Platform/SRE"},
{Name:"zapna_orderroot_quote_total",Type:"counter",Description:"Quote outcomes.",Labels:[]string{"outcome"},Owner:"Commerce Platform"},
{Name:"zapna_orderroot_expiry_backlog_age_seconds",Type:"gauge",Description:"Age of the oldest due awaiting-payment order.",Labels:[]string{},Owner:"Commerce Platform/SRE"},
{Name:"zapna_orderroot_outbox_lag_seconds",Type:"gauge",Description:"Oldest unpublished order-root outbox age by bounded fact type.",Labels:[]string{"fact_type"},Owner:"Commerce Platform/SRE"},
```

Add exactly one PUT policy object to `api_rate_limit_policy.v1.json`; all POST/GET routes reuse existing policies:

```json
{"policy_key":"orderroot.customer.cart.put.v1","policy_version":1,"route_pattern":"/v1/customer/cart/lines/{listing_id}","method":"PUT","bucket_key_template":"actor:tenant:route","limit":60,"window_seconds":60,"burst":20,"scope":"customer_mutation","owner":"SRE","production":true,"problem_code":"rate.limit_exceeded","retry_after_cap_seconds":60}
```

Create the alert file with this exact Prometheus rule group:

```yaml
groups:
  - name: v2-068-orderroot
    rules:
      - alert: OrderrootAdmissionSystemFailureWarning
        expr: sum(rate(zapna_orderroot_admission_total{outcome="system_failure"}[5m])) / clamp_min(sum(rate(zapna_orderroot_admission_total[5m])), 0.000001) > 0.01 and sum(increase(zapna_orderroot_admission_total[5m])) >= 20
        for: 5m
        labels: {severity: warning, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootAdmissionSystemFailureCritical
        expr: sum(rate(zapna_orderroot_admission_total{outcome="system_failure"}[5m])) / clamp_min(sum(rate(zapna_orderroot_admission_total[5m])), 0.000001) > 0.05 and sum(increase(zapna_orderroot_admission_total[5m])) >= 20
        for: 5m
        labels: {severity: critical, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootStockOvercommitment
        expr: increase(zapna_orderroot_stock_overcommitment_total[10m]) > 0
        for: 5m
        labels: {severity: critical, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootExpiryBacklog
        expr: zapna_orderroot_expiry_backlog_age_seconds > 120
        for: 10m
        labels: {severity: warning, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootAuthorizationOutboxLagWarning
        expr: zapna_orderroot_outbox_lag_seconds{fact_type="orderroot.payment_initiation.authorize.v1"} > 60
        for: 10m
        labels: {severity: warning, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootAuthorizationOutboxLagCritical
        expr: zapna_orderroot_outbox_lag_seconds{fact_type="orderroot.payment_initiation.authorize.v1"} > 300
        for: 5m
        labels: {severity: critical, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
      - alert: OrderrootLockWaitP95
        expr: histogram_quantile(0.95,sum by(le)(rate(zapna_orderroot_lock_wait_seconds_bucket[10m]))) > 1
        for: 10m
        labels: {severity: warning, owner: commerce-platform}
        annotations: {runbook: docs/runbooks/v2-068-orderroot.md}
```

Create the dashboard from this exact valid JSON; the existing observability gate may normalize generated Grafana IDs but must preserve each title/expression:

```json
{"uid":"v2-068-orderroot","title":"V2-068 Order Root","schemaVersion":39,"refresh":"30s","timezone":"utc","tags":["V2-068","orderroot"],"panels":[{"id":1,"title":"Admission system-failure ratio","type":"timeseries","targets":[{"refId":"A","expr":"sum(rate(zapna_orderroot_admission_total{outcome=\"system_failure\"}[5m])) / clamp_min(sum(rate(zapna_orderroot_admission_total[5m])), 0.000001)"}]},{"id":2,"title":"Admission p50/p95","type":"timeseries","targets":[{"refId":"A","expr":"histogram_quantile(0.50,sum by(le)(rate(zapna_orderroot_admission_duration_seconds_bucket[5m])))"},{"refId":"B","expr":"histogram_quantile(0.95,sum by(le)(rate(zapna_orderroot_admission_duration_seconds_bucket[5m])))"}]},{"id":3,"title":"Lock p50/p95","type":"timeseries","targets":[{"refId":"A","expr":"histogram_quantile(0.50,sum by(le)(rate(zapna_orderroot_lock_wait_seconds_bucket[5m])))"},{"refId":"B","expr":"histogram_quantile(0.95,sum by(le)(rate(zapna_orderroot_lock_wait_seconds_bucket[5m])))"}]},{"id":4,"title":"Overcommitments","type":"timeseries","targets":[{"refId":"A","expr":"increase(zapna_orderroot_stock_overcommitment_total[5m])"}]},{"id":5,"title":"Expiry backlog","type":"timeseries","targets":[{"refId":"A","expr":"zapna_orderroot_expiry_backlog_age_seconds"}]},{"id":6,"title":"Commitment releases","type":"timeseries","targets":[{"refId":"A","expr":"sum by(reason,outcome)(rate(zapna_orderroot_commitment_release_total[5m]))"}]},{"id":7,"title":"Outbox lag","type":"timeseries","targets":[{"refId":"A","expr":"zapna_orderroot_outbox_lag_seconds"}]}]}
```

Add this closed validator to `smoke.ts`; existing command execution supplies `runScenario` and artifact hashing:

```ts
export const V2_068_SMOKE_SCENARIOS = Object.freeze({
  "pickup-cod": "checkout.payment_mode_unavailable", "pickup-pay-at-pickup": "", "delivery-cod": "",
  "razorpay-capture": "", "razorpay-expiry": "", "last-stock": "stock.commitment_conflict",
  "last-capacity": "fulfilment_window.full", "import-admission": "", "cancel-release-replay": "",
  "cross-tenant-denial": "object.not_found", "rollback": "",
} as const);
export function assertV2068SmokeMode(mode: string): asserts mode is keyof typeof V2_068_SMOKE_SCENARIOS {
  if (!Object.prototype.hasOwnProperty.call(V2_068_SMOKE_SCENARIOS, mode)) throw new Error(`unsupported V2-068 smoke mode: ${mode}`);
}
```

The verification runner uses this complete command manifest and does not accept caller-supplied commands. After the Plan 15 source commit exists, closed `--stage implementation` executes the entire array and writes `verification-commands.pre-review.json`. After Plan 16, `--stage paired` executes the same entire array and atomically replaces the candidate-wide `verification-commands.json`. Packing is deliberately outside the array: paired runner publishes ledger, then paired pack consumes it; Plan 17 final files, then final pack/gate.

```ts
export const V2_068_COMMANDS = Object.freeze([
  "go test ./internal/orderroot ./internal/httpserver ./internal/jobs ./internal/observability ./internal/ratelimit ./cmd/core -count=1",
  "go test -v -tags=integration ./internal/orderroot ./internal/jobs ./cmd/core -count=1 -timeout=15m",
  "corepack pnpm repo:observability -- --spec V2-068 --report json --out docs/release/production-readiness/v2-068/evidence/observability-gate.json",
  "corepack pnpm repo:security -- --spec V2-068 --out docs/release/production-readiness/v2-068/evidence/security-gate.json",
  "corepack pnpm repo:typecheck --report json", "corepack pnpm repo:test:unit --report json",
  "corepack pnpm source-truth:forbidden-scope -- --spec V2-068 --report json",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode pickup-cod --actor-role role:sre_oncall --request-id req_v2_068_pickup_cod_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode pickup-pay-at-pickup --actor-role role:sre_oncall --request-id req_v2_068_pickup_pay_at_pickup_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode delivery-cod --actor-role role:sre_oncall --request-id req_v2_068_delivery_cod_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode razorpay-capture --actor-role role:sre_oncall --request-id req_v2_068_razorpay_capture_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode razorpay-expiry --actor-role role:sre_oncall --request-id req_v2_068_razorpay_expiry_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode last-stock --actor-role role:sre_oncall --request-id req_v2_068_last_stock_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode last-capacity --actor-role role:sre_oncall --request-id req_v2_068_last_capacity_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode import-admission --actor-role role:sre_oncall --request-id req_v2_068_import_admission_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode cancel-release-replay --actor-role role:sre_oncall --request-id req_v2_068_cancel_release_replay_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode cross-tenant-denial --actor-role role:sre_oncall --request-id req_v2_068_cross_tenant_denial_001",
  "corepack pnpm launch:smoke -- --spec V2-068 --window v2-068-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_068_rollback_001",
]);

export const V2_068_PLAN_FILES = Object.freeze([
  "V2-068-00-plan-index.md","V2-068-01-deep-contract-and-fixtures.md","V2-068-02-deep-contract-review.md",
  "V2-068-03-schema-rls-and-commercial-revisions.md","V2-068-04-schema-review.md","V2-068-05-cart-quote-and-payment-methods.md","V2-068-06-cart-quote-review.md",
  "V2-068-07-stock-rebase-and-commitments.md","V2-068-08-stock-review.md","V2-068-09-atomic-admission-and-lifecycle.md","V2-068-10-admission-review.md",
  "V2-068-11-unregistered-http-adapters.md","V2-068-12-http-review.md","V2-068-13-contract-integration.md","V2-068-14-contract-review.md",
  "V2-068-15-runtime-observability-and-rollback.md","V2-068-16-runtime-review.md","V2-068-17-production-readiness-review.md",
]);
export const V2_068_PLAN_PATHS = Object.freeze(V2_068_PLAN_FILES.map(name=>`docs/plans/V2-068/${name}`));
```

`scripts/repo/v2-068-verification.test.mjs` compares this frozen array byte-for-byte with the approved allowlist above, rejects additions, omissions, reordering, shell metacharacters, unknown stages, and caller-supplied overrides, and asserts both implementation and paired stages execute exactly `V2_068_COMMANDS`. It separately asserts that the Plan 03 integration selector includes `CommercialActivationSerialization`, the Plan 07 selector includes all eight exact live stock tests, and the Plan 09 selector includes `Outbox`. It proves no pack command appears in the array. This makes the runner incapable of silently substituting a broader or weaker verifier or consuming its own not-yet-published ledger.

The inherited `db:migration:check --spec V2-068` command is not a V2-068 verifier because that global CLI currently ignores `--spec`; it cannot substitute for or satisfy any frozen candidate requirement. Plan 15 binds Plan 03 only through the exact non-integration package command and integration-tagged `orderroot` command above, whose named tests include `TestMigrationContract`, `TestSchemaIntegration`, `TestForcedRLS`, and `TestCommercialActivationSerialization`, plus the paired Plan 04 attestation. If Plan 15 later elects to make `scripts/repo/db-gate.ts` V2-068-aware, that shared owner must add focused gate tests before adding the command to `V2_068_COMMANDS`; until then its 89-check output is recorded only as inherited regression evidence.

After the verified Plan 15 source commit, create `evidence/candidate.json` exactly as `{schema_version:"1",spec_id:"V2-068",reviewed_base_sha,candidate_sha,created_at}`. `candidate_sha` equals the Plan 15 source commit. `reviewed_base_sha` is not freely chosen: walk the candidate's first-parent history oldest-to-newest and select the earliest commit for which both fixed 40-hex anchors `94b2167779dbf63eb20602caab4c892a73d9a47a` and `b528df5002b4acf5c11c7e0cd0e44734b8225541` are ancestors; that unique reconciliation commit is the derived base. The gate requires exact constant equality for both anchors, exact derived-base equality, and strict base-before-candidate ancestry; tests reject abbreviations or ambiguity. `v2-068-verification.ts` reads this manifest, requires the candidate to be an ancestor of HEAD, and rejects any committed path outside `docs/release/production-readiness/v2-068/**` in `git diff --name-only candidate_sha..HEAD`; it never replaces the candidate with an evidence-only descendant HEAD. Before executing, it creates a private fresh detached Git worktree at the exact candidate SHA and records exact `candidate_tree_oid=git rev-parse HEAD^{tree}` plus `git_object_format=git rev-parse --show-object-format`; consumers validate the OID length/hex shape for that declared format and compare the exact recomputed OID, never label it a SHA-256 content digest. Before the closed evidence array, the runner verifies the candidate's `packageManager` equals `pnpm@10.12.1`, hashes `package.json` and `pnpm-lock.yaml`, and executes exact setup command `corepack pnpm@10.12.1 install --frozen-lockfile --ignore-scripts` at repository root. Setup failure publishes no ledger. It then requires both hashes, HEAD/tree, and all tracked paths unchanged; ignored `node_modules/**` is the sole dependency output and is never an evidence artifact or status exception for any other path. Commands execute only in that worktree; the first two use `cwd=services/core`, every other command uses repository-root `cwd`. Before and after every command and before evidence publication, the runner requires the same candidate HEAD/tree and parses porcelain-v2 status including staged, unstaged, and untracked paths: only that command's closed reserved evidence outputs may differ. It rejects dirty tracked, staged, untracked, symlink/reparse, wrong-tree, mid-run, or post-run non-evidence changes. Captured evidence is copied by no-follow/hash verification into an external private temporary directory and only atomically published to the invoking evidence-only descendant after the final clean/tree check; the detached worktree is removed without using its state as attestation. It rejects output matching the repository PII scrubber patterns, hashes each captured artifact with SHA-256, and writes the stage's `.tmp` file with `mode: 0o600` before `rename`. Its JSON object is `{schema_version:"1",stage,spec_id:"V2-068",reviewed_base_sha,candidate_sha,candidate_tree_oid,git_object_format,spec_sha256,plan_hashes,plan_set_sha256,setup,entries}`; `setup` is exact `{command:"corepack pnpm@10.12.1 install --frozen-lockfile --ignore-scripts",cwd:".",started_at,ended_at,exit_code:0,result:"passed",package_manager:"pnpm@10.12.1",package_json_sha256,pnpm_lock_sha256}`. It refuses to rename unless setup passed, every plan file exists, and every selected command (including all eleven smokes in both stages) has `exit_code:0`, `result:"passed"`, and `status:"pass"`. `plan_hashes` maps the exact `V2_068_PLAN_PATHS` to lowercase SHA-256. `plan_set_sha256` hashes UTF-8 rows `path+"\n"+plan_hashes[path]+"\n"` in that declared order. Tests reject missing dependencies, bootstrap failure, package-manager/lockfile/package hash drift, setup schema/command substitution, unsupported object formats, wrong OID length/algorithm, and any tree mismatch. After paired stage publishes the ledger, run `production-readiness:pack --stage paired`; that pack requires paired artifacts only. After Plan 17 writes final reviews/verdict, the final pack/gate independently recomputes both values and rejects mismatches plus any absent final file.

Use these exact readiness constants and predicate in the existing evidence/gate modules; the pack reports every returned reason verbatim:

```ts
export const V2_068_PAIRED_REVIEWS = Object.freeze(["01-contract","03-schema","05-commerce","07-stock","09-admission","11-http","13-contract","15-runtime"]);
export const V2_068_PAIRED_BINDINGS = Object.freeze([
  ["01-contract","docs/plans/V2-068/V2-068-01-deep-contract-and-fixtures.md","docs/plans/V2-068/V2-068-02-deep-contract-review.md"],
  ["03-schema","docs/plans/V2-068/V2-068-03-schema-rls-and-commercial-revisions.md","docs/plans/V2-068/V2-068-04-schema-review.md"],
  ["05-commerce","docs/plans/V2-068/V2-068-05-cart-quote-and-payment-methods.md","docs/plans/V2-068/V2-068-06-cart-quote-review.md"],
  ["07-stock","docs/plans/V2-068/V2-068-07-stock-rebase-and-commitments.md","docs/plans/V2-068/V2-068-08-stock-review.md"],
  ["09-admission","docs/plans/V2-068/V2-068-09-atomic-admission-and-lifecycle.md","docs/plans/V2-068/V2-068-10-admission-review.md"],
  ["11-http","docs/plans/V2-068/V2-068-11-unregistered-http-adapters.md","docs/plans/V2-068/V2-068-12-http-review.md"],
  ["13-contract","docs/plans/V2-068/V2-068-13-contract-integration.md","docs/plans/V2-068/V2-068-14-contract-review.md"],
  ["15-runtime","docs/plans/V2-068/V2-068-15-runtime-observability-and-rollback.md","docs/plans/V2-068/V2-068-16-runtime-review.md"],
] as const);
export const V2_068_PAIRED_PLAN_PAIRS = Object.freeze({
  "docs/plans/V2-068/V2-068-01-deep-contract-and-fixtures.md":"docs/plans/V2-068/V2-068-02-deep-contract-review.md",
  "docs/plans/V2-068/V2-068-03-schema-rls-and-commercial-revisions.md":"docs/plans/V2-068/V2-068-04-schema-review.md",
  "docs/plans/V2-068/V2-068-05-cart-quote-and-payment-methods.md":"docs/plans/V2-068/V2-068-06-cart-quote-review.md",
  "docs/plans/V2-068/V2-068-07-stock-rebase-and-commitments.md":"docs/plans/V2-068/V2-068-08-stock-review.md",
  "docs/plans/V2-068/V2-068-09-atomic-admission-and-lifecycle.md":"docs/plans/V2-068/V2-068-10-admission-review.md",
  "docs/plans/V2-068/V2-068-11-unregistered-http-adapters.md":"docs/plans/V2-068/V2-068-12-http-review.md",
  "docs/plans/V2-068/V2-068-13-contract-integration.md":"docs/plans/V2-068/V2-068-14-contract-review.md",
  "docs/plans/V2-068/V2-068-15-runtime-observability-and-rollback.md":"docs/plans/V2-068/V2-068-16-runtime-review.md",
} as const);
export const V2_068_FINAL_REVIEWS = Object.freeze(["architecture-contracts.md","security-transactions.md","operations-readiness.md"]);
export const V2_068_FINAL_RELEASE_FILES = Object.freeze(["independent-review.md","production-readiness-verdict.json"]);
export const V2_068_REQUIRED_COMPONENTS = Object.freeze({
  "docs/plans/V2-068/V2-068-09-atomic-admission-and-lifecycle.md":["plan09","v2-038-refund"],
} as const);
export const V2_068_REQUIRED_CANDIDATE_EVIDENCE = Object.freeze([
  "evidence/candidate.json",
  "evidence/verification-commands.pre-review.json",
  "evidence/verification-commands.json",
  "evidence/observability-gate.json",
  "evidence/security-gate.json",
]);
export const V2_068_REQUIRED_SMOKE_EVIDENCE = Object.freeze(Object.keys(V2_068_SMOKE_SCENARIOS).sort().map(mode=>
  `evidence/smoke/${mode}.v2-068-staging-candidate-001.json`
));
export function v2068BlockReasons(packet: V2068Packet, stage: "paired"|"final"): string[] {
  const reasons:string[]=[];
  reasons.push(...candidateEvidenceReasons(packet));
  for (const dir of V2_068_PAIRED_REVIEWS) for (const file of ["review.md","finding-resolution.json","verification-commands.json"]) if (!packet.files.has(`reviews/${dir}/${file}`)) reasons.push(`missing:${dir}/${file}`);
  const expectedClaims=V2_068_PAIRED_BINDINGS.map(v=>v.join("|")).sort();
  const actualClaims=packet.paired_reviews.map(r=>[r.directory,r.plan_path,r.review_plan_path].join("|")).sort();
  if (new Set(actualClaims).size!==expectedClaims.length || JSON.stringify(actualClaims)!==JSON.stringify(expectedClaims)) reasons.push("paired_review_set_mismatch");
  for (const review of packet.paired_reviews) {
    const expectedReviewPlan=V2_068_PAIRED_PLAN_PAIRS[review.plan_path as keyof typeof V2_068_PAIRED_PLAN_PAIRS];
    if (!expectedReviewPlan || review.review_phase!=="candidate_refresh" || review.candidate_sha!==packet.candidate_sha || review.reviewed_head_sha!==packet.candidate_sha || review.reviewed_base_sha!==packet.reviewed_base_sha || packet.reviewed_base_sha!==packet.derived_reviewed_base_sha || review.reviewed_base_sha===review.candidate_sha || !packet.isAncestor(review.reviewed_base_sha,review.candidate_sha) || review.spec_sha256!==packet.spec_sha256 || review.plan_sha256!==packet.plan_hashes[review.plan_path] || review.review_plan_path!==expectedReviewPlan || review.review_plan_sha256!==packet.plan_hashes[expectedReviewPlan]) reasons.push(`paired_review_hash_mismatch:${review.plan_path}`);
    const requiredComponents=V2_068_REQUIRED_COMPONENTS[review.plan_path as keyof typeof V2_068_REQUIRED_COMPONENTS]??[];
    const componentChain=[review.reviewed_base_sha,...review.components.map(c=>c.sha),packet.candidate_sha];
    if (JSON.stringify(review.components.map(c=>c.name))!==JSON.stringify(requiredComponents) || review.components.some(c=>!/^[0-9a-f]{40}$/.test(c.sha)) || componentChain.some((sha,i)=>i>0 && (sha===componentChain[i-1] || !packet.isAncestor(componentChain[i-1],sha)))) reasons.push(`paired_review_components_mismatch:${review.plan_path}`);
    if (review.verdict!=="APPROVE_SLICE_SCOPE") reasons.push(`paired_review_blocked:${review.plan_path}`);
    if (review.findings.some(f=>["P0","P1","P2"].includes(f.severity))) reasons.push(`paired_review_material_findings:${review.plan_path}`);
    reasons.push(...pairedCommandLedgerReasons(packet,review));
  }
  if (packet.spec_sha256!=="B26A68C5B921C00E617B500FEE394F5FC7A3B096EC81DC56D67A459E1BCA115B") reasons.push("spec_hash_mismatch");
  if (packet.recomputed_plan_set_sha256!==packet.plan_set_sha256) reasons.push("plan_set_hash_mismatch");
  if (packet.reviewed_candidate_sha!==packet.candidate_sha) reasons.push("candidate_sha_mismatch");
  if (stage==="final") {
    for (const file of V2_068_FINAL_REVIEWS) if (!packet.files.has(`reviews/final/${file}`)) reasons.push(`missing:final/${file}`);
    for (const file of V2_068_FINAL_RELEASE_FILES) if (!packet.files.has(file)) reasons.push(`missing:${file}`);
    const actualFinalPaths=packet.final_reviews.map(r=>r.path.replace(/^reviews\/final\//,"")).sort();
    if (new Set(actualFinalPaths).size!==V2_068_FINAL_REVIEWS.length || JSON.stringify(actualFinalPaths)!==JSON.stringify([...V2_068_FINAL_REVIEWS].sort())) reasons.push("final_review_set_mismatch");
    for (const review of packet.final_reviews) {
      if (review.candidate_sha!==packet.candidate_sha || review.spec_sha256!==packet.spec_sha256 || review.plan_set_sha256!==packet.plan_set_sha256) reasons.push(`final_review_hash_mismatch:${review.path}`);
      if (review.recommendation!=="APPROVE_PRODUCTION_READY") reasons.push(`final_review_blocked:${review.path}`);
      if (review.findings.some(f=>["P0","P1","P2"].includes(f.severity))) reasons.push(`final_review_material_findings:${review.path}`);
    }
    if (new Set([...packet.final_reviewers.map(r=>r.identity),packet.release_reviewer.identity]).size!==4) reasons.push("reviewers_not_distinct");
    if (packet.verdict_candidate_sha!==packet.candidate_sha || packet.verdict_spec_sha256!==packet.spec_sha256 || packet.verdict_plan_set_sha256!==packet.plan_set_sha256) reasons.push("verdict_hash_mismatch");
    if (packet.verdict!=="APPROVE_PRODUCTION_READY" || packet.verdict_blockers.length!==0) reasons.push("unconditional_approval_missing");
  }
  return reasons;
}
```

`pairedCommandLedgerReasons` is implemented in the same evidence module, not supplied by the packet. The module also owns closed phase-aware `V2_068_PAIRED_EXPECTED_COMMANDS`, keyed by implementation-plan path and containing literal ordered command/cwd pairs. Candidate refresh normally uses the implementation plus review commands, but the `13-contract` binding uses exactly Plan 14's ordinary active-candidate verification block instead of Plan 13's preview-only slice commands; preview flags in refreshed evidence are rejected. Tests bind every allowlist/phase to the hashed plan files and fail when a command is added, removed, reordered, cwd-changed, or taken from the wrong phase. The helper requires exactly one paired command ledger for the plan; rejects unknown/missing schema fields; requires `review_phase=candidate_refresh`, reviewed base/candidate/reviewed-head/plan/review-plan equality with the attestation; deep-compares commands to the phase's closed allowlist; requires every exit `0` and result `passed`; and recomputes every artifact SHA-256. Pack uses Git ancestry, not attested booleans, to verify base→component→candidate order; Plan 09's review requires exactly the two sorted components above and every other review requires an empty component array. It returns stable `paired_commands_*:<plan_path>` reasons for absence, schema mismatch, command drift, wrong phase, failure, missing artifact, or hash mismatch. No Markdown narrative or caller-supplied command list is accepted.

`candidateEvidenceReasons` is implemented in that same shared evidence module and is called by both paired/final pack and the final gate through `v2068BlockReasons`; the caller cannot supply parsed evidence or a pass boolean. It opens the exact `V2_068_REQUIRED_CANDIDATE_EVIDENCE` and all eleven `V2_068_REQUIRED_SMOKE_EVIDENCE` paths from disk with no-follow canonical containment, rejects missing/extra/unknown schema fields, and independently parses them. It recomputes the unique reviewed base from the two fixed anchors, candidate ancestry/tree OID and object format, the frozen spec hash, all eighteen plan hashes, and the ordered plan-set hash. It validates each ledger's exact pinned setup command, package manager, zero exit/pass result, candidate `package.json`/`pnpm-lock.yaml` hashes, and setup-before-entry timestamps. It requires `verification-commands.pre-review.json` to have `stage="implementation"` and `verification-commands.json` to have `stage="paired"`; for both it deep-compares the ordered command/cwd array to exact `V2_068_COMMANDS` and the fixed cwd rule, requires every exit `0`, result/status pass, monotonic timestamps, candidate/base/tree/spec/plan hashes, and rehashes every referenced artifact. Implementation-run artifacts are immutable under `evidence/stages/implementation/**`; paired-run artifacts are immutable under `evidence/stages/paired/**`, while the exact thirteen current generated paths (two gate outputs and eleven smoke outputs) are byte-for-byte copies of the paired artifacts. No later stage overwrites an earlier ledger's referenced bytes.

The two native gate outputs use exact V2-068 shape `{schema_version:"1",spec_id:"V2-068",candidate_sha,status:"pass",generated_at,checks}` where `checks` is a nonempty ordered array of exact `{name,status:"pass",artifacts:[{path,sha256}]}` objects; unknown fields, empty checks, failed status, or any missing/hash-mismatched artifact blocks. Each smoke uses the exact schema and protected-CI authority contract above, has the path's exact mode and one passing same-named scenario, matches the manifest candidate/deployment/stack/artifact hashes, and is referenced by the paired ledger's matching command entry. The two current gate outputs plus eleven current smoke outputs—the exact thirteen generated current paths—must be byte-for-byte copies of their paired-stage immutable artifacts. At every pack/gate invocation the helper repeats the live GitHub workflow/run/environment/deployment/artifact verification and external-root no-follow/PII/hash validation; cached/self-attested authority never passes. Stable reasons distinguish `candidate_evidence_missing`, `candidate_evidence_schema`, `candidate_evidence_stage`, `candidate_evidence_command`, `candidate_evidence_failure`, `candidate_evidence_hash`, `candidate_evidence_tree`, and `candidate_evidence_authority` with the affected path. Tests mutate every field/path/stage/command/cwd/exit/status/hash/tree/plan/smoke mode and mock stale, unavailable, or mismatched live authority; each mutation must block both paired pack and final gate.

Build runtime composition one registration at a time:

- [ ] Add `TestCoreComposition_OrderrootConstructedOnce`; run RED; add one constructor call in `cmd/core/main.go`; run GREEN.
- [ ] Add `TestRuntimeRouteRecordsExcludeV2068BeforeRegistration`; run it on the Plan 13 checkpoint. Then change the unlanded seed/code records to active, append the reviewed helper, register documentation routes in ordinary BuildAPI, remove the temporary generator flag/writer/branch and both API/forbidden-scope preview branches, and register all fourteen handlers/controls plus lifecycle/entry-guard gates in the same source change. Run `go test ./internal/api ./internal/apiversioning ./internal/httpserver ./cmd/core -run 'Test.*Orderroot|Test.*V2068|TestRuntimeRouteControlPlan|Test.*Registry' -count=1`, both ordinary API generations, drift, compatibility, and ordinary `source-truth:forbidden-scope -- --spec V2-068 --report json` before committing. Prove `--preview-contract-set v2-068` is rejected by both gates after activation, Runtime/ordinary OpenAPI/database each contain every active operation exactly once, nonlocal reconciliation is clean, partial lifecycle mismatch stops before actor auth/idempotency/resolver/handler, and default-off guarded entries stop after actor auth/rate but before object resolution/capability authorization/idempotency.
- [ ] Add one handler-registration inventory assertion per operation ID; run RED; register that handler once in `httpserver/server.go`; run GREEN before the next route.
- [ ] Add RED/GREEN route-security cases for `{order_id}` extraction; own-order, other-customer concealment, operator in/out of assigned outlet, service fact in/out of claimed outlet, collection routes, missing resolver/dependency, and lookup errors. Implement only the thin resolver above; unknown predicates and header-derived fake object scope must remain rejected.
- [ ] Add one guard case at a time (unset, false, true, malformed) to composition tests; implement typed parsing with unset/malformed=false; rerun GREEN.
- [ ] Add one rate-policy key assertion per route family; run RED; append one existing policy row; run GREEN.
- [ ] Add `TestPaymentExpiryJob_Replay`; run RED; create the job with `Interface.ExpireAwaitingPayment`; run GREEN. Add immutable-cutoff, one-page-per-scope, 1,000-order global cap, stable scope sort, 30-second-bucket rotation, continuously growing backlog, multi-tenant fairness across consecutive invocations, two-concurrent-scheduler deterministic-key winner/replay, context cancellation, and shutdown cases one RED/GREEN at a time. Assert every command in one run receives the same `Before`, no invocation follows `NextCursor`, and no run examines above its cap.
- [ ] Add `TestCompareScope_TenantStoreOutlet`; run RED; implement the exact `compareScope` above and prove stable tenant, then store, then outlet ordering before the fairness tests.
- [ ] Add `TestOrderrootOutboxDispatchJob`; run RED; create the thin job with `Interface.DispatchOutbox`; run GREEN. Add unique owner, fixed limit/duration, canonical ordering, 30-second rotation, global bound, context cancellation, typed global-dependency stop, tenant-local scrubbed error aggregation, and dependency-missing tests. Keep the first canonical tenant permanently failing across repeated runs and prove later tenants drain without exceeding the budget; feed incomplete results to observability and prove they can raise but never lower/clear lag. Reuse Plan 09 for database/publish semantics—this file contains no row query or retry policy.
- [ ] Add each metric descriptor/allowed-label assertion separately; bind one Plan 09 telemetry callback or bounded batch-result age to one counter/histogram/gauge at a time; rerun. Add multi-tenant aggregation tests where an early scope is stale and the last is healthy, fact-type minima differ, a scope is skipped by the global cap, and cancellation occurs. Prove one publish per run, complete healthy enumeration may clear, incomplete runs never lower, and later complete enumeration recovers. Add PII/high-cardinality negative cases after every descriptor and a source scan proving runtime owns no order/outbox SQL.
- [ ] Create the Grafana file with one panel per published metric; run observability gate after each panel. Create the alert file with one rule per exact threshold; run its named test after each rule.
- [ ] Add `--out` RED in `security-gate.test.mjs`; implement parsing and the existing atomic temp-write/rename helper in `security-cli.mjs`; rerun GREEN for pass, failure, and invalid path.
- [ ] Create `v2-068-verification.test.mjs` with fake-command pass/fail/PII/atomic-ledger cases one at a time. Implement this exact record shape and one runner behavior per GREEN:

```ts
type VerificationEntry = {
  command: string; cwd: string; exit_code: number; result: "passed"; status: "pass";
  summary: string; started_at: string; ended_at: string;
  actor: string; tool: string; artifacts: { path: string; sha256: string }[];
};
```

- [ ] Add the `v2-068:verify` package script only after the runner tests pass; execute it with required DB/staging env and verify the ledger candidate SHA/spec hash and every artifact hash.
- [ ] Add readiness-packet tests for each paired review directory, then three-distinct-final-reviewer and unconditional-verdict tests separately; extend pack/gate one failed check at a time.
- [ ] Add smoke scenarios one mode at a time; run the scenario RED against absent registration, register it, then run staging GREEN and attach scrubbed evidence.
- [ ] Add a test proving `--spec V2-068 --mode unknown` exits nonzero and cannot reach the generic-success branch; add readiness coverage requiring all eleven exact output paths.
- [ ] Execute rollback steps from the runbook in staging and prove order reads/releases remain green after each guard change.

- [ ] **Task 1: Add failing composition tests.** Assert one construction/registration per route/job, default-off guards, missing dependency fail-closed, and split the existing combined route authorization without weakening replay checks: outer problem/request handling, lifecycle parity gate, internal-version gate for only the two fact routes, trusted actor/tenant authentication, rate, pre-idempotency entry guard, object resolution/generic capability authorization, strict producer-capability authorization for internal facts, idempotency where required, then handler. Prove missing/unsupported internal versions return `426` with zero auth/rate/guard/resolver/producer/idempotency/audit/handler calls and a supported `1` proceeds; prove lifecycle mismatch never reaches version/auth/guard/idempotency/resolver/handler; prove each disabled cart/preview/admission operation—including reorder—never calls `GetOrder`, any DB seam, `Store.Begin`, or audit; and prove identical-key retry after enablement executes normally. A completed stored-response replay must still rerun object resolution and deny after ownership/scope loss, and must rerun producer authorization and deny after V2-012/V2-016/V2-028 closed-capability loss, before returning bytes. Each producer denial writes exactly one protected existing `authorization.route.denied` audit with the foundation-required trusted ActorID before idempotency and zero mutation-success/domain audit, then returns no stored bytes; ActorID remains absent from response/log/`SafeDiff`. Assert strict body decode is bounded and raw bytes/hash are unchanged; assert no alternate DB/provider client.
- [ ] **Task 2: Wire the runtime minimally.** Extend existing constructors/registries only. Keep every business decision in `orderroot` and every provider call in V2-012.
- [ ] **Task 3: Add expiry/outbox worker tests.** Cover bounded scan/retry, deterministic-key concurrent winner/replay, shutdown/backlog, and tenant isolation with fake clock plus live Postgres where needed. Do not add lease columns or a second claim authority.
- [ ] **Task 4: Add telemetry and privacy tests.** Assert exact metric names/allowed labels, safe structured log fields, trace spans around transaction/lock phases, and PII scrubber behavior.
- [ ] **Task 5: Add native security evidence output.** Write a failing security CLI test for `--out`, then extend `security-cli.mjs` with the existing gate-runner atomic JSON writer pattern. Assert a successful gate writes valid JSON and a failing gate returns nonzero without publishing a pass artifact.
- [ ] **Task 6: Add the exact evidence runner.** `v2-068-verification.ts` accepts only `--stage implementation|paired`, creates the clean detached exact-candidate worktree above, verifies/hashes the pinned package authority, runs and records the exact frozen-lockfile setup, then executes the same exact closed command/cwd array there. It aborts on setup/command nonzero or tree/status mutation, captures scrubbed stdout/stderr and every generated artifact into the immutable stage namespace, records setup plus command/cwd/exit/result/summary/start/end/actor/tool/artifact SHA and manifest candidate/tree identity, and atomically renames a temporary ledger to the stage's reserved path only after all commands and final checks pass. Tests fake process execution and prove missing dependencies, bootstrap failure, lockfile/package/package-manager drift, setup substitution, failure/unknown stage, a non-ancestor candidate, unsupported object format, wrong tree OID, dirty tracked/staged/untracked input, non-evidence descendant, mid-command/post-command mutation, symlink/reparse output, or overwritten earlier-stage artifact cannot publish a passing ledger. Add package script `v2-068:verify`; keep pack commands outside it.
- [ ] **Task 7: Bind review artifacts in stage-aware readiness tooling.** Enforce the exact paired attestation/command-ledger JSON and final YAML-frontmatter schemas from Plan 00. Add the closed binding, plan-pair, required-component, expected-command, candidate-evidence, smoke, and final-path sets plus `candidateEvidenceReasons` and `pairedCommandLedgerReasons` exactly as specified. Paired pack requires exact independently parsed implementation/paired ledgers, native gates, all eleven live-authority smokes, and exactly one directory/implementation/review-plan claim for each of eight bindings, with no Plan 17 file; it rejects a freely chosen or stale base, a base not equal to the unique two-anchor derived commit, wrong candidate/tree/object format, swapped/sibling/duplicate/equal/non-ancestor components, stale/wrong plan pair/hash, command/cwd/stage drift, failed/unhashed/overwritten command artifact, stale/unavailable protected-CI authority, a non-approval paired verdict, or paired P0-P2. Final pack/gate rerun that same candidate evidence consumer and additionally require exactly the three final paths, `independent-review.md`, and `production-readiness-verdict.json`; four distinct reviewer identities; matching candidate/spec/per-plan/plan-set hashes on both reviews and release verdict; every final recommendation equal to `APPROVE_PRODUCTION_READY`; no final P0-P2; and an approving release verdict with an empty blocker list. Add one RED/GREEN case for every missing/duplicate/wrong evidence or directory claim, stale/forged base/candidate/spec/tree, unsupported OID algorithm, missing/extra/wrong/swapped/sibling/equal/non-ancestor component, stale implementation or review plan, wrong pair/mapping/plan-set, candidate or paired command schema/stage/allowlist/cwd/exit/artifact/hash failure, missing/wrong-mode smoke, failed gate, live-authority failure, missing/duplicate final path, duplicate reviewer, paired/final blocking verdict or material finding, nonempty release blockers, conditional verdict, non-evidence descendant, and accidental final requirement at paired stage.
- [ ] **Task 8: Write the runbook and automated drills.** Include prerequisites, dashboards/alerts, diagnosing domain vs SQL/provider failures, the exact V2-012 `payments.razorpay.order_create.enabled` provider-issuance stop before commerce/admission/preview guards, stuck expiry/outbox recovery, overcommitment investigation, forward repair, and proof that releases remain active. The rollback drill must queue authorization before disabling issuance, observe zero provider calls with recoverable work retained, and keep expiry/cancellation/release green.
- [ ] **Task 9: Fix the source candidate and protected deployment.** On `codex/v2-068-integration`, prove all five migrations are present together and none was deployed from a partial candidate. Run focused/source gates first and commit only source/runtime/operations/generated paths with `git commit -m "feat(v2-068): wire orderroot runtime"`. This is the first commit eligible to become a deployable candidate, subject to Plans 16/17 and external evidence. Record the reconciled integration-base SHA and this source commit in the exact `evidence/candidate.json`, prove base→candidate ancestry, then deploy that exact active-lifecycle manifest candidate with guards enabled only in the protected staging environment. Capture the private release-stack proof containing the candidate SHA before any staging command or implementation-stage ledger runs. Do not publish either verification ledger in this task.
- [ ] **Task 10: Execute trusted smokes and publish implementation evidence.** Against only the Task 9 protected deployment, run `v2-068:verify --stage implementation`; its closed array executes all eleven exact staging smokes along with the source/security/observability commands and publishes `verification-commands.pre-review.json` only after every check passes. Verify the protected workflow/run/deployment/artifact authority live through the GitHub API before accepting bytes. Prove pickup COD is rejected with `checkout.payment_mode_unavailable`, pickup pay-at-pickup succeeds, supported delivery COD succeeds, and Razorpay authorize/capture/expiry succeeds after its dependency merges; run last-stock/last-capacity races, import/admission race, cancellation/release replay, cross-tenant denial, and the queued-authorization rollback drill. Validate authority/provenance/canonical roots/no-follow/PII/hash binding before storing only scrubbed derived outputs under the reserved evidence directory; unavailable authority, local, or hand-authored fixtures are blockers. Commit only `docs/release/production-readiness/v2-068/**` as an evidence-only descendant. Plan 16 and Plan 17 reuse both manifest SHAs; any later non-evidence path change requires a new source candidate and complete re-review.

## Verification

```powershell
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
corepack pnpm v2-068:verify -- --stage implementation
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
```

Run Linux/cloud `go test -race ./internal/orderroot ./internal/jobs ./internal/httpserver -count=1`. Every command must exit `0`; missing DB/staging/dashboard/alert/provider/upstream contract is a blocker. Plan 16 must approve before Plan 17.
