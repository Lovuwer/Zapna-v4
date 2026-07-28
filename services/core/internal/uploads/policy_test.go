package uploads

import "testing"

func TestPolicyLifecycleTransitionsUseOneExactTupleMatrix(t *testing.T) {
	valid := []struct {
		name string
		kind UploadKind
		from UploadStatus
		to   UploadStatus
	}{
		{"requested uploaded", KindStockSheet, status(StateRequested, ScanNotRequired, ProcessingNotStarted), status(StateUploaded, ScanNotRequired, ProcessingNotStarted)},
		{"uploaded finalize pending", KindStockSheet, status(StateUploaded, ScanNotRequired, ProcessingNotStarted), status(StateFinalizePending, ScanNotRequired, ProcessingNotStarted)},
		{"finalize pending scan queued", KindStockSheet, status(StateFinalizePending, ScanNotRequired, ProcessingNotStarted), status(StateScanQueued, ScanQueued, ProcessingNotStarted)},
		{"scan queued scanning", KindStockSheet, status(StateScanQueued, ScanQueued, ProcessingNotStarted), status(StateScanning, ScanQueued, ProcessingNotStarted)},
		{"scanner retry", KindStockSheet, status(StateScanning, ScanQueued, ProcessingNotStarted), status(StateScanQueued, ScanQueued, ProcessingNotStarted)},
		{"scan clean processing", KindStockSheet, status(StateScanning, ScanQueued, ProcessingNotStarted), status(StateProcessing, ScanClean, ProcessingQueued)},
		{"processing claim", KindStockSheet, status(StateProcessing, ScanClean, ProcessingQueued), status(StateProcessing, ScanClean, ProcessingInProgress)},
		{"processing retry", KindStockSheet, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateProcessing, ScanClean, ProcessingQueued)},
		{"image guard block", KindProductImage, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateProcessing, ScanClean, ProcessingBlockedByPolicy)},
		{"image guard recovery", KindProductImage, status(StateProcessing, ScanClean, ProcessingBlockedByPolicy), status(StateProcessing, ScanClean, ProcessingInProgress)},
		{"processing ready", KindStockSheet, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateReady, ScanClean, ProcessingComplete)},
		{"processing failure", KindStockSheet, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateFailedProcessing, ScanClean, ProcessingFailed)},
		{"processing validation failure", KindStockSheet, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateFailedValidation, ScanFailed, ProcessingFailed)},
		{"scanner quarantine", KindStockSheet, status(StateScanning, ScanQueued, ProcessingNotStarted), status(StateQuarantined, ScanInfected, ProcessingFailed)},
		{"scanner validation failure", KindStockSheet, status(StateScanning, ScanQueued, ProcessingNotStarted), status(StateFailedValidation, ScanFailed, ProcessingFailed)},
		{"cancel requested", KindStockSheet, status(StateRequested, ScanNotRequired, ProcessingNotStarted), status(StateCancelled, ScanNotRequired, ProcessingNotStarted)},
		{"cancel queued", KindStockSheet, status(StateScanQueued, ScanQueued, ProcessingNotStarted), status(StateCancelled, ScanNotRequired, ProcessingNotStarted)},
		{"delete ready", KindStockSheet, status(StateReady, ScanClean, ProcessingComplete), status(StateDeleted, ScanClean, ProcessingComplete)},
		{"delete quarantined", KindStockSheet, status(StateQuarantined, ScanInfected, ProcessingFailed), status(StateDeleted, ScanInfected, ProcessingFailed)},
	}
	for _, test := range valid {
		kinds := []UploadKind{test.kind}
		if test.kind == KindStockSheet {
			kinds = append(kinds, KindFreshProduceSheet)
		}
		for _, kind := range kinds {
			t.Run(test.name+"/"+string(kind), func(t *testing.T) {
				if result := ValidateStateTransition(kind, test.from, test.to); !result.OK() {
					t.Fatalf("valid transition rejected: %#v", result.Issues)
				}
			})
		}
	}

	invalid := []struct {
		name string
		kind UploadKind
		from UploadStatus
		to   UploadStatus
	}{
		{"skip to ready", KindStockSheet, status(StateRequested, ScanNotRequired, ProcessingNotStarted), status(StateReady, ScanClean, ProcessingComplete)},
		{"wrong queued tuple", KindStockSheet, status(StateFinalizePending, ScanNotRequired, ProcessingNotStarted), status(StateScanQueued, ScanClean, ProcessingNotStarted)},
		{"stock image blocked state", KindStockSheet, status(StateProcessing, ScanClean, ProcessingInProgress), status(StateProcessing, ScanClean, ProcessingBlockedByPolicy)},
		{"ready back to processing", KindProductImage, status(StateReady, ScanClean, ProcessingComplete), status(StateProcessing, ScanClean, ProcessingQueued)},
		{"deleted outbound", KindStockSheet, status(StateDeleted, ScanClean, ProcessingComplete), status(StateReady, ScanClean, ProcessingComplete)},
		{"unknown state", KindStockSheet, status("unknown", ScanClean, ProcessingComplete), status(StateDeleted, ScanClean, ProcessingComplete)},
	}
	for _, test := range invalid {
		kinds := []UploadKind{test.kind}
		if test.kind == KindStockSheet {
			kinds = append(kinds, KindFreshProduceSheet)
		}
		for _, kind := range kinds {
			t.Run(test.name+"/"+string(kind), func(t *testing.T) {
				assertIssue(t, ValidateStateTransition(kind, test.from, test.to), ProblemStateInvalidTransition, "invalid_state_transition")
			})
		}
	}
}

