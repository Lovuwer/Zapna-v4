package mapping

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/importparser"
)

func TestMappingHandlerAuthorizationAndMalformedInputPrecedeServiceWork(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = nil
	request := httptest.NewRequest(http.MethodPost, "/v1/mapping/suggestions/wrong/decision", bytes.NewBufferString(`{"decision":"accept","expected_version":1}`))
	request.Header.Set("Idempotency-Key", "handler-decision-0001")
	request = withMappingURLParam(request, "suggestion_id", "wrong")
	response := httptest.NewRecorder()
	fixture.handlers.DecideSuggestion(response, request)
	if response.Code != http.StatusForbidden || fixture.review.calls != 0 {
		t.Fatalf("authorization response=%d calls=%d body=%s", response.Code, fixture.review.calls, response.Body.String())
	}

	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingSuggestionReview}
	request = httptest.NewRequest(http.MethodPost, "/v1/mapping/suggestions/wrong/decision", bytes.NewBufferString(`{"decision":"accept","expected_version":1,"unknown":true}`))
	request.Header.Set("Idempotency-Key", "handler-decision-0002")
	request = withMappingURLParam(request, "suggestion_id", "wrong")
	response = httptest.NewRecorder()
	fixture.handlers.DecideSuggestion(response, request)
	if response.Code != http.StatusBadRequest || fixture.review.calls != 0 {
		t.Fatalf("malformed response=%d calls=%d body=%s", response.Code, fixture.review.calls, response.Body.String())
	}
}

func TestMappingHandlerDecisionUsesExactIdempotencyAndCAS(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingSuggestionReview}
	suggestionID := uuid.NewString()
	request := httptest.NewRequest(http.MethodPost, "/v1/mapping/suggestions/"+suggestionID+"/decision", bytes.NewBufferString(`{"decision":"edit","edited_value":"100 g","expected_version":4}`))
	request.Header.Set("Idempotency-Key", "handler-decision-0003")
	request = withMappingURLParam(request, "suggestion_id", suggestionID)
	response := httptest.NewRecorder()
	fixture.handlers.DecideSuggestion(response, request)
	if response.Code != http.StatusOK || fixture.review.calls != 1 ||
		fixture.review.command.IdempotencyKey != "handler-decision-0003" ||
		fixture.review.command.ExpectedVersion != 4 ||
		fixture.review.command.EditedValue != "100 g" {
		t.Fatalf("decision response=%d command=%#v body=%s", response.Code, fixture.review.command, response.Body.String())
	}
}

func TestMappingHandlerProviderDisabledUsesExactProblemCode(t *testing.T) {
	response := httptest.NewRecorder()
	writeMappingError(response, "mapping-provider-disabled-request", ErrMappingProviderDisabled)
	if response.Code != http.StatusServiceUnavailable ||
		!bytes.Contains(response.Body.Bytes(), []byte(`"code":"mapping.provider_disabled"`)) ||
		bytes.Contains(response.Body.Bytes(), []byte(`"code":"mapping.feature_disabled"`)) {
		t.Fatalf("provider-disabled response=%d body=%s", response.Code, response.Body.String())
	}
}

