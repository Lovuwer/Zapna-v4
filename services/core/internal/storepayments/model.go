package storepayments

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	ProviderRazorpay = "razorpay"
	CurrencyINR      = "INR"

	MaxRecoveryAttempts = 100
)

var (
	ErrInvariantViolation = errors.New("storepayments invariant violation")
	receiptPattern        = regexp.MustCompile(`^zpn_[0-9a-f]{32}$`)
	safeRefPattern        = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,255}$`)
	keyIDPattern          = regexp.MustCompile(`^rzp_(test|live)_[A-Za-z0-9]{3,200}$`)
	secretRefPattern      = regexp.MustCompile(`^env://[A-Z][A-Z0-9_]{2,127}$`)
	webhookBindingPattern = regexp.MustCompile(`^wh_[A-Za-z0-9_-]{20,120}$`)
	digestIdentityPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	factTypePattern       = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)
)

type PaymentState string

type VerificationSource string

const (
	VerificationSourceCallback       VerificationSource = "callback"
	VerificationSourceWebhook        VerificationSource = "webhook"
	VerificationSourceReconciliation VerificationSource = "reconciliation"
)

func (source VerificationSource) Valid() bool {
	switch source {
	case "", VerificationSourceCallback, VerificationSourceWebhook, VerificationSourceReconciliation:
		return true
	default:
		return false
	}
}

const (
	PaymentProviderOrderSubmitted PaymentState = "provider_order_submitted"
	PaymentProviderOrderCreated   PaymentState = "provider_order_created"
	PaymentCheckoutPending        PaymentState = "checkout_pending"
	PaymentProviderOrderUnknown   PaymentState = "provider_order_unknown"
	PaymentVerifiedPaid           PaymentState = "verified_paid"
	PaymentVerifiedFailed         PaymentState = "verified_failed"
	PaymentExpired                PaymentState = "expired"
	PaymentManualReview           PaymentState = "manual_review"
)

func (s PaymentState) Valid() bool {
	switch s {
	case PaymentProviderOrderSubmitted,
		PaymentProviderOrderCreated,
		PaymentCheckoutPending,
		PaymentProviderOrderUnknown,
		PaymentVerifiedPaid,
		PaymentVerifiedFailed,
		PaymentExpired,
		PaymentManualReview:
		return true
	default:
		return false
	}
}

func CanTransitionPayment(from, to PaymentState) bool {
	if from == to && from.Valid() {
		return true
	}
	switch from {
	case PaymentProviderOrderSubmitted:
		return to == PaymentProviderOrderCreated || to == PaymentProviderOrderUnknown || to == PaymentManualReview
	case PaymentProviderOrderUnknown:
		return to == PaymentProviderOrderCreated || to == PaymentVerifiedFailed || to == PaymentManualReview
	case PaymentProviderOrderCreated:
		return to == PaymentCheckoutPending || to == PaymentManualReview
	case PaymentCheckoutPending:
		return to == PaymentVerifiedPaid || to == PaymentExpired || to == PaymentManualReview
	default:
		return false
	}
}

type PaymentAttempt struct {
	AttemptID            string
	TenantID             string
	StoreID              string
	OrderID              string
	ConfigID             string
	Provider             string
	ProviderAccountRef   string
	AmountPaise          int64
	CapturedPaise        int64
	Currency             string
	Receipt              string
	ProviderOrderRef     string
	ProviderPaymentRef   string
	State                PaymentState
	VerificationSource   VerificationSource
	ExpiresAt            time.Time
	Version              int64
	ReconcileAvailableAt time.Time
	ReconcileAttempts    int
	ReconcileLeaseOwner  string
	ReconcileLeaseExpiry time.Time
	ReconcileLastError   string
	ReconcileVersion     int64
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (a PaymentAttempt) Validate() error {
	for _, value := range []string{a.AttemptID, a.TenantID, a.StoreID, a.OrderID, a.ConfigID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrInvariantViolation
		}
	}
	if a.Provider != ProviderRazorpay ||
		!safeRefPattern.MatchString(a.ProviderAccountRef) ||
		a.AmountPaise <= 0 ||
		a.CapturedPaise < 0 ||
		a.CapturedPaise > a.AmountPaise ||
		a.Currency != CurrencyINR ||
		!receiptPattern.MatchString(a.Receipt) ||
		!a.State.Valid() ||
		a.ExpiresAt.IsZero() ||
		a.Version < 1 ||
		!a.VerificationSource.Valid() ||
		a.ReconcileAttempts < 0 ||
		a.ReconcileAttempts > MaxRecoveryAttempts ||
		a.ReconcileVersion < 0 {
		return ErrInvariantViolation
	}
	if a.State == PaymentVerifiedPaid && a.CapturedPaise != a.AmountPaise {
		return ErrInvariantViolation
	}
	for _, ref := range []string{a.ProviderOrderRef, a.ProviderPaymentRef} {
		if ref != "" && !safeRefPattern.MatchString(ref) {
			return ErrInvariantViolation
		}
	}
	if !SafeErrorCode(a.ReconcileLastError).Valid() {
		return ErrInvariantViolation
	}
	return nil
}

