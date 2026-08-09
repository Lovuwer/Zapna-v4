package catalogimport

import (
	"context"
	"errors"
	"testing"
)

type recordingWorkflowStore struct {
	created         CreateCommand
	validated       ValidateCommand
	preview         Preview
	decision        DecisionCommand
	identityBinding BindCatalogIdentityCommand
	approval        ApprovalCommand
	revoked         RevokeCommand
}

func (store *recordingWorkflowStore) Create(_ context.Context, _ Scope, command CreateCommand) (ImportRun, error) {
	store.created = command
	return ImportRun{ImportRunID: command.ImportRunID, State: ImportRunCreated, Version: 1}, nil
}
func (store *recordingWorkflowStore) ReadRun(_ context.Context, _ Scope, query ReadRunQuery) (ImportRunDetail, error) {
	return ImportRunDetail{ImportRunID: query.ImportRunID, State: ImportRunPreviewReady, Version: 1}, nil
}
func (store *recordingWorkflowStore) Validate(_ context.Context, _ Scope, command ValidateCommand, preview Preview) (ImportRun, error) {
	store.validated = command
	store.preview = preview
	return ImportRun{State: ImportRunPreviewReady, Version: 2, PreviewHash: preview.PreviewHash}, nil
}
func (store *recordingWorkflowStore) Preview(_ context.Context, _ Scope, _ PreviewQuery) (PreviewPage, error) {
	return PreviewPage{PreviewHash: store.preview.PreviewHash}, nil
}
func (store *recordingWorkflowStore) Decide(_ context.Context, _ Scope, command DecisionCommand) (DecisionResult, error) {
	store.decision = command
	return DecisionResult{Decision: command.Decision, RowVersion: command.ExpectedRowVersion + 1}, nil
}
func (store *recordingWorkflowStore) BindCatalogIdentity(_ context.Context, _ Scope, command BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error) {
	store.identityBinding = command
	return CatalogIdentityBindingResult{RunVersion: command.ExpectedRunVersion + 1}, nil
}
func (store *recordingWorkflowStore) Approve(_ context.Context, _ Scope, command ApprovalCommand) (ApprovalResult, error) {
	store.approval = command
	return ApprovalResult{ImportRunID: command.ImportRunID, State: ImportRunApproved}, nil
}
func (store *recordingWorkflowStore) Revoke(_ context.Context, _ Scope, command RevokeCommand) (ImportRun, error) {
	store.revoked = command
	return ImportRun{ImportRunID: command.ImportRunID, State: ImportRunApprovalRevoked}, nil
}
func (store *recordingWorkflowStore) Supersede(_ context.Context, _ Scope, command SupersedeCommand) (ImportRun, error) {
	return ImportRun{ImportRunID: command.ImportRunID, State: ImportRunSuperseded}, nil
}

func TestCreateNormalizesScopeAndCommand(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{CreateEnabled: true}, allowingRouteAuthorizer{})
	command := CreateCommand{
		ImportRunID:       "44444444-4444-4444-8444-444444444444",
		ParseRunID:        "55555555-5555-4555-8555-555555555555",
		ParseRunVersion:   1,
		StockMutationMode: StockMutationModeCatalogOnly,
		IdempotencyKey:    "create-1",
	}
	result, err := service.Create(context.Background(), validScope(), command)
	if err != nil {
		t.Fatal(err)
	}
	if result.State != ImportRunCreated || store.created.ParseRunVersion != 1 {
		t.Fatalf("unexpected create result: %#v", result)
	}
}

