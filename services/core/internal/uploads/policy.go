package uploads

const (
	MIMETextCSV   = "text/csv"
	MIMEXLSX      = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	MIMEImageJPEG = "image/jpeg"
	MIMEImagePNG  = "image/png"
	MIMEImageWebP = "image/webp"

	MaxStockSheetBytes      int64 = 15_728_640
	MaxProductImageBytes    int64 = 10_485_760
	MaxDisplayFilenameBytes       = 255
	MaxImagePixels                = 40_000_000
	MaxImageDimension             = 8192
	DefaultJPEGQuality            = 85
)

type kindPolicy struct {
	kind         UploadKind
	contentTypes []string
	maxBytes     int64
}

var kindPolicies = [...]kindPolicy{
	{kind: KindStockSheet, contentTypes: []string{MIMETextCSV, MIMEXLSX}, maxBytes: MaxStockSheetBytes},
	{kind: KindFreshProduceSheet, contentTypes: []string{MIMETextCSV, MIMEXLSX}, maxBytes: MaxStockSheetBytes},
	{kind: KindProductImage, contentTypes: []string{MIMEImageJPEG, MIMEImagePNG, MIMEImageWebP}, maxBytes: MaxProductImageBytes},
}

var imageVariantSpecs = [...]ImageVariantSpec{
	{Name: VariantThumbnail, MaxLongEdge: 256},
	{Name: VariantListing, MaxLongEdge: 800},
	{Name: VariantDetail, MaxLongEdge: 1600},
}

func AllowedContentTypes(kind UploadKind) []string {
	policy, ok := policyForKind(kind)
	if !ok {
		return []string{}
	}
	return append([]string(nil), policy.contentTypes...)
}

func MaxBytesForKind(kind UploadKind) int64 {
	policy, ok := policyForKind(kind)
	if !ok {
		return 0
	}
	return policy.maxBytes
}

func ImageVariantSpecs() []ImageVariantSpec {
	return append([]ImageVariantSpec(nil), imageVariantSpecs[:]...)
}

func policyForKind(kind UploadKind) (kindPolicy, bool) {
	for _, policy := range kindPolicies {
		if policy.kind == kind {
			return policy, true
		}
	}
	return kindPolicy{}, false
}

type transitionRule struct {
	kind UploadKind
	from UploadStatus
	to   UploadStatus
}

var transitionRules = []transitionRule{
	{from: UploadStatus{StateRequested, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateUploaded, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateRequested, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateCancelled, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateUploaded, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateFinalizePending, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateUploaded, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateCancelled, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateFinalizePending, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateScanQueued, ScanQueued, ProcessingNotStarted}},
	{from: UploadStatus{StateFinalizePending, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateCancelled, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateFinalizePending, ScanNotRequired, ProcessingNotStarted}, to: UploadStatus{StateFailedValidation, ScanFailed, ProcessingFailed}},
	{from: UploadStatus{StateScanQueued, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateScanning, ScanQueued, ProcessingNotStarted}},
	{from: UploadStatus{StateScanQueued, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateCancelled, ScanNotRequired, ProcessingNotStarted}},
	{from: UploadStatus{StateScanning, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateScanQueued, ScanQueued, ProcessingNotStarted}},
	{from: UploadStatus{StateScanning, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateProcessing, ScanClean, ProcessingQueued}},
	{from: UploadStatus{StateScanning, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateQuarantined, ScanInfected, ProcessingFailed}},
	{from: UploadStatus{StateScanning, ScanQueued, ProcessingNotStarted}, to: UploadStatus{StateFailedValidation, ScanFailed, ProcessingFailed}},
	{from: UploadStatus{StateProcessing, ScanClean, ProcessingQueued}, to: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}},
	{from: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}, to: UploadStatus{StateProcessing, ScanClean, ProcessingQueued}},
	{kind: KindProductImage, from: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}, to: UploadStatus{StateProcessing, ScanClean, ProcessingBlockedByPolicy}},
	{kind: KindProductImage, from: UploadStatus{StateProcessing, ScanClean, ProcessingBlockedByPolicy}, to: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}},
	{kind: KindProductImage, from: UploadStatus{StateProcessing, ScanClean, ProcessingBlockedByPolicy}, to: UploadStatus{StateProcessing, ScanClean, ProcessingBlockedByPolicy}},
	{from: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}, to: UploadStatus{StateReady, ScanClean, ProcessingComplete}},
	{from: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}, to: UploadStatus{StateFailedValidation, ScanFailed, ProcessingFailed}},
	{from: UploadStatus{StateProcessing, ScanClean, ProcessingInProgress}, to: UploadStatus{StateFailedProcessing, ScanClean, ProcessingFailed}},
}

