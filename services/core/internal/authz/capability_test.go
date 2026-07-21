package authz

import (
	"reflect"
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

func TestPickerCapabilitiesAreExactAndCopied(t *testing.T) {
	want := []string{
		"picker.tasks.read",
		"picker.tasks.claim",
		"picker.orders.read",
		"picker.lines.resolve",
		"picker.orders.pack",
		"picker.pickup.handoff",
	}
	constants := []string{
		CapabilityPickerTasksRead,
		CapabilityPickerTasksClaim,
		CapabilityPickerOrdersRead,
		CapabilityPickerLinesResolve,
		CapabilityPickerOrdersPack,
		CapabilityPickerPickupHandoff,
	}
	if !reflect.DeepEqual(constants, want) {
		t.Fatalf("picker capability constants = %#v, want %#v", constants, want)
	}
	if CapabilityPickerOutletMembershipProvision != "picker.outlet_membership.provision" {
		t.Fatalf("management capability = %q", CapabilityPickerOutletMembershipProvision)
	}
	if got := PickerCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("PickerCapabilities() = %#v, want %#v", got, want)
	}
	got := PickerCapabilities()
	got[0] = "tampered"
	if second := PickerCapabilities(); second[0] != CapabilityPickerTasksRead {
		t.Fatalf("PickerCapabilities() shared mutable state: %#v", second)
	}
}
