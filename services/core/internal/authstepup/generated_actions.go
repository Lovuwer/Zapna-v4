package authstepup

type GeneratedStepUpActionMetadata struct {
	ActionKey         string
	OwnerSpecID       string
	Capability        string
	AllowedActorTypes []ActorType
	ProofPolicy       ProofPolicy
	TTLSeconds        int
	TargetBinding     TargetBinding
	TwoPersonPolicy   TwoPersonPolicy
	RoutePatterns     []string
	AuditEvent        string
	RegistryVersion   int
}

const (
	StepUpActionAccountDelete              = "account_delete"
	StepUpActionAddressDelete              = "address_delete"
	StepUpActionComplianceQueryRun         = "compliance_query_run"
	StepUpActionCSAMEvidenceView           = "csam_evidence_view"
	StepUpActionCustomerDataExportDownload = "customer_data_export_download"
	StepUpActionCustomerDataExportOnBehalf = "customer_data_export_on_behalf"
	StepUpActionGSTNCredentialUpdate       = "gstn_credential_update" // #nosec G101 -- action key name, not credential material.
	StepUpActionLegalHoldWrite             = "legal_hold_write"
	StepUpActionNetworkPolicyChange        = "network_policy_change"
	StepUpActionPaymentMethodRemove        = "payment_method_remove"
	StepUpActionPayoutConfigChange         = "payout_config_change"
	StepUpActionPhoneNumberChangeCommit    = "phone_number_change_commit"
	StepUpActionPlatformConfigPricingWrite = "platform_config_pricing_write"
	StepUpActionRiskListWrite              = "risk_list_write"
	StepUpActionSessionLogoutAll           = "session_logout_all"
	StepUpActionSessionReadAny             = "session_read_any"
	StepUpActionSessionRevokeAny           = "session_revoke_any"
	StepUpActionSupportRecoveryRiskUnlock  = "support_recovery_risk_unlock"
	StepUpActionTeamMemberSuspend          = "team_member_suspend"
	StepUpActionTenantDataExportDownload   = "tenant_data_export_download"
	StepUpActionTwoPersonApprove           = "two_person_approve"
	StepUpActionV2029UploadDisasterRestore = "v2_029_upload_disaster_restore"
	StepUpActionV2029UploadSupportCaseBind = "v2_029_upload_support_case_bind"
)

var generatedStepUpActionKeys = []string{
	StepUpActionAccountDelete,
	StepUpActionAddressDelete,
	StepUpActionComplianceQueryRun,
	StepUpActionCSAMEvidenceView,
	StepUpActionCustomerDataExportDownload,
	StepUpActionCustomerDataExportOnBehalf,
	StepUpActionGSTNCredentialUpdate,
	StepUpActionLegalHoldWrite,
	StepUpActionNetworkPolicyChange,
	StepUpActionPaymentMethodRemove,
	StepUpActionPayoutConfigChange,
	StepUpActionPhoneNumberChangeCommit,
	StepUpActionPlatformConfigPricingWrite,
	StepUpActionRiskListWrite,
	StepUpActionSessionLogoutAll,
	StepUpActionSessionReadAny,
	StepUpActionSessionRevokeAny,
	StepUpActionSupportRecoveryRiskUnlock,
	StepUpActionTeamMemberSuspend,
	StepUpActionTenantDataExportDownload,
	StepUpActionTwoPersonApprove,
	StepUpActionV2029UploadDisasterRestore,
	StepUpActionV2029UploadSupportCaseBind,
}

