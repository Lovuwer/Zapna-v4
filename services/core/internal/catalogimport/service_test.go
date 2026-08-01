package catalogimport

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

var errRepositoryCalled = errors.New("repository called")

type rejectingWorkflowStore struct{}

func (rejectingWorkflowStore) Create(context.Context, Scope, CreateCommand) (ImportRun, error) {
	return ImportRun{}, errRepositoryCalled
}
func (rejectingWorkflowStore) ReadRun(context.Context, Scope, ReadRunQuery) (ImportRunDetail, error) {
	return ImportRunDetail{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Validate(context.Context, Scope, ValidateCommand, Preview) (ImportRun, error) {
	return ImportRun{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error) {
	return PreviewPage{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error) {
	return DecisionResult{}, errRepositoryCalled
}
func (rejectingWorkflowStore) BindCatalogIdentity(context.Context, Scope, BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error) {
	return CatalogIdentityBindingResult{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error) {
	return ApprovalResult{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error) {
	return ImportRun{}, errRepositoryCalled
}
func (rejectingWorkflowStore) Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error) {
	return ImportRun{}, errRepositoryCalled
}

type recordingApplyOutcomeStore struct {
	rejectingWorkflowStore
	calls int
	query ApplyOutcomeReadQuery
}

func (store *recordingApplyOutcomeStore) ReadApplyOutcome(
	_ context.Context,
	_ Scope,
	query ApplyOutcomeReadQuery,
) (ApplyOutcomeRead, error) {
	store.calls++
	store.query = query
	return ApplyOutcomeRead{ImportRunID: query.ImportRunID}, nil
}

func TestCreateDefaultDenyBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{})
	_, err := service.Create(context.Background(), validScope(), CreateCommand{})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("create error = %v, want route authorization denial", err)
	}
}

func TestValidateDefaultDenyBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{})
	_, err := service.Validate(context.Background(), validScope(), ValidateCommand{})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("validate error = %v, want route authorization denial", err)
	}
}

func TestApproveDefaultDenyBeforeRepository(t *testing.T) {
	guards := &recordingGuards{}
	service := NewService(rejectingWorkflowStore{}, guards)
	_, err := service.Approve(context.Background(), validScope(), ApprovalCommand{})
	assertProblemCode(t, err, ProblemApprovalRequired)
	if guards.calls != 0 {
		t.Fatalf("tenant guard calls = %d, want authorization denial first", guards.calls)
	}
}

func TestApproveRejectsZeroProtectedAuthorizationBeforeGuardAndRepository(t *testing.T) {
	guards := &recordingGuards{snapshot: GuardSnapshot{ApproveEnabled: true}}
	store := &recordingWorkflowStore{}
	service := NewService(store, guards)
	_, err := service.Approve(context.Background(), validScope(), ApprovalCommand{
		ImportRunID:         "44444444-4444-4444-8444-444444444444",
		ExpectedRunVersion:  2,
		ExpectedPreviewHash: validHash(),
		IdempotencyKey:      "approve-zero-authorization",
		ApprovalEvidenceRef: "approval:evidence",
		Authorization:       authstepup.ProtectedResourceRouteAuthorization{},
	})
	assertProblemCode(t, err, ProblemApprovalRequired)
	if guards.calls != 0 || store.approval.ImportRunID != "" {
		t.Fatalf("authorization denial reached guard/repository: guards=%d approval=%#v", guards.calls, store.approval)
	}
}

type recordingGuards struct {
	snapshot GuardSnapshot
	calls    int
}

func (guards *recordingGuards) Snapshot(context.Context, Scope) (GuardSnapshot, error) {
	guards.calls++
	return guards.snapshot, nil
}

func TestWorkflowCapabilitiesUseAcceptedV2026Vocabulary(t *testing.T) {
	got := []Capability{
		CapabilityRunCreate,
		CapabilityRunRead,
		CapabilityValidate,
		CapabilityDecisionWrite,
		CapabilityApprove,
	}
	want := []Capability{
		"catalog.import.run.create",
		"catalog.import.run.read",
		"catalog.import.validate",
		"catalog.import.decision.write",
		"catalog.import.approve",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("capabilities = %q, want %q", got, want)
	}
}

func TestCreateRequiresTrustedCapabilityBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{CreateEnabled: true})
	_, err := service.Create(context.Background(), validScope(), validCreateCommand())
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("create error = %v, want capability required", err)
	}
}

func TestPreviewRequiresTrustedReadCapabilityBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{})
	_, err := service.Preview(context.Background(), validScope(), PreviewQuery{
		ImportRunID: "44444444-4444-4444-8444-444444444444",
		Limit:       1,
	})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("preview error = %v, want capability required", err)
	}
}

