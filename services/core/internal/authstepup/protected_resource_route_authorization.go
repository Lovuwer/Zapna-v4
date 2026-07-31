package authstepup

import (
	"fmt"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

type ProtectedResourceRouteAuthorization struct {
	state *protectedResourceRouteAuthorizationState
}

type ProtectedResourceRouteAuthorizationSnapshot struct {
	ActionKey       string
	Capability      string
	ActorID         string
	ActorType       ActorType
	Scope           tenantscope.Scope
	TargetType      string
	TargetID        string
	TargetHash      string
	ExpectedVersion uint64
}

type protectedResourceRouteAuthorizationState struct {
	snapshot ProtectedResourceRouteAuthorizationSnapshot
}

func (authorization ProtectedResourceRouteAuthorization) Snapshot() (ProtectedResourceRouteAuthorizationSnapshot, bool) {
	if authorization.state == nil {
		return ProtectedResourceRouteAuthorizationSnapshot{}, false
	}
	return authorization.state.snapshot, true
}

func newProtectedResourceRouteAuthorization(
	action StepUpAction,
	request ProtectedRouteGuardRequest,
	target Target,
	targetHash string,
) (ProtectedResourceRouteAuthorization, error) {
	if action.TargetBinding != TargetBindingResource || target.Binding != TargetBindingResource {
		return ProtectedResourceRouteAuthorization{}, fmt.Errorf("protected resource authorization requires resource binding")
	}
	normalized, err := normalizeTarget(target)
	if err != nil {
		return ProtectedResourceRouteAuthorization{}, err
	}
	if normalized.ActionKey != action.ActionKey ||
		normalized.ActorID != request.AuthContext.ActorID ||
		strings.TrimSpace(action.ActionKey) == "" ||
		strings.TrimSpace(action.Capability) == "" ||
		strings.TrimSpace(request.AuthContext.ActorID) == "" ||
		request.AuthContext.ActorType == "" {
		return ProtectedResourceRouteAuthorization{}, fmt.Errorf("protected resource authorization context is invalid")
	}
	if !normalized.resourceScope.CanonicalUUIDs() ||
		normalized.ExpectedVersion == nil ||
		normalized.authoritativeVersion == nil ||
		*normalized.ExpectedVersion != *normalized.authoritativeVersion {
		return ProtectedResourceRouteAuthorization{}, fmt.Errorf("protected resource target authority is invalid")
	}
	targetHash = strings.TrimSpace(targetHash)
	if targetHash == "" {
		return ProtectedResourceRouteAuthorization{}, fmt.Errorf("protected resource target hash is required")
	}
	return ProtectedResourceRouteAuthorization{
		state: &protectedResourceRouteAuthorizationState{
			snapshot: ProtectedResourceRouteAuthorizationSnapshot{
				ActionKey:       action.ActionKey,
				Capability:      action.Capability,
				ActorID:         request.AuthContext.ActorID,
				ActorType:       request.AuthContext.ActorType,
				Scope:           normalized.resourceScope,
				TargetType:      normalized.TargetType,
				TargetID:        normalized.TargetID,
				TargetHash:      targetHash,
				ExpectedVersion: *normalized.ExpectedVersion,
			},
		},
	}, nil
}
