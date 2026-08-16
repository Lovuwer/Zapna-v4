package databasemigrate

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestNewSCRAMVerifierDoesNotExposePlaintext(t *testing.T) {
	password := `plain-text-'quoted'-migration-password`
	verifier, err := newSCRAMVerifier(password, 4096, bytes.NewReader(bytes.Repeat([]byte{0x2a}, 16)))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(verifier, password) || !strings.HasPrefix(verifier, "SCRAM-SHA-256$4096:") {
		t.Fatalf("unsafe SCRAM verifier format: %q", verifier)
	}
	if strings.Count(verifier, "$") != 2 || strings.Count(verifier, ":") != 2 {
		t.Fatalf("unexpected SCRAM verifier shape: %q", verifier)
	}
}

func TestAuthorityCutoverVersionAllowsOnlyAcceptedBoundaries(t *testing.T) {
	for _, test := range []struct {
		version int64
		want    bool
	}{
		{cutoverVersion, true},
		{ownerBootstrapAuthorityLegacyHead, true},
		{ownerBootstrapAuthorityCurrentHead, true},
		{ownerBootstrapAuthorityWidgetLoginHead, true},
		{ownerBootstrapAuthorityOTPReissueHead, true},
		{ownerBootstrapAuthorityRepeatOTPReissueHead, true},
		{phase1RuntimeGrantsAuthorityHead, true},
		{serviceabilityPolicyRepairAuthorityHead, true},
		{storeSettingsConflictRepairAuthorityHead, true},
		{customerAddressSetupPolicyAuthorityHead, true},
		{customerCartSetupPolicyAuthorityHead, true},
		{orderWindowBookingRuntimeGrantAuthorityHead, true},
		{otpVerifiedHandoffRefreshGrantAuthorityHead, true},
		{phase1RouteRegistryAuthorityHead, true},
		{cutoverVersion - 1, false},
		{cutoverVersion + 1, false},
		{ownerBootstrapAuthorityMigrationVersion, false},
		{ownerBootstrapAuthorityCurrentHead + 1, false},
		{ownerBootstrapAuthorityRepeatOTPReissueHead + 1, false},
		{phase1RuntimeGrantsAuthorityHead + 1, false},
		{phase1RouteRegistryAuthorityHead + 1, false},
	} {
		if got := authorityCutoverVersionAllowed(test.version); got != test.want {
			t.Fatalf("authorityCutoverVersionAllowed(%d) = %t, want %t", test.version, got, test.want)
		}
	}
}

func TestOwnerBootstrapAuthorityCurrentHeadIncludesPhase1StaffProvisioning(t *testing.T) {
	const phase1StaffProvisioningMigration int64 = 202608110026
	if ownerBootstrapAuthorityCurrentHead != phase1StaffProvisioningMigration {
		t.Fatalf(
			"owner bootstrap authority head = %d, want Phase 1 staff migration %d",
			ownerBootstrapAuthorityCurrentHead,
			phase1StaffProvisioningMigration,
		)
	}
	if !authorityCutoverVersionAllowed(phase1StaffProvisioningMigration) {
		t.Fatal("Phase 1 staff-provisioning head is not an accepted authority boundary")
	}
}

func TestOwnerBootstrapAuthorityWidgetLoginHeadIncludesOTPFlowBinding(t *testing.T) {
	const widgetLoginFlowBindingMigration int64 = 202608130030
	if ownerBootstrapAuthorityWidgetLoginHead != widgetLoginFlowBindingMigration {
		t.Fatalf(
			"widget-login authority head = %d, want OTP flow-binding migration %d",
			ownerBootstrapAuthorityWidgetLoginHead,
			widgetLoginFlowBindingMigration,
		)
	}
	if !authorityCutoverVersionAllowed(widgetLoginFlowBindingMigration) {
		t.Fatal("OTP flow-binding head is not an accepted authority boundary")
	}
}

func TestOwnerBootstrapAuthorityOTPReissueHeadIncludesExpiredReissue(t *testing.T) {
	const expiredOTPReissueMigration int64 = 202608130031
	if ownerBootstrapAuthorityOTPReissueHead != expiredOTPReissueMigration {
		t.Fatalf(
			"OTP-reissue authority head = %d, want expired OTP reissue migration %d",
			ownerBootstrapAuthorityOTPReissueHead,
			expiredOTPReissueMigration,
		)
	}
	if !authorityCutoverVersionAllowed(expiredOTPReissueMigration) {
		t.Fatal("expired OTP reissue head is not an accepted authority boundary")
	}
	if acceptedOwnerBootstrapOTPReissueRelationSHA256 != acceptedOwnerBootstrapWidgetLoginRelationSHA256 {
		t.Fatal("expired OTP reissue unexpectedly changes unrelated relation authority")
	}
}

func TestOwnerBootstrapAuthorityRepeatOTPReissueHeadIncludesPerProofRecovery(t *testing.T) {
	const repeatOTPReissueMigration int64 = 202608130032
	if ownerBootstrapAuthorityRepeatOTPReissueHead != repeatOTPReissueMigration {
		t.Fatalf(
			"repeat OTP-reissue authority head = %d, want per-proof migration %d",
			ownerBootstrapAuthorityRepeatOTPReissueHead,
			repeatOTPReissueMigration,
		)
	}
	if !authorityCutoverVersionAllowed(repeatOTPReissueMigration) {
		t.Fatal("repeat OTP-reissue head is not an accepted authority boundary")
	}
	if acceptedOwnerBootstrapRepeatOTPReissueRelationSHA256 != acceptedOwnerBootstrapOTPReissueRelationSHA256 {
		t.Fatal("repeat OTP reissue unexpectedly changes unrelated relation authority")
	}
}

func TestPhase1RuntimeAuthorityIncludesServiceabilityRepairBoundaries(t *testing.T) {
	const phase1RuntimeGrantsMigration int64 = 202608130034
	const serviceabilityPolicyRepairMigration int64 = 202608140035
	const storeSettingsConflictRepairMigration int64 = 202608140036
	const customerAddressSetupPolicyMigration int64 = 202608150037
	const customerCartSetupPolicyMigration int64 = 202608150038
	const orderWindowBookingRuntimeGrantMigration int64 = 202608150039
	const otpVerifiedHandoffRefreshGrantMigration int64 = 202608150040
	const phase1RouteRegistryMigration int64 = 202608150041
	if phase1RuntimeGrantsAuthorityHead != phase1RuntimeGrantsMigration {
		t.Fatalf(
			"Phase 1 runtime authority head = %d, want runtime grants migration %d",
			phase1RuntimeGrantsAuthorityHead,
			phase1RuntimeGrantsMigration,
		)
	}
	if serviceabilityPolicyRepairAuthorityHead != serviceabilityPolicyRepairMigration {
		t.Fatalf(
			"serviceability repair authority head = %d, want repair migration %d",
			serviceabilityPolicyRepairAuthorityHead,
			serviceabilityPolicyRepairMigration,
		)
	}
	if storeSettingsConflictRepairAuthorityHead != storeSettingsConflictRepairMigration {
		t.Fatalf(
			"store-settings conflict repair authority head = %d, want repair migration %d",
			storeSettingsConflictRepairAuthorityHead,
			storeSettingsConflictRepairMigration,
		)
	}
	if customerAddressSetupPolicyAuthorityHead != customerAddressSetupPolicyMigration {
		t.Fatalf(
			"customer-address setup-policy authority head = %d, want repair migration %d",
			customerAddressSetupPolicyAuthorityHead,
			customerAddressSetupPolicyMigration,
		)
	}
	if customerCartSetupPolicyAuthorityHead != customerCartSetupPolicyMigration {
		t.Fatalf(
			"customer-cart setup-policy authority head = %d, want repair migration %d",
			customerCartSetupPolicyAuthorityHead,
			customerCartSetupPolicyMigration,
		)
	}
	if orderWindowBookingRuntimeGrantAuthorityHead != orderWindowBookingRuntimeGrantMigration {
		t.Fatalf(
			"order-window booking runtime-grant authority head = %d, want migration %d",
			orderWindowBookingRuntimeGrantAuthorityHead,
			orderWindowBookingRuntimeGrantMigration,
		)
	}
	if otpVerifiedHandoffRefreshGrantAuthorityHead != otpVerifiedHandoffRefreshGrantMigration {
		t.Fatalf(
			"OTP verified-handoff refresh-grant authority head = %d, want migration %d",
			otpVerifiedHandoffRefreshGrantAuthorityHead,
			otpVerifiedHandoffRefreshGrantMigration,
		)
	}
	if phase1RouteRegistryAuthorityHead != phase1RouteRegistryMigration {
		t.Fatalf(
			"Phase 1 route-registry authority head = %d, want migration %d",
			phase1RouteRegistryAuthorityHead,
			phase1RouteRegistryMigration,
		)
	}
	if !authorityCutoverVersionAllowed(phase1RuntimeGrantsMigration) ||
		!authorityCutoverVersionAllowed(serviceabilityPolicyRepairMigration) ||
		!authorityCutoverVersionAllowed(storeSettingsConflictRepairMigration) ||
		!authorityCutoverVersionAllowed(customerAddressSetupPolicyMigration) ||
		!authorityCutoverVersionAllowed(customerCartSetupPolicyMigration) ||
		!authorityCutoverVersionAllowed(orderWindowBookingRuntimeGrantMigration) ||
		!authorityCutoverVersionAllowed(otpVerifiedHandoffRefreshGrantMigration) ||
		!authorityCutoverVersionAllowed(phase1RouteRegistryMigration) {
		t.Fatal("serviceability deployment boundaries are not accepted authority heads")
	}
	if acceptedServiceabilityPolicyRepairRelationSHA256 != acceptedPhase1RuntimeGrantsRelationSHA256 {
		t.Fatal("serviceability function repair unexpectedly changes unrelated relation authority")
	}
	if acceptedStoreSettingsConflictRepairRelationSHA256 != acceptedServiceabilityPolicyRepairRelationSHA256 {
		t.Fatal("store-settings function repair unexpectedly changes unrelated relation authority")
	}
	if acceptedCustomerAddressSetupPolicyRelationSHA256 != acceptedStoreSettingsConflictRepairRelationSHA256 {
		t.Fatal("customer-address function repair unexpectedly changes unrelated relation authority")
	}
	if acceptedCustomerCartSetupPolicyRelationSHA256 != acceptedCustomerAddressSetupPolicyRelationSHA256 {
		t.Fatal("customer-cart function repair unexpectedly changes unrelated relation authority")
	}
	if acceptedOrderWindowBookingRuntimeGrantRelationSHA256 == acceptedCustomerCartSetupPolicyRelationSHA256 {
		t.Fatal("order-window booking runtime grant did not attest its relation ACL change")
	}
	if acceptedOTPVerifiedHandoffRefreshGrantRelationSHA256 != acceptedOrderWindowBookingRuntimeGrantRelationSHA256 {
		t.Fatal("OTP verified-handoff refresh grant unexpectedly changes unrelated relation authority")
	}
	if acceptedPhase1RouteRegistryRelationSHA256 != acceptedOTPVerifiedHandoffRefreshGrantRelationSHA256 {
		t.Fatal("Phase 1 route registry unexpectedly changes unrelated relation authority")
	}
}

