# V2-003 Contract Fixtures And Integration Handoff Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Prove all V2-003 rule slices compose through one stable data-only interface and publish exact later-owner contracts without editing shared runtime/generated files.

**Architecture:** Cross-slice fixtures exercise the focused public decision/projection functions only. An AST import test enforces the pure-module seam. A handoff manifest publishes route, capability, problem, fact, and effect mappings for later V2-068/V2-050 integration.

**Tech Stack:** Go 1.26.4 standard library (`errors`, `fmt`, `sort`, `strings`, `time`, `go/ast`, `go/parser`, `go/token`, `encoding/json`, `testing`), JSON fixtures.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `golang-testing`
- `golang-security`
- `codebase-design`
- `verification-before-completion`

Apply Ponytail by using standard-library AST/JSON support and one handoff manifest. Add no dependency scanner, schema generator, event framework, test DSL, or runtime adapter.

## Files

- Create: `services/core/internal/orderlifecycle/contract_test.go`
- Create: `services/core/internal/orderlifecycle/architecture_test.go`
- Create: `services/core/internal/orderlifecycle/testdata/handoff/payment_expiry_cancel.json`
- Create: `services/core/internal/orderlifecycle/testdata/handoff/picking_shortage_delivery.json`
- Create: `services/core/internal/orderlifecycle/testdata/handoff/pickup_completion.json`
- Create: `services/core/internal/orderlifecycle/testdata/handoff/contract.json`

## Handoff Ownership Matrix

| Owner | Consumes/implements |
|---|---|
| V2-004 | Tenant transaction, idempotency BeginTx/CompleteTx, audit, problem envelope, worker/webhook foundation |
| V2-012 | Verified payment/refund facts and provider execution |
| V2-013 | Operator-safe order/exception projections and recovery adapter |
| V2-016 | Picker claim/line/pack/pickup facts |
| V2-026 | Capabilities, object predicates, service identity, audit requirements |
| V2-028 | Rider claim/delivery/COD/failure/return facts |
| V2-038 | Refund trigger eligibility, non-overlap, remaining liability, exact obligation amount |
| V2-040 | Exactly-once supermarket invoice consumption after delivered/collected |
| V2-050 | Route records, problems, OpenAPI, generated TypeScript client |
| V2-068 | Sole orderroot transaction, persistence, locks, stock/window/refund/audit/outbox effects |
| V2-071 | Immutable window snapshot and deterministic capacity facts |

### Task 1: Add forbidden-import architecture test

- [ ] **Step 1: Write the test**

```go
import (
	"io/fs"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestOrderLifecycleHasNoRuntimeAuthorityImports(t *testing.T) {
	t.Parallel()
	allowed := map[string]bool{
		"errors": true,
		"fmt":    true,
		"sort":   true,
		"strings": true,
		"time":   true,
	}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(info fs.FileInfo) bool {
		return !strings.HasSuffix(info.Name(), "_test.go")
	}, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, imp := range file.Imports {
				path, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if !allowed[path] {
					t.Errorf("non-stdlib or unreviewed production import %q", path)
				}
			}
		}
	}
}
```

- [ ] **Step 2: Run**

```powershell
Push-Location services/core/internal/orderlifecycle
go test -run TestOrderLifecycleHasNoRuntimeAuthorityImports -count=1
Pop-Location
```

Expected: PASS.

### Task 2: Add complete cross-slice sequence fixtures

- [ ] Define a standard fixture with:
  - initial `OrderFacts`;
  - ordered fixture-only operation discriminators plus the corresponding typed `PaymentCommand`, `CancellationCommand`, `PickingCommand`, or `FulfilmentCommand` payload;
  - expected accepted/rejected decision;
  - expected code, timeline, and effects;
  - complete next immutable snapshot after every accepted command.
- [ ] Cover:
  - capture-before-expiry and expiry-before-late-capture;
  - cancel-before-first-Picked and first-Picked-before-cancel;
  - prior partial unavailable followed by all unavailable;
  - COD partial shortage followed by delivery and custody prerequisite;
  - pickup pay-at-pickup payment-before-collection;
  - terminal replay/no-reopen;
  - delivered/collected completion facts.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestCrossSliceContractFixtures -count=1
