package orderlifecycle_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	ol "github.com/zapna/core/internal/orderlifecycle"
)

type contractFixture struct {
	Scenarios []contractScenario `json:"scenarios"`
}

type contractScenario struct {
	Name               string                   `json:"name"`
	Initial            ol.OrderFacts            `json:"initial"`
	Operations         []contractStep           `json:"operations"`
	CustomerProjection *contractProjectionCheck `json:"customer_projection,omitempty"`
	Reorder            *contractReorderCheck    `json:"reorder,omitempty"`
}

type contractProjectionCheck struct {
	Guards   ol.Guards             `json:"guards"`
	Expected ol.CustomerProjection `json:"expected"`
}

type contractReorderCheck struct {
	Guards   ol.Guards          `json:"guards"`
	Expected ol.ReorderDecision `json:"expected"`
}

type contractStep struct {
	Operation          string                   `json:"operation"`
	InputSnapshot      *ol.OrderFacts           `json:"input_snapshot,omitempty"`
	Payment            *ol.PaymentCommand       `json:"payment,omitempty"`
	Cancellation       *ol.CancellationCommand  `json:"cancellation,omitempty"`
	Picking            *ol.PickingCommand       `json:"picking,omitempty"`
	Fulfilment         *ol.FulfilmentCommand    `json:"fulfilment,omitempty"`
	Expected           ol.Decision              `json:"expected"`
	Snapshot           ol.OrderFacts            `json:"snapshot"`
	CustomerProjection *contractProjectionCheck `json:"customer_projection,omitempty"`
}

func TestCrossSliceContractFixtures(t *testing.T) {
	files, err := filepath.Glob("testdata/handoff/*.json")
	if err != nil {
		t.Fatal(err)
	}
	var sequenceFiles []string
	for _, path := range files {
		if filepath.Base(path) != "contract.json" {
			sequenceFiles = append(sequenceFiles, path)
		}
	}
	if len(sequenceFiles) != 3 {
		t.Fatalf("sequence fixture count = %d, want 3", len(sequenceFiles))
	}
	coverage := map[string]bool{}
	for _, path := range sequenceFiles {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var fixture contractFixture
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			if len(fixture.Scenarios) == 0 {
				t.Fatal("fixture has no scenarios")
			}
			for _, scenario := range fixture.Scenarios {
				t.Run(scenario.Name, func(t *testing.T) {
					runContractScenario(t, scenario, coverage)
				})
			}
		})
	}
	assertExactSet(t, "cross-slice coverage", trueKeys(coverage), []string{
		"scheduled_to_picking",
		"delivery_failed",
		"razorpay_pickup_completion",
		"razorpay_delivery_completion",
		"capture_failed",
		"refund_pending_projection",
		"aggregate_refund_pending_projection",
		"aggregate_refund_complete_projection",
		"sequential_refund_handoff",
		"project_customer",
		"evaluate_reorder",
		"payment_order:capture_before_expiry",
		"payment_order:expiry_before_capture",
		"cancellation_order:cancel_before_first_picked",
		"cancellation_order:first_picked_before_cancel",
		"refund_trigger:late_capture_after_closed_order",
		"refund_trigger:customer_cancel_before_first_picked",
		"refund_trigger:picker_line_unavailable",
		"refund_trigger:all_lines_unavailable",
	})
}

