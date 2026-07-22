# V2-012 API Contract And Generated Client Integration Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`. Rebase onto current main after competing shared-file work merges.

**Goal:** Publish exactly the five active V2-012 routes, safe schemas, capability mappings, namespace seed, compatibility fixtures, and generated TypeScript client.

**Bounded scope:** Contract only. No provider behavior, order/refund transaction, runtime provider composition, app checkout UI, public refund, settlement, or legacy route.

**Architecture:** V2-050 `api.RuntimeRouteRecords` remains the source for server/OpenAPI/registry reconciliation. Huma schemas expose safe typed views. Generated clients come only from the canonical OpenAPI generator. Customer order ownership and operator access are enforced through V2-026/V2-068 predicates, never request tenant/store fields.

**Foundation evidence:** V2-050 is merged; current OpenAPI/client have no payment routes. `specs/_route_namespace_registry.md` contains stale legacy V2-012 settlements and old paths and must be corrected here. `codex/v2-033-parser-staging` touches the same shared files, so this plan must start after that work merges or an explicit integration base is agreed.

**Owning files:**

- Create `services/core/migrations/202607210012_v2_012_route_registry_seed.sql`
- Modify `services/core/internal/api/route_record.go`
- Modify `services/core/internal/api/route_record_test.go`
- Modify `services/core/internal/api/openapi.go`
- Modify `services/core/internal/api/openapi_test.go`
- Modify `services/core/internal/api/problem.go`
- Modify `services/core/internal/authz/capability.go`
- Modify `services/core/internal/authz/capability_test.go`
- Modify `specs/_route_namespace_registry.md`
- Modify `specs/_capability_registry.md`
- Modify `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Modify `packages/api-contracts/openapi/core.v1.json`
- Modify `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Create `packages/api-contracts/fixtures/v2-012-razorpay-routes.valid.json`
- Create `packages/api-contracts/fixtures/v2-012-authority-fields.invalid.json`
- Create `packages/api-contracts/fixtures/v2-012-forbidden-routes.invalid.json`
- Modify `scripts/repo/api-gate.ts`
- Modify `scripts/repo/api-gate.test.mjs`
- Regenerate `packages/api-client-ts/src/generated/core.ts`
- Regenerate `packages/api-client-ts/openapi-client-manifest.json`

Do not hand-edit generated output.

## Task 1: Publish Route And Capability Facts

- [ ] Add only the five Plan 00 routes with stable operation IDs, media types, auth modes, request limits, and safe problems.
- [ ] Publish `order.payment.create` for customer create/callback; reuse merged `order.read` with customer ownership; publish `payments.razorpay.diagnostics.read` with outlet/order scope for the operator safe view.
- [ ] Publish `payments.razorpay.credentials.manage` for the private, step-up, audited provider-config activation command. Do not expose credential values or add a credential HTTP route.
- [ ] Webhook route uses provider signature + server-owned binding, no bearer/client tenant authority.
- [ ] Keep refund execution private service identity; do not add a public refund capability.
- [ ] Remove/tombstone stale generic refunds, settlements, transfers, tenant payment profiles, old `/v1/orders/...` shapes, and legacy `payment_method_remove` association from active V2-012 rows.
- [ ] Seed the exact route registry through the reserved migration without modifying applied V2-050 migrations.

## Task 2: Define Safe Schemas

- [ ] Request bodies contain only callback object IDs/signature and no trusted amount/store/account fields.
- [ ] `CheckoutOrderView` contains provider key ID, provider order ID, integer amount paise, `INR`, expiry, receipt, and safe display fields required by V2-010; never key secret/webhook secret.
- [ ] `PaymentView` contains safe state, required/refundable/refunded paise, expiry, retryability, and last safe problem.
- [ ] Customer read proves order ownership; operator read requires capability and tenant/store scope.
- [ ] Publish all Plan 00 problem codes and examples; exclude provider bodies and PII.

## Task 3: Generate And Verify

- [ ] Add contract tests that fail on any sixth route, legacy settlement/transfer/refund route, caller-controlled authority field, float amount, or raw provider payload.
- [ ] Extend `scripts/repo/api-gate.ts` to load all three V2-012 fixtures and enforce the exact five-route/authority-field/forbidden-route rules; add red/green coverage in `scripts/repo/api-gate.test.mjs`.
- [ ] Run the existing generator, inspect the diff, and update compat baseline only for intentional additive changes.
- [ ] Prove existing client exports remain compatible and V2-010 can import the new operation types without app changes.

Run:

```powershell
function Invoke-Checked([scriptblock]$Command) {
  & $Command
  if ($LASTEXITCODE -ne 0) { throw "native command failed with exit $LASTEXITCODE" }
}
Invoke-Checked { corepack pnpm api:generate --report json --spec V2-012 }
Invoke-Checked { corepack pnpm api:lint --report json --spec V2-012 }
Invoke-Checked { corepack pnpm api:check-drift --report json --spec V2-012 }
Invoke-Checked { corepack pnpm api:compat --report json --spec V2-012 }
Push-Location services/core
go test ./internal/api ./internal/apiversioning ./internal/authz -run 'Test.*(V2012|Payment|Razorpay)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
Invoke-Checked { corepack pnpm repo:typecheck --report json }
```

Expected: five routes exactly; generated drift is zero; compatibility passes; no app or provider runtime edit.

## Task 4: Independent Review

- [ ] Ask two independent `gpt-5.6 Luna` reviewers with `high` or greater reasoning: V2-050 route/generated ownership and V2-026 auth/privacy/capability coverage.
- [ ] Fix all valid P0–P2 findings and repeat to `REVIEW_CLEAN`.
- [ ] Save route inventory, generated-diff evidence, command exits, and verdicts under `docs/release/production-readiness/v2-012/evidence/06-api-contract/`.

**Acceptance criteria:** Exactly five active routes; no public refund; safe integer-paise schemas; capability/ownership predicates are explicit; canonical generated client is current; stale legacy scope is not active.

**Dependencies and concurrency:** Requires reviewed Plans 03–05 contracts plus merged V2-003/V2-038/V2-068 exact data contracts. Must start after V2-033 shared-file integration merges. It cannot run concurrently with another branch editing these shared contract files.