func TestValidateBuildsDeterministicPreview(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	input := validPreviewInput()
	_, err := service.Validate(context.Background(), validScope(), ValidateCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion: 1,
		IdempotencyKey:     "validate-1",
		Input:              input,
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildPreview(input)
	if err != nil {
		t.Fatal(err)
	}
	if store.preview.PreviewHash != second.PreviewHash {
		t.Fatalf("preview hash drift: %q != %q", store.preview.PreviewHash, second.PreviewHash)
	}
}

func TestTrustedProfileValidationTransportServiceBypassesClientPreview(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	input := validPreviewInput()
	input.Rows = []PreviewRow{}
	input.MappingProfile = &MappingProfileBinding{
		ProfileID: "77777777-7777-4777-8777-777777777777",
		Version:   1,
	}
	_, err := service.Validate(context.Background(), validScope(), ValidateCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion: 1,
		IdempotencyKey:     "trusted-profile-validate-1",
		PreviewSource:       ValidationPreviewSourceTrustedMappingProfile,
		Input:               input,
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.preview.PreviewHash != "" || store.preview.ApprovedRowsHash != "" ||
		store.preview.MappingProfile != nil || len(store.preview.Rows) != 0 {
		t.Fatalf("trusted validation constructed a client preview: %#v", store.preview)
	}
	if store.validated.PreviewSource != ValidationPreviewSourceTrustedMappingProfile ||
		store.validated.Input.MappingProfile == nil ||
		store.validated.Input.MappingProfile.ProfileID != input.MappingProfile.ProfileID ||
		store.validated.Input.MappingProfile.Version != input.MappingProfile.Version ||
		store.validated.Input.Rows == nil || len(store.validated.Input.Rows) != 0 {
		t.Fatalf("trusted validation command drifted: %#v", store.validated)
	}
}

func TestTrustedProfileValidationTransportRequestHashBindsCoordinatesWithoutRows(t *testing.T) {
	command := ValidateCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion: 1,
		PreviewSource:       ValidationPreviewSourceTrustedMappingProfile,
		Input: PreviewInput{
			ParseRunID:        "55555555-5555-4555-8555-555555555555",
			ParseRunVersion:   1,
			StockMutationMode: StockMutationModeCatalogOnly,
			MappingProfile: &MappingProfileBinding{
				ProfileID: "77777777-7777-4777-8777-777777777777",
				Version:   1,
			},
		},
	}
	first, err := trustedValidationRequestHash(validScope(), command)
	if err != nil {
		t.Fatal(err)
	}
	for name, variant := range map[string]ValidateCommand{
		"import run": func() ValidateCommand {
			next := command
			next.ImportRunID = "88888888-8888-4888-8888-888888888888"
			return next
		}(),
		"run version": func() ValidateCommand { next := command; next.ExpectedRunVersion = 2; return next }(),
		"parse run": func() ValidateCommand {
			next := command
			next.Input.ParseRunID = "99999999-9999-4999-8999-999999999999"
			return next
		}(),
		"parse version": func() ValidateCommand { next := command; next.Input.ParseRunVersion = 2; return next }(),
		"stock mode": func() ValidateCommand {
			next := command
			next.Input.StockMutationMode = StockMutationModeApply
			return next
		}(),
		"profile id": func() ValidateCommand {
			next := command
			profile := *next.Input.MappingProfile
			profile.ProfileID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
			next.Input.MappingProfile = &profile
			return next
		}(),
		"profile version": func() ValidateCommand {
			next := command
			profile := *next.Input.MappingProfile
			profile.Version = 2
			next.Input.MappingProfile = &profile
			return next
		}(),
		"source": func() ValidateCommand { next := command; next.PreviewSource = ""; return next }(),
	} {
		next, hashErr := trustedValidationRequestHash(validScope(), variant)
		if hashErr != nil {
			t.Fatalf("%s hash: %v", name, hashErr)
		}
		if next == first {
			t.Fatalf("%s did not change trusted request hash", name)
		}
	}
	rowVariant := command
	rowVariant.Input.Rows = []PreviewRow{{Candidate: NormalizedCandidate{Fields: map[CandidateField]string{CandidateFieldProductName: "source-value-must-not-hash"}}}}
	withoutRows, err := trustedValidationRequestHash(validScope(), rowVariant)
	if err != nil {
		t.Fatal(err)
	}
	if withoutRows != first {
		t.Fatalf("trusted request hash included caller rows: %q != %q", withoutRows, first)
	}
	legacy, err := workflowRequestHash("zapna.catalog-import.validate-request.v1", validScope(), []byte(command.ImportRunID))
	if err != nil {
		t.Fatal(err)
	}
	if legacy == first {
		t.Fatalf("trusted and legacy validation hash domains matched: %q", first)
	}
}

func TestDecisionEditAcceptStoresFullyNormalizedCandidate(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	_, err := service.Decide(context.Background(), validScope(), DecisionCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		StagedRowID:        "66666666-6666-4666-8666-666666666666",
		ExpectedRunVersion: 2,
		ExpectedRowVersion: 1,
		Decision:           DecisionEditAccept,
		IdempotencyKey:     "decision-edit-1",
		ApprovedCandidate: &NormalizedCandidate{Fields: map[CandidateField]string{
			CandidateFieldProductName:       "  Chai  ",
			CandidateFieldSellingPricePaise: " 1250 ",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := store.decision.ApprovedCandidate.Fields[CandidateFieldProductName]; got != "Chai" {
		t.Fatalf("product name = %q", got)
	}
	if got := store.decision.ApprovedCandidate.Fields[CandidateFieldSellingPricePaise]; got != "1250" {
		t.Fatalf("selling price = %q", got)
	}
}

func TestApproveRequiresCapabilityBeforeRepository(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ApproveEnabled: true}, allowingRouteAuthorizer{})
	command := ApprovalCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion: 2,
	}
	_, err := service.Approve(context.Background(), validScopeWithoutCapabilities(), command)
	assertProblemCode(t, err, ProblemApprovalRequired)
	if store.approval.ImportRunID != "" {
		t.Fatal("repository called before capability check")
	}
}

func TestApproveRepositoryFailureRollsBackToCaller(t *testing.T) {
	injected := errors.New("injected approval transaction rollback")
	store := failureWorkflowStore{err: injected}
	service := NewService(store, StaticGuards{ApproveEnabled: true}, allowingRouteAuthorizer{})
	scope := Scope{
		TenantID: validScope().TenantID, StoreID: validScope().StoreID,
		OutletID: validScope().OutletID, RequestID: "approve-failure",
		ActorID: "77777777-7777-4777-8777-777777777777",
	}
	command := validApprovalCommand(t, scope, "44444444-4444-4444-8444-444444444444", 2)
	command.IdempotencyKey = "approve-failure-key"
	command.ApprovalEvidenceRef = "approval:failure"
	_, err := service.Approve(context.Background(), scope, command)
	if !errors.Is(err, injected) {
		t.Fatalf("approval failure=%v, want injected rollback", err)
	}
}

func TestApproveRequiresCurrentPreviewHashBeforeRepository(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ApproveEnabled: true}, allowingRouteAuthorizer{})
	scope := validScope()
	scope.ActorID = "77777777-7777-4777-8777-777777777777"
	command := validApprovalCommand(t, scope, "44444444-4444-4444-8444-444444444444", 2)
	command.ExpectedPreviewHash = ""
	_, err := service.Approve(context.Background(), scope, command)
	if !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("approval error = %v, want invalid preview hash", err)
	}
	if store.approval.ImportRunID != "" {
		t.Fatal("repository called without the operator-visible preview hash")
	}
}