func TestMappingHandlerSuggestionListBoundsCursorAndReturnsSafeFields(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingRunRead}
	runID := uuid.NewString()
	fixture.read.list = SuggestionListResult{
		RunVersion: 3,
		Suggestions: []StoredSuggestion{{
			SuggestionID: uuid.NewString(), MappingRunID: runID,
			ProviderKey: ProviderFake, ProviderResultHash: mappingDigest("provider", []byte("safe")),
			Suggestion: Suggestion{
				Type: SuggestionTypeColumnMapping, SourceRef: "column:1",
				Target: TargetDisplayName, Confidence: 88, ReasonCode: ReasonProviderHeaderMatch,
			},
			ReviewState: ReviewStateSuggested, Version: 1,
		}},
		NextCursor: "opaque.cursor",
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/mapping/runs/"+runID+"/suggestions?limit=25&cursor=incoming", nil)
	request = withMappingURLParam(request, "mapping_run_id", runID)
	response := httptest.NewRecorder()
	fixture.handlers.ListSuggestions(response, request)
	if response.Code != http.StatusOK || fixture.read.query.Limit != 25 ||
		fixture.read.query.Cursor != "incoming" {
		t.Fatalf("list response=%d query=%#v body=%s", response.Code, fixture.read.query, response.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	encoded := response.Body.String()
	for _, forbidden := range []string{"raw_prompt", "raw_response", "sample_values", "signed_url", "object_key"} {
		if bytes.Contains([]byte(encoded), []byte(forbidden)) {
			t.Fatalf("unsafe field %q in %s", forbidden, encoded)
		}
	}
}

func TestMappingHandlerActivationDelegatesOnlyAfterExactCapability(t *testing.T) {
	fixture := newMappingHandlerFixture()
	profileID := uuid.NewString()
	newRequest := func() *http.Request {
		request := httptest.NewRequest(http.MethodPost, "/v1/mapping/profiles/"+profileID+"/activate", bytes.NewBufferString(`{"expected_version":2}`))
		request.Header.Set("Idempotency-Key", "handler-activate-0001")
		return withMappingURLParam(request, "mapping_profile_id", profileID)
	}

	response := httptest.NewRecorder()
	fixture.handlers.ActivateProfile(response, newRequest())
	if response.Code != http.StatusForbidden || fixture.profile.activateCalls != 0 {
		t.Fatalf("denied activate response=%d calls=%d", response.Code, fixture.profile.activateCalls)
	}

	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingProfileActivate}
	harness := newMappingProfileAuthorizationHarness(t, fixture.request.Context, profileID, 2, true)
	fixture.handlers.config.ProfileGuard = harness.guard
	fixture.request.AuthContext = harness.request.AuthContext
	fixture.request.ActorTenantIDs = []string{fixture.request.Context.Scope.TenantID}
	request := newRequest()
	request.Header.Set(authstepup.StepUpTokenHeader, harness.request.StepUpToken)
	response = httptest.NewRecorder()
	fixture.handlers.ActivateProfile(response, request)
	if response.Code != http.StatusOK || fixture.profile.activateCalls != 1 ||
		fixture.profile.activate.ProfileID != profileID ||
		fixture.profile.activate.ExpectedVersion != 2 {
		t.Fatalf("activate response=%d command=%#v body=%s", response.Code, fixture.profile.activate, response.Body.String())
	}
	if _, sealed := fixture.profile.activate.Authorization.Snapshot(); !sealed {
		t.Fatal("handler did not pass guard-issued sealed profile authorization")
	}
}

func TestMappingHandlerCreateProfileBindsPathRunBeforeServiceAndIdempotency(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingProfileCreate}
	pathRunID := uuid.NewString()
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/mapping/runs/"+pathRunID+"/profiles",
		bytes.NewBufferString(`{"mapping_run_id":"`+uuid.NewString()+`"}`),
	)
	request.Header.Set("Idempotency-Key", "handler-profile-create-0001")
	request = withMappingURLParam(request, "mapping_run_id", pathRunID)
	response := httptest.NewRecorder()
	fixture.handlers.CreateProfile(response, request)
	if response.Code != http.StatusBadRequest || fixture.profile.createCalls != 0 {
		t.Fatalf("mismatched path/body response=%d createCalls=%d body=%s", response.Code, fixture.profile.createCalls, response.Body.String())
	}

	request = httptest.NewRequest(
		http.MethodPost,
		"/v1/mapping/runs/"+pathRunID+"/profiles",
		bytes.NewBufferString(`{"mapping_run_id":"`+pathRunID+`"}`),
	)
	request.Header.Set("Idempotency-Key", "handler-profile-create-0002")
	request = withMappingURLParam(request, "mapping_run_id", pathRunID)
	response = httptest.NewRecorder()
	fixture.handlers.CreateProfile(response, request)
	if response.Code != http.StatusCreated || fixture.profile.createCalls != 1 ||
		fixture.profile.create.MappingRunID != pathRunID {
		t.Fatalf("path-bound profile response=%d createCalls=%d command=%#v body=%s", response.Code, fixture.profile.createCalls, fixture.profile.create, response.Body.String())
	}
}