func TestAuthorityFunctionInventoryMatchesItsAcceptedBoundary(t *testing.T) {
	postCutoverCount := len(v2033PostCutoverOwnerFunctionSignatures)
	for _, test := range []struct {
		name    string
		version int64
		hash    string
		count   int
		want    bool
	}{
		{"original boundary", cutoverVersion, acceptedFunctionInventorySHA256, 0, true},
		{"legacy owner-bootstrap head", ownerBootstrapAuthorityLegacyHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"current owner-bootstrap head", ownerBootstrapAuthorityCurrentHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"widget-login owner-bootstrap head", ownerBootstrapAuthorityWidgetLoginHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"OTP-reissue owner-bootstrap head", ownerBootstrapAuthorityOTPReissueHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"repeat OTP-reissue owner-bootstrap head", ownerBootstrapAuthorityRepeatOTPReissueHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"Phase 1 runtime grants head", phase1RuntimeGrantsAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"serviceability repair head", serviceabilityPolicyRepairAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"store-settings conflict repair head", storeSettingsConflictRepairAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"customer-address setup-policy repair head", customerAddressSetupPolicyAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"customer-cart setup-policy repair head", customerCartSetupPolicyAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"order-window booking runtime-grant head", orderWindowBookingRuntimeGrantAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"OTP verified-handoff refresh-grant head", otpVerifiedHandoffRefreshGrantAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"Phase 1 route-registry head", phase1RouteRegistryAuthorityHead, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, true},
		{"post-cutover inventory at original boundary", cutoverVersion, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, false},
		{"original inventory at legacy owner-bootstrap head", ownerBootstrapAuthorityLegacyHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at current owner-bootstrap head", ownerBootstrapAuthorityCurrentHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at widget-login owner-bootstrap head", ownerBootstrapAuthorityWidgetLoginHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at OTP-reissue owner-bootstrap head", ownerBootstrapAuthorityOTPReissueHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at repeat OTP-reissue owner-bootstrap head", ownerBootstrapAuthorityRepeatOTPReissueHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at Phase 1 runtime grants head", phase1RuntimeGrantsAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at serviceability repair head", serviceabilityPolicyRepairAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at store-settings conflict repair head", storeSettingsConflictRepairAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at customer-address setup-policy repair head", customerAddressSetupPolicyAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at customer-cart setup-policy repair head", customerCartSetupPolicyAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at order-window booking runtime-grant head", orderWindowBookingRuntimeGrantAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"original inventory at OTP verified-handoff refresh-grant head", otpVerifiedHandoffRefreshGrantAuthorityHead, acceptedFunctionInventorySHA256, 0, false},
		{"unknown boundary", ownerBootstrapAuthorityLegacyHead + 1, acceptedV2033PostCutoverFunctionInventorySHA256, postCutoverCount, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := validateAuthorityFunctionInventoryPhase(test.version, test.hash, test.count)
			if (err == nil) != test.want {
				t.Fatalf("inventory phase validation error = %v, want accepted %t", err, test.want)
			}
		})
	}
}

func TestUnrelatedRelationInventoryHashIsDeterministicAndExact(t *testing.T) {
	first := map[string]string{
		"public.beta":  "r\x1fzapna_core_owner\x1f",
		"public.alpha": "r\x1fzapna_core_owner\x1f",
	}
	second := map[string]string{
		"public.alpha": "r\x1fzapna_core_owner\x1f",
		"public.beta":  "r\x1fzapna_core_owner\x1f",
	}
	baseline := hashUnrelatedRelationInventory(first)
	if baseline != hashUnrelatedRelationInventory(second) {
		t.Fatal("relation inventory hash depends on map iteration order")
	}
	second["public.beta"] = "r\x1fzapna_core_owner\x1fextra"
	if baseline == hashUnrelatedRelationInventory(second) {
		t.Fatal("relation inventory hash ignored authority drift")
	}
}

func TestValidateRelationOwnershipTransition(t *testing.T) {
	before := []relationOwnershipState{{Namespace: "public", Identity: "public.legacy", Owner: "application"}}
	if err := validateRelationOwnershipTransition(before, []relationOwnershipState{
		{Namespace: "public", Identity: "public.legacy", Owner: "application"},
		{Namespace: "public", Identity: "public.added", Owner: ownerRole},
	}); err != nil {
		t.Fatalf("safe additive owner rejected: %v", err)
	}
	for name, after := range map[string][]relationOwnershipState{
		"legacy changed": {{Namespace: "public", Identity: "public.legacy", Owner: ownerRole}},
		"legacy dropped": {},
		"migrator added": {
			{Namespace: "public", Identity: "public.legacy", Owner: "application"},
			{Namespace: "public", Identity: "public.added", Owner: migratorRole},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateRelationOwnershipTransition(before, after); err == nil {
				t.Fatal("unsafe relation ownership transition accepted")
			}
		})
	}
}

func TestValidateNamespaceTransitionRejectsNonPublicAdditions(t *testing.T) {
	before := validSchemaAuthority()
	if err := validateSchemaTransition(before, slicesCloneSchemaAuthority(before)); err != nil {
		t.Fatalf("unchanged namespace inventory rejected: %v", err)
	}
	added := slicesCloneSchemaAuthority(before)
	added = append(added, schemaAuthorityState{Name: "hostile", Owner: "application"})
	if err := validateSchemaTransition(before, added); err == nil {
		t.Fatal("non-public additive namespace was accepted")
	}
	changed := slicesCloneSchemaAuthority(before)
	changed[1].Owner = ownerRole
	if err := validateSchemaTransition(before, changed); err == nil {
		t.Fatal("pre-existing non-public namespace owner drift was accepted")
	}
}

func TestValidateDefaultACLInventoryRejectsNonOwnerAuthority(t *testing.T) {
	defaults, effective := validDefaultACLInventory()
	if err := validateDefaultACLInventory(defaults, effective); err != nil {
		t.Fatalf("safe default ACL inventory rejected: %v", err)
	}
	unrelatedOwnerGrantOption := cloneDefaultACL(defaults)
	unrelatedOwnerGrantOption = append(unrelatedOwnerGrantOption, defaultACLState{
		Owner: "legacy_owner", Namespace: "<global>", ObjectType: "tables",
		Entries: []defaultACLEntryState{{
			Grantor: "legacy_owner", Grantee: "legacy_owner", Privilege: "SELECT", Grantable: true,
		}},
	})
	if err := validateDefaultACLInventory(unrelatedOwnerGrantOption, effective); err != nil {
		t.Fatalf("safe unrelated owner-only grant option rejected: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func([]defaultACLState) []defaultACLState
	}{
		{"runtime owner", func(values []defaultACLState) []defaultACLState {
			values[0].Owner = runtimeRole
			values[0].Entries[0].Grantor = runtimeRole
			values[0].Entries[0].Grantee = runtimeRole
			return values
		}},
		{"non-owner grantee", func(values []defaultACLState) []defaultACLState {
			values[0].Entries = append(values[0].Entries, defaultACLEntryState{
				Grantor: ownerRole, Grantee: runtimeRole, Privilege: "EXECUTE",
			})
			return values
		}},
		{"grantor drift", func(values []defaultACLState) []defaultACLState {
			values[0].Entries[0].Grantor = "application"
			return values
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			hostile := test.mutate(cloneDefaultACL(defaults))
			if err := validateDefaultACLInventory(hostile, effective); err == nil {
				t.Fatal("unsafe default ACL inventory was accepted")
			}
		})
	}
}

func TestValidateMigrationSnapshotRequiresExplicitPgTempLast(t *testing.T) {
	base := validMigrationSnapshot()
	if err := validateMigrationSnapshot(base, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("explicit pg_temp-last search path rejected: %v", err)
	}
	for _, searchPath := range []string{
		"pg_catalog, public",
		"pg_temp, pg_catalog, public",
		"pg_catalog, pg_temp, public",
		"pg_catalog, public, pg_temp, hostile",
	} {
		t.Run(searchPath, func(t *testing.T) {
			snapshot := base.clone()
			snapshot.SearchPath = searchPath
			if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
				t.Fatal("unsafe migration search path was accepted")
			}
		})
	}
}

