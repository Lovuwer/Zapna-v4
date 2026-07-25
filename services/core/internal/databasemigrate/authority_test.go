package databasemigrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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

func TestValidateRelationOwnershipTransition(t *testing.T) {
	before := map[string]string{"public.legacy": "application"}
	if err := validateRelationOwnershipTransition(before, map[string]string{
		"public.legacy": "application", "public.added": ownerRole,
	}); err != nil {
		t.Fatalf("safe additive owner rejected: %v", err)
	}
	for name, after := range map[string]map[string]string{
		"legacy changed": {"public.legacy": ownerRole},
		"legacy dropped": {},
		"migrator added": {"public.legacy": "application", "public.added": migratorRole},
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateRelationOwnershipTransition(before, after); err == nil {
				t.Fatal("unsafe relation ownership transition accepted")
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
		{"schema acl", func(s *migrationSnapshot) {
			s.SchemaACL = append(s.SchemaACL, aclState{Grantee: runtimeRole, Privilege: "CREATE"})
		}},
		{"database acl", func(s *migrationSnapshot) {
			s.DatabaseACL = append(s.DatabaseACL, aclState{Grantee: "PUBLIC", Privilege: "CONNECT"})
		}},
		{"reference acl", func(s *migrationSnapshot) {
			s.ReferenceACL["listing"] = append(s.ReferenceACL["listing"], aclState{Grantee: ownerRole, Privilege: "UPDATE"})
		}},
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
	legacy := map[string]string{"database": "application", "schema:public": "application", "table:goose_db_version": "application", "sequence:goose_db_version_id_seq": "application", "table:stock_snapshot": "application"}
	if err := validateCutoverOwners(legacy, "application"); err != nil {
		t.Fatalf("legacy owner set rejected: %v", err)
	}
	cutover := map[string]string{"database": ownerRole, "schema:public": ownerRole, "table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole, "table:stock_snapshot": ownerRole}
	if err := validateCutoverOwners(cutover, "application"); err != nil {
		t.Fatalf("idempotent owner set rejected: %v", err)
	}
	mixed := mapsClone(legacy)
	mixed["table:stock_snapshot"] = ownerRole
	if err := validateCutoverOwners(mixed, "application"); err == nil {
		t.Fatal("mixed owner state was accepted")
	}
	unknown := mapsClone(legacy)
	unknown["database"] = "hostile"
	if err := validateCutoverOwners(unknown, "application"); err == nil {
		t.Fatal("unknown owner was accepted")
	}
}

func mapsClone(source map[string]string) map[string]string {
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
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
	path := filepath.Join(t.TempDir(), "evidence.json")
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
	path := filepath.Join(t.TempDir(), "evidence.json")
	evidence := evidenceRecord{
		SchemaVersion: "v2-004.migration-run.v1", CandidateSHA: strings.Repeat("a", 40), ReleaseID: "release-1",
		CommandKind: "migration_up", StartedAt: "2026-07-22T00:00:00Z", EndedAt: "2026-07-22T00:00:01Z",
		DurationMS: 1000, PriorGooseVersion: int64ptr(cutoverVersion), FinalGooseVersion: int64ptr(cutoverVersion),
		EndpointSHA256: strings.Repeat("b", 64), RoleContract: "passed", ConnectionBoundaryContract: "passed",
		OwnerACLContract: "passed", SecurityDefinerContract: "passed", ExitCode: 0,
	}
	if err := writeEvidence(path, evidence); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	malformed := bytes.Replace(original, []byte(`"role_contract": "passed"`), []byte(`"role_contract": "unknown"`), 1)
	if bytes.Equal(malformed, original) {
		t.Fatal("test fixture did not become malformed")
	}
	if err := os.WriteFile(path, malformed, 0o600); err != nil {
		t.Fatal(err)
	}
	retry := evidence
	retry.StartedAt = "2026-07-22T00:00:02Z"
	retry.EndedAt = "2026-07-22T00:00:03Z"
	if err := writeEvidence(path, retry); err == nil {
		t.Fatal("malformed same-identity evidence was replaced")
	}
	retained, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(retained, malformed) {
		t.Fatal("malformed evidence bytes changed after rejected replacement")
	}
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeEvidence(path, retry); err != nil {
		t.Fatalf("valid same-identity retry was not accepted: %v", err)
	}
}

func TestAuthorityCommitLostResponseIsPending(t *testing.T) {
	committed, err := commitAuthorityTransaction(func() error { return errors.New("connection lost after commit") })
	if !committed {
		t.Fatal("lost commit response was treated as definitely rolled back")
	}
	if got := classifyFailure(err, committed, false); got != "committed_evidence_pending" {
		t.Fatalf("classifyFailure = %q, want committed_evidence_pending", got)
	}
}

func validMigrationSnapshot() migrationSnapshot {
	return migrationSnapshot{
		BackendPID: 1234, SessionUser: migratorRole, CurrentUser: migratorRole, SearchPath: "pg_catalog, public", RowSecurity: "on", TransactionIsolation: "read committed",
		ApplicationRole: "application",
		Roles: map[string]roleState{
			migratorRole: {Name: migratorRole, CanLogin: true, BypassRLS: true},
			ownerRole:    {Name: ownerRole}, runtimeRole: {Name: runtimeRole}, rawRole: {Name: rawRole}, maintenanceRole: {Name: maintenanceRole},
			"application": {Name: "application", CanLogin: true, Inherit: true},
		},
		Memberships:     []membershipState{{Role: ownerRole, Member: migratorRole, Set: true}, {Role: runtimeRole, Member: "application", Inherit: true}},
		Owners:          map[string]string{"database": ownerRole, "schema:public": ownerRole, "table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole, "table:stock_snapshot": ownerRole},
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
			"store": {{Grantee: ownerRole, Privilege: "REFERENCES"}}, "outlet": {{Grantee: ownerRole, Privilege: "REFERENCES"}}, "listing": {{Grantee: ownerRole, Privilege: "REFERENCES"}},
		},
		SecurityDefiners:        []functionState{{Identity: "public.fn()", Owner: "application"}},
		FunctionInventorySHA256: acceptedFunctionInventorySHA256,
	}
}

func int64ptr(value int64) *int64 { return &value }
