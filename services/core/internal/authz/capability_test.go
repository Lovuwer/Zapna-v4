package authz

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestCapabilityImportParserContractExtendsV2026(t *testing.T) {
	want := []string{
		"import.parser.parse.start",
		"import.parser.parse.read",
		"import.parser.parse.retry",
		"import.parser.worker.parse",
		"import.parser.mapping.sample.read",
		"import.parser.publish.handoff.read",
		"import.parser.support.summary.read",
		"import.parser.raw_values.read",
	}
	if got := ImportParserCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportParserCapabilities() = %#v, want %#v", got, want)
	}
	constants := []string{
		CapabilityImportParserParseStart,
		CapabilityImportParserParseRead,
		CapabilityImportParserParseRetry,
		CapabilityImportParserWorkerParse,
		CapabilityImportParserMappingSampleRead,
		CapabilityImportParserPublishHandoffRead,
		CapabilityImportParserSupportSummaryRead,
		CapabilityImportParserRawValuesRead,
	}
	if !reflect.DeepEqual(constants, want) {
		t.Fatalf("import parser capability constants = %#v, want %#v", constants, want)
	}
}

func TestUploadCapabilityContractMatchesExactV2029Vocabulary(t *testing.T) {
	want := []string{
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
	wantWireValues := []string{
		"upload.request",
		"upload.finalize.request",
		"upload.finalize",
		"upload.metadata_read",
		"upload.cancel",
		"upload.ready_for_parse.read",
		"upload.ready_image.read",
		"upload.worker.process",
		"upload.variant_origin.read",
		"upload.variant_origin.activate",
		"upload.backup",
		"upload.quarantine_resolve",
	}

	if !reflect.DeepEqual(want, wantWireValues) {
		t.Fatalf("upload capability constants = %#v, want %#v", want, wantWireValues)
	}
	if got := UploadCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("UploadCapabilities() = %#v, want %#v", got, want)
	}

	got := UploadCapabilities()
	got[0] = "tampered"
	if second := UploadCapabilities(); second[0] != CapabilityUploadRequest {
		t.Fatalf("UploadCapabilities() shared mutable state: %#v", second)
	}
}

func TestUploadCapabilityProvisioningMatrixIsExactLeastPrivilegeContract(t *testing.T) {
	want := []UploadCapabilityProvision{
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

	got := UploadCapabilityProvisioningMatrix()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("UploadCapabilityProvisioningMatrix() = %#v, want %#v", got, want)
	}

	seenSubjects := make(map[UploadCapabilitySubject]struct{}, len(got))
	for _, provision := range got {
		if _, exists := seenSubjects[provision.Subject]; exists {
			t.Fatalf("duplicate provisioning subject %q", provision.Subject)
		}
		seenSubjects[provision.Subject] = struct{}{}
		for _, capability := range provision.Capabilities {
			if capability == "upload.raw_download" {
				t.Fatalf("provisioning matrix grants forbidden raw download authority: %#v", provision)
			}
		}
	}
}

func TestUploadCapabilityProvisioningMatrixReturnsDeepCopy(t *testing.T) {
	first := UploadCapabilityProvisioningMatrix()
	first[0].Subject = "tampered"
	first[0].Capabilities[0] = "tampered"

	second := UploadCapabilityProvisioningMatrix()
	if second[0].Subject != UploadSubjectOwnerTenantAssignment || second[0].Capabilities[0] != CapabilityUploadRequest {
		t.Fatalf("UploadCapabilityProvisioningMatrix() shared mutable state: %#v", second[0])
	}
}