func TestValidateNamespaceAuthorityRejectsMigrationOwnerNonPublicAccess(t *testing.T) {
	base := validMigrationSnapshot()
	if err := validateSchemaAuthority(base.Schemas); err != nil {
		t.Fatalf("safe schema authority rejected: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*schemaAuthorityState)
	}{
		{"owner owns namespace", func(value *schemaAuthorityState) { value.Owner = ownerRole }},
		{"owner usage", func(value *schemaAuthorityState) { value.MigrationOwnerUsage = true }},
		{"owner create", func(value *schemaAuthorityState) { value.MigrationOwnerCreate = true }},
		{"migrator usage", func(value *schemaAuthorityState) { value.MigratorUsage = true }},
		{"runtime usage", func(value *schemaAuthorityState) { value.RuntimeUsage = true }},
		{"application usage", func(value *schemaAuthorityState) { value.ApplicationUsage = true }},
		{"public usage", func(value *schemaAuthorityState) {
			value.NonOwnerACL = append(value.NonOwnerACL, aclState{Grantee: "PUBLIC", Privilege: "USAGE"})
		}},
		{"bypass owner", func(value *schemaAuthorityState) { value.SchemaOwnerBypassRLS = true }},
	} {
		t.Run(test.name, func(t *testing.T) {
			schemas := slicesCloneSchemaAuthority(base.Schemas)
			test.mutate(&schemas[1])
			if err := validateSchemaAuthority(schemas); err == nil {
				t.Fatal("non-public namespace authority was accepted")
			}
		})
	}
}

func TestValidateDefaultACLInventoryPreservesEmptyRowsAndGrantor(t *testing.T) {
	before := []defaultACLState{{
		Owner: "application", Namespace: "<global>", ObjectType: "tables",
	}}
	if err := validateDefaultACLTransition(before, cloneDefaultACL(before), false); err != nil {
		t.Fatalf("unchanged empty default ACL row rejected: %v", err)
	}
	if err := validateDefaultACLTransition(before, nil, false); err == nil {
		t.Fatal("empty default ACL catalog row disappearance was accepted")
	}
	withEntry := []defaultACLState{{
		Owner: "application", Namespace: "public", ObjectType: "tables",
		Entries: []defaultACLEntryState{{
			Grantor: "application", Grantee: "application", Privilege: "SELECT",
		}},
	}}
	grantorDrift := cloneDefaultACL(withEntry)
	grantorDrift[0].Entries[0].Grantor = ownerRole
	if err := validateDefaultACLTransition(withEntry, grantorDrift, false); err == nil {
		t.Fatal("default ACL grantor drift was accepted")
	}
}

func TestValidateDefaultACLEffectiveOwnerDefaults(t *testing.T) {
	defaults, effective := validDefaultACLInventory()
	if err := validateDefaultACLInventory(defaults, effective); err != nil {
		t.Fatalf("safe effective owner defaults rejected: %v", err)
	}
	for _, test := range []struct {
		name   string
		mutate func(*defaultACLState)
	}{
		{"public function execute", func(value *defaultACLState) {
			value.Entries = append(value.Entries, defaultACLEntryState{
				Grantor: ownerRole, Grantee: "PUBLIC", Privilege: "EXECUTE",
			})
		}},
		{"runtime table select", func(value *defaultACLState) {
			value.Entries = append(value.Entries, defaultACLEntryState{
				Grantor: ownerRole, Grantee: runtimeRole, Privilege: "SELECT",
			})
		}},
		{"grant option", func(value *defaultACLState) { value.Entries[0].Grantable = true }},
	} {
		t.Run(test.name, func(t *testing.T) {
			hostile := cloneDefaultACL(effective)
			test.mutate(&hostile[0])
			if err := validateDefaultACLInventory(defaults, hostile); err == nil {
				t.Fatal("unsafe effective owner defaults were accepted")
			}
		})
	}
}

func TestValidateMigrationSnapshotRejectsContractDrift(t *testing.T) {
	base := validMigrationSnapshot()
	tests := []struct {
		name   string
		mutate func(*migrationSnapshot)
	}{
		{"session user", func(s *migrationSnapshot) { s.SessionUser = "application" }},
		{"current user", func(s *migrationSnapshot) { s.CurrentUser = "application" }},
		{"migrator login", func(s *migrationSnapshot) { s.Roles[migratorRole] = roleState{Name: migratorRole} }},
		{"migrator superuser", func(s *migrationSnapshot) { r := s.Roles[migratorRole]; r.Superuser = true; s.Roles[migratorRole] = r }},
		{"migrator bypass", func(s *migrationSnapshot) { r := s.Roles[migratorRole]; r.BypassRLS = false; s.Roles[migratorRole] = r }},
		{"migrator create database", func(s *migrationSnapshot) { r := s.Roles[migratorRole]; r.CreateDB = true; s.Roles[migratorRole] = r }},
		{"migrator create role", func(s *migrationSnapshot) { r := s.Roles[migratorRole]; r.CreateRole = true; s.Roles[migratorRole] = r }},
		{"migrator replication", func(s *migrationSnapshot) {
			r := s.Roles[migratorRole]
			r.Replication = true
			s.Roles[migratorRole] = r
		}},
		{"migrator inherit", func(s *migrationSnapshot) { r := s.Roles[migratorRole]; r.Inherit = true; s.Roles[migratorRole] = r }},
		{"migrator setting", func(s *migrationSnapshot) {
			r := s.Roles[migratorRole]
			r.Settings = []string{"default_transaction_isolation=serializable"}
			s.Roles[migratorRole] = r
		}},
		{"database setting", func(s *migrationSnapshot) {
			s.DatabaseSettings = []string{"default_transaction_isolation=serializable"}
		}},
		{"owner login", func(s *migrationSnapshot) { r := s.Roles[ownerRole]; r.CanLogin = true; s.Roles[ownerRole] = r }},
		{"owner bypass", func(s *migrationSnapshot) { r := s.Roles[ownerRole]; r.BypassRLS = true; s.Roles[ownerRole] = r }},
		{"runtime bypass", func(s *migrationSnapshot) { r := s.Roles[runtimeRole]; r.BypassRLS = true; s.Roles[runtimeRole] = r }},
		{"application noinherit", func(s *migrationSnapshot) {
			r := s.Roles[s.ApplicationRole]
			r.Inherit = false
			s.Roles[s.ApplicationRole] = r
		}},
		{"raw login", func(s *migrationSnapshot) { r := s.Roles[rawRole]; r.CanLogin = true; s.Roles[rawRole] = r }},
		{"maintenance bypass", func(s *migrationSnapshot) {
			r := s.Roles[maintenanceRole]
			r.BypassRLS = true
			s.Roles[maintenanceRole] = r
		}},
		{"missing membership", func(s *migrationSnapshot) { s.Memberships = nil }},
		{"admin membership", func(s *migrationSnapshot) { s.Memberships[0].Admin = true }},
		{"inherit membership", func(s *migrationSnapshot) { s.Memberships[0].Inherit = true }},
		{"unset membership", func(s *migrationSnapshot) { s.Memberships[0].Set = false }},
		{"inbound migrator membership", func(s *migrationSnapshot) {
			s.Memberships = append(s.Memberships, membershipState{Role: migratorRole, Member: "hostile", Set: true})
		}},
		{"runtime owner membership", func(s *migrationSnapshot) {
			s.Memberships = append(s.Memberships, membershipState{Role: ownerRole, Member: runtimeRole, Set: true})
		}},
		{"database owner", func(s *migrationSnapshot) { s.Owners["database"] = "application" }},
		{"schema owner", func(s *migrationSnapshot) { s.Owners["schema:public"] = "application" }},
		{"goose owner", func(s *migrationSnapshot) { s.Owners["table:goose_db_version"] = "application" }},
		{"goose sequence owner", func(s *migrationSnapshot) { s.Owners["sequence:goose_db_version_id_seq"] = "application" }},
		{"source owner", func(s *migrationSnapshot) { s.Owners["table:stock_snapshot"] = "application" }},
		{"outlet owner", func(s *migrationSnapshot) { s.Owners["table:outlet"] = "application" }},
		{"schema acl", func(s *migrationSnapshot) {
			s.SchemaACL = append(s.SchemaACL, aclState{Grantee: runtimeRole, Privilege: "CREATE"})
		}},
		{"database acl", func(s *migrationSnapshot) {
			s.DatabaseACL = append(s.DatabaseACL, aclState{Grantee: "PUBLIC", Privilege: "CONNECT"})
		}},
		{"reference acl", func(s *migrationSnapshot) {
			s.ReferenceACL["listing"] = append(s.ReferenceACL["listing"], aclState{Grantee: ownerRole, Privilege: "UPDATE"})
		}},
		{"outlet acl", func(s *migrationSnapshot) {
			s.ReferenceACL["outlet"] = append(
				s.ReferenceACL["outlet"],
				aclState{Grantee: runtimeRole, Privilege: "DELETE"},
			)
		}},
		{"missing V2-033 dependency acl", func(s *migrationSnapshot) { s.V2033DependencyACL = nil }},
		{"excess V2-033 dependency acl", func(s *migrationSnapshot) {
			s.V2033DependencyACL = append(s.V2033DependencyACL, aclState{Grantee: ownerRole, Privilege: "UPDATE"})
		}},
		{"grantable V2-033 dependency acl", func(s *migrationSnapshot) { s.V2033DependencyACL[0].Grantable = true }},
		{"V2-033 dependency owner", func(s *migrationSnapshot) { s.V2033DependencySecurity.Owner = "hostile" }},
		{"V2-033 dependency RLS disabled", func(s *migrationSnapshot) { s.V2033DependencySecurity.RLSEnabled = false }},
		{"V2-033 dependency FORCE RLS disabled", func(s *migrationSnapshot) { s.V2033DependencySecurity.RLSForced = false }},
		{"V2-033 dependency policy missing", func(s *migrationSnapshot) { s.V2033DependencySecurity.PolicyCount = 1 }},
		{"V2-033 dependency policy altered", func(s *migrationSnapshot) { s.V2033DependencySecurity.PolicySHA256 = strings.Repeat("f", 64) }},
		{"source acl", func(s *migrationSnapshot) {
			s.StockACL = append(s.StockACL, aclState{Grantee: runtimeRole, Privilege: "DELETE"})
		}},
		{"grantable source acl", func(s *migrationSnapshot) { s.StockACL[0].Grantable = true }},
		{"goose acl", func(s *migrationSnapshot) {
			s.GooseACL = append(s.GooseACL, aclState{Grantee: runtimeRole, Privilege: "UPDATE"})
		}},
		{"source RLS disabled", func(s *migrationSnapshot) { s.StockRLSEnabled = false }},
		{"source FORCE RLS disabled", func(s *migrationSnapshot) { s.StockRLSForced = false }},
		{"source policy widened", func(s *migrationSnapshot) { s.StockPolicy.Using = "true" }},
		{"migrator owned object", func(s *migrationSnapshot) { s.MigratorOwnedObjectCount = 1 }},
		{"bypass security definer", func(s *migrationSnapshot) { s.SecurityDefiners[0].OwnerBypassRLS = true }},
		{"function inventory", func(s *migrationSnapshot) { s.FunctionInventorySHA256 = strings.Repeat("f", 64) }},
		{"search path", func(s *migrationSnapshot) { s.SearchPath = "public, pg_catalog" }},
		{"row security", func(s *migrationSnapshot) { s.RowSecurity = "off" }},
		{"isolation", func(s *migrationSnapshot) { s.TransactionIsolation = "repeatable read" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			snapshot := base.clone()
			test.mutate(&snapshot)
			if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
				t.Fatal("contract drift was accepted")
			}
		})
	}
}

func TestValidateMigrationSnapshotAcceptsOwnerPhase(t *testing.T) {
	snapshot := validMigrationSnapshot()
	snapshot.CurrentUser = ownerRole
	if err := validateMigrationSnapshot(snapshot, migrationPhaseOwner); err != nil {
		t.Fatalf("owner phase rejected: %v", err)
	}
}

func TestValidateMigrationSnapshotAllowsOnlyPublicOwnerOwnedAdditiveFunctions(t *testing.T) {
	base := validMigrationSnapshot()
	base.Functions = []functionInventoryState{{
		Namespace: "public", Identity: "public.v2_004_additive()", Owner: ownerRole,
		ACL: "{zapna_core_owner=X/zapna_core_owner}",
	}}
	if err := validateMigrationSnapshot(base, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("public owner-owned additive function rejected: %v", err)
	}
	pinnedDefiner := base.clone()
	pinnedDefiner.Functions[0].SecurityDefiner = true
	pinnedDefiner.Functions[0].ConfigurationSettings = []string{"search_path=pg_catalog, public"}
	if err := validateMigrationSnapshot(pinnedDefiner, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("pinned owner-owned security definer rejected: %v", err)
	}
	hardenedDefiner := base.clone()
	hardenedDefiner.Functions[0].SecurityDefiner = true
	hardenedDefiner.Functions[0].ConfigurationSettings = []string{"search_path=pg_catalog, pg_temp"}
	if err := validateMigrationSnapshot(hardenedDefiner, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("hardened owner-owned security definer rejected: %v", err)
	}

	for _, test := range []struct {
		name   string
		mutate func(*functionInventoryState)
	}{
		{"non-owner", func(function *functionInventoryState) { function.Owner = base.ApplicationRole }},
		{"outside public", func(function *functionInventoryState) { function.Namespace = "hostile" }},
		{"bypass owner", func(function *functionInventoryState) { function.OwnerBypassRLS = true }},
		{"default privileges", func(function *functionInventoryState) { function.ACL = "" }},
		{"public execute", func(function *functionInventoryState) {
			function.NonOwnerACL = []functionACLState{{Grantee: "PUBLIC", Privilege: "EXECUTE"}}
		}},
		{"migrator execute", func(function *functionInventoryState) {
			function.NonOwnerACL = []functionACLState{{Grantee: migratorRole, Privilege: "EXECUTE"}}
		}},
		{"unexpected privilege", func(function *functionInventoryState) {
			function.NonOwnerACL = []functionACLState{{Grantee: runtimeRole, Privilege: "ALTER"}}
		}},
		{"grant option", func(function *functionInventoryState) {
			function.NonOwnerACL = []functionACLState{{Grantee: runtimeRole, Privilege: "EXECUTE", Grantable: true}}
		}},
		{"unpinned security definer", func(function *functionInventoryState) { function.SecurityDefiner = true }},
		{"hostile security definer suffix", func(function *functionInventoryState) {
			function.SecurityDefiner = true
			function.ConfigurationSettings = []string{"search_path=pg_catalog, public, hostile"}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			snapshot := base.clone()
			test.mutate(&snapshot.Functions[0])
			if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
				t.Fatal("unsafe additive function was accepted")
			}
		})
	}
}

func TestValidateMigrationSnapshotRejectsEveryRoleFlagAndMembershipOptionDrift(t *testing.T) {
	base := validMigrationSnapshot()
	for role := range base.Roles {
		for _, flag := range []struct {
			name string
			flip func(*roleState)
		}{
			{"login", func(value *roleState) { value.CanLogin = !value.CanLogin }},
			{"superuser", func(value *roleState) { value.Superuser = !value.Superuser }},
			{"bypass_rls", func(value *roleState) { value.BypassRLS = !value.BypassRLS }},
			{"create_database", func(value *roleState) { value.CreateDB = !value.CreateDB }},
			{"create_role", func(value *roleState) { value.CreateRole = !value.CreateRole }},
			{"replication", func(value *roleState) { value.Replication = !value.Replication }},
			{"inherit", func(value *roleState) { value.Inherit = !value.Inherit }},
		} {
			t.Run(role+"/"+flag.name, func(t *testing.T) {
				snapshot := base.clone()
				value := snapshot.Roles[role]
				flag.flip(&value)
				snapshot.Roles[role] = value
				if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
					t.Fatal("role flag drift was accepted")
				}
			})
		}
	}
	for index := range base.Memberships {
		for _, option := range []struct {
			name string
			flip func(*membershipState)
		}{
			{"admin", func(value *membershipState) { value.Admin = !value.Admin }},
			{"inherit", func(value *membershipState) { value.Inherit = !value.Inherit }},
			{"set", func(value *membershipState) { value.Set = !value.Set }},
		} {
			t.Run(option.name, func(t *testing.T) {
				snapshot := base.clone()
				option.flip(&snapshot.Memberships[index])
				if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
					t.Fatal("membership option drift was accepted")
				}
			})
		}
	}
}

