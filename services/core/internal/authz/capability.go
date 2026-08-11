package authz

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"

	"github.com/zapna/core/internal/api"
)

var (
	ErrTenantRequired         = errors.New("tenant.required")
	ErrTenantContextAmbiguous = errors.New("tenant.context_ambiguous")
	ErrCapabilityMissing      = errors.New("permission.denied")
	ErrTokenExpired           = errors.New("auth.identity_session_invalid")
)

const (
	CapabilityAPIVersioningRead              = "api.versioning.read"
	CapabilityAPIVersioningNamespaceWrite    = "api.versioning.namespace.write"
	CapabilityAPIVersioningRouteWrite        = "api.versioning.route.write"
	CapabilityAPIVersioningEmergencySunset   = "api.versioning.emergency_sunset"
	CapabilityAPIVersioningMobilePolicyWrite = "api.versioning.mobile_policy.write"
	CapabilityAPIVersioningEASRolloutWrite   = "api.versioning.eas_rollout.write"
	CapabilityImportParserParseStart         = "import.parser.parse.start"
	CapabilityImportParserParseRead          = "import.parser.parse.read"
	CapabilityImportParserParseRetry         = "import.parser.parse.retry"
	CapabilityImportParserWorkerParse        = "import.parser.worker.parse"
	CapabilityImportParserMappingSampleRead  = "import.parser.mapping.sample.read"
	CapabilityImportParserPublishHandoffRead = "import.parser.publish.handoff.read"
	CapabilityImportParserSupportSummaryRead = "import.parser.support.summary.read"
	CapabilityImportParserRawValuesRead      = "import.parser.raw_values.read"

	CapabilityMappingRunCreate                = "mapping.run.create"
	CapabilityMappingRunRead                  = "mapping.run.read"
	CapabilityMappingSuggestionReview         = "mapping.suggestion.review"
	CapabilityMappingProfileCreate            = "mapping.profile.create"
	CapabilityMappingProfileActivate          = "mapping.profile.activate"
	CapabilityMappingProfileRead              = "mapping.profile.read"
	CapabilityMappingProfileRevoke            = "mapping.profile.revoke"
	CapabilityCatalogImportRunCreate          = "catalog.import.run.create"
	CapabilityCatalogImportRunRead            = "catalog.import.run.read"
	CapabilityCatalogImportValidate           = "catalog.import.validate"
	CapabilityCatalogImportDecisionWrite      = "catalog.import.decision.write"
	CapabilityCatalogImportApprove            = "catalog.import.approve"
	CapabilityCatalogImportApply              = "catalog.import.apply"
	CapabilityCatalogImportRepair             = "catalog.import.repair"
	CapabilityCommercialConfigurationRead     = "commercial.configuration.read"
	CapabilityCommercialConfigurationActivate = "commercial.configuration.activate"

	CapabilityUploadRequest               = "upload.request"
	CapabilityUploadFinalizeRequest       = "upload.finalize.request"
	CapabilityUploadFinalize              = "upload.finalize"
	CapabilityUploadMetadataRead          = "upload.metadata_read"
	CapabilityUploadCancel                = "upload.cancel"
	CapabilityUploadReadyForParseRead     = "upload.ready_for_parse.read"
	CapabilityUploadReadyImageRead        = "upload.ready_image.read"
	CapabilityUploadWorkerProcess         = "upload.worker.process"
	CapabilityUploadVariantOriginRead     = "upload.variant_origin.read"
	CapabilityUploadQuarantineResolve     = "upload.quarantine_resolve"
	CapabilityUploadVariantOriginActivate = "upload.variant_origin.activate"
	CapabilityUploadBackup                = "upload.backup"

	CapabilityCustomerOrderRead       = "customer.order.read"
	CapabilityOperatorOrderRead       = "operator.order.read"
	CapabilityPickerTaskRead          = "picker.task.read"
	CapabilityPickerTaskClaim         = "picker.task.claim"
	CapabilityPickerTaskUpdate        = "picker.task.update"
	CapabilityPickerTaskPack          = "picker.task.pack"
	CapabilityRiderDeliveryRead       = "rider.delivery.read"
	CapabilityRiderDeliveryClaim      = "rider.delivery.claim"
	CapabilityRiderDeliveryUpdate     = "rider.delivery.update"
	CapabilityRiderDeliveryPickup     = "rider.delivery.pickup"
	CapabilityRiderDeliveryCODCollect = "rider.delivery.cod.collect"
	CapabilityRiderDeliveryDeliver    = "rider.delivery.deliver"
	CapabilityRiderDeliveryFail       = "rider.delivery.fail"
)

