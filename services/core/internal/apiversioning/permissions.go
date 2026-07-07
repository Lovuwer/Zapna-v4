package apiversioning

const (
	CapabilityAPIVersioningRead              = "api.versioning.read"
	CapabilityAPIVersioningNamespaceWrite    = "api.versioning.namespace.write"
	CapabilityAPIVersioningRouteWrite        = "api.versioning.route.write"
	CapabilityAPIVersioningEmergencySunset   = "api.versioning.emergency_sunset"
	CapabilityAPIVersioningMobilePolicyWrite = "api.versioning.mobile_policy.write"
	CapabilityAPIVersioningEASRolloutWrite   = "api.versioning.eas_rollout.write"

	ActorTypeHuman     = "human"
	ActorTypeCIService = "ci_service"
	ActorTypeSystemJob = "system_job"
)

type PermissionInput struct {
	RequiredCapability       string
	ActorType                string
	ActorID                  string
	Capabilities             []string
	FreshStepUp              bool
	ReleaseApproval          bool
	APIPlatformOwnerApproval bool
	SecuritySREApproval      bool
	ApproverActorIDs         []string
}

type PermissionDecision struct {
	Allowed bool
	Code    string
	Reason  string
}

func EvaluateAPIVersioningPermission(input PermissionInput) PermissionDecision {
	if !hasCapability(input.Capabilities, input.RequiredCapability) {
		return denyPermission("auth.capability_denied", "missing capability")
	}
	if input.RequiredCapability == CapabilityAPIVersioningEmergencySunset {
		if !input.FreshStepUp {
			return denyPermission("auth.step_up_required", "fresh step-up required")
		}
		if !input.APIPlatformOwnerApproval || !input.SecuritySREApproval || !hasTwoDistinctApprovers(input.ActorID, input.ApproverActorIDs) {
			return denyPermission("auth.two_person_required", "two-person emergency approval required")
		}
		return PermissionDecision{Allowed: true}
	}
	if requiresHumanStepUp(input.RequiredCapability, input.ActorType) && !input.FreshStepUp {
		return denyPermission("auth.step_up_required", "fresh step-up required")
	}
	if input.RequiredCapability == CapabilityAPIVersioningEASRolloutWrite && !input.ReleaseApproval {
		return denyPermission("auth.capability_denied", "release approval required")
	}
	return PermissionDecision{Allowed: true}
}

func requiresHumanStepUp(capability string, actorType string) bool {
	if actorType == ActorTypeCIService || actorType == ActorTypeSystemJob {
		return false
	}
	switch capability {
	case CapabilityAPIVersioningNamespaceWrite,
		CapabilityAPIVersioningRouteWrite,
		CapabilityAPIVersioningMobilePolicyWrite,
		CapabilityAPIVersioningEASRolloutWrite:
		return true
	default:
		return false
	}
}

func hasCapability(capabilities []string, required string) bool {
	if required == "" || required == "none" || required == "public.read" {
		return true
	}
	for _, capability := range capabilities {
		if capability == required {
			return true
		}
	}
	return false
}

func hasTwoDistinctApprovers(actorID string, approvers []string) bool {
	distinct := map[string]struct{}{}
	for _, approver := range approvers {
		if approver != "" {
			distinct[approver] = struct{}{}
		}
	}
	if len(distinct) < 2 {
		return false
	}
	for approver := range distinct {
		if actorID != "" && approver != actorID {
			return true
		}
	}
	return actorID == ""
}

func denyPermission(code, reason string) PermissionDecision {
	return PermissionDecision{Code: code, Reason: reason}
}