func TestReadApplyOutcomeRequiresCapabilityBeforeLookup(t *testing.T) {
	store := &recordingApplyOutcomeStore{}
	service := NewService(store, StaticGuards{})
	_, err := service.ReadApplyOutcome(context.Background(), validScope(), ApplyOutcomeReadQuery{
		ImportRunID: outcomeRunID,
	})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("read outcome error=%v want capability required", err)
	}
	if store.calls != 0 {
		t.Fatalf("outcome store calls=%d want zero", store.calls)
	}
}

func TestReadApplyOutcomeNormalizesBeforeLookup(t *testing.T) {
	store := &recordingApplyOutcomeStore{}
	service := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})
	result, err := service.ReadApplyOutcome(context.Background(), validScope(), ApplyOutcomeReadQuery{
		ImportRunID: strings.ToUpper(outcomeRunID),
	})
	if err != nil {
		t.Fatal(err)
	}
	if store.calls != 1 || store.query.ImportRunID != outcomeRunID || result.ImportRunID != outcomeRunID {
		t.Fatalf("calls=%d query=%#v result=%#v", store.calls, store.query, result)
	}
}

func TestMutationCapabilitiesAreRequiredBeforeRepository(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{
		ValidateEnabled: true,
		ApproveEnabled:  true,
	})
	scope := validScope()
	tests := []struct {
		name string
		call func() error
	}{
		{
			name: "validate",
			call: func() error {
				_, err := service.Validate(context.Background(), scope, ValidateCommand{})
				return err
			},
		},
		{
			name: "decision",
			call: func() error {
				_, err := service.Decide(context.Background(), scope, DecisionCommand{})
				return err
			},
		},
		{
			name: "revoke",
			call: func() error {
				_, err := service.Revoke(context.Background(), scope, RevokeCommand{})
				return err
			},
		},
		{
			name: "supersede",
			call: func() error {
				_, err := service.Supersede(context.Background(), scope, SupersedeCommand{})
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); !errors.Is(err, ErrCapabilityRequired) {
				t.Fatalf("error = %v, want capability required", err)
			}
		})
	}
}

func TestNonProtectedRoutesRequestExactCapabilityFromAcceptedAuthority(t *testing.T) {
	scope := validScope()
	tests := []struct {
		name       string
		capability Capability
		call       func(Service) error
	}{
		{name: "create", capability: CapabilityRunCreate, call: func(service Service) error {
			_, err := service.Create(context.Background(), scope, CreateCommand{})
			return err
		}},
		{name: "validate", capability: CapabilityValidate, call: func(service Service) error {
			_, err := service.Validate(context.Background(), scope, ValidateCommand{})
			return err
		}},
		{name: "preview", capability: CapabilityRunRead, call: func(service Service) error {
			_, err := service.Preview(context.Background(), scope, PreviewQuery{})
			return err
		}},
		{name: "decision", capability: CapabilityDecisionWrite, call: func(service Service) error {
			_, err := service.Decide(context.Background(), scope, DecisionCommand{})
			return err
		}},
		{name: "revoke", capability: CapabilityApprove, call: func(service Service) error {
			_, err := service.Revoke(context.Background(), scope, RevokeCommand{})
			return err
		}},
		{name: "supersede", capability: CapabilityApprove, call: func(service Service) error {
			_, err := service.Supersede(context.Background(), scope, SupersedeCommand{})
			return err
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			authorizer := &recordingTenantCapabilityAuthorizer{}
			service := NewService(rejectingWorkflowStore{}, StaticGuards{}, authorizer)
			err := test.call(service)
			if !errors.Is(err, ErrCapabilityRequired) {
				t.Fatalf("route error = %v, want authority denial", err)
			}
			if authorizer.actor.ActorID != scope.ActorID ||
				authorizer.actor.ActorType != authstepup.ActorTypeTenantMember ||
				authorizer.tenantID != scope.TenantID ||
				authorizer.capability != string(test.capability) {
				t.Fatalf(
					"authority request = %#v, tenant=%q capability=%q",
					authorizer.actor,
					authorizer.tenantID,
					authorizer.capability,
				)
			}
		})
	}
}

