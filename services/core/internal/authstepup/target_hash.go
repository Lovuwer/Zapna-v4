package authstepup

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

const (
	TargetHashVersion                  = "auth-target-v1"
	TargetHashExpectedVersionBindingV2 = "auth-target-v2"
)

var uuidStringPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Target struct {
	ActionKey            string
	ActorID              string
	Binding              TargetBinding
	CaseID               string
	OwnerActorID         string
	TargetID             string
	TargetType           string
	TenantID             string
	AuthorizedTenantID   string
	ExpectedVersion      *uint64
	resourceScope        tenantscope.Scope
	authoritativeVersion *uint64
}

type ComputedTargetHash struct {
	Value    string
	PepperID string
}

type canonicalTargetObject struct {
	ActionKey       string  `json:"action_key"`
	ActorID         string  `json:"actor_id"`
	Binding         string  `json:"binding"`
	CaseID          *string `json:"case_id"`
	ExpectedVersion *uint64 `json:"expected_version,omitempty"`
	OwnerActorID    *string `json:"owner_actor_id"`
	TargetID        string  `json:"target_id"`
	TargetType      string  `json:"target_type"`
	TenantID        *string `json:"tenant_id"`
	Version         string  `json:"v"`
}

func CanonicalTargetJSON(target Target) (string, error) {
	normalized, err := normalizeTarget(target)
	if err != nil {
		return "", err
	}
	payload := canonicalTargetObject{
		ActionKey:       normalized.ActionKey,
		ActorID:         normalized.ActorID,
		Binding:         string(normalized.Binding),
		CaseID:          nullableString(normalized.CaseID),
		OwnerActorID:    nullableString(normalized.OwnerActorID),
		TargetID:        normalized.TargetID,
		TargetType:      normalized.TargetType,
		TenantID:        nullableString(normalized.TenantID),
		ExpectedVersion: cloneExpectedVersion(normalized.ExpectedVersion),
		Version:         targetHashVersion(normalized),
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func ComputeTargetHash(ctx context.Context, provider PepperProvider, target Target) (ComputedTargetHash, error) {
	canonical, err := CanonicalTargetJSON(target)
	if err != nil {
		return ComputedTargetHash{}, err
	}
	pepper, err := provider.ActivePepper(ctx, TargetHashPepperPurpose)
	if err != nil {
		return ComputedTargetHash{}, err
	}
	return computeTargetHashWithPepper(canonical, pepper)
}

func ComputeTargetHashWithPepper(ctx context.Context, provider PepperProvider, target Target, pepperID string) (ComputedTargetHash, error) {
	canonical, err := CanonicalTargetJSON(target)
	if err != nil {
		return ComputedTargetHash{}, err
	}
	pepper, err := provider.PepperByID(ctx, TargetHashPepperPurpose, pepperID)
	if err != nil {
		return ComputedTargetHash{}, err
	}
	return computeTargetHashWithPepper(canonical, pepper)
}

func VerifyTargetHash(ctx context.Context, provider PepperProvider, target Target, expected string) (bool, error) {
	parsed, err := ParseTargetHash(expected)
	if err != nil {
		return false, err
	}
	computed, err := ComputeTargetHashWithPepper(ctx, provider, target, parsed.PepperID)
	if err != nil {
		return false, err
	}
	return hmac.Equal([]byte(computed.Value), []byte(expected)), nil
}

func computeTargetHashWithPepper(canonical string, pepper Pepper) (ComputedTargetHash, error) {
	pepper, err := validatePepperMaterial(pepper)
	if err != nil {
		return ComputedTargetHash{}, err
	}
	mac := hmac.New(sha256.New, pepper.Secret)
	if _, err := mac.Write([]byte(canonical)); err != nil {
		return ComputedTargetHash{}, err
	}
	digest := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return ComputedTargetHash{
		Value:    fmt.Sprintf("v1:%s:%s", pepper.ID, digest),
		PepperID: pepper.ID,
	}, nil
}

func normalizeTarget(target Target) (Target, error) {
	target.ActionKey = strings.TrimSpace(target.ActionKey)
	target.ActorID = lowerUUID(strings.TrimSpace(target.ActorID))
	target.CaseID = lowerUUID(strings.TrimSpace(target.CaseID))
	target.OwnerActorID = lowerUUID(strings.TrimSpace(target.OwnerActorID))
	target.TargetID = lowerUUID(strings.TrimSpace(target.TargetID))
	target.TargetType = strings.TrimSpace(target.TargetType)
	target.TenantID = lowerUUID(strings.TrimSpace(target.TenantID))
	target.ExpectedVersion = cloneExpectedVersion(target.ExpectedVersion)
	target.authoritativeVersion = cloneExpectedVersion(target.authoritativeVersion)
	if target.ActionKey == "" {
		return Target{}, fmt.Errorf("target action_key is required")
	}
	if target.ActorID == "" {
		return Target{}, fmt.Errorf("target actor_id is required")
	}
	if !ValidTargetBinding(target.Binding) {
		return Target{}, fmt.Errorf("target binding is invalid")
	}

	switch target.Binding {
	case TargetBindingNone:
		if target.TargetType != "none" || target.TargetID != "none" || target.CaseID != "" || target.OwnerActorID != "" || target.TenantID != "" {
			return Target{}, fmt.Errorf("none target binding requires only target_type=none and target_id=none")
		}
	case TargetBindingActor:
		if target.TargetType != "actor" || target.TargetID == "" || target.TargetID != target.ActorID || target.OwnerActorID != target.ActorID || target.CaseID != "" || target.TenantID != "" {
			return Target{}, fmt.Errorf("actor target binding is invalid")
		}
	case TargetBindingTenant:
		if target.TargetType != "tenant" || target.TenantID == "" || target.TargetID != target.TenantID || target.OwnerActorID != "" || target.CaseID != "" {
			return Target{}, fmt.Errorf("tenant target binding is invalid")
		}
	case TargetBindingResource:
		if target.TargetType == "" || target.TargetID == "" || target.CaseID != "" || (target.TenantID == "" && target.OwnerActorID == "") {
			return Target{}, fmt.Errorf("resource target binding is invalid")
		}
		if target.resourceScope != (tenantscope.Scope{}) {
			if !target.resourceScope.CanonicalUUIDs() || target.resourceScope.TenantID != target.TenantID {
				return Target{}, fmt.Errorf("resource target scope is invalid")
			}
		}
		if target.TargetType == CommercialConfigurationTargetType {
			storeID, outletID, ok := parseCommercialConfigurationTargetID(target.TargetID)
			if !ok ||
				!target.resourceScope.CanonicalUUIDs() ||
				target.resourceScope.TenantID != target.TenantID ||
				target.resourceScope.StoreID != storeID ||
				target.resourceScope.OutletID != outletID {
				return Target{}, fmt.Errorf("commercial configuration target scope is invalid")
			}
		}
	case TargetBindingCase:
		if target.TargetType != "platform_case" || target.CaseID == "" || target.TargetID != target.CaseID || target.OwnerActorID != "" || target.TenantID != "" {
			return Target{}, fmt.Errorf("case target binding is invalid")
		}
	}
	if target.Binding != TargetBindingResource && target.ExpectedVersion != nil {
		return Target{}, fmt.Errorf("expected version requires resource target binding")
	}
	if target.Binding != TargetBindingResource &&
		(target.resourceScope != (tenantscope.Scope{}) || target.authoritativeVersion != nil) {
		return Target{}, fmt.Errorf("resource lookup authority requires resource target binding")
	}
	return target, nil
}

func bindExpectedVersion(action StepUpAction, target Target, expectedVersion *uint64) (Target, AuthorizationDecision) {
	if action.RequiresExpectedVersion() {
		if expectedVersion == nil {
			return Target{}, stepUpProofDenied(CodeStepUpProofInvalid, "expected_version_missing")
		}
		if target.authoritativeVersion == nil {
			return Target{}, stepUpProofDenied(CodeStepUpUnavailable, "authoritative_version_unavailable")
		}
		if *expectedVersion != *target.authoritativeVersion {
			return Target{}, stepUpProofDenied(CodeStepUpTargetMismatch, "expected_version_mismatch")
		}
		target.ExpectedVersion = cloneExpectedVersion(expectedVersion)
	} else if expectedVersion != nil {
		return Target{}, stepUpProofDenied(CodeStepUpProofInvalid, "expected_version_unexpected")
	}
	if _, err := CanonicalTargetJSON(target); err != nil {
		return Target{}, stepUpProofDenied(CodeStepUpProofInvalid, "expected_version_target_invalid")
	}
	return target, allowAuthorization(string(EventAuthStepUpChallengeCreated), map[string]any{
		"expected_version_bound": target.ExpectedVersion != nil,
	})
}

func cloneExpectedVersion(value *uint64) *uint64 {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func targetHashVersion(target Target) string {
	if target.ExpectedVersion != nil {
		return TargetHashExpectedVersionBindingV2
	}
	return TargetHashVersion
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func lowerUUID(value string) string {
	if uuidStringPattern.MatchString(value) {
		return strings.ToLower(value)
	}
	return value
}