func runContractScenario(t *testing.T, scenario contractScenario, coverage map[string]bool) {
	t.Helper()
	order := scenario.Initial
	var sequence struct {
		captureBeforeExpiry bool
		expiryBeforeCapture bool
		cancelBeforePicked  bool
		firstPicked         bool
		refundPending       int
		refundSucceeded     int
		allocationSnapshot  bool
	}
	for i, step := range scenario.Operations {
		if step.InputSnapshot != nil {
			order = acceptAllocationSnapshot(t, order, *step.InputSnapshot)
			sequence.allocationSnapshot = true
		}
		before := order
		got := decideContractStep(t, order, step)
		if !reflect.DeepEqual(got, step.Expected) {
			t.Fatalf("step %d decision = %#v, want %#v", i, got, step.Expected)
		}
		recordContractCoverage(coverage, before, step, got)
		switch {
		case step.Payment != nil && step.Payment.Kind == ol.PaymentExpire &&
			sequence.captureBeforeExpiry && !got.Accepted:
			coverage["payment_order:capture_before_expiry"] = true
		case step.Payment != nil && step.Payment.Fact != nil &&
			step.Payment.Fact.Kind == ol.PaymentCaptureVerified:
			if got.Accepted && before.State == ol.StateAwaitingPayment && got.NextState == ol.StateScheduled {
				sequence.captureBeforeExpiry = true
			}
			if got.Accepted && sequence.expiryBeforeCapture && before.State == ol.StatePaymentExpired {
				coverage["payment_order:expiry_before_capture"] = true
			}
		case step.Payment != nil && step.Payment.Kind == ol.PaymentExpire &&
			got.Accepted && got.NextState == ol.StatePaymentExpired:
			sequence.expiryBeforeCapture = true
		case step.Cancellation != nil && got.Accepted && got.NextState == ol.StateCancelled:
			sequence.cancelBeforePicked = true
		case step.Cancellation != nil && sequence.firstPicked && !got.Accepted &&
			got.RejectionCode == ol.ProblemCancellationWindowClosed:
			coverage["cancellation_order:first_picked_before_cancel"] = true
		case step.Picking != nil && step.Picking.Fact.Kind == ol.PickingPickerClaimed &&
			sequence.cancelBeforePicked && !got.Accepted:
			coverage["cancellation_order:cancel_before_first_picked"] = true
		case step.Picking != nil && step.Picking.Fact.Kind == ol.PickingLinePicked &&
			got.Accepted && before.FirstPickedAt == nil:
			sequence.firstPicked = true
		}
		if step.Payment != nil && step.Payment.Fact != nil && got.Accepted {
			switch step.Payment.Fact.Kind {
			case ol.PaymentRefundPending:
				sequence.refundPending++
			case ol.PaymentRefundSucceeded:
				sequence.refundSucceeded++
			}
		}
		if got.Accepted {
			order = applyContractDecision(order, got, step)
			order.Version++
		}
		if !reflect.DeepEqual(order, step.Snapshot) {
			t.Fatalf("step %d snapshot = %#v, want %#v", i, order, step.Snapshot)
		}
		if !got.Accepted && !reflect.DeepEqual(order, before) {
			t.Fatalf("step %d rejected operation mutated snapshot", i)
		}
		if step.CustomerProjection != nil {
			checkContractProjection(t, order, *step.CustomerProjection, coverage)
		}
	}
	if sequence.allocationSnapshot && sequence.refundPending == 2 && sequence.refundSucceeded == 2 {
		coverage["sequential_refund_handoff"] = true
	}
	before := order
	if scenario.CustomerProjection != nil {
		checkContractProjection(t, order, *scenario.CustomerProjection, coverage)
	}
	if scenario.Reorder != nil {
		got := ol.EvaluateReorder(order, scenario.Reorder.Guards)
		if !reflect.DeepEqual(got, scenario.Reorder.Expected) {
			t.Fatalf("reorder = %#v, want %#v", got, scenario.Reorder.Expected)
		}
		coverage["evaluate_reorder"] = true
	}
	if !reflect.DeepEqual(order, before) {
		t.Fatal("projection or reorder mutated the source snapshot")
	}
}

func acceptAllocationSnapshot(t *testing.T, current, next ol.OrderFacts) ol.OrderFacts {
	t.Helper()
	want := current
	want.Version++
	want.AllocatedRefundPaise = next.AllocatedRefundPaise
	if next.AllocatedRefundPaise <= current.AllocatedRefundPaise ||
		!reflect.DeepEqual(next, want) {
		t.Fatalf("allocation handoff snapshot = %#v, want only version and allocated refund paise to advance from %#v", next, current)
	}
	return next
}