func TestBeginWorkflowMutationLoadsVerifiedDurableReplay(t *testing.T) {
	replayBody := []byte(`{"ImportRunID":"44444444-4444-4444-8444-444444444444","State":"created","Version":1,"PreviewHash":"","ApprovedDecisionSetHash":""}`)
	dependency := &recordingWorkflowIdempotency{
		begin: idempotency.BeginResult{
			Outcome: idempotency.BeginReplay,
			Record: idempotency.Record{
				ResponseStatus: 500,
				ResponseBody:   []byte(`{"poisoned":true}`),
			},
		},
		replay: idempotency.Record{
			State:          idempotency.StateCompleted,
			ResponseStatus: 201,
			ResponseBody:   replayBody,
		},
	}
	record := testWorkflowIdempotencyRecord(validScope(), "catalog_import.create", "create-1", validHash())
	result, attemptID, replayed, err := beginWorkflowMutation[ImportRun](
		context.Background(),
		dependency,
		nil,
		record,
		201,
		func(value ImportRun) bool {
			return value.ImportRunID == "44444444-4444-4444-8444-444444444444" &&
				value.State == ImportRunCreated &&
				value.Version == 1
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !replayed || attemptID != "" || result.State != ImportRunCreated || dependency.loadCalls != 1 {
		t.Fatalf("result=%#v attempt=%q replayed=%v loads=%d", result, attemptID, replayed, dependency.loadCalls)
	}
}

func TestBeginWorkflowMutationRejectsUnverifiedReplay(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   []byte
	}{
		{name: "wrong_status", status: 200, body: []byte(`{"ImportRunID":"44444444-4444-4444-8444-444444444444","State":"created","Version":1,"PreviewHash":"","ApprovedDecisionSetHash":""}`)},
		{name: "unknown_field", status: 201, body: []byte(`{"ImportRunID":"44444444-4444-4444-8444-444444444444","State":"created","Version":1,"PreviewHash":"","ApprovedDecisionSetHash":"","extra":true}`)},
		{name: "trailing_bytes", status: 201, body: []byte(`{"ImportRunID":"44444444-4444-4444-8444-444444444444","State":"created","Version":1,"PreviewHash":"","ApprovedDecisionSetHash":""} {}`)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependency := &recordingWorkflowIdempotency{
				begin: idempotency.BeginResult{Outcome: idempotency.BeginReplay},
				replay: idempotency.Record{
					State:          idempotency.StateCompleted,
					ResponseStatus: test.status,
					ResponseBody:   test.body,
				},
			}
			_, _, _, err := beginWorkflowMutation[ImportRun](
				context.Background(),
				dependency,
				nil,
				testWorkflowIdempotencyRecord(validScope(), "catalog_import.create", "create-1", validHash()),
				201,
				func(value ImportRun) bool { return value.State == ImportRunCreated },
			)
			if !errors.Is(err, idempotency.ErrDurableReplayUnverified) {
				t.Fatalf("error = %v, want durable replay unverified", err)
			}
		})
	}
}

