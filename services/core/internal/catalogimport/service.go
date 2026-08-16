package catalogimport

import (
	"context"
	"errors"
	"strings"

	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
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
	TenantID  string
	StoreID   string
	OutletID  string
	RequestID string
	ActorID   string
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
	return scope, nil
}

type TenantCapabilityAuthorizer interface {
	LookupTenantCapability(
		context.Context,
		authstepup.ActorBinding,
		string,
		string,
	) (authstepup.AuthorizationDecision, error)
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
	ReadRun(context.Context, Scope, ReadRunQuery) (ImportRunDetail, error)
	Validate(context.Context, Scope, ValidateCommand, Preview) (ImportRun, error)
	Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error)
	Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error)
	Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error)
	Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error)
	Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error)
}

type Service interface {
	Create(context.Context, Scope, CreateCommand) (ImportRun, error)
	ReadRun(context.Context, Scope, ReadRunQuery) (ImportRunDetail, error)
	ReadRowActionCoordinate(context.Context, Scope, RowActionCoordinateQuery) (RowActionCoordinate, error)
	ReadApplyOutcome(context.Context, Scope, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error)
	ResolveScopedDecisionCoordinate(context.Context, Scope, string) (ScopedDecisionCoordinate, error)
	Validate(context.Context, Scope, ValidateCommand) (ImportRun, error)
	Preview(context.Context, Scope, PreviewQuery) (PreviewPage, error)
	Decide(context.Context, Scope, DecisionCommand) (DecisionResult, error)
	ReviewBatch(context.Context, Scope, ReviewBatchCommand) (ReviewBatchResult, error)
	BindCatalogIdentity(context.Context, Scope, BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error)
	Approve(context.Context, Scope, ApprovalCommand) (ApprovalResult, error)
	ApplyApprovedImport(context.Context, Scope, ApprovedImportCommand) (SealedApplyResult, error)
	RepairApply(context.Context, Scope, RepairApplyCommand) (SealedApplyResult, error)
	Revoke(context.Context, Scope, RevokeCommand) (ImportRun, error)
	Supersede(context.Context, Scope, SupersedeCommand) (ImportRun, error)
}

type identityBindingStore interface {
	BindCatalogIdentity(context.Context, Scope, BindCatalogIdentityCommand) (CatalogIdentityBindingResult, error)
}

type applyOutcomeReadStore interface {
	ReadApplyOutcome(context.Context, Scope, ApplyOutcomeReadQuery) (ApplyOutcomeRead, error)
}

func (service *workflowService) ReadApplyOutcome(
	ctx context.Context,
	scope Scope,
	query ApplyOutcomeReadQuery,
) (ApplyOutcomeRead, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionPreviewRead, CapabilityRunRead)
	if err != nil {
		return ApplyOutcomeRead{}, err
	}
	query.ImportRunID, err = normalizeUUID("import_run_id", query.ImportRunID)
	if err != nil {
		return ApplyOutcomeRead{}, err
	}
	store, ok := service.store.(applyOutcomeReadStore)
	if !ok {
		return ApplyOutcomeRead{}, idempotency.ErrStoreUnavailable
	}
	return store.ReadApplyOutcome(ctx, normalizedScope, query)
}

func (service *workflowService) BindCatalogIdentity(
	ctx context.Context,
	scope Scope,
	command BindCatalogIdentityCommand,
) (CatalogIdentityBindingResult, error) {
	normalizedScope, err := service.guardedScope(ctx, scope, GuardedActionValidate, CapabilityDecisionWrite)
	if err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	if command.ImportRunID, err = normalizeUUID("import_run_id", command.ImportRunID); err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	if command.DecisionID, err = normalizeUUID("decision_id", command.DecisionID); err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	if command.ExpectedRunVersion == 0 || command.ExpectedRowVersion == 0 {
		return CatalogIdentityBindingResult{}, invalidDomainValue("identity_binding", "expected_versions_required")
	}
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.IdempotencyKey == "" {
		return CatalogIdentityBindingResult{}, invalidDomainValue("idempotency_key", "required")
	}
	if err := catalog.ValidateCatalogIdentityRowRequest(command.Selections); err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	if command.Selections.BindingRowID == "" {
		return CatalogIdentityBindingResult{}, invalidDomainValue("selections.binding_row_id", "required")
	}
	command.Selections.BindingRowID, err = normalizeUUID("staged_row_id", command.Selections.BindingRowID)
	if err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	command.CanonicalRequestHash, err = catalogIdentityBindingRequestHash(normalizedScope, command)
	if err != nil {
		return CatalogIdentityBindingResult{}, err
	}
	store, ok := service.store.(identityBindingStore)
	if !ok {
		return CatalogIdentityBindingResult{}, idempotency.ErrStoreUnavailable
	}
	return store.BindCatalogIdentity(ctx, normalizedScope, command)
}

type workflowService struct {
	store  WorkflowStore
	guards Guards
	authz  TenantCapabilityAuthorizer
}

func NewService(store WorkflowStore, guards Guards, authorizers ...TenantCapabilityAuthorizer) Service {
	var authorizer TenantCapabilityAuthorizer
	if len(authorizers) == 1 {
		authorizer = authorizers[0]
	}
	return &workflowService{store: store, guards: guards, authz: authorizer}
}

func (service *workflowService) guardedScope(
	ctx context.Context,
	scope Scope,
	action GuardedAction,
	capability Capability,
) (Scope, error) {
	normalized, err := scope.normalize()
	if err != nil {
		return Scope{}, err
	}
	if service == nil || service.authz == nil {
		return Scope{}, ErrCapabilityRequired
	}
	decision, err := service.authz.LookupTenantCapability(
		ctx,
		authstepup.ActorBinding{
			ActorID:   normalized.ActorID,
			ActorType: authstepup.ActorTypeTenantMember,
		},
		normalized.TenantID,
		string(capability),
	)
	if err != nil {
		return Scope{}, err
	}
	if !decision.Allowed {
		return Scope{}, ErrCapabilityRequired
	}
	return service.guardNormalizedScope(ctx, normalized, action)
}

func (service *workflowService) guardNormalizedScope(
	ctx context.Context,
	normalized Scope,
	action GuardedAction,
) (Scope, error) {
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
