package storepayments

const (
	GuardPhase1         = "payments.razorpay.phase1.enabled"
	GuardOrderCreate    = "payments.razorpay.order_create.enabled"
	GuardCallbackVerify = "payments.razorpay.callback_verify.enabled"
	GuardWebhookIngest  = "payments.razorpay.webhook_ingest.enabled"
	GuardWebhookApply   = "payments.razorpay.webhook_apply.enabled"
	GuardNarrowRefunds  = "payments.razorpay.narrow_refunds.enabled"
	GuardLiveMode       = "payments.razorpay.live_mode.enabled"
)

type GuardSet struct {
	Phase1         bool
	OrderCreate    bool
	CallbackVerify bool
	WebhookIngest  bool
	WebhookApply   bool
	NarrowRefunds  bool
	LiveMode       bool
}

type RecoveryCapabilities struct {
	Read                bool
	Reconcile           bool
	DispatchFacts       bool
	RecoverReservations bool
}

func DefaultGuardSet() GuardSet {
	return GuardSet{}
}

func (g GuardSet) CanCreateProviderOrder() bool {
	return g.Phase1 && g.OrderCreate
}

func (g GuardSet) CanVerifyCallback() bool {
	return g.Phase1 && g.CallbackVerify
}

func (g GuardSet) CanStartRefund() bool {
	return g.Phase1 && g.NarrowRefunds
}

func (g GuardSet) CanUseLiveMode() bool {
	return g.Phase1 && g.LiveMode
}

func (g GuardSet) Rollback() GuardSet {
	g.Phase1 = true
	g.OrderCreate = false
	g.NarrowRefunds = false
	g.LiveMode = false
	g.CallbackVerify = true
	g.WebhookIngest = true
	g.WebhookApply = true
	return g
}

func (g GuardSet) RecoveryCapabilities() RecoveryCapabilities {
	return RecoveryCapabilities{
		Read:                true,
		Reconcile:           true,
		DispatchFacts:       true,
		RecoverReservations: true,
	}
}