func TestImportControlRoomCapabilityContractIsExactAndStable(t *testing.T) {
	want := []string{
		"mapping.run.create",
		"mapping.run.read",
		"mapping.suggestion.review",
		"mapping.profile.create",
		"mapping.profile.activate",
		"mapping.profile.read",
		"mapping.profile.revoke",
		"catalog.import.run.create",
		"catalog.import.run.read",
		"catalog.import.validate",
		"catalog.import.decision.write",
		"catalog.import.approve",
		"catalog.import.apply",
		"catalog.import.repair",
		"commercial.configuration.read",
		"commercial.configuration.activate",
	}
	constants := []string{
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
	if !reflect.DeepEqual(constants, want) {
		t.Fatalf("import control room constants = %#v, want %#v", constants, want)
	}
	if got := ImportControlRoomCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportControlRoomCapabilities() = %#v, want %#v", got, want)
	}

	got := ImportControlRoomCapabilities()
	got[0] = "tampered"
	if second := ImportControlRoomCapabilities(); second[0] != CapabilityMappingRunCreate {
		t.Fatalf("ImportControlRoomCapabilities() shared mutable state: %#v", second)
	}
}

func TestImportControlRoomCapabilityProvisioningMatrixIsLeastPrivilege(t *testing.T) {
	all := ImportControlRoomCapabilities()
	operator := []string{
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
	}
	want := []ImportControlRoomCapabilityProvision{
		{Subject: ImportControlRoomSubjectOwnerTenantAssignment, Capabilities: all},
		{Subject: ImportControlRoomSubjectOperatorTenantAssignment, Capabilities: operator},
		{Subject: ImportControlRoomSubjectPickerTenantAssignment, Capabilities: nil},
		{Subject: ImportControlRoomSubjectRiderTenantAssignment, Capabilities: nil},
	}

	got := ImportControlRoomCapabilityProvisioningMatrix()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportControlRoomCapabilityProvisioningMatrix() = %#v, want %#v", got, want)
	}

	seenSubjects := make(map[ImportControlRoomCapabilitySubject]struct{}, len(got))
	for _, provision := range got {
		if _, duplicate := seenSubjects[provision.Subject]; duplicate {
			t.Fatalf("duplicate import control room subject %q", provision.Subject)
		}
		seenSubjects[provision.Subject] = struct{}{}
		seenCapabilities := make(map[string]struct{}, len(provision.Capabilities))
		for _, capability := range provision.Capabilities {
			if capability == "*" || capability == "public.*" || capability == "public.read" {
				t.Fatalf("subject %q received wildcard/public capability %q", provision.Subject, capability)
			}
			if _, duplicate := seenCapabilities[capability]; duplicate {
				t.Fatalf("subject %q received duplicate capability %q", provision.Subject, capability)
			}
			seenCapabilities[capability] = struct{}{}
		}
	}
	if slices.Contains(operator, CapabilityMappingProfileActivate) ||
		slices.Contains(operator, CapabilityMappingProfileRevoke) {
		t.Fatalf("operator received owner-only mapping profile authority: %#v", operator)
	}

	got[0].Subject = "tampered"
	got[0].Capabilities[0] = "tampered"
	second := ImportControlRoomCapabilityProvisioningMatrix()
	if second[0].Subject != ImportControlRoomSubjectOwnerTenantAssignment ||
		second[0].Capabilities[0] != CapabilityMappingRunCreate {
		t.Fatalf("ImportControlRoomCapabilityProvisioningMatrix() shared mutable state: %#v", second[0])
	}
}

func TestImportControlRoomCapabilityCannotBeElevatedByRoleOrWildcard(t *testing.T) {
	for _, actor := range []Actor{
		{Type: "owner"},
		{Type: "operator", Capabilities: []string{"operator"}},
		{Type: "owner", Capabilities: []string{"*"}},
		{Type: "owner", Capabilities: []string{"public.*"}},
		{Type: "owner", Capabilities: []string{"mapping.profile.*"}},
	} {
		if err := RequireCapability(actor, CapabilityMappingProfileActivate); !errors.Is(err, ErrCapabilityMissing) {
			t.Fatalf("actor %#v elevated without exact capability: %v", actor, err)
		}
	}
	if err := RequireCapability(Actor{
		Type:         "owner",
		Capabilities: []string{CapabilityMappingProfileActivate},
	}, CapabilityMappingProfileActivate); err != nil {
		t.Fatalf("trusted exact capability denied: %v", err)
	}
}

