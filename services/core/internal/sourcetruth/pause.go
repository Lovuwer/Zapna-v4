package sourcetruth

const (
	FlagSourceTruthGuardrailChecksEnabled = "source_truth.guardrail_checks.enabled"
	FlagSourceTruthImportEmergencyPause   = "source_truth.import_emergency_pause"
	FlagSourceTruthDiagnosticsEnabled     = "source_truth.diagnostics.enabled"
)

type SourceTruthFlags struct {
	SnapshotAvailable      bool
	GuardrailChecksEnabled bool
	ImportEmergencyPause   bool
	DiagnosticsEnabled     bool
}

func (f SourceTruthFlags) IsZero() bool {
	return f == SourceTruthFlags{}
}

func DefaultSourceTruthFlags() SourceTruthFlags {
	return SourceTruthFlags{
		SnapshotAvailable:      true,
		GuardrailChecksEnabled: true,
	}
}

func EvaluateCheckWithFlags(request CheckRequest, flags SourceTruthFlags) (CheckResponse, error) {
	if err := validateCheckRequest(request); err != nil {
		return CheckResponse{}, err
	}
	if result, blocked := pauseBlockResponse(request, flags); blocked {
		return result, nil
	}
	return evaluateCheckValidated(request)
}

func pauseBlockResponse(request CheckRequest, flags SourceTruthFlags) (CheckResponse, bool) {
	if !isUnsafeSourceTruthAssertion(request.ProposedAction) {
		return CheckResponse{}, false
	}
	if !flags.SnapshotAvailable {
		return response(GuardrailPendingImportInvisibleToCustomer, CheckResultBlocked, request.SafeRef, "Source-truth flag snapshot unavailable; unsafe import assertion is blocked fail closed."), true
	}
	if !flags.GuardrailChecksEnabled {
		return response(GuardrailDomainGuardCannotWeakenSecurity, CheckResultBlocked, request.SafeRef, "Source-truth guardrail checks are not enabled; unsafe assertion is blocked fail closed."), true
	}
	if flags.ImportEmergencyPause && isImportMutationAssertion(request.ProposedAction) {
		return response(GuardrailPendingImportInvisibleToCustomer, CheckResultBlocked, request.SafeRef, "Emergency import pause blocks new upload, parse, mapping, approve, and apply assertions while published reads remain visible."), true
	}
	return CheckResponse{}, false
}

func isUnsafeSourceTruthAssertion(action string) bool {
	return isImportMutationAssertion(action) || action == ProposedActionFeatureFlagUpdate
}

func isImportMutationAssertion(action string) bool {
	switch action {
	case ProposedActionUploadSourceEvidence,
		ProposedActionParseSourceEvidence,
		ProposedActionSuggestMapping,
		ProposedActionApprovePublish,
		ProposedActionPublishApply:
		return true
	default:
		return false
	}
}
