package authstepup

import "context"

type StepUpTokenConsumer interface {
	ConsumeStepUpToken(context.Context, StepUpTokenConsumeRequest) (AuthorizationDecision, error)
}

type StepUpTokenConsumeRequest struct {
	Proof StepUpProofRequest
}

type StepUpProofVerifierTokenConsumer struct {
	Verifier StepUpProofVerifier
}

func NewStepUpProofVerifierTokenConsumer(verifier StepUpProofVerifier) StepUpProofVerifierTokenConsumer {
	return StepUpProofVerifierTokenConsumer{Verifier: verifier}
}

func (c StepUpProofVerifierTokenConsumer) ConsumeStepUpToken(ctx context.Context, request StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	if c.Verifier == nil {
		return stepUpProofDenied(CodeStepUpUnavailable, "token_consumer_unavailable"), nil
	}
	return c.Verifier.VerifyStepUpProof(ctx, request.Proof)
}

func (v *PostgresStepUpProofVerifier) ConsumeStepUpToken(ctx context.Context, request StepUpTokenConsumeRequest) (AuthorizationDecision, error) {
	return v.VerifyStepUpProof(ctx, request.Proof)
}
