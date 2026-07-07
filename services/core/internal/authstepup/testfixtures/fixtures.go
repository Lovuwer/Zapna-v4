package testfixtures

import (
	"context"
	"fmt"
	"slices"
	"sync/atomic"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
)

type PermissionMatrixRow struct {
	Name                      string
	Surface                   string
	RoutePattern              string
	ActionKey                 string
	Capability                string
	ActorTypes                []authstepup.ActorType
	ProofPolicy               authstepup.ProofPolicy
	TargetBinding             authstepup.TargetBinding
	TwoPersonPolicy           authstepup.TwoPersonPolicy
	RequiresCaseCapability    bool
	RequiresTenantBinding     bool
	RequiresFreshProof        bool
	RequiresAudit             bool
	ExpectedAuditEvent        string
	ExpectedDenialCodes       []string
	RegistryMigrationOwner    string
	RegistryRouteDiffRequired bool
}

type NegativeCase struct {
	Name                 string
	ExpectedProblemCode  string
	ExpectedAuditEvent   string
	Control              string
	RequiresDurableStore bool
}

type ConcurrencyCase struct {
	Name                string
	Invariant           string
	RequiresPostgres    bool
	RequiresRedis       bool
	ExpectedObservation string
}

type ContractCase struct {
	Name               string
	Endpoint           string
	SuccessShape       string
	StableProblemCodes []string
	IdempotencyScope   string
}

type E2ESmokeCase struct {
	Scenario            string
	RequiredAuditEvent  string
	RequiredProblemCode string
	MaxTimingDeltaMS    int
}

type ClientSecurityCase struct {
	Name             string
	RejectedRawField string
	ExpectedOutcome  string
}