type ProviderConfigState string

const (
	ProviderConfigDraft   ProviderConfigState = "draft"
	ProviderConfigActive  ProviderConfigState = "active"
	ProviderConfigRetired ProviderConfigState = "retired"
)

type ProviderConfig struct {
	TenantID           string
	StoreID            string
	ConfigID           string
	Provider           string
	Environment        string
	ProviderAccountRef string
	KeyID              string
	KeySecretRef       string
	WebhookSecretRef   string
	WebhookBinding     string
	State              ProviderConfigState
	Version            int64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	ActivatedAt        time.Time
	RetiredAt          time.Time
}

func (c ProviderConfig) Validate() error {
	for _, value := range []string{c.TenantID, c.StoreID, c.ConfigID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrInvariantViolation
		}
	}
	if c.Provider != ProviderRazorpay ||
		(c.Environment != "test" && c.Environment != "live") ||
		!safeRefPattern.MatchString(c.ProviderAccountRef) ||
		!keyIDPattern.MatchString(c.KeyID) ||
		!strings.HasPrefix(c.KeyID, "rzp_"+c.Environment+"_") ||
		!secretRefPattern.MatchString(c.KeySecretRef) ||
		!secretRefPattern.MatchString(c.WebhookSecretRef) ||
		!webhookBindingPattern.MatchString(c.WebhookBinding) ||
		c.Version < 1 {
		return ErrInvariantViolation
	}
	switch c.State {
	case ProviderConfigDraft, ProviderConfigActive, ProviderConfigRetired:
		return nil
	default:
		return ErrInvariantViolation
	}
}

type PaymentFact struct {
	FactID             string
	TenantID           string
	StoreID            string
	OrderID            string
	PaymentAttemptID   string
	RefundAttemptID    string
	ProviderAccountRef string
	ProviderObjectRef  string
	FactType           string
	OutcomeIdentity    string
	AmountPaise        int64
	Currency           string
	AggregateVersion   int64
	IdempotencyKey     string
	AvailableAt        time.Time
	Attempts           int
	LeaseOwner         string
	LeaseExpiresAt     time.Time
	LastErrorCode      string
	DeliveredAt        time.Time
	CreatedAt          time.Time
}

func (f PaymentFact) Validate() error {
	for _, value := range []string{f.FactID, f.TenantID, f.StoreID, f.OrderID, f.PaymentAttemptID} {
		if _, err := uuid.Parse(value); err != nil {
			return ErrInvariantViolation
		}
	}
	if f.RefundAttemptID != "" {
		if _, err := uuid.Parse(f.RefundAttemptID); err != nil {
			return ErrInvariantViolation
		}
	}
	if !safeRefPattern.MatchString(f.ProviderAccountRef) ||
		(f.ProviderObjectRef != "" && !safeRefPattern.MatchString(f.ProviderObjectRef)) ||
		!factTypePattern.MatchString(f.FactType) ||
		!digestIdentityPattern.MatchString(f.OutcomeIdentity) ||
		f.AmountPaise < 0 ||
		(f.Currency != "" && f.Currency != CurrencyINR) ||
		f.AggregateVersion < 1 ||
		!digestIdentityPattern.MatchString(f.IdempotencyKey) ||
		f.AvailableAt.IsZero() ||
		f.Attempts < 0 ||
		f.Attempts > MaxRecoveryAttempts ||
		!SafeErrorCode(f.LastErrorCode).Valid() {
		return ErrInvariantViolation
	}
	return nil
}