func TestPolicyFailedScanCannotEnterQuarantine(t *testing.T) {
	from := status(StateScanning, ScanQueued, ProcessingNotStarted)
	failedQuarantine := status(StateQuarantined, ScanFailed, ProcessingFailed)
	assertIssue(t, ValidateStateTransition(KindStockSheet, from, failedQuarantine), ProblemStateInvalidTransition, "invalid_state_transition")

	failedValidation := status(StateFailedValidation, ScanFailed, ProcessingFailed)
	if result := ValidateStateTransition(KindStockSheet, from, failedValidation); !result.OK() {
		t.Fatalf("failed scan validation transition rejected: %#v", result.Issues)
	}
}

func TestPolicyReadinessHasOneStableProblemMapping(t *testing.T) {
	ready := readyMetadata(KindStockSheet)
	if result := ValidateDownstreamReadiness(ready); !result.OK() {
		t.Fatalf("ready clean upload rejected: %#v", result.Issues)
	}

	tests := []struct {
		state      LifecycleState
		scan       ScanState
		processing ProcessingState
		code       ProblemCode
	}{
		{StateRequested, ScanNotRequired, ProcessingNotStarted, ProblemNotFinalized},
		{StateUploaded, ScanNotRequired, ProcessingNotStarted, ProblemNotFinalized},
		{StateFinalizePending, ScanNotRequired, ProcessingNotStarted, ProblemNotFinalized},
		{StateScanQueued, ScanQueued, ProcessingNotStarted, ProblemScanPending},
		{StateScanning, ScanQueued, ProcessingNotStarted, ProblemScanPending},
		{StateProcessing, ScanClean, ProcessingInProgress, ProblemScanPending},
		{StateCancelled, ScanNotRequired, ProcessingNotStarted, ProblemNotFinalized},
		{StateFailedValidation, ScanFailed, ProcessingFailed, ProblemNotFinalized},
		{StateFailedProcessing, ScanClean, ProcessingFailed, ProblemNotFinalized},
		{StateQuarantined, ScanInfected, ProcessingFailed, ProblemQuarantined},
		{StateDeleted, ScanClean, ProcessingComplete, ProblemDeleted},
		{StateReady, ScanQueued, ProcessingComplete, ProblemScanPending},
		{StateReady, ScanClean, ProcessingInProgress, ProblemNotFinalized},
	}
	for _, test := range tests {
		metadata := ready
		metadata.State = test.state
		metadata.ScanState = test.scan
		metadata.ProcessingState = test.processing
		result := ValidateDownstreamReadiness(metadata)
		if result.OK() || result.Issues[0].ProblemCode != test.code {
			t.Fatalf("readiness for %s/%s/%s = %#v, want %s", test.state, test.scan, test.processing, result, test.code)
		}
	}
}

