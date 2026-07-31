package mapping

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/importparser"
)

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
	protection := readyMappingProtection(request, now, authz.CapabilityMappingProfileActivate)

	result, err := service.Activate(context.Background(), ActivateProfileCommand{
		Context:         request,
		ProfileID:       profileID,
		ExpectedVersion: 1,
		IdempotencyKey:  "profile-activate-0001",
		Protection:      protection,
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

	protection.Auth.Capabilities.Capabilities = []string{authz.CapabilityMappingProfileRevoke}
	if _, err := service.Activate(context.Background(), ActivateProfileCommand{
		Context: request, ProfileID: profileID, ExpectedVersion: 1,
		IdempotencyKey: "profile-activate-0002", Protection: protection,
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
	result, err := service.Revoke(context.Background(), RevokeProfileCommand{
		Context: request, ProfileID: store.revokeResult.Profile.MappingProfileID,
		ExpectedVersion: 2, IdempotencyKey: "profile-revoke-0001",
		Protection: readyMappingProtection(request, now, authz.CapabilityMappingProfileRevoke),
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

func readyMappingProtection(
	request RequestContext,
	now time.Time,
	capability string,
) ProfileProtection {
	return ProfileProtection{
		Auth: authstepup.AuthContext{
			ActorID: request.ActorID, ActorType: authstepup.ActorTypeTenantMember,
			TenantID: request.Scope.TenantID,
			Capabilities: authstepup.CapabilitySnapshot{
				ActorID: request.ActorID, ActorType: authstepup.ActorTypeTenantMember,
				TenantID: request.Scope.TenantID, LoadedAt: now.Add(-time.Minute),
				ExpiresAt: now.Add(time.Minute), Capabilities: []string{capability},
			},
		},
		Checks: authstepup.ProtectedActionChecks{
			Registry:           authstepup.VerifiedRegistry("registry"),
			Target:             authstepup.VerifiedTarget("target"),
			Tenant:             authstepup.VerifiedTenant("tenant"),
			Device:             authstepup.VerifiedDevice("device"),
			PhoneRisk:          authstepup.VerifiedPhoneRisk("phone"),
			Nonce:              authstepup.VerifiedNonce("nonce"),
			TokenState:         authstepup.VerifiedTokenState("token"),
			Audit:              authstepup.VerifiedAudit("audit"),
			ChallengeCreatedAt: now.Add(-time.Minute), ProofTime: now.Add(-time.Second),
			ProofMaxAge: 2 * time.Minute, Now: now,
		},
	}
}

type profileStoreStub struct {
	activateCalls  int
	lastActivate   ProfileMutationRequest
	activateResult ProfileMutationResult
	lastRevoke     ProfileMutationRequest
	revokeResult   ProfileMutationResult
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

func (store *profileStoreStub) ActiveProfile(_ context.Context, _ ActiveProfilePersistenceQuery) (MappingProfile, error) {
	return store.activeResult, nil
}
