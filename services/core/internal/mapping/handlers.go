package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/pagination"
)

const mappingHandlerBodyLimit = int64(8 * 1024)

type MappingHandlerRequest struct {
	Context        RequestContext
	Actor          authz.Actor
	AuthContext    authstepup.AuthContext
	ActorTenantIDs []string
}

type MappingRequestResolver func(*http.Request) (MappingHandlerRequest, error)

type RunHandlerService interface {
	Create(context.Context, CreateRunCommand) (CreateRunResult, error)
}

type ReadHandlerService interface {
	Run(context.Context, RequestContext, string) (MappingRun, error)
	Suggestions(context.Context, SuggestionListQuery) (SuggestionListResult, error)
}

type ReviewHandlerService interface {
	Decide(context.Context, DecisionCommand) (DecisionResult, error)
}

type ProfileHandlerService interface {
	Create(context.Context, CreateProfileCommand) (ProfileMutationResult, error)
	Activate(context.Context, ActivateProfileCommand) (ProfileMutationResult, error)
	Revoke(context.Context, RevokeProfileCommand) (ProfileMutationResult, error)
	Read(context.Context, ProfileQuery) (MappingProfile, error)
	Active(context.Context, ActiveProfileQuery) (MappingProfile, error)
}

type HTTPHandlerConfig struct {
	Runs           RunHandlerService
	Reads          ReadHandlerService
	Reviews        ReviewHandlerService
	Profiles       ProfileHandlerService
	ProfileGuard   *authstepup.ProtectedRouteGuard
	ResolveRequest MappingRequestResolver
	Now            func() time.Time
}

type HTTPHandlers struct {
	config HTTPHandlerConfig
}

func NewHTTPHandlers(config HTTPHandlerConfig) *HTTPHandlers {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &HTTPHandlers{config: config}
}

type mappingCreateRunBody struct {
	ParseRunID string  `json:"parse_run_id"`
	Mode       RunMode `json:"mode"`
}

type mappingDecisionBody struct {
	Decision        Decision `json:"decision"`
	EditedValue     string   `json:"edited_value,omitempty"`
	ExpectedVersion int64    `json:"expected_version"`
}

type mappingExpectedVersionBody struct {
	ExpectedVersion int64 `json:"expected_version"`
}

type mappingProfileCreateBody struct {
	MappingRunID string `json:"mapping_run_id"`
}

func (handlers *HTTPHandlers) CreateRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingRunCreate)
	if !ok {
		return
	}
	var body mappingCreateRunBody
	if handlers.config.Runs == nil {
		writeMappingProblem(w, request.Context.RequestID, "system.dependency_unready")
		return
	}
	if !decodeMappingBody(w, request.Context.RequestID, r, &body) {
		return
	}
	if !canonicalMappingUUID(body.ParseRunID) || !body.Mode.valid() {
		writeMappingProblem(w, request.Context.RequestID, "request.validation_failed")
		return
	}
	key, ok := mappingIdempotencyKey(w, request.Context.RequestID, r)
	if !ok {
		return
	}
	result, err := handlers.config.Runs.Create(r.Context(), CreateRunCommand{
		Context: request.Context, ParseRunID: body.ParseRunID,
		IdempotencyKey: key, Mode: body.Mode,
	})
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	if result.Replayed {
		mappingReplayHeaders(w)
	}
	writeMappingJSON(w, http.StatusCreated, mappingEnvelope[mappingRunView]{
		Data: safeRunView(result.Run), Meta: handlers.meta(request.Context.RequestID),
	})
}

func (handlers *HTTPHandlers) ReadRun(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingRunRead)
	if !ok {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "mapping_run_id"))
	if handlers.config.Reads == nil || !canonicalMappingUUID(runID) {
		writeMappingProblem(w, request.Context.RequestID, mappingDependencyOrValidation(handlers.config.Reads == nil))
		return
	}
	result, err := handlers.config.Reads.Run(r.Context(), request.Context, runID)
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingRunView]{
		Data: safeRunView(result), Meta: handlers.meta(request.Context.RequestID),
	})
}