func TestApprovalAndSupersedeStateEligibility(t *testing.T) {
	for _, state := range []ImportRunState{ImportRunPreviewReady, ImportRunReviewInProgress} {
		if !canApproveRunState(state) {
			t.Fatalf("state %q should be approvable", state)
		}
	}
	for _, state := range []ImportRunState{
		ImportRunCreated,
		ImportRunValidationFailed,
		ImportRunPreviewReady,
		ImportRunReviewInProgress,
		ImportRunApproved,
		ImportRunApprovalRevoked,
	} {
		if !canSupersedeRunState(state) {
			t.Fatalf("state %q should be supersedable", state)
		}
	}
	for _, state := range []ImportRunState{
		ImportRunValidating,
		ImportRunApplying,
		ImportRunApplied,
		ImportRunApplyFailed,
		ImportRunRepairRequired,
		ImportRunCancelled,
		ImportRunSuperseded,
	} {
		if canApproveRunState(state) || canSupersedeRunState(state) {
			t.Fatalf("unsafe terminal/in-flight state %q was eligible", state)
		}
	}
}

func TestDecisionRejectCannotCarryPublishCandidate(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	_, err := service.Decide(context.Background(), validScope(), DecisionCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		StagedRowID:        "66666666-6666-4666-8666-666666666666",
		ExpectedRunVersion: 2, ExpectedRowVersion: 1, Decision: DecisionReject,
		IdempotencyKey: "decision-reject-1",
		ApprovedCandidate: &NormalizedCandidate{
			Fields: map[CandidateField]string{CandidateFieldProductName: "must not publish"},
		},
	})
	if !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("reject candidate error=%v, want invalid domain value", err)
	}
	if store.decision.ImportRunID != "" {
		t.Fatal("repository called with excluded publish candidate")
	}
}

