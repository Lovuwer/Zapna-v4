package authstepup

import (
	"context"
	"errors"
)

type TargetHashGuard struct {
	loader  TargetLoader
	peppers PepperProvider
}

type ChallengeTargetHashResult struct {
	Target     Target
	TargetHash ComputedTargetHash
}

func NewTargetHashGuard(loader TargetLoader, peppers PepperProvider) TargetHashGuard {
	return TargetHashGuard{loader: loader, peppers: peppers}
}

func (g TargetHashGuard) PrepareChallengeTargetHash(ctx context.Context, request TargetLoadRequest) (ChallengeTargetHashResult, AuthorizationDecision, error) {
	target, decision, err := g.loader.Load(ctx, request)
	if err != nil || !decision.Allowed {
		return ChallengeTargetHashResult{}, decision, err
	}
	targetHash, err := ComputeTargetHash(ctx, g.peppers, target)
	if err != nil {
		return ChallengeTargetHashResult{}, TargetHashUnavailableDecision(err), err
	}
	return ChallengeTargetHashResult{Target: target, TargetHash: targetHash}, allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{
		"target_binding": target.Binding,
		"target_hash":    "computed",
	}), nil
}

func (g TargetHashGuard) VerifyConsumedTargetHash(ctx context.Context, request TargetLoadRequest, storedTargetHash string) (Target, AuthorizationDecision, error) {
	target, decision, err := g.loader.Load(ctx, request)
	if err != nil || !decision.Allowed {
		return Target{}, decision, err
	}
	matches, err := VerifyTargetHash(ctx, g.peppers, target, storedTargetHash)
	if err != nil {
		if errors.Is(err, ErrPepperUnavailable) {
			return Target{}, TargetHashUnavailableDecision(err), err
		}
		return Target{}, targetMismatchDecision("stored_target_hash_invalid"), nil
	}
	if !matches {
		return Target{}, targetMismatchDecision("stored_target_hash_mismatch"), nil
	}
	return target, allowAuthorization(string(EventAuthStepUpConsumed), map[string]any{
		"target_binding": target.Binding,
		"target_hash":    "verified",
	}), nil
}