func (handlers *HTTPHandlers) InternalWorkerRun(w http.ResponseWriter, r *http.Request) {
	handlers.ReadRun(w, r)
}

func (handlers *HTTPHandlers) ListSuggestions(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingRunRead)
	if !ok {
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "mapping_run_id"))
	limit, err := mappingListLimit(r.URL.Query().Get("limit"))
	if handlers.config.Reads == nil || !canonicalMappingUUID(runID) || err != nil {
		writeMappingProblem(w, request.Context.RequestID, mappingDependencyOrValidation(handlers.config.Reads == nil))
		return
	}
	result, err := handlers.config.Reads.Suggestions(r.Context(), SuggestionListQuery{
		Context: request.Context, MappingRunID: runID,
		Cursor: strings.TrimSpace(r.URL.Query().Get("cursor")), Limit: limit,
	})
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	items := make([]mappingSuggestionView, 0, len(result.Suggestions))
	for _, suggestion := range result.Suggestions {
		items = append(items, safeSuggestionView(suggestion))
	}
	writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingSuggestionPage]{
		Data: mappingSuggestionPage{
			RunVersion: result.RunVersion, Suggestions: items,
			Page: api.PageMetadata{
				NextCursor: result.NextCursor, Limit: limit,
				HasMore: result.NextCursor != "",
				Sort:    "source_kind,source_column_index,staged_row_id,suggestion_id",
			},
		},
		Meta: handlers.meta(request.Context.RequestID),
	})
}

func (handlers *HTTPHandlers) DecideSuggestion(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingSuggestionReview)
	if !ok {
		return
	}
	var body mappingDecisionBody
	suggestionID := strings.TrimSpace(chi.URLParam(r, "suggestion_id"))
	if handlers.config.Reviews == nil {
		writeMappingProblem(w, request.Context.RequestID, "system.dependency_unready")
		return
	}
	if !decodeMappingBody(w, request.Context.RequestID, r, &body) {
		return
	}
	if !canonicalMappingUUID(suggestionID) || body.ExpectedVersion < 1 {
		writeMappingProblem(w, request.Context.RequestID, "request.validation_failed")
		return
	}
	key, ok := mappingIdempotencyKey(w, request.Context.RequestID, r)
	if !ok {
		return
	}
	result, err := handlers.config.Reviews.Decide(r.Context(), DecisionCommand{
		Context: request.Context, SuggestionID: suggestionID,
		ExpectedVersion: body.ExpectedVersion, IdempotencyKey: key,
		Decision: body.Decision, EditedValue: body.EditedValue,
	})
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	if result.Replayed {
		mappingReplayHeaders(w)
	}
	writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingSuggestionView]{
		Data: safeSuggestionView(result.Suggestion),
		Meta: handlers.meta(request.Context.RequestID),
	})
}

func (handlers *HTTPHandlers) CreateProfile(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingProfileCreate)
	if !ok {
		return
	}
	mappingRunID := strings.TrimSpace(chi.URLParam(r, "mapping_run_id"))
	var body mappingProfileCreateBody
	if handlers.config.Profiles == nil {
		writeMappingProblem(w, request.Context.RequestID, "system.dependency_unready")
		return
	}
	if !decodeMappingBody(w, request.Context.RequestID, r, &body) {
		return
	}
	if !canonicalMappingUUID(mappingRunID) ||
		(body.MappingRunID != "" && body.MappingRunID != mappingRunID) {
		writeMappingProblem(w, request.Context.RequestID, "request.validation_failed")
		return
	}
	key, ok := mappingIdempotencyKey(w, request.Context.RequestID, r)
	if !ok {
		return
	}
	result, err := handlers.config.Profiles.Create(r.Context(), CreateProfileCommand{
		Context: request.Context, MappingRunID: mappingRunID, IdempotencyKey: key,
	})
	handlers.writeProfileMutation(w, request.Context.RequestID, http.StatusCreated, result, err)
}