func TestPolicyGuardsCannotBypassFoundationOrQuarantineInvariants(t *testing.T) {
	base := allowedPolicyInput(PolicyCreate)
	for _, test := range []struct {
		name   string
		mutate func(*PolicyInput)
		code   ProblemCode
	}{
		{"scope", func(v *PolicyInput) { v.ScopeMatched = false }, ProblemWrongStoreOrOutlet},
		{"capability", func(v *PolicyInput) { v.CapabilityAuthorized = false }, ProblemPermissionDenied},
		{"idempotency", func(v *PolicyInput) { v.IdempotencyProtected = false }, ProblemIdempotencyKeyMissing},
		{"audit", func(v *PolicyInput) { v.AuditAvailable = false }, ProblemAuditUnavailable},
		{"quarantine", func(v *PolicyInput) {
			v.Action = PolicyFinalize
			v.Status = status(StateQuarantined, ScanInfected, ProcessingFailed)
		}, ProblemQuarantined},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := base
			test.mutate(&input)
			decision := EvaluatePolicy(input)
			if decision.Allowed || decision.ProblemCode != test.code {
				t.Fatalf("decision = %#v, want denial %s", decision, test.code)
			}
		})
	}

	public := allowedPolicyInput(PolicyPublicVariant)
	public.Kind = KindProductImage
	public.Status = status(StateProcessing, ScanQueued, ProcessingInProgress)
	if decision := EvaluatePolicy(public); decision.Allowed || decision.ProblemCode != ProblemScanPending {
		t.Fatalf("public variant with non-clean scan = %#v", decision)
	}
}

func TestPolicyRejectsActionIncompatibleLifecycleTuples(t *testing.T) {
	tests := []struct {
		name   string
		action PolicyAction
		kind   UploadKind
		status UploadStatus
	}{
		{name: "create ready", action: PolicyCreate, kind: KindStockSheet, status: status(StateReady, ScanClean, ProcessingComplete)},
		{name: "finalize ready", action: PolicyFinalize, kind: KindStockSheet, status: status(StateReady, ScanClean, ProcessingComplete)},
		{name: "processing-to-ready already ready", action: PolicyProcessingToReady, kind: KindStockSheet, status: status(StateReady, ScanClean, ProcessingComplete)},
		{name: "processing-to-ready product image", action: PolicyProcessingToReady, kind: KindProductImage, status: status(StateProcessing, ScanClean, ProcessingInProgress)},
		{name: "public variant ready", action: PolicyPublicVariant, kind: KindProductImage, status: status(StateReady, ScanClean, ProcessingComplete)},
		{name: "public variant queued", action: PolicyPublicVariant, kind: KindProductImage, status: status(StateProcessing, ScanClean, ProcessingQueued)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := allowedPolicyInput(test.action)
			input.Kind = test.kind
			input.Status = test.status
			decision := EvaluatePolicy(input)
			wantCode := ProblemStateInvalidTransition
			if test.action == PolicyProcessingToReady && test.kind == KindProductImage {
				wantCode = ProblemKindNotAllowed
			}
			if decision.Allowed || decision.ProblemCode != wantCode {
				t.Fatalf("decision = %#v, want denial %s", decision, wantCode)
			}
		})
	}
}