func ValidateStateTransition(kind UploadKind, from UploadStatus, to UploadStatus) ValidationResult {
	if _, ok := policyForKind(kind); !ok || !validStatusForKind(kind, from) || !validStatusForKind(kind, to) {
		return invalid(ProblemStateInvalidTransition, "state", "invalid_state_transition")
	}
	if to.State == StateDeleted && deletableState(from.State) && from.ScanState == to.ScanState && from.ProcessingState == to.ProcessingState {
		return validResult()
	}
	for _, rule := range transitionRules {
		if (rule.kind == "" || rule.kind == kind) && rule.from == from && rule.to == to {
			return validResult()
		}
	}
	return invalid(ProblemStateInvalidTransition, "state", "invalid_state_transition")
}

func validStatusForKind(kind UploadKind, value UploadStatus) bool {
	if !knownLifecycleState(value.State) || !knownScanState(value.ScanState) || !knownProcessingState(value.ProcessingState) {
		return false
	}
	switch value.State {
	case StateRequested, StateUploaded, StateFinalizePending:
		return value.ScanState == ScanNotRequired && value.ProcessingState == ProcessingNotStarted
	case StateScanQueued, StateScanning:
		return value.ScanState == ScanQueued && value.ProcessingState == ProcessingNotStarted
	case StateProcessing:
		if value.ScanState != ScanClean {
			return false
		}
		switch value.ProcessingState {
		case ProcessingQueued, ProcessingInProgress:
			return true
		case ProcessingBlockedByPolicy:
			return kind == KindProductImage
		default:
			return false
		}
	case StateReady:
		return value.ScanState == ScanClean && value.ProcessingState == ProcessingComplete
	case StateCancelled:
		return value.ScanState == ScanNotRequired && value.ProcessingState == ProcessingNotStarted
	case StateFailedValidation:
		return value.ScanState == ScanFailed && value.ProcessingState == ProcessingFailed
	case StateFailedProcessing:
		return value.ScanState == ScanClean && value.ProcessingState == ProcessingFailed
	case StateQuarantined:
		return (value.ScanState == ScanInfected || value.ScanState == ScanFailed) && value.ProcessingState == ProcessingFailed
	case StateDeleted:
		return true
	default:
		return false
	}
}

func deletableState(state LifecycleState) bool {
	switch state {
	case StateReady, StateCancelled, StateFailedValidation, StateFailedProcessing, StateQuarantined:
		return true
	default:
		return false
	}
}

func ValidateDownstreamReadiness(metadata SafeMetadata) ValidationResult {
	switch metadata.State {
	case StateDeleted:
		return invalid(ProblemDeleted, "state", "deleted")
	case StateQuarantined:
		return invalid(ProblemQuarantined, "state", "quarantined")
	case StateScanQueued, StateScanning, StateProcessing:
		return invalid(ProblemScanPending, "scan_state", "scan_or_processing_pending")
	case StateReady:
		if metadata.ScanState != ScanClean {
			return invalid(ProblemScanPending, "scan_state", "scan_not_clean")
		}
		if metadata.ProcessingState != ProcessingComplete {
			return invalid(ProblemNotFinalized, "processing_state", "processing_not_complete")
		}
		return validResult()
	default:
		return invalid(ProblemNotFinalized, "state", "not_ready")
	}
}

func ShapeSafeReadiness(metadata SafeMetadata) (SafeReadiness, ValidationResult) {
	if result := ValidateDownstreamReadiness(metadata); !result.OK() {
		return SafeReadiness{}, result
	}
	return SafeReadiness{
		Scope:               metadata.Scope,
		UploadID:            metadata.UploadID,
		Kind:                metadata.Kind,
		State:               metadata.State,
		DetectedContentType: metadata.DetectedContentType,
		FinalSizeBytes:      metadata.FinalSizeBytes,
		ContentSHA256:       metadata.ContentSHA256,
		ReadyAt:             metadata.ReadyAt,
	}, validResult()
}

type PolicyAction string

const (
	PolicyCreate            PolicyAction = "create"
	PolicyFinalize          PolicyAction = "finalize"
	PolicyProcessingToReady PolicyAction = "processing_to_ready"
	PolicyPublicVariant     PolicyAction = "public_variant"
	PolicyMetadataRead      PolicyAction = "metadata_read"
	PolicyRecovery          PolicyAction = "recovery"
	PolicyCancel            PolicyAction = "cancel"
)

type PolicyInput struct {
	Action               PolicyAction
	Kind                 UploadKind
	Status               UploadStatus
	Guards               GuardSnapshot
	ScopeMatched         bool
	CapabilityAuthorized bool
	IdempotencyProtected bool
	AuditAvailable       bool
	ActorID              string
	UploadedByActorID    string
}

type PolicyDecision struct {
	Allowed             bool
	ProblemCode         ProblemCode
	ReasonCode          string
	NextProcessingState ProcessingState
}

