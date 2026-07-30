package authstepup

import (
	"slices"
	"strings"
	"testing"

	"github.com/zapna/core/internal/db"
)

func TestRegistryRowsMatchCanonicalGeneratedMetadata(t *testing.T) {
	rows := expectedStepUpRegistryRows()
	if got, want := len(rows), 29; got != want {
		t.Fatalf("registry row count = %d, want %d", got, want)
	}

	seen := map[string]struct{}{}
	for _, row := range rows {
		if _, exists := seen[row.ActionKey]; exists {
			t.Fatalf("duplicate action key %q", row.ActionKey)
		}
		seen[row.ActionKey] = struct{}{}
		if err := ValidateStepUpAction(row); err != nil {
			t.Fatalf("ValidateStepUpAction(%s): %v", row.ActionKey, err)
		}
		if row.Enabled {
			t.Fatalf("initial row %s enabled = true, want false", row.ActionKey)
		}
		if row.EnforcementMode != EnforcementModeShadow {
			t.Fatalf("initial row %s enforcement = %q, want shadow", row.ActionKey, row.EnforcementMode)
		}
		if row.RegistryVersion != 1 {
			t.Fatalf("initial row %s registry_version = %d, want 1", row.ActionKey, row.RegistryVersion)
		}
	}

	for _, blocked := range blockedStepUpActionKeys() {
		if _, exists := seen[blocked]; exists {
			t.Fatalf("blocked action key %q must not be active", blocked)
		}
	}
}

func TestImportControlRoomProtectedActionMetadataIsExact(t *testing.T) {
	tests := []struct {
		actionKey  string
		owner      string
		capability string
		route      string
	}{
		{StepUpActionMappingProfileActivate, "V2-035", "mapping.profile.activate", "POST /v1/mapping/profiles/{mapping_profile_id}/activate"},
		{StepUpActionMappingProfileRevoke, "V2-035", "mapping.profile.revoke", "POST /v1/mapping/profiles/{mapping_profile_id}/revoke"},
		{StepUpActionCatalogImportApprove, "V2-025", "catalog.import.approve", "POST /v1/catalog-import/runs/{import_run_id}/approve"},
		{StepUpActionCatalogImportApply, "V2-025", "catalog.import.apply", "POST /v1/catalog-import/runs/{import_run_id}/apply"},
		{StepUpActionCatalogImportRepair, "V2-025", "catalog.import.repair", "POST /v1/catalog-import/runs/{import_run_id}/repair"},
		{StepUpActionCommercialConfigurationActivate, "V2-039", "commercial.configuration.activate", "POST /v1/operator/commercial-configuration/activations"},
	}
	for _, test := range tests {
		t.Run(test.actionKey, func(t *testing.T) {
			row := registryRowByKey(t, test.actionKey)
			if row.OwnerSpecID != test.owner ||
				row.Capability != test.capability ||
				!slices.Equal(row.AllowedActorTypes, []ActorType{ActorTypeTenantMember}) ||
				row.ProofPolicy != ProofPolicyStaffTOTPOrWebAuthn ||
				row.TTLSeconds != 120 ||
				row.TargetBinding != TargetBindingResource ||
				row.TwoPersonPolicy != TwoPersonPolicyNotRequired ||
				!slices.Equal(row.RoutePatterns, []string{test.route}) ||
				row.AuditEvent != string(EventAuthStepUpDenied) ||
				row.RegistryVersion != 1 {
				t.Fatalf("protected action metadata drifted: %#v", row)
			}
			if row.Enabled || row.EnforcementMode != EnforcementModeShadow {
				t.Fatalf("protected action must seed disabled/shadow: %#v", row)
			}
			if decision := row.EvaluateChallengeCreation(ActorTypeTenantMember, "POST /v1/wrong"); decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
				t.Fatalf("route/action mismatch decision = %#v", decision)
			}
			if decision := row.EvaluateChallengeCreation(ActorTypePlatformMember, test.route); decision.Allowed || decision.Code != CodePermissionDenied {
				t.Fatalf("wrong actor decision = %#v", decision)
			}
		})
	}
}