func TestValidateCutoverOwnersRequiresOneExactOwnershipMode(t *testing.T) {
	if !(cutoverOwnershipLegacy < cutoverOwnershipRegistryAdoption &&
		cutoverOwnershipRegistryAdoption < cutoverOwnershipV2033Adoption &&
		cutoverOwnershipV2033Adoption < cutoverOwnershipV2033OutletReadoption &&
		cutoverOwnershipV2033OutletReadoption < cutoverOwnershipRegistryReadoption &&
		cutoverOwnershipRegistryReadoption < cutoverOwnershipCatalogAdoption &&
		cutoverOwnershipCatalogAdoption < cutoverOwnershipV2025ApprovalEvidenceAdoption &&
		cutoverOwnershipV2025ApprovalEvidenceAdoption < cutoverOwnershipOutletAdoption &&
		cutoverOwnershipOutletAdoption < cutoverOwnershipComplete) {
		t.Fatal("cutover ownership phases are not ordered through the outlet adoption")
	}
	legacy := withCatalogMigrationCutoverOwner(withV2033CutoverOwner(map[string]string{
		"database": "application", "schema:public": "application",
		"table:goose_db_version": "application", "sequence:goose_db_version_id_seq": "application",
		"table:stock_snapshot": "application", "table:upload_object": "application", "table:upload_guard_policy": "application",
		"table:api_namespace_registry": "application", "table:api_route_version": "application",
	}, "application"), "application")
	if phase, err := validateCutoverOwners(legacy, "application"); err != nil || phase != cutoverOwnershipLegacy {
		t.Fatalf("legacy owner set rejected: %v", err)
	}
	cutover := withCatalogMigrationCutoverOwner(withV2033CutoverOwner(map[string]string{
		"database": ownerRole, "schema:public": ownerRole,
		"table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole,
		"table:stock_snapshot": ownerRole, "table:upload_object": ownerRole, "table:upload_guard_policy": ownerRole,
		"table:api_namespace_registry": ownerRole, "table:api_route_version": ownerRole,
	}, ownerRole), ownerRole)
	if phase, err := validateCutoverOwners(cutover, "application"); err != nil || phase != cutoverOwnershipComplete {
		t.Fatalf("idempotent owner set rejected: %v", err)
	}
	priorAccepted := mapsClone(cutover)
	priorAccepted["table:outlet"] = "application"
	if phase, err := validateCutoverOwners(priorAccepted, "application"); err != nil ||
		phase != cutoverOwnershipOutletAdoption {
		t.Fatalf("prior accepted outlet-owner authority state rejected or mistaken for complete: phase=%d err=%v", phase, err)
	}
	hostileOutletOwner := mapsClone(cutover)
	hostileOutletOwner["table:outlet"] = "hostile"
	if _, err := validateCutoverOwners(hostileOutletOwner, "application"); err == nil {
		t.Fatal("hostile outlet owner state was accepted")
	}
	registryAdoption := mapsClone(cutover)
	registryAdoption["table:api_namespace_registry"] = "application"
	registryAdoption["table:api_route_version"] = "application"
	registryAdoption = withV2033CutoverOwner(registryAdoption, "application")
	registryAdoption = withCatalogMigrationCutoverOwner(registryAdoption, "application")
	if phase, err := validateCutoverOwners(registryAdoption, "application"); err != nil || phase != cutoverOwnershipRegistryAdoption {
		t.Fatalf("exact registry-adoption owner set rejected: %v", err)
	}
	registryReadoption := mapsClone(cutover)
	registryReadoption["table:api_namespace_registry"] = "application"
	registryReadoption["table:api_route_version"] = "application"
	registryReadoption["table:outlet"] = "application"
	registryReadoption["table:catalog_publish_approval_evidence"] = "application"
	if phase, err := validateCutoverOwners(registryReadoption, "application"); err != nil || phase != cutoverOwnershipRegistryReadoption {
		t.Fatalf("exact registry-readoption owner set rejected: %v", err)
	}
	v2033Adoption := withV2033CutoverOwner(mapsClone(cutover), "application")
	v2033Adoption["table:outlet"] = "application"
	v2033Adoption["table:catalog_publish_approval_evidence"] = "application"
	if phase, err := validateCutoverOwners(v2033Adoption, "application"); err != nil || phase != cutoverOwnershipV2033Adoption {
		t.Fatalf("exact V2-033-adoption owner set rejected: %v", err)
	}
	v2033OutletReadoption := withV2033CutoverOwner(mapsClone(cutover), "application")
	v2033OutletReadoption["table:catalog_publish_approval_evidence"] = "application"
	phase, err := validateCutoverOwners(v2033OutletReadoption, "application")
	if err != nil || phase != cutoverOwnershipV2033OutletReadoption {
		t.Fatalf("exact post-outlet V2-033-readoption owner set rejected: phase=%d err=%v", phase, err)
	}
	ownerFor := catalogMigrationOwnerForCutoverPhase(phase, "application")
	if ownerFor("product") != ownerRole ||
		ownerFor("outlet") != ownerRole ||
		ownerFor(v2025ApprovalEvidenceRelation) != "application" {
		t.Fatal("post-outlet V2-033-readoption catalog owner mapping drifted")
	}
	catalogAdoption := withCatalogMigrationCutoverOwner(mapsClone(cutover), "application")
	if phase, err := validateCutoverOwners(catalogAdoption, "application"); err != nil || phase != cutoverOwnershipCatalogAdoption {
		t.Fatalf("exact catalog-adoption owner set rejected: %v", err)
	}
	v2025ApprovalEvidenceAdoption := mapsClone(cutover)
	v2025ApprovalEvidenceAdoption["table:outlet"] = "application"
	v2025ApprovalEvidenceAdoption["table:catalog_publish_approval_evidence"] = "application"
	if phase, err := validateCutoverOwners(v2025ApprovalEvidenceAdoption, "application"); err != nil ||
		phase != cutoverOwnershipV2025ApprovalEvidenceAdoption {
		t.Fatalf("exact V2-025 approval-evidence adoption owner set rejected: %v", err)
	}
	partialOutletAdoption := mapsClone(priorAccepted)
	partialOutletAdoption["table:product"] = "application"
	if _, err := validateCutoverOwners(partialOutletAdoption, "application"); err == nil {
		t.Fatal("partial outlet-adoption owner state was accepted")
	}
	mixed := mapsClone(legacy)
	mixed["table:stock_snapshot"] = ownerRole
	if _, err := validateCutoverOwners(mixed, "application"); err == nil {
		t.Fatal("mixed owner state was accepted")
	}
	partialRegistryAdoption := mapsClone(registryAdoption)
	partialRegistryAdoption["table:api_route_version"] = ownerRole
	if _, err := validateCutoverOwners(partialRegistryAdoption, "application"); err == nil {
		t.Fatal("partial registry-adoption owner state was accepted")
	}
	partialV2033Adoption := mapsClone(v2033Adoption)
	partialV2033Adoption["table:stock_import_parse_run"] = ownerRole
	if _, err := validateCutoverOwners(partialV2033Adoption, "application"); err == nil {
		t.Fatal("partial V2-033-adoption owner state was accepted")
	}
	partialV2033OutletReadoption := mapsClone(v2033OutletReadoption)
	partialV2033OutletReadoption["table:product"] = "application"
	if _, err := validateCutoverOwners(partialV2033OutletReadoption, "application"); err == nil {
		t.Fatal("partial post-outlet V2-033-readoption owner state was accepted")
	}
	hostileV2033OutletReadoption := mapsClone(v2033OutletReadoption)
	hostileV2033OutletReadoption["table:outlet"] = "hostile"
	if _, err := validateCutoverOwners(hostileV2033OutletReadoption, "application"); err == nil {
		t.Fatal("hostile post-outlet V2-033-readoption owner state was accepted")
	}
	partialCatalogAdoption := mapsClone(catalogAdoption)
	partialCatalogAdoption["table:listing"] = ownerRole
	if _, err := validateCutoverOwners(partialCatalogAdoption, "application"); err == nil {
		t.Fatal("partial catalog-adoption owner state was accepted")
	}
	partialV2025ApprovalEvidenceAdoption := mapsClone(v2025ApprovalEvidenceAdoption)
	partialV2025ApprovalEvidenceAdoption["table:product"] = "application"
	if _, err := validateCutoverOwners(partialV2025ApprovalEvidenceAdoption, "application"); err == nil {
		t.Fatal("partial V2-025 approval-evidence adoption owner state was accepted")
	}
	unknown := mapsClone(legacy)
	unknown["database"] = "hostile"
	if _, err := validateCutoverOwners(unknown, "application"); err == nil {
		t.Fatal("unknown owner was accepted")
	}
}

