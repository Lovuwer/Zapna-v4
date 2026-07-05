package apiversioning

import "testing"

func TestPermissionsRequireCapabilitiesAndFreshStepUp(t *testing.T) {
	decision := EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability: CapabilityAPIVersioningNamespaceWrite,
		ActorType:          ActorTypeHuman,
	})
	if decision.Allowed || decision.Code != "auth.capability_denied" {
		t.Fatalf("missing capability decision = %#v", decision)
	}

	decision = EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability: CapabilityAPIVersioningNamespaceWrite,
		ActorType:          ActorTypeHuman,
		Capabilities:       []string{CapabilityAPIVersioningNamespaceWrite},
	})
	if decision.Allowed || decision.Code != "auth.step_up_required" {
		t.Fatalf("missing step-up decision = %#v", decision)
	}

	decision = EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability: CapabilityAPIVersioningRouteWrite,
		ActorType:          ActorTypeCIService,
		Capabilities:       []string{CapabilityAPIVersioningRouteWrite},
	})
	if !decision.Allowed {
		t.Fatalf("CI route registration should not require human step-up: %#v", decision)
	}
}

func TestPermissionsRequireEmergencyTwoPersonAndReleaseApproval(t *testing.T) {
	emergency := EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability:       CapabilityAPIVersioningEmergencySunset,
		ActorType:                ActorTypeHuman,
		ActorID:                  "00000000-0000-4000-8000-000000050001",
		Capabilities:             []string{CapabilityAPIVersioningEmergencySunset},
		FreshStepUp:              true,
		APIPlatformOwnerApproval: true,
		SecuritySREApproval:      true,
		ApproverActorIDs:         []string{"00000000-0000-4000-8000-000000050001"},
	})
	if emergency.Allowed || emergency.Code != "auth.two_person_required" {
		t.Fatalf("same-actor emergency approval decision = %#v", emergency)
	}

	approvers := []string{
		"00000000-0000-4000-8000-000000050001",
		"00000000-0000-4000-8000-000000050002",
	}
	emergency = EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability:       CapabilityAPIVersioningEmergencySunset,
		ActorType:                ActorTypeHuman,
		ActorID:                  "00000000-0000-4000-8000-000000050001",
		Capabilities:             []string{CapabilityAPIVersioningEmergencySunset},
		FreshStepUp:              true,
		APIPlatformOwnerApproval: true,
		SecuritySREApproval:      true,
		ApproverActorIDs:         approvers,
	})
	if !emergency.Allowed {
		t.Fatalf("valid emergency permission denied: %#v", emergency)
	}

	eas := EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability: CapabilityAPIVersioningEASRolloutWrite,
		ActorType:          ActorTypeHuman,
		Capabilities:       []string{CapabilityAPIVersioningEASRolloutWrite},
		ReleaseApproval:    true,
	})
	if eas.Allowed || eas.Code != "auth.step_up_required" {
		t.Fatalf("missing EAS step-up decision = %#v", eas)
	}

	eas = EvaluateAPIVersioningPermission(PermissionInput{
		RequiredCapability: CapabilityAPIVersioningEASRolloutWrite,
		ActorType:          ActorTypeHuman,
		Capabilities:       []string{CapabilityAPIVersioningEASRolloutWrite},
		FreshStepUp:        true,
	})
	if eas.Allowed || eas.Code != "auth.capability_denied" {
		t.Fatalf("missing release approval decision = %#v", eas)
	}
}
