package catalogimport

import "testing"

func TestGuardSnapshotDefaultsDenyAllMutations(t *testing.T) {
	for _, action := range []GuardedAction{
		GuardedActionCreate,
		GuardedActionValidate,
		GuardedActionApprove,
		GuardedActionApply,
	} {
		decision := EvaluateGuard(action, GuardSnapshot{})
		if decision.Allowed ||
			decision.ProblemCode != ProblemFeatureDisabled ||
			decision.Reason != GuardReasonDisabled {
			t.Errorf("default guard decision for %s = %#v, want closed default deny", action, decision)
		}
	}
}

func TestGuardMatrixAndEmergencyPause(t *testing.T) {
	snapshot := GuardSnapshot{
		CreateEnabled:   true,
		ValidateEnabled: true,
		ApproveEnabled:  true,
		ApplyEnabled:    true,
	}
	for _, action := range []GuardedAction{
		GuardedActionCreate,
		GuardedActionValidate,
		GuardedActionApprove,
		GuardedActionApply,
		GuardedActionPreviewRead,
		GuardedActionEvidenceRepairRead,
		GuardedActionRepair,
	} {
		if decision := EvaluateGuard(action, snapshot); !decision.Allowed {
			t.Errorf("enabled guard %s denied: %#v", action, decision)
		}
	}

	snapshot.EmergencyPaused = true
	for _, action := range []GuardedAction{
		GuardedActionCreate,
		GuardedActionValidate,
		GuardedActionApprove,
		GuardedActionApply,
	} {
		decision := EvaluateGuard(action, snapshot)
		if decision.Allowed || decision.Reason != GuardReasonEmergencyPaused {
			t.Errorf("emergency guard decision for %s = %#v", action, decision)
		}
	}
	for _, action := range []GuardedAction{
		GuardedActionPreviewRead,
		GuardedActionEvidenceRepairRead,
		GuardedActionRepair,
	} {
		if decision := EvaluateGuard(action, snapshot); !decision.Allowed {
			t.Errorf("emergency pause blocked recovery read %s: %#v", action, decision)
		}
	}
}

func TestUnknownGuardActionFailsClosed(t *testing.T) {
	decision := EvaluateGuard(GuardedAction("delete_evidence"), GuardSnapshot{
		CreateEnabled:   true,
		ValidateEnabled: true,
		ApproveEnabled:  true,
		ApplyEnabled:    true,
	})
	if decision.Allowed ||
		decision.ProblemCode != ProblemFeatureDisabled ||
		decision.Reason != GuardReasonUnknownAction {
		t.Fatalf("unknown action decision = %#v, want closed failure", decision)
	}
}