func checkContractProjection(t *testing.T, order ol.OrderFacts, check contractProjectionCheck, coverage map[string]bool) {
	t.Helper()
	got := ol.ProjectCustomer(order, check.Guards)
	if !reflect.DeepEqual(got, check.Expected) {
		t.Fatalf("customer projection = %#v, want %#v", got, check.Expected)
	}
	coverage["project_customer"] = true
	if got.RefundStatus == "Refund pending" {
		coverage["refund_pending_projection"] = true
		if order.AllocatedRefundPaise > order.RefundedPaise {
			coverage["aggregate_refund_pending_projection"] = true
		}
	}
	if got.RefundStatus == "Refunded" && order.AllocatedRefundPaise > 0 &&
		order.AllocatedRefundPaise == order.RefundedPaise {
		coverage["aggregate_refund_complete_projection"] = true
	}
}

func recordContractCoverage(coverage map[string]bool, before ol.OrderFacts, step contractStep, got ol.Decision) {
	if !got.Accepted {
		return
	}
	for _, effect := range got.Effects {
		if effect.Kind == ol.EffectRequestRefundIntent {
			coverage["refund_trigger:"+effect.RefundTrigger] = true
		}
	}
	if step.Payment != nil && step.Payment.Fact != nil &&
		step.Payment.Fact.Kind == ol.PaymentCaptureFailed {
		coverage["capture_failed"] = true
	}
	if step.Picking != nil && step.Picking.Fact.Kind == ol.PickingPickerClaimed &&
		before.State == ol.StateScheduled && got.NextState == ol.StatePicking {
		coverage["scheduled_to_picking"] = true
	}
	if step.Fulfilment == nil {
		return
	}
	if step.Fulfilment.Delivery != nil {
		switch step.Fulfilment.Delivery.Kind {
		case ol.DeliveryFailed:
			coverage["delivery_failed"] = true
		case ol.DeliveryDelivered:
			if before.PaymentMode == ol.PaymentModeRazorpay {
				coverage["razorpay_delivery_completion"] = true
			}
		}
	}
	if step.Fulfilment.Pickup != nil && step.Fulfilment.Pickup.Kind == ol.PickupCollected &&
		before.PaymentMode == ol.PaymentModeRazorpay {
		coverage["razorpay_pickup_completion"] = true
	}
}

func trueKeys(values map[string]bool) []string {
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if value {
			keys = append(keys, key)
		}
	}
	return keys
}

func decideContractStep(t *testing.T, order ol.OrderFacts, step contractStep) ol.Decision {
	t.Helper()
	payloads := 0
	if step.Payment != nil {
		payloads++
	}
	if step.Cancellation != nil {
		payloads++
	}
	if step.Picking != nil {
		payloads++
	}
	if step.Fulfilment != nil {
		payloads++
	}
	if payloads != 1 {
		t.Fatalf("operation %q has %d payloads, want 1", step.Operation, payloads)
	}
	switch step.Operation {
	case "payment":
		return ol.DecidePayment(order, *step.Payment)
	case "cancellation":
		return ol.DecideCancellation(order, *step.Cancellation)
	case "picking":
		return ol.DecidePicking(order, *step.Picking)
	case "fulfilment":
		return ol.DecideFulfilment(order, *step.Fulfilment)
	default:
		t.Fatalf("unknown operation %q", step.Operation)
		return ol.Decision{}
	}
}

