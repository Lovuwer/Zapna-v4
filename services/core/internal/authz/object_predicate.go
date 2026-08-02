package authz

import "slices"

const (
	PredicateNone                                               = "none"
	PredicateCustomerOwnership                                  = "customer_ownership"
	PredicateOperatorTenantMembership                           = "operator_tenant_membership"
	PredicatePickerAssignment                                   = "picker_assignment"
	PredicateRiderAssignment                                    = "rider_assignment"
	PredicateOwnerCapability                                    = "owner_capability"
	PredicateSupportCaseAccess                                  = "support_case_access"
	PredicatePlatformAdminCase                                  = "platform_admin_case"
	PredicateSystemWorkerSource                                 = "system_worker_source"
	PredicateServiceTenantScope                                 = "service_tenant_scope"
	PredicateProviderServerMapping                              = "provider_server_owned_mapping"
	PredicateTenantUploadScopeOrExactSupportCase                = "tenant_upload_scope_or_exact_support_case"
	PredicateUploadOwnerUploaderPending                         = "upload_owner_uploader_pending"
	PredicateCommercialConfigurationTenantStoreOutletMembership = "commercial_configuration_tenant_store_outlet_membership"
	PredicateCatalogImportRunTenantStoreOutletMembership        = "catalog_import_run_tenant_store_outlet_membership"
)

type Object struct {
	ID                      string
	Type                    string
	TenantID                string
	StoreID                 string
	OutletID                string
	SupportCaseID           string
	ExactUploadSupportGrant *ExactUploadSupportGrant
	OwnerActorID            string
	AssignedActorID         string
	ProviderAccountRef      string
	Exists                  bool
	SoftDeleted             bool
}

type Decision struct {
	Allowed    bool
	Code       string
	AuditEvent string
	SafeDiff   map[string]any
}

func EvaluateObjectPredicate(actor Actor, object Object, capability string, predicate string) Decision {
	if predicate == PredicateTenantUploadScopeOrExactSupportCase {
		return evaluateTenantUploadScopeOrExactSupportCase(actor, object, capability)
	}
	if err := RequireCapability(actor, capability); err != nil {
		return deny(err.Error(), "authorization.capability.denied", nil)
	}
	if (!object.Exists || object.SoftDeleted) && predicate != PredicateNone {
		return hidden(object)
	}
	if object.TenantID != "" && !actor.HasTenantMembership(object.TenantID) && !actorCanCrossTenant(actor, object, predicate) {
		return hidden(object)
	}

	switch predicate {
	case "", PredicateNone:
		return allow("authorization.none.allowed")
	case PredicateCustomerOwnership:
		if object.OwnerActorID == actor.ID && (object.TenantID == "" || actor.HasTenantMembership(object.TenantID)) {
			return allow("authorization.customer_owner.allowed")
		}
	case PredicateOperatorTenantMembership:
		if actor.HasTenantMembership(object.TenantID) {
			return allow("authorization.operator_tenant.allowed")
		}
	case PredicatePickerAssignment, PredicateRiderAssignment:
		if object.AssignedActorID == actor.ID || slices.Contains(actor.AssignmentObjectIDs, object.ID) {
			return allow("authorization.assignment.allowed")
		}
	case PredicateOwnerCapability:
		if actor.HasTenantMembership(object.TenantID) {
			return allow("authorization.owner.allowed")
		}
	case PredicateUploadOwnerUploaderPending:
		if object.Type == "upload" && object.OwnerActorID == actor.ID && actor.HasTenantMembership(object.TenantID) {
			return allow("authorization.upload_owner_uploader.allowed")
		}
		return hidden(object)
	case PredicateSupportCaseAccess:
		if actorHasSupportCaseAccess(actor, object) {
			return allow("authorization.support_case.allowed")
		}
	case PredicatePlatformAdminCase:
		if actor.PlatformAdmin && actorHasSupportCaseAccess(actor, object) {
			return allow("authorization.platform_case.allowed")
		}
	case PredicateSystemWorkerSource:
		if actor.Type == "worker" && actor.HasTenantMembership(object.TenantID) {
			return allow("authorization.worker_source.allowed")
		}
	case PredicateServiceTenantScope:
		if (actor.Type == "service" || actor.Type == "worker") && actor.HasTenantMembership(object.TenantID) &&
			object.StoreID != "" && object.OutletID != "" {
			return allow("authorization.service_tenant_scope.allowed")
		}
	case PredicateCommercialConfigurationTenantStoreOutletMembership:
		if actor.HasTenantMembership(object.TenantID) && object.StoreID != "" && object.OutletID != "" {
			return allow("authorization.commercial_configuration_scope.allowed")
		}
	case PredicateCatalogImportRunTenantStoreOutletMembership:
		if actor.HasTenantMembership(object.TenantID) && object.StoreID != "" && object.OutletID != "" {
			return allow("authorization.catalog_import_scope.allowed")
		}
	case PredicateProviderServerMapping:
		if actor.Type == "provider" && object.ProviderAccountRef != "" {
			return allow("authorization.provider_mapping.allowed")
		}
	}

	return deny("permission.denied", "authorization.object.denied", map[string]any{
		"predicate": predicate,
	})
}

func actorCanCrossTenant(actor Actor, object Object, predicate string) bool {
	switch predicate {
	case PredicateProviderServerMapping:
		return actor.Type == "provider" && object.ProviderAccountRef != ""
	case PredicateSupportCaseAccess:
		return actorHasSupportCaseAccess(actor, object)
	case PredicatePlatformAdminCase:
		return actor.PlatformAdmin && actorHasSupportCaseAccess(actor, object)
	default:
		return false
	}
}

func actorHasSupportCaseAccess(actor Actor, object Object) bool {
	if !slices.Contains(actor.SupportCaseTenantIDs, object.TenantID) {
		return false
	}
	return len(actor.SupportCaseObjectIDs) == 0 || slices.Contains(actor.SupportCaseObjectIDs, object.ID)
}

func allow(event string) Decision {
	return Decision{Allowed: true, AuditEvent: event, SafeDiff: map[string]any{"authz_outcome": "allow"}}
}

func deny(code string, event string, diff map[string]any) Decision {
	if diff == nil {
		diff = map[string]any{}
	}
	diff["authz_outcome"] = "deny"
	return Decision{Code: code, AuditEvent: event, SafeDiff: diff}
}

func hidden(object Object) Decision {
	return Decision{
		Code:       "object.not_found",
		AuditEvent: "authorization.object_hidden.denied",
		SafeDiff: map[string]any{
			"authz_outcome":       "hidden_cross_tenant",
			"target_tenant_hint":  HashTenantHint(object.TenantID),
			"response_shape_code": "object.not_found",
		},
	}
}
