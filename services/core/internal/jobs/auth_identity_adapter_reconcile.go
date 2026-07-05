package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

type AuthIdentityAdapterReconcileInput struct {
	Cursor              string
	KratosReferenceHash string
	KratosEventIDHash   string
}

type AuthIdentityAdapterReconcileDecision struct {
	Ambiguous bool
	Updated   bool
}

type AuthIdentityAdapterReconcileResult struct {
	IdempotencyKey         string
	Outcome                string
	Retry                  AuthJobRetryPolicy
	ProtectedActionsDenied bool
}

type AuthIdentityAdapterReconcileStore interface {
	ReconcileIdentityAdapter(context.Context, AuthIdentityAdapterReconcileInput) (AuthIdentityAdapterReconcileDecision, error)
	DenyAmbiguousMapping(context.Context, AuthIdentityAdapterReconcileInput) error
}

type AuthIdentityAdapterReconcileJob struct {
	Store  AuthIdentityAdapterReconcileStore
	Tenant AuthTenantContext
}

func (j AuthIdentityAdapterReconcileJob) Run(ctx context.Context, input AuthIdentityAdapterReconcileInput) (AuthIdentityAdapterReconcileResult, error) {
	descriptor := authJobDescriptorByName("auth_identity_adapter_reconcile")
	idempotencyKey, sourceID, err := identityAdapterReconcileIdempotency(input)
	if err != nil {
		return AuthIdentityAdapterReconcileResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil {
		return AuthIdentityAdapterReconcileResult{}, errors.New("auth identity adapter reconcile store is required")
	}
	result := AuthIdentityAdapterReconcileResult{
		IdempotencyKey: idempotencyKey,
		Retry:          descriptor.Retry,
	}
	err = j.Tenant.runResult(ctx, authTenantWorkInput{
		SourceType:       "auth_identity_adapter_context",
		SourceID:         sourceID,
		IdempotencyScope: "auth.identity_adapter_reconcile.v1",
		IdempotencyKey:   result.IdempotencyKey,
		Reason:           descriptor.Name,
	}, &result, func(unitCtx context.Context) error {
		decision, err := j.Store.ReconcileIdentityAdapter(unitCtx, input)
		if err != nil {
			return err
		}
		if decision.Ambiguous {
			if err := j.Store.DenyAmbiguousMapping(unitCtx, input); err != nil {
				return err
			}
			result.Outcome = "ambiguous"
			result.ProtectedActionsDenied = true
			return nil
		}
		result.Outcome = "reconciled"
		return nil
	})
	if err != nil {
		return AuthIdentityAdapterReconcileResult{}, err
	}
	return result, nil
}

func identityAdapterReconcileIdempotency(input AuthIdentityAdapterReconcileInput) (string, string, error) {
	if input.Cursor != "" && !safeOpaqueIdentifier(input.Cursor) {
		return "", "", ErrUnsafeAuthJobPayload
	}
	if input.KratosReferenceHash != "" && !safeHMACHex(input.KratosReferenceHash) {
		return "", "", ErrUnsafeAuthJobPayload
	}
	if input.KratosEventIDHash != "" && !safeHMACHex(input.KratosEventIDHash) {
		return "", "", ErrUnsafeAuthJobPayload
	}
	if input.KratosEventIDHash != "" {
		return input.KratosEventIDHash, input.KratosEventIDHash, nil
	}
	if input.KratosReferenceHash != "" {
		return input.KratosReferenceHash, input.KratosReferenceHash, nil
	}
	if input.Cursor != "" {
		sum := sha256.Sum256([]byte("auth_identity_adapter_reconcile:" + input.Cursor))
		return "cursor:" + hex.EncodeToString(sum[:]), input.Cursor, nil
	}
	return "", "", ErrUnsafeAuthJobPayload
}