func TestEveryWorkflowMutationRequiresIdempotencyKeyBeforeRepository(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{
		CreateEnabled:   true,
		ValidateEnabled: true,
		ApproveEnabled:  true,
	}, allowingRouteAuthorizer{})
	scope := validScope()
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "validate",
			call: func() error {
				_, err := service.Validate(context.Background(), scope, ValidateCommand{
					ImportRunID:        "44444444-4444-4444-8444-444444444444",
					ExpectedRunVersion: 1,
					Input:              validPreviewInput(),
				})
				return err
			},
		},
		{
			name: "decision",
			call: func() error {
				_, err := service.Decide(context.Background(), scope, DecisionCommand{
					ImportRunID:        "44444444-4444-4444-8444-444444444444",
					StagedRowID:        "66666666-6666-4666-8666-666666666666",
					ExpectedRunVersion: 2,
					ExpectedRowVersion: 1,
					Decision:           DecisionHold,
				})
				return err
			},
		},
		{
			name: "revoke",
			call: func() error {
				_, err := service.Revoke(context.Background(), scope, RevokeCommand{
					ImportRunID:        "44444444-4444-4444-8444-444444444444",
					ExpectedRunVersion: 3,
					Reason:             "operator correction",
				})
				return err
			},
		},
		{
			name: "supersede",
			call: func() error {
				_, err := service.Supersede(context.Background(), scope, SupersedeCommand{
					ImportRunID:        "44444444-4444-4444-8444-444444444444",
					ExpectedRunVersion: 3,
					Reason:             "new parse generation",
				})
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("error = %v, want invalid idempotency key", err)
			}
		})
	}
	if store.preview.PreviewHash != "" || store.decision.ImportRunID != "" || store.revoked.ImportRunID != "" {
		t.Fatal("repository called for a mutation without an idempotency key")
	}
}

func TestRevokePassesExpectedVersion(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ApproveEnabled: true}, allowingRouteAuthorizer{})
	result, err := service.Revoke(context.Background(), validScope(), RevokeCommand{
		ImportRunID:        "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion: 3,
		IdempotencyKey:     "revoke-1",
		Reason:             "operator correction",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.State != ImportRunApprovalRevoked || store.revoked.ExpectedRunVersion != 3 {
		t.Fatalf("unexpected revoke result: %#v", result)
	}
}

func validPreviewInput() PreviewInput {
	return PreviewInput{
		TenantID:          validScope().TenantID,
		StoreID:           validScope().StoreID,
		OutletID:          validScope().OutletID,
		ParseRunID:        "55555555-5555-4555-8555-555555555555",
		ParseRunVersion:   1,
		StockMutationMode: StockMutationModeCatalogOnly,
		Rows: []PreviewRow{{
			Coordinate: RowCoordinate{
				SourceSheetName: "Sheet1",
				SourceRowNumber: 2,
				StagedRowID:     "66666666-6666-4666-8666-666666666666",
				RowSHA256:       "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			},
			Candidate:       NormalizedCandidate{Fields: map[CandidateField]string{CandidateFieldProductName: "Chai"}},
			Decision:        DecisionHold,
			DecisionVersion: 1,
		}},
	}
}

type failureWorkflowStore struct {
	err error
}

func (store failureWorkflowStore) Create(context.Context, Scope, CreateCommand) (ImportRun, error) {
	return ImportRun{}, store.err
}
func (store failureWorkflowStore) ReadRun(context.Context, Scope, ReadRunQuery) (ImportRunDetail, error) {
	return ImportRunDetail{}, store.err
}
func (store failureWorkflowStore) Validate(context.Context, Scope, ValidateCommand, Preview) (ImportRun, error) {
	return ImportRun{}, store.err
}
func (store failureWorkflowStore) Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error) {
	return PreviewPage{}, store.err
}
func (store failureWorkflowStore) Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error) {
	return DecisionResult{}, store.err
}
func (store failureWorkflowStore) BindCatalogIdentity(context.Context, Scope, BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error) {
	return CatalogIdentityBindingResult{}, store.err
}
func (store failureWorkflowStore) Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error) {
	return ApprovalResult{}, store.err
}
func (store failureWorkflowStore) Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error) {
	return ImportRun{}, store.err
}
func (store failureWorkflowStore) Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error) {
	return ImportRun{}, store.err
}