func PermissionMatrixRows() []PermissionMatrixRow {
	return []PermissionMatrixRow{
		{
			Name:                "login_proof_request",
			Surface:             "POST /v1/auth/otp/send",
			RoutePattern:        "POST /v1/auth/otp/send",
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeCustomer, authstepup.ActorTypeTenantMember, authstepup.ActorTypePlatformMember},
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthOTPRequested),
			ExpectedDenialCodes: []string{"auth.rate_limited", authstepup.CodeProviderUnavailableFailClosed, authstepup.CodeSIMSwapRisk, authstepup.CodeRecycledNumberRisk},
		},
		{
			Name:                "identity_context",
			Surface:             "POST /v1/auth/session/context",
			RoutePattern:        "POST /v1/auth/session/context",
			Capability:          authstepup.CapabilityAuthSessionContext,
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeCustomer, authstepup.ActorTypeTenantMember, authstepup.ActorTypePlatformMember},
			RequiresAudit:       true,
			ExpectedAuditEvent:  authstepup.AuditEventIdentityAdapterValidated,
			ExpectedDenialCodes: []string{authstepup.CodeIdentitySessionInvalid, authstepup.CodeIdentityAdapterUnavailable, authstepup.CodeIdentityReauthentication, authstepup.CodeDeviceRiskLocked},
		},
		{
			Name:                "challenge_create",
			Surface:             "POST /v1/auth/step-up/challenges",
			RoutePattern:        authstepup.DefaultStepUpChallengePath,
			ActionKey:           authstepup.StepUpActionAccountDelete,
			Capability:          "customer.account.delete",
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeCustomer},
			ProofPolicy:         authstepup.ProofPolicyCustomerOTPDevice,
			TargetBinding:       authstepup.TargetBindingActor,
			RequiresFreshProof:  false,
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthStepUpChallengeCreated),
			ExpectedDenialCodes: []string{authstepup.CodeCapabilityDenied, authstepup.CodeStepUpActionDisabled, authstepup.CodeStepUpTargetNotOwned, authstepup.CodeDeviceRiskLocked},
		},
		{
			Name:                "proof_verify",
			Surface:             "POST /v1/auth/step-up/challenges/{challenge_id}/verify",
			RoutePattern:        authstepup.DefaultStepUpChallengeVerifyPath,
			ActionKey:           authstepup.StepUpActionAccountDelete,
			Capability:          "customer.account.delete",
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeCustomer},
			ProofPolicy:         authstepup.ProofPolicyCustomerOTPDevice,
			TargetBinding:       authstepup.TargetBindingActor,
			RequiresFreshProof:  true,
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthStepUpProofVerified),
			ExpectedDenialCodes: []string{authstepup.CodeStepUpFreshProofRequired, authstepup.CodeStepUpNonceMismatch, authstepup.CodeStepUpProofInvalid},
		},
		{
			Name:                "token_consume",
			Surface:             "shared protected route guard",
			RoutePattern:        "DELETE /v1/users/me/payment-methods/{token_id}",
			ActionKey:           authstepup.StepUpActionPaymentMethodRemove,
			Capability:          "customer.payment_method.delete",
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeCustomer},
			ProofPolicy:         authstepup.ProofPolicyCustomerOTPDevice,
			TargetBinding:       authstepup.TargetBindingResource,
			RequiresFreshProof:  true,
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthStepUpConsumed),
			ExpectedDenialCodes: []string{authstepup.CodeStepUpTokenConsumed, authstepup.CodeStepUpTokenExpired, authstepup.CodeStepUpTargetMismatch},
		},
		{
			Name:                "two_person_approval",
			Surface:             "POST /v1/platform/admin-requests/{request_id}/approve",
			RoutePattern:        "POST /v1/platform/admin-requests/{request_id}/approve",
			ActionKey:           authstepup.StepUpActionTwoPersonApprove,
			Capability:          authstepup.CapabilityGovernanceApprovalApprove,
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypeTenantMember, authstepup.ActorTypePlatformMember},
			ProofPolicy:         authstepup.ProofPolicyStaffTOTPOrWebAuthn,
			TargetBinding:       authstepup.TargetBindingResource,
			TwoPersonPolicy:     authstepup.TwoPersonPolicyNotRequired,
			RequiresFreshProof:  true,
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthTwoPersonApproved),
			ExpectedDenialCodes: []string{authstepup.CodeTwoPersonSameActorDenied, authstepup.CodeStepUpProofInvalid, authstepup.CodeCapabilityDenied},
		},
		{
			Name:                   "support_recovery_unlock",
			Surface:                "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock",
			RoutePattern:           "POST " + authstepup.SupportRecoveryRiskUnlockRoutePattern,
			ActionKey:              authstepup.StepUpActionSupportRecoveryRiskUnlock,
			Capability:             authstepup.CapabilitySupportAuthRecoveryRiskUnlock,
			ActorTypes:             []authstepup.ActorType{authstepup.ActorTypePlatformMember},
			ProofPolicy:            authstepup.ProofPolicyStaffStrongPlusTwoPerson,
			TargetBinding:          authstepup.TargetBindingCase,
			TwoPersonPolicy:        authstepup.TwoPersonPolicyRequired,
			RequiresCaseCapability: true,
			RequiresFreshProof:     true,
			RequiresAudit:          true,
			ExpectedAuditEvent:     string(authstepup.EventAuthSupportRecoveryExecuted),
			ExpectedDenialCodes:    []string{authstepup.CodeCaseRequired, authstepup.CodeTwoPersonRequired, authstepup.CodeSupportRecoveryNotApproved},
		},
		{
			Name:                "phone_blocklist_write",
			Surface:             "POST /v1/admin/risk/lists/{list_id}/entries",
			RoutePattern:        "POST /v1/admin/risk/lists/{list_id}/entries",
			ActionKey:           authstepup.StepUpActionRiskListWrite,
			Capability:          "risk.list.write",
			ActorTypes:          []authstepup.ActorType{authstepup.ActorTypePlatformMember},
			ProofPolicy:         authstepup.ProofPolicyStaffTOTPOrWebAuthn,
			TargetBinding:       authstepup.TargetBindingResource,
			RequiresFreshProof:  true,
			RequiresAudit:       true,
			ExpectedAuditEvent:  string(authstepup.EventAuthStepUpConsumed),
			ExpectedDenialCodes: []string{authstepup.CodeCapabilityDenied, authstepup.CodeStepUpRequired, authstepup.CodeAuditUnavailable},
		},
		{
			Name:                   "read_another_actor_sessions",
			Surface:                "GET /v1/auth/sessions",
			RoutePattern:           "GET /v1/auth/sessions",
			ActionKey:              authstepup.StepUpActionSessionReadAny,
			Capability:             authstepup.CapabilityAuthSessionReadAny,
			ActorTypes:             []authstepup.ActorType{authstepup.ActorTypePlatformMember},
			ProofPolicy:            authstepup.ProofPolicyStaffTOTPOrWebAuthn,
			TargetBinding:          authstepup.TargetBindingCase,
			RequiresCaseCapability: true,
			RequiresFreshProof:     true,
			RequiresAudit:          true,
			ExpectedAuditEvent:     string(authstepup.EventAuthStepUpConsumed),
			ExpectedDenialCodes:    []string{authstepup.CodeCaseRequired, authstepup.CodeCapabilityDenied, authstepup.CodeStepUpRequired},
		},
		{
			Name:                   "revoke_another_actor_session",
			Surface:                "DELETE /v1/auth/sessions/{session_id}",
			RoutePattern:           "DELETE /v1/auth/sessions/{session_id}",
			ActionKey:              authstepup.StepUpActionSessionRevokeAny,
			Capability:             authstepup.CapabilityAuthSessionRevokeAny,
			ActorTypes:             []authstepup.ActorType{authstepup.ActorTypePlatformMember},
			ProofPolicy:            authstepup.ProofPolicyStaffTOTPOrWebAuthn,
			TargetBinding:          authstepup.TargetBindingCase,
			RequiresCaseCapability: true,
			RequiresFreshProof:     true,
			RequiresAudit:          true,
			ExpectedAuditEvent:     string(authstepup.EventAuthStepUpConsumed),
			ExpectedDenialCodes:    []string{authstepup.CodeCaseRequired, authstepup.CodeCapabilityDenied, authstepup.CodeStepUpRequired},
		},
		{
			Name:                      "registry_migration_ownership",
			Surface:                   "V2-026 registry migration and route diff",
			RequiresAudit:             true,
			ExpectedAuditEvent:        string(authstepup.EventAuthRegistryChanged),
			RegistryMigrationOwner:    "Backend/SRE",
			RegistryRouteDiffRequired: true,
			ExpectedDenialCodes:       []string{authstepup.CodeStepUpActionNotRegistered, authstepup.CodeStepUpActionDisabled},
		},
	}
}