func TestV2029UploadSupportBindRegistryMetadata(t *testing.T) {
	row := registryRowByKey(t, StepUpActionV2029UploadSupportCaseBind)
	if row.OwnerSpecID != "V2-029" ||
		row.Capability != "upload.metadata_read" ||
		!slices.Equal(row.AllowedActorTypes, []ActorType{ActorTypePlatformMember}) ||
		row.ProofPolicy != ProofPolicyStaffStrongPlusTwoPerson ||
		row.TTLSeconds != 120 ||
		row.TargetBinding != TargetBindingResource ||
		row.TwoPersonPolicy != TwoPersonPolicyRequired ||
		!slices.Equal(row.RoutePatterns, []string{"CLI upload-access-provision bind"}) ||
		row.AuditEvent != string(EventAuthStepUpConsumed) ||
		row.RegistryVersion != 1 {
		t.Fatalf("V2-029 support bind metadata drifted: %#v", row)
	}
	if row.Enabled || row.EnforcementMode != EnforcementModeShadow {
		t.Fatalf("V2-029 support bind must seed disabled/shadow: %#v", row)
	}
}

func TestValidateStepUpActionRejectsNonAllowlistedRegistryAuditEvent(t *testing.T) {
	row := expectedRegistryRow("test_audit_event", "V2-026", "auth.test", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/test")
	row.AuditEvent = "auth.registry.unlisted"
	if err := ValidateStepUpAction(row); err == nil || !strings.Contains(err.Error(), "audit event") {
		t.Fatalf("ValidateStepUpAction() error = %v, want non-allowlisted audit event rejection", err)
	}
}

func TestStepUpActionFromDBRejectsUnknownAndStableMetadataDrift(t *testing.T) {
	tests := []struct {
		name    string
		row     db.AuthStepUpAction
		wantErr string
	}{
		{
			name: "unknown action",
			row: db.AuthStepUpAction{
				ActionKey:         "unregistered_action",
				OwnerSpecID:       "V2-999",
				Capability:        "unknown.write",
				AllowedActorTypes: []string{"platform_member"},
				ProofPolicy:       "staff_totp_or_webauthn",
				TTLSeconds:        120,
				TargetBinding:     "resource",
				TwoPersonPolicy:   "not_required",
				RoutePatterns:     []string{"POST /v1/unknown"},
				AuditEvent:        "auth.step_up.denied",
				EnforcementMode:   "shadow",
				RegistryVersion:   1,
			},
			wantErr: "generated metadata",
		},
		{
			name: "capability drift",
			row: func() db.AuthStepUpAction {
				row := generatedActionDBRow(StepUpActionAccountDelete)
				row.Capability = "customer.account.unsafe"
				return row
			}(),
			wantErr: "stable metadata",
		},
		{
			name: "HTTP attached to non-HTTP operation",
			row: db.AuthStepUpAction{
				ActionKey:         StepUpActionV2029UploadSupportCaseBind,
				OwnerSpecID:       "V2-029",
				Capability:        "upload.metadata_read",
				AllowedActorTypes: []string{"platform_member"},
				ProofPolicy:       "staff_strong_plus_two_person",
				TTLSeconds:        120,
				TargetBinding:     "resource",
				TwoPersonPolicy:   "required",
				RoutePatterns:     []string{"POST /v1/uploads/{upload_id}/support-bind"},
				AuditEvent:        "auth.step_up.consumed",
				EnforcementMode:   "shadow",
				RegistryVersion:   1,
			},
			wantErr: "stable metadata",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := stepUpActionFromDB(test.row); err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("stepUpActionFromDB() error = %v, want containing %q", err, test.wantErr)
			}
		})
	}
}

func TestStepUpActionFromDBAllowsMutableActivationMetadata(t *testing.T) {
	row := generatedActionDBRow(StepUpActionAccountDelete)
	row.Enabled = true
	row.EnforcementMode = string(EnforcementModeEnforce)

	action, err := stepUpActionFromDB(row)
	if err != nil {
		t.Fatalf("stepUpActionFromDB() error = %v", err)
	}
	if !action.Enabled || action.EnforcementMode != EnforcementModeEnforce {
		t.Fatalf("mutable activation metadata was not preserved: %#v", action)
	}
}

func TestProofPolicySemantics(t *testing.T) {
	valid := []ProofPolicy{
		ProofPolicyCustomerOTPDevice,
		ProofPolicyCustomerOldAndNewPhoneDevice,
		ProofPolicyStaffTOTPOrWebAuthn,
		ProofPolicyStaffStrongPlusTwoPerson,
		ProofPolicyCustomerOrStaffStrong,
	}
	for _, policy := range valid {
		if !ValidProofPolicy(policy) {
			t.Fatalf("proof policy %q should be valid", policy)
		}
	}
	if ValidProofPolicy("sms_staff_admin") {
		t.Fatalf("SMS-only staff proof must not be a valid proof policy")
	}
}