func TestMappingConfigInternalProfileReadsExactPathIDNotQueryKind(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingProfileRead}
	profileID := uuid.NewString()
	fixture.profile.profileResult = MappingProfile{
		Scope: fixture.request.Context.Scope, MappingProfileID: profileID,
		State: ProfileStateActive,
	}
	request := httptest.NewRequest(
		http.MethodGet,
		"/v1/internal/mapping/profiles/"+profileID+"?import_kind=stock_sheet",
		nil,
	)
	request = withMappingURLParam(request, "mapping_profile_id", profileID)
	response := httptest.NewRecorder()
	fixture.handlers.InternalProfile(response, request)
	if response.Code != http.StatusOK ||
		fixture.profile.profileQuery.ProfileID != profileID ||
		fixture.profile.activeCalls != 0 {
		t.Fatalf("internal profile response=%d query=%#v activeCalls=%d body=%s",
			response.Code, fixture.profile.profileQuery, fixture.profile.activeCalls,
			response.Body.String(),
		)
	}
}

func TestPublicMappingProfileReadAuthenticatesBeforeLookupAndUsesNoGuard(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingProfileRead}
	profileID := uuid.NewString()
	fixture.profile.profileResult = MappingProfile{
		Scope: fixture.request.Context.Scope, MappingProfileID: profileID,
		ParseRunID: uuid.NewString(), CreatedFromRunID: uuid.NewString(),
		ImportKind: importparser.ImportKindStockSheet, ProfileVersion: 1,
		FieldMap: map[TargetField]string{
			TargetDisplayName: "column:1", TargetSellingPricePaise: "column:2",
			TargetStockQuantity: "column:3",
		}, State: ProfileStateActive, StateVersion: 1,
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/mapping/profiles/"+profileID, nil)
	request = withMappingURLParam(request, "mapping_profile_id", profileID)
	response := httptest.NewRecorder()
	fixture.handlers.ReadProfile(response, request)
	if response.Code != http.StatusOK || fixture.profile.profileReadCalls != 1 ||
		fixture.profile.profileQuery.ProfileID != profileID {
		t.Fatalf("public profile read response=%d calls=%d query=%#v body=%s",
			response.Code, fixture.profile.profileReadCalls,
			fixture.profile.profileQuery, response.Body.String())
	}
	if fixture.handlers.config.ProfileGuard != nil {
		t.Fatal("public read unexpectedly requires a protected profile guard")
	}

	fixture.request.Actor.Capabilities = nil
	response = httptest.NewRecorder()
	fixture.handlers.ReadProfile(response, request)
	if response.Code != http.StatusForbidden || fixture.profile.profileReadCalls != 1 {
		t.Fatalf("unauthorized read response=%d calls=%d body=%s",
			response.Code, fixture.profile.profileReadCalls, response.Body.String())
	}
}

func TestPublicMappingProfileReadConcealsWrongScopeAndInactiveAbsence(t *testing.T) {
	fixture := newMappingHandlerFixture()
	fixture.request.Actor.Capabilities = []string{authz.CapabilityMappingProfileRead}
	profileID := uuid.NewString()
	request := httptest.NewRequest(http.MethodGet, "/v1/mapping/profiles/"+profileID, nil)
	request = withMappingURLParam(request, "mapping_profile_id", profileID)
	fixture.profile.profileReadErr = ErrMappingNotFound
	response := httptest.NewRecorder()
	fixture.handlers.ReadProfile(response, request)
	if response.Code != http.StatusNotFound || fixture.profile.profileReadCalls != 1 {
		t.Fatalf("concealed read response=%d calls=%d body=%s",
			response.Code, fixture.profile.profileReadCalls, response.Body.String())
	}
}