func NegativeCaseRows() []NegativeCase {
	return []NegativeCase{
		{Name: "base_session_only_challenge_verify", ExpectedProblemCode: authstepup.CodeStepUpFreshProofRequired, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "fresh proof method"},
		{Name: "stolen_session_without_proof", ExpectedProblemCode: authstepup.CodeStepUpRequired, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "token required"},
		{Name: "expired_kratos_proof_evidence", ExpectedProblemCode: authstepup.CodeStepUpFreshProofRequired, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "proof timestamp"},
		{Name: "staff_sms_otp_for_staff_proof", ExpectedProblemCode: authstepup.CodeStepUpProofInvalid, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "staff proof policy"},
		{Name: "same_approver_actor", ExpectedProblemCode: authstepup.CodeTwoPersonSameActorDenied, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "two-person actor separation"},
		{Name: "same_approver_session", ExpectedProblemCode: authstepup.CodeTwoPersonSameActorDenied, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "two-person session separation"},
		{Name: "same_approver_device", ExpectedProblemCode: authstepup.CodeTwoPersonSameActorDenied, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "two-person device separation"},
		{Name: "unsupported_support_recovery_state", ExpectedProblemCode: authstepup.CodeSupportRecoveryNotApproved, ExpectedAuditEvent: string(authstepup.EventAuthSupportRecoveryExecuted), Control: "support case state machine"},
		{Name: "platform_member_without_case", ExpectedProblemCode: authstepup.CodeCaseRequired, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "case capability"},
		{Name: "role_string_without_capability", ExpectedProblemCode: authstepup.CodeCapabilityDenied, ExpectedAuditEvent: authstepup.AuditEventCapabilityDenied, Control: "exact capability"},
		{Name: "cross_tenant_target_id", ExpectedProblemCode: authstepup.CodeStepUpTargetNotOwned, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "tenant target ownership"},
		{Name: "token_replay", ExpectedProblemCode: authstepup.CodeStepUpTokenConsumed, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "durable token state", RequiresDurableStore: true},
		{Name: "nonce_mismatch", ExpectedProblemCode: authstepup.CodeStepUpNonceMismatch, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "nonce binding", RequiresDurableStore: true},
		{Name: "target_mismatch", ExpectedProblemCode: authstepup.CodeStepUpTargetMismatch, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "target hash"},
		{Name: "route_mismatch", ExpectedProblemCode: authstepup.CodeStepUpActionNotRegistered, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "route inventory"},
		{Name: "action_mismatch", ExpectedProblemCode: authstepup.CodeStepUpProofInvalid, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "token action binding", RequiresDurableStore: true},
		{Name: "capability_mismatch", ExpectedProblemCode: authstepup.CodeStepUpProofInvalid, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "token capability binding", RequiresDurableStore: true},
		{Name: "device_mismatch", ExpectedProblemCode: authstepup.CodeStepUpProofInvalid, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "device binding", RequiresDurableStore: true},
		{Name: "stale_session", ExpectedProblemCode: authstepup.CodeIdentitySessionInvalid, ExpectedAuditEvent: authstepup.AuditEventIdentityAdapterDenied, Control: "Kratos evidence"},
		{Name: "revoked_session", ExpectedProblemCode: authstepup.CodeIdentitySessionInvalid, ExpectedAuditEvent: authstepup.AuditEventIdentityAdapterDenied, Control: "Kratos evidence"},
		{Name: "disabled_registry_row", ExpectedProblemCode: authstepup.CodeStepUpActionDisabled, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "registry enabled flag"},
		{Name: "expired_token", ExpectedProblemCode: authstepup.CodeStepUpTokenExpired, ExpectedAuditEvent: string(authstepup.EventAuthStepUpDenied), Control: "durable token expiry", RequiresDurableStore: true},
	}
}