type ImportControlRoomCapabilitySubject string

const (
	ImportControlRoomSubjectOwnerTenantAssignment    ImportControlRoomCapabilitySubject = "owner_tenant_assignment"
	ImportControlRoomSubjectOperatorTenantAssignment ImportControlRoomCapabilitySubject = "operator_tenant_assignment"
	ImportControlRoomSubjectPickerTenantAssignment   ImportControlRoomCapabilitySubject = "picker_tenant_assignment"
	ImportControlRoomSubjectRiderTenantAssignment    ImportControlRoomCapabilitySubject = "rider_tenant_assignment"
)

// ImportControlRoomCapabilityProvision is a provisioning-time assignment
// fixture. It is not accepted as runtime role or authorization evidence.
type ImportControlRoomCapabilityProvision struct {
	Subject      ImportControlRoomCapabilitySubject
	Capabilities []string
}

var importControlRoomCapabilities = [...]string{
	CapabilityMappingRunCreate,
	CapabilityMappingRunRead,
	CapabilityMappingSuggestionReview,
	CapabilityMappingProfileCreate,
	CapabilityMappingProfileActivate,
	CapabilityMappingProfileRead,
	CapabilityMappingProfileRevoke,
	CapabilityCatalogImportRunCreate,
	CapabilityCatalogImportRunRead,
	CapabilityCatalogImportValidate,
	CapabilityCatalogImportDecisionWrite,
	CapabilityCatalogImportApprove,
	CapabilityCatalogImportApply,
	CapabilityCatalogImportRepair,
	CapabilityCommercialConfigurationRead,
	CapabilityCommercialConfigurationActivate,
}

var importControlRoomCapabilityProvisioningMatrix = [...]ImportControlRoomCapabilityProvision{
	{
		Subject:      ImportControlRoomSubjectOwnerTenantAssignment,
		Capabilities: importControlRoomCapabilities[:],
	},
	{
		Subject: ImportControlRoomSubjectOperatorTenantAssignment,
		Capabilities: []string{
			CapabilityMappingRunCreate,
			CapabilityMappingRunRead,
			CapabilityMappingSuggestionReview,
			CapabilityMappingProfileCreate,
			CapabilityMappingProfileRead,
			CapabilityCatalogImportRunCreate,
			CapabilityCatalogImportRunRead,
			CapabilityCatalogImportValidate,
			CapabilityCatalogImportDecisionWrite,
			CapabilityCatalogImportApprove,
			CapabilityCatalogImportApply,
			CapabilityCatalogImportRepair,
			CapabilityCommercialConfigurationRead,
			CapabilityCommercialConfigurationActivate,
		},
	},
	{
		Subject: ImportControlRoomSubjectPickerTenantAssignment,
	},
	{
		Subject: ImportControlRoomSubjectRiderTenantAssignment,
	},
}

type UploadCapabilitySubject string

const (
	UploadSubjectOwnerTenantAssignment     UploadCapabilitySubject = "owner_tenant_assignment"
	UploadSubjectOperatorTenantAssignment  UploadCapabilitySubject = "operator_tenant_assignment"
	UploadSubjectServerFinalizerIdentity   UploadCapabilitySubject = "server_finalizer_identity"
	UploadSubjectV2033Service              UploadCapabilitySubject = "v2_033_service"
	UploadSubjectV2025V2024Service         UploadCapabilitySubject = "v2_025_v2_024_service"
	UploadSubjectWorkerIdentity            UploadCapabilitySubject = "upload_worker_identity"
	UploadSubjectVariantOriginIdentity     UploadCapabilitySubject = "upload_variant_origin_identity"
	UploadSubjectVariantActivationIdentity UploadCapabilitySubject = "upload_variant_activation_identity"
	UploadSubjectBackupIdentity            UploadCapabilitySubject = "upload_backup_identity"
	UploadSubjectSupportExactCase          UploadCapabilitySubject = "support_exact_case"
	UploadSubjectSecurityAdminBreakGlass   UploadCapabilitySubject = "security_admin_break_glass"
)

