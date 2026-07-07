package jobs

import (
	"context"
	"errors"
	"time"
)

type AuthTwoPersonExpiryInput struct {
	Cursor    string
	RequestID string
	Now       time.Time
}

type AuthTwoPersonExpiryResult struct {
	IdempotencyKey              string
	Expired                     int
	Cadence                     time.Duration
	Retry                       AuthJobRetryPolicy
	PreventsDownstreamExecution bool
}

type AuthTwoPersonExpiryStore interface {
	ExpireTwoPersonApprovals(context.Context, AuthTwoPersonExpiryInput) (int, error)
}

type AuthTwoPersonExpiryJob struct {
	Store  AuthTwoPersonExpiryStore
	Tenant AuthTenantContext
	Now    func() time.Time
}

func (j AuthTwoPersonExpiryJob) Run(ctx context.Context, input AuthTwoPersonExpiryInput) (AuthTwoPersonExpiryResult, error) {
	descriptor := authJobDescriptorByName("auth_two_person_expiry")
	if !safeOpaqueIdentifier(input.Cursor) || !safeOpaqueIdentifier(input.RequestID) {
		return AuthTwoPersonExpiryResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthTwoPersonExpiryResult{}, errors.New("auth two-person expiry store is required")
	}
	if input.Now.IsZero() {
		input.Now = j.now()
	}
	var expired int
	result := AuthTwoPersonExpiryResult{
		IdempotencyKey:              input.RequestID,
		Cadence:                     time.Minute,
		Retry:                       descriptor.Retry,
		PreventsDownstreamExecution: true,
	}
	err := j.Tenant.runResult(ctx, authTenantWorkInput{
		SourceType:       "auth_two_person_approval",
		SourceID:         input.RequestID,
		IdempotencyScope: "auth.two_person_expiry.v1",
		IdempotencyKey:   input.RequestID,
		Reason:           descriptor.Name,
	}, &result, func(unitCtx context.Context) error {
		var err error
		expired, err = j.Store.ExpireTwoPersonApprovals(unitCtx, input)
		result.Expired = expired
		return err
	})
	if err != nil {
		return AuthTwoPersonExpiryResult{}, err
	}
	return result, nil
}

func (j AuthTwoPersonExpiryJob) now() time.Time {
	if j.Now != nil {
		return j.Now().UTC()
	}
	return time.Now().UTC()
}
