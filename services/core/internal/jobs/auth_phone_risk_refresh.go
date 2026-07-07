package jobs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

type AuthPhoneRiskRefreshInput struct {
	PhoneHMAC         string
	Cursor            string
	ProviderTimestamp time.Time
}

type AuthPhoneRiskProviderResult struct {
	PhoneHMAC         string
	RiskState         string
	ProviderCheckedAt time.Time
}

type AuthPhoneRiskRefreshResult struct {
	IdempotencyKey    string
	Outcome           string
	Retry             AuthJobRetryPolicy
	HighRiskFlowsDeny bool
}

type AuthPhoneRiskRefreshStore interface {
	MarkPhoneRiskProviderUnknown(context.Context, string, time.Time) error
	UpdatePhoneRiskFromProvider(context.Context, AuthPhoneRiskProviderResult) error
}

type AuthPhoneRiskProvider interface {
	RefreshPhoneRisk(context.Context, AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error)
}

type AuthPhoneRiskProviderFunc func(context.Context, AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error)

func (f AuthPhoneRiskProviderFunc) RefreshPhoneRisk(ctx context.Context, input AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error) {
	return f(ctx, input)
}

type AuthPhoneRiskRefreshJob struct {
	Store    AuthPhoneRiskRefreshStore
	Provider AuthPhoneRiskProvider
	Tenant   AuthTenantContext
}

func (j AuthPhoneRiskRefreshJob) Run(ctx context.Context, input AuthPhoneRiskRefreshInput) (AuthPhoneRiskRefreshResult, error) {
	descriptor := authJobDescriptorByName("auth_phone_risk_refresh")
	if !safeHMACHex(input.PhoneHMAC) || input.ProviderTimestamp.IsZero() {
		return AuthPhoneRiskRefreshResult{}, ErrUnsafeAuthJobPayload
	}
	if input.Cursor != "" && !safeOpaqueIdentifier(input.Cursor) {
		return AuthPhoneRiskRefreshResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil || j.Provider == nil {
		return AuthPhoneRiskRefreshResult{}, errors.New("auth phone risk refresh store and provider are required")
	}
	result := AuthPhoneRiskRefreshResult{
		IdempotencyKey: fmt.Sprintf("%s@%s", input.PhoneHMAC, input.ProviderTimestamp.UTC().Format(time.RFC3339)),
		Retry:          descriptor.Retry,
	}
	err := j.Tenant.runResult(ctx, authTenantWorkInput{
		SourceType:       "auth_phone_risk",
		SourceID:         input.PhoneHMAC,
		IdempotencyScope: "auth.phone_risk_refresh.v1",
		IdempotencyKey:   result.IdempotencyKey,
		Reason:           descriptor.Name,
	}, &result, func(unitCtx context.Context) error {
		providerResult, err := j.Provider.RefreshPhoneRisk(unitCtx, input)
		if err != nil {
			if errors.Is(err, ErrAuthJobProviderUnavailable) {
				if markErr := j.Store.MarkPhoneRiskProviderUnknown(unitCtx, input.PhoneHMAC, input.ProviderTimestamp); markErr != nil {
					return markErr
				}
				result.Outcome = "provider_unknown"
				result.HighRiskFlowsDeny = true
				return nil
			}
			return err
		}
		if !safeHMACHex(providerResult.PhoneHMAC) || providerResult.PhoneHMAC != input.PhoneHMAC {
			return ErrUnsafeAuthJobPayload
		}
		if err := j.Store.UpdatePhoneRiskFromProvider(unitCtx, providerResult); err != nil {
			return err
		}
		result.Outcome = "refreshed"
		return nil
	})
	if err != nil {
		return AuthPhoneRiskRefreshResult{}, err
	}
	return result, nil
}

func safeHMACHex(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, char := range strings.ToLower(value) {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}