func TestTwoPersonPolicySemantics(t *testing.T) {
	for _, policy := range []TwoPersonPolicy{
		TwoPersonPolicyNotRequired,
		TwoPersonPolicyRequired,
		TwoPersonPolicyConditionalByPayload,
	} {
		if !ValidTwoPersonPolicy(policy) {
			t.Fatalf("two-person policy %q should be valid", policy)
		}
	}

	row := registryRowByKey(t, StepUpActionSupportRecoveryRiskUnlock)
	if !row.RequiresTwoPersonApproval() {
		t.Fatalf("support_recovery_risk_unlock must require two-person approval")
	}
	if registryRowByKey(t, StepUpActionAccountDelete).RequiresTwoPersonApproval() {
		t.Fatalf("account_delete should not require two-person approval")
	}
	if !registryRowByKey(t, StepUpActionPayoutConfigChange).MayRequireTwoPersonApproval() {
		t.Fatalf("payout_config_change must allow conditional two-person approval")
	}
}

func TestRegistryDisabledAndShadowRowsFailClosed(t *testing.T) {
	for _, row := range expectedStepUpRegistryRows() {
		t.Run(row.ActionKey, func(t *testing.T) {
			challenge := row.EvaluateChallengeCreation(row.AllowedActorTypes[0], row.RoutePatterns[0])
			if challenge.Allowed || challenge.Code != CodeStepUpActionDisabled {
				t.Fatalf("disabled row challenge decision = %#v", challenge)
			}

			mutation := row.EvaluateProductionMutation(row.RoutePatterns[0])
			if mutation.Allowed || mutation.Code != CodeStepUpActionDisabled {
				t.Fatalf("shadow row production mutation decision = %#v", mutation)
			}
		})
	}
}

func TestRegistryEnforceRowAllowsOnlyMatchingActorsAndRoutes(t *testing.T) {
	row := registryRowByKey(t, StepUpActionSessionLogoutAll)
	row.Enabled = true
	row.EnforcementMode = EnforcementModeEnforce

	if decision := row.EvaluateChallengeCreation(ActorTypeCustomer, "POST /v1/auth/logout-all"); !decision.Allowed {
		t.Fatalf("matching customer challenge denied: %#v", decision)
	}
	if decision := row.EvaluateChallengeCreation(ActorTypeService, "POST /v1/auth/logout-all"); decision.Allowed || decision.Code != CodePermissionDenied {
		t.Fatalf("unsupported actor decision = %#v", decision)
	}
	if decision := row.EvaluateProductionMutation("DELETE /v1/users/me"); decision.Allowed || decision.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("route mismatch decision = %#v", decision)
	}
}

func registryRowByKey(t *testing.T, key string) StepUpAction {
	t.Helper()
	rows := expectedStepUpRegistryRows()
	index := slices.IndexFunc(rows, func(row StepUpAction) bool {
		return row.ActionKey == key
	})
	if index < 0 {
		t.Fatalf("test registry row %s missing", key)
	}
	return rows[index]
}