type UploadCapabilitySubjectKind string

const (
	UploadSubjectKindAssignment UploadCapabilitySubjectKind = "assignment"
	UploadSubjectKindService    UploadCapabilitySubjectKind = "service"
	UploadSubjectKindExactCase  UploadCapabilitySubjectKind = "exact_case"
	UploadSubjectKindBreakGlass UploadCapabilitySubjectKind = "break_glass"
)

// UploadCapabilityProvision is one provisioning-time capability set. Subjects
// describe an existing assignment, service identity, exact-case grant, or
// audited break-glass path; they are not runtime roles or authorization inputs.
type UploadCapabilityProvision struct {
	Subject           UploadCapabilitySubject
	Kind              UploadCapabilitySubjectKind
	ExactCaseOnly     bool
	AuditedBreakGlass bool
	Capabilities      []string
}

var uploadCapabilities = [...]string{
	CapabilityUploadRequest,
	CapabilityUploadFinalizeRequest,
	CapabilityUploadFinalize,
	CapabilityUploadMetadataRead,
	CapabilityUploadCancel,
	CapabilityUploadReadyForParseRead,
	CapabilityUploadReadyImageRead,
	CapabilityUploadWorkerProcess,
	CapabilityUploadVariantOriginRead,
	CapabilityUploadVariantOriginActivate,
	CapabilityUploadBackup,
	CapabilityUploadQuarantineResolve,
}

var uploadCapabilityProvisioningMatrix = [...]UploadCapabilityProvision{
	{
		Subject: UploadSubjectOwnerTenantAssignment,
		Kind:    UploadSubjectKindAssignment,
		Capabilities: []string{
			CapabilityUploadRequest,
			CapabilityUploadFinalizeRequest,
			CapabilityUploadMetadataRead,
			CapabilityUploadCancel,
		},
	},
	{
		Subject: UploadSubjectOperatorTenantAssignment,
		Kind:    UploadSubjectKindAssignment,
		Capabilities: []string{
			CapabilityUploadRequest,
			CapabilityUploadFinalizeRequest,
			CapabilityUploadMetadataRead,
		},
	},
	{
		Subject:      UploadSubjectServerFinalizerIdentity,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadFinalize},
	},
	{
		Subject:      UploadSubjectV2033Service,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadReadyForParseRead},
	},
	{
		Subject:      UploadSubjectV2025V2024Service,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadReadyImageRead},
	},
	{
		Subject:      UploadSubjectWorkerIdentity,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadWorkerProcess},
	},
	{
		Subject:      UploadSubjectVariantOriginIdentity,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadVariantOriginRead},
	},
	{
		Subject:      UploadSubjectVariantActivationIdentity,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadVariantOriginActivate},
	},
	{
		Subject:      UploadSubjectBackupIdentity,
		Kind:         UploadSubjectKindService,
		Capabilities: []string{CapabilityUploadBackup},
	},
	{
		Subject:       UploadSubjectSupportExactCase,
		Kind:          UploadSubjectKindExactCase,
		ExactCaseOnly: true,
		Capabilities:  []string{CapabilityUploadMetadataRead},
	},
	{
		Subject:           UploadSubjectSecurityAdminBreakGlass,
		Kind:              UploadSubjectKindBreakGlass,
		ExactCaseOnly:     true,
		AuditedBreakGlass: true,
		Capabilities: []string{
			CapabilityUploadMetadataRead,
			CapabilityUploadQuarantineResolve,
		},
	},
}

type FulfilmentCapabilitySubject string