func ConcurrencyCaseRows() []ConcurrencyCase {
	return []ConcurrencyCase{
		{Name: "parallel_adapter_context_mutation", Invariant: "matching replay mutates device posture at most once", ExpectedObservation: "one mutation or idempotency replay"},
		{Name: "concurrent_kratos_revocation_during_challenge_create", Invariant: "revoked evidence prevents token issuance", RequiresPostgres: true, ExpectedObservation: "no challenge token row"},
		{Name: "concurrent_assurance_downgrade_during_challenge_create", Invariant: "downgraded evidence prevents token issuance", RequiresPostgres: true, ExpectedObservation: "identity_session_invalid"},
		{Name: "exactly_one_token_consume_success", Invariant: "conditional update allows exactly one consumer", RequiresPostgres: true, ExpectedObservation: "one allowed and rest token_consumed"},
		{Name: "otp_resend_race_all_buckets", Invariant: "all OTP resend buckets keep exact thresholds", RequiresRedis: true, ExpectedObservation: "no bucket exceeds hard limit"},
		{Name: "registry_disable_during_challenge_or_consume", Invariant: "disabled registry row prevents issue or consume", RequiresPostgres: true, ExpectedObservation: "step_up_action_disabled"},
	}
}

func ContractCases() []ContractCase {
	return []ContractCase{
		{Name: "otp_send", Endpoint: "POST /v1/auth/otp/send", SuccessShape: "enumeration-safe proof dispatch envelope", StableProblemCodes: []string{"auth.rate_limited", authstepup.CodeProviderUnavailableFailClosed}},
		{Name: "otp_verify", Endpoint: "POST /v1/auth/otp/verify", SuccessShape: "session continuation envelope", StableProblemCodes: []string{"auth.otp_invalid", "auth.otp_expired", "idempotency.key_reuse"}},
		{Name: "session_context", Endpoint: "POST /v1/auth/session/context", SuccessShape: "Zapna AuthContext", StableProblemCodes: []string{authstepup.CodeIdentitySessionInvalid, authstepup.CodeIdentityAdapterUnavailable}},
		{Name: "logout", Endpoint: "POST /v1/auth/logout", SuccessShape: "current session revoke result", StableProblemCodes: []string{authstepup.CodeIdentityAdapterUnavailable, authstepup.CodeAuditUnavailable, "idempotency.key_reuse"}},
		{Name: "logout_all", Endpoint: "POST /v1/auth/logout-all", SuccessShape: "idempotent own or case-scoped revoke result", StableProblemCodes: []string{authstepup.CodeCaseRequired, authstepup.CodeCapabilityDenied, authstepup.CodeStepUpRequired, authstepup.CodeAuditUnavailable, "idempotency.key_reuse"}},
		{Name: "challenge_create", Endpoint: "POST " + authstepup.DefaultStepUpChallengePath, SuccessShape: "challenge id, methods, ttl, nonce", StableProblemCodes: []string{authstepup.CodeStepUpActionDisabled, authstepup.CodeCapabilityDenied, "idempotency.key_reuse"}, IdempotencyScope: authstepup.DefaultStepUpChallengeIdempotencyScope},
		{Name: "proof_verify", Endpoint: "POST " + authstepup.DefaultStepUpChallengeVerifyPath, SuccessShape: "step-up token public claims", StableProblemCodes: []string{authstepup.CodeStepUpFreshProofRequired, authstepup.CodeStepUpNonceMismatch, "idempotency.key_reuse"}, IdempotencyScope: authstepup.DefaultStepUpProofVerifyIdempotencyScope},
		{Name: "session_list_cross_actor", Endpoint: "GET /v1/auth/sessions", SuccessShape: "case-scoped session list", StableProblemCodes: []string{authstepup.CodeCaseRequired, authstepup.CodeCapabilityDenied, authstepup.CodeStepUpRequired}},
		{Name: "session_revoke_cross_actor", Endpoint: "DELETE /v1/auth/sessions/{session_id}", SuccessShape: "idempotent revoke result", StableProblemCodes: []string{authstepup.CodeCaseRequired, authstepup.CodeCapabilityDenied, "idempotency.key_reuse"}},
	}
}

