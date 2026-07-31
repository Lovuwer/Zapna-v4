package catalogimport

import (
	"context"
	"errors"
	"slices"
	"strings"
)

type Capability string

const (
	CapabilityRunCreate     Capability = "catalog.import.run.create"
	CapabilityRunRead       Capability = "catalog.import.run.read"
	CapabilityValidate      Capability = "catalog.import.validate"
	CapabilityDecisionWrite Capability = "catalog.import.decision.write"
	CapabilityApprove       Capability = "catalog.import.approve"
)

var ErrCapabilityRequired = errors.New("catalog import capability required")

type Scope struct {
	TenantID     string
	StoreID      string
	OutletID     string
	RequestID    string
	ActorID      string
	Capabilities []Capability
}

func (scope Scope) normalize() (Scope, error) {
	var err error
	if scope.TenantID, err = normalizeUUID("tenant_id", scope.TenantID); err != nil {
		return Scope{}, err
	}
	if scope.StoreID, err = normalizeUUID("store_id", scope.StoreID); err != nil {
		return Scope{}, err
	}
	if scope.OutletID, err = normalizeUUID("outlet_id", scope.OutletID); err != nil {
		return Scope{}, err
	}
	scope.RequestID = strings.TrimSpace(scope.RequestID)
	scope.ActorID = strings.TrimSpace(scope.ActorID)
	if scope.RequestID == "" || scope.ActorID == "" {
		return Scope{}, invalidDomainValue("scope", "request_and_actor_required")
	}
	scope.Capabilities = append([]Capability(nil), scope.Capabilities...)
	return scope, nil
}

func (scope Scope) hasCapability(capability Capability) bool {
	return slices.Contains(scope.Capabilities, capability)
}

func (scope Scope) requireCapability(capability Capability) error {
	if !scope.hasCapability(capability) {
		return ErrCapabilityRequired
	}
	return nil
}

type Guards interface {
	Snapshot(context.Context, Scope) (GuardSnapshot, error)
}

type StaticGuards GuardSnapshot

func (guards StaticGuards) Snapshot(context.Context, Scope) (GuardSnapshot, error) {
	return GuardSnapshot(guards), nil
}

type WorkflowStore interface {
	Create(context.Context, Scope, CreateCommand) (ImportRun, error)
	Validate(context.Context, Scope, ValidateCommand, Preview) (ImportRun, error)
	Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error)
	Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error)
	Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error)
	Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error)
	Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error)
}

type Service interface {
	Create(context.Context, Scope, CreateCommand) (ImportRun, error)
	Validate(context.Context, Scope, ValidateCommand) (ImportRun, error)
	Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error)
	Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error)
	Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error)
	Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error)
	Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error)
}

type workflowService struct {
	store  WorkflowStore
	guards Guards
}

func NewService(store WorkflowStore, guards Guards) Service {
	return &workflowService{store: store, guards: guards}
}

func (service *workflowService) guardedScope(ctx context.Context, scope Scope, action GuardedAction) (Scope, error) {
	normalized, err := scope.normalize()
	if err != nil {
		return Scope{}, err
	}
	if service.store == nil || service.guards == nil {
		return Scope{}, guardProblem(GuardReasonDisabled)
	}
	snapshot, err := service.guards.Snapshot(ctx, normalized)
	if err != nil {
		return Scope{}, err
	}
	decision := EvaluateGuard(action, snapshot)
	if !decision.Allowed {
		return Scope{}, guardProblem(decision.Reason)
	}
	return normalized, nil
}

func guardProblem(reason GuardReason) error {
	problemReason := ProblemReasonGuardDisabled
	switch reason {
	case GuardReasonEmergencyPaused:
		problemReason = ProblemReasonEmergencyPaused
	case GuardReasonUnknownAction:
		problemReason = ProblemReasonUnknownAction
	}
	problem, _ := NewProblem(ProblemFeatureDisabled, ProblemFieldGuard, problemReason)
	return problem
}

func approvalProblem() error {
	problem, _ := NewProblem(ProblemApprovalRequired, ProblemFieldApproval, ProblemReasonApprovalRequired)
	return problem
}