const (
	FulfilmentSubjectOwnerTenantAssignment    FulfilmentCapabilitySubject = "owner_tenant_assignment"
	FulfilmentSubjectOperatorTenantAssignment FulfilmentCapabilitySubject = "operator_tenant_assignment"
	FulfilmentSubjectPickerTenantAssignment   FulfilmentCapabilitySubject = "picker_tenant_assignment"
	FulfilmentSubjectRiderTenantAssignment    FulfilmentCapabilitySubject = "rider_tenant_assignment"
)

// FulfilmentCapabilityProvision is provisioning input only. Runtime access
// continues to require the exact capability from the current tenant snapshot.
type FulfilmentCapabilityProvision struct {
	Subject      FulfilmentCapabilitySubject
	Capabilities []string
}

var fulfilmentCapabilityProvisioningMatrix = [...]FulfilmentCapabilityProvision{
	{
		Subject:      FulfilmentSubjectOwnerTenantAssignment,
		Capabilities: []string{CapabilityOperatorOrderRead},
	},
	{
		Subject:      FulfilmentSubjectOperatorTenantAssignment,
		Capabilities: []string{CapabilityOperatorOrderRead},
	},
	{
		Subject: FulfilmentSubjectPickerTenantAssignment,
		Capabilities: []string{
			CapabilityPickerTaskRead,
			CapabilityPickerTaskClaim,
			CapabilityPickerTaskUpdate,
			CapabilityPickerTaskPack,
		},
	},
	{
		Subject: FulfilmentSubjectRiderTenantAssignment,
		Capabilities: []string{
			CapabilityRiderDeliveryRead,
			CapabilityRiderDeliveryClaim,
			CapabilityRiderDeliveryUpdate,
			CapabilityRiderDeliveryPickup,
			CapabilityRiderDeliveryCODCollect,
			CapabilityRiderDeliveryDeliver,
			CapabilityRiderDeliveryFail,
		},
	},
}

func APIVersioningCapabilities() []string {
	return []string{
		CapabilityAPIVersioningRead,
		CapabilityAPIVersioningNamespaceWrite,
		CapabilityAPIVersioningRouteWrite,
		CapabilityAPIVersioningEmergencySunset,
		CapabilityAPIVersioningMobilePolicyWrite,
		CapabilityAPIVersioningEASRolloutWrite,
	}
}

func ImportParserCapabilities() []string {
	return []string{
		CapabilityImportParserParseStart,
		CapabilityImportParserParseRead,
		CapabilityImportParserParseRetry,
		CapabilityImportParserWorkerParse,
		CapabilityImportParserMappingSampleRead,
		CapabilityImportParserPublishHandoffRead,
		CapabilityImportParserSupportSummaryRead,
		CapabilityImportParserRawValuesRead,
	}
}

// ImportControlRoomCapabilities returns the exact V2-026 vocabulary for the
// bounded operator import milestone in stable contract order.
func ImportControlRoomCapabilities() []string {
	return append([]string(nil), importControlRoomCapabilities[:]...)
}

// ImportControlRoomCapabilityProvisioningMatrix returns a deep copy of the
// least-privilege assignment fixture. Runtime authorization still requires a
// trusted capability snapshot and tenant/outlet/object predicates.
func ImportControlRoomCapabilityProvisioningMatrix() []ImportControlRoomCapabilityProvision {
	matrix := make([]ImportControlRoomCapabilityProvision, len(importControlRoomCapabilityProvisioningMatrix))
	for index, provision := range importControlRoomCapabilityProvisioningMatrix {
		matrix[index] = provision
		matrix[index].Capabilities = append([]string(nil), provision.Capabilities...)
	}
	return matrix
}

// UploadCapabilities returns the exact V2-029 capability vocabulary in stable
// contract order. The returned slice never aliases the package registry.
func UploadCapabilities() []string {
	return append([]string(nil), uploadCapabilities[:]...)
}

// UploadCapabilityProvisioningMatrix returns a deep copy of the immutable
// least-privilege provisioning contract. Runtime authorization still requires
// the canonical capability and object predicate; this matrix grants neither.
func UploadCapabilityProvisioningMatrix() []UploadCapabilityProvision {
	matrix := make([]UploadCapabilityProvision, len(uploadCapabilityProvisioningMatrix))
	for index, provision := range uploadCapabilityProvisioningMatrix {
		matrix[index] = provision
		matrix[index].Capabilities = append([]string(nil), provision.Capabilities...)
	}
	return matrix
}