func TestPolicyEmergencyPauseBlocksCreateFinalizeAndSheetProcessingToReady(t *testing.T) {
	paused := ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardFreshProduceSheetEnabled, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
		{Key: GuardScanEnforce, Enabled: true},
		{Key: GuardPublicVariantsEnabled, Enabled: true},
		{Key: GuardEmergencyPause, Enabled: true},
	}, nil)

	for _, action := range []PolicyAction{PolicyCreate, PolicyFinalize} {
		input := allowedPolicyInput(action)
		input.Guards = paused
		if decision := EvaluatePolicy(input); decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
			t.Fatalf("paused %s decision = %#v", action, decision)
		}
	}
	for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet} {
		input := allowedPolicyInput(PolicyProcessingToReady)
		input.Kind = kind
		input.Status = status(StateProcessing, ScanClean, ProcessingInProgress)
		input.Guards = paused
		decision := EvaluatePolicy(input)
		if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled ||
			decision.ReasonCode != "emergency_pause" {
			t.Fatalf("paused %s processing-to-ready decision = %#v", kind, decision)
		}

		input.Guards = fullyEnabledGuards()
		if decision := EvaluatePolicy(input); !decision.Allowed {
			t.Fatalf("resumed %s processing-to-ready decision = %#v", kind, decision)
		}
	}
	for _, action := range []PolicyAction{PolicyMetadataRead, PolicyRecovery} {
		input := allowedPolicyInput(action)
		input.Guards = paused
		if decision := EvaluatePolicy(input); !decision.Allowed {
			t.Fatalf("paused %s decision = %#v, want allow", action, decision)
		}
	}
	public := allowedPolicyInput(PolicyPublicVariant)
	public.Kind = KindProductImage
	public.Status = status(StateProcessing, ScanClean, ProcessingInProgress)
	public.Guards = paused
	if decision := EvaluatePolicy(public); !decision.Allowed {
		t.Fatalf("emergency pause blocked public-variant recovery: %#v", decision)
	}
}

func TestPolicyDisabledPublicVariantsProduceRecoverableBlockedState(t *testing.T) {
	input := allowedPolicyInput(PolicyPublicVariant)
	input.Kind = KindProductImage
	input.Status = status(StateProcessing, ScanClean, ProcessingInProgress)
	input.Guards = CompiledGuardDefaults()
	decision := EvaluatePolicy(input)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled || decision.NextProcessingState != ProcessingBlockedByPolicy {
		t.Fatalf("disabled public variant decision = %#v", decision)
	}

	input.Status = status(StateProcessing, ScanClean, ProcessingBlockedByPolicy)
	input.Guards = fullyEnabledGuards()
	decision = EvaluatePolicy(input)
	if !decision.Allowed || decision.NextProcessingState != ProcessingInProgress {
		t.Fatalf("enabled public variant recovery decision = %#v", decision)
	}
}

func TestPolicyCancellationRequiresCapabilityUploaderAndPendingState(t *testing.T) {
	input := allowedPolicyInput(PolicyCancel)
	if decision := EvaluatePolicy(input); !decision.Allowed {
		t.Fatalf("owner-uploader pending cancellation rejected: %#v", decision)
	}

	input.CapabilityAuthorized = false
	if decision := EvaluatePolicy(input); decision.Allowed || decision.ProblemCode != ProblemPermissionDenied {
		t.Fatalf("operator cancellation = %#v", decision)
	}
	input = allowedPolicyInput(PolicyCancel)
	input.UploadedByActorID = "another-actor"
	if decision := EvaluatePolicy(input); decision.Allowed || decision.ProblemCode != ProblemObjectNotFound {
		t.Fatalf("owner non-uploader cancellation = %#v", decision)
	}
	input = allowedPolicyInput(PolicyCancel)
	input.Status = status(StateProcessing, ScanClean, ProcessingQueued)
	if decision := EvaluatePolicy(input); decision.Allowed || decision.ProblemCode != ProblemNotFinalized {
		t.Fatalf("non-pending cancellation = %#v", decision)
	}
}

func TestPolicyFinalizeBoundarySeparatesHumanRequestFromServerExecution(t *testing.T) {
	requestOnly := FinalizeAuthority{RequestAuthorized: true}
	if !requestOnly.MayRequest() || requestOnly.MayExecute() {
		t.Fatalf("request-only authority = %#v", requestOnly)
	}
	executorOnly := FinalizeAuthority{ServerFinalizerAuthorized: true}
	if executorOnly.MayRequest() || executorOnly.MayExecute() {
		t.Fatalf("executor-only authority = %#v", executorOnly)
	}
	complete := FinalizeAuthority{RequestAuthorized: true, ServerFinalizerAuthorized: true}
	if !complete.MayRequest() || !complete.MayExecute() {
		t.Fatalf("complete finalize authority = %#v", complete)
	}
}