func applyContractDecision(order ol.OrderFacts, decision ol.Decision, step contractStep) ol.OrderFacts {
	if decision.NextState != "" {
		order.State = decision.NextState
	}
	occurredAt := stepOccurredAt(step)
	for _, transition := range decision.Timeline {
		order.Timeline = append(order.Timeline, ol.StatusEventFacts{
			OccurredAt: occurredAt,
			Previous:   transition.Previous,
			Next:       transition.Next,
			Reason:     transition.Reason,
		})
	}
	for _, effect := range decision.Effects {
		switch effect.Kind {
		case ol.EffectSetLineState:
			for i := range order.Lines {
				if order.Lines[i].LineID == effect.LineID {
					order.Lines[i].State = effect.LineState
				}
			}
		case ol.EffectSetPaymentState:
			order.PaymentState = effect.PaymentState
		case ol.EffectSetRefundState:
			order.RefundState = effect.RefundState
			order.RefundedPaise = effect.RefundedPaise
		case ol.EffectSetCapturedPaise:
			order.CapturedPaise = effect.AmountPaise
		case ol.EffectSetFirstPickedAt:
			at := effect.OccurredAt
			order.FirstPickedAt = &at
		case ol.EffectSetCODCollectedAt:
			at := effect.OccurredAt
			order.CODCollectedAt = &at
		case ol.EffectSetPickupPaymentReceived:
			at := effect.OccurredAt
			order.PickupPaymentReceivedAt = &at
		case ol.EffectReleaseWindow:
			order.WindowBooked = false
		case ol.EffectCancelPickingTask:
			order.PickerTaskExists = false
		case ol.EffectDecreaseAmountDue:
			order.AmountDuePaise -= effect.AmountPaise
		}
	}
	return order
}

func stepOccurredAt(step contractStep) (at time.Time) {
	switch {
	case step.Payment != nil:
		return step.Payment.Meta.OccurredAt
	case step.Cancellation != nil:
		return step.Cancellation.Meta.OccurredAt
	case step.Picking != nil:
		return step.Picking.Meta.OccurredAt
	default:
		return step.Fulfilment.Meta.OccurredAt
	}
}

type handoffContract struct {
	SchemaVersion       string             `json:"schema_version"`
	SpecID              string             `json:"spec_id"`
	InternalAPIVersion  string             `json:"internal_api_version"`
	AdmissionOwner      string             `json:"admission_owner"`
	Routes              []handoffRoute     `json:"routes"`
	Capabilities        []string           `json:"capabilities"`
	Problems            []handoffProblem   `json:"problems"`
	Owners              []handoffOwner     `json:"owners"`
	Idempotency         handoffIdempotency `json:"idempotency"`
	Audit               handoffAudit       `json:"audit"`
	Admission           handoffAdmission   `json:"admission"`
	FactOwners          map[string]string  `json:"fact_owners"`
	EffectOwners        map[string]string  `json:"effect_owners"`
	FullProductionGates []string           `json:"full_production_gates"`
}

type handoffRoute struct {
	Method          string `json:"method"`
	Path            string `json:"path"`
	Capability      string `json:"capability"`
	ObjectPredicate string `json:"object_predicate"`
	Owner           string `json:"owner"`
}

type handoffProblem struct {
	Code  string `json:"code"`
	Owner string `json:"owner"`
}

type handoffOwner struct {
	Spec string `json:"spec"`
	Role string `json:"role"`
}

type handoffIdempotency struct {
	Required                   bool                  `json:"required"`
	Owner                      string                `json:"owner"`
	PrimaryKey                 []string              `json:"primary_key"`
	CanonicalRequestHashInputs []string              `json:"canonical_request_hash_inputs"`
	CommandScopes              []handoffCommandScope `json:"command_scopes"`
	LockOrder                  []string              `json:"lock_order"`
}

type handoffCommandScope struct {
	Command string `json:"command"`
	Scope   string `json:"scope"`
	Owner   string `json:"owner"`
}

type handoffAudit struct {
	Owner                               string `json:"owner"`
	StaffSystemControlledReasonRequired bool   `json:"staff_system_controlled_reason_required"`
	CustomerCancelReorderReasonRequired bool   `json:"customer_cancel_reorder_controlled_reason_required"`
	CustomerCancelReorderStepUpRequired bool   `json:"customer_cancel_reorder_step_up_required"`
}