func TestV2033CutoverFunctionInventoryAndOwnerNormalization(t *testing.T) {
	if len(v2033CutoverFunctionSignatures) != 14 {
		t.Fatalf("V2-033 cutover function count = %d, want 14", len(v2033CutoverFunctionSignatures))
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		if count := strings.Count(migrationSnapshotQuery, "'public."+signature+"'"); count != 1 {
			t.Fatalf("snapshot query exact regprocedure %s count = %d, want 1", signature, count)
		}
	}
	if strings.Contains(migrationSnapshotQuery, "'public.import_parser_errors_are_safe(text)'") {
		t.Fatal("snapshot query accepted a future V2-033 overload")
	}
	for _, signature := range []string{
		"import_parser_jsonb_string_array(jsonb)",
		"import_parser_jsonb_string_object(jsonb)",
		"import_parser_errors_are_safe(jsonb)",
		"seed_import_parser_guards_for_outlet()",
		"enforce_stock_import_parse_run_initial_state()",
		"protect_stock_import_parse_run_immutable_fields()",
		"lock_stock_import_staged_row_parent()",
		"transition_import_parse_run_v1(uuid,uuid,uuid,uuid,text,text,bigint)",
		"claim_import_parse_run_for_parsing_v1(uuid,uuid,uuid)",
		"finalize_import_parse_run_v1(uuid,uuid,uuid,uuid,bigint,integer)",
		"list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)",
		"reject_stock_import_staged_row_mutation()",
		"cleanup_import_parser_staged_rows_v1(uuid,uuid,uuid,uuid,text)",
		"resolve_import_parse_run_worker_scope_v1(uuid)",
	} {
		if !slices.Contains(v2033CutoverFunctionSignatures, signature) {
			t.Fatalf("V2-033 cutover function inventory omits %s", signature)
		}
	}

	legacy := []functionInventoryState{{
		Identity:     "public.import_parser_errors_are_safe(value jsonb)",
		Owner:        "application",
		V2033Cutover: true,
		Kind:         "f",
		ACL:          "{zapna_core_runtime=X/application}",
	}}
	adopted := []functionInventoryState{{
		Identity:     "public.import_parser_errors_are_safe(value jsonb)",
		Owner:        ownerRole,
		V2033Cutover: true,
		Kind:         "f",
		ACL:          "{zapna_core_runtime=X/zapna_core_owner}",
	}}
	if before, after := hashFunctionInventory(legacy, "application"), hashFunctionInventory(adopted, "application"); before != after {
		t.Fatalf("V2-033 owner-only transition changed normalized function inventory: %s != %s", before, after)
	}
	futureOverloadLegacy := []functionInventoryState{{
		Identity: "public.import_parser_errors_are_safe(value text)",
		Owner:    "application",
		Kind:     "f",
		ACL:      "{zapna_core_runtime=X/application}",
	}}
	futureOverloadAdopted := []functionInventoryState{{
		Identity: "public.import_parser_errors_are_safe(value text)",
		Owner:    ownerRole,
		Kind:     "f",
		ACL:      "{zapna_core_runtime=X/zapna_core_owner}",
	}}
	if before, after := hashFunctionInventory(futureOverloadLegacy, "application"), hashFunctionInventory(futureOverloadAdopted, "application"); before == after {
		t.Fatal("future overload was normalized as an accepted V2-033 regprocedure")
	}
	ownerOverload := []functionInventoryState{{
		Identity: "public.import_parser_errors_are_safe(value text)",
		Owner:    ownerRole,
		Kind:     "f",
		ACL:      "{zapna_core_owner=X/zapna_core_owner}",
	}}
	if baseline, hostile := hashFunctionInventory(nil, "application"), hashFunctionInventory(ownerOverload, "application"); baseline == hostile {
		t.Fatal("owner-owned overload of a closed V2-033 function name was skipped from the inventory")
	}
	snapshot := validMigrationSnapshot()
	snapshot.Functions = append(snapshot.Functions, functionInventoryState{
		Namespace: "public",
		Identity:  "public.import_parser_errors_are_safe(value text)",
		Owner:     ownerRole,
		Kind:      "f",
		ACL:       "{zapna_core_owner=X/zapna_core_owner}",
	})
	if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err == nil {
		t.Fatal("migration validation accepted an owner-owned overload of a closed V2-033 function name")
	}

	for _, testCase := range []struct {
		name     string
		function functionInventoryState
		want     bool
	}{
		{
			name: "existing owner function",
			function: functionInventoryState{
				Identity:              "public.existing_function()",
				ConfigurationSettings: []string{"search_path=pg_catalog, public"},
			},
			want: true,
		},
		{
			name: "V2-033 preserved pg_temp path",
			function: functionInventoryState{
				Identity:              "public.claim_import_parse_run_for_parsing_v1(p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid)",
				V2033Cutover:          true,
				ConfigurationSettings: []string{"search_path=pg_catalog, pg_temp"},
			},
			want: true,
		},
		{
			name: "unrelated hardened pg_temp path",
			function: functionInventoryState{
				Identity:              "public.unrelated_function()",
				ConfigurationSettings: []string{"search_path=pg_catalog, pg_temp"},
			},
			want: true,
		},
		{
			name: "future overload hardened pg_temp path",
			function: functionInventoryState{
				Identity:              "public.import_parser_errors_are_safe(value text)",
				ConfigurationSettings: []string{"search_path=pg_catalog, pg_temp"},
			},
			want: true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if got := hasAcceptedSecurityDefinerSearchPath(testCase.function); got != testCase.want {
				t.Fatalf("hasAcceptedSecurityDefinerSearchPath() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestSecurityDefinerSearchPathAcceptsOnlyExactCatalogFirstForms(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		settings []string
		want     bool
	}{
		{name: "legacy public", settings: []string{"search_path=pg_catalog, public"}, want: true},
		{name: "hardened temporary schema", settings: []string{"search_path=pg_catalog, pg_temp"}, want: true},
		{name: "missing", settings: nil},
		{name: "public only", settings: []string{"search_path=public"}},
		{name: "temporary only", settings: []string{"search_path=pg_temp"}},
		{name: "public first", settings: []string{"search_path=public, pg_catalog"}},
		{name: "temporary first", settings: []string{"search_path=pg_temp, pg_catalog"}},
		{name: "extra public", settings: []string{"search_path=pg_catalog, pg_temp, public"}},
		{name: "extra temporary", settings: []string{"search_path=pg_catalog, public, pg_temp"}},
		{name: "writable user schema", settings: []string{"search_path=pg_catalog, app_private"}},
		{name: "user alias", settings: []string{"search_path=pg_catalog, \"$user\""}},
		{name: "temporary alias", settings: []string{"search_path=pg_catalog, temp"}},
		{name: "session temporary schema", settings: []string{"search_path=pg_catalog, pg_temp_3"}},
		{name: "ambiguous duplicate settings", settings: []string{
			"search_path=pg_catalog, public",
			"search_path=pg_catalog, pg_temp",
		}},
		{name: "extra configuration", settings: []string{
			"search_path=pg_catalog, pg_temp",
			"statement_timeout=1s",
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			function := functionInventoryState{
				Identity:              "public.hardened_security_definer()",
				SecurityDefiner:       true,
				ConfigurationSettings: testCase.settings,
			}
			if got := hasAcceptedSecurityDefinerSearchPath(function); got != testCase.want {
				t.Fatalf("hasAcceptedSecurityDefinerSearchPath() = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestV2033PostCutoverOwnerFunctionsAreAnExactClosedSet(t *testing.T) {
	if len(v2033CutoverFunctionSignatures) != 14 {
		t.Fatalf("V2-033 original cutover inventory size = %d, want 14", len(v2033CutoverFunctionSignatures))
	}
	if len(v2033PostCutoverOwnerFunctionSignatures) != 6 {
		t.Fatalf(
			"V2-033 post-cutover owner-function inventory size = %d, want 6",
			len(v2033PostCutoverOwnerFunctionSignatures),
		)
	}

	for _, signature := range v2033PostCutoverOwnerFunctionSignatures {
		t.Run(signature, func(t *testing.T) {
			function := functionInventoryState{
				Namespace:             "public",
				Identity:              "public." + signature,
				Owner:                 ownerRole,
				V2033PostCutoverOwner: true,
				SecurityDefiner:       true,
				Kind:                  "f",
				ConfigurationSettings: []string{"search_path=pg_catalog, pg_temp"},
				ACL:                   "{zapna_core_owner=X/zapna_core_owner}",
			}
			if signature != "enforce_stock_import_parse_run_import_kind_lineage()" {
				function.NonOwnerACL = []functionACLState{{
					Grantee: runtimeRole, Privilege: "EXECUTE",
				}}
			}
			if err := validateV2033PostCutoverOwnerFunction(function); err != nil {
				t.Fatalf("exact post-cutover function rejected: %v", err)
			}
			if !hasAcceptedSecurityDefinerSearchPath(function) {
				t.Fatal("exact post-cutover function rejected its fixed pg_temp search path")
			}
		})
	}

	base := functionInventoryState{
		Namespace:             "public",
		Identity:              "public.claim_import_parse_run_for_parsing_v2(uuid,uuid,uuid)",
		Owner:                 ownerRole,
		V2033PostCutoverOwner: true,
		SecurityDefiner:       true,
		Kind:                  "f",
		ConfigurationSettings: []string{"search_path=pg_catalog, pg_temp"},
		ACL:                   "{zapna_core_owner=X/zapna_core_owner,zapna_core_runtime=X/zapna_core_owner}",
		NonOwnerACL: []functionACLState{{
			Grantee: runtimeRole, Privilege: "EXECUTE",
		}},
	}
	for _, testCase := range []struct {
		name   string
		mutate func(*functionInventoryState)
	}{
		{"hostile overload", func(function *functionInventoryState) {
			function.Identity = "public.claim_import_parse_run_for_parsing_v2(uuid,uuid,uuid,text)"
			function.V2033PostCutoverOwner = false
		}},
		{"unknown sixth identity", func(function *functionInventoryState) {
			function.Identity = "public.resolve_import_parse_run_worker_scope_v3(uuid)"
			function.V2033PostCutoverOwner = false
		}},
		{"unsafe search path", func(function *functionInventoryState) {
			function.ConfigurationSettings = []string{"search_path=pg_catalog, pg_temp, public"}
		}},
		{"wrong owner", func(function *functionInventoryState) {
			function.Owner = "zapna_it_app"
		}},
		{"invoker function", func(function *functionInventoryState) {
			function.SecurityDefiner = false
		}},
		{"raw executor ACL", func(function *functionInventoryState) {
			function.NonOwnerACL = []functionACLState{{
				Grantee: rawRole, Privilege: "EXECUTE",
			}}
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			function := base
			function.ConfigurationSettings = slices.Clone(base.ConfigurationSettings)
			function.NonOwnerACL = slices.Clone(base.NonOwnerACL)
			testCase.mutate(&function)
			if err := validateV2033PostCutoverOwnerFunction(function); err == nil {
				t.Fatal("unsafe post-cutover owner function was accepted")
			}
		})
	}
}

func TestV2033PostCutoverFunctionInventoryPreservesTheOriginalHashPhase(t *testing.T) {
	for _, testCase := range []struct {
		name  string
		hash  string
		count int
		want  bool
	}{
		{"original inventory", acceptedFunctionInventorySHA256, 0, true},
		{"exact post-cutover inventory", acceptedV2033PostCutoverFunctionInventorySHA256, len(v2033PostCutoverOwnerFunctionSignatures), true},
		{"post-cutover hash without identities", acceptedV2033PostCutoverFunctionInventorySHA256, 0, false},
		{"original hash after post-cutover", acceptedFunctionInventorySHA256, len(v2033PostCutoverOwnerFunctionSignatures), false},
		{"partial post-cutover inventory", acceptedV2033PostCutoverFunctionInventorySHA256, len(v2033PostCutoverOwnerFunctionSignatures) - 1, false},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			err := validateV2033FunctionInventorySHA256(testCase.hash, testCase.count)
			if (err == nil) != testCase.want {
				t.Fatalf("inventory validation error = %v, want accepted %t", err, testCase.want)
			}
		})
	}
}

func TestValidateCatalogSnapshotClosesV2033PostCutoverFunctionFamilies(t *testing.T) {
	safeGeneric := functionInventoryState{
		Namespace:             "public",
		Owner:                 ownerRole,
		SecurityDefiner:       true,
		Kind:                  "f",
		ConfigurationSettings: []string{"search_path=pg_catalog, public"},
		ACL:                   "{zapna_core_owner=X/zapna_core_owner,zapna_core_runtime=X/zapna_core_owner}",
		NonOwnerACL: []functionACLState{{
			Grantee: runtimeRole, Privilege: "EXECUTE",
		}},
	}
	for _, testCase := range []struct {
		name     string
		identity string
		want     bool
	}{
		{
			"unknown versioned sibling",
			"public.resolve_import_parse_run_worker_scope_v3(p_parse_run_id uuid)",
			false,
		},
		{
			"same-name lineage overload",
			"public.enforce_stock_import_parse_run_import_kind_lineage(hostile text)",
			false,
		},
		{
			"unrelated additive function",
			"public.v2_004_unrelated_additive(value text)",
			true,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			snapshot := validMigrationSnapshot()
			function := safeGeneric
			function.Identity = testCase.identity
			function.ConfigurationSettings = slices.Clone(safeGeneric.ConfigurationSettings)
			function.NonOwnerACL = slices.Clone(safeGeneric.NonOwnerACL)
			snapshot.Functions = append(snapshot.Functions, function)
			err := validateCatalogSnapshot(snapshot)
			if (err == nil) != testCase.want {
				t.Fatalf("catalog validation error = %v, want accepted %t", err, testCase.want)
			}
		})
	}
}

func TestV2033StagedRowColumnACLRequiresExactMatrix(t *testing.T) {
	want := expectedV2033StagedRowColumnACL()
	if len(want) != 26 {
		t.Fatalf("V2-033 staged-row column ACL count = %d, want 26", len(want))
	}
	if !sameColumnACL(want, want) {
		t.Fatal("exact V2-033 staged-row column ACL matrix was rejected")
	}
	for _, testCase := range []struct {
		name   string
		mutate func([]columnACLState) []columnACLState
	}{
		{
			name: "missing SELECT",
			mutate: func(values []columnACLState) []columnACLState {
				return slices.DeleteFunc(values, func(value columnACLState) bool {
					return value.Column == "tenant_id" && value.Privilege == "SELECT"
				})
			},
		},
		{
			name: "missing INSERT",
			mutate: func(values []columnACLState) []columnACLState {
				return slices.DeleteFunc(values, func(value columnACLState) bool {
					return value.Column == "raw_values_json" && value.Privilege == "INSERT"
				})
			},
		},
		{
			name: "grant option",
			mutate: func(values []columnACLState) []columnACLState {
				values[0].Grantable = true
				return values
			},
		},
		{
			name: "extra privilege",
			mutate: func(values []columnACLState) []columnACLState {
				return append(values, columnACLState{
					Column: "raw_values_json", Grantee: runtimeRole, Privilege: "SELECT",
				})
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			got := testCase.mutate(slices.Clone(want))
			if sameColumnACL(got, want) {
				t.Fatal("inexact V2-033 staged-row column ACL matrix was accepted")
			}
		})
	}
}

func TestCatalogMigrationColumnACLRequiresEmptyInventory(t *testing.T) {
	for _, relation := range catalogMigrationCutoverRelations {
		if err := validateCatalogMigrationColumnACL(relation, nil); err != nil {
			t.Fatalf("empty %s column ACL inventory rejected: %v", relation, err)
		}
		hostile := []columnACLState{{
			Column: "tenant_id", Grantee: "zapna_stale_catalog_reader",
			Privilege: "SELECT",
		}}
		if err := validateCatalogMigrationColumnACL(relation, hostile); err == nil {
			t.Fatalf("hostile %s column ACL inventory accepted", relation)
		}
	}
	if err := validateCatalogMigrationColumnACL("unmanaged_relation", nil); err == nil {
		t.Fatal("unmanaged relation accepted by catalog column ACL validator")
	}
}

func TestV2025ApprovalEvidenceUsesCatalogMigrationAuthority(t *testing.T) {
	if !slices.Contains(
		catalogMigrationCutoverRelations,
		"catalog_publish_approval_evidence",
	) {
		t.Fatal("V2-025 approval evidence is absent from catalog migration authority")
	}
}

func TestV2026RegistryOwnerColumnACLRequiresExactMatrix(t *testing.T) {
	want := expectedV2026RegistryOwnerColumnACL()
	if len(want) != 41 {
		t.Fatalf("V2-026 registry owner column ACL count = %d, want 41", len(want))
	}
	if err := validateV2026RegistryOwnerColumnACL(nil, want); err != nil {
		t.Fatalf("exact V2-026 registry owner ACL rejected: %v", err)
	}

	tests := []struct {
		name            string
		relationACL     []aclState
		mutateColumnACL func([]columnACLState) []columnACLState
	}{
		{
			name: "missing one entry",
			mutateColumnACL: func(values []columnACLState) []columnACLState {
				return slices.Delete(values, 0, 1)
			},
		},
		{
			name: "excess column",
			mutateColumnACL: func(values []columnACLState) []columnACLState {
				return append(values, columnACLState{
					Column: "disabled_at", Grantee: ownerRole, Privilege: "SELECT",
				})
			},
		},
		{
			name: "wrong privilege",
			mutateColumnACL: func(values []columnACLState) []columnACLState {
				values[0].Privilege = "REFERENCES"
				return values
			},
		},
		{
			name: "grant option",
			mutateColumnACL: func(values []columnACLState) []columnACLState {
				values[0].Grantable = true
				return values
			},
		},
		{
			name: "wrong grantee",
			mutateColumnACL: func(values []columnACLState) []columnACLState {
				values[0].Grantee = runtimeRole
				return values
			},
		},
	}
	for _, privilege := range []string{
		"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER",
	} {
		tests = append(tests, struct {
			name            string
			relationACL     []aclState
			mutateColumnACL func([]columnACLState) []columnACLState
		}{
			name:        "relation-level " + privilege,
			relationACL: []aclState{{Grantee: ownerRole, Privilege: privilege}},
		})
	}
	tests = append(tests, struct {
		name            string
		relationACL     []aclState
		mutateColumnACL func([]columnACLState) []columnACLState
	}{
		name:        "broad SELECT",
		relationACL: []aclState{{Grantee: ownerRole, Privilege: "SELECT"}},
	})

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := slices.Clone(want)
			if testCase.mutateColumnACL != nil {
				got = testCase.mutateColumnACL(got)
			}
			if err := validateV2026RegistryOwnerColumnACL(testCase.relationACL, got); err == nil {
				t.Fatal("inexact V2-026 registry owner ACL was accepted")
			}
		})
	}
}

func TestV2026RegistryAuthorityAcceptsOnlyLegacyOrExactPhase(t *testing.T) {
	legacy := validV2026RegistryAuthorityState(v2026RegistryAuthorityLegacy)
	if phase, err := validateV2026RegistryAuthority(legacy, "application"); err != nil || phase != v2026RegistryAuthorityLegacy {
		t.Fatalf("legacy V2-026 registry authority rejected: phase=%v err=%v", phase, err)
	}
	exact := validV2026RegistryAuthorityState(v2026RegistryAuthorityExact)
	if phase, err := validateV2026RegistryAuthority(exact, "application"); err != nil || phase != v2026RegistryAuthorityExact {
		t.Fatalf("exact V2-026 registry authority rejected: phase=%v err=%v", phase, err)
	}

	partial := exact.clone()
	partial.RLSEnabled = false
	if _, err := validateV2026RegistryAuthority(partial, "application"); err == nil {
		t.Fatal("RLS-disabled exact V2-026 registry authority was accepted")
	}
	partial = legacy.clone()
	partial.ColumnACL = slices.Clone(exact.ColumnACL)
	if _, err := validateV2026RegistryAuthority(partial, "application"); err == nil {
		t.Fatal("partial V2-026 registry column authority was accepted")
	}
	partial = legacy.clone()
	partial.Policies = slices.Clone(exact.Policies)
	if _, err := validateV2026RegistryAuthority(partial, "application"); err == nil {
		t.Fatal("legacy V2-026 registry state with a policy was accepted")
	}
}

func TestV2026RegistryCatalogDefinitionsRequireExactOrderedInventory(t *testing.T) {
	exact := validV2026RegistryAuthorityState(v2026RegistryAuthorityExact)
	if _, err := validateV2026RegistryAuthority(exact, "application"); err != nil {
		t.Fatalf("exact V2-026 registry catalog rejected: %v", err)
	}
	for _, testCase := range []struct {
		name   string
		mutate func(*v2026RegistryAuthorityState)
	}{
		{
			name: "same-name altered check constraint",
			mutate: func(state *v2026RegistryAuthorityState) {
				name, _, _ := strings.Cut(state.Constraints[0], "\x1f")
				state.Constraints[0] = name + "\x1fCHECK (true)"
			},
		},
		{
			name: "same-name altered index",
			mutate: func(state *v2026RegistryAuthorityState) {
				name, _, _ := strings.Cut(state.Indexes[1], "\x1f")
				state.Indexes[1] = name + "\x1fCREATE INDEX " + name +
					" ON public.auth_step_up_action USING btree (registry_version DESC)"
			},
		},
		{
			name: "unexpected trigger",
			mutate: func(state *v2026RegistryAuthorityState) {
				state.Triggers = []string{"auth_step_up_action_hostile\x1fCREATE TRIGGER auth_step_up_action_hostile"}
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			hostile := exact.clone()
			testCase.mutate(&hostile)
			hostile.CatalogSecuritySHA256 = hashV2026RegistryCatalogSecurity(hostile)
			if _, err := validateV2026RegistryAuthority(hostile, "application"); err == nil {
				t.Fatal("V2-026 registry catalog definition drift was accepted")
			}
		})
	}
}

func TestV2026RegistryPolicyRequiresExactSixKeyBarrier(t *testing.T) {
	exact := validV2026RegistryAuthorityState(v2026RegistryAuthorityExact)
	if _, err := validateV2026RegistryAuthority(exact, "application"); err != nil {
		t.Fatalf("exact V2-026 registry policy rejected: %v", err)
	}
	for _, testCase := range []struct {
		name   string
		mutate func(*v2026RegistryPolicyState)
	}{
		{name: "different name", mutate: func(policy *v2026RegistryPolicyState) { policy.Name += "_drift" }},
		{name: "wrong command", mutate: func(policy *v2026RegistryPolicyState) { policy.Command = "r" }},
		{name: "restrictive", mutate: func(policy *v2026RegistryPolicyState) { policy.Permissive = false }},
		{name: "wrong role", mutate: func(policy *v2026RegistryPolicyState) { policy.Roles = []string{runtimeRole} }},
		{name: "widened USING", mutate: func(policy *v2026RegistryPolicyState) { policy.Using = "true" }},
		{name: "mismatched WITH CHECK", mutate: func(policy *v2026RegistryPolicyState) { policy.WithCheck = "false" }},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			hostile := exact.clone()
			testCase.mutate(&hostile.Policies[0])
			if _, err := validateV2026RegistryAuthority(hostile, "application"); err == nil {
				t.Fatal("inexact V2-026 registry policy was accepted")
			}
		})
	}
	excess := exact.clone()
	excess.Policies = append(excess.Policies, excess.Policies[0])
	excess.Policies[1].Name += "_extra"
	if _, err := validateV2026RegistryAuthority(excess, "application"); err == nil {
		t.Fatal("excess V2-026 registry policy was accepted")
	}
}