func (handlers *HTTPHandlers) ActivateProfile(w http.ResponseWriter, r *http.Request) {
	handlers.profileProtectedMutation(w, r, authz.CapabilityMappingProfileActivate, true)
}

func (handlers *HTTPHandlers) RevokeProfile(w http.ResponseWriter, r *http.Request) {
	handlers.profileProtectedMutation(w, r, authz.CapabilityMappingProfileRevoke, false)
}

func (handlers *HTTPHandlers) profileProtectedMutation(
	w http.ResponseWriter,
	r *http.Request,
	capability string,
	activate bool,
) {
	request, ok := handlers.authorized(w, r, capability)
	if !ok {
		return
	}
	var body mappingExpectedVersionBody
	profileID := strings.TrimSpace(chi.URLParam(r, "mapping_profile_id"))
	if handlers.config.Profiles == nil {
		writeMappingProblem(w, request.Context.RequestID, "system.dependency_unready")
		return
	}
	if !decodeMappingBody(w, request.Context.RequestID, r, &body) {
		return
	}
	if !canonicalMappingUUID(profileID) || body.ExpectedVersion < 1 {
		writeMappingProblem(w, request.Context.RequestID, "request.validation_failed")
		return
	}
	action := authstepup.StepUpActionMappingProfileRevoke
	routePattern := "/v1/mapping/profiles/{mapping_profile_id}/revoke"
	if activate {
		action = authstepup.StepUpActionMappingProfileActivate
		routePattern = "/v1/mapping/profiles/{mapping_profile_id}/activate"
	}
	expectedVersion := uint64(body.ExpectedVersion)
	if handlers.config.ProfileGuard == nil ||
		request.AuthContext.ActorID != request.Context.ActorID ||
		request.AuthContext.ActorType != authstepup.ActorTypeTenantMember ||
		request.AuthContext.TenantID != request.Context.Scope.TenantID ||
		!slices.Contains(request.ActorTenantIDs, request.Context.Scope.TenantID) {
		writeMappingProblem(w, request.Context.RequestID, "auth.step_up_proof_invalid")
		return
	}
	authorization, decision, err := handlers.config.ProfileGuard.AuthorizeProtectedResourceRoute(
		contextWithMappingProfileTargetScope(r.Context(), request.Context.Scope),
		authstepup.ProtectedRouteGuardRequest{
			AuthContext: request.AuthContext,
			RouteMethod: http.MethodPost, RoutePattern: routePattern,
			ActionKey: action, Capability: capability,
			TargetType: mappingProfileTargetType, TargetID: profileID,
			ExpectedVersion: &expectedVersion,
			ActorTenantIDs:  append([]string(nil), request.ActorTenantIDs...),
			StepUpToken:     strings.TrimSpace(r.Header.Get(authstepup.StepUpTokenHeader)),
			RequestID:       request.Context.RequestID,
		},
	)
	if err != nil || !decision.Allowed {
		code := decision.Code
		if code == "" {
			code = "auth.step_up_fresh_proof_unavailable"
		}
		writeMappingProblem(w, request.Context.RequestID, code)
		return
	}
	key, ok := mappingIdempotencyKey(w, request.Context.RequestID, r)
	if !ok {
		return
	}
	command := ActivateProfileCommand{
		Context: request.Context, ProfileID: profileID,
		ExpectedVersion: body.ExpectedVersion, IdempotencyKey: key,
		Authorization: authorization,
	}
	var result ProfileMutationResult
	err = nil
	if activate {
		result, err = handlers.config.Profiles.Activate(r.Context(), command)
	} else {
		result, err = handlers.config.Profiles.Revoke(r.Context(), command)
	}
	handlers.writeProfileMutation(w, request.Context.RequestID, http.StatusOK, result, err)
}