func E2ESmokeCases() []E2ESmokeCase {
	return []E2ESmokeCase{
		{Scenario: "customer_login", RequiredAuditEvent: string(authstepup.EventAuthOTPVerified)},
		{Scenario: "phone_timing_parity", MaxTimingDeltaMS: 50},
		{Scenario: "account_deletion_fresh_proof", RequiredAuditEvent: string(authstepup.EventAuthStepUpConsumed)},
		{Scenario: "payment_method_target_mismatch", RequiredProblemCode: authstepup.CodeStepUpTargetMismatch},
		{Scenario: "payout_config_second_approver", RequiredAuditEvent: string(authstepup.EventAuthTwoPersonApproved)},
		{Scenario: "staff_compliance_query", RequiredAuditEvent: string(authstepup.EventAuthStepUpConsumed)},
		{Scenario: "recycled_number_support_review", RequiredProblemCode: authstepup.CodeRecycledNumberRisk},
		{Scenario: "support_recovery_rollback", RequiredAuditEvent: string(authstepup.EventAuthSupportRecoveryRolledBack)},
	}
}

func ClientSecurityCases() []ClientSecurityCase {
	return []ClientSecurityCase{
		{Name: "secure_storage_only", RejectedRawField: "step_up_token", ExpectedOutcome: "store encrypted and ttl-bound"},
		{Name: "local_cache_raw_phone_rejection", RejectedRawField: "phone_number", ExpectedOutcome: "reject raw analytics payload"},
		{Name: "old_runtime_typed_upgrade_error", RejectedRawField: "unknown_problem_code", ExpectedOutcome: "typed upgrade error"},
		{Name: "same_device_continuation_after_restart", RejectedRawField: "raw_device_secret", ExpectedOutcome: "rehydrate only opaque binding"},
		{Name: "offline_high_risk_queue_denial", RejectedRawField: "queued_step_up_token", ExpectedOutcome: "deny offline high-risk mutation"},
	}
}

func FreshCustomerAuthContext(now time.Time) authstepup.AuthContext {
	return authstepup.AuthContext{
		ActorID:         CustomerActorID(),
		ActorType:       authstepup.ActorTypeCustomer,
		SessionID:       SessionID(),
		DeviceBindingID: DeviceBindingID(),
		AssuranceLevel:  authstepup.AssuranceLevel1,
		Capabilities: authstepup.CapabilitySnapshot{
			ActorID:      CustomerActorID(),
			ActorType:    authstepup.ActorTypeCustomer,
			Capabilities: []string{authstepup.CapabilityAuthSessionLogoutAllOwn},
			Version:      "v2-026-test",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(time.Minute),
		},
	}
}

func ReadyProtectedActionChecks(now time.Time, actionKey string, capability string) authstepup.ProtectedActionChecks {
	return authstepup.ProtectedActionChecks{
		ActionKey:          actionKey,
		Capability:         capability,
		Registry:           authstepup.VerifiedRegistry("registry-row"),
		Target:             authstepup.VerifiedTarget("target-hash"),
		Tenant:             authstepup.VerifiedTenant("tenant-binding"),
		Device:             authstepup.VerifiedDevice("device-binding"),
		PhoneRisk:          authstepup.VerifiedPhoneRisk("risk-clear"),
		Nonce:              authstepup.VerifiedNonce("nonce-hash"),
		TokenState:         authstepup.VerifiedTokenState("issued"),
		Audit:              authstepup.VerifiedAudit("audit-event"),
		ChallengeCreatedAt: now.Add(-30 * time.Second),
		ProofTime:          now.Add(-10 * time.Second),
		ProofMaxAge:        2 * time.Minute,
		Now:                now,
		ProtectedRouteKey:  "POST /v1/auth/logout-all",
	}
}