type handoffAdmission struct {
	Owner                string `json:"owner"`
	IdempotencyScope     string `json:"idempotency_scope"`
	LocalDecisionFixture bool   `json:"local_decision_fixture"`
}

func TestHandoffContract(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/handoff/contract.json")
	if err != nil {
		t.Fatal(err)
	}
	var got handoffContract
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	validateHandoffContract(t, got)
}

func validateHandoffContract(t *testing.T, got handoffContract) {
	t.Helper()
	if got.SchemaVersion != "1.0" || got.SpecID != "V2-003" ||
		got.InternalAPIVersion != "X-Internal-API-Version: 1" ||
		got.AdmissionOwner != "V2-068" {
		t.Fatalf("invalid contract header: %#v", got)
	}

	wantRoutes := []handoffRoute{
		{"GET", "/v1/customer/orders", "order.read", "customer_owns_order", "V2-050"},
		{"GET", "/v1/customer/orders/{order_id}", "order.read", "customer_owns_order", "V2-050"},
		{"POST", "/v1/customer/orders/{order_id}/cancel", "order.cancel", "customer_owns_order", "V2-050"},
		{"POST", "/v1/customer/orders/{order_id}/reorder", "order.reorder", "customer_owns_order", "V2-050"},
		{"GET", "/v1/operator/orders", "order.operator.read", "actor_outlet_matches_order", "V2-050"},
		{"GET", "/v1/operator/orders/{order_id}", "order.operator.read", "actor_outlet_matches_order", "V2-050"},
		{"POST", "/v1/internal/orders/{order_id}/payment-facts", "order.payment_fact.apply", "service_fact_matches_order_scope", "V2-050"},
		{"POST", "/v1/internal/orders/{order_id}/fulfilment-facts", "order.fulfilment_fact.apply", "service_fact_matches_order_scope", "V2-050"},
	}
	if !reflect.DeepEqual(got.Routes, wantRoutes) {
		t.Fatalf("routes = %#v, want %#v", got.Routes, wantRoutes)
	}
	assertUnique(t, "routes", routeKeys(got.Routes))
	assertExactSet(t, "capabilities", got.Capabilities, []string{
		"order.read", "order.cancel", "order.reorder", "order.operator.read",
		"order.payment_fact.apply", "order.fulfilment_fact.apply",
	})
	assertExactProblems(t, got.Problems)
	assertExactOwners(t, got.Owners)
	assertExactMappings(t, "fact owners", got.FactOwners, map[string]string{
		"payment_and_refund_verified": "V2-012",
		"picker_and_pickup":           "V2-016",
		"delivery_and_cod":            "V2-028",
		"expiry":                      "V2-068",
	})
	assertExactMappings(t, "effect owners", got.EffectOwners, map[string]string{
		"refund_eligibility_and_allocation": "V2-038",
		"transactional_persistence":         "V2-068",
	})
	if !got.Idempotency.Required || got.Idempotency.Owner != "V2-004" {
		t.Fatalf("idempotency = %#v", got.Idempotency)
	}
	if !reflect.DeepEqual(got.Idempotency.PrimaryKey, []string{
		"tenant_id", "scope", "key",
	}) || !reflect.DeepEqual(got.Idempotency.CanonicalRequestHashInputs, []string{
		"method", "path", "normalized_query", "canonical_body", "actor_type",
		"actor_id", "tenant_id", "operation_id", "scope",
	}) || !reflect.DeepEqual(got.Idempotency.CommandScopes, []handoffCommandScope{
		{"customer_cancel", "orders.cancel.v1", "V2-068"},
		{"customer_reorder", "orders.reorder.v1", "V2-068"},
		{"payment_fact_apply", "orders.payment_fact.apply.v1", "V2-068"},
		{"fulfilment_fact_apply", "orders.fulfilment_fact.apply.v1", "V2-068"},
		{"payment_expire_worker", "orders.payment_expire.v1", "V2-068"},
	}) || !reflect.DeepEqual(got.Idempotency.LockOrder, []string{
		"idempotency_record", "order_root", "capacity", "stock",
	}) {
		t.Fatalf("idempotency details = %#v", got.Idempotency)
	}
	if got.Audit.Owner != "V2-026" || !got.Audit.StaffSystemControlledReasonRequired ||
		got.Audit.CustomerCancelReorderReasonRequired || got.Audit.CustomerCancelReorderStepUpRequired {
		t.Fatalf("audit = %#v", got.Audit)
	}
	if got.Admission != (handoffAdmission{
		Owner: "V2-068", IdempotencyScope: "orders.create.v1", LocalDecisionFixture: false,
	}) {
		t.Fatalf("admission = %#v", got.Admission)
	}
	assertExactSet(t, "full production gates", got.FullProductionGates, []string{
		"postgres_non_bypassrls_tenant_customer_outlet_isolation",
		"idempotency_locked_before_orderroot",
		"orderroot_capacity_stock_lock_order",
		"atomic_order_stock_window_refund_audit_outbox_idempotency",
		"real_v2_012_v2_016_v2_028_v2_038_v2_071_fact_application",
		"route_predicate_openapi_generated_client_compatibility",
		"privacy_and_log_redaction",
		"staging_smoke_and_rollback",
		"v2_003_forbidden_scope_db_security_observability_readiness_gates",
		"v2_068_atomic_ten_minute_expiry_admission",
		"v2_013_operator_board_exception_recovery",
		"v2_040_exactly_once_completion_invoice_consumption",
	})
}

