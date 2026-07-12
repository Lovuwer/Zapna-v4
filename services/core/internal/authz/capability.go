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
)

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