func PermissionAuthContextForRow(row PermissionMatrixRow, now time.Time, capabilities []string) authstepup.AuthContext {
	actorID := CustomerActorID()
	actorType := authstepup.ActorTypeCustomer
	tenantID := ""
	if len(row.ActorTypes) > 0 {
		actorType = row.ActorTypes[0]
	}
	switch actorType {
	case authstepup.ActorTypePlatformMember:
		actorID = PlatformActorID()
	case authstepup.ActorTypeTenantMember:
		actorID = "77777777-7777-4777-8777-777777777777"
		tenantID = "88888888-8888-4888-8888-888888888888"
	}
	return authstepup.AuthContext{
		ActorID:         actorID,
		ActorType:       actorType,
		TenantID:        tenantID,
		SessionID:       SessionID(),
		DeviceBindingID: DeviceBindingID(),
		AssuranceLevel:  authstepup.AssuranceLevel2,
		Capabilities: authstepup.CapabilitySnapshot{
			ActorID:      actorID,
			ActorType:    actorType,
			TenantID:     tenantID,
			Capabilities: append([]string(nil), capabilities...),
			Version:      "slice20-permission-matrix",
			LoadedAt:     now.Add(-time.Minute),
			ExpiresAt:    now.Add(time.Minute),
		},
	}
}

func PermissionTargetLoaderFixture(row PermissionMatrixRow, now time.Time, allowCapability bool) (authstepup.TargetLoader, authstepup.TargetLoadRequest, context.Context) {
	authContext := PermissionAuthContextForRow(row, now, []string{row.Capability})
	tenantID := firstNonEmptyString(authContext.TenantID, "88888888-8888-4888-8888-888888888888")
	caseID := SupportCaseID()
	resourceID := "99999999-9999-4999-8999-999999999990"
	routeTargetType := ""
	routeTargetID := ""
	actorTenantIDs := []string{}
	if tenantID != "" {
		actorTenantIDs = []string{tenantID}
	}
	switch row.TargetBinding {
	case authstepup.TargetBindingActor:
		routeTargetType = "actor"
		routeTargetID = authContext.ActorID
	case authstepup.TargetBindingTenant:
		routeTargetType = "tenant"
		routeTargetID = tenantID
	case authstepup.TargetBindingResource:
		routeTargetType = "slice20_resource"
		routeTargetID = resourceID
	case authstepup.TargetBindingCase:
		routeTargetType = "platform_case"
		routeTargetID = caseID
	}
	request := authstepup.TargetLoadRequest{
		ActionKey:       row.ActionKey,
		ActorID:         authContext.ActorID,
		TenantID:        tenantID,
		Binding:         row.TargetBinding,
		RouteTargetType: routeTargetType,
		RouteTargetID:   routeTargetID,
		CaseID:          caseID,
		Capability:      row.Capability,
		ActorTenantIDs:  actorTenantIDs,
		Now:             now,
	}
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{
		Actors: permissionActorTargetSource{actorID: authContext.ActorID},
		Tenants: permissionTenantTargetSource{
			tenantID: tenantID,
		},
		Resources: permissionResourceTargetSource{resource: authstepup.ResourceTarget{
			TargetType:   routeTargetType,
			TargetID:     resourceID,
			TenantID:     tenantID,
			OwnerActorID: authContext.ActorID,
			Exists:       true,
		}},
		Cases: permissionCaseTargetSource{platformCase: authstepup.PlatformCaseTarget{
			CaseID:           caseID,
			AssignedActorIDs: []string{authContext.ActorID},
			AuthorizedTargets: []authstepup.CaseAuthorizedTarget{
				{TargetType: "platform_case", TargetID: caseID, TenantID: tenantID},
			},
			Exists:    true,
			ExpiresAt: now.Add(time.Hour),
		}},
		Capabilities: permissionTargetCapabilitySource{
			tenantID: tenantID,
			caseID:   caseID,
			caps:     []string{row.Capability},
			allow:    allowCapability,
		},
	})
	ctx := authstepup.ContextWithTargetLookup(context.Background(), authstepup.TargetLookupContext{
		RequestID:          "req-slice20-permission-target",
		ActorID:            authContext.ActorID,
		ActorType:          authContext.ActorType,
		TenantID:           tenantID,
		CandidateTenantIDs: actorTenantIDs,
	})
	return loader, request, ctx
}

type CountingStepUpTokenConsumer struct {
	calls atomic.Int64
}

func (c *CountingStepUpTokenConsumer) ConsumeStepUpToken(context.Context, authstepup.StepUpTokenConsumeRequest) (authstepup.AuthorizationDecision, error) {
	c.calls.Add(1)
	return authstepup.AuthorizationDecision{
		Allowed:    true,
		AuditEvent: string(authstepup.EventAuthStepUpConsumed),
		SafeDiff:   map[string]any{"authz_outcome": "allow"},
	}, nil
}

