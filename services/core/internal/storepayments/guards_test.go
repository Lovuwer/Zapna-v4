package storepayments

import "testing"

func TestGuardDefaultsFailClosed(t *testing.T) {
	guards := DefaultGuardSet()
	if guards.Phase1 || guards.OrderCreate || guards.CallbackVerify || guards.WebhookIngest ||
		guards.WebhookApply || guards.NarrowRefunds || guards.LiveMode {
		t.Fatalf("all Razorpay guards must default off: %+v", guards)
	}
}

func TestGuardRollbackPreservesRecovery(t *testing.T) {
	guards := GuardSet{
		Phase1:         true,
		OrderCreate:    true,
		CallbackVerify: true,
		WebhookIngest:  true,
		WebhookApply:   true,
		NarrowRefunds:  true,
		LiveMode:       true,
	}.Rollback()

	if guards.OrderCreate || guards.NarrowRefunds || guards.LiveMode {
		t.Fatalf("rollback must stop new money operations: %+v", guards)
	}
	if !guards.WebhookIngest || !guards.WebhookApply || !guards.CallbackVerify {
		t.Fatalf("rollback must preserve signed evidence and recovery: %+v", guards)
	}
	recovery := guards.RecoveryCapabilities()
	if !recovery.Read || !recovery.Reconcile || !recovery.DispatchFacts || !recovery.RecoverReservations {
		t.Fatalf("rollback recovery capabilities missing: %+v", recovery)
	}
}

func TestGuardEffectiveActionsRequirePhaseAndSpecificGuard(t *testing.T) {
	guards := GuardSet{OrderCreate: true}
	if guards.CanCreateProviderOrder() {
		t.Fatal("specific guard cannot bypass phase guard")
	}
	guards.Phase1 = true
	if !guards.CanCreateProviderOrder() {
		t.Fatal("phase plus specific guard should enable create")
	}
	if guards.CanStartRefund() {
		t.Fatal("refund guard remains off")
	}
}
