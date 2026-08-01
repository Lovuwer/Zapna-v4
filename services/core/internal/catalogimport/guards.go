package catalogimport

type GuardName string
type GuardedAction string
type GuardReason string

const (
	GuardCreateEnabled   GuardName = "catalog_import.create.enabled"
	GuardValidateEnabled GuardName = "catalog_import.validate.enabled"
	GuardApproveEnabled  GuardName = "catalog_import.approve.enabled"
	GuardApplyEnabled    GuardName = "catalog_import.apply.enabled"
	GuardEmergencyPause  GuardName = "catalog_import.emergency_pause"
)

const (
	GuardedActionCreate             GuardedAction = "create"
	GuardedActionValidate           GuardedAction = "validate"
	GuardedActionApprove            GuardedAction = "approve"
	GuardedActionApply              GuardedAction = "apply"
	GuardedActionRepair             GuardedAction = "repair"
	GuardedActionPreviewRead        GuardedAction = "preview_read"
	GuardedActionEvidenceRepairRead GuardedAction = "evidence_repair_read"
)

const (
	GuardReasonDisabled        GuardReason = "guard_disabled"
	GuardReasonEmergencyPaused GuardReason = "emergency_paused"
	GuardReasonUnknownAction   GuardReason = "unknown_action"
)

type GuardSnapshot struct {
	CreateEnabled   bool
	ValidateEnabled bool
	ApproveEnabled  bool
	ApplyEnabled    bool
	EmergencyPaused bool
}

type GuardDecision struct {
	Allowed     bool
	GuardName   GuardName
	ProblemCode ProblemCode
	Reason      GuardReason
}

func EvaluateGuard(action GuardedAction, snapshot GuardSnapshot) GuardDecision {
	switch action {
	case GuardedActionPreviewRead, GuardedActionEvidenceRepairRead, GuardedActionRepair:
		return GuardDecision{Allowed: true}
	}

	guardName, enabled, known := mutationGuard(action, snapshot)
	if !known {
		return blockedGuard("", GuardReasonUnknownAction)
	}
	if snapshot.EmergencyPaused {
		return blockedGuard(GuardEmergencyPause, GuardReasonEmergencyPaused)
	}
	if !enabled {
		return blockedGuard(guardName, GuardReasonDisabled)
	}
	return GuardDecision{Allowed: true, GuardName: guardName}
}

func mutationGuard(action GuardedAction, snapshot GuardSnapshot) (GuardName, bool, bool) {
	switch action {
	case GuardedActionCreate:
		return GuardCreateEnabled, snapshot.CreateEnabled, true
	case GuardedActionValidate:
		return GuardValidateEnabled, snapshot.ValidateEnabled, true
	case GuardedActionApprove:
		return GuardApproveEnabled, snapshot.ApproveEnabled, true
	case GuardedActionApply:
		return GuardApplyEnabled, snapshot.ApplyEnabled, true
	default:
		return "", false, false
	}
}

func blockedGuard(name GuardName, reason GuardReason) GuardDecision {
	return GuardDecision{
		GuardName:   name,
		ProblemCode: ProblemFeatureDisabled,
		Reason:      reason,
	}
}