func (c *CountingStepUpTokenConsumer) Calls() int64 {
	return c.calls.Load()
}

func DisabledAccountDeleteProtectedRouteGuardFixture(now time.Time, start <-chan struct{}) (*authstepup.ProtectedRouteGuard, *CountingStepUpTokenConsumer, *audit.MemorySecurityEventWriter) {
	consumer := &CountingStepUpTokenConsumer{}
	writer := &audit.MemorySecurityEventWriter{}
	loader := authstepup.NewTargetLoader(authstepup.TargetSources{})
	return &authstepup.ProtectedRouteGuard{
		Registry:            blockingDisabledAccountDeleteRegistry{start: start, action: DisabledAccountDeleteAction(now)},
		TargetLoader:        &loader,
		PepperProvider:      targetHashPepperProvider{},
		TokenConsumer:       consumer,
		SecurityEventWriter: writer,
		Now:                 func() time.Time { return now },
		NewEventID:          incrementingUUID("bbbbbbbb-bbbb-4bbb-8bbb-"),
	}, consumer, writer
}

func DisabledAccountDeleteAction(now time.Time) authstepup.StepUpAction {
	return authstepup.StepUpAction{
		ActionKey:         authstepup.StepUpActionAccountDelete,
		OwnerSpecID:       "V2-027",
		Capability:        "customer.account.delete",
		AllowedActorTypes: []authstepup.ActorType{authstepup.ActorTypeCustomer},
		ProofPolicy:       authstepup.ProofPolicyCustomerOTPDevice,
		TTLSeconds:        180,
		TargetBinding:     authstepup.TargetBindingActor,
		TwoPersonPolicy:   authstepup.TwoPersonPolicyNotRequired,
		RoutePatterns:     []string{"DELETE /v1/users/me"},
		AuditEvent:        string(authstepup.EventAuthStepUpDenied),
		Enabled:           false,
		EnforcementMode:   authstepup.EnforcementModeDisabled,
		RegistryVersion:   7,
		DisabledAt:        now.Add(-time.Minute),
		DisabledReason:    "slice20_concurrency_test",
		DisabledByActorID: PlatformActorID(),
	}
}

type blockingDisabledAccountDeleteRegistry struct {
	start  <-chan struct{}
	action authstepup.StepUpAction
}

func (r blockingDisabledAccountDeleteRegistry) LookupStepUpAction(context.Context, string) (authstepup.StepUpAction, authstepup.AuthorizationDecision, error) {
	<-r.start
	return r.action, authstepup.AuthorizationDecision{
		Code:       authstepup.CodeStepUpActionDisabled,
		AuditEvent: string(authstepup.EventAuthStepUpDenied),
		SafeDiff:   map[string]any{"authz_outcome": "deny", "action_key": r.action.ActionKey},
	}, nil
}

type targetHashPepperProvider struct{}

func (targetHashPepperProvider) ActivePepper(context.Context, string) (authstepup.Pepper, error) {
	return authstepup.Pepper{
		ID:            "slice20-target-pepper",
		Secret:        []byte("slice20-target-pepper-secret-32-bytes"),
		ReadableUntil: time.Now().Add(time.Hour),
	}, nil
}

func (targetHashPepperProvider) PepperByID(_ context.Context, _ string, pepperID string) (authstepup.Pepper, error) {
	pepper := authstepup.Pepper{
		ID:            "slice20-target-pepper",
		Secret:        []byte("slice20-target-pepper-secret-32-bytes"),
		ReadableUntil: time.Now().Add(time.Hour),
	}
	if pepperID != pepper.ID {
		return authstepup.Pepper{}, authstepup.ErrPepperUnavailable
	}
	return pepper, nil
}

func incrementingUUID(prefix string) func() string {
	var counter atomic.Int64
	return func() string {
		next := counter.Add(1)
		return fmt.Sprintf("%s%012d", prefix, next)
	}
}

type permissionActorTargetSource struct {
	actorID string
}

func (s permissionActorTargetSource) LoadStepUpActorTarget(context.Context, string) (authstepup.ActorTarget, error) {
	return authstepup.ActorTarget{ActorID: s.actorID, Exists: true}, nil
}

type permissionTenantTargetSource struct {
	tenantID string
}

func (s permissionTenantTargetSource) LoadStepUpTenantTarget(context.Context, string) (authstepup.TenantTarget, error) {
	return authstepup.TenantTarget{TenantID: s.tenantID, Exists: true}, nil
}

type permissionResourceTargetSource struct {
	resource authstepup.ResourceTarget
}