func TestValidateMigrationSnapshotRejectsV2026RegistryAuthorityDrift(t *testing.T) {
	snapshot := validMigrationSnapshot()
	if err := validateMigrationSnapshot(snapshot, migrationPhaseAuthenticated); err != nil {
		t.Fatalf("valid migration snapshot rejected: %v", err)
	}
	for _, testCase := range []struct {
		name   string
		mutate func(*v2026RegistryAuthorityState)
	}{
		{name: "wrong owner", mutate: func(state *v2026RegistryAuthorityState) { state.Owner = ownerRole }},
		{name: "relation ACL", mutate: func(state *v2026RegistryAuthorityState) {
			state.RelationACL = []aclState{{Grantee: ownerRole, Privilege: "SELECT"}}
		}},
		{name: "FORCE RLS", mutate: func(state *v2026RegistryAuthorityState) { state.RLSForced = true }},
		{name: "policy drift", mutate: func(state *v2026RegistryAuthorityState) { state.Policies[0].Using = "true" }},
		{name: "same-name altered check constraint", mutate: func(state *v2026RegistryAuthorityState) {
			name, _, _ := strings.Cut(state.Constraints[0], "\x1f")
			state.Constraints[0] = name + "\x1fCHECK (true)"
			state.CatalogSecuritySHA256 = hashV2026RegistryCatalogSecurity(*state)
		}},
		{name: "same-name altered index", mutate: func(state *v2026RegistryAuthorityState) {
			name, _, _ := strings.Cut(state.Indexes[1], "\x1f")
			state.Indexes[1] = name + "\x1fCREATE INDEX " + name +
				" ON public.auth_step_up_action USING btree (registry_version DESC)"
			state.CatalogSecuritySHA256 = hashV2026RegistryCatalogSecurity(*state)
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			hostile := snapshot.clone()
			testCase.mutate(&hostile.V2026RegistryAuthority)
			if err := validateMigrationSnapshot(hostile, migrationPhaseAuthenticated); err == nil {
				t.Fatal("migration snapshot with V2-026 registry authority drift was accepted")
			}
		})
	}
}

func TestValidateOwnerHasNoUnmanagedV2026RegistryAuthority(t *testing.T) {
	want := make([]relationColumnACLState, 0, 41)
	for _, acl := range expectedV2026RegistryOwnerColumnACL() {
		want = append(want, relationColumnACLState{
			Relation: "public.auth_step_up_action",
			ACL:      acl,
		})
	}
	if !sameRelationColumnACL(want, want) {
		t.Fatal("exact managed V2-026 registry column authority was rejected")
	}
	for _, testCase := range []struct {
		name   string
		mutate func([]relationColumnACLState) []relationColumnACLState
	}{
		{name: "partial", mutate: func(values []relationColumnACLState) []relationColumnACLState {
			return slices.Delete(values, 0, 1)
		}},
		{name: "excess", mutate: func(values []relationColumnACLState) []relationColumnACLState {
			return append(values, relationColumnACLState{
				Relation: "public.unmanaged",
				ACL: columnACLState{
					Column: "secret", Grantee: ownerRole, Privilege: "SELECT",
				},
			})
		}},
		{name: "wrong grantee", mutate: func(values []relationColumnACLState) []relationColumnACLState {
			values[0].ACL.Grantee = runtimeRole
			return values
		}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if sameRelationColumnACL(testCase.mutate(slices.Clone(want)), want) {
				t.Fatal("unmanaged V2-026 registry column authority was accepted")
			}
		})
	}

	relationGrant := validV2026RegistryAuthorityState(v2026RegistryAuthorityExact)
	relationGrant.RelationACL = []aclState{{Grantee: ownerRole, Privilege: "SELECT"}}
	if _, err := validateV2026RegistryAuthority(relationGrant, "application"); err == nil {
		t.Fatal("relation-level V2-026 registry authority was accepted")
	}

	defaultGrant := validMigrationSnapshot()
	defaultGrant.DefaultACL = append(defaultGrant.DefaultACL, defaultACLState{
		Owner: "application", Namespace: "<global>", ObjectType: "tables",
		Entries: []defaultACLEntryState{{
			Grantor: "application", Grantee: ownerRole, Privilege: "SELECT",
		}},
	})
	if err := validateCatalogSnapshot(defaultGrant); err == nil {
		t.Fatal("default-derived owner authority was accepted")
	}
}