func (handlers *HTTPHandlers) ReadActiveProfile(w http.ResponseWriter, r *http.Request) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingProfileRead)
	if !ok {
		return
	}
	kind := importparser.ImportKind(strings.TrimSpace(r.URL.Query().Get("import_kind")))
	if handlers.config.Profiles == nil {
		writeMappingProblem(w, request.Context.RequestID, "system.dependency_unready")
		return
	}
	if _, err := RequirementsFor(kind); err != nil {
		writeMappingProblem(w, request.Context.RequestID, "request.validation_failed")
		return
	}
	result, err := handlers.config.Profiles.Active(r.Context(), ActiveProfileQuery{
		Context: request.Context, ImportKind: kind,
	})
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingProfileView]{
		Data: safeProfileView(result), Meta: handlers.meta(request.Context.RequestID),
	})
}

func (handlers *HTTPHandlers) InternalProfile(w http.ResponseWriter, r *http.Request) {
	handlers.readProfile(w, r, false)
}

// ReadProfile is the public bearer read seam. It intentionally shares the
// existing tenant-scoped active-profile service with the internal reader while
// keeping authentication and capability checks ahead of any profile lookup.
// No profile guard is consulted: this safe read remains available during an
// emergency stop.
func (handlers *HTTPHandlers) ReadProfile(w http.ResponseWriter, r *http.Request) {
	handlers.readProfile(w, r, true)
}

func (handlers *HTTPHandlers) readProfile(w http.ResponseWriter, r *http.Request, public bool) {
	request, ok := handlers.authorized(w, r, authz.CapabilityMappingProfileRead)
	if !ok {
		return
	}
	profileID := strings.TrimSpace(chi.URLParam(r, "mapping_profile_id"))
	if handlers.config.Profiles == nil || !canonicalMappingUUID(profileID) {
		writeMappingProblem(w, request.Context.RequestID, mappingDependencyOrValidation(handlers.config.Profiles == nil))
		return
	}
	result, err := handlers.config.Profiles.Read(r.Context(), ProfileQuery{
		Context: request.Context, ProfileID: profileID,
	})
	if err != nil {
		writeMappingError(w, request.Context.RequestID, err)
		return
	}
	profile := safeProfileView(result)
	if public {
		writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingProfileMutationView]{
			Data: mappingProfileMutationView{Profile: profile}, Meta: handlers.meta(request.Context.RequestID),
		})
		return
	}
	writeMappingJSON(w, http.StatusOK, mappingEnvelope[mappingProfileView]{Data: profile, Meta: handlers.meta(request.Context.RequestID)})
}

func (handlers *HTTPHandlers) authorized(
	w http.ResponseWriter,
	r *http.Request,
	capability string,
) (MappingHandlerRequest, bool) {
	requestID := ""
	if r != nil {
		requestID = strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
	}
	if handlers == nil || handlers.config.ResolveRequest == nil {
		writeMappingProblem(w, requestID, "system.dependency_unready")
		return MappingHandlerRequest{}, false
	}
	request, err := handlers.config.ResolveRequest(r)
	if err != nil || !request.Context.valid() ||
		request.Actor.ID != request.Context.ActorID ||
		!request.Actor.HasTenantMembership(request.Context.Scope.TenantID) {
		writeMappingProblem(w, requestID, "object.not_found")
		return MappingHandlerRequest{}, false
	}
	if err := authz.RequireCapability(request.Actor, capability); err != nil {
		writeMappingProblem(w, request.Context.RequestID, "auth.capability_denied")
		return MappingHandlerRequest{}, false
	}
	return request, true
}

func (handlers *HTTPHandlers) writeProfileMutation(
	w http.ResponseWriter,
	requestID string,
	status int,
	result ProfileMutationResult,
	err error,
) {
	if err != nil {
		writeMappingError(w, requestID, err)
		return
	}
	if result.Replayed {
		mappingReplayHeaders(w)
	}
	profile := safeProfileView(result.Profile)
	var restored *mappingProfileView
	if result.Restored != nil {
		value := safeProfileView(*result.Restored)
		restored = &value
	}
	writeMappingJSON(w, status, mappingEnvelope[mappingProfileMutationView]{
		Data: mappingProfileMutationView{Profile: profile, Restored: restored},
		Meta: handlers.meta(requestID),
	})
}