func expectedStepUpRegistryRows() []StepUpAction {
	rows := expectedV2026BaseStepUpRegistryRows()
	return append(rows,
		expectedRegistryRow(StepUpActionCatalogImportApply, "V2-025", "catalog.import.apply", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/catalog-import/runs/{import_run_id}/apply"),
		expectedRegistryRow(StepUpActionCatalogImportApprove, "V2-025", "catalog.import.approve", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/catalog-import/runs/{import_run_id}/approve"),
		expectedRegistryRow(StepUpActionCatalogImportRepair, "V2-025", "catalog.import.repair", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/catalog-import/runs/{import_run_id}/repair"),
		expectedRegistryRow(StepUpActionCommercialConfigurationActivate, "V2-039", "commercial.configuration.activate", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/operator/commercial-configuration/activations"),
		expectedRegistryRow(StepUpActionMappingProfileActivate, "V2-035", "mapping.profile.activate", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/mapping/profiles/{mapping_profile_id}/activate"),
		expectedRegistryRow(StepUpActionMappingProfileRevoke, "V2-035", "mapping.profile.revoke", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/mapping/profiles/{mapping_profile_id}/revoke"),
		StepUpAction{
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
			Enabled:           false,
			EnforcementMode:   EnforcementModeShadow,
			RegistryVersion:   1,
		},
		StepUpAction{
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
			Enabled:           false,
			EnforcementMode:   EnforcementModeShadow,
			RegistryVersion:   1,
		},
	)
}

func expectedV2026BaseStepUpRegistryRows() []StepUpAction {
	return []StepUpAction{
		expectedRegistryRow(StepUpActionAccountDelete, "V2-027", "customer.account.delete", []ActorType{ActorTypeCustomer}, ProofPolicyCustomerOTPDevice, 180, TargetBindingActor, TwoPersonPolicyNotRequired, "DELETE /v1/users/me"),
		expectedRegistryRow(StepUpActionPaymentMethodRemove, "V2-012", "customer.payment_method.delete", []ActorType{ActorTypeCustomer}, ProofPolicyCustomerOTPDevice, 180, TargetBindingResource, TwoPersonPolicyNotRequired, "DELETE /v1/users/me/payment-methods/{token_id}"),
		expectedRegistryRow(StepUpActionAddressDelete, "V2-010", "customer.address.delete", []ActorType{ActorTypeCustomer}, ProofPolicyCustomerOTPDevice, 180, TargetBindingResource, TwoPersonPolicyNotRequired, "DELETE /v1/users/me/addresses/{address_id}"),
		expectedRegistryRow(StepUpActionPhoneNumberChangeCommit, "V2-055", "customer.phone.change", []ActorType{ActorTypeCustomer}, ProofPolicyCustomerOldAndNewPhoneDevice, 120, TargetBindingActor, TwoPersonPolicyNotRequired, "POST /v1/users/me/phone-change/{request_id}/commit"),
		expectedRegistryRow(StepUpActionSupportRecoveryRiskUnlock, "V2-026/V2-055", "support.auth_recovery.risk_unlock", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingCase, TwoPersonPolicyRequired, "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock"),
		expectedRegistryRow(StepUpActionPayoutConfigChange, "V2-030", "tenant.payout_config.write", []ActorType{ActorTypeTenantMember, ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingTenant, TwoPersonPolicyConditionalByPayload, "PUT /v1/tenants/{tenant_id}/payout-config"),
		expectedRegistryRow(StepUpActionPlatformConfigPricingWrite, "V2-030/V2-039", "platform.config.pricing.write", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingResource, TwoPersonPolicyRequired, "PUT /v1/platform/config/pricing/{key}"),
		expectedRegistryRow(StepUpActionTeamMemberSuspend, "V2-030", "platform.team.suspend", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 180, TargetBindingResource, TwoPersonPolicyConditionalByPayload, "POST /v1/platform/team/{member_id}/suspend"),
		expectedRegistryRow(StepUpActionTwoPersonApprove, "V2-030", "governance.approval.approve", []ActorType{ActorTypeTenantMember, ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/platform/admin-requests/{request_id}/approve"),
		expectedRegistryRow(StepUpActionRiskListWrite, "V2-043", "risk.list.write", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingResource, TwoPersonPolicyConditionalByPayload, "POST /v1/admin/risk/lists/{list_id}/entries"),
		expectedRegistryRow(StepUpActionLegalHoldWrite, "V2-052", "legal_hold.write", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingCase, TwoPersonPolicyRequired, "POST /v1/admin/legal-holds"),
		expectedRegistryRow(StepUpActionComplianceQueryRun, "V2-052", "compliance.query.run", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingCase, TwoPersonPolicyRequired, "POST /v1/admin/compliance/queries"),
		expectedRegistryRow(StepUpActionCustomerDataExportDownload, "V2-053", "customer.data_export.download", []ActorType{ActorTypeCustomer}, ProofPolicyCustomerOTPDevice, 120, TargetBindingResource, TwoPersonPolicyNotRequired, "POST /v1/users/me/data-exports/{export_id}/download-session"),
		expectedRegistryRow(StepUpActionSessionLogoutAll, "V2-026", "auth.session.logout_all_own", []ActorType{ActorTypeCustomer, ActorTypeTenantMember, ActorTypePlatformMember}, ProofPolicyCustomerOrStaffStrong, 120, TargetBindingActor, TwoPersonPolicyNotRequired, "POST /v1/auth/logout-all", "DELETE /v1/auth/sessions/{session_id}"),
		expectedRegistryRow(StepUpActionSessionReadAny, "V2-026", "auth.session.read_any", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingCase, TwoPersonPolicyNotRequired, "GET /v1/auth/sessions"),
		expectedRegistryRow(StepUpActionSessionRevokeAny, "V2-026", "auth.session.revoke_any", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingCase, TwoPersonPolicyNotRequired, "DELETE /v1/auth/sessions/{session_id}", "POST /v1/auth/logout-all"),
		expectedRegistryRow(StepUpActionCustomerDataExportOnBehalf, "V2-053", "dpo.customer_export.on_behalf", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingCase, TwoPersonPolicyRequired, "POST /v1/admin/customer-data-exports/{request_id}/approve"),
		expectedRegistryRow(StepUpActionTenantDataExportDownload, "V2-061", "tenant.data_export.download", []ActorType{ActorTypeTenantMember, ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingResource, TwoPersonPolicyRequired, "POST /v1/operator/tenant-exports/{export_id}/download-session"),
		expectedRegistryRow(StepUpActionCSAMEvidenceView, "V2-022", "trust_safety.evidence.view", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 60, TargetBindingCase, TwoPersonPolicyRequired, "POST /v1/admin/trust-safety/evidence/{case_id}/view-session"),
		expectedRegistryRow(StepUpActionGSTNCredentialUpdate, "V2-040", "tenant.gstn_credentials.write", []ActorType{ActorTypeTenantMember}, ProofPolicyStaffTOTPOrWebAuthn, 120, TargetBindingTenant, TwoPersonPolicyConditionalByPayload, "PUT /v1/operator/gstn-credentials"),
		expectedRegistryRow(StepUpActionNetworkPolicyChange, "V2-030", "platform.network_policy.write", []ActorType{ActorTypePlatformMember}, ProofPolicyStaffStrongPlusTwoPerson, 120, TargetBindingResource, TwoPersonPolicyRequired, "PUT /v1/admin/network-policy/{policy_id}"),
	}
}

func generatedActionDBRow(actionKey string) db.AuthStepUpAction {
	metadata := GeneratedStepUpActions[actionKey]
	actors := make([]string, 0, len(metadata.AllowedActorTypes))
	for _, actor := range metadata.AllowedActorTypes {
		actors = append(actors, string(actor))
	}
	return db.AuthStepUpAction{
		ActionKey:         metadata.ActionKey,
		OwnerSpecID:       metadata.OwnerSpecID,
		Capability:        metadata.Capability,
		AllowedActorTypes: actors,
		ProofPolicy:       string(metadata.ProofPolicy),
		TTLSeconds:        int32(metadata.TTLSeconds),
		TargetBinding:     string(metadata.TargetBinding),
		TwoPersonPolicy:   string(metadata.TwoPersonPolicy),
		RoutePatterns:     append([]string(nil), metadata.RoutePatterns...),
		AuditEvent:        metadata.AuditEvent,
		Enabled:           false,
		EnforcementMode:   string(EnforcementModeShadow),
		RegistryVersion:   int32(metadata.RegistryVersion),
	}
}

func expectedRegistryRow(actionKey string, owner string, capability string, actors []ActorType, proof ProofPolicy, ttl int, binding TargetBinding, twoPerson TwoPersonPolicy, routes ...string) StepUpAction {
	return StepUpAction{
		ActionKey:         actionKey,
		OwnerSpecID:       owner,
		Capability:        capability,
		AllowedActorTypes: actors,
		ProofPolicy:       proof,
		TTLSeconds:        ttl,
		TargetBinding:     binding,
		TwoPersonPolicy:   twoPerson,
		RoutePatterns:     append([]string(nil), routes...),
		AuditEvent:        string(EventAuthStepUpDenied),
		Enabled:           false,
		EnforcementMode:   EnforcementModeShadow,
		RegistryVersion:   1,
	}
}

func blockedStepUpActionKeys() []string {
	return []string{
		"account_merge",
		"dpdp_erasure_request",
		"dpdp_export_request",
		"dpdp_export_download",
		"dpdp_dpo_approve",
		"dpdp_job_replay",
	}
}