type mappingHandlerFixture struct {
	handlers *HTTPHandlers
	request  MappingHandlerRequest
	run      *runHandlerStub
	read     *readHandlerStub
	review   *reviewHandlerStub
	profile  *profileHandlerStub
}

func newMappingHandlerFixture() *mappingHandlerFixture {
	fixture := &mappingHandlerFixture{
		request: MappingHandlerRequest{
			Context: validMappingRequestContext(),
			Actor:   authz.Actor{ID: uuid.NewString(), TenantID: ""},
		},
		run:  &runHandlerStub{},
		read: &readHandlerStub{},
		review: &reviewHandlerStub{
			result: DecisionResult{Suggestion: StoredSuggestion{SuggestionID: uuid.NewString(), ReviewState: ReviewStateEdited, Version: 5}},
		},
		profile: &profileHandlerStub{
			result: ProfileMutationResult{Profile: MappingProfile{MappingProfileID: uuid.NewString(), State: ProfileStateActive}},
		},
	}
	fixture.request.Actor.ID = fixture.request.Context.ActorID
	fixture.request.Actor.TenantID = fixture.request.Context.Scope.TenantID
	fixture.handlers = NewHTTPHandlers(HTTPHandlerConfig{
		Runs: fixture.run, Reads: fixture.read, Reviews: fixture.review, Profiles: fixture.profile,
		ResolveRequest: func(*http.Request) (MappingHandlerRequest, error) { return fixture.request, nil },
	})
	return fixture
}

func withMappingURLParam(request *http.Request, key, value string) *http.Request {
	route := chi.NewRouteContext()
	route.URLParams.Add(key, value)
	return request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, route))
}

type runHandlerStub struct{}

func (*runHandlerStub) Create(context.Context, CreateRunCommand) (CreateRunResult, error) {
	return CreateRunResult{}, nil
}

type readHandlerStub struct {
	query SuggestionListQuery
	list  SuggestionListResult
}

func (*readHandlerStub) Run(context.Context, RequestContext, string) (MappingRun, error) {
	return MappingRun{}, nil
}

func (stub *readHandlerStub) Suggestions(_ context.Context, query SuggestionListQuery) (SuggestionListResult, error) {
	stub.query = query
	return stub.list, nil
}

type reviewHandlerStub struct {
	calls   int
	command DecisionCommand
	result  DecisionResult
}

func (stub *reviewHandlerStub) Decide(_ context.Context, command DecisionCommand) (DecisionResult, error) {
	stub.calls++
	stub.command = command
	return stub.result, nil
}

type profileHandlerStub struct {
	createCalls   int
	create        CreateProfileCommand
	activateCalls int
	activate      ActivateProfileCommand
	result        ProfileMutationResult
	profileQuery  ProfileQuery
	profileResult MappingProfile
	profileReadErr error
	profileReadCalls int
	activeCalls   int
}

func (stub *profileHandlerStub) Create(_ context.Context, command CreateProfileCommand) (ProfileMutationResult, error) {
	stub.createCalls++
	stub.create = command
	return stub.result, nil
}

func (stub *profileHandlerStub) Activate(_ context.Context, command ActivateProfileCommand) (ProfileMutationResult, error) {
	stub.activateCalls++
	stub.activate = command
	return stub.result, nil
}

func (stub *profileHandlerStub) Revoke(context.Context, RevokeProfileCommand) (ProfileMutationResult, error) {
	return stub.result, nil
}

func (stub *profileHandlerStub) Read(_ context.Context, query ProfileQuery) (MappingProfile, error) {
	stub.profileReadCalls++
	stub.profileQuery = query
	return stub.profileResult, stub.profileReadErr
}

func (stub *profileHandlerStub) Active(context.Context, ActiveProfileQuery) (MappingProfile, error) {
	stub.activeCalls++
	return MappingProfile{}, nil
}
