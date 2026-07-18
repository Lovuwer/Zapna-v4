package authstepup

import (
	"context"
	"errors"
	"testing"
)

func TestTargetHashGuardComputesChallengeHashFromLoadedTarget(t *testing.T) {
	guard := NewTargetHashGuard(
		NewTargetLoader(targetGuardActorSources("11111111-1111-4111-8111-111111111111")),
		targetHashTestPepperProvider(),
	)

	result, decision, err := guard.PrepareChallengeTargetHash(context.Background(), TargetLoadRequest{
		ActionKey:     StepUpActionAccountDelete,
		ActorID:       "11111111-1111-4111-8111-111111111111",
		Binding:       TargetBindingActor,
		RouteTargetID: "11111111-1111-4111-8111-111111111111",
	})
	if err != nil {
		t.Fatalf("PrepareChallengeTargetHash returned error: %v", err)
	}
	if !decision.Allowed {
		t.Fatalf("decision = %#v, want allowed", decision)
	}
	if result.TargetHash.Value != "v1:test:9QhVaZv_Jp4zzya31PDfm3fEoar-VlmyNvaprUOavLs" {
		t.Fatalf("target hash = %q", result.TargetHash.Value)
	}
}

func TestTargetHashGuardRejectsClientAuthorityBeforeChallengeHash(t *testing.T) {
	guard := NewTargetHashGuard(
		NewTargetLoader(TargetSources{}),
		targetHashTestPepperProvider(),
	)

	_, decision, err := guard.PrepareChallengeTargetHash(context.Background(), TargetLoadRequest{
		ActionKey:        StepUpActionAccountDelete,
		ActorID:          "actor-1",
		Binding:          TargetBindingActor,
		RouteTargetID:    "actor-1",
		ClientTargetHash: "v1:client:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA",
	})
	if err != nil {
		t.Fatalf("PrepareChallengeTargetHash returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetMismatch {
		t.Fatalf("decision = %#v, want target mismatch", decision)
	}
}

func TestTargetHashGuardFailsClosedForPepperOutageOnChallengeAndConsume(t *testing.T) {
	target := Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      "11111111-1111-4111-8111-111111111111",
		Binding:      TargetBindingActor,
		OwnerActorID: "11111111-1111-4111-8111-111111111111",
		TargetID:     "11111111-1111-4111-8111-111111111111",
		TargetType:   "actor",
	}
	stored, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), target)
	if err != nil {
		t.Fatalf("ComputeTargetHash returned error: %v", err)
	}
	guard := NewTargetHashGuard(
		NewTargetLoader(targetGuardActorSources("11111111-1111-4111-8111-111111111111")),
		StaticPepperProvider{Purpose: TargetHashPepperPurpose, Err: ErrPepperUnavailable},
	)

	_, challengeDecision, challengeErr := guard.PrepareChallengeTargetHash(context.Background(), TargetLoadRequest{
		ActionKey:     StepUpActionAccountDelete,
		ActorID:       target.ActorID,
		Binding:       TargetBindingActor,
		RouteTargetID: target.ActorID,
	})
	if !errors.Is(challengeErr, ErrPepperUnavailable) {
		t.Fatalf("challenge err = %v, want ErrPepperUnavailable", challengeErr)
	}
	if challengeDecision.Allowed || challengeDecision.Code != CodeStepUpUnavailable {
		t.Fatalf("challenge decision = %#v, want unavailable", challengeDecision)
	}

	_, consumeDecision, consumeErr := guard.VerifyConsumedTargetHash(context.Background(), TargetLoadRequest{
		ActionKey:     StepUpActionAccountDelete,
		ActorID:       target.ActorID,
		Binding:       TargetBindingActor,
		RouteTargetID: target.ActorID,
	}, stored.Value)
	if !errors.Is(consumeErr, ErrPepperUnavailable) {
		t.Fatalf("consume err = %v, want ErrPepperUnavailable", consumeErr)
	}
	if consumeDecision.Allowed || consumeDecision.Code != CodeStepUpUnavailable {
		t.Fatalf("consume decision = %#v, want unavailable", consumeDecision)
	}
}

func TestTargetHashGuardRejectsConsumeTargetMismatch(t *testing.T) {
	guard := NewTargetHashGuard(
		NewTargetLoader(targetGuardActorSources("11111111-1111-4111-8111-111111111111")),
		targetHashTestPepperProvider(),
	)
	otherTarget := Target{
		ActionKey:    StepUpActionAccountDelete,
		ActorID:      "22222222-2222-4222-8222-222222222222",
		Binding:      TargetBindingActor,
		OwnerActorID: "22222222-2222-4222-8222-222222222222",
		TargetID:     "22222222-2222-4222-8222-222222222222",
		TargetType:   "actor",
	}
	stored, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), otherTarget)
	if err != nil {
		t.Fatalf("ComputeTargetHash returned error: %v", err)
	}

	_, decision, err := guard.VerifyConsumedTargetHash(context.Background(), TargetLoadRequest{
		ActionKey:     StepUpActionAccountDelete,
		ActorID:       "11111111-1111-4111-8111-111111111111",
		Binding:       TargetBindingActor,
		RouteTargetID: "11111111-1111-4111-8111-111111111111",
	}, stored.Value)
	if err != nil {
		t.Fatalf("VerifyConsumedTargetHash returned unexpected error: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetMismatch {
		t.Fatalf("decision = %#v, want target mismatch", decision)
	}
}

func TestVerifyStoredTargetHashClassifiesMalformedHashAsMismatch(t *testing.T) {
	decision, err := verifyStoredTargetHash(context.Background(), targetHashTestPepperProvider(), Target{
		ActionKey:  StepUpActionAccountDelete,
		ActorID:    "11111111-1111-4111-8111-111111111111",
		Binding:    TargetBindingActor,
		TargetID:   "11111111-1111-4111-8111-111111111111",
		TargetType: "actor",
	}, "malformed")
	if err != nil {
		t.Fatalf("verifyStoredTargetHash returned operational error for malformed stored data: %v", err)
	}
	if decision.Allowed || decision.Code != CodeStepUpTargetMismatch {
		t.Fatalf("decision = %#v, want target mismatch", decision)
	}
}

func targetGuardActorSources(actorIDs ...string) TargetSources {
	actors := make(map[string]ActorTarget, len(actorIDs))
	for _, actorID := range actorIDs {
		actors[actorID] = ActorTarget{ActorID: actorID, Exists: true}
	}
	return TargetSources{Actors: fakeActorTargets{byID: actors}}
}