func EvaluatePolicy(input PolicyInput) PolicyDecision {
	if !knownPolicyAction(input.Action) {
		return policyDenied(ProblemInternal, "unknown_policy_action")
	}
	if _, ok := policyForKind(input.Kind); !ok {
		return policyDenied(ProblemKindNotAllowed, "unsupported_kind")
	}
	if !input.ScopeMatched {
		return policyDenied(ProblemWrongStoreOrOutlet, "scope_mismatch")
	}
	if !input.CapabilityAuthorized {
		return policyDenied(ProblemPermissionDenied, "capability_missing")
	}
	if policyRequiresIdempotency(input.Action) && !input.IdempotencyProtected {
		return policyDenied(ProblemIdempotencyKeyMissing, "idempotency_required")
	}
	if !input.AuditAvailable {
		return policyDenied(ProblemAuditUnavailable, "audit_unavailable")
	}
	if input.Status.State == StateDeleted {
		return policyDenied(ProblemDeleted, "deleted")
	}
	if input.Status.State == StateQuarantined && input.Action != PolicyMetadataRead && input.Action != PolicyRecovery {
		return policyDenied(ProblemQuarantined, "quarantined")
	}
	if input.Action == PolicyPublicVariant && input.Guards.ScanEnforced() && input.Status.ScanState != ScanClean {
		return policyDenied(ProblemScanPending, "scan_not_clean")
	}
	if !policyStatusAllowed(input.Action, input.Kind, input.Status) {
		return policyDenied(ProblemStateInvalidTransition, "action_state_mismatch")
	}

	switch input.Action {
	case PolicyCancel:
		if input.ActorID == "" || input.UploadedByActorID == "" || input.ActorID != input.UploadedByActorID {
			return policyDenied(ProblemObjectNotFound, "uploader_mismatch")
		}
		if !cancellableState(input.Status.State) {
			return policyDenied(ProblemNotFinalized, "state_not_cancellable")
		}
		return PolicyDecision{Allowed: true}
	case PolicyMetadataRead, PolicyRecovery:
		return PolicyDecision{Allowed: true}
	case PolicyProcessingToReady:
		if !isSheetKind(input.Kind) {
			return policyDenied(ProblemKindNotAllowed, "processing_to_ready_requires_sheet")
		}
	case PolicyPublicVariant:
		if input.Kind != KindProductImage {
			return policyDenied(ProblemKindNotAllowed, "public_variant_requires_product_image")
		}
	}

	guardDecision := EvaluateGuard(input.Action, input.Kind, input.Guards)
	if !guardDecision.Allowed {
		decision := policyDenied(ProblemFeatureDisabled, guardDecision.ReasonCode)
		if input.Action == PolicyPublicVariant {
			decision.NextProcessingState = ProcessingBlockedByPolicy
		}
		return decision
	}
	if input.Action == PolicyPublicVariant {
		return PolicyDecision{Allowed: true, NextProcessingState: ProcessingInProgress}
	}
	return PolicyDecision{Allowed: true}
}

func knownPolicyAction(action PolicyAction) bool {
	switch action {
	case PolicyCreate, PolicyFinalize, PolicyProcessingToReady, PolicyPublicVariant, PolicyMetadataRead, PolicyRecovery, PolicyCancel:
		return true
	default:
		return false
	}
}

func policyRequiresIdempotency(action PolicyAction) bool {
	return action == PolicyCreate || action == PolicyFinalize || action == PolicyCancel
}

func policyStatusAllowed(action PolicyAction, kind UploadKind, value UploadStatus) bool {
	if !validStatusForKind(kind, value) {
		return false
	}
	switch action {
	case PolicyCreate:
		return value == (UploadStatus{StateRequested, ScanNotRequired, ProcessingNotStarted})
	case PolicyFinalize:
		return value == (UploadStatus{StateRequested, ScanNotRequired, ProcessingNotStarted}) ||
			value == (UploadStatus{StateUploaded, ScanNotRequired, ProcessingNotStarted}) ||
			value == (UploadStatus{StateFinalizePending, ScanNotRequired, ProcessingNotStarted})
	case PolicyProcessingToReady:
		return value == (UploadStatus{StateProcessing, ScanClean, ProcessingInProgress})
	case PolicyPublicVariant:
		return value.State == StateProcessing && value.ScanState == ScanClean &&
			(value.ProcessingState == ProcessingInProgress || value.ProcessingState == ProcessingBlockedByPolicy)
	case PolicyMetadataRead, PolicyRecovery, PolicyCancel:
		return true
	default:
		return false
	}
}

func cancellableState(state LifecycleState) bool {
	switch state {
	case StateRequested, StateUploaded, StateFinalizePending, StateScanQueued:
		return true
	default:
		return false
	}
}

func policyDenied(code ProblemCode, reason string) PolicyDecision {
	return PolicyDecision{ProblemCode: code, ReasonCode: reason}
}

// FinalizeAuthority makes the human request/server executor separation explicit.
// A human request alone can never execute lifecycle transitions.
type FinalizeAuthority struct {
	RequestAuthorized         bool
	ServerFinalizerAuthorized bool
}

func (authority FinalizeAuthority) MayRequest() bool { return authority.RequestAuthorized }

func (authority FinalizeAuthority) MayExecute() bool {
	return authority.RequestAuthorized && authority.ServerFinalizerAuthorized
}
