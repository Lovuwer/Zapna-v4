package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/importparser"
)

const (
	MappingProfileCreateIdempotencyScope   = "v2-035.mapping.profile.create.v1"
	MappingProfileActivateIdempotencyScope = "v2-035.mapping.profile.activate.v1"
	MappingProfileRevokeIdempotencyScope   = "v2-035.mapping.profile.revoke.v1"
	MappingProfileTargetType               = "mapping_profile"
	mappingProfileTargetType               = MappingProfileTargetType
)

var (
	ErrMappingApprovalRequired = errors.New("mapping.approval_required")
	ErrMappingAuthorization    = errors.New("mapping.authorization_denied")
)

type MappingProfile struct {
	Scope             Scope
	MappingProfileID  string
	ParseRunID        string
	ImportKind        importparser.ImportKind
	ProfileVersion    int64
	FieldMap          map[TargetField]string
	CreatedFromRunID  string
	ApprovedByActorID string
	State             ProfileState
	StateVersion      int64
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type CreateProfileCommand struct {
	Context        RequestContext
	MappingRunID   string
	IdempotencyKey string
}

type CreateProfilePersistenceRequest struct {
	Context        RequestContext
	MappingRunID   string
	ProfileID      string
	IdempotencyKey string
	RequestHash    string
	Now            time.Time
}

type ActivateProfileCommand struct {
	Context         RequestContext
	ProfileID       string
	ExpectedVersion int64
	IdempotencyKey  string
	Authorization   authstepup.ProtectedResourceRouteAuthorization
}

type RevokeProfileCommand = ActivateProfileCommand

type ProfileMutationRequest struct {
	Context                 RequestContext
	ProfileID               string
	ExpectedVersion         int64
	IdempotencyKey          string
	RequestHash             string
	ProtectedAction         string
	Capability              string
	AuthorizationDiff       map[string]any
	AuthorizationTargetHash string
	Now                     time.Time
}

type ProfileMutationResult struct {
	Profile  MappingProfile
	Restored *MappingProfile
	Replayed bool
}

type ActiveProfileQuery struct {
	Context    RequestContext
	ImportKind importparser.ImportKind
}

type ActiveProfilePersistenceQuery = ActiveProfileQuery

type ProfileQuery struct {
	Context   RequestContext
	ProfileID string
}

type ProfilePersistenceQuery = ProfileQuery

type ProfilePersistence interface {
	CreateProfile(context.Context, CreateProfilePersistenceRequest) (ProfileMutationResult, error)
	ActivateProfile(context.Context, ProfileMutationRequest) (ProfileMutationResult, error)
	RevokeProfile(context.Context, ProfileMutationRequest) (ProfileMutationResult, error)
	Profile(context.Context, ProfilePersistenceQuery) (MappingProfile, error)
	ActiveProfile(context.Context, ActiveProfilePersistenceQuery) (MappingProfile, error)
}

type ProfileServiceConfig struct {
	Store ProfilePersistence
	NewID func() string
	Now   func() time.Time
}

type ProfileService struct {
	config ProfileServiceConfig
}

func NewProfileService(config ProfileServiceConfig) *ProfileService {
	if config.NewID == nil {
		config.NewID = uuid.NewString
	}
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return &ProfileService{config: config}
}

func (service *ProfileService) Create(
	ctx context.Context,
	command CreateProfileCommand,
) (ProfileMutationResult, error) {
	if service == nil || service.config.Store == nil ||
		!command.Context.valid() ||
		!canonicalMappingUUID(command.MappingRunID) ||
		!validOpaqueMappingKey(command.IdempotencyKey) {
		return ProfileMutationResult{}, ErrMappingRequest
	}
	profileID := service.config.NewID()
	now := service.config.Now().UTC()
	if !canonicalMappingUUID(profileID) || now.IsZero() {
		return ProfileMutationResult{}, ErrMappingConfiguration
	}
	return service.config.Store.CreateProfile(ctx, CreateProfilePersistenceRequest{
		Context: command.Context, MappingRunID: command.MappingRunID,
		ProfileID: profileID, IdempotencyKey: command.IdempotencyKey,
		RequestHash: profileCreateRequestHash(command), Now: now,
	})
}

func (service *ProfileService) Activate(
	ctx context.Context,
	command ActivateProfileCommand,
) (ProfileMutationResult, error) {
	request, err := service.protectedMutation(
		command,
		authstepup.StepUpActionMappingProfileActivate,
		authz.CapabilityMappingProfileActivate,
	)
	if err != nil {
		return ProfileMutationResult{}, err
	}
	return service.config.Store.ActivateProfile(ctx, request)
}

func (service *ProfileService) Revoke(
	ctx context.Context,
	command RevokeProfileCommand,
) (ProfileMutationResult, error) {
	request, err := service.protectedMutation(
		command,
		authstepup.StepUpActionMappingProfileRevoke,
		authz.CapabilityMappingProfileRevoke,
	)
	if err != nil {
		return ProfileMutationResult{}, err
	}
	return service.config.Store.RevokeProfile(ctx, request)
}

func (service *ProfileService) Read(
	ctx context.Context,
	query ProfileQuery,
) (MappingProfile, error) {
	if service == nil || service.config.Store == nil ||
		!query.Context.valid() || !canonicalMappingUUID(query.ProfileID) {
		return MappingProfile{}, ErrMappingRequest
	}
	profile, err := service.config.Store.Profile(ctx, query)
	if err != nil {
		return MappingProfile{}, err
	}
	if profile.Scope != query.Context.Scope ||
		profile.MappingProfileID != query.ProfileID ||
		profile.State != ProfileStateActive {
		return MappingProfile{}, ErrMappingNotFound
	}
	return profile, nil
}

func (service *ProfileService) Active(
	ctx context.Context,
	query ActiveProfileQuery,
) (MappingProfile, error) {
	if service == nil || service.config.Store == nil || !query.Context.valid() {
		return MappingProfile{}, ErrMappingRequest
	}
	if _, err := RequirementsFor(query.ImportKind); err != nil {
		return MappingProfile{}, ErrMappingRequest
	}
	profile, err := service.config.Store.ActiveProfile(ctx, query)
	if err != nil {
		return MappingProfile{}, err
	}
	if profile.Scope != query.Context.Scope ||
		profile.ImportKind != query.ImportKind ||
		profile.State != ProfileStateActive {
		return MappingProfile{}, ErrMappingNotFound
	}
	return profile, nil
}

func (service *ProfileService) protectedMutation(
	command ActivateProfileCommand,
	action string,
	capability string,
) (ProfileMutationRequest, error) {
	if service == nil || service.config.Store == nil ||
		!command.Context.valid() ||
		!canonicalMappingUUID(command.ProfileID) ||
		command.ExpectedVersion < 1 ||
		!validOpaqueMappingKey(command.IdempotencyKey) {
		return ProfileMutationRequest{}, ErrMappingRequest
	}
	authorization, ok := command.Authorization.Snapshot()
	if !ok ||
		authorization.ActionKey != action ||
		authorization.Capability != capability ||
		authorization.ActorID != command.Context.ActorID ||
		authorization.ActorType != authstepup.ActorTypeTenantMember ||
		authorization.Scope.TenantID != command.Context.Scope.TenantID ||
		authorization.Scope.StoreID != command.Context.Scope.StoreID ||
		authorization.Scope.OutletID != command.Context.Scope.OutletID ||
		authorization.TargetType != mappingProfileTargetType ||
		authorization.TargetID != command.ProfileID ||
		authorization.TargetHash == "" ||
		authorization.ExpectedVersion != uint64(command.ExpectedVersion) {
		return ProfileMutationRequest{}, ErrMappingAuthorization
	}
	now := service.config.Now().UTC()
	if now.IsZero() {
		return ProfileMutationRequest{}, ErrMappingConfiguration
	}
	return ProfileMutationRequest{
		Context: command.Context, ProfileID: command.ProfileID,
		ExpectedVersion: command.ExpectedVersion,
		IdempotencyKey:  command.IdempotencyKey,
		RequestHash:     profileMutationRequestHash(command, action, authorization.TargetHash),
		ProtectedAction: action, Capability: capability,
		AuthorizationTargetHash: authorization.TargetHash,
		AuthorizationDiff: map[string]any{
			"authorization":    "sealed",
			"target_hash":      "verified",
			"expected_version": authorization.ExpectedVersion,
		},
		Now: now,
	}, nil
}

func BuildProfileFieldMap(
	kind importparser.ImportKind,
	suggestions []StoredSuggestion,
) (map[TargetField]string, error) {
	fields := make(map[TargetField]string)
	for _, suggestion := range suggestions {
		if suggestion.Suggestion.ImportKind != kind ||
			!suggestion.ReviewState.Valid() ||
			suggestion.ReviewState == ReviewStateSuggested ||
			suggestion.ReviewState == ReviewStateExpired ||
			!validMappingActorRef(suggestion.ReviewedByActorID) {
			return nil, ErrMappingApprovalRequired
		}
		if suggestion.ReviewState == ReviewStateRejected ||
			suggestion.Suggestion.Type != SuggestionTypeColumnMapping {
			continue
		}
		if err := ValidateSuggestion(suggestion.Suggestion); err != nil {
			return nil, err
		}
		target := suggestion.Suggestion.Target
		if _, duplicate := fields[target]; duplicate {
			return nil, ErrInvalidSuggestion
		}
		fields[target] = suggestion.Suggestion.SourceRef
	}
	targets := make([]TargetField, 0, len(fields))
	for target := range fields {
		targets = append(targets, target)
	}
	if err := ValidateProfile(kind, targets); err != nil {
		return nil, err
	}
	return fields, nil
}

func profileCreateRequestHash(command CreateProfileCommand) string {
	encoded, _ := json.Marshal(struct {
		TenantID     string `json:"tenant_id"`
		StoreID      string `json:"store_id"`
		OutletID     string `json:"outlet_id"`
		ActorID      string `json:"actor_id"`
		MappingRunID string `json:"mapping_run_id"`
	}{
		command.Context.Scope.TenantID, command.Context.Scope.StoreID,
		command.Context.Scope.OutletID, command.Context.ActorID,
		command.MappingRunID,
	})
	return mappingDigest("mapping-profile-create-v1", encoded)
}

func profileMutationRequestHash(
	command ActivateProfileCommand,
	action string,
	targetHash string,
) string {
	encoded, _ := json.Marshal(struct {
		TenantID        string `json:"tenant_id"`
		StoreID         string `json:"store_id"`
		OutletID        string `json:"outlet_id"`
		ActorID         string `json:"actor_id"`
		ProfileID       string `json:"profile_id"`
		ExpectedVersion int64  `json:"expected_version"`
		Action          string `json:"action"`
		TargetHash      string `json:"target_hash"`
	}{
		command.Context.Scope.TenantID, command.Context.Scope.StoreID,
		command.Context.Scope.OutletID, command.Context.ActorID,
		command.ProfileID, command.ExpectedVersion, action, targetHash,
	})
	return mappingDigest("mapping-profile-mutation-v1", encoded)
}

func cloneSafeDiff(input map[string]any) map[string]any {
	result := make(map[string]any, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}