func withV2033CutoverOwner(owners map[string]string, owner string) map[string]string {
	for _, relation := range []string{
		"stock_import_parse_run",
		"stock_import_staged_row",
		"import_parser_guard_policy",
	} {
		owners["table:"+relation] = owner
	}
	for _, signature := range []string{
		"import_parser_jsonb_string_array(jsonb)",
		"import_parser_jsonb_string_object(jsonb)",
		"import_parser_errors_are_safe(jsonb)",
		"seed_import_parser_guards_for_outlet()",
		"enforce_stock_import_parse_run_initial_state()",
		"protect_stock_import_parse_run_immutable_fields()",
		"lock_stock_import_staged_row_parent()",
		"transition_import_parse_run_v1(uuid,uuid,uuid,uuid,text,text,bigint)",
		"claim_import_parse_run_for_parsing_v1(uuid,uuid,uuid)",
		"finalize_import_parse_run_v1(uuid,uuid,uuid,uuid,bigint,integer)",
		"list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)",
		"reject_stock_import_staged_row_mutation()",
		"cleanup_import_parser_staged_rows_v1(uuid,uuid,uuid,uuid,text)",
		"resolve_import_parse_run_worker_scope_v1(uuid)",
	} {
		owners["function:"+signature] = owner
	}
	return owners
}

func withCatalogMigrationCutoverOwner(owners map[string]string, owner string) map[string]string {
	for _, relation := range catalogMigrationCutoverRelations {
		owners["table:"+relation] = owner
	}
	return owners
}

func mapsClone(source map[string]string) map[string]string {
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}

func testEvidencePath(t *testing.T, name string) (string, string) {
	t.Helper()
	root := t.TempDir()
	implementation := filepath.Join(root, "implementation")
	if err := os.Mkdir(implementation, 0o700); err != nil {
		t.Fatal(err)
	}
	attempt := filepath.Join(implementation, "release-1")
	return filepath.Join(attempt, name), attempt
}

func testAuthorityEvidence(candidate, release string) evidenceRecord {
	return evidenceRecord{
		SchemaVersion: "v2-004.migration-authority.v1", CandidateSHA: candidate, ReleaseID: release,
		CommandKind: "authority_cutover", StartedAt: "2026-07-22T00:00:00Z", EndedAt: "2026-07-22T00:00:01Z",
		DurationMS: 1000, PriorGooseVersion: int64ptr(cutoverVersion), FinalGooseVersion: int64ptr(cutoverVersion),
		EndpointSHA256: strings.Repeat("b", 64), RoleContract: "passed", ConnectionBoundaryContract: "failed",
		OwnerACLContract: "passed", SecurityDefinerContract: "passed", ExitCode: 0,
	}
}

func TestValidateDatabaseURLRejectsStartupAuthorityAndUnknownParameters(t *testing.T) {
	for _, raw := range []string{
		"postgres://user:secret@db.example/zapna?sslmode=require&role=zapna_core_owner",
		"postgres://user:secret@db.example/zapna?sslmode=require&options=-csearch_path%3Dpublic",
		"postgres://user:secret@db.example/zapna?sslmode=require&session_authorization=postgres",
		"postgres://user:secret@db.example/zapna?sslmode=require&statement_timeout=1",
	} {
		if err := validateDatabaseURL(raw); err == nil {
			t.Fatalf("startup parameter accepted for %q", raw)
		}
	}
	if err := validateDatabaseURL("postgres://user:secret@db.example/zapna?sslmode=require&connect_timeout=5&application_name=core-migrate"); err != nil {
		t.Fatalf("ordinary connection parameters rejected: %v", err)
	}
}

func TestWriteEvidenceAtomicallyEmitsOnlyTheExactSchema(t *testing.T) {
	path, attempt := testEvidencePath(t, "migration.json")
	authorityPath := filepath.Join(attempt, "authority.json")
	if err := writeEvidence(authorityPath, testAuthorityEvidence(strings.Repeat("a", 40), "release-1")); err != nil {
		t.Fatal(err)
	}
	evidence := evidenceRecord{
		SchemaVersion: "v2-004.migration-run.v1", CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1",
		CommandKind: "migration_up", StartedAt: "2026-07-22T00:00:00Z", EndedAt: "2026-07-22T00:00:01Z",
		DurationMS: 1000, PriorGooseVersion: int64ptr(202607190050), FinalGooseVersion: int64ptr(202607190050),
		EndpointSHA256: strings.Repeat("b", 64), RoleContract: "passed", ConnectionBoundaryContract: "passed",
		OwnerACLContract: "passed", SecurityDefinerContract: "passed", ExitCode: 0,
	}
	if err := writeEvidence(path, evidence); err != nil {
		t.Fatal(err)
	}
	failureClass := "postflight_failed"
	retry := evidence
	retry.StartedAt = "2026-07-22T00:00:02Z"
	retry.EndedAt = "2026-07-22T00:00:03Z"
	retry.ExitCode = 1
	retry.ErrorClass = &failureClass
	if err := writeEvidence(path, retry); err != nil {
		t.Fatalf("same-identity retry evidence was not atomically re-emitted: %v", err)
	}
	unrelated := retry
	unrelated.CandidateSHA = strings.Repeat("c", 40)
	if err := writeEvidence(path, unrelated); err == nil {
		t.Fatal("unrelated evidence was replaced")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 16 || decoded["candidate_sha"] != evidence.CandidateSHA || decoded["command_kind"] != "migration_up" || decoded["exit_code"] != float64(1) {
		t.Fatalf("unexpected evidence schema: %#v", decoded)
	}
	serialized := string(data)
	for _, forbidden := range []string{"postgres://", "secret", "database_name", "tenant_id", "sql"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("evidence contains forbidden %q", forbidden)
		}
	}
}