Pop-Location
```

Expected: every fixture passes without accessing unexported implementation.

### Task 3: Publish exact route and transport handoff

- [ ] Encode these routes in `testdata/handoff/contract.json`:

| Method | Route | Capability | Object predicate |
|---|---|---|---|
| GET | `/v1/customer/orders` | `order.read` | `customer_owns_order` |
| GET | `/v1/customer/orders/{order_id}` | `order.read` | `customer_owns_order` |
| POST | `/v1/customer/orders/{order_id}/cancel` | `order.cancel` | `customer_owns_order` |
| POST | `/v1/customer/orders/{order_id}/reorder` | `order.reorder` | `customer_owns_order` |
| GET | `/v1/operator/orders` | `order.operator.read` | `actor_outlet_matches_order` |
| GET | `/v1/operator/orders/{order_id}` | `order.operator.read` | `actor_outlet_matches_order` |
| POST | `/v1/internal/orders/{order_id}/payment-facts` | `order.payment_fact.apply` | `service_fact_matches_order_scope` |
| POST | `/v1/internal/orders/{order_id}/fulfilment-facts` | `order.fulfilment_fact.apply` | `service_fact_matches_order_scope` |

`POST /v1/customer/orders` remains V2-068 admission ownership.

In-process monorepo workers call `orderroot` directly. The internal HTTP routes are constrained adapters for authenticated service producers; neither path bypasses the same orderroot command.

- [ ] Include exact transport mappings:
  - domain codes `order.cancellation_window_closed`, `order.action_disabled`;
  - generic V2-004 problems;
  - normalized `payment.not_required`;
  - idempotency scope/fingerprint requirements;
  - controlled reason/audit requirements;
  - `X-Internal-API-Version: 1` for internal adapters.

- [ ] Add a test that loads the manifest and rejects missing/duplicate routes, capabilities, problem mappings, or owners.

### Task 4: Publish full-production integration gates

- [ ] Add manifest gates requiring later evidence for:
  - non-`BYPASSRLS` Postgres tenant/customer/outlet isolation;
  - idempotency record locked before orderroot;
  - orderroot/slot/stock lock order;
  - atomic order/stock/window/refund/audit/outbox/idempotency completion;
  - real V2-012/V2-016/V2-028/V2-038/V2-071 fact application;
  - API route/object-predicate/OpenAPI/generated-client compatibility;
  - privacy/log redaction;
  - staging smoke and rollback;
  - V2-003-aware forbidden-scope, DB, security, observability, readiness-pack, and readiness-gate tooling.
  - V2-068 admission evidence that persists `ExpiresAt = admitted_at + 10 minutes` atomically.
  - V2-013 operator board, exception projection, and recovery-adapter evidence.
  - V2-040 exactly-once consumption of delivered/collected completion facts for supermarket invoice issuance.

These are blockers, not local implementation steps.

### Task 5: Verify and commit

- [ ] Run:

```powershell
Push-Location services/core
$unformatted = Get-ChildItem ./internal/orderlifecycle -Filter *.go |
  ForEach-Object { gofmt -l $_.FullName }
if ($unformatted) { $unformatted; Pop-Location; exit 1 }
go test ./internal/orderlifecycle -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

- [ ] Record evidence in `docs/release/production-readiness/v2-003/reviews/09-handoff/verification-commands.json`.
- [ ] Commit:

```powershell
git add services/core/internal/orderlifecycle/contract_test.go `
  services/core/internal/orderlifecycle/architecture_test.go `
  services/core/internal/orderlifecycle/testdata/handoff `
  docs/release/production-readiness/v2-003/reviews/09-handoff/verification-commands.json
git commit -m "test(v2-003): publish lifecycle integration handoff"
```

## Acceptance Criteria

- [ ] All behavior slices compose through public data-only types.
- [ ] Forbidden runtime imports fail an executable test.
- [ ] Route/capability/problem/fact/effect owners are explicit.
- [ ] Shared/generated files remain untouched.
- [ ] Full-production gaps are explicit blockers rather than hidden integration work.
