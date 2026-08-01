package mapping

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/importparser"
)

func TestMappingProfileCommandsRequireSealedV2026Authorization(t *testing.T) {
	commandType := reflect.TypeOf(ActivateProfileCommand{})
	field, ok := commandType.FieldByName("Authorization")
	if !ok {
		t.Fatal("activation command lacks sealed resource authorization")
	}
	if field.Type != reflect.TypeOf(authstepup.ProtectedResourceRouteAuthorization{}) {
		t.Fatalf("authorization field type = %v, want ProtectedResourceRouteAuthorization", field.Type)
	}
	if _, legacy := commandType.FieldByName("Protection"); legacy {
		t.Fatal("activation command retains caller-constructible legacy protection")
	}
}

func TestMappingProfileRequiresEverySuggestionReviewedAndKindTargetsComplete(t *testing.T) {
	kind := importparser.ImportKindFreshProduceSheet
	suggestions := reviewedColumnSuggestions(kind,
		TargetDisplayName, TargetPackSize, TargetUnit,
		TargetSellingPricePaise, TargetStockQuantity,
	)
	suggestions[0].ReviewState = ReviewStateSuggested
	if _, err := BuildProfileFieldMap(kind, suggestions); !errors.Is(err, ErrMappingApprovalRequired) {
		t.Fatalf("unreviewed suggestion error = %v", err)
	}

	suggestions[0].ReviewState = ReviewStateAccepted
	incomplete := suggestions[:len(suggestions)-1]
	if _, err := BuildProfileFieldMap(kind, incomplete); !errors.Is(err, ErrRequiredFieldMissing) {
		t.Fatalf("incomplete fresh profile error = %v", err)
	}

	fieldMap, err := BuildProfileFieldMap(kind, suggestions)
	if err != nil {
		t.Fatal(err)
	}
	if len(fieldMap) != 5 || fieldMap[TargetPackSize] == "" || fieldMap[TargetUnit] == "" {
		t.Fatalf("fresh profile map = %#v", fieldMap)
	}
}

