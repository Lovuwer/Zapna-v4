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