var GeneratedStepUpActions = map[string]GeneratedStepUpActionMetadata{
	StepUpActionAccountDelete: {
		ActionKey:         StepUpActionAccountDelete,
		OwnerSpecID:       "V2-027",
		Capability:        "customer.account.delete",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionPaymentMethodRemove: {
		ActionKey:         StepUpActionPaymentMethodRemove,
		OwnerSpecID:       "V2-012",
		Capability:        "customer.payment_method.delete",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me/payment-methods/{token_id}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionAddressDelete: {
		ActionKey:         StepUpActionAddressDelete,
		OwnerSpecID:       "V2-010",
		Capability:        "customer.address.delete",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me/addresses/{address_id}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionPhoneNumberChangeCommit: {
		ActionKey:         StepUpActionPhoneNumberChangeCommit,
		OwnerSpecID:       "V2-055",
		Capability:        "customer.phone.change",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOldAndNewPhoneDevice,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/users/me/phone-change/{request_id}/commit"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionSupportRecoveryRiskUnlock: {
		ActionKey:         StepUpActionSupportRecoveryRiskUnlock,
		OwnerSpecID:       "V2-026/V2-055",
		Capability:        "support.auth_recovery.risk_unlock",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionPayoutConfigChange: {
		ActionKey:         StepUpActionPayoutConfigChange,
		OwnerSpecID:       "V2-030",
		Capability:        "tenant.payout_config.write",
		AllowedActorTypes: []ActorType{ActorTypeTenantMember, ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingTenant,
		TwoPersonPolicy:   TwoPersonPolicyConditionalByPayload,
		RoutePatterns:     []string{"PUT /v1/tenants/{tenant_id}/payout-config"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionPlatformConfigPricingWrite: {
		ActionKey:         StepUpActionPlatformConfigPricingWrite,
		OwnerSpecID:       "V2-030/V2-039",
		Capability:        "platform.config.pricing.write",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"PUT /v1/platform/config/pricing/{key}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionTeamMemberSuspend: {
		ActionKey:         StepUpActionTeamMemberSuspend,
		OwnerSpecID:       "V2-030",
		Capability:        "platform.team.suspend",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        180,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyConditionalByPayload,
		RoutePatterns:     []string{"POST /v1/platform/team/{member_id}/suspend"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionTwoPersonApprove: {
		ActionKey:         StepUpActionTwoPersonApprove,
		OwnerSpecID:       "V2-030",
		Capability:        "governance.approval.approve",
		AllowedActorTypes: []ActorType{ActorTypeTenantMember, ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/platform/admin-requests/{request_id}/approve"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionRiskListWrite: {
		ActionKey:         StepUpActionRiskListWrite,
		OwnerSpecID:       "V2-043",
		Capability:        "risk.list.write",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyConditionalByPayload,
		RoutePatterns:     []string{"POST /v1/admin/risk/lists/{list_id}/entries"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionLegalHoldWrite: {
		ActionKey:         StepUpActionLegalHoldWrite,
		OwnerSpecID:       "V2-052",
		Capability:        "legal_hold.write",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/admin/legal-holds"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionComplianceQueryRun: {
		ActionKey:         StepUpActionComplianceQueryRun,
		OwnerSpecID:       "V2-052",
		Capability:        "compliance.query.run",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/admin/compliance/queries"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionCustomerDataExportDownload: {
		ActionKey:         StepUpActionCustomerDataExportDownload,
		OwnerSpecID:       "V2-053",
		Capability:        "customer.data_export.download",
		AllowedActorTypes: []ActorType{ActorTypeCustomer},
		ProofPolicy:       ProofPolicyCustomerOTPDevice,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/users/me/data-exports/{export_id}/download-session"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionSessionLogoutAll: {
		ActionKey:         StepUpActionSessionLogoutAll,
		OwnerSpecID:       "V2-026",
		Capability:        "auth.session.logout_all_own",
		AllowedActorTypes: []ActorType{ActorTypeCustomer, ActorTypeTenantMember, ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyCustomerOrStaffStrong,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingActor,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"POST /v1/auth/logout-all", "DELETE /v1/auth/sessions/{session_id}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionSessionReadAny: {
		ActionKey:         StepUpActionSessionReadAny,
		OwnerSpecID:       "V2-026",
		Capability:        "auth.session.read_any",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"GET /v1/auth/sessions"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionSessionRevokeAny: {
		ActionKey:         StepUpActionSessionRevokeAny,
		OwnerSpecID:       "V2-026",
		Capability:        "auth.session.revoke_any",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/auth/sessions/{session_id}", "POST /v1/auth/logout-all"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionCustomerDataExportOnBehalf: {
		ActionKey:         StepUpActionCustomerDataExportOnBehalf,
		OwnerSpecID:       "V2-053",
		Capability:        "dpo.customer_export.on_behalf",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/admin/customer-data-exports/{request_id}/approve"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionTenantDataExportDownload: {
		ActionKey:         StepUpActionTenantDataExportDownload,
		OwnerSpecID:       "V2-061",
		Capability:        "tenant.data_export.download",
		AllowedActorTypes: []ActorType{ActorTypeTenantMember, ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/operator/tenant-exports/{export_id}/download-session"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionCSAMEvidenceView: {
		ActionKey:         StepUpActionCSAMEvidenceView,
		OwnerSpecID:       "V2-022",
		Capability:        "trust_safety.evidence.view",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        60,
		TargetBinding:     TargetBindingCase,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"POST /v1/admin/trust-safety/evidence/{case_id}/view-session"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionGSTNCredentialUpdate: {
		ActionKey:         StepUpActionGSTNCredentialUpdate,
		OwnerSpecID:       "V2-040",
		Capability:        "tenant.gstn_credentials.write",
		AllowedActorTypes: []ActorType{ActorTypeTenantMember},
		ProofPolicy:       ProofPolicyStaffTOTPOrWebAuthn,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingTenant,
		TwoPersonPolicy:   TwoPersonPolicyConditionalByPayload,
		RoutePatterns:     []string{"PUT /v1/operator/gstn-credentials"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionNetworkPolicyChange: {
		ActionKey:         StepUpActionNetworkPolicyChange,
		OwnerSpecID:       "V2-030",
		Capability:        "platform.network_policy.write",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"PUT /v1/admin/network-policy/{policy_id}"},
		AuditEvent:        string(EventAuthStepUpDenied),
		RegistryVersion:   1,
	},
	StepUpActionV2029UploadSupportCaseBind: {
		ActionKey:         StepUpActionV2029UploadSupportCaseBind,
		OwnerSpecID:       "V2-029",
		Capability:        "upload.metadata_read",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"CLI upload-access-provision bind"},
		AuditEvent:        string(EventAuthStepUpConsumed),
		RegistryVersion:   1,
	},
	StepUpActionV2029UploadDisasterRestore: {
		ActionKey:         StepUpActionV2029UploadDisasterRestore,
		OwnerSpecID:       "V2-029",
		Capability:        "upload.backup",
		AllowedActorTypes: []ActorType{ActorTypePlatformMember},
		ProofPolicy:       ProofPolicyStaffStrongPlusTwoPerson,
		TTLSeconds:        120,
		TargetBinding:     TargetBindingResource,
		TwoPersonPolicy:   TwoPersonPolicyRequired,
		RoutePatterns:     []string{"CLI upload-recovery restore apply"},
		AuditEvent:        string(EventAuthStepUpConsumed),
		RegistryVersion:   1,
	},
}

func GeneratedStepUpActionKeys() []string {
	return append([]string(nil), generatedStepUpActionKeys...)
}

func GeneratedStepUpActionMetadataByKey(actionKey string) (GeneratedStepUpActionMetadata, bool) {
	action, ok := GeneratedStepUpActions[actionKey]
	return action, ok
}