func (s permissionResourceTargetSource) LoadStepUpResourceTarget(context.Context, string, string) (authstepup.ResourceTarget, error) {
	return s.resource, nil
}

type permissionCaseTargetSource struct {
	platformCase authstepup.PlatformCaseTarget
}

func (s permissionCaseTargetSource) LoadStepUpPlatformCaseTarget(context.Context, string) (authstepup.PlatformCaseTarget, error) {
	return s.platformCase, nil
}

type permissionTargetCapabilitySource struct {
	tenantID string
	caseID   string
	caps     []string
	allow    bool
}

func (s permissionTargetCapabilitySource) CurrentCapabilitySnapshot(_ context.Context, actor authstepup.ActorBinding, tenantID string) (authstepup.CapabilitySnapshot, error) {
	caps := []string{}
	if s.allow {
		caps = append(caps, s.caps...)
	}
	return authstepup.CapabilitySnapshot{
		ActorID:      actor.ActorID,
		ActorType:    actor.ActorType,
		TenantID:     tenantID,
		Capabilities: caps,
		LoadedAt:     time.Now().Add(-time.Minute),
		ExpiresAt:    time.Now().Add(time.Minute),
	}, nil
}

func (s permissionTargetCapabilitySource) LookupTenantCapability(_ context.Context, _ authstepup.ActorBinding, tenantID string, capability string) (authstepup.AuthorizationDecision, error) {
	if s.allow && tenantID == s.tenantID && slices.Contains(s.caps, capability) {
		return allowPermission(authstepup.AuditEventCapabilityAllowed), nil
	}
	return denyPermission(authstepup.CodeCapabilityDenied, authstepup.AuditEventCapabilityDenied), nil
}

func (s permissionTargetCapabilitySource) LookupCaseCapability(_ context.Context, _ authstepup.ActorBinding, caseID string, capability string) (authstepup.AuthorizationDecision, error) {
	if s.allow && caseID == s.caseID && slices.Contains(s.caps, capability) {
		return allowPermission(authstepup.AuditEventCapabilityAllowed), nil
	}
	return denyPermission(authstepup.CodeCapabilityDenied, authstepup.AuditEventCapabilityDenied), nil
}

func allowPermission(event string) authstepup.AuthorizationDecision {
	return authstepup.AuthorizationDecision{
		Allowed:    true,
		AuditEvent: event,
		SafeDiff:   map[string]any{"authz_outcome": "allow"},
	}
}

func denyPermission(code string, event string) authstepup.AuthorizationDecision {
	return authstepup.AuthorizationDecision{
		Code:         code,
		DenialReason: authstepup.DenialReasonCapabilityMissing,
		AuditEvent:   event,
		SafeDiff:     map[string]any{"authz_outcome": "deny"},
	}
}

func ApprovedSupportRecoveryCase(now time.Time) authstepup.SupportRecoveryCase {
	return authstepup.SupportRecoveryCase{
		CaseID:           SupportCaseID(),
		PhoneHMAC:        NonZeroDigest(0x26),
		TargetActorID:    CustomerActorID(),
		RiskStateBefore:  authstepup.PhoneRiskStateSupportReview,
		RiskStateAfter:   authstepup.PhoneRiskStateClear,
		RequesterActorID: PlatformActorID(),
		ApproverActorID:  ApproverActorID(),
		Status:           authstepup.SupportRecoveryStatusApproved,
		EvidenceRefs:     []string{"case://support/evidence-redacted-001"},
		CreatedAt:        now.Add(-10 * time.Minute),
		ApprovedAt:       now.Add(-2 * time.Minute),
		ExpiresAt:        now.Add(10 * time.Minute),
	}
}

func NonZeroDigest(seed byte) []byte {
	value := make([]byte, 32)
	for i := range value {
		value[i] = seed + byte(i%17)
	}
	return value
}

func CustomerActorID() string {
	return "11111111-1111-4111-8111-111111111111"
}

func PlatformActorID() string {
	return "22222222-2222-4222-8222-222222222222"
}

func ApproverActorID() string {
	return "33333333-3333-4333-8333-333333333333"
}

func SessionID() string {
	return "zs_11111111-22222222-33333333-44444444"
}

func ApproverSessionID() string {
	return "zs_55555555-66666666-77777777-88888888"
}

func DeviceBindingID() string {
	return "44444444-4444-4444-8444-444444444444"
}

func ApproverDeviceBindingID() string {
	return "55555555-5555-4555-8555-555555555555"
}

func SupportCaseID() string {
	return "66666666-6666-4666-8666-666666666666"
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