// FulfilmentCapabilityProvisioningMatrix returns a deep copy of the Phase 1
// operator, picker, and rider leaf-capability contract.
func FulfilmentCapabilityProvisioningMatrix() []FulfilmentCapabilityProvision {
	matrix := make([]FulfilmentCapabilityProvision, len(fulfilmentCapabilityProvisioningMatrix))
	for index, provision := range fulfilmentCapabilityProvisioningMatrix {
		matrix[index] = provision
		matrix[index].Capabilities = append([]string(nil), provision.Capabilities...)
	}
	return matrix
}

type Actor struct {
	ID                   string
	Type                 string
	TenantID             string
	Capabilities         []string
	MembershipTenantIDs  []string
	AssignmentObjectIDs  []string
	SupportCaseTenantIDs []string
	SupportCaseObjectIDs []string
	PlatformAdmin        bool
	TokenExpired         bool
}

func (a Actor) HasCapability(capability string) bool {
	if capability == "" || capability == "none" || capability == "public.read" || strings.HasPrefix(capability, "public.") {
		return true
	}
	if a.TokenExpired {
		return false
	}
	return slices.Contains(a.Capabilities, capability)
}

func (a Actor) HasTenantMembership(tenantID string) bool {
	return tenantID != "" && (a.TenantID == tenantID || slices.Contains(a.MembershipTenantIDs, tenantID))
}

type TenantResolutionInput struct {
	Source                 string
	AuthenticatedTenantID  string
	ObjectTenantID         string
	ProviderMappedTenantID string
	PlatformCaseTenantID   string
	WorkerSourceTenantID   string
	HeaderTenantID         string
	HeaderAllowed          bool
}

type TenantResolution struct {
	TenantID string
	Source   string
}

func ResolveTenant(input TenantResolutionInput) (TenantResolution, error) {
	source := input.Source
	if source == "" {
		source = api.TenantSourceNone
	}

	switch source {
	case api.TenantSourceNone:
		if input.HeaderTenantID != "" && !input.HeaderAllowed {
			return TenantResolution{}, ErrTenantContextAmbiguous
		}
		return TenantResolution{Source: source}, nil
	case api.TenantSourceJWTMembership:
		return resolveAuthoritative(source, input.AuthenticatedTenantID, input.HeaderTenantID, input.HeaderAllowed)
	case api.TenantSourceObjectLookup:
		return resolveAuthoritative(source, input.ObjectTenantID, input.HeaderTenantID, input.HeaderAllowed)
	case api.TenantSourceProviderMapping:
		return resolveAuthoritative(source, input.ProviderMappedTenantID, input.HeaderTenantID, false)
	case api.TenantSourcePlatformCase:
		return resolveAuthoritative(source, input.PlatformCaseTenantID, input.HeaderTenantID, input.HeaderAllowed)
	case api.TenantSourceWorkerSource:
		return resolveAuthoritative(source, input.WorkerSourceTenantID, input.HeaderTenantID, false)
	default:
		return TenantResolution{}, ErrTenantRequired
	}
}

func resolveAuthoritative(source string, tenantID string, headerTenantID string, headerAllowed bool) (TenantResolution, error) {
	if tenantID == "" {
		return TenantResolution{}, ErrTenantRequired
	}
	if headerTenantID != "" && (!headerAllowed || headerTenantID != tenantID) {
		return TenantResolution{}, ErrTenantContextAmbiguous
	}
	return TenantResolution{TenantID: tenantID, Source: source}, nil
}

func RequireCapability(actor Actor, capability string) error {
	if actor.TokenExpired {
		return ErrTokenExpired
	}
	if !actor.HasCapability(capability) {
		return ErrCapabilityMissing
	}
	return nil
}

func HashTenantHint(tenantID string) string {
	if tenantID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("tenant:" + tenantID))
	return "sha256:" + hex.EncodeToString(sum[:])
}