func routeKeys(routes []handoffRoute) []string {
	keys := make([]string, len(routes))
	for i, route := range routes {
		keys[i] = route.Method + " " + route.Path
	}
	return keys
}

func assertExactProblems(t *testing.T, got []handoffProblem) {
	t.Helper()
	want := []handoffProblem{
		{"order.cancellation_window_closed", "V2-003"},
		{"order.action_disabled", "V2-003"},
		{"request.validation_failed", "V2-004"},
		{"permission.denied", "V2-004"},
		{"object.not_found", "V2-004"},
		{"object.version_conflict", "V2-004"},
		{"state.invalid_transition", "V2-004"},
		{"idempotency.key_reuse", "V2-004"},
		{"payment.not_required", "V2-012"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("problems = %#v, want %#v", got, want)
	}
	codes := make([]string, len(got))
	for i := range got {
		codes[i] = got[i].Code
	}
	assertUnique(t, "problems", codes)
}

func assertExactOwners(t *testing.T, got []handoffOwner) {
	t.Helper()
	want := []string{"V2-004", "V2-012", "V2-013", "V2-016", "V2-026", "V2-028", "V2-038", "V2-040", "V2-050", "V2-068", "V2-071"}
	specs := make([]string, len(got))
	for i, owner := range got {
		if owner.Role == "" {
			t.Fatalf("owner %s has empty role", owner.Spec)
		}
		specs[i] = owner.Spec
	}
	assertExactSet(t, "owners", specs, want)
}

func assertExactMappings(t *testing.T, label string, got, want map[string]string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %#v, want %#v", label, got, want)
	}
}

func assertExactSet(t *testing.T, label string, got, want []string) {
	t.Helper()
	assertUnique(t, label, got)
	gotSet := make(map[string]bool, len(got))
	for _, value := range got {
		gotSet[value] = true
	}
	if len(gotSet) != len(want) {
		t.Fatalf("%s count = %d, want %d", label, len(gotSet), len(want))
	}
	for _, value := range want {
		if !gotSet[value] {
			t.Fatalf("%s missing %q", label, value)
		}
	}
}

func assertUnique(t *testing.T, label string, values []string) {
	t.Helper()
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			t.Fatalf("%s contains empty or duplicate %q", label, value)
		}
		seen[value] = true
	}
}
