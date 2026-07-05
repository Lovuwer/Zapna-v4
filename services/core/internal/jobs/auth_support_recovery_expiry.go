package jobs

import (
	"context"
	"errors"
	"time"
)

type AuthSupportRecoveryExpiryInput struct {
	Cursor string
	CaseID string
	Now    time.Time
}

type AuthSupportRecoveryExpiryResult struct {
	IdempotencyKey  string
	Expired         int
	Cadence         time.Duration
	Retry           AuthJobRetryPolicy
	KeepsRiskLocked bool
}

type AuthSupportRecoveryExpiryStore interface {
	ExpireSupportRecoveryCases(context.Context, AuthSupportRecoveryExpiryInput) (int, error)
}

type AuthSupportRecoveryExpiryJob struct {
	Store  AuthSupportRecoveryExpiryStore
	Tenant AuthTenantContext
	Now    func() time.Time
}

func (j AuthSupportRecoveryExpiryJob) Run(ctx context.Context, input AuthSupportRecoveryExpiryInput) (AuthSupportRecoveryExpiryResult, error) {
	descriptor := authJobDescriptorByName("auth_support_recovery_expiry")
	if !safeOpaqueIdentifier(input.Cursor) || !safeOpaqueIdentifier(input.CaseID) {
		return AuthSupportRecoveryExpiryResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthSupportRecoveryExpiryResult{}, errors.New("auth support recovery expiry store is required")
	}
	if input.Now.IsZero() {
		input.Now = j.now()
	}
	var expired int
	result := AuthSupportRecoveryExpiryResult{
		IdempotencyKey:  input.CaseID,
		Cadence:         5 * time.Minute,
		Retry:           descriptor.Retry,
		KeepsRiskLocked: true,
	}
	err := j.Tenant.runResult(ctx, authTenantWorkInput{
		SourceType:       "auth_support_recovery_case",
		SourceID:         input.CaseID,
		IdempotencyScope: "auth.support_recovery_expiry.v1",
		IdempotencyKey:   input.CaseID,
		Reason:           descriptor.Name,
	}, &result, func(unitCtx context.Context) error {
		var err error
		expired, err = j.Store.ExpireSupportRecoveryCases(unitCtx, input)
		result.Expired = expired
		return err
	})
	if err != nil {
		return AuthSupportRecoveryExpiryResult{}, err
	}
	return result, nil
}

func (j AuthSupportRecoveryExpiryJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}