type mappingEnvelope[T any] struct {
	Data T                `json:"data"`
	Meta api.ResponseMeta `json:"meta"`
}

type mappingSuggestionView struct {
	SuggestionID       string         `json:"suggestion_id"`
	MappingRunID       string         `json:"mapping_run_id"`
	Type               SuggestionType `json:"suggestion_type"`
	SourceRef          string         `json:"source_ref"`
	TargetField        TargetField    `json:"target_field,omitempty"`
	SuggestedValue     string         `json:"suggested_value,omitempty"`
	Confidence         int            `json:"confidence"`
	ReasonCode         ReasonCode     `json:"reason_code"`
	ProviderKey        ProviderKey    `json:"provider_key"`
	ProviderResultHash string         `json:"provider_result_hash,omitempty"`
	ReviewState        ReviewState    `json:"review_state"`
	Version            int64          `json:"version"`
}

type mappingRunView struct {
	MappingRunID    string                  `json:"mapping_run_id"`
	ParseRunID      string                  `json:"parse_run_id"`
	ImportKind      importparser.ImportKind `json:"import_kind"`
	ProviderKey     ProviderKey             `json:"provider_key"`
	ProviderOutcome ProviderOutcome         `json:"provider_outcome"`
	State           RunState                `json:"state"`
	StateVersion    int64                   `json:"state_version"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
}

type mappingProfileView struct {
	MappingProfileID string                  `json:"mapping_profile_id"`
	ParseRunID       string                  `json:"parse_run_id"`
	ImportKind       importparser.ImportKind `json:"import_kind"`
	ProfileVersion   int64                   `json:"profile_version"`
	FieldMap         map[TargetField]string  `json:"field_map"`
	CreatedFromRunID string                  `json:"created_from_run_id"`
	State            ProfileState            `json:"state"`
	StateVersion     int64                   `json:"state_version"`
	CreatedAt        time.Time               `json:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at"`
}

type mappingSuggestionPage struct {
	RunVersion  int64                   `json:"run_version"`
	Suggestions []mappingSuggestionView `json:"suggestions"`
	Page        api.PageMetadata        `json:"page"`
}

type mappingProfileMutationView struct {
	Profile  mappingProfileView  `json:"profile"`
	Restored *mappingProfileView `json:"restored_profile,omitempty"`
}

func safeRunView(value MappingRun) mappingRunView {
	return mappingRunView{
		MappingRunID: value.MappingRunID, ParseRunID: value.ParseRunID,
		ImportKind: value.ImportKind, ProviderKey: value.ProviderKey,
		ProviderOutcome: value.ProviderOutcome, State: value.State,
		StateVersion: value.StateVersion, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}
}

func safeProfileView(value MappingProfile) mappingProfileView {
	fieldMap := make(map[TargetField]string, len(value.FieldMap))
	for target, source := range value.FieldMap {
		fieldMap[target] = source
	}
	return mappingProfileView{
		MappingProfileID: value.MappingProfileID, ParseRunID: value.ParseRunID,
		ImportKind: value.ImportKind, ProfileVersion: value.ProfileVersion,
		FieldMap: fieldMap, CreatedFromRunID: value.CreatedFromRunID,
		State: value.State, StateVersion: value.StateVersion,
		CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt,
	}
}

func safeSuggestionView(value StoredSuggestion) mappingSuggestionView {
	return mappingSuggestionView{
		SuggestionID: value.SuggestionID, MappingRunID: value.MappingRunID,
		Type: value.Suggestion.Type, SourceRef: value.Suggestion.SourceRef,
		TargetField: value.Suggestion.Target, SuggestedValue: value.Suggestion.SuggestedValue,
		Confidence: value.Suggestion.Confidence, ReasonCode: value.Suggestion.ReasonCode,
		ProviderKey: value.ProviderKey, ProviderResultHash: value.ProviderResultHash,
		ReviewState: value.ReviewState, Version: value.Version,
	}
}

