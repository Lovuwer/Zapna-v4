package authz

import (
	"context"
	"errors"
	"strings"

	"github.com/zapna/core/internal/tenantscope"
)

const exactUploadObjectType = "upload"

var ErrExactUploadSupportAuthorityDenied = errors.New("exact upload support authority denied")

// ExactUploadSupportGrant is a request-local proof that the production
// resolver found one active, approved, unexpired exact-case/upload authority
// binding. Every field and the verification marker are opaque so normal actor
// snapshots, JWT claims, request decoding, and struct literals in other
// packages cannot synthesize this authority.
type ExactUploadSupportGrant struct {
	actorID    string
	caseID     string
	uploadID   string
	capability string
	scope      tenantscope.Scope
	verified   bool
}

// ExactUploadSupportAuthorityResolver is the only issuance dependency for a
// request-local grant. Plan 04 supplies the production implementation backed by
// Plan 02's database-authoritative view; errors must map to the uniform hidden
// response and never mint authority.
type ExactUploadSupportAuthorityResolver interface {
	ResolveExactUploadSupportAuthority(ctx context.Context, actorID string, caseID string, uploadID string) (tenantscope.Scope, error)
}

// ResolveExactUploadSupportGrant invokes the authoritative resolver before the
// private grant constructor. Callers cannot mint a verified grant from IDs and
// scope alone.
func ResolveExactUploadSupportGrant(
	ctx context.Context,
	resolver ExactUploadSupportAuthorityResolver,
	actorID string,
	caseID string,
	uploadID string,
) (*ExactUploadSupportGrant, error) {
	if resolver == nil || !completeExactUploadAuthorityID(actorID) ||
		!completeExactUploadAuthorityID(caseID) || !completeExactUploadAuthorityID(uploadID) {
		return nil, ErrExactUploadSupportAuthorityDenied
	}
	scope, err := resolver.ResolveExactUploadSupportAuthority(ctx, actorID, caseID, uploadID)
	if err != nil {
		return nil, ErrExactUploadSupportAuthorityDenied
	}
	grant := newResolverVerifiedExactUploadSupportGrant(actorID, caseID, uploadID, scope)
	if grant == nil {
		return nil, ErrExactUploadSupportAuthorityDenied
	}
	return grant, nil
}

func newResolverVerifiedExactUploadSupportGrant(actorID string, caseID string, uploadID string, scope tenantscope.Scope) *ExactUploadSupportGrant {
	if !completeExactUploadAuthorityID(actorID) ||
		!completeExactUploadAuthorityID(caseID) ||
		!completeExactUploadAuthorityID(uploadID) ||
		!scope.Complete() {
		return nil
	}
	return &ExactUploadSupportGrant{
		actorID:    actorID,
		caseID:     caseID,
		uploadID:   uploadID,
		capability: CapabilityUploadMetadataRead,
		scope:      scope,
		verified:   true,
	}
}

func evaluateTenantUploadScopeOrExactSupportCase(actor Actor, object Object, capability string) Decision {
	objectScope := tenantscope.Scope{
		TenantID: object.TenantID,
		StoreID:  object.StoreID,
		OutletID: object.OutletID,
	}
	if !object.Exists || object.SoftDeleted ||
		object.Type != exactUploadObjectType ||
		capability != CapabilityUploadMetadataRead ||
		!completeExactUploadAuthorityID(object.ID) ||
		!objectScope.Complete() {
		return hidden(object)
	}

	// Any case lookup context or attached grant forces the exact-case path.
	// This prevents a tenant member from injecting a case header and then
	// falling back to broad membership authority.
	if object.SupportCaseID != "" || object.ExactUploadSupportGrant != nil {
		if actor.TokenExpired || actor.Type != "platform_member" ||
			!completeExactUploadAuthorityID(object.SupportCaseID) ||
			object.ExactUploadSupportGrant == nil ||
			!object.ExactUploadSupportGrant.matches(actor.ID, object.SupportCaseID, object.ID, capability, objectScope) {
			return hidden(object)
		}
		return allow("authorization.exact_upload_support_case.allowed")
	}

	if actor.Type != "tenant_member" {
		return hidden(object)
	}
	if err := RequireCapability(actor, capability); err != nil || !actor.HasTenantMembership(object.TenantID) {
		return hidden(object)
	}
	return allow("authorization.tenant_upload_scope.allowed")
}

func (grant *ExactUploadSupportGrant) matches(actorID string, caseID string, uploadID string, capability string, scope tenantscope.Scope) bool {
	return grant != nil && grant.verified &&
		grant.actorID == actorID &&
		grant.caseID == caseID &&
		grant.uploadID == uploadID &&
		grant.capability == capability &&
		grant.scope.Matches(scope)
}

func completeExactUploadAuthorityID(value string) bool {
	trimmed := strings.TrimSpace(value)
	return trimmed != "" && trimmed == value
}
