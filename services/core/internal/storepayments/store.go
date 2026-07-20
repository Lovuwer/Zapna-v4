package storepayments

import (
	"context"
	"errors"
	"time"

	coredb "github.com/zapna/core/internal/db"
)

var (
	ErrNotFound               = errors.New("storepayments record not found")
	ErrDuplicateAttempt       = errors.New("storepayments logical attempt already exists")
	ErrDuplicateReceipt       = errors.New("storepayments receipt already exists")
	ErrDuplicateProviderRef   = errors.New("storepayments provider reference already exists")
	ErrDuplicateConfig        = errors.New("storepayments provider configuration already exists")
	ErrDuplicateFact          = errors.New("storepayments fact already exists")
	ErrStaleVersion           = errors.New("storepayments stale version")
	ErrLeaseLost              = errors.New("storepayments lease lost")
	ErrProviderOutcomeUnknown = errors.New("storepayments provider outcome unknown")
)

type ReconciliationClaim struct {
	AttemptID   string
	TenantID    string
	StoreID     string
	LeaseOwner  string
	LeaseExpiry time.Time
	Version     int64
}

type FactClaim struct {
	Fact PaymentFact
}

type Store interface {
	CreateProviderConfigTx(context.Context, coredb.Tx, ProviderConfig) (ProviderConfig, error)
	ActivateProviderConfigTx(context.Context, coredb.Tx, string, string, string, int64, time.Time) (ProviderConfig, error)
	RetireProviderConfigTx(context.Context, coredb.Tx, string, string, string, int64, time.Time) (ProviderConfig, error)
	ActiveProviderConfigTx(context.Context, coredb.Tx, string, string, string) (ProviderConfig, error)
	InsertSubmittedAttemptTx(context.Context, coredb.Tx, PaymentAttempt) (PaymentAttempt, error)
	AttemptByOrderTx(context.Context, coredb.Tx, string, string, string) (PaymentAttempt, error)
	TransitionAttemptTx(context.Context, coredb.Tx, string, string, string, int64, PaymentState, int64, string, string, VerificationSource) (PaymentAttempt, error)
	ScheduleReconciliationTx(context.Context, coredb.Tx, string, string, string, int64, time.Time, SafeErrorCode) (PaymentAttempt, error)
	ClaimReconciliationTx(context.Context, coredb.Tx, string, string, string, time.Time, time.Time) (ReconciliationClaim, error)
	FinalizeReconciliationTx(context.Context, coredb.Tx, ReconciliationClaim, time.Time) error
	ReleaseReconciliationTx(context.Context, coredb.Tx, ReconciliationClaim, time.Time, SafeErrorCode) error
	InsertFactTx(context.Context, coredb.Tx, PaymentFact) (PaymentFact, error)
	ClaimFactsTx(context.Context, coredb.Tx, string, string, string, time.Time, time.Time, int) ([]FactClaim, error)
	AcknowledgeFactTx(context.Context, coredb.Tx, FactClaim, time.Time) error
	ReleaseFactTx(context.Context, coredb.Tx, FactClaim, time.Time, SafeErrorCode) error
}