func TestCommercialConfigurationReadCapabilityIsExactAndIndependent(t *testing.T) {
	if CapabilityCommercialConfigurationRead != "commercial.configuration.read" {
		t.Fatalf("CapabilityCommercialConfigurationRead = %q", CapabilityCommercialConfigurationRead)
	}
	if CapabilityCommercialConfigurationRead == CapabilityCommercialConfigurationActivate {
		t.Fatal("commercial read aliases activation")
	}
	count := 0
	for _, capability := range ImportControlRoomCapabilities() {
		if capability == CapabilityCommercialConfigurationRead {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("commercial read registry count = %d, want 1", count)
	}

	readActor := Actor{
		Type:                "operator",
		TenantID:            "tenant-a",
		MembershipTenantIDs: []string{"tenant-a"},
		Capabilities:        []string{CapabilityCommercialConfigurationRead},
	}
	if err := RequireCapability(readActor, CapabilityCommercialConfigurationRead); err != nil {
		t.Fatalf("exact commercial read denied: %v", err)
	}
	if err := RequireCapability(readActor, CapabilityCommercialConfigurationActivate); !errors.Is(err, ErrCapabilityMissing) {
		t.Fatalf("commercial read authorized activation: %v", err)
	}

	activationActor := readActor
	activationActor.Capabilities = []string{CapabilityCommercialConfigurationActivate}
	if err := RequireCapability(activationActor, CapabilityCommercialConfigurationRead); !errors.Is(err, ErrCapabilityMissing) {
		t.Fatalf("commercial activation authorized read: %v", err)
	}
}

func TestCommercialConfigurationReadProvisioningIsOwnerOperatorOnly(t *testing.T) {
	matrix := ImportControlRoomCapabilityProvisioningMatrix()
	for _, subject := range []ImportControlRoomCapabilitySubject{
		ImportControlRoomSubjectOwnerTenantAssignment,
		ImportControlRoomSubjectOperatorTenantAssignment,
	} {
		if capabilities := importControlRoomCapabilitiesForSubject(t, matrix, subject); !slices.Contains(capabilities, CapabilityCommercialConfigurationRead) {
			t.Fatalf("subject %q missing commercial read: %#v", subject, capabilities)
		}
	}
	for _, subject := range []ImportControlRoomCapabilitySubject{
		ImportControlRoomSubjectPickerTenantAssignment,
		ImportControlRoomSubjectRiderTenantAssignment,
	} {
		if capabilities := importControlRoomCapabilitiesForSubject(t, matrix, subject); slices.Contains(capabilities, CapabilityCommercialConfigurationRead) {
			t.Fatalf("subject %q received commercial read: %#v", subject, capabilities)
		}
	}

	ownerCapabilities := importControlRoomCapabilitiesForSubject(t, matrix, ImportControlRoomSubjectOwnerTenantAssignment)
	readIndex := slices.Index(ownerCapabilities, CapabilityCommercialConfigurationRead)
	if readIndex < 0 {
		t.Fatal("owner commercial read missing before defensive-copy test")
	}
	ownerCapabilities[readIndex] = "tampered"
	second := ImportControlRoomCapabilityProvisioningMatrix()
	if capabilities := importControlRoomCapabilitiesForSubject(t, second, ImportControlRoomSubjectOwnerTenantAssignment); !slices.Contains(capabilities, CapabilityCommercialConfigurationRead) {
		t.Fatalf("commercial read provisioning aliases returned state: %#v", capabilities)
	}
}

func TestFulfilmentCapabilityProvisioningMatrixIsSurfaceLeastPrivilege(t *testing.T) {
	want := []FulfilmentCapabilityProvision{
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
	got := FulfilmentCapabilityProvisioningMatrix()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FulfilmentCapabilityProvisioningMatrix() = %#v, want %#v", got, want)
	}
	got[2].Capabilities[0] = "tampered"
	if second := FulfilmentCapabilityProvisioningMatrix(); second[2].Capabilities[0] != CapabilityPickerTaskRead {
		t.Fatalf("FulfilmentCapabilityProvisioningMatrix() shared mutable state: %#v", second[2])
	}
}

func TestCommercialConfigurationReadRejectsUntrustedAndWrongScopeClaims(t *testing.T) {
	for _, tc := range []struct {
		name  string
		actor Actor
	}{
		{name: "anonymous", actor: Actor{}},
		{name: "absent", actor: Actor{Type: "operator", TenantID: "tenant-a"}},
		{name: "caller authored role", actor: Actor{Type: "operator", TenantID: "tenant-a", Capabilities: []string{"role:operator"}}},
		{name: "wildcard", actor: Actor{Type: "owner", TenantID: "tenant-a", Capabilities: []string{"*"}}},
		{name: "commercial wildcard", actor: Actor{Type: "owner", TenantID: "tenant-a", Capabilities: []string{"commercial.configuration.*"}}},
		{name: "picker", actor: Actor{Type: "picker", TenantID: "tenant-a"}},
		{name: "rider", actor: Actor{Type: "rider", TenantID: "tenant-a"}},
		{name: "unprovisioned service", actor: Actor{Type: "service", TenantID: "tenant-a"}},
		{name: "platform default", actor: Actor{Type: "platform_member", PlatformAdmin: true, TenantID: "tenant-a"}},
		{name: "support default", actor: Actor{Type: "support", TenantID: "tenant-a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := RequireCapability(tc.actor, CapabilityCommercialConfigurationRead); !errors.Is(err, ErrCapabilityMissing) {
				t.Fatalf("untrusted actor authorized commercial read: actor=%#v err=%v", tc.actor, err)
			}
		})
	}

	wrongTenant := Actor{
		Type:                "operator",
		TenantID:            "tenant-a",
		MembershipTenantIDs: []string{"tenant-a"},
		Capabilities:        []string{CapabilityCommercialConfigurationRead},
	}
	callerAuthoredExactClaim := Actor{
		Type:         "anonymous",
		Capabilities: []string{"commercial.configuration.read"},
	}

	for _, tc := range []struct {
		name   string
		actor  Actor
		object Object
	}{
		{
			name:  "wrong tenant",
			actor: wrongTenant,
			object: Object{
				ID:       "commercial-configuration-tenant-b",
				Type:     "commercial_configuration",
				TenantID: "tenant-b",
				StoreID:  "store-b",
				OutletID: "outlet-b",
				Exists:   true,
			},
		},
		{
			name:  "anonymous exact claim without membership",
			actor: callerAuthoredExactClaim,
			object: Object{
				ID:       "commercial-configuration-tenant-a",
				Type:     "commercial_configuration",
				TenantID: "tenant-a",
				StoreID:  "store-a",
				OutletID: "outlet-a",
				Exists:   true,
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := RequireCapability(tc.actor, CapabilityCommercialConfigurationRead); err != nil {
				t.Fatalf("exact capability-only check failed before object predicate: %v", err)
			}
			decision := EvaluateObjectPredicate(
				tc.actor,
				tc.object,
				CapabilityCommercialConfigurationRead,
				PredicateOperatorTenantMembership,
			)
			if decision.Allowed || decision.Code != "object.not_found" ||
				decision.AuditEvent != "authorization.object_hidden.denied" ||
				decision.SafeDiff["authz_outcome"] != "hidden_cross_tenant" ||
				decision.SafeDiff["response_shape_code"] != "object.not_found" {
				t.Fatalf("commercial read predicate decision = %#v, want concealed denial", decision)
			}
		})
	}
}

func importControlRoomCapabilitiesForSubject(
	t *testing.T,
	matrix []ImportControlRoomCapabilityProvision,
	subject ImportControlRoomCapabilitySubject,
) []string {
	t.Helper()
	for _, provision := range matrix {
		if provision.Subject == subject {
			return provision.Capabilities
		}
	}
	t.Fatalf("missing import control room subject %q", subject)
	return nil
}