func TestWriteEvidenceRejectsSameIdentityMalformedExistingArtifact(t *testing.T) {
	base := evidenceRecord{
		SchemaVersion: "v2-004.migration-run.v1", CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1",
		CommandKind: "migration_up", StartedAt: "2026-07-22T00:00:00Z", EndedAt: "2026-07-22T00:00:01Z",
		DurationMS: 1000, PriorGooseVersion: int64ptr(202607190050), FinalGooseVersion: int64ptr(202607190050),
		EndpointSHA256: strings.Repeat("b", 64), RoleContract: "passed", ConnectionBoundaryContract: "passed",
		OwnerACLContract: "passed", SecurityDefinerContract: "passed", ExitCode: 0,
	}
	authorityBase := base
	authorityBase.SchemaVersion = "v2-004.migration-authority.v1"
	authorityBase.CommandKind = "authority_cutover"
	authorityBase.ConnectionBoundaryContract = "failed"
	failureClass := "postflight_failed"
	for _, test := range []struct {
		name   string
		base   evidenceRecord
		mutate func(*evidenceRecord)
	}{
		{name: "malformed enum", mutate: func(value *evidenceRecord) { value.RoleContract = "unknown" }},
		{name: "malformed exit", mutate: func(value *evidenceRecord) { value.ExitCode = 1 }},
		{name: "malformed timestamp", mutate: func(value *evidenceRecord) { value.StartedAt = "not-a-timestamp" }},
		{name: "reverse timestamp", mutate: func(value *evidenceRecord) { value.EndedAt = "2026-07-21T23:59:59Z" }},
		{name: "malformed error class", mutate: func(value *evidenceRecord) { value.ErrorClass = &failureClass }},
		{name: "unknown schema with empty command", mutate: func(value *evidenceRecord) {
			value.SchemaVersion = "v2-004.unknown.v1"
			value.CommandKind = ""
		}},
		{name: "non-UTC start timestamp", mutate: func(value *evidenceRecord) {
			value.StartedAt = "2026-07-22T00:00:00+01:00"
			value.EndedAt = "2026-07-22T00:00:01+01:00"
		}},
		{name: "non-UTC end timestamp", mutate: func(value *evidenceRecord) {
			value.StartedAt = "2026-07-21T23:00:00Z"
			value.EndedAt = "2026-07-22T00:00:01+01:00"
		}},
		{name: "noncanonical UTC offset", mutate: func(value *evidenceRecord) {
			value.StartedAt = "2026-07-22T00:00:00+00:00"
			value.EndedAt = "2026-07-22T00:00:01+00:00"
		}},
		{name: "authority boundary attested", base: authorityBase, mutate: func(value *evidenceRecord) { value.ConnectionBoundaryContract = "passed" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			caseBase := test.base
			if caseBase.SchemaVersion == "" {
				caseBase = base
			}
			artifactName := "migration.json"
			if caseBase.CommandKind == "authority_cutover" {
				artifactName = "authority.json"
			}
			path, attempt := testEvidencePath(t, artifactName)
			if caseBase.CommandKind == "migration_up" {
				if err := writeEvidence(filepath.Join(attempt, "authority.json"), testAuthorityEvidence(caseBase.CandidateSHA, caseBase.ReleaseID)); err != nil {
					t.Fatal(err)
				}
			}
			if err := writeEvidence(path, caseBase); err != nil {
				t.Fatal(err)
			}
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			malformed := caseBase
			test.mutate(&malformed)
			data, err := json.MarshalIndent(malformed, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			data = append(data, '\n')
			if test.name == "unknown schema with empty command" {
				freshPath, _ := testEvidencePath(t, "migration.json")
				if err := writeEvidence(freshPath, malformed); err == nil {
					t.Fatal("unknown schema with empty command was accepted for a new artifact")
				}
				if _, err := os.Stat(freshPath); !os.IsNotExist(err) {
					t.Fatalf("rejected new artifact left bytes at %s", freshPath)
				}
			}
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			retry := caseBase
			retry.StartedAt = "2026-07-22T00:00:02Z"
			retry.EndedAt = "2026-07-22T00:00:03Z"
			if err := writeEvidence(path, retry); err == nil {
				t.Fatal("malformed same-identity evidence was replaced")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatal("malformed evidence bytes changed after rejected replacement")
			}
			if err := os.WriteFile(path, original, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := writeEvidence(path, retry); err != nil {
				t.Fatalf("valid retry was rejected: %v", err)
			}
		})
	}
}

func TestEvidenceTargetRejectsPathProvenanceAndAttemptModes(t *testing.T) {
	path, attempt := testEvidencePath(t, "authority.json")
	if _, err := prepareEvidenceTarget(filepath.Join(filepath.Dir(filepath.Dir(attempt)), "authority.json"), "release-1", "authority_cutover", true); err == nil {
		t.Fatal("artifact outside implementation/release attempt was accepted")
	}
	if runtime.GOOS != "windows" {
		if err := os.Mkdir(attempt, 0o750); err != nil {
			t.Fatal(err)
		}
		if _, err := prepareEvidenceTarget(path, "release-1", "authority_cutover", true); err == nil {
			t.Fatal("wrong attempt mode was accepted")
		}
	} else if _, err := prepareEvidenceTarget(path, "release-1", "authority_cutover", true); err != nil {
		t.Fatalf("Windows attempt directory was rejected by Unix mode semantics: %v", err)
	}
}

func TestEvidenceTargetRejectsUnixSpecialAttemptModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows mode bits do not represent the ACL contract")
	}
	path, attempt := testEvidencePath(t, "authority.json")
	if err := os.Mkdir(attempt, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, special := range []os.FileMode{os.ModeSetuid, os.ModeSetgid, os.ModeSticky} {
		if err := os.Chmod(attempt, 0o700|special); err != nil {
			t.Fatal(err)
		}
		if _, err := prepareEvidenceTarget(path, "release-1", "authority_cutover", true); err == nil {
			t.Fatalf("special mode %v was accepted", special)
		}
	}
}

func TestEvidenceTargetRejectsSymlinkAttempt(t *testing.T) {
	path, attempt := testEvidencePath(t, "authority.json")
	target := filepath.Join(filepath.Dir(attempt), "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, attempt); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := prepareEvidenceTarget(path, "release-1", "authority_cutover", true); err == nil {
		t.Fatal("symlink attempt directory was accepted")
	}
}

func TestMigrationEvidenceRequiresSuccessfulAuthority(t *testing.T) {
	path, _ := testEvidencePath(t, "migration.json")
	evidence := evidenceRecord{
		SchemaVersion: "v2-004.migration-run.v1", CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1",
		CommandKind: "migration_up", StartedAt: "2026-07-22T00:00:00Z", EndedAt: "2026-07-22T00:00:01Z",
		DurationMS: 1000, PriorGooseVersion: int64ptr(cutoverVersion), FinalGooseVersion: int64ptr(cutoverVersion),
		EndpointSHA256: strings.Repeat("c", 64), RoleContract: "passed", ConnectionBoundaryContract: "passed",
		OwnerACLContract: "passed", SecurityDefinerContract: "passed", ExitCode: 0,
	}
	if err := writeEvidence(path, evidence); err == nil {
		t.Fatal("migration evidence was written before authority")
	}
}

func TestEvidenceAttemptLockFailsClosedOnContention(t *testing.T) {
	if os.Getenv("ZAPNA_EVIDENCE_LOCK_CHILD") == "1" {
		if _, err := acquireEvidenceAttemptLock(os.Getenv("ZAPNA_EVIDENCE_LOCK_ATTEMPT")); err != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	_, attempt := testEvidencePath(t, "authority.json")
	if err := os.Mkdir(attempt, 0o700); err != nil {
		t.Fatal(err)
	}
	release, err := acquireEvidenceAttemptLock(attempt)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := acquireEvidenceAttemptLock(attempt); err == nil {
		t.Fatal("concurrent evidence writer acquired an attempt lock")
	}
}

func TestEvidenceAttemptLockReleasedAfterProcessExit(t *testing.T) {
	if os.Getenv("ZAPNA_EVIDENCE_LOCK_CHILD") == "1" {
		release, err := acquireEvidenceAttemptLock(os.Getenv("ZAPNA_EVIDENCE_LOCK_ATTEMPT"))
		if err != nil {
			os.Exit(2)
		}
		_ = release
		os.Exit(0)
	}
	_, attempt := testEvidencePath(t, "authority.json")
	if err := os.Mkdir(attempt, 0o700); err != nil {
		t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestEvidenceAttemptLockReleasedAfterProcessExit$", "-test.v")
	command.Env = append(os.Environ(), "ZAPNA_EVIDENCE_LOCK_CHILD=1", "ZAPNA_EVIDENCE_LOCK_ATTEMPT="+attempt)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("lock holder subprocess failed: %v\n%s", err, output)
	}
	release, err := acquireEvidenceAttemptLock(attempt)
	if err != nil {
		t.Fatalf("lock was not released after holder exit: %v", err)
	}
	release()
}

func TestValidateEvidenceRecordRejectsDurationAndVersionReversal(t *testing.T) {
	evidence := testAuthorityEvidence(strings.Repeat("a", 40), "release-1")
	evidence.DurationMS++
	if err := validateEvidenceRecord(evidence); err == nil {
		t.Fatal("duration mismatch was accepted")
	}
	evidence = testAuthorityEvidence(strings.Repeat("a", 40), "release-1")
	prior := cutoverVersion
	final := cutoverVersion - 1
	evidence.PriorGooseVersion = &prior
	evidence.FinalGooseVersion = &final
	if err := validateEvidenceRecord(evidence); err == nil {
		t.Fatal("goose version reversal was accepted")
	}
	evidence = testAuthorityEvidence(strings.Repeat("a", 40), "release-1")
	evidence.PriorGooseVersion = nil
	if err := validateEvidenceRecord(evidence); err == nil {
		t.Fatal("successful evidence with null prior version was accepted")
	}
}

func validMigrationSnapshot() migrationSnapshot {
	defaults, effectiveDefaults := validDefaultACLInventory()
	return migrationSnapshot{
		BackendPID: 1234, SessionUser: migratorRole, CurrentUser: migratorRole, SearchPath: "pg_catalog, public, pg_temp", RowSecurity: "on", TransactionIsolation: "read committed",
		ApplicationRole: "application",
		Roles: map[string]roleState{
			migratorRole: {Name: migratorRole, CanLogin: true, BypassRLS: true},
			ownerRole:    {Name: ownerRole}, runtimeRole: {Name: runtimeRole}, rawRole: {Name: rawRole}, maintenanceRole: {Name: maintenanceRole},
			"application": {Name: "application", CanLogin: true, Inherit: true},
		},
		Memberships: []membershipState{{Role: ownerRole, Member: migratorRole, Set: true}, {Role: runtimeRole, Member: "application", Inherit: true}},
		Owners: map[string]string{
			"database": ownerRole, "schema:public": ownerRole,
			"table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole,
			"table:stock_snapshot": ownerRole, "table:product": ownerRole, "table:listing": ownerRole,
			"table:outlet": ownerRole, "table:catalog_publish_ledger": ownerRole,
			"table:catalog_publish_approval_evidence": ownerRole,
		},
		DatabaseACL:     []aclState{{Grantee: migratorRole, Privilege: "CONNECT"}, {Grantee: runtimeRole, Privilege: "CONNECT"}, {Grantee: runtimeRole, Privilege: "TEMPORARY"}},
		SchemaACL:       []aclState{{Grantee: migratorRole, Privilege: "USAGE"}, {Grantee: runtimeRole, Privilege: "USAGE"}},
		StockACL:        []aclState{{Grantee: runtimeRole, Privilege: "SELECT"}, {Grantee: runtimeRole, Privilege: "INSERT"}, {Grantee: runtimeRole, Privilege: "UPDATE"}},
		GooseACL:        []aclState{{Grantee: runtimeRole, Privilege: "SELECT"}},
		StockRLSEnabled: true,
		StockRLSForced:  true,
		StockPolicy: policyState{
			Name: "stock_snapshot_tenant_isolation", Command: "*", Permissive: true, PublicOnly: true,
			Using: expectedStockPolicyExpression, WithCheck: expectedStockPolicyExpression,
		},
		ReferenceACL: map[string][]aclState{
			"store": {
				{Grantee: ownerRole, Privilege: "INSERT"},
				{Grantee: ownerRole, Privilege: "REFERENCES"},
			},
			"outlet": {
				{Grantee: runtimeRole, Privilege: "INSERT"},
				{Grantee: runtimeRole, Privilege: "SELECT"},
				{Grantee: runtimeRole, Privilege: "UPDATE"},
			},
			"listing": {
				{Grantee: ownerRole, Privilege: "DELETE"},
				{Grantee: ownerRole, Privilege: "INSERT"},
				{Grantee: ownerRole, Privilege: "REFERENCES"},
				{Grantee: ownerRole, Privilege: "SELECT"},
				{Grantee: ownerRole, Privilege: "TRIGGER"},
				{Grantee: ownerRole, Privilege: "TRUNCATE"},
				{Grantee: ownerRole, Privilege: "UPDATE"},
			},
		},
		V2033DependencyACL: []aclState{
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		V2033DependencySecurity: v2033DependencySecurityState{Owner: "application", RLSEnabled: true, RLSForced: true, PolicyCount: 2, PolicySHA256: acceptedV2033DependencyPolicySHA256},
		V2026RegistryAuthority:  validV2026RegistryAuthorityState(v2026RegistryAuthorityExact),
		SecurityDefiners:        []functionState{{Identity: "public.fn()", Owner: "application"}},
		Schemas:                 validSchemaAuthority(),
		DefaultACL:              defaults,
		EffectiveOwnerDefaults:  effectiveDefaults,
		FunctionInventorySHA256: acceptedFunctionInventorySHA256,
	}
}

func validV2026RegistryAuthorityState(phase v2026RegistryAuthorityPhase) v2026RegistryAuthorityState {
	state := v2026RegistryAuthorityState{
		Owner:       "application",
		Columns:     slices.Clone(expectedV2026RegistryColumns),
		Constraints: slices.Clone(expectedV2026RegistryConstraints),
		Indexes:     slices.Clone(expectedV2026RegistryIndexes),
		Triggers:    slices.Clone(expectedV2026RegistryTriggers),
	}
	if phase == v2026RegistryAuthorityExact {
		state.RLSEnabled = true
		state.ColumnACL = expectedV2026RegistryOwnerColumnACL()
		state.Policies = []v2026RegistryPolicyState{expectedV2026RegistryPolicy()}
	}
	state.CatalogSecuritySHA256 = expectedV2026RegistryCatalogSecuritySHA256(state.Owner)
	return state
}

func validSchemaAuthority() []schemaAuthorityState {
	return []schemaAuthorityState{
		{
			Name: "public", Owner: ownerRole,
			NonOwnerACL: []aclState{
				{Grantee: migratorRole, Privilege: "USAGE"},
				{Grantee: runtimeRole, Privilege: "USAGE"},
			},
			ApplicationUsage: true, RuntimeUsage: true, MigratorUsage: true,
			MigrationOwnerUsage: true, MigrationOwnerCreate: true,
		},
		{Name: "legacy_private", Owner: "legacy_schema_owner"},
	}
}

func validDefaultACLInventory() ([]defaultACLState, []defaultACLState) {
	defaults := []defaultACLState{
		{
			Owner: ownerRole, Namespace: "<global>", ObjectType: "functions",
			Entries: []defaultACLEntryState{{
				Grantor: ownerRole, Grantee: ownerRole, Privilege: "EXECUTE",
			}},
		},
		{
			Owner: ownerRole, Namespace: "<global>", ObjectType: "types",
			Entries: []defaultACLEntryState{{
				Grantor: ownerRole, Grantee: ownerRole, Privilege: "USAGE",
			}},
		},
	}
	effective := []defaultACLState{
		{
			Owner: ownerRole, Namespace: "public", ObjectType: "functions",
			Entries: []defaultACLEntryState{{
				Grantor: ownerRole, Grantee: ownerRole, Privilege: "EXECUTE",
			}},
		},
		{
			Owner: ownerRole, Namespace: "public", ObjectType: "schemas",
			Entries: []defaultACLEntryState{
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "CREATE"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "USAGE"},
			},
		},
		{
			Owner: ownerRole, Namespace: "public", ObjectType: "sequences",
			Entries: []defaultACLEntryState{
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "SELECT"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "UPDATE"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "USAGE"},
			},
		},
		{
			Owner: ownerRole, Namespace: "public", ObjectType: "tables",
			Entries: []defaultACLEntryState{
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "DELETE"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "INSERT"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "REFERENCES"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "SELECT"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "TRIGGER"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "TRUNCATE"},
				{Grantor: ownerRole, Grantee: ownerRole, Privilege: "UPDATE"},
			},
		},
		{
			Owner: ownerRole, Namespace: "public", ObjectType: "types",
			Entries: []defaultACLEntryState{{
				Grantor: ownerRole, Grantee: ownerRole, Privilege: "USAGE",
			}},
		},
	}
	return defaults, effective
}

func slicesCloneSchemaAuthority(source []schemaAuthorityState) []schemaAuthorityState {
	clone := make([]schemaAuthorityState, len(source))
	copy(clone, source)
	for index := range clone {
		clone[index].NonOwnerACL = append([]aclState(nil), source[index].NonOwnerACL...)
	}
	return clone
}

func cloneDefaultACL(source []defaultACLState) []defaultACLState {
	clone := make([]defaultACLState, len(source))
	copy(clone, source)
	for index := range clone {
		clone[index].Entries = append([]defaultACLEntryState(nil), source[index].Entries...)
	}
	return clone
}

func int64ptr(value int64) *int64 { return &value }