func TestBeginWorkflowMutationFailsClosedForNonReplayOutcomes(t *testing.T) {
	tests := []struct {
		outcome string
		want    error
	}{
		{outcome: idempotency.BeginKeyReuse, want: idempotency.ErrWrongRequestHash},
		{outcome: idempotency.BeginInProgress, want: idempotency.ErrRestartNotAllowed},
		{outcome: idempotency.BeginTerminalReplay, want: idempotency.ErrDurableReplayUnverified},
	}
	for _, test := range tests {
		t.Run(test.outcome, func(t *testing.T) {
			dependency := &recordingWorkflowIdempotency{
				begin: idempotency.BeginResult{Outcome: test.outcome},
			}
			_, _, _, err := beginWorkflowMutation[ImportRun](
				context.Background(),
				dependency,
				nil,
				testWorkflowIdempotencyRecord(validScope(), "catalog_import.create", "create-1", validHash()),
				201,
				func(ImportRun) bool { return true },
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestWorkflowRequestHashBindsTrustedScopeAndActor(t *testing.T) {
	base := validScope()
	first, err := workflowRequestHash("zapna.catalog-import.test-request.v1", base, []byte("request"))
	if err != nil {
		t.Fatal(err)
	}
	variants := []Scope{
		func() Scope { value := base; value.TenantID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"; return value }(),
		func() Scope { value := base; value.StoreID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"; return value }(),
		func() Scope { value := base; value.OutletID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"; return value }(),
		func() Scope { value := base; value.ActorID = "actor-2"; return value }(),
	}
	for index, variant := range variants {
		next, hashErr := workflowRequestHash("zapna.catalog-import.test-request.v1", variant, []byte("request"))
		if hashErr != nil {
			t.Fatal(hashErr)
		}
		if next == first {
			t.Fatalf("variant %d did not change request hash", index)
		}
	}
}

func TestCompleteWorkflowMutationBindsAttemptAndExactBytes(t *testing.T) {
	dependency := &recordingWorkflowIdempotency{}
	record := testWorkflowIdempotencyRecord(validScope(), "catalog_import.create", "create-1", validHash())
	result := ImportRun{
		ImportRunID: "44444444-4444-4444-8444-444444444444",
		State:       ImportRunCreated,
		Version:     1,
	}
	body, err := completeWorkflowMutation(
		context.Background(),
		dependency,
		nil,
		record,
		"77777777-7777-4777-8777-777777777777",
		201,
		result,
	)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(body, dependency.completion.ResponseBody) {
		t.Fatalf("returned body %q != completed body %q", body, dependency.completion.ResponseBody)
	}
	if dependency.completion.RequestHash != record.RequestHash ||
		dependency.completion.AttemptID != "77777777-7777-4777-8777-777777777777" ||
		dependency.completion.ResponseStatus != 201 {
		t.Fatalf("completion = %#v", dependency.completion)
	}
}

type recordingWorkflowIdempotency struct {
	begin         idempotency.BeginResult
	beginErr      error
	replay        idempotency.Record
	replayErr     error
	completion    idempotency.StoredResponseCompletion
	completionErr error
	loadCalls     int
}

func (dependency *recordingWorkflowIdempotency) BeginTx(
	context.Context,
	db.Tx,
	idempotency.Record,
) (idempotency.BeginResult, error) {
	return dependency.begin, dependency.beginErr
}

func (dependency *recordingWorkflowIdempotency) LoadStoredReplayTx(
	context.Context,
	db.Tx,
	string,
	string,
	string,
	string,
) (idempotency.Record, error) {
	dependency.loadCalls++
	return dependency.replay, dependency.replayErr
}

func (dependency *recordingWorkflowIdempotency) CompleteStoredResponseTx(
	_ context.Context,
	_ db.Tx,
	completion idempotency.StoredResponseCompletion,
) error {
	dependency.completion = completion
	return dependency.completionErr
}

func validHash() string {
	return "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

func testWorkflowIdempotencyRecord(
	scope Scope,
	idempotencyScope string,
	key string,
	requestHash string,
) idempotency.Record {
	return idempotency.Record{
		TenantID:     scope.TenantID,
		Scope:        idempotencyScope,
		Key:          key,
		RequestHash:  requestHash,
		ResourceType: "catalog_import_run",
		ResourceID:   "44444444-4444-4444-8444-444444444444",
		ActorType:    "tenant_member",
		ActorID:      scope.ActorID,
		RequestID:    "77777777-7777-4777-8777-777777777777",
		ExpiresAt:    time.Now().UTC().Add(time.Hour),
	}
}

func validScope() Scope {
	return Scope{
		TenantID:  "11111111-1111-4111-8111-111111111111",
		StoreID:   "22222222-2222-4222-8222-222222222222",
		OutletID:  "33333333-3333-4333-8333-333333333333",
		RequestID: "request-1",
		ActorID:   "actor-1",
	}
}

func validScopeWithoutCapabilities() Scope {
	return validScope()
}

type allowingRouteAuthorizer struct{}

func (allowingRouteAuthorizer) LookupTenantCapability(
	context.Context,
	authstepup.ActorBinding,
	string,
	string,
) (authstepup.AuthorizationDecision, error) {
	return authstepup.AuthorizationDecision{Allowed: true}, nil
}

type recordingTenantCapabilityAuthorizer struct {
	actor      authstepup.ActorBinding
	tenantID   string
	capability string
}

func (authorizer *recordingTenantCapabilityAuthorizer) LookupTenantCapability(
	_ context.Context,
	actor authstepup.ActorBinding,
	tenantID string,
	capability string,
) (authstepup.AuthorizationDecision, error) {
	authorizer.actor = actor
	authorizer.tenantID = tenantID
	authorizer.capability = capability
	return authstepup.AuthorizationDecision{Allowed: false}, nil
}

func validCreateCommand() CreateCommand {
	return CreateCommand{
		ImportRunID:       "44444444-4444-4444-8444-444444444444",
		ParseRunID:        "55555555-5555-4555-8555-555555555555",
		ParseRunVersion:   1,
		StockMutationMode: StockMutationModeCatalogOnly,
		IdempotencyKey:    "create-1",
	}
}

func assertProblemCode(t *testing.T, err error, want ProblemCode) {
	t.Helper()
	var problem Problem
	if !errors.As(err, &problem) {
		t.Fatalf("expected Problem, got %v", err)
	}
	if problem.Code() != want {
		t.Fatalf("problem code = %q, want %q", problem.Code(), want)
	}
}