func TestMappingProfileActivationUsesExactV2026ProtectedAction(t *testing.T) {
	now := time.Unix(200, 0).UTC()
	store := &profileStoreStub{
		activateResult: ProfileMutationResult{
			Profile: MappingProfile{MappingProfileID: uuid.NewString(), State: ProfileStateActive},
		},
	}
	service := NewProfileService(ProfileServiceConfig{Store: store, Now: func() time.Time { return now }})
	request := validMappingRequestContext()
	profileID := store.activateResult.Profile.MappingProfileID
	authorization := newMappingProfileAuthorizationHarness(t, request, profileID, 1, true).authorize(t)

	result, err := service.Activate(context.Background(), ActivateProfileCommand{
		Context:         request,
		ProfileID:       profileID,
		ExpectedVersion: 1,
		IdempotencyKey:  "profile-activate-0001",
		Authorization:   authorization,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Profile.State != ProfileStateActive || store.activateCalls != 1 {
		t.Fatalf("activation = %#v calls=%d", result, store.activateCalls)
	}
	if store.lastActivate.ProtectedAction != authstepup.StepUpActionMappingProfileActivate ||
		store.lastActivate.Capability != authz.CapabilityMappingProfileActivate {
		t.Fatalf("protected activation = %#v", store.lastActivate)
	}

	wrongAuthorization := newMappingProfileAuthorizationHarness(t, request, profileID, 1, false).authorize(t)
	if _, err := service.Activate(context.Background(), ActivateProfileCommand{
		Context: request, ProfileID: profileID, ExpectedVersion: 1,
		IdempotencyKey: "profile-activate-0002", Authorization: wrongAuthorization,
	}); !errors.Is(err, ErrMappingAuthorization) {
		t.Fatalf("wrong capability error = %v", err)
	}
	if store.activateCalls != 1 {
		t.Fatalf("denied activation reached persistence %d times", store.activateCalls)
	}
}

func TestMappingProfileRevokeUsesExactV2026ProtectedActionAndNoProvider(t *testing.T) {
	now := time.Unix(300, 0).UTC()
	store := &profileStoreStub{
		revokeResult: ProfileMutationResult{
			Profile:  MappingProfile{MappingProfileID: uuid.NewString(), State: ProfileStateRevoked},
			Restored: &MappingProfile{MappingProfileID: uuid.NewString(), State: ProfileStateActive},
		},
	}
	service := NewProfileService(ProfileServiceConfig{Store: store, Now: func() time.Time { return now }})
	request := validMappingRequestContext()
	profileID := store.revokeResult.Profile.MappingProfileID
	result, err := service.Revoke(context.Background(), RevokeProfileCommand{
		Context: request, ProfileID: profileID,
		ExpectedVersion: 2, IdempotencyKey: "profile-revoke-0001",
		Authorization: newMappingProfileAuthorizationHarness(t, request, profileID, 2, false).authorize(t),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Restored == nil || result.Restored.State != ProfileStateActive ||
		store.lastRevoke.ProtectedAction != authstepup.StepUpActionMappingProfileRevoke ||
		store.lastRevoke.Capability != authz.CapabilityMappingProfileRevoke {
		t.Fatalf("revoke result/request = %#v %#v", result, store.lastRevoke)
	}
}

func TestMappingActiveProfileReadIsTenantAndKindScoped(t *testing.T) {
	store := &profileStoreStub{
		activeResult: MappingProfile{
			Scope:            Scope{TenantID: uuid.NewString(), StoreID: uuid.NewString(), OutletID: uuid.NewString()},
			MappingProfileID: uuid.NewString(), ImportKind: importparser.ImportKindStockSheet,
			State: ProfileStateActive,
		},
	}
	service := NewProfileService(ProfileServiceConfig{Store: store})
	request := validMappingRequestContext()
	store.activeResult.Scope = request.Scope
	got, err := service.Active(context.Background(), ActiveProfileQuery{
		Context: request, ImportKind: importparser.ImportKindStockSheet,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Scope != request.Scope || got.ImportKind != importparser.ImportKindStockSheet ||
		got.State != ProfileStateActive {
		t.Fatalf("active profile = %#v", got)
	}
}

func TestMappingConfigProfileByIDReadIsTenantScopedAndActiveOnly(t *testing.T) {
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	store := &profileStoreStub{profileResult: MappingProfile{
		Scope: request.Scope, MappingProfileID: profileID,
		ImportKind: importparser.ImportKindStockSheet, State: ProfileStateActive,
	}}
	service := NewProfileService(ProfileServiceConfig{Store: store})
	got, err := service.Read(context.Background(), ProfileQuery{
		Context: request, ProfileID: profileID,
	})
	if err != nil || got.MappingProfileID != profileID ||
		store.profileQuery.ProfileID != profileID {
		t.Fatalf("profile read = %#v query=%#v err=%v", got, store.profileQuery, err)
	}
	store.profileResult.State = ProfileStateApproved
	if _, err := service.Read(context.Background(), ProfileQuery{
		Context: request, ProfileID: profileID,
	}); !errors.Is(err, ErrMappingNotFound) {
		t.Fatalf("non-active internal profile error = %v", err)
	}
	store.profileResult.State = ProfileStateActive
	store.profileResult.Scope.TenantID = uuid.NewString()
	if _, err := service.Read(context.Background(), ProfileQuery{
		Context: request, ProfileID: profileID,
	}); !errors.Is(err, ErrMappingNotFound) {
		t.Fatalf("cross-tenant internal profile error = %v", err)
	}
}

func reviewedColumnSuggestions(kind importparser.ImportKind, fields ...TargetField) []StoredSuggestion {
	result := make([]StoredSuggestion, 0, len(fields))
	for index, field := range fields {
		result = append(result, StoredSuggestion{
			SuggestionID: uuid.NewString(),
			Suggestion: Suggestion{
				Type: SuggestionTypeColumnMapping, SourceRef: "column:" + string(rune('1'+index)),
				Target: field, ImportKind: kind, Confidence: 100, ReasonCode: ReasonHeaderExact,
			},
			ReviewState:       ReviewStateAccepted,
			ReviewedByActorID: uuid.NewString(),
			Version:           2,
		})
	}
	return result
}

type profileStoreStub struct {
	activateCalls  int
	lastActivate   ProfileMutationRequest
	activateResult ProfileMutationResult
	lastRevoke     ProfileMutationRequest
	revokeResult   ProfileMutationResult
	profileQuery   ProfilePersistenceQuery
	profileResult  MappingProfile
	activeResult   MappingProfile
}

func (*profileStoreStub) CreateProfile(context.Context, CreateProfilePersistenceRequest) (ProfileMutationResult, error) {
	return ProfileMutationResult{}, nil
}

func (store *profileStoreStub) ActivateProfile(_ context.Context, request ProfileMutationRequest) (ProfileMutationResult, error) {
	store.activateCalls++
	store.lastActivate = request
	return store.activateResult, nil
}

func (store *profileStoreStub) RevokeProfile(_ context.Context, request ProfileMutationRequest) (ProfileMutationResult, error) {
	store.lastRevoke = request
	return store.revokeResult, nil
}

func (store *profileStoreStub) Profile(_ context.Context, query ProfilePersistenceQuery) (MappingProfile, error) {
	store.profileQuery = query
	return store.profileResult, nil
}

func (store *profileStoreStub) ActiveProfile(_ context.Context, _ ActiveProfilePersistenceQuery) (MappingProfile, error) {
	return store.activeResult, nil
}