func decodeMappingBody(w http.ResponseWriter, requestID string, r *http.Request, target any) bool {
	if r == nil || r.Body == nil {
		writeMappingProblem(w, requestID, "request.validation_failed")
		return false
	}
	reader := io.LimitReader(r.Body, mappingHandlerBodyLimit+1)
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeMappingProblem(w, requestID, "request.validation_failed")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeMappingProblem(w, requestID, "request.validation_failed")
		return false
	}
	return true
}

func mappingIdempotencyKey(w http.ResponseWriter, requestID string, r *http.Request) (string, bool) {
	key := strings.TrimSpace(r.Header.Get(idempotency.Header))
	if !validOpaqueMappingKey(key) {
		writeMappingProblem(w, requestID, "idempotency.key_missing")
		return "", false
	}
	return key, true
}

func mappingListLimit(value string) (int, error) {
	if strings.TrimSpace(value) == "" {
		return MappingSuggestionDefaultPageSize, nil
	}
	limit, err := strconv.Atoi(value)
	if err != nil || limit < 1 || limit > MappingSuggestionMaxPageSize {
		return 0, pagination.ErrCursorInvalid
	}
	return limit, nil
}

func mappingDependencyOrValidation(dependencyMissing bool) string {
	if dependencyMissing {
		return "system.dependency_unready"
	}
	return "request.validation_failed"
}

func mappingReplayHeaders(w http.ResponseWriter) {
	w.Header().Set("Idempotency-Replayed", "true")
	w.Header().Set("X-Zapna-Idempotency-Replayed", "true")
}

func writeMappingError(w http.ResponseWriter, requestID string, err error) {
	code := "system.dependency_unready"
	switch {
	case errors.Is(err, ErrMappingRequest),
		errors.Is(err, ErrInvalidSuggestion),
		errors.Is(err, ErrInvalidImportKind),
		errors.Is(err, pagination.ErrCursorInvalid):
		code = "request.validation_failed"
	case errors.Is(err, ErrMappingAuthorization):
		code = "auth.capability_denied"
	case errors.Is(err, ErrMappingNotFound):
		code = "object.not_found"
	case errors.Is(err, ErrMappingIdempotencyConflict):
		code = "idempotency.key_reuse"
	case errors.Is(err, ErrMappingInProgress):
		code = "idempotency.in_progress"
	case errors.Is(err, ErrMappingStaleVersion):
		code = "mapping.stale_version"
	case errors.Is(err, ErrMappingApprovalRequired):
		code = "mapping.approval_required"
	case errors.Is(err, ErrRequiredFieldMissing):
		code = "mapping.required_field_missing"
	case errors.Is(err, ErrMappingProviderDisabled):
		code = "mapping.provider_disabled"
	case errors.Is(err, ErrMappingSuggestionsDisabled),
		errors.Is(err, ErrMappingEmergencyStop):
		code = "mapping.feature_disabled"
	case errors.Is(err, ErrMappingConfiguration):
		code = "system.internal"
	}
	writeMappingProblem(w, requestID, code)
}

func writeMappingProblem(w http.ResponseWriter, requestID, code string) {
	var problem api.Problem
	if code == "request.validation_failed" {
		problem = api.NewValidationProblem(requestID, api.ValidationDiagnostic{})
	} else {
		problem = api.NewProblem(code, requestID, nil, nil)
	}
	if code == "mapping.provider_disabled" {
		problem = api.Problem{
			Type:  "https://api.zapna.invalid/problems/mapping.provider_disabled",
			Title: "Mapping provider disabled", Status: http.StatusServiceUnavailable,
			Code: code, Detail: "The mapping provider is not enabled.",
			RequestID: requestID, Fields: []api.ProblemField{}, Meta: map[string]any{},
		}
	}
	w.Header().Set("Content-Type", api.ProblemContentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func writeMappingJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (handlers *HTTPHandlers) meta(requestID string) api.ResponseMeta {
	return api.ResponseMeta{
		RequestID: requestID, ServedAt: handlers.config.Now().UTC().Format(time.RFC3339Nano),
		APIVersion: "v1", SchemaVersion: "1.0.0",
	}
}
