package databasemigrate

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	ownerRole       = "zapna_core_owner"
	migratorRole    = "zapna_core_migrator"
	runtimeRole     = "zapna_core_runtime"
	rawRole         = "zapna_import_parser_raw_executor"
	maintenanceRole = "zapna_import_parser_maintenance"

	acceptedFunctionInventorySHA256                      = "dfe2375df8a61a12a39ab7e9de32a3f4e8358239f7a55f04cbb933e6989e7a63"
	acceptedV2033PostCutoverFunctionInventorySHA256      = "ffce41ec5bcc422bc65af34697d75750fd237fd2404c7db9642f4a2416a3fb66"
	acceptedOwnerBootstrapLegacyRelationSHA256           = "a7138230619cb056dcd80c41683c4c64fd29be1da72b57552979b4e9948b37e0"
	acceptedOwnerBootstrapCurrentRelationSHA256          = "287bd5c15bbdd076ac34faf0f1676593873d44acc72640002f292820a0943108"
	acceptedOwnerBootstrapWidgetLoginRelationSHA256      = "10d656d05d8e18e504e97d62836c64543a67c6e99ebc393009e8527f131938f5"
	acceptedOwnerBootstrapOTPReissueRelationSHA256       = acceptedOwnerBootstrapWidgetLoginRelationSHA256
	acceptedOwnerBootstrapRepeatOTPReissueRelationSHA256 = acceptedOwnerBootstrapOTPReissueRelationSHA256
	acceptedPhase1RuntimeGrantsRelationSHA256            = "490349cbc7972fb9c3688e4bdab28e5dbfce84b8e702f5d235fecfdf53bc1286"
	acceptedServiceabilityPolicyRepairRelationSHA256     = acceptedPhase1RuntimeGrantsRelationSHA256
	acceptedStoreSettingsConflictRepairRelationSHA256    = acceptedServiceabilityPolicyRepairRelationSHA256
	acceptedCustomerAddressSetupPolicyRelationSHA256     = acceptedStoreSettingsConflictRepairRelationSHA256
	acceptedCustomerCartSetupPolicyRelationSHA256        = acceptedCustomerAddressSetupPolicyRelationSHA256
	acceptedOrderWindowBookingRuntimeGrantRelationSHA256 = "6f1f1d5dbf53b6d58967267769776abd8f1be68370cc6f963468340351104e95"
	acceptedOTPVerifiedHandoffRefreshGrantRelationSHA256 = acceptedOrderWindowBookingRuntimeGrantRelationSHA256
	acceptedPhase1RouteRegistryRelationSHA256            = acceptedOTPVerifiedHandoffRefreshGrantRelationSHA256
	expectedStockPolicyExpression                        = `(tenant_id = (NULLIF(current_setting('app.tenant_id'::text, true), ''::text))::uuid)`
	acceptedV2033DependencyPolicySHA256                  = "3536aa72a18ea6aef8108525809d372b7fa8e19f56bc23d1c2cb587da4b1017d"
	v2025ApprovalEvidenceRelation                        = "catalog_publish_approval_evidence"
)

var (
	hex40Pattern                  = regexp.MustCompile(`^[a-f0-9]{40}$`)
	hex64Pattern                  = regexp.MustCompile(`^[a-f0-9]{64}$`)
	releaseIDPattern              = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	roleNamePattern               = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)
	errConnectionBoundaryContract = errors.New("connection boundary contract failed")
	errDatabaseOperation          = errors.New("database operation failed")
	errPostflightContract         = errors.New("postflight contract failed")
)

const cutoverVersion int64 = 202607190050

var v2033CutoverRelations = []string{
	"stock_import_parse_run",
	"stock_import_staged_row",
	"import_parser_guard_policy",
}

var catalogMigrationCutoverRelations = []string{
	"outlet",
	"product",
	"listing",
	"catalog_publish_ledger",
	v2025ApprovalEvidenceRelation,
}

var ownerOnboardingAuthCutoverRelations = []string{
	"auth_proof_send_decision",
	"auth_otp_verified_handoff",
}

const ownerBootstrapAuthorityMigrationVersion int64 = 202608100013
const ownerBootstrapAuthorityLegacyHead int64 = 202608030050
const ownerBootstrapAuthorityCurrentHead int64 = 202608110026
const ownerBootstrapAuthorityWidgetLoginHead int64 = 202608130030
const ownerBootstrapAuthorityOTPReissueHead int64 = 202608130031
const ownerBootstrapAuthorityRepeatOTPReissueHead int64 = 202608130032
const phase1RuntimeGrantsAuthorityHead int64 = 202608130034
const serviceabilityPolicyRepairAuthorityHead int64 = 202608140035
const storeSettingsConflictRepairAuthorityHead int64 = 202608140036
const customerAddressSetupPolicyAuthorityHead int64 = 202608150037
const customerCartSetupPolicyAuthorityHead int64 = 202608150038
const orderWindowBookingRuntimeGrantAuthorityHead int64 = 202608150039
const otpVerifiedHandoffRefreshGrantAuthorityHead int64 = 202608150040
const phase1RouteRegistryAuthorityHead int64 = 202608150041

var v2026RegistryActionKeys = []string{
	"catalog_import_apply",
	"catalog_import_approve",
	"catalog_import_repair",
	"commercial_configuration_activate",
	"mapping_profile_activate",
	"mapping_profile_revoke",
}

var v2026RegistryColumnPrivileges = []struct {
	Privilege string
	Columns   []string
}{
	{
		Privilege: "INSERT",
		Columns: []string{
			"action_key", "owner_spec_id", "capability", "allowed_actor_types",
			"proof_policy", "ttl_seconds", "target_binding", "two_person_policy",
			"route_patterns", "audit_event", "enabled", "enforcement_mode",
			"registry_version",
		},
	},
	{
		Privilege: "UPDATE",
		Columns: []string{
			"owner_spec_id", "capability", "allowed_actor_types", "proof_policy",
			"ttl_seconds", "target_binding", "two_person_policy", "route_patterns",
			"audit_event", "enabled", "enforcement_mode", "registry_version",
			"disabled_at", "disabled_reason", "disabled_by_actor_id",
		},
	},
	{
		Privilege: "SELECT",
		Columns: []string{
			"action_key", "owner_spec_id", "capability", "allowed_actor_types",
			"proof_policy", "ttl_seconds", "target_binding", "two_person_policy",
			"route_patterns", "audit_event", "enabled", "enforcement_mode",
			"registry_version",
		},
	},
}

var expectedV2026RegistryColumns = []v2026RegistryColumnState{
	{Name: "action_key", Type: "text", NotNull: true},
	{Name: "owner_spec_id", Type: "text", NotNull: true},
	{Name: "capability", Type: "text", NotNull: true},
	{Name: "allowed_actor_types", Type: "text[]", NotNull: true},
	{Name: "proof_policy", Type: "text", NotNull: true},
	{Name: "ttl_seconds", Type: "integer", NotNull: true},
	{Name: "target_binding", Type: "text", NotNull: true},
	{Name: "two_person_policy", Type: "text", NotNull: true},
	{Name: "route_patterns", Type: "text[]", NotNull: true},
	{Name: "audit_event", Type: "text", NotNull: true},
	{Name: "enabled", Type: "boolean", NotNull: true},
	{Name: "enforcement_mode", Type: "text", NotNull: true},
	{Name: "registry_version", Type: "integer", NotNull: true},
	{Name: "disabled_at", Type: "timestamp with time zone"},
	{Name: "disabled_reason", Type: "text"},
	{Name: "disabled_by_actor_id", Type: "uuid"},
}

var expectedV2026RegistryConstraints = []string{
	"auth_step_up_action_allowed_actor_types_check\x1fCHECK (COALESCE(array_length(allowed_actor_types, 1), 0) > 0 AND allowed_actor_types <@ ARRAY['customer'::text, 'tenant_member'::text, 'platform_member'::text])",
	"auth_step_up_action_audit_event_check\x1fCHECK (audit_event = ANY (ARRAY['auth.step_up.challenge_created'::text, 'auth.step_up.proof_verified'::text, 'auth.step_up.denied'::text, 'auth.step_up.consumed'::text]))",
	"auth_step_up_action_capability_check\x1fCHECK (length(capability) >= 3 AND length(capability) <= 160)",
	"auth_step_up_action_disabled_by_actor_id_fkey\x1fFOREIGN KEY (disabled_by_actor_id) REFERENCES auth_actor_identity(actor_id)",
	"auth_step_up_action_disabled_metadata_check\x1fCHECK (enforcement_mode = 'disabled'::text AND disabled_at IS NOT NULL AND disabled_reason IS NOT NULL AND disabled_by_actor_id IS NOT NULL OR enforcement_mode <> 'disabled'::text AND disabled_at IS NULL AND disabled_reason IS NULL AND disabled_by_actor_id IS NULL)",
	"auth_step_up_action_enforcement_mode_check\x1fCHECK (enforcement_mode = ANY (ARRAY['shadow'::text, 'enforce'::text, 'disabled'::text]))",
	"auth_step_up_action_key_check\x1fCHECK (action_key ~ '^[a-z][a-z0-9_]*$'::text)",
	"auth_step_up_action_owner_spec_check\x1fCHECK (length(owner_spec_id) >= 3 AND length(owner_spec_id) <= 40)",
	"auth_step_up_action_pkey\x1fPRIMARY KEY (action_key)",
	"auth_step_up_action_proof_policy_check\x1fCHECK (proof_policy = ANY (ARRAY['customer_otp_device'::text, 'customer_old_and_new_phone_device'::text, 'staff_totp_or_webauthn'::text, 'staff_strong_plus_two_person'::text, 'customer_or_staff_strong'::text]))",
	"auth_step_up_action_registry_version_check\x1fCHECK (registry_version >= 1)",
	"auth_step_up_action_route_patterns_check\x1fCHECK (COALESCE(array_length(route_patterns, 1), 0) > 0 OR enabled = false)",
	"auth_step_up_action_route_patterns_no_blank_check\x1fCHECK (array_position(route_patterns, ''::text) IS NULL)",
	"auth_step_up_action_target_binding_check\x1fCHECK (target_binding = ANY (ARRAY['none'::text, 'actor'::text, 'tenant'::text, 'resource'::text, 'case'::text]))",
	"auth_step_up_action_ttl_seconds_check\x1fCHECK (ttl_seconds >= 60 AND ttl_seconds <= 300)",
	"auth_step_up_action_two_person_policy_check\x1fCHECK (two_person_policy = ANY (ARRAY['not_required'::text, 'required'::text, 'conditional_by_payload'::text]))",
}

var expectedV2026RegistryIndexes = []string{
	"auth_step_up_action_pkey\x1fCREATE UNIQUE INDEX auth_step_up_action_pkey ON public.auth_step_up_action USING btree (action_key)",
	"auth_step_up_action_registry_version_idx\x1fCREATE INDEX auth_step_up_action_registry_version_idx ON public.auth_step_up_action USING btree (registry_version)",
	"auth_step_up_action_route_patterns_idx\x1fCREATE INDEX auth_step_up_action_route_patterns_idx ON public.auth_step_up_action USING gin (route_patterns)",
}

var expectedV2026RegistryTriggers = []string{}

var v2033CutoverFunctionSignatures = []string{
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
}

var v2033PostCutoverOwnerFunctionSignatures = []string{
	"enforce_stock_import_parse_run_import_kind_lineage()",
	"resolve_import_parse_run_worker_scope_v2(uuid)",
	"transition_import_parse_run_v2(uuid,uuid,uuid,uuid,text,text,bigint)",
	"claim_import_parse_run_for_parsing_v2(uuid,uuid,uuid)",
	"finalize_import_parse_run_v2(uuid,uuid,uuid,uuid,bigint,integer)",
	"list_import_profile_source_values_v1(uuid,uuid,uuid,uuid,text[])",
}

var v2033ClosedVersionedFunctionFamilies = []string{
	"resolve_import_parse_run_worker_scope",
	"transition_import_parse_run",
	"claim_import_parse_run_for_parsing",
	"finalize_import_parse_run",
}

type AuthorityConfig struct {
	AdminDatabaseURL string
	MigratorPassword string
	ApplicationRole  string
	CandidateSHA     string
	ReleaseID        string
	EvidenceHashSalt string
	EvidenceOut      string
	afterMutation    func(string) error
	randomReader     io.Reader
}

func (config AuthorityConfig) validate() error {
	if validateDatabaseURL(config.AdminDatabaseURL) != nil || len(config.MigratorPassword) < 32 || len(config.MigratorPassword) > 128 ||
		!roleNamePattern.MatchString(config.ApplicationRole) || !hex40Pattern.MatchString(config.CandidateSHA) ||
		!releaseIDPattern.MatchString(config.ReleaseID) || len(config.EvidenceHashSalt) < 32 || !filepath.IsAbs(config.EvidenceOut) {
		return ErrConfiguration
	}
	return nil
}

// Cutover establishes the focused V2-004 owner/migrator/runtime contract in
// one admin transaction and emits only secret-safe evidence.
func Cutover(ctx context.Context, config AuthorityConfig) error {
	if err := config.validate(); err != nil {
		return err
	}
	started := time.Now().UTC()
	prior, final, committed, err := cutover(ctx, config)
	ended := time.Now().UTC()
	status, exitCode := "passed", 0
	var errorClass *string
	if err != nil {
		status, exitCode = "failed", 1
		class := classifyFailure(err, committed, false)
		errorClass = &class
	}
	record := evidenceRecord{
		SchemaVersion: "v2-004.migration-authority.v1", CandidateSHA: config.CandidateSHA, ReleaseID: config.ReleaseID,
		CommandKind: "authority_cutover", StartedAt: started.Format(time.RFC3339Nano), EndedAt: ended.Format(time.RFC3339Nano),
		DurationMS: ended.Sub(started).Milliseconds(), PriorGooseVersion: prior, FinalGooseVersion: final,
		EndpointSHA256: endpointHash(config.AdminDatabaseURL, config.EvidenceHashSalt), RoleContract: status,
		// The authority command is forbidden from receiving or constructing the
		// migrator URL, so it cannot honestly attest a live login boundary. The
		// following migration job owns both required login probes.
		ConnectionBoundaryContract: "failed", OwnerACLContract: status, SecurityDefinerContract: status,
		ExitCode: exitCode, ErrorClass: errorClass,
	}
	if evidenceErr := writeEvidence(config.EvidenceOut, record); evidenceErr != nil {
		if committed {
			return fmt.Errorf("committed_evidence_pending: %w", evidenceErr)
		}
		return evidenceErr
	}
	return err
}

func cutover(ctx context.Context, config AuthorityConfig) (prior *int64, final *int64, committed bool, resultErr error) {
	database, err := sql.Open("pgx", strings.TrimSpace(config.AdminDatabaseURL))
	if err != nil {
		return nil, nil, false, err
	}
	defer database.Close()
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	if err := database.PingContext(ctx); err != nil {
		return nil, nil, false, err
	}
	transaction, err := database.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, nil, false, err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(ctx, "SET LOCAL search_path TO pg_catalog, public, pg_temp"); err != nil {
		return nil, nil, false, err
	}
	if _, err := transaction.ExecContext(ctx, "SET LOCAL row_security = on"); err != nil {
		return nil, nil, false, err
	}
	if _, err := transaction.ExecContext(ctx, "SET LOCAL standard_conforming_strings = on"); err != nil {
		return nil, nil, false, err
	}
	var standardConformingStrings string
	if err := transaction.QueryRowContext(ctx, "SELECT pg_catalog.current_setting('standard_conforming_strings')").Scan(&standardConformingStrings); err != nil || standardConformingStrings != "on" {
		return nil, nil, false, errors.New("authority cutover requires standard-conforming strings")
	}
	if _, err := transaction.ExecContext(ctx, "SELECT pg_catalog.pg_advisory_xact_lock($1)", advisoryLockID); err != nil {
		return nil, nil, false, err
	}
	var adminSuperuser bool
	if err := transaction.QueryRowContext(ctx, `SELECT rolsuper FROM pg_catalog.pg_roles WHERE rolname = current_user`).Scan(&adminSuperuser); err != nil || !adminSuperuser {
		return nil, nil, false, errors.New("authority cutover requires the deployment admin")
	}
	version, err := gooseVersionQuery(ctx, transaction)
	if err != nil || version == nil || !authorityCutoverVersionAllowed(*version) {
		return version, nil, false, errors.New("authority cutover requires the accepted goose boundary")
	}
	prior = version
	var activeSessions int
	if err := transaction.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*) FROM pg_catalog.pg_stat_activity
		WHERE datname = pg_catalog.current_database() AND pid <> pg_catalog.pg_backend_pid() AND backend_type = 'client backend'
	`).Scan(&activeSessions); err != nil || activeSessions != 0 {
		return prior, nil, false, errors.New("authority cutover requires quiesced application and migration sessions")
	}
	legacy, err := loadCutoverPreflight(ctx, transaction, config.ApplicationRole)
	if err != nil {
		return prior, nil, false, err
	}
	v2026RegistryPhase, err := validateV2026RegistryAuthority(
		legacy.V2026RegistryAuthority,
		config.ApplicationRole,
	)
	if err != nil {
		return prior, nil, false, err
	}
	if err := validateAuthorityFunctionInventoryPhase(
		*prior,
		legacy.FunctionInventorySHA256,
		legacy.V2033PostCutoverFunctionCount,
	); err != nil {
		return prior, nil, false, err
	}
	ownershipPhase, err := validateCutoverOwners(legacy.Owners, config.ApplicationRole)
	if err != nil {
		return prior, nil, false, err
	}
	if ownershipPhase == cutoverOwnershipComplete {
		validateDependencyACL := validateOwnerBootstrapDependencyACLForReconciliation
		if prior != nil && *prior < ownerBootstrapAuthorityMigrationVersion {
			validateDependencyACL = validateLegacyOwnerBootstrapDependencyACL
		}
		if err := validateDependencyACL(ctx, transaction); err != nil {
			return prior, nil, false, err
		}
	}
	for _, schema := range legacy.Schemas {
		if schema.Name != "public" {
			if err := validateNonPublicSchemaAuthority(schema); err != nil {
				return prior, nil, false, err
			}
		}
	}
	if err := validateCutoverDefaultACLPhase(legacy.DefaultACL, legacy.EffectiveOwnerDefaults); err != nil {
		return prior, nil, false, err
	}
	stockPolicy, err := loadStockPolicy(ctx, transaction)
	if err != nil || validateStockPolicy(stockPolicy) != nil {
		return prior, nil, false, errors.New("stock snapshot policy contract failed")
	}
	if err := validateOwnerAuthorityForVersion(
		ctx,
		transaction,
		v2026RegistryPhase,
		*prior,
		legacy.UnrelatedRelations,
	); err != nil {
		return prior, nil, false, err
	}
	if ownershipPhase == cutoverOwnershipLegacy {
		if err := validateLegacyCutoverACL(ctx, transaction); err != nil {
			return prior, nil, false, err
		}
	} else {
		if err := validateManagedUploadAuthority(ctx, transaction); err != nil {
			return prior, nil, false, err
		}
		registryOwner := ownerRole
		if ownershipPhase == cutoverOwnershipRegistryAdoption || ownershipPhase == cutoverOwnershipRegistryReadoption {
			registryOwner = config.ApplicationRole
		}
		if err := validateRegistryAuthority(ctx, transaction, registryOwner); err != nil {
			return prior, nil, false, err
		}
	}
	if err := validateCatalogMigrationAuthorityOwners(
		ctx,
		transaction,
		catalogMigrationOwnerForCutoverPhase(ownershipPhase, config.ApplicationRole),
	); err != nil {
		return prior, nil, false, err
	}
	for _, function := range legacy.SecurityDefiners {
		if function.OwnerBypassRLS {
			return prior, nil, false, errors.New("security definer has bypass owner")
		}
	}
	v2033Owner := config.ApplicationRole
	if ownershipPhase == cutoverOwnershipRegistryReadoption ||
		ownershipPhase == cutoverOwnershipCatalogAdoption ||
		ownershipPhase == cutoverOwnershipV2025ApprovalEvidenceAdoption ||
		ownershipPhase == cutoverOwnershipOutletAdoption ||
		ownershipPhase == cutoverOwnershipComplete {
		v2033Owner = ownerRole
	}
	legacyOwnerBootstrapACL := prior != nil && *prior < ownerBootstrapAuthorityMigrationVersion
	if err := validateV2033ImportParserAuthorityForPhase(ctx, transaction, v2033Owner, legacyOwnerBootstrapACL); err != nil {
		return prior, nil, false, err
	}
	if err := validateLegacyPrivilegeState(ctx, transaction, config.ApplicationRole, ownershipPhase != cutoverOwnershipLegacy); err != nil {
		return prior, nil, false, err
	}
	if err := validateMigratorHasNoPermanentRelationAuthority(ctx, transaction); err != nil {
		return prior, nil, false, err
	}
	if err := reconcileRoles(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := applyFocusedOwnershipAndACL(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := validateOwnerOnboardingAuthOwnership(ctx, transaction, ownerRole); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := applyCatalogMigrationOwnership(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := applyV2033ImportParserOwnership(ctx, transaction, config); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := validateOwnerBootstrapDependencyACL(ctx, transaction); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if v2026RegistryPhase == v2026RegistryAuthorityLegacy {
		if err := applyV2026RegistryAuthority(ctx, transaction, config); err != nil {
			return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
		}
	}
	if err := validateManagedUploadAuthority(ctx, transaction); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateRegistryAuthority(ctx, transaction, ownerRole); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	uploadSecuritySHA256, err := loadManagedUploadSecuritySHA256(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if uploadSecuritySHA256 != legacy.UploadSecuritySHA256 {
		return prior, nil, false, fmt.Errorf("%w: managed upload RLS or policy drifted", errPostflightContract)
	}
	if err := validateCatalogMigrationAuthority(ctx, transaction, ownerRole); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	catalogSecuritySHA256, err := loadCatalogMigrationSecuritySHA256(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if catalogSecuritySHA256 != legacy.CatalogSecuritySHA256 {
		return prior, nil, false, fmt.Errorf("%w: catalog RLS or policy drifted", errPostflightContract)
	}
	if err := validateV2033ImportParserAuthority(ctx, transaction, ownerRole); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	v2033SecuritySHA256, err := loadV2033SecuritySHA256(ctx, transaction, config.ApplicationRole)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if v2033SecuritySHA256 != legacy.V2033SecuritySHA256 {
		return prior, nil, false, fmt.Errorf("%w: V2-033 RLS, ACL, policy, or trigger drifted", errPostflightContract)
	}
	v2026Registry, err := loadV2026RegistryAuthority(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if phase, err := validateV2026RegistryAuthority(v2026Registry, config.ApplicationRole); err != nil || phase != v2026RegistryAuthorityExact {
		return prior, nil, false, fmt.Errorf("%w: V2-026 registry exact authority contract failed: %v", errPostflightContract, err)
	}
	if v2026Registry.CatalogSecuritySHA256 != legacy.V2026RegistryAuthority.CatalogSecuritySHA256 {
		return prior, nil, false, fmt.Errorf("%w: V2-026 registry catalog security drifted", errPostflightContract)
	}
	if err := validateOwnerAuthorityForVersion(
		ctx,
		transaction,
		v2026RegistryAuthorityExact,
		*prior,
		legacy.UnrelatedRelations,
	); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	unchangedRelations, err := loadUnrelatedRelationInventory(ctx, transaction, config.ApplicationRole)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if !maps.Equal(unchangedRelations, legacy.UnrelatedRelations) {
		for identity, before := range legacy.UnrelatedRelations {
			if unchangedRelations[identity] != before {
				return prior, nil, false, fmt.Errorf("%w: unrelated relation owner or ACL drifted: %s", errPostflightContract, identity)
			}
		}
		return prior, nil, false, fmt.Errorf("%w: unrelated relation inventory drifted", errPostflightContract)
	}
	postflight, err := loadMigrationSnapshot(ctx, transaction)
	if err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateCatalogSnapshot(postflight); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateSchemaTransition(legacy.Schemas, postflight.Schemas); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := validateDefaultACLTransition(legacy.DefaultACL, postflight.DefaultACL, true); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errPostflightContract, err)
	}
	if err := ctx.Err(); err != nil {
		return prior, nil, false, fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	if err := transaction.Commit(); err != nil {
		return prior, nil, authorityCommitMayHaveSucceeded(err), fmt.Errorf("%w: %w", errDatabaseOperation, err)
	}
	committed = true
	finalValue := *prior
	return prior, &finalValue, true, nil
}

func authorityCutoverVersionAllowed(version int64) bool {
	return version == cutoverVersion ||
		version == ownerBootstrapAuthorityLegacyHead ||
		version == ownerBootstrapAuthorityCurrentHead ||
		version == ownerBootstrapAuthorityWidgetLoginHead ||
		version == ownerBootstrapAuthorityOTPReissueHead ||
		version == ownerBootstrapAuthorityRepeatOTPReissueHead ||
		version == phase1RuntimeGrantsAuthorityHead ||
		version == serviceabilityPolicyRepairAuthorityHead ||
		version == storeSettingsConflictRepairAuthorityHead ||
		version == customerAddressSetupPolicyAuthorityHead ||
		version == customerCartSetupPolicyAuthorityHead ||
		version == orderWindowBookingRuntimeGrantAuthorityHead ||
		version == otpVerifiedHandoffRefreshGrantAuthorityHead ||
		version == phase1RouteRegistryAuthorityHead
}

func validateAuthorityFunctionInventoryPhase(version int64, observed string, postCutoverFunctionCount int) error {
	if err := validateV2033FunctionInventorySHA256(observed, postCutoverFunctionCount); err != nil {
		return err
	}
	switch version {
	case cutoverVersion:
		if postCutoverFunctionCount != 0 {
			return errors.New("original authority boundary has post-cutover functions")
		}
	case ownerBootstrapAuthorityLegacyHead, ownerBootstrapAuthorityCurrentHead,
		ownerBootstrapAuthorityWidgetLoginHead, ownerBootstrapAuthorityOTPReissueHead,
		ownerBootstrapAuthorityRepeatOTPReissueHead, phase1RuntimeGrantsAuthorityHead,
		serviceabilityPolicyRepairAuthorityHead, storeSettingsConflictRepairAuthorityHead,
		customerAddressSetupPolicyAuthorityHead, customerCartSetupPolicyAuthorityHead,
		orderWindowBookingRuntimeGrantAuthorityHead, otpVerifiedHandoffRefreshGrantAuthorityHead,
		phase1RouteRegistryAuthorityHead:
		if postCutoverFunctionCount != len(v2033PostCutoverOwnerFunctionSignatures) {
			return errors.New("owner-bootstrap head lacks exact post-cutover functions")
		}
	default:
		return errors.New("authority cutover requires the accepted goose boundary")
	}
	return nil
}

func authorityCommitMayHaveSucceeded(err error) bool {
	return err != nil && !errors.Is(err, sql.ErrTxDone)
}

func classifyFailure(err error, committed bool, migration bool) string {
	if committed {
		if migration {
			return "migration_committed_evidence_pending"
		}
		return "committed_evidence_pending"
	}
	switch {
	case errors.Is(err, errConnectionBoundaryContract):
		return "connection_boundary_failed"
	case errors.Is(err, errPostflightContract):
		return "postflight_failed"
	case errors.Is(err, errDatabaseOperation):
		return "database_failed"
	default:
		return "preflight_failed"
	}
}

type cutoverPreflight struct {
	FunctionInventorySHA256       string
	V2033PostCutoverFunctionCount int
	UploadSecuritySHA256          string
	CatalogSecuritySHA256         string
	V2033SecuritySHA256           string
	UnrelatedRelations            map[string]string
	SecurityDefiners              []functionState
	Owners                        map[string]string
	Schemas                       []schemaAuthorityState
	DefaultACL                    []defaultACLState
	EffectiveOwnerDefaults        []defaultACLState
	V2033DependencySecurity       v2033DependencySecurityState
	V2026RegistryAuthority        v2026RegistryAuthorityState
}

func loadCutoverPreflight(ctx context.Context, transaction *sql.Tx, applicationRole string) (cutoverPreflight, error) {
	result := cutoverPreflight{Owners: make(map[string]string)}
	var application roleState
	if err := transaction.QueryRowContext(ctx, `
		SELECT rolname, rolcanlogin, rolsuper, rolbypassrls, rolcreatedb, rolcreaterole, rolreplication, rolinherit
		FROM pg_catalog.pg_roles WHERE rolname = $1
	`, applicationRole).Scan(&application.Name, &application.CanLogin, &application.Superuser, &application.BypassRLS, &application.CreateDB, &application.CreateRole, &application.Replication, &application.Inherit); err != nil {
		return result, errors.New("application role is missing")
	}
	if err := validateRole(application, roleState{Name: applicationRole, CanLogin: true, Inherit: true}); err != nil {
		return result, fmt.Errorf("application role: %w", err)
	}
	for _, object := range []struct{ key, query string }{
		{"database", `SELECT pg_catalog.pg_get_userbyid(datdba) FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()`},
		{"schema:public", `SELECT pg_catalog.pg_get_userbyid(nspowner) FROM pg_catalog.pg_namespace WHERE nspname = 'public'`},
		{"table:goose_db_version", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.goose_db_version'::pg_catalog.regclass`},
		{"sequence:goose_db_version_id_seq", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.goose_db_version_id_seq'::pg_catalog.regclass`},
		{"table:stock_snapshot", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.stock_snapshot'::pg_catalog.regclass`},
		{"table:upload_object", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.upload_object'::pg_catalog.regclass`},
		{"table:upload_guard_policy", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.upload_guard_policy'::pg_catalog.regclass`},
		{"table:api_namespace_registry", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.api_namespace_registry'::pg_catalog.regclass`},
		{"table:api_route_version", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.api_route_version'::pg_catalog.regclass`},
		{"table:stock_import_parse_run", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.stock_import_parse_run'::pg_catalog.regclass`},
		{"table:stock_import_staged_row", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.stock_import_staged_row'::pg_catalog.regclass`},
		{"table:import_parser_guard_policy", `SELECT pg_catalog.pg_get_userbyid(relowner) FROM pg_catalog.pg_class WHERE oid = 'public.import_parser_guard_policy'::pg_catalog.regclass`},
	} {
		var owner string
		if err := transaction.QueryRowContext(ctx, object.query).Scan(&owner); err != nil {
			return result, errors.New("cutover object owner drifted")
		}
		result.Owners[object.key] = owner
	}
	for _, relation := range catalogMigrationCutoverRelations {
		var owner string
		if err := transaction.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(relowner)
			FROM pg_catalog.pg_class
			WHERE oid = pg_catalog.to_regclass($1)
		`, "public."+relation).Scan(&owner); err != nil {
			return result, errors.New("catalog migration cutover owner drifted")
		}
		result.Owners["table:"+relation] = owner
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		var owner string
		if err := transaction.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(proowner)
			FROM pg_catalog.pg_proc
			WHERE oid = pg_catalog.to_regprocedure($1)
		`, "public."+signature).Scan(&owner); err != nil {
			return result, errors.New("V2-033 cutover function owner drifted")
		}
		result.Owners["function:"+signature] = owner
	}
	var rowSecurity, forceRowSecurity bool
	if err := transaction.QueryRowContext(ctx, `
		SELECT relrowsecurity, relforcerowsecurity
		FROM pg_catalog.pg_class
		WHERE oid = 'public.stock_snapshot'::pg_catalog.regclass
	`).Scan(&rowSecurity, &forceRowSecurity); err != nil || !rowSecurity || !forceRowSecurity {
		return result, errors.New("stock snapshot forced RLS contract failed")
	}
	var err error
	result.SecurityDefiners, result.FunctionInventorySHA256, err = loadFunctionInventory(ctx, transaction, applicationRole)
	if err != nil {
		return result, err
	}
	for _, function := range result.SecurityDefiners {
		if isV2033PostCutoverOwnerFunctionName(function.Identity) {
			result.V2033PostCutoverFunctionCount++
		}
	}
	result.UploadSecuritySHA256, err = loadManagedUploadSecuritySHA256(ctx, transaction)
	if err != nil {
		return result, err
	}
	result.CatalogSecuritySHA256, err = loadCatalogMigrationSecuritySHA256(ctx, transaction)
	if err != nil {
		return result, err
	}
	result.V2033SecuritySHA256, err = loadV2033SecuritySHA256(ctx, transaction, applicationRole)
	if err != nil {
		return result, err
	}
	result.V2033DependencySecurity, err = loadV2033DependencySecurity(ctx, transaction)
	if err != nil {
		return result, err
	}
	if err := validateV2033DependencySecurity(result.V2033DependencySecurity, applicationRole); err != nil {
		return result, err
	}
	result.V2026RegistryAuthority, err = loadV2026RegistryAuthority(ctx, transaction)
	if err != nil {
		return result, err
	}
	if _, err := validateV2026RegistryAuthority(result.V2026RegistryAuthority, applicationRole); err != nil {
		return result, err
	}
	result.UnrelatedRelations, err = loadUnrelatedRelationInventory(ctx, transaction, applicationRole)
	if err != nil {
		return result, err
	}
	snapshot, err := loadMigrationSnapshot(ctx, transaction)
	if err != nil {
		return result, err
	}
	result.Schemas = snapshot.Schemas
	result.DefaultACL = snapshot.DefaultACL
	result.EffectiveOwnerDefaults = snapshot.EffectiveOwnerDefaults
	return result, nil
}

type cutoverOwnershipPhase uint8

const (
	cutoverOwnershipLegacy cutoverOwnershipPhase = iota
	cutoverOwnershipRegistryAdoption
	cutoverOwnershipV2033Adoption
	cutoverOwnershipV2033OutletReadoption
	cutoverOwnershipRegistryReadoption
	cutoverOwnershipCatalogAdoption
	cutoverOwnershipV2025ApprovalEvidenceAdoption
	cutoverOwnershipOutletAdoption
	cutoverOwnershipComplete
)

func validateCutoverOwners(owners map[string]string, applicationRole string) (cutoverOwnershipPhase, error) {
	wantLegacy, wantCutover := true, true
	wantRegistryAdoption, wantRegistryReadoption := true, true
	wantV2033Adoption, wantV2033OutletReadoption := true, true
	wantCatalogAdoption := true
	wantV2025ApprovalEvidenceAdoption := true
	wantOutletAdoption := true
	coreKeys := []string{
		"database", "schema:public", "table:goose_db_version", "sequence:goose_db_version_id_seq",
		"table:stock_snapshot", "table:upload_object", "table:upload_guard_policy",
	}
	for _, key := range coreKeys {
		wantLegacy = wantLegacy && owners[key] == applicationRole
		wantCutover = wantCutover && owners[key] == ownerRole
		wantRegistryAdoption = wantRegistryAdoption && owners[key] == ownerRole
		wantRegistryReadoption = wantRegistryReadoption && owners[key] == ownerRole
		wantV2033Adoption = wantV2033Adoption && owners[key] == ownerRole
		wantV2033OutletReadoption =
			wantV2033OutletReadoption && owners[key] == ownerRole
		wantCatalogAdoption = wantCatalogAdoption && owners[key] == ownerRole
		wantV2025ApprovalEvidenceAdoption =
			wantV2025ApprovalEvidenceAdoption && owners[key] == ownerRole
		wantOutletAdoption = wantOutletAdoption && owners[key] == ownerRole
	}
	for _, key := range []string{"table:api_namespace_registry", "table:api_route_version"} {
		wantLegacy = wantLegacy && owners[key] == applicationRole
		wantCutover = wantCutover && owners[key] == ownerRole
		wantRegistryAdoption = wantRegistryAdoption && owners[key] == applicationRole
		wantRegistryReadoption = wantRegistryReadoption && owners[key] == applicationRole
		wantV2033Adoption = wantV2033Adoption && owners[key] == ownerRole
		wantV2033OutletReadoption =
			wantV2033OutletReadoption && owners[key] == ownerRole
		wantCatalogAdoption = wantCatalogAdoption && owners[key] == ownerRole
		wantV2025ApprovalEvidenceAdoption =
			wantV2025ApprovalEvidenceAdoption && owners[key] == ownerRole
		wantOutletAdoption = wantOutletAdoption && owners[key] == ownerRole
	}
	v2033Keys := make([]string, 0, len(v2033CutoverRelations)+len(v2033CutoverFunctionSignatures))
	for _, relation := range v2033CutoverRelations {
		v2033Keys = append(v2033Keys, "table:"+relation)
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		v2033Keys = append(v2033Keys, "function:"+signature)
	}
	for _, key := range v2033Keys {
		wantLegacy = wantLegacy && owners[key] == applicationRole
		wantCutover = wantCutover && owners[key] == ownerRole
		wantRegistryAdoption = wantRegistryAdoption && owners[key] == applicationRole
		wantRegistryReadoption = wantRegistryReadoption && owners[key] == ownerRole
		wantV2033Adoption = wantV2033Adoption && owners[key] == applicationRole
		wantV2033OutletReadoption =
			wantV2033OutletReadoption && owners[key] == applicationRole
		wantCatalogAdoption = wantCatalogAdoption && owners[key] == ownerRole
		wantV2025ApprovalEvidenceAdoption =
			wantV2025ApprovalEvidenceAdoption && owners[key] == ownerRole
		wantOutletAdoption = wantOutletAdoption && owners[key] == ownerRole
	}
	for _, relation := range catalogMigrationCutoverRelations {
		key := "table:" + relation
		wantLegacy = wantLegacy && owners[key] == applicationRole
		wantCutover = wantCutover && owners[key] == ownerRole
		wantRegistryAdoption = wantRegistryAdoption && owners[key] == applicationRole
		if relation == v2025ApprovalEvidenceRelation || relation == "outlet" {
			wantRegistryReadoption =
				wantRegistryReadoption && owners[key] == applicationRole
			wantV2033Adoption =
				wantV2033Adoption && owners[key] == applicationRole
		} else {
			wantRegistryReadoption = wantRegistryReadoption && owners[key] == ownerRole
			wantV2033Adoption = wantV2033Adoption && owners[key] == ownerRole
		}
		if relation == v2025ApprovalEvidenceRelation {
			wantV2033OutletReadoption =
				wantV2033OutletReadoption && owners[key] == applicationRole
		} else {
			wantV2033OutletReadoption =
				wantV2033OutletReadoption && owners[key] == ownerRole
		}
		wantCatalogAdoption = wantCatalogAdoption && owners[key] == applicationRole
		if relation == v2025ApprovalEvidenceRelation || relation == "outlet" {
			wantV2025ApprovalEvidenceAdoption =
				wantV2025ApprovalEvidenceAdoption && owners[key] == applicationRole
		} else {
			wantV2025ApprovalEvidenceAdoption =
				wantV2025ApprovalEvidenceAdoption && owners[key] == ownerRole
		}
		if relation == "outlet" {
			wantOutletAdoption = wantOutletAdoption && owners[key] == applicationRole
		} else {
			wantOutletAdoption = wantOutletAdoption && owners[key] == ownerRole
		}
	}
	switch {
	case wantLegacy:
		return cutoverOwnershipLegacy, nil
	case wantRegistryAdoption:
		return cutoverOwnershipRegistryAdoption, nil
	case wantV2033Adoption:
		return cutoverOwnershipV2033Adoption, nil
	case wantV2033OutletReadoption:
		return cutoverOwnershipV2033OutletReadoption, nil
	case wantRegistryReadoption:
		return cutoverOwnershipRegistryReadoption, nil
	case wantCatalogAdoption:
		return cutoverOwnershipCatalogAdoption, nil
	case wantV2025ApprovalEvidenceAdoption:
		return cutoverOwnershipV2025ApprovalEvidenceAdoption, nil
	case wantOutletAdoption:
		return cutoverOwnershipOutletAdoption, nil
	case wantCutover:
		return cutoverOwnershipComplete, nil
	default:
		return 0, errors.New("cutover object owners must be uniformly legacy, cut over, or in one exact additive adoption phase")
	}
}

func validateLegacyCutoverACL(ctx context.Context, database catalogQuerier) error {
	databaseACL, err := loadDatabaseACL(ctx, database)
	if err != nil {
		return err
	}
	schemaACL, err := loadSchemaACL(ctx, database)
	if err != nil {
		return err
	}
	stockACL, err := loadRelationACL(ctx, database, "stock_snapshot")
	if err != nil {
		return err
	}
	gooseACL, err := loadRelationACL(ctx, database, "goose_db_version")
	if err != nil {
		return err
	}
	uploadObjectACL, err := loadRelationACL(ctx, database, "upload_object")
	if err != nil {
		return err
	}
	uploadGuardACL, err := loadRelationACL(ctx, database, "upload_guard_policy")
	if err != nil {
		return err
	}
	namespaceRegistryACL, err := loadRelationACL(ctx, database, "api_namespace_registry")
	if err != nil {
		return err
	}
	routeVersionACL, err := loadRelationACL(ctx, database, "api_route_version")
	if err != nil {
		return err
	}
	if !sameACL(databaseACL, []aclState{{Grantee: "PUBLIC", Privilege: "CONNECT"}, {Grantee: "PUBLIC", Privilege: "TEMPORARY"}}) ||
		!sameACL(schemaACL, []aclState{{Grantee: "PUBLIC", Privilege: "USAGE"}}) ||
		len(stockACL) != 0 || len(gooseACL) != 0 || len(uploadObjectACL) != 0 || len(uploadGuardACL) != 0 ||
		len(namespaceRegistryACL) != 0 || len(routeVersionACL) != 0 {
		return errors.New("legacy cutover ACL drifted")
	}
	for _, relation := range []string{"store", "outlet", "listing"} {
		ownerACL, err := loadGranteeRelationACL(ctx, database, relation, ownerRole)
		if err != nil {
			return err
		}
		if len(ownerACL) != 0 {
			return fmt.Errorf("legacy owner privilege drifted for %s", relation)
		}
	}
	return nil
}

func validateManagedUploadAuthority(ctx context.Context, database catalogQuerier) error {
	wantACL := []aclState{
		{Grantee: runtimeRole, Privilege: "DELETE"},
		{Grantee: runtimeRole, Privilege: "INSERT"},
		{Grantee: runtimeRole, Privilege: "SELECT"},
		{Grantee: runtimeRole, Privilege: "UPDATE"},
	}
	for _, relation := range []string{"upload_object", "upload_guard_policy"} {
		var owner string
		if err := database.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(class.relowner)
			FROM pg_catalog.pg_class AS class
			WHERE class.oid = ('public.' || $1)::pg_catalog.regclass
		`, relation).Scan(&owner); err != nil {
			return fmt.Errorf("inspect managed upload owner for %s: %w", relation, err)
		}
		if owner != ownerRole {
			return fmt.Errorf("managed upload owner drifted for %s", relation)
		}
		acl, err := loadRelationACL(ctx, database, relation)
		if err != nil {
			return err
		}
		if !sameACL(acl, wantACL) {
			return fmt.Errorf("managed upload ACL drifted for %s", relation)
		}
	}
	_, err := loadManagedUploadSecuritySHA256(ctx, database)
	return err
}

func validateRegistryAuthority(ctx context.Context, database catalogQuerier, wantOwner string) error {
	wantACL := map[string][]aclState{
		"api_namespace_registry": nil,
		"api_route_version":      nil,
	}
	if wantOwner == ownerRole {
		wantACL["api_namespace_registry"] = []aclState{
			{Grantee: runtimeRole, Privilege: "INSERT"},
			{Grantee: runtimeRole, Privilege: "SELECT"},
		}
		wantACL["api_route_version"] = []aclState{
			{Grantee: runtimeRole, Privilege: "INSERT"},
			{Grantee: runtimeRole, Privilege: "SELECT"},
			{Grantee: runtimeRole, Privilege: "UPDATE"},
		}
	}
	for _, relation := range []string{"api_namespace_registry", "api_route_version"} {
		var owner string
		if err := database.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(class.relowner)
			FROM pg_catalog.pg_class AS class
			WHERE class.oid = ('public.' || $1)::pg_catalog.regclass
		`, relation).Scan(&owner); err != nil {
			return fmt.Errorf("inspect registry owner for %s: %w", relation, err)
		}
		if owner != wantOwner {
			return fmt.Errorf("registry owner drifted for %s", relation)
		}
		acl, err := loadRelationACL(ctx, database, relation)
		if err != nil {
			return err
		}
		if !sameACL(acl, wantACL[relation]) {
			return fmt.Errorf("registry ACL drifted for %s", relation)
		}
	}
	return nil
}

func loadManagedUploadSecuritySHA256(ctx context.Context, database catalogQuerier) (string, error) {
	if err := validateManagedUploadTenantPolicies(ctx, database); err != nil {
		return "", err
	}
	rows, err := database.QueryContext(ctx, `
		SELECT class.relname, class.relrowsecurity, class.relforcerowsecurity,
			COALESCE((
				SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
					'name', policy.polname,
					'command', policy.polcmd,
					'permissive', policy.polpermissive,
					'roles', policy.polroles::text,
					'using', pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
					'check', pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
				) ORDER BY policy.polname)::text
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			), '[]')
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE namespace.nspname = 'public'
			AND class.relname IN ('upload_object', 'upload_guard_policy')
		ORDER BY class.relname
	`)
	if err != nil {
		return "", fmt.Errorf("inspect managed upload RLS: %w", err)
	}
	defer rows.Close()
	hash := sha256.New()
	count := 0
	for rows.Next() {
		var relation, policies string
		var enabled, forced bool
		if err := rows.Scan(&relation, &enabled, &forced, &policies); err != nil {
			return "", err
		}
		if !enabled || !forced {
			return "", fmt.Errorf("managed upload forced RLS contract failed for %s", relation)
		}
		_, _ = fmt.Fprintf(hash, "%s\x1f%t\x1f%t\x1f%s\x1e", relation, enabled, forced, policies)
		count++
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if count != 2 {
		return "", errors.New("managed upload relation inventory drifted")
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func validateCatalogMigrationAuthority(ctx context.Context, database catalogQuerier, wantOwner string) error {
	return validateCatalogMigrationAuthorityOwners(
		ctx,
		database,
		func(string) string { return wantOwner },
	)
}

func catalogMigrationOwnerForCutoverPhase(
	phase cutoverOwnershipPhase,
	applicationRole string,
) func(string) string {
	return func(relation string) string {
		switch phase {
		case cutoverOwnershipComplete:
			return ownerRole
		case cutoverOwnershipV2033OutletReadoption:
			if relation != v2025ApprovalEvidenceRelation {
				return ownerRole
			}
		case cutoverOwnershipOutletAdoption:
			if relation != "outlet" {
				return ownerRole
			}
		case cutoverOwnershipV2033Adoption,
			cutoverOwnershipRegistryReadoption,
			cutoverOwnershipV2025ApprovalEvidenceAdoption:
			if relation != "outlet" && relation != v2025ApprovalEvidenceRelation {
				return ownerRole
			}
		}
		return applicationRole
	}
}

func validateCatalogMigrationAuthorityOwners(
	ctx context.Context,
	database catalogQuerier,
	ownerFor func(string) string,
) error {
	runtimeACL := []aclState{
		{Grantee: runtimeRole, Privilege: "INSERT"},
		{Grantee: runtimeRole, Privilege: "SELECT"},
		{Grantee: runtimeRole, Privilege: "UPDATE"},
	}
	for _, relation := range catalogMigrationCutoverRelations {
		wantOwner := ownerFor(relation)
		var owner string
		var rlsEnabled, rlsForced bool
		if err := database.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(relowner), relrowsecurity, relforcerowsecurity
			FROM pg_catalog.pg_class
			WHERE oid = pg_catalog.to_regclass($1)
		`, "public."+relation).Scan(&owner, &rlsEnabled, &rlsForced); err != nil {
			return fmt.Errorf("inspect catalog migration relation %s: %w", relation, err)
		}
		if owner != wantOwner || !rlsEnabled || !rlsForced {
			return fmt.Errorf("catalog migration relation %s owner or forced-RLS contract failed", relation)
		}
		acl, err := loadRelationACL(ctx, database, relation)
		if err != nil {
			return err
		}
		columnACL, err := loadColumnACL(ctx, database, relation)
		if err != nil {
			return err
		}
		if err := validateCatalogMigrationColumnACL(relation, columnACL); err != nil {
			return err
		}
		if wantOwner == ownerRole {
			if !sameACL(acl, runtimeACL) {
				return fmt.Errorf("catalog migration relation %s ACL contract failed", relation)
			}
			continue
		}
		if (relation == "listing" || relation == "outlet") &&
			sameACL(acl, []aclState{{Grantee: ownerRole, Privilege: "REFERENCES"}}) {
			continue
		}
		if len(acl) != 0 {
			return fmt.Errorf("legacy catalog migration relation %s ACL contract failed", relation)
		}
	}
	return nil
}

func validateCatalogMigrationColumnACL(relation string, acl []columnACLState) error {
	if !slices.Contains(catalogMigrationCutoverRelations, relation) || len(acl) != 0 {
		return fmt.Errorf("catalog migration relation %s column ACL contract failed", relation)
	}
	return nil
}

func loadCatalogMigrationSecuritySHA256(ctx context.Context, database catalogQuerier) (string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT class.relname, class.relrowsecurity, class.relforcerowsecurity,
			COALESCE((
				SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
					'column', attribute.attname,
					'grantee', CASE WHEN acl.grantee = 0
						THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
					'privilege', acl.privilege_type,
					'grantable', acl.is_grantable
				) ORDER BY attribute.attnum,
					CASE WHEN acl.grantee = 0
						THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
					acl.privilege_type, acl.is_grantable)
				FROM pg_catalog.pg_attribute AS attribute
				CROSS JOIN LATERAL pg_catalog.aclexplode(attribute.attacl) AS acl
				WHERE attribute.attrelid = class.oid
					AND attribute.attnum > 0
					AND NOT attribute.attisdropped
			), '[]'::jsonb)::text,
			COALESCE((
				SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
					'name', policy.polname,
					'command', policy.polcmd,
					'permissive', policy.polpermissive,
					'roles', policy.polroles::text,
					'using', COALESCE(
						pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
						''
					),
					'check', COALESCE(
						pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid),
						''
					)
				) ORDER BY policy.polname)
				FROM pg_catalog.pg_policy AS policy
				WHERE policy.polrelid = class.oid
			), '[]'::jsonb)::text
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE namespace.nspname = 'public'
			AND class.relkind IN ('r', 'p')
			AND class.relname = ANY($1::text[])
		ORDER BY class.relname
	`, pqTextArray(catalogMigrationCutoverRelations))
	if err != nil {
		return "", fmt.Errorf("inspect catalog migration security: %w", err)
	}
	defer rows.Close()
	hash := sha256.New()
	count := 0
	for rows.Next() {
		var relation, columnACL, policies string
		var rlsEnabled, rlsForced bool
		if err := rows.Scan(
			&relation,
			&rlsEnabled,
			&rlsForced,
			&columnACL,
			&policies,
		); err != nil {
			return "", err
		}
		_, _ = fmt.Fprintf(
			hash,
			"%s\x1f%t\x1f%t\x1f%s\x1f%s\x1e",
			relation,
			rlsEnabled,
			rlsForced,
			columnACL,
			policies,
		)
		count++
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if count != len(catalogMigrationCutoverRelations) {
		return "", errors.New("catalog migration relation inventory drifted")
	}
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func validateV2033ImportParserAuthority(
	ctx context.Context,
	database catalogQuerier,
	wantOwner string,
) error {
	return validateV2033ImportParserAuthorityForPhase(ctx, database, wantOwner, false)
}

func validateV2033ImportParserAuthorityForPhase(
	ctx context.Context,
	database catalogQuerier,
	wantOwner string,
	legacyOwnerBootstrapACL bool,
) error {
	wantACL := map[string][]aclState{
		"stock_import_parse_run": {
			{Grantee: runtimeRole, Privilege: "INSERT"},
			{Grantee: runtimeRole, Privilege: "SELECT"},
		},
		"stock_import_staged_row": nil,
		"import_parser_guard_policy": {
			{Grantee: runtimeRole, Privilege: "INSERT"},
			{Grantee: runtimeRole, Privilege: "SELECT"},
			{Grantee: runtimeRole, Privilege: "UPDATE"},
		},
	}
	for _, relation := range v2033CutoverRelations {
		var owner string
		var rlsEnabled, rlsForced bool
		if err := database.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(relowner), relrowsecurity, relforcerowsecurity
			FROM pg_catalog.pg_class
			WHERE oid = pg_catalog.to_regclass($1)
		`, "public."+relation).Scan(&owner, &rlsEnabled, &rlsForced); err != nil {
			return fmt.Errorf("inspect V2-033 relation %s: %w", relation, err)
		}
		if owner != wantOwner || !rlsEnabled || !rlsForced {
			return fmt.Errorf("V2-033 relation %s owner or forced-RLS contract failed", relation)
		}
		acl, err := loadRelationACL(ctx, database, relation)
		if err != nil {
			return err
		}
		if !sameACL(acl, wantACL[relation]) {
			return fmt.Errorf("V2-033 relation %s ACL contract failed", relation)
		}
	}
	wantDependencyACL := []aclState(nil)
	if wantOwner == ownerRole {
		wantDependencyACL = []aclState{{Grantee: ownerRole, Privilege: "SELECT"}}
		if !legacyOwnerBootstrapACL {
			wantDependencyACL = []aclState{
				{Grantee: ownerRole, Privilege: "INSERT"},
				{Grantee: ownerRole, Privilege: "SELECT"},
			}
		}
	}
	dependencyACL, err := loadRelationACL(ctx, database, "auth_actor_capability")
	if err != nil {
		return err
	}
	if !sameACL(dependencyACL, wantDependencyACL) {
		return errors.New("V2-033 auth_actor_capability owner dependency ACL contract failed")
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		var owner string
		if err := database.QueryRowContext(ctx, `
			SELECT pg_catalog.pg_get_userbyid(proowner)
			FROM pg_catalog.pg_proc
			WHERE oid = pg_catalog.to_regprocedure($1)
		`, "public."+signature).Scan(&owner); err != nil {
			return fmt.Errorf("inspect V2-033 function %s: %w", signature, err)
		}
		if owner != wantOwner {
			return fmt.Errorf("V2-033 function %s owner contract failed", signature)
		}
	}
	wantColumnACL := map[string][]columnACLState{
		"stock_import_parse_run":     nil,
		"stock_import_staged_row":    expectedV2033StagedRowColumnACL(),
		"import_parser_guard_policy": nil,
	}
	for _, relation := range v2033CutoverRelations {
		acl, err := loadColumnACL(ctx, database, relation)
		if err != nil {
			return err
		}
		if !sameColumnACL(acl, wantColumnACL[relation]) {
			return fmt.Errorf("V2-033 relation %s column ACL contract failed", relation)
		}
	}
	return nil
}

func expectedV2033StagedRowColumnACL() []columnACLState {
	selectColumns := []string{
		"tenant_id", "store_id", "outlet_id", "parse_run_id", "staged_row_id",
		"source_sheet_name", "source_row_number", "source_columns_json",
		"normalized_values_json", "parser_errors_json", "row_hash", "row_state", "created_at",
	}
	insertColumns := []string{
		"tenant_id", "store_id", "outlet_id", "parse_run_id", "staged_row_id",
		"source_sheet_name", "source_row_number", "source_columns_json", "raw_values_json",
		"normalized_values_json", "parser_errors_json", "row_hash", "row_state",
	}
	result := make([]columnACLState, 0, len(selectColumns)+len(insertColumns))
	for _, column := range selectColumns {
		result = append(result, columnACLState{
			Column: column, Grantee: runtimeRole, Privilege: "SELECT",
		})
	}
	for _, column := range insertColumns {
		result = append(result, columnACLState{
			Column: column, Grantee: runtimeRole, Privilege: "INSERT",
		})
	}
	return result
}

func loadV2033SecuritySHA256(ctx context.Context, database catalogQuerier, applicationRole string) (string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT kind, identity, payload
		FROM (
			SELECT 'relation'::text AS kind, relation.relname AS identity,
				pg_catalog.concat_ws('|', pg_catalog.pg_get_userbyid(relation.relowner),
					relation.relrowsecurity::text, relation.relforcerowsecurity::text,
					CASE WHEN relation.relname = 'auth_actor_capability'
						THEN '' ELSE COALESCE(relation.relacl::text, '') END) AS payload
			FROM pg_catalog.pg_class AS relation
			JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = relation.relnamespace
			WHERE namespace.nspname = 'public'
			  AND relation.relname IN ('stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy', 'auth_actor_capability')
			UNION ALL
			SELECT 'column', relation.relname || '.' || attribute.attname,
				COALESCE(attribute.attacl::text, '')
			FROM pg_catalog.pg_attribute AS attribute
			JOIN pg_catalog.pg_class AS relation ON relation.oid = attribute.attrelid
			JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = relation.relnamespace
			WHERE namespace.nspname = 'public'
			  AND relation.relname IN ('stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy', 'auth_actor_capability')
			  AND attribute.attnum > 0
			  AND NOT attribute.attisdropped
			UNION ALL
			SELECT 'policy', relation.relname || '.' || policy.polname,
				pg_catalog.concat_ws('|', policy.polcmd, policy.polpermissive::text, policy.polroles::text,
					COALESCE(pg_catalog.pg_get_expr(policy.polqual, policy.polrelid), ''),
					COALESCE(pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid), ''))
			FROM pg_catalog.pg_policy AS policy
			JOIN pg_catalog.pg_class AS relation ON relation.oid = policy.polrelid
			JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = relation.relnamespace
			WHERE namespace.nspname = 'public'
			  AND relation.relname IN ('stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy')
			UNION ALL
			SELECT 'trigger', relation.relname || '.' || trigger.tgname,
				pg_catalog.concat_ws('|', trigger.tgenabled::text,
					pg_catalog.pg_get_triggerdef(trigger.oid, true), trigger.tgfoid::pg_catalog.regprocedure::text)
			FROM pg_catalog.pg_trigger AS trigger
			JOIN pg_catalog.pg_class AS relation ON relation.oid = trigger.tgrelid
			JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = relation.relnamespace
			WHERE NOT trigger.tgisinternal
			  AND namespace.nspname = 'public'
			  AND (
				relation.relname IN ('stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy')
				OR trigger.tgfoid IN (
					pg_catalog.to_regprocedure('public.seed_import_parser_guards_for_outlet()'),
					pg_catalog.to_regprocedure('public.enforce_stock_import_parse_run_initial_state()'),
					pg_catalog.to_regprocedure('public.protect_stock_import_parse_run_immutable_fields()'),
					pg_catalog.to_regprocedure('public.lock_stock_import_staged_row_parent()'),
					pg_catalog.to_regprocedure('public.reject_stock_import_staged_row_mutation()')
				)
			  )
		) AS contract
		ORDER BY kind, identity
	`)
	if err != nil {
		return "", fmt.Errorf("inspect V2-033 relation security: %w", err)
	}
	defer rows.Close()
	digest := sha256.New()
	for rows.Next() {
		var kind, identity, payload string
		if err := rows.Scan(&kind, &identity, &payload); err != nil {
			return "", err
		}
		payload = strings.ReplaceAll(payload, applicationRole, "$managed_owner")
		payload = strings.ReplaceAll(payload, ownerRole, "$managed_owner")
		_, _ = fmt.Fprintf(digest, "%s\x1f%s\x1f%s\x1e", kind, identity, payload)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

type v2033DependencySecurityState struct {
	Owner        string
	RLSEnabled   bool
	RLSForced    bool
	PolicyCount  int
	PolicySHA256 string
}

func loadV2033DependencySecurity(ctx context.Context, database catalogQuerier) (v2033DependencySecurityState, error) {
	var state v2033DependencySecurityState
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(relowner), relrowsecurity, relforcerowsecurity
		FROM pg_catalog.pg_class
		WHERE oid = 'public.auth_actor_capability'::pg_catalog.regclass
	`).Scan(&state.Owner, &state.RLSEnabled, &state.RLSForced); err != nil {
		return state, fmt.Errorf("inspect V2-033 dependency relation security: %w", err)
	}
	rows, err := database.QueryContext(ctx, `
		SELECT policy.polname, policy.polcmd, policy.polpermissive,
			policy.polroles = ARRAY[0::oid],
			COALESCE(pg_catalog.pg_get_expr(policy.polqual, policy.polrelid), ''),
			COALESCE(pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid), '')
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'public.auth_actor_capability'::pg_catalog.regclass
		ORDER BY policy.polname
	`)
	if err != nil {
		return state, fmt.Errorf("inspect V2-033 dependency policy inventory: %w", err)
	}
	defer rows.Close()
	policies := make([]policyState, 0, 2)
	for rows.Next() {
		var policy policyState
		if err := rows.Scan(
			&policy.Name, &policy.Command, &policy.Permissive,
			&policy.PublicOnly, &policy.Using, &policy.WithCheck,
		); err != nil {
			return state, err
		}
		policies = append(policies, policy)
	}
	if err := rows.Err(); err != nil {
		return state, err
	}
	state.PolicyCount = len(policies)
	state.PolicySHA256 = hashV2033DependencyPolicies(policies)
	return state, nil
}

func hashV2033DependencyPolicies(policies []policyState) string {
	digest := sha256.New()
	for _, policy := range policies {
		_, _ = fmt.Fprintf(
			digest,
			"%s\x1f%s\x1f%t\x1f%t\x1f%s\x1f%s\x1e",
			policy.Name, policy.Command, policy.Permissive,
			policy.PublicOnly, policy.Using, policy.WithCheck,
		)
	}
	return fmt.Sprintf("%x", digest.Sum(nil))
}

func validateV2033DependencySecurity(state v2033DependencySecurityState, applicationRole string) error {
	if state.Owner != applicationRole || !state.RLSEnabled || !state.RLSForced ||
		state.PolicyCount != 2 || state.PolicySHA256 != acceptedV2033DependencyPolicySHA256 {
		return fmt.Errorf(
			"V2-033 auth_actor_capability owner, forced-RLS, or policy contract failed: policy_sha256=%s",
			state.PolicySHA256,
		)
	}
	return nil
}

type v2026RegistryAuthorityPhase uint8

const (
	v2026RegistryAuthorityLegacy v2026RegistryAuthorityPhase = iota
	v2026RegistryAuthorityExact
)

type v2026RegistryColumnState struct {
	Name    string
	Type    string
	NotNull bool
}

type v2026RegistryPolicyState struct {
	Name       string
	Command    string
	Permissive bool
	Roles      []string
	Using      string
	WithCheck  string
}

type v2026RegistryAuthorityState struct {
	Owner                 string
	RelationACL           []aclState
	ColumnACL             []columnACLState
	RLSEnabled            bool
	RLSForced             bool
	Columns               []v2026RegistryColumnState
	Constraints           []string
	Indexes               []string
	Triggers              []string
	Policies              []v2026RegistryPolicyState
	CatalogSecuritySHA256 string
}

func (state v2026RegistryAuthorityState) clone() v2026RegistryAuthorityState {
	clone := state
	clone.RelationACL = slices.Clone(state.RelationACL)
	clone.ColumnACL = slices.Clone(state.ColumnACL)
	clone.Columns = slices.Clone(state.Columns)
	clone.Constraints = slices.Clone(state.Constraints)
	clone.Indexes = slices.Clone(state.Indexes)
	clone.Triggers = slices.Clone(state.Triggers)
	clone.Policies = slices.Clone(state.Policies)
	for index := range clone.Policies {
		clone.Policies[index].Roles = slices.Clone(state.Policies[index].Roles)
	}
	return clone
}

func expectedV2026RegistryOwnerColumnACL() []columnACLState {
	result := make([]columnACLState, 0, 41)
	for _, grant := range v2026RegistryColumnPrivileges {
		for _, column := range grant.Columns {
			result = append(result, columnACLState{
				Column: column, Grantee: ownerRole, Privilege: grant.Privilege,
			})
		}
	}
	return result
}

func validateV2026RegistryOwnerColumnACL(relationACL []aclState, columnACL []columnACLState) error {
	if len(relationACL) != 0 || !sameColumnACL(columnACL, expectedV2026RegistryOwnerColumnACL()) {
		return errors.New("V2-026 registry owner ACL contract failed")
	}
	return nil
}

func expectedV2026RegistryPredicate() string {
	quoted := make([]string, len(v2026RegistryActionKeys))
	for index, actionKey := range v2026RegistryActionKeys {
		quoted[index] = quoteLiteral(actionKey) + "::text"
	}
	return "(action_key = ANY (ARRAY[" + strings.Join(quoted, ", ") + "]))"
}

func expectedV2026RegistryPolicy() v2026RegistryPolicyState {
	predicate := expectedV2026RegistryPredicate()
	return v2026RegistryPolicyState{
		Name:       "auth_step_up_action_v2026_import_control_room_owner",
		Command:    "*",
		Permissive: true,
		Roles:      []string{ownerRole},
		Using:      predicate,
		WithCheck:  predicate,
	}
}

func hashV2026RegistryCatalogSecurity(state v2026RegistryAuthorityState) string {
	digest := sha256.New()
	_, _ = fmt.Fprintf(digest, "%s\x1e", state.Owner)
	for _, column := range state.Columns {
		_, _ = fmt.Fprintf(digest, "%s\x1f%s\x1f%t\x1e", column.Name, column.Type, column.NotNull)
	}
	for _, inventory := range [][]string{state.Constraints, state.Indexes, state.Triggers} {
		for _, entry := range inventory {
			_, _ = fmt.Fprintf(digest, "%s\x1e", entry)
		}
		_, _ = digest.Write([]byte{0})
	}
	return fmt.Sprintf("%x", digest.Sum(nil))
}

func expectedV2026RegistryCatalogSecuritySHA256(applicationRole string) string {
	return hashV2026RegistryCatalogSecurity(v2026RegistryAuthorityState{
		Owner:       applicationRole,
		Columns:     expectedV2026RegistryColumns,
		Constraints: expectedV2026RegistryConstraints,
		Indexes:     expectedV2026RegistryIndexes,
		Triggers:    expectedV2026RegistryTriggers,
	})
}

func validateV2026RegistryAuthority(state v2026RegistryAuthorityState, applicationRole string) (v2026RegistryAuthorityPhase, error) {
	expectedPolicy := expectedV2026RegistryPolicy()
	if state.Owner != applicationRole || state.RLSForced ||
		!slices.Equal(state.Columns, expectedV2026RegistryColumns) ||
		!slices.Equal(state.Constraints, expectedV2026RegistryConstraints) ||
		!slices.Equal(state.Indexes, expectedV2026RegistryIndexes) ||
		!slices.Equal(state.Triggers, expectedV2026RegistryTriggers) ||
		state.CatalogSecuritySHA256 != expectedV2026RegistryCatalogSecuritySHA256(applicationRole) {
		return 0, errors.New("V2-026 registry catalog security contract failed")
	}
	if !state.RLSEnabled && len(state.Policies) == 0 &&
		len(state.RelationACL) == 0 && len(state.ColumnACL) == 0 {
		return v2026RegistryAuthorityLegacy, nil
	}
	if state.RLSEnabled && len(state.Policies) == 1 &&
		state.Policies[0].Name == expectedPolicy.Name &&
		state.Policies[0].Command == expectedPolicy.Command &&
		state.Policies[0].Permissive == expectedPolicy.Permissive &&
		slices.Equal(state.Policies[0].Roles, expectedPolicy.Roles) &&
		state.Policies[0].Using == expectedPolicy.Using &&
		state.Policies[0].WithCheck == expectedPolicy.WithCheck &&
		validateV2026RegistryOwnerColumnACL(state.RelationACL, state.ColumnACL) == nil {
		return v2026RegistryAuthorityExact, nil
	}
	return 0, errors.New("V2-026 registry authority must be exactly legacy or exact")
}

func loadV2026RegistryAuthority(ctx context.Context, database catalogQuerier) (v2026RegistryAuthorityState, error) {
	var state v2026RegistryAuthorityState
	var relationCount int
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*), pg_catalog.min(pg_catalog.pg_get_userbyid(class.relowner)),
			pg_catalog.bool_or(class.relrowsecurity), pg_catalog.bool_or(class.relforcerowsecurity)
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE namespace.nspname = 'public'
			AND class.relname = 'auth_step_up_action'
			AND class.relkind IN ('r', 'p')
	`).Scan(&relationCount, &state.Owner, &state.RLSEnabled, &state.RLSForced); err != nil {
		return state, fmt.Errorf("inspect V2-026 registry identity: %w", err)
	}
	if relationCount != 1 {
		return state, errors.New("V2-026 registry identity drifted")
	}
	var err error
	state.RelationACL, err = loadRelationACL(ctx, database, "auth_step_up_action")
	if err != nil {
		return state, err
	}
	state.ColumnACL, err = loadColumnACL(ctx, database, "auth_step_up_action")
	if err != nil {
		return state, err
	}
	rows, err := database.QueryContext(ctx, `
		SELECT attribute.attname, pg_catalog.format_type(attribute.atttypid, attribute.atttypmod),
			attribute.attnotnull
		FROM pg_catalog.pg_attribute AS attribute
		WHERE attribute.attrelid = 'public.auth_step_up_action'::pg_catalog.regclass
			AND attribute.attnum > 0
			AND NOT attribute.attisdropped
		ORDER BY attribute.attnum
	`)
	if err != nil {
		return state, fmt.Errorf("inspect V2-026 registry columns: %w", err)
	}
	for rows.Next() {
		var column v2026RegistryColumnState
		if err := rows.Scan(&column.Name, &column.Type, &column.NotNull); err != nil {
			_ = rows.Close()
			return state, err
		}
		state.Columns = append(state.Columns, column)
	}
	if err := rows.Close(); err != nil {
		return state, err
	}
	for destination, query := range map[*[]string]string{
		&state.Constraints: `
			SELECT constraint_entry.conname || E'\x1f' || pg_catalog.pg_get_constraintdef(constraint_entry.oid, true)
			FROM pg_catalog.pg_constraint AS constraint_entry
			WHERE constraint_entry.conrelid = 'public.auth_step_up_action'::pg_catalog.regclass
			ORDER BY constraint_entry.conname
		`,
		&state.Indexes: `
			SELECT index_class.relname || E'\x1f' || pg_catalog.pg_get_indexdef(index_class.oid)
			FROM pg_catalog.pg_index AS index_entry
			JOIN pg_catalog.pg_class AS index_class ON index_class.oid = index_entry.indexrelid
			WHERE index_entry.indrelid = 'public.auth_step_up_action'::pg_catalog.regclass
			ORDER BY index_class.relname
		`,
		&state.Triggers: `
			SELECT trigger_entry.tgname || E'\x1f' || pg_catalog.pg_get_triggerdef(trigger_entry.oid, true)
			FROM pg_catalog.pg_trigger AS trigger_entry
			WHERE trigger_entry.tgrelid = 'public.auth_step_up_action'::pg_catalog.regclass
				AND NOT trigger_entry.tgisinternal
			ORDER BY trigger_entry.tgname
		`,
	} {
		rows, err := database.QueryContext(ctx, query)
		if err != nil {
			return state, fmt.Errorf("inspect V2-026 registry catalog security: %w", err)
		}
		for rows.Next() {
			var entry string
			if err := rows.Scan(&entry); err != nil {
				_ = rows.Close()
				return state, err
			}
			*destination = append(*destination, entry)
		}
		if err := rows.Close(); err != nil {
			return state, err
		}
	}
	rows, err = database.QueryContext(ctx, `
		SELECT policy.polname, policy.polcmd, policy.polpermissive,
			pg_catalog.to_jsonb(ARRAY(
				SELECT CASE WHEN role_oid = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(role_oid) END
				FROM pg_catalog.unnest(policy.polroles) AS role_oid
				ORDER BY 1
			))::text,
			COALESCE(pg_catalog.pg_get_expr(policy.polqual, policy.polrelid), ''),
			COALESCE(pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid), '')
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'public.auth_step_up_action'::pg_catalog.regclass
		ORDER BY policy.polname
	`)
	if err != nil {
		return state, fmt.Errorf("inspect V2-026 registry policies: %w", err)
	}
	for rows.Next() {
		var policy v2026RegistryPolicyState
		var rolesJSON string
		if err := rows.Scan(
			&policy.Name, &policy.Command, &policy.Permissive, &rolesJSON,
			&policy.Using, &policy.WithCheck,
		); err != nil {
			_ = rows.Close()
			return state, err
		}
		if err := decodeCatalogJSON(rolesJSON, &policy.Roles); err != nil {
			_ = rows.Close()
			return state, err
		}
		state.Policies = append(state.Policies, policy)
	}
	if err := rows.Close(); err != nil {
		return state, err
	}
	state.CatalogSecuritySHA256 = hashV2026RegistryCatalogSecurity(state)
	return state, nil
}

func validateManagedUploadTenantPolicies(ctx context.Context, database catalogQuerier) error {
	rows, err := database.QueryContext(ctx, `
		SELECT class.relname, policy.polname, policy.polcmd, policy.polpermissive,
			policy.polroles = ARRAY[0::oid],
			pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
			pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		FROM pg_catalog.pg_policy AS policy
		JOIN pg_catalog.pg_class AS class ON class.oid = policy.polrelid
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE namespace.nspname = 'public'
			AND (
				(class.relname = 'upload_object' AND policy.polname = 'upload_object_tenant_isolation')
				OR (class.relname = 'upload_guard_policy' AND policy.polname = 'upload_guard_policy_tenant_isolation')
			)
		ORDER BY class.relname
	`)
	if err != nil {
		return fmt.Errorf("inspect managed upload tenant policies: %w", err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var relation string
		var policy policyState
		if err := rows.Scan(
			&relation, &policy.Name, &policy.Command, &policy.Permissive,
			&policy.PublicOnly, &policy.Using, &policy.WithCheck,
		); err != nil {
			return err
		}
		wantName := relation + "_tenant_isolation"
		if policy != (policyState{
			Name: wantName, Command: "*", Permissive: true, PublicOnly: true,
			Using: expectedStockPolicyExpression, WithCheck: expectedStockPolicyExpression,
		}) {
			return fmt.Errorf("managed upload tenant policy drifted for %s", relation)
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if count != 2 {
		return errors.New("managed upload tenant policy inventory drifted")
	}
	return nil
}

func validateOwnerAuthorityForVersion(
	ctx context.Context,
	database catalogQuerier,
	registryPhase v2026RegistryAuthorityPhase,
	version int64,
	unrelatedRelations map[string]string,
) error {
	acceptedDigest := ""
	switch version {
	case ownerBootstrapAuthorityLegacyHead:
		acceptedDigest = acceptedOwnerBootstrapLegacyRelationSHA256
	case ownerBootstrapAuthorityCurrentHead:
		acceptedDigest = acceptedOwnerBootstrapCurrentRelationSHA256
	case ownerBootstrapAuthorityWidgetLoginHead:
		acceptedDigest = acceptedOwnerBootstrapWidgetLoginRelationSHA256
	case ownerBootstrapAuthorityOTPReissueHead:
		acceptedDigest = acceptedOwnerBootstrapOTPReissueRelationSHA256
	case ownerBootstrapAuthorityRepeatOTPReissueHead:
		acceptedDigest = acceptedOwnerBootstrapRepeatOTPReissueRelationSHA256
	case phase1RuntimeGrantsAuthorityHead:
		acceptedDigest = acceptedPhase1RuntimeGrantsRelationSHA256
	case serviceabilityPolicyRepairAuthorityHead:
		acceptedDigest = acceptedServiceabilityPolicyRepairRelationSHA256
	case storeSettingsConflictRepairAuthorityHead:
		acceptedDigest = acceptedStoreSettingsConflictRepairRelationSHA256
	case customerAddressSetupPolicyAuthorityHead:
		acceptedDigest = acceptedCustomerAddressSetupPolicyRelationSHA256
	case customerCartSetupPolicyAuthorityHead:
		acceptedDigest = acceptedCustomerCartSetupPolicyRelationSHA256
	case orderWindowBookingRuntimeGrantAuthorityHead:
		acceptedDigest = acceptedOrderWindowBookingRuntimeGrantRelationSHA256
	case otpVerifiedHandoffRefreshGrantAuthorityHead:
		acceptedDigest = acceptedOTPVerifiedHandoffRefreshGrantRelationSHA256
	case phase1RouteRegistryAuthorityHead:
		acceptedDigest = acceptedPhase1RouteRegistryRelationSHA256
	default:
		return validateOwnerHasNoUnmanagedAuthority(ctx, database, registryPhase)
	}
	if digest := hashUnrelatedRelationInventory(unrelatedRelations); digest != acceptedDigest {
		return fmt.Errorf("owner-bootstrap relation inventory drifted at version %d: got %s", version, digest)
	}
	return validateOwnerColumnAuthority(ctx, database, registryPhase)
}

func hashUnrelatedRelationInventory(inventory map[string]string) string {
	identities := make([]string, 0, len(inventory))
	for identity := range inventory {
		identities = append(identities, identity)
	}
	slices.Sort(identities)
	hash := sha256.New()
	for _, identity := range identities {
		_, _ = fmt.Fprintf(hash, "%s\x1f%s\x1e", identity, inventory[identity])
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func validateOwnerHasNoUnmanagedAuthority(
	ctx context.Context,
	database catalogQuerier,
	registryPhase v2026RegistryAuthorityPhase,
) error {
	var count int
	err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*)
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		JOIN pg_catalog.pg_roles AS owner_role ON owner_role.rolname = 'zapna_core_owner'
		WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
			AND (
				(class.relowner = owner_role.oid AND NOT (
					namespace.nspname = 'public' AND class.relname IN (
						'goose_db_version', 'goose_db_version_id_seq', 'stock_snapshot', 'upload_object',
						'upload_guard_policy', 'api_namespace_registry', 'api_route_version',
						'stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy',
						'outlet', 'product', 'listing', 'catalog_publish_ledger',
						'catalog_publish_approval_evidence', 'auth_proof_send_decision',
						'auth_otp_verified_handoff'
					)
				))
				OR EXISTS (
					SELECT 1
					FROM pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault(
						CASE WHEN class.relkind = 'S' THEN 's'::"char" ELSE 'r'::"char" END, class.relowner
					))) AS acl
					WHERE acl.grantee = owner_role.oid
						AND NOT (
							(namespace.nspname = 'public' AND class.relname IN (
								'goose_db_version', 'goose_db_version_id_seq', 'stock_snapshot', 'upload_object',
								'upload_guard_policy', 'api_namespace_registry', 'api_route_version',
								'stock_import_parse_run', 'stock_import_staged_row', 'import_parser_guard_policy',
								'outlet', 'product', 'listing', 'catalog_publish_ledger',
								'catalog_publish_approval_evidence', 'auth_proof_send_decision',
								'auth_otp_verified_handoff'
							))
							OR (namespace.nspname = 'public' AND class.relname IN ('store', 'outlet', 'listing') AND acl.privilege_type = 'REFERENCES' AND NOT acl.is_grantable)
							OR (namespace.nspname = 'public' AND class.relname = 'store' AND acl.privilege_type = 'INSERT' AND NOT acl.is_grantable)
							OR (namespace.nspname = 'public' AND class.relname = 'auth_actor_identity' AND acl.privilege_type IN ('INSERT', 'SELECT') AND NOT acl.is_grantable)
							OR (namespace.nspname = 'public' AND class.relname = 'auth_actor_capability' AND acl.privilege_type IN ('INSERT', 'SELECT') AND NOT acl.is_grantable)
							OR (namespace.nspname = 'public' AND class.relname = 'auth_device_binding' AND acl.privilege_type IN ('INSERT', 'SELECT') AND NOT acl.is_grantable)
						)
				)
			)
	`).Scan(&count)
	if err != nil {
		return fmt.Errorf("inspect unmanaged owner authority: %w", err)
	}
	if count != 0 {
		return errors.New("unmanaged legacy owner authority detected")
	}
	return validateOwnerColumnAuthority(ctx, database, registryPhase)
}

func validateOwnerColumnAuthority(
	ctx context.Context,
	database catalogQuerier,
	registryPhase v2026RegistryAuthorityPhase,
) error {
	columnACL, err := loadOwnerColumnACL(ctx, database)
	if err != nil {
		return err
	}
	wantColumnACL := []relationColumnACLState(nil)
	if registryPhase == v2026RegistryAuthorityExact {
		for _, acl := range expectedV2026RegistryOwnerColumnACL() {
			wantColumnACL = append(wantColumnACL, relationColumnACLState{
				Relation: "public.auth_step_up_action",
				ACL:      acl,
			})
		}
	} else if registryPhase != v2026RegistryAuthorityLegacy {
		return errors.New("unknown V2-026 registry authority phase")
	}
	if !sameRelationColumnACL(columnACL, wantColumnACL) {
		return errors.New("unmanaged owner column authority detected")
	}
	return nil
}

func loadOwnerColumnACL(ctx context.Context, database catalogQuerier) ([]relationColumnACLState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT pg_catalog.format('%I.%I', namespace.nspname, class.relname),
			attribute.attname, pg_catalog.pg_get_userbyid(acl.grantee),
			acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_attribute AS attribute
		JOIN pg_catalog.pg_class AS class ON class.oid = attribute.attrelid
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(attribute.attacl) AS acl
		WHERE attribute.attnum > 0
			AND NOT attribute.attisdropped
			AND class.relkind IN ('r', 'p', 'v', 'm', 'f')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
			AND acl.grantee = (
				SELECT role.oid FROM pg_catalog.pg_roles AS role
				WHERE role.rolname = 'zapna_core_owner'
			)
		ORDER BY 1, 2, 3, 4, 5
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect owner column authority: %w", err)
	}
	defer rows.Close()
	var result []relationColumnACLState
	for rows.Next() {
		var value relationColumnACLState
		if err := rows.Scan(
			&value.Relation, &value.ACL.Column, &value.ACL.Grantee,
			&value.ACL.Privilege, &value.ACL.Grantable,
		); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func sameRelationColumnACL(got, want []relationColumnACLState) bool {
	key := func(value relationColumnACLState) string {
		return fmt.Sprintf(
			"%s\x00%s\x00%s\x00%s\x00%t",
			value.Relation, value.ACL.Column, value.ACL.Grantee,
			value.ACL.Privilege, value.ACL.Grantable,
		)
	}
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func validateLegacyPrivilegeState(ctx context.Context, database catalogQuerier, applicationRole string, alreadyCutOver bool) error {
	wantRoles := map[string]roleState{
		ownerRole:       {Name: ownerRole},
		migratorRole:    {Name: migratorRole, CanLogin: true, BypassRLS: true},
		runtimeRole:     {Name: runtimeRole},
		rawRole:         {Name: rawRole},
		maintenanceRole: {Name: maintenanceRole},
		applicationRole: {Name: applicationRole, CanLogin: true, Inherit: true},
	}
	roleNames := make([]string, 0, len(wantRoles))
	for name := range wantRoles {
		roleNames = append(roleNames, name)
	}
	rows, err := database.QueryContext(ctx, `
		SELECT rolname, rolcanlogin, rolsuper, rolbypassrls, rolcreatedb, rolcreaterole, rolreplication, rolinherit
		FROM pg_catalog.pg_roles WHERE rolname = ANY($1::text[])
	`, pqTextArray(roleNames))
	if err != nil {
		return fmt.Errorf("inspect legacy role attributes: %w", err)
	}
	seenRoles := make(map[string]bool, len(wantRoles))
	for rows.Next() {
		var role roleState
		if err := rows.Scan(&role.Name, &role.CanLogin, &role.Superuser, &role.BypassRLS, &role.CreateDB, &role.CreateRole, &role.Replication, &role.Inherit); err != nil {
			_ = rows.Close()
			return err
		}
		if err := validateRole(role, wantRoles[role.Name]); err != nil {
			_ = rows.Close()
			return fmt.Errorf("legacy role %s drifted: %w", role.Name, err)
		}
		seenRoles[role.Name] = true
	}
	if err := rows.Close(); err != nil {
		return err
	}
	requiredRoles := []string{runtimeRole, rawRole, maintenanceRole, applicationRole}
	if alreadyCutOver {
		requiredRoles = append(requiredRoles, ownerRole, migratorRole)
	}
	for _, role := range requiredRoles {
		if !seenRoles[role] {
			return fmt.Errorf("required role %s is missing", role)
		}
	}

	var settingCount int
	if err := database.QueryRowContext(ctx, `
		SELECT pg_catalog.count(*)
		FROM pg_catalog.pg_db_role_setting AS setting
		LEFT JOIN pg_catalog.pg_roles AS role ON role.oid = setting.setrole
		WHERE role.rolname = ANY($1::text[])
			OR (setting.setrole = 0 AND setting.setdatabase = (
				SELECT oid FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()
			))
	`, pqTextArray(roleNames)).Scan(&settingCount); err != nil {
		return fmt.Errorf("inspect legacy role settings: %w", err)
	}
	if settingCount != 0 {
		return errors.New("legacy role or database setting drifted")
	}

	membershipNames := []string{ownerRole, migratorRole, runtimeRole, rawRole, maintenanceRole, applicationRole}
	rows, err = database.QueryContext(ctx, `
		SELECT role.rolname, member.rolname, membership.admin_option, membership.inherit_option, membership.set_option
		FROM pg_catalog.pg_auth_members AS membership
		JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
		JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
		WHERE role.rolname = ANY($1::text[]) OR member.rolname = ANY($1::text[])
	`, pqTextArray(membershipNames))
	if err != nil {
		return fmt.Errorf("inspect legacy memberships: %w", err)
	}
	allowed := map[[2]string]membershipState{
		{runtimeRole, applicationRole}: {Role: runtimeRole, Member: applicationRole, Inherit: true},
	}
	if alreadyCutOver {
		allowed[[2]string{ownerRole, migratorRole}] = membershipState{Role: ownerRole, Member: migratorRole, Set: true}
	}
	seen := make(map[[2]string]bool, len(allowed))
	for rows.Next() {
		var membership membershipState
		if err := rows.Scan(&membership.Role, &membership.Member, &membership.Admin, &membership.Inherit, &membership.Set); err != nil {
			_ = rows.Close()
			return err
		}
		want, ok := allowed[[2]string{membership.Role, membership.Member}]
		if !ok || membership != want {
			_ = rows.Close()
			return errors.New("legacy membership drifted")
		}
		seen[[2]string{membership.Role, membership.Member}] = true
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if !seen[[2]string{runtimeRole, applicationRole}] {
		return errors.New("legacy runtime membership is missing")
	}
	if alreadyCutOver && !seen[[2]string{ownerRole, migratorRole}] {
		return errors.New("cut-over owner membership is missing")
	}
	return nil
}

const migratorPermanentRelationAuthorityQuery = `
	WITH migrator AS (
		SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator'
	), user_relations AS (
		SELECT class.relacl, class.relkind, class.relowner, namespace.oid AS namespace_oid
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
	), relation_authority AS (
		SELECT 1
		FROM user_relations AS relation
		CROSS JOIN migrator
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault(
			CASE WHEN relation.relkind = 'S' THEN 's'::"char" ELSE 'r'::"char" END, relation.relowner
		))) AS acl
		WHERE acl.grantee = migrator.oid
			OR (acl.grantee = 0 AND pg_catalog.has_schema_privilege(migrator.oid, relation.namespace_oid, 'USAGE'))
	), default_authority AS (
		SELECT 1
		FROM pg_catalog.pg_default_acl AS defaults
		CROSS JOIN migrator
		CROSS JOIN LATERAL pg_catalog.aclexplode(defaults.defaclacl) AS acl
		WHERE acl.grantee = migrator.oid
			OR (
				acl.grantee = 0
				AND defaults.defaclobjtype IN ('r', 'S')
				AND (
					defaults.defaclnamespace = 0
					OR pg_catalog.has_schema_privilege(migrator.oid, defaults.defaclnamespace, 'USAGE')
				)
			)
	)
	SELECT (SELECT pg_catalog.count(*) FROM relation_authority) +
		(SELECT pg_catalog.count(*) FROM default_authority)
`

func validateMigratorHasNoPermanentRelationAuthority(ctx context.Context, database catalogQuerier) error {
	var count int64
	if err := database.QueryRowContext(ctx, migratorPermanentRelationAuthorityQuery).Scan(&count); err != nil {
		return fmt.Errorf("inspect permanent migrator relation authority: %w", err)
	}
	if count != 0 {
		return errors.New("permanent migrator relation authority detected")
	}
	return nil
}

func loadUnrelatedRelationInventory(ctx context.Context, database catalogQuerier, applicationRole string) (map[string]string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT pg_catalog.format('%I.%I', namespace.nspname, class.relname), class.relkind,
			pg_catalog.pg_get_userbyid(class.relowner),
			COALESCE((
				SELECT pg_catalog.string_agg(
					pg_catalog.format(
						'%s:%s:%s',
						CASE
							WHEN acl.grantee = 0 THEN 'PUBLIC'
							ELSE pg_catalog.pg_get_userbyid(acl.grantee)
						END,
						acl.privilege_type,
						acl.is_grantable
					),
					','
					ORDER BY
						CASE
							WHEN acl.grantee = 0 THEN 'PUBLIC'
							ELSE pg_catalog.pg_get_userbyid(acl.grantee)
						END,
						acl.privilege_type,
						acl.is_grantable
				)
				FROM pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault(
					CASE WHEN class.relkind = 'S' THEN 's'::"char" ELSE 'r'::"char" END, class.relowner
				))) AS acl
				WHERE acl.grantee <> class.relowner
					AND NOT (
						namespace.nspname = 'public'
						AND class.relname = 'auth_device_binding'
						AND acl.grantee = pg_catalog.to_regrole('zapna_core_owner')
					)
			), '')
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
			AND NOT (namespace.nspname = 'public' AND class.relname IN (
				'goose_db_version', 'goose_db_version_id_seq', 'stock_snapshot', 'upload_object', 'upload_guard_policy',
				'api_namespace_registry', 'api_route_version', 'stock_import_parse_run', 'stock_import_staged_row',
				'import_parser_guard_policy', 'store', 'outlet', 'product', 'listing', 'catalog_publish_ledger',
				'catalog_publish_approval_evidence',
				'auth_actor_identity', 'auth_actor_capability', 'auth_step_up_action', 'auth_proof_send_decision',
				'auth_otp_verified_handoff'
			))
		ORDER BY 1
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect unrelated relation inventory: %w", err)
	}
	defer rows.Close()
	inventory := make(map[string]string)
	for rows.Next() {
		var identity, kind, owner, acl string
		if err := rows.Scan(&identity, &kind, &owner, &acl); err != nil {
			return nil, err
		}
		owner = strings.ReplaceAll(owner, applicationRole, "$application")
		acl = strings.ReplaceAll(acl, applicationRole, "$application")
		inventory[identity] = kind + "\x1f" + owner + "\x1f" + acl
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return inventory, nil
}

func newSCRAMVerifier(password string, iterations int, randomReader io.Reader) (string, error) {
	if password == "" || iterations < 4096 || randomReader == nil {
		return "", errors.New("invalid SCRAM verifier input")
	}
	salt := make([]byte, 16)
	if _, err := io.ReadFull(randomReader, salt); err != nil {
		return "", err
	}
	saltedPassword, err := pbkdf2.Key(sha256.New, password, salt, iterations, sha256.Size)
	if err != nil {
		return "", err
	}
	clientMAC := hmac.New(sha256.New, saltedPassword)
	_, _ = clientMAC.Write([]byte("Client Key"))
	storedKey := sha256.Sum256(clientMAC.Sum(nil))
	serverMAC := hmac.New(sha256.New, saltedPassword)
	_, _ = serverMAC.Write([]byte("Server Key"))
	return fmt.Sprintf("SCRAM-SHA-256$%d:%s$%s:%s", iterations,
		base64.StdEncoding.EncodeToString(salt),
		base64.StdEncoding.EncodeToString(storedKey[:]),
		base64.StdEncoding.EncodeToString(serverMAC.Sum(nil))), nil
}

func reconcileRoles(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	for _, statement := range []string{
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner') THEN CREATE ROLE zapna_core_owner; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator') THEN CREATE ROLE zapna_core_migrator; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_runtime') THEN CREATE ROLE zapna_core_runtime; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_raw_executor') THEN CREATE ROLE zapna_import_parser_raw_executor; END IF; END $$`,
		`DO $$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'zapna_import_parser_maintenance') THEN CREATE ROLE zapna_import_parser_maintenance; END IF; END $$`,
		`ALTER ROLE zapna_core_owner NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_migrator LOGIN NOSUPERUSER BYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_raw_executor NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
		`ALTER ROLE zapna_import_parser_maintenance NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION NOINHERIT`,
	} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	var scramIterations int
	if err := transaction.QueryRowContext(ctx, `SELECT pg_catalog.current_setting('scram_iterations')::integer`).Scan(&scramIterations); err != nil || scramIterations < 4096 {
		return errors.New("PostgreSQL SCRAM iteration contract failed")
	}
	randomReader := config.randomReader
	if randomReader == nil {
		randomReader = rand.Reader
	}
	verifier, err := newSCRAMVerifier(config.MigratorPassword, scramIterations, randomReader)
	if err != nil {
		return errors.New("construct migrator credential verifier")
	}
	for _, statement := range []string{
		`SET LOCAL log_parameter_max_length = 0`,
		`SET LOCAL log_parameter_max_length_on_error = 0`,
	} {
		if _, err := transaction.ExecContext(ctx, statement); err != nil {
			return errors.New("suppress credential parameter logging")
		}
	}
	if _, err := transaction.ExecContext(ctx, `SELECT pg_catalog.set_config('zapna.migrator_scram_verifier', $1, true)`, verifier); err != nil {
		return errors.New("stage migrator credential verifier")
	}
	if _, err := transaction.ExecContext(ctx, `
		DO $rotate_migrator_password$
		BEGIN
			EXECUTE pg_catalog.format(
				'ALTER ROLE zapna_core_migrator PASSWORD %L',
				pg_catalog.current_setting('zapna.migrator_scram_verifier')
			);
		END
		$rotate_migrator_password$
	`); err != nil {
		return errors.New("set migrator credential")
	}
	if _, err := transaction.ExecContext(ctx, `SELECT pg_catalog.set_config('zapna.migrator_scram_verifier', '', true)`); err != nil {
		return errors.New("clear migrator credential verifier")
	}
	if err := afterAuthorityMutation(config, "roles"); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, "GRANT "+ownerRole+" TO "+migratorRole+" WITH ADMIN FALSE, INHERIT FALSE, SET TRUE"); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(ctx, "GRANT "+runtimeRole+" TO "+quoteIdentifier(config.ApplicationRole)+" WITH ADMIN FALSE, INHERIT TRUE, SET FALSE"); err != nil {
		return err
	}
	return afterAuthorityMutation(config, "memberships_and_settings")
}

func applyFocusedOwnershipAndACL(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	databaseName, err := currentDatabase(ctx, transaction)
	if err != nil {
		return err
	}
	app := quoteIdentifier(config.ApplicationRole)
	classes := []struct {
		name       string
		statements []string
	}{
		{"ownership", []string{
			"ALTER DATABASE " + quoteIdentifier(databaseName) + " OWNER TO " + ownerRole,
			"ALTER SCHEMA public OWNER TO " + ownerRole,
			"ALTER TABLE public.goose_db_version OWNER TO " + ownerRole,
			"ALTER SEQUENCE public.goose_db_version_id_seq OWNER TO " + ownerRole,
			"ALTER TABLE public.stock_snapshot OWNER TO " + ownerRole,
			"ALTER TABLE public.upload_object OWNER TO " + ownerRole,
			"ALTER TABLE public.upload_guard_policy OWNER TO " + ownerRole,
			"ALTER TABLE public.api_namespace_registry OWNER TO " + ownerRole,
			"ALTER TABLE public.api_route_version OWNER TO " + ownerRole,
			"ALTER TABLE public.auth_proof_send_decision OWNER TO " + ownerRole,
			"ALTER TABLE public.auth_otp_verified_handoff OWNER TO " + ownerRole,
			"GRANT INSERT, REFERENCES ON public.store TO " + ownerRole,
			"GRANT REFERENCES ON public.listing TO " + ownerRole,
			"GRANT SELECT, INSERT ON public.auth_actor_identity, public.auth_actor_capability, public.auth_device_binding TO " + ownerRole,
		}},
		{"database_acl", []string{
			"REVOKE CONNECT, TEMPORARY ON DATABASE " + quoteIdentifier(databaseName) + " FROM PUBLIC",
			"REVOKE ALL ON DATABASE " + quoteIdentifier(databaseName) + " FROM " + migratorRole + ", " + runtimeRole + ", " + app,
			"GRANT CONNECT ON DATABASE " + quoteIdentifier(databaseName) + " TO " + migratorRole,
			"GRANT CONNECT, TEMPORARY ON DATABASE " + quoteIdentifier(databaseName) + " TO " + runtimeRole,
		}},
		{"schema_acl", []string{
			"REVOKE ALL ON SCHEMA public FROM PUBLIC, " + runtimeRole + ", " + migratorRole + ", " + app,
			"GRANT USAGE ON SCHEMA public TO " + runtimeRole + ", " + migratorRole,
		}},
		{"default_acl", []string{
			"ALTER DEFAULT PRIVILEGES FOR ROLE " + ownerRole + " REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC",
			"ALTER DEFAULT PRIVILEGES FOR ROLE " + ownerRole + " REVOKE USAGE ON TYPES FROM PUBLIC",
		}},
		{"relation_acl", []string{
			"REVOKE ALL ON TABLE public.stock_snapshot FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.stock_snapshot TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.goose_db_version FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT ON TABLE public.goose_db_version TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.upload_object FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.upload_object TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.upload_guard_policy FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.upload_guard_policy TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.api_namespace_registry FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT ON TABLE public.api_namespace_registry TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.api_route_version FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.api_route_version TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.auth_proof_send_decision FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT, UPDATE ON TABLE public.auth_proof_send_decision TO " + runtimeRole,
			"REVOKE ALL ON TABLE public.auth_otp_verified_handoff FROM PUBLIC, " + runtimeRole + ", " + app + ", " + migratorRole,
			"GRANT SELECT, INSERT ON TABLE public.auth_otp_verified_handoff TO " + runtimeRole,
		}},
	}
	for _, class := range classes {
		for _, statement := range class.statements {
			if _, err := transaction.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		if err := afterAuthorityMutation(config, class.name); err != nil {
			return err
		}
	}
	return nil
}

func validateOwnerOnboardingAuthOwnership(
	ctx context.Context,
	database catalogQuerier,
	expectedOwner string,
) error {
	var (
		count int
		exact bool
	)
	if err := database.QueryRowContext(ctx, `
		SELECT
			pg_catalog.count(*),
			COALESCE(pg_catalog.bool_and(
				owner.rolname = $2
				AND relation.relkind = 'r'
				AND relation.relrowsecurity
				AND relation.relforcerowsecurity
			), false)
		FROM pg_catalog.pg_class AS relation
		JOIN pg_catalog.pg_namespace AS namespace
		  ON namespace.oid = relation.relnamespace
		JOIN pg_catalog.pg_roles AS owner
		  ON owner.oid = relation.relowner
		WHERE namespace.nspname = 'public'
		  AND relation.relname = ANY($1::text[])
	`, pqTextArray(ownerOnboardingAuthCutoverRelations), expectedOwner).Scan(&count, &exact); err != nil {
		return fmt.Errorf("inspect owner-onboarding auth migration ownership: %w", err)
	}
	if count != len(ownerOnboardingAuthCutoverRelations) || !exact {
		return errors.New("owner-onboarding auth migration ownership contract failed")
	}
	var (
		aclCount int
		aclExact bool
	)
	if err := database.QueryRowContext(ctx, `
		WITH auth_acl AS (
			SELECT
				relation.relname,
				CASE
					WHEN acl.grantee = 0 THEN 'PUBLIC'
					ELSE pg_catalog.pg_get_userbyid(acl.grantee)
				END AS grantee,
				acl.privilege_type,
				acl.is_grantable
			FROM pg_catalog.pg_class AS relation
			JOIN pg_catalog.pg_namespace AS namespace
			  ON namespace.oid = relation.relnamespace
			CROSS JOIN LATERAL pg_catalog.aclexplode(
				COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))
			) AS acl
			WHERE namespace.nspname = 'public'
			  AND relation.relname = ANY($1::text[])
			  AND acl.grantee <> relation.relowner
		)
		SELECT
			pg_catalog.count(*),
			COALESCE(pg_catalog.bool_and(
				grantee = 'zapna_core_runtime'
				AND NOT is_grantable
				AND (
					(
						relname = 'auth_proof_send_decision'
						AND privilege_type IN ('SELECT', 'INSERT', 'UPDATE')
					)
					OR (
						relname = 'auth_otp_verified_handoff'
						AND privilege_type IN ('SELECT', 'INSERT')
					)
				)
			), false)
		FROM auth_acl
	`, pqTextArray(ownerOnboardingAuthCutoverRelations)).Scan(&aclCount, &aclExact); err != nil {
		return fmt.Errorf("inspect owner-onboarding auth runtime ACL: %w", err)
	}
	if aclCount != 5 || !aclExact {
		return errors.New("owner-onboarding auth runtime ACL contract failed")
	}
	return nil
}

func validateOwnerBootstrapDependencyACL(
	ctx context.Context,
	database catalogQuerier,
) error {
	return validateOwnerBootstrapDependencyACLState(ctx, database, map[string][]aclState{
		"auth_actor_identity": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		"auth_actor_capability": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		"auth_device_binding": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		"store": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "REFERENCES"},
		},
	})
}

func validateOwnerBootstrapDependencyACLForReconciliation(
	ctx context.Context,
	database catalogQuerier,
) error {
	if err := validateOwnerBootstrapDependencyACL(ctx, database); err == nil {
		return nil
	}
	return validateOwnerBootstrapDependencyACLState(ctx, database, map[string][]aclState{
		"auth_actor_identity": {
			{Grantee: ownerRole, Privilege: "INSERT"},
		},
		"auth_actor_capability": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		"auth_device_binding": nil,
		"store": {
			{Grantee: ownerRole, Privilege: "INSERT"},
			{Grantee: ownerRole, Privilege: "REFERENCES"},
		},
	})
}

func validateLegacyOwnerBootstrapDependencyACL(
	ctx context.Context,
	database catalogQuerier,
) error {
	return validateOwnerBootstrapDependencyACLState(ctx, database, map[string][]aclState{
		"auth_actor_identity": nil,
		"auth_actor_capability": {
			{Grantee: ownerRole, Privilege: "SELECT"},
		},
		"auth_device_binding": nil,
		"store": {
			{Grantee: ownerRole, Privilege: "REFERENCES"},
		},
	})
}

func validateOwnerBootstrapDependencyACLState(
	ctx context.Context,
	database catalogQuerier,
	expected map[string][]aclState,
) error {
	for relation, want := range expected {
		acl, err := loadGranteeRelationACL(ctx, database, relation, ownerRole)
		if err != nil {
			return fmt.Errorf("inspect owner-bootstrap dependency %s ACL: %w", relation, err)
		}
		if !sameACL(acl, want) {
			return fmt.Errorf("owner-bootstrap dependency %s ACL contract failed", relation)
		}
	}
	return nil
}

func applyCatalogMigrationOwnership(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	for _, relation := range catalogMigrationCutoverRelations {
		qualifiedRelation := "public." + quoteIdentifier(relation)
		if _, err := transaction.ExecContext(
			ctx,
			"ALTER TABLE "+qualifiedRelation+" OWNER TO "+ownerRole,
		); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(
			ctx,
			"REVOKE ALL ON TABLE "+qualifiedRelation+" FROM PUBLIC, "+
				runtimeRole+", "+migratorRole+", "+quoteIdentifier(config.ApplicationRole),
		); err != nil {
			return err
		}
		if _, err := transaction.ExecContext(
			ctx,
			"GRANT SELECT, INSERT, UPDATE ON TABLE "+qualifiedRelation+" TO "+runtimeRole,
		); err != nil {
			return err
		}
	}
	return afterAuthorityMutation(config, "catalog_migration_ownership")
}

func applyV2033ImportParserOwnership(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	for _, relation := range v2033CutoverRelations {
		if _, err := transaction.ExecContext(
			ctx,
			"ALTER TABLE public."+relation+" OWNER TO "+ownerRole,
		); err != nil {
			return err
		}
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		if _, err := transaction.ExecContext(
			ctx,
			"ALTER FUNCTION public."+signature+" OWNER TO "+ownerRole,
		); err != nil {
			return err
		}
	}
	if _, err := transaction.ExecContext(
		ctx,
		"GRANT SELECT ON TABLE public.auth_actor_capability TO "+ownerRole,
	); err != nil {
		return err
	}
	return afterAuthorityMutation(config, "v2_033_ownership")
}

func applyV2026RegistryAuthority(ctx context.Context, transaction *sql.Tx, config AuthorityConfig) error {
	quotedKeys := make([]string, len(v2026RegistryActionKeys))
	for index, actionKey := range v2026RegistryActionKeys {
		quotedKeys[index] = quoteLiteral(actionKey)
	}
	predicate := "action_key IN (" + strings.Join(quotedKeys, ", ") + ")"
	if _, err := transaction.ExecContext(ctx, `
		CREATE POLICY auth_step_up_action_v2026_import_control_room_owner
		ON public.auth_step_up_action
		AS PERMISSIVE
		FOR ALL
		TO zapna_core_owner
		USING (`+predicate+`)
		WITH CHECK (`+predicate+`)
	`); err != nil {
		return err
	}
	if err := afterAuthorityMutation(config, "v2_026_registry_policy"); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(
		ctx,
		"ALTER TABLE public.auth_step_up_action ENABLE ROW LEVEL SECURITY",
	); err != nil {
		return err
	}
	if err := afterAuthorityMutation(config, "v2_026_registry_rls"); err != nil {
		return err
	}
	for _, grant := range v2026RegistryColumnPrivileges {
		quotedColumns := make([]string, len(grant.Columns))
		for index, column := range grant.Columns {
			quotedColumns[index] = quoteIdentifier(column)
		}
		if _, err := transaction.ExecContext(
			ctx,
			"GRANT "+grant.Privilege+" ("+strings.Join(quotedColumns, ", ")+") ON public.auth_step_up_action TO "+ownerRole,
		); err != nil {
			return err
		}
	}
	return afterAuthorityMutation(config, "v2_026_registry_acl")
}

func afterAuthorityMutation(config AuthorityConfig, class string) error {
	if config.afterMutation == nil {
		return nil
	}
	return config.afterMutation(class)
}

func currentDatabase(ctx context.Context, query catalogQuerier) (string, error) {
	var name string
	if err := query.QueryRowContext(ctx, `SELECT pg_catalog.current_database()`).Scan(&name); err != nil {
		return "", err
	}
	if !roleNamePattern.MatchString(name) {
		return "", errors.New("database identifier is invalid")
	}
	return name, nil
}

func quoteIdentifier(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }
func quoteLiteral(value string) string    { return `'` + strings.ReplaceAll(value, `'`, `''`) + `'` }

// pgx accepts a PostgreSQL array literal for a text[] parameter.
func pqTextArray(values []string) string {
	quoted := make([]string, len(values))
	for index, value := range values {
		quoted[index] = `"` + strings.ReplaceAll(value, `"`, `\"`) + `"`
	}
	return "{" + strings.Join(quoted, ",") + "}"
}

type migrationPhase uint8

const (
	migrationPhaseAuthenticated migrationPhase = iota
	migrationPhaseOwner
)

type roleState struct {
	Name        string
	CanLogin    bool
	Superuser   bool
	BypassRLS   bool
	CreateDB    bool
	CreateRole  bool
	Replication bool
	Inherit     bool
	Settings    []string
}

type membershipState struct {
	Role    string
	Member  string
	Admin   bool
	Inherit bool
	Set     bool
}

type aclState struct {
	Grantee   string
	Privilege string
	Grantable bool
}

type columnACLState struct {
	Column    string
	Grantee   string
	Privilege string
	Grantable bool
}

type relationColumnACLState struct {
	Relation string
	ACL      columnACLState
}

type policyState struct {
	Name       string
	Command    string
	Permissive bool
	PublicOnly bool
	Using      string
	WithCheck  string
}

type functionACLState struct {
	Grantee   string
	Privilege string
	Grantable bool
}

type functionState struct {
	Identity       string
	Owner          string
	OwnerBypassRLS bool
}

type functionInventoryState struct {
	Namespace             string
	Identity              string
	Owner                 string
	OwnerBypassRLS        bool
	V2033Cutover          bool
	V2033PostCutoverOwner bool
	SecurityDefiner       bool
	Kind                  string
	Definition            string
	Configuration         string
	ConfigurationSettings []string
	ACL                   string
	NonOwnerACL           []functionACLState
}

type schemaAuthorityState struct {
	Name, Owner                               string
	NonOwnerACL                               []aclState
	ApplicationUsage, ApplicationCreate       bool
	RuntimeUsage, RuntimeCreate               bool
	MigratorUsage, MigratorCreate             bool
	MigrationOwnerUsage, MigrationOwnerCreate bool
	SchemaOwnerBypassRLS                      bool
}

type defaultACLState struct {
	Owner, Namespace, ObjectType string
	Entries                      []defaultACLEntryState
}

type defaultACLEntryState struct {
	Grantor, Grantee, Privilege string
	Grantable                   bool
}

type relationOwnershipState struct {
	Namespace, Identity, Owner string
}

type migrationSnapshot struct {
	BackendPID                int
	SessionUser               string
	CurrentUser               string
	SearchPath                string
	RowSecurity               string
	TransactionIsolation      string
	Roles                     map[string]roleState
	DatabaseSettings          []string
	ApplicationRole           string
	Memberships               []membershipState
	Owners                    map[string]string
	DatabaseACL               []aclState
	SchemaACL                 []aclState
	StockACL                  []aclState
	GooseACL                  []aclState
	ReferenceACL              map[string][]aclState
	V2033DependencyACL        []aclState
	V2033DependencySecurity   v2033DependencySecurityState
	V2026RegistryAuthority    v2026RegistryAuthorityState
	StockRLSEnabled           bool
	StockRLSForced            bool
	StockPolicy               policyState
	SecurityDefiners          []functionState
	Functions                 []functionInventoryState
	Schemas                   []schemaAuthorityState
	DefaultACL                []defaultACLState
	EffectiveOwnerDefaults    []defaultACLState
	RelationOwners            []relationOwnershipState
	MigratorOwnedObjectCount  int64
	MigratorPermanentACLCount int64
	FunctionInventorySHA256   string
}

type catalogQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func (s migrationSnapshot) clone() migrationSnapshot {
	clone := s
	clone.Roles = make(map[string]roleState, len(s.Roles))
	for key, value := range s.Roles {
		value.Settings = slices.Clone(value.Settings)
		clone.Roles[key] = value
	}
	clone.Memberships = slices.Clone(s.Memberships)
	clone.DatabaseSettings = slices.Clone(s.DatabaseSettings)
	clone.Owners = make(map[string]string, len(s.Owners))
	for key, value := range s.Owners {
		clone.Owners[key] = value
	}
	clone.SchemaACL = slices.Clone(s.SchemaACL)
	clone.DatabaseACL = slices.Clone(s.DatabaseACL)
	clone.StockACL = slices.Clone(s.StockACL)
	clone.GooseACL = slices.Clone(s.GooseACL)
	clone.ReferenceACL = make(map[string][]aclState, len(s.ReferenceACL))
	for key, value := range s.ReferenceACL {
		clone.ReferenceACL[key] = slices.Clone(value)
	}
	clone.V2033DependencyACL = slices.Clone(s.V2033DependencyACL)
	clone.V2026RegistryAuthority = s.V2026RegistryAuthority.clone()
	clone.SecurityDefiners = slices.Clone(s.SecurityDefiners)
	clone.Functions = slices.Clone(s.Functions)
	for index := range clone.Functions {
		clone.Functions[index].ConfigurationSettings = slices.Clone(s.Functions[index].ConfigurationSettings)
		clone.Functions[index].NonOwnerACL = slices.Clone(s.Functions[index].NonOwnerACL)
	}
	clone.Schemas = slices.Clone(s.Schemas)
	for index := range clone.Schemas {
		clone.Schemas[index].NonOwnerACL = slices.Clone(s.Schemas[index].NonOwnerACL)
	}
	clone.DefaultACL = cloneDefaultACLInventory(s.DefaultACL)
	clone.EffectiveOwnerDefaults = cloneDefaultACLInventory(s.EffectiveOwnerDefaults)
	clone.RelationOwners = slices.Clone(s.RelationOwners)
	return clone
}

func cloneDefaultACLInventory(source []defaultACLState) []defaultACLState {
	clone := slices.Clone(source)
	for index := range clone {
		clone[index].Entries = slices.Clone(source[index].Entries)
	}
	return clone
}

func validateRelationOwnershipTransition(before, after []relationOwnershipState) error {
	beforeByIdentity := make(map[string]relationOwnershipState, len(before))
	for _, relation := range before {
		if _, duplicate := beforeByIdentity[relation.Identity]; duplicate {
			return fmt.Errorf("duplicate legacy relation identity %s", relation.Identity)
		}
		beforeByIdentity[relation.Identity] = relation
	}
	afterByIdentity := make(map[string]relationOwnershipState, len(after))
	for _, relation := range after {
		if _, duplicate := afterByIdentity[relation.Identity]; duplicate {
			return fmt.Errorf("duplicate relation identity %s", relation.Identity)
		}
		afterByIdentity[relation.Identity] = relation
	}
	for identity, relation := range beforeByIdentity {
		if afterRelation, ok := afterByIdentity[identity]; !ok || afterRelation != relation {
			return fmt.Errorf("legacy relation ownership changed for %s", identity)
		}
	}
	for identity, relation := range afterByIdentity {
		if _, existed := beforeByIdentity[identity]; !existed && (relation.Namespace != "public" || relation.Owner != ownerRole) {
			return fmt.Errorf("additive relation %s is outside the public owner boundary", identity)
		}
	}
	return nil
}

func validateSchemaAuthority(schemas []schemaAuthorityState) error {
	var publicCount int
	for _, schema := range schemas {
		if schema.Name == "public" {
			publicCount++
			wantACL := []aclState{
				{Grantee: migratorRole, Privilege: "USAGE"},
				{Grantee: runtimeRole, Privilege: "USAGE"},
			}
			if schema.Owner != ownerRole || schema.SchemaOwnerBypassRLS || !sameACL(schema.NonOwnerACL, wantACL) ||
				!schema.ApplicationUsage || schema.ApplicationCreate ||
				!schema.RuntimeUsage || schema.RuntimeCreate ||
				!schema.MigratorUsage || schema.MigratorCreate ||
				!schema.MigrationOwnerUsage || !schema.MigrationOwnerCreate {
				return errors.New("public schema authority contract failed")
			}
			continue
		}
		if err := validateNonPublicSchemaAuthority(schema); err != nil {
			return err
		}
	}
	if publicCount != 1 {
		return errors.New("public schema inventory contract failed")
	}
	return nil
}

func validateNonPublicSchemaAuthority(schema schemaAuthorityState) error {
	if schema.Owner == ownerRole || schema.SchemaOwnerBypassRLS ||
		schema.ApplicationUsage || schema.ApplicationCreate ||
		schema.RuntimeUsage || schema.RuntimeCreate ||
		schema.MigratorUsage || schema.MigratorCreate ||
		schema.MigrationOwnerUsage || schema.MigrationOwnerCreate {
		return fmt.Errorf("non-public schema %s exposes managed authority", schema.Name)
	}
	for _, acl := range schema.NonOwnerACL {
		if acl.Grantee == "PUBLIC" || acl.Grantee == runtimeRole || acl.Grantee == migratorRole || acl.Grantee == ownerRole {
			return fmt.Errorf("non-public schema %s exposes direct managed authority", schema.Name)
		}
	}
	return nil
}

func validateSchemaTransition(before, after []schemaAuthorityState) error {
	beforePrivate := make(map[string]schemaAuthorityState)
	afterPrivate := make(map[string]schemaAuthorityState)
	for _, schema := range before {
		if schema.Name != "public" {
			beforePrivate[schema.Name] = schema
		}
	}
	for _, schema := range after {
		if schema.Name != "public" {
			afterPrivate[schema.Name] = schema
		}
	}
	if len(beforePrivate) != len(afterPrivate) {
		return errors.New("non-public schema inventory changed")
	}
	for name, beforeSchema := range beforePrivate {
		afterSchema, ok := afterPrivate[name]
		if !ok || !reflect.DeepEqual(beforeSchema, afterSchema) {
			return fmt.Errorf("non-public schema %s changed", name)
		}
	}
	return nil
}

func validateDefaultACLInventory(defaults, effectiveOwnerDefaults []defaultACLState) error {
	if err := validateRawDefaultACLInventory(defaults); err != nil {
		return err
	}
	if !hasExactOwnerDefaultRows(defaults) {
		return errors.New("owner default ACL rows are incomplete or unsafe")
	}
	expectedPrivileges := map[string][]string{
		"tables":    {"DELETE", "INSERT", "REFERENCES", "SELECT", "TRIGGER", "TRUNCATE", "UPDATE"},
		"sequences": {"SELECT", "UPDATE", "USAGE"},
		"functions": {"EXECUTE"},
		"types":     {"USAGE"},
		"schemas":   {"CREATE", "USAGE"},
	}
	seen := make(map[string]bool, len(expectedPrivileges))
	for _, state := range effectiveOwnerDefaults {
		want, ok := expectedPrivileges[state.ObjectType]
		if !ok || state.Owner != ownerRole || len(state.Entries) != len(want) {
			return errors.New("effective owner default ACL contract failed")
		}
		got := make([]string, 0, len(state.Entries))
		for _, entry := range state.Entries {
			if entry.Grantor != ownerRole || entry.Grantee != ownerRole || entry.Grantable {
				return errors.New("effective owner default ACL grants non-owner authority")
			}
			got = append(got, entry.Privilege)
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			return errors.New("effective owner default ACL privileges drifted")
		}
		seen[state.ObjectType] = true
	}
	for objectType := range expectedPrivileges {
		if !seen[objectType] {
			return fmt.Errorf("effective owner default ACL missing %s", objectType)
		}
	}
	return nil
}

func validateRawDefaultACLInventory(defaults []defaultACLState) error {
	for _, state := range defaults {
		if state.Owner == runtimeRole || state.Owner == migratorRole {
			return fmt.Errorf("managed execution role %s owns default ACLs", state.Owner)
		}
		for _, entry := range state.Entries {
			if entry.Grantor != state.Owner || entry.Grantee != state.Owner {
				return fmt.Errorf("default ACL %s/%s/%s grants non-owner authority", state.Owner, state.Namespace, state.ObjectType)
			}
		}
	}
	return nil
}

func hasExactOwnerDefaultRows(defaults []defaultACLState) bool {
	var ownerDefaults []defaultACLState
	for _, state := range defaults {
		if state.Owner == ownerRole {
			ownerDefaults = append(ownerDefaults, state)
		}
	}
	if len(ownerDefaults) != 2 {
		return false
	}
	want := map[string]string{"functions": "EXECUTE", "types": "USAGE"}
	for _, state := range ownerDefaults {
		privilege, ok := want[state.ObjectType]
		if !ok || state.Namespace != "<global>" || len(state.Entries) != 1 {
			return false
		}
		entry := state.Entries[0]
		if entry.Grantor != ownerRole || entry.Grantee != ownerRole || entry.Privilege != privilege || entry.Grantable {
			return false
		}
		delete(want, state.ObjectType)
	}
	return len(want) == 0
}

func validateCutoverDefaultACLPhase(defaults, effectiveOwnerDefaults []defaultACLState) error {
	if err := validateRawDefaultACLInventory(defaults); err != nil {
		return err
	}
	ownerRows := 0
	for _, state := range defaults {
		if state.Owner == ownerRole {
			ownerRows++
		}
	}
	switch {
	case ownerRows == 0:
		return nil
	case hasExactOwnerDefaultRows(defaults):
		return validateDefaultACLInventory(defaults, effectiveOwnerDefaults)
	default:
		return errors.New("owner default ACL cutover phase is partial or unsafe")
	}
}

func validateDefaultACLTransition(before, after []defaultACLState, cutover bool) error {
	if !cutover {
		if !reflect.DeepEqual(before, after) {
			return errors.New("default ACL inventory changed during migration")
		}
		return nil
	}
	beforeUnrelated := make([]defaultACLState, 0, len(before))
	afterUnrelated := make([]defaultACLState, 0, len(after))
	for _, state := range before {
		if state.Owner != ownerRole {
			beforeUnrelated = append(beforeUnrelated, state)
		}
	}
	for _, state := range after {
		if state.Owner != ownerRole {
			afterUnrelated = append(afterUnrelated, state)
		}
	}
	if !reflect.DeepEqual(beforeUnrelated, afterUnrelated) || !hasExactOwnerDefaultRows(after) {
		return errors.New("cutover default ACL transition exceeded the reviewed owner defaults")
	}
	return nil
}

func validateMigratorOwnsNoObjects(snapshot migrationSnapshot) error {
	if snapshot.MigratorOwnedObjectCount != 0 {
		return errors.New("migrator owns PostgreSQL objects")
	}
	for _, relation := range snapshot.RelationOwners {
		if relation.Owner == migratorRole {
			return fmt.Errorf("migrator owns relation %s", relation.Identity)
		}
	}
	for _, function := range snapshot.Functions {
		if function.Owner == migratorRole {
			return fmt.Errorf("migrator owns function %s", function.Identity)
		}
	}
	if snapshot.MigratorPermanentACLCount != 0 {
		return errors.New("migrator has permanent relation authority")
	}
	return nil
}

func validateMigrationSnapshot(snapshot migrationSnapshot, phase migrationPhase) error {
	if err := validateMigratorOwnsNoObjects(snapshot); err != nil {
		return err
	}
	if snapshot.BackendPID <= 0 {
		return errors.New("migration physical connection contract failed")
	}
	wantCurrent := migratorRole
	if phase == migrationPhaseOwner {
		wantCurrent = ownerRole
	}
	if snapshot.SessionUser != migratorRole || snapshot.CurrentUser != wantCurrent {
		return errors.New("migration identity contract failed")
	}
	if snapshot.SearchPath != "pg_catalog, public, pg_temp" || snapshot.RowSecurity != "on" || snapshot.TransactionIsolation != "read committed" {
		return errors.New("migration session contract failed")
	}
	return validateCatalogSnapshot(snapshot)
}

func validateCatalogSnapshot(snapshot migrationSnapshot) error {
	if err := validateMigratorOwnsNoObjects(snapshot); err != nil {
		return err
	}
	if err := validateSchemaAuthority(snapshot.Schemas); err != nil {
		return err
	}
	if err := validateDefaultACLInventory(snapshot.DefaultACL, snapshot.EffectiveOwnerDefaults); err != nil {
		return err
	}
	if len(snapshot.DatabaseSettings) != 0 {
		return errors.New("database settings drifted")
	}
	if err := validateRole(snapshot.Roles[migratorRole], roleState{Name: migratorRole, CanLogin: true, BypassRLS: true}); err != nil {
		return fmt.Errorf("migrator role: %w", err)
	}
	if err := validateRole(snapshot.Roles[ownerRole], roleState{Name: ownerRole}); err != nil {
		return fmt.Errorf("owner role: %w", err)
	}
	if err := validateRole(snapshot.Roles[runtimeRole], roleState{Name: runtimeRole}); err != nil {
		return fmt.Errorf("runtime role: %w", err)
	}
	if err := validateRole(snapshot.Roles[rawRole], roleState{Name: rawRole}); err != nil {
		return fmt.Errorf("raw executor role: %w", err)
	}
	if err := validateRole(snapshot.Roles[maintenanceRole], roleState{Name: maintenanceRole}); err != nil {
		return fmt.Errorf("maintenance role: %w", err)
	}
	if snapshot.ApplicationRole == "" {
		return errors.New("application role contract failed")
	}
	if !snapshot.StockRLSEnabled || !snapshot.StockRLSForced {
		return errors.New("stock snapshot forced RLS contract failed")
	}
	if err := validateStockPolicy(snapshot.StockPolicy); err != nil {
		return err
	}
	if err := validateRole(snapshot.Roles[snapshot.ApplicationRole], roleState{Name: snapshot.ApplicationRole, CanLogin: true, Inherit: true}); err != nil {
		return fmt.Errorf("application role: %w", err)
	}
	wantMemberships := []membershipState{
		{Role: ownerRole, Member: migratorRole, Set: true},
		{Role: runtimeRole, Member: snapshot.ApplicationRole, Inherit: true},
	}
	if !sameMemberships(snapshot.Memberships, wantMemberships) {
		return errors.New("migration membership contract failed")
	}
	for key, want := range map[string]string{
		"database": ownerRole, "schema:public": ownerRole,
		"table:goose_db_version": ownerRole, "sequence:goose_db_version_id_seq": ownerRole, "table:stock_snapshot": ownerRole,
		"table:outlet": ownerRole, "table:product": ownerRole, "table:listing": ownerRole, "table:catalog_publish_ledger": ownerRole,
		"table:catalog_publish_approval_evidence": ownerRole,
	} {
		if snapshot.Owners[key] != want {
			return fmt.Errorf("owner contract failed for %s", key)
		}
	}
	if !sameACL(snapshot.DatabaseACL, []aclState{{Grantee: migratorRole, Privilege: "CONNECT"}, {Grantee: runtimeRole, Privilege: "CONNECT"}, {Grantee: runtimeRole, Privilege: "TEMPORARY"}}) ||
		!sameACL(snapshot.SchemaACL, []aclState{{Grantee: migratorRole, Privilege: "USAGE"}, {Grantee: runtimeRole, Privilege: "USAGE"}}) ||
		!sameACL(snapshot.StockACL, []aclState{{Grantee: runtimeRole, Privilege: "INSERT"}, {Grantee: runtimeRole, Privilege: "SELECT"}, {Grantee: runtimeRole, Privilege: "UPDATE"}}) ||
		!sameACL(snapshot.GooseACL, []aclState{{Grantee: runtimeRole, Privilege: "SELECT"}}) {
		return errors.New("migration ACL contract failed")
	}
	if !sameACL(snapshot.ReferenceACL["store"], []aclState{
		{Grantee: ownerRole, Privilege: "INSERT"},
		{Grantee: ownerRole, Privilege: "REFERENCES"},
	}) {
		return errors.New("owner reference ACL contract failed for store")
	}
	if !sameACL(snapshot.ReferenceACL["outlet"], []aclState{
		{Grantee: runtimeRole, Privilege: "INSERT"},
		{Grantee: runtimeRole, Privilege: "SELECT"},
		{Grantee: runtimeRole, Privilege: "UPDATE"},
	}) {
		return errors.New("catalog migration runtime ACL contract failed for outlet")
	}
	if !sameACL(snapshot.ReferenceACL["listing"], []aclState{
		{Grantee: ownerRole, Privilege: "DELETE"},
		{Grantee: ownerRole, Privilege: "INSERT"},
		{Grantee: ownerRole, Privilege: "REFERENCES"},
		{Grantee: ownerRole, Privilege: "SELECT"},
		{Grantee: ownerRole, Privilege: "TRIGGER"},
		{Grantee: ownerRole, Privilege: "TRUNCATE"},
		{Grantee: ownerRole, Privilege: "UPDATE"},
	}) {
		return errors.New("catalog migration owner ACL contract failed for listing")
	}
	if !sameACL(snapshot.V2033DependencyACL, []aclState{
		{Grantee: ownerRole, Privilege: "INSERT"},
		{Grantee: ownerRole, Privilege: "SELECT"},
	}) {
		return errors.New("V2-033 auth_actor_capability owner dependency ACL contract failed")
	}
	if err := validateV2033DependencySecurity(snapshot.V2033DependencySecurity, snapshot.ApplicationRole); err != nil {
		return err
	}
	if phase, err := validateV2026RegistryAuthority(snapshot.V2026RegistryAuthority, snapshot.ApplicationRole); err != nil || phase != v2026RegistryAuthorityExact {
		return fmt.Errorf("V2-026 registry exact authority contract failed: %v", err)
	}
	for _, function := range snapshot.SecurityDefiners {
		if function.OwnerBypassRLS {
			return fmt.Errorf("security definer %s has bypass owner", function.Identity)
		}
	}
	postCutoverFunctionCount := 0
	for _, function := range snapshot.Functions {
		if !function.V2033Cutover && isV2033CutoverFunctionName(function.Identity) {
			return fmt.Errorf("owner-owned overload of closed V2-033 function name: %s", function.Identity)
		}
		if !function.V2033PostCutoverOwner && isV2033PostCutoverOwnerFunctionName(function.Identity) {
			return fmt.Errorf("owner-owned overload of closed V2-033 post-cutover function name: %s", function.Identity)
		}
		if !function.V2033Cutover &&
			!function.V2033PostCutoverOwner &&
			isV2033ClosedVersionedFunctionFamily(function.Identity) {
			return fmt.Errorf("owner-owned unknown V2-033 versioned function: %s", function.Identity)
		}
		if function.Namespace != "public" || function.Owner != ownerRole || function.OwnerBypassRLS {
			return fmt.Errorf("additive function contract failed for %s", function.Identity)
		}
		if function.ACL == "" {
			return fmt.Errorf("additive function %s retains default privileges", function.Identity)
		}
		for _, acl := range function.NonOwnerACL {
			if acl.Privilege != "EXECUTE" || acl.Grantable || (acl.Grantee != runtimeRole && acl.Grantee != rawRole && acl.Grantee != maintenanceRole) {
				return fmt.Errorf("additive function %s has unsafe ACL", function.Identity)
			}
		}
		if function.V2033PostCutoverOwner {
			postCutoverFunctionCount++
			if err := validateV2033PostCutoverOwnerFunction(function); err != nil {
				return err
			}
		}
		if function.SecurityDefiner && !hasAcceptedSecurityDefinerSearchPath(function) {
			return fmt.Errorf("security definer %s has unpinned search path", function.Identity)
		}
	}
	if err := validateV2033FunctionInventorySHA256(
		snapshot.FunctionInventorySHA256,
		postCutoverFunctionCount,
	); err != nil {
		return err
	}
	return nil
}

const migrationSnapshotQuery = `
WITH application_roles AS (
	SELECT member.rolname
	FROM pg_catalog.pg_auth_members AS membership
	JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
	JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
	WHERE role.rolname = 'zapna_core_runtime' AND member.rolcanlogin
	ORDER BY member.rolname
), selected_roles AS (
	SELECT role.*
	FROM pg_catalog.pg_roles AS role
	WHERE role.rolname IN (
		'zapna_core_owner', 'zapna_core_migrator', 'zapna_core_runtime',
		'zapna_import_parser_raw_executor', 'zapna_import_parser_maintenance'
	) OR role.rolname IN (SELECT rolname FROM application_roles)
), user_namespaces AS (
	SELECT namespace.oid, namespace.nspname AS name, owner.rolname AS owner,
		owner.rolbypassrls AS owner_bypass_rls,
		COALESCE((
			SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
				'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
				'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable
			) ORDER BY
				CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
				acl.privilege_type, acl.is_grantable)
			FROM pg_catalog.aclexplode(COALESCE(namespace.nspacl, pg_catalog.acldefault('n', namespace.nspowner))) AS acl
			WHERE acl.grantee <> namespace.nspowner
		), '[]'::jsonb) AS non_owner_acl,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname IN (SELECT rolname FROM application_roles) LIMIT 1),
			namespace.oid, 'USAGE'
		), false) AS application_usage,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname IN (SELECT rolname FROM application_roles) LIMIT 1),
			namespace.oid, 'CREATE'
		), false) AS application_create,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_runtime'),
			namespace.oid, 'USAGE'
		), false) AS runtime_usage,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_runtime'),
			namespace.oid, 'CREATE'
		), false) AS runtime_create,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_migrator'),
			namespace.oid, 'USAGE'
		), false) AS migrator_usage,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_migrator'),
			namespace.oid, 'CREATE'
		), false) AS migrator_create,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_owner'),
			namespace.oid, 'USAGE'
		), false) AS migration_owner_usage,
		COALESCE(pg_catalog.has_schema_privilege(
			(SELECT role.oid FROM pg_catalog.pg_roles AS role WHERE role.rolname = 'zapna_core_owner'),
			namespace.oid, 'CREATE'
		), false) AS migration_owner_create
	FROM pg_catalog.pg_namespace AS namespace
	JOIN pg_catalog.pg_roles AS owner ON owner.oid = namespace.nspowner
	WHERE namespace.nspname <> 'pg_catalog'
		AND namespace.nspname <> 'information_schema'
		AND namespace.nspname !~ '^pg_toast'
		AND namespace.nspname !~ '^pg_temp_'
	ORDER BY namespace.nspname
), default_object_kinds AS (
	SELECT *
	FROM (VALUES
		('r'::"char", 'r'::"char", 'tables'::text),
		('S'::"char", 's'::"char", 'sequences'::text),
		('f'::"char", 'f'::"char", 'functions'::text),
		('T'::"char", 'T'::"char", 'types'::text),
		('n'::"char", 'n'::"char", 'schemas'::text)
	) AS kind(catalog_code, default_code, object_type)
), owner_default_targets AS (
	SELECT owner.oid AS owner_oid, owner.rolname AS owner,
		namespace.oid AS namespace_oid, namespace.name AS namespace,
		kind.catalog_code, kind.default_code, kind.object_type
	FROM pg_catalog.pg_roles AS owner
	CROSS JOIN user_namespaces AS namespace
	CROSS JOIN default_object_kinds AS kind
	WHERE owner.rolname = 'zapna_core_owner'
), effective_owner_defaults AS (
	SELECT target.owner, target.namespace, target.object_type,
		COALESCE((
			SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
				'Grantor', pg_catalog.pg_get_userbyid(entry.grantor),
				'Grantee', CASE WHEN entry.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(entry.grantee) END,
				'Privilege', entry.privilege_type,
				'Grantable', entry.is_grantable
			) ORDER BY
				pg_catalog.pg_get_userbyid(entry.grantor),
				CASE WHEN entry.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(entry.grantee) END,
				entry.privilege_type, entry.is_grantable)
			FROM (
				SELECT DISTINCT grantor, grantee, privilege_type, is_grantable
				FROM (
					SELECT acl.grantor, acl.grantee, acl.privilege_type, acl.is_grantable
					FROM pg_catalog.aclexplode(COALESCE((
						SELECT defaults.defaclacl
						FROM pg_catalog.pg_default_acl AS defaults
						WHERE defaults.defaclrole = target.owner_oid
							AND defaults.defaclnamespace = 0
							AND defaults.defaclobjtype = target.catalog_code
					), pg_catalog.acldefault(target.default_code, target.owner_oid))) AS acl
					UNION ALL
					SELECT acl.grantor, acl.grantee, acl.privilege_type, acl.is_grantable
					FROM pg_catalog.pg_default_acl AS defaults
					CROSS JOIN LATERAL pg_catalog.aclexplode(defaults.defaclacl) AS acl
					WHERE target.object_type <> 'schemas'
						AND defaults.defaclrole = target.owner_oid
						AND defaults.defaclnamespace = target.namespace_oid
						AND defaults.defaclobjtype = target.catalog_code
				) AS combined
			) AS entry
		), '[]'::jsonb) AS entries
	FROM owner_default_targets AS target
	ORDER BY target.namespace, target.object_type
), public_relations AS (
	SELECT class.*, namespace.nspname
	FROM pg_catalog.pg_class AS class
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
	WHERE namespace.nspname = 'public'
), user_relations AS (
	SELECT namespace.nspname AS namespace,
		pg_catalog.format('%I.%I', namespace.nspname, class.relname) AS identity,
		pg_catalog.pg_get_userbyid(class.relowner) AS owner
	FROM pg_catalog.pg_class AS class
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
	WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
		AND namespace.nspname <> 'pg_catalog'
		AND namespace.nspname <> 'information_schema'
		AND namespace.nspname !~ '^pg_toast'
		AND namespace.nspname !~ '^pg_temp_'
	ORDER BY identity
), migrator AS (
	SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator'
), migrator_relation_authority AS (
	SELECT 1
	FROM pg_catalog.pg_class AS class
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
	CROSS JOIN migrator
	CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault(
		CASE WHEN class.relkind = 'S' THEN 's'::"char" ELSE 'r'::"char" END, class.relowner
	))) AS acl
	WHERE class.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
		AND namespace.nspname <> 'pg_catalog'
		AND namespace.nspname <> 'information_schema'
		AND namespace.nspname !~ '^pg_toast'
		AND namespace.nspname !~ '^pg_temp_'
		AND (
			acl.grantee = migrator.oid
			OR (acl.grantee = 0 AND pg_catalog.has_schema_privilege(migrator.oid, namespace.oid, 'USAGE'))
		)
), migrator_default_authority AS (
	SELECT 1
	FROM pg_catalog.pg_default_acl AS defaults
	CROSS JOIN migrator
	CROSS JOIN LATERAL pg_catalog.aclexplode(defaults.defaclacl) AS acl
	WHERE acl.grantee = migrator.oid
		OR (
			acl.grantee = 0
			AND defaults.defaclobjtype IN ('r', 'S')
			AND (
				defaults.defaclnamespace = 0
				OR pg_catalog.has_schema_privilege(migrator.oid, defaults.defaclnamespace, 'USAGE')
			)
		)
), v2033_cutover_functions AS (
	SELECT pg_catalog.to_regprocedure(expected.signature) AS oid
	FROM (VALUES
		('public.import_parser_jsonb_string_array(jsonb)'),
		('public.import_parser_jsonb_string_object(jsonb)'),
		('public.import_parser_errors_are_safe(jsonb)'),
		('public.seed_import_parser_guards_for_outlet()'),
		('public.enforce_stock_import_parse_run_initial_state()'),
		('public.protect_stock_import_parse_run_immutable_fields()'),
		('public.lock_stock_import_staged_row_parent()'),
		('public.transition_import_parse_run_v1(uuid,uuid,uuid,uuid,text,text,bigint)'),
		('public.claim_import_parse_run_for_parsing_v1(uuid,uuid,uuid)'),
		('public.finalize_import_parse_run_v1(uuid,uuid,uuid,uuid,bigint,integer)'),
		('public.list_import_parser_raw_values_v1(uuid,uuid,uuid,uuid,uuid,text,text,integer,uuid,integer)'),
		('public.reject_stock_import_staged_row_mutation()'),
		('public.cleanup_import_parser_staged_rows_v1(uuid,uuid,uuid,uuid,text)'),
		('public.resolve_import_parse_run_worker_scope_v1(uuid)')
	) AS expected(signature)
), v2033_post_cutover_owner_functions AS (
	SELECT pg_catalog.to_regprocedure(expected.signature) AS oid
	FROM (VALUES
		('public.enforce_stock_import_parse_run_import_kind_lineage()'),
		('public.resolve_import_parse_run_worker_scope_v2(uuid)'),
		('public.transition_import_parse_run_v2(uuid,uuid,uuid,uuid,text,text,bigint)'),
		('public.claim_import_parse_run_for_parsing_v2(uuid,uuid,uuid)'),
		('public.finalize_import_parse_run_v2(uuid,uuid,uuid,uuid,bigint,integer)'),
		('public.list_import_profile_source_values_v1(uuid,uuid,uuid,uuid,text[])')
	) AS expected(signature)
), user_functions AS (
	SELECT namespace.nspname AS namespace,
		pg_catalog.format('%I.%I(%s)', namespace.nspname, procedure.proname, pg_catalog.pg_get_function_identity_arguments(procedure.oid)) AS identity,
		owner.rolname AS owner, owner.rolbypassrls AS owner_bypass_rls, procedure.prosecdef AS security_definer,
		procedure.oid IN (SELECT oid FROM v2033_cutover_functions) AS v2033_cutover,
		procedure.oid IN (SELECT oid FROM v2033_post_cutover_owner_functions) AS v2033_post_cutover_owner,
		procedure.prokind AS kind, pg_catalog.pg_get_functiondef(procedure.oid) AS definition,
		COALESCE(procedure.proconfig::text, '') AS configuration,
		COALESCE(pg_catalog.to_jsonb(procedure.proconfig), '[]'::jsonb) AS configuration_settings,
		COALESCE(procedure.proacl::text, '') AS acl,
		COALESCE((
			SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
				'Grantee', CASE WHEN function_acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(function_acl.grantee) END,
				'Privilege', function_acl.privilege_type, 'Grantable', function_acl.is_grantable
			) ORDER BY 1)
			FROM pg_catalog.aclexplode(COALESCE(procedure.proacl, pg_catalog.acldefault('f', procedure.proowner))) AS function_acl
			WHERE function_acl.grantee <> procedure.proowner
		), '[]'::jsonb) AS non_owner_acl
	FROM pg_catalog.pg_proc AS procedure
	JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = procedure.pronamespace
	JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
	WHERE procedure.prokind IN ('f', 'p')
		AND namespace.nspname <> 'pg_catalog'
		AND namespace.nspname <> 'information_schema'
		AND namespace.nspname !~ '^pg_toast'
		AND namespace.nspname !~ '^pg_temp_'
	ORDER BY identity
), user_security_definers AS (
	SELECT identity, owner, owner_bypass_rls
	FROM user_functions
	WHERE security_definer
	ORDER BY identity
)
SELECT pg_catalog.pg_backend_pid(), session_user, current_user,
	pg_catalog.current_setting('search_path'),
	pg_catalog.current_setting('row_security'),
	pg_catalog.current_setting('transaction_isolation'),
	COALESCE((SELECT pg_catalog.jsonb_agg(rolname ORDER BY rolname) FROM application_roles), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Name', role.rolname, 'CanLogin', role.rolcanlogin, 'Superuser', role.rolsuper,
			'BypassRLS', role.rolbypassrls, 'CreateDB', role.rolcreatedb, 'CreateRole', role.rolcreaterole,
			'Replication', role.rolreplication, 'Inherit', role.rolinherit,
			'Settings', COALESCE((
				SELECT pg_catalog.jsonb_agg(config ORDER BY config)
				FROM pg_catalog.pg_db_role_setting AS setting
				CROSS JOIN LATERAL pg_catalog.unnest(setting.setconfig) AS config
				WHERE setting.setrole = role.oid
			), '[]'::jsonb)
		) ORDER BY role.rolname) FROM selected_roles AS role
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(config ORDER BY config)
		FROM pg_catalog.pg_db_role_setting AS setting
		JOIN pg_catalog.pg_database AS target ON target.oid = setting.setdatabase
		CROSS JOIN LATERAL pg_catalog.unnest(setting.setconfig) AS config
		WHERE setting.setrole = 0 AND target.datname = pg_catalog.current_database()
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Role', role.rolname, 'Member', member.rolname, 'Admin', membership.admin_option,
			'Inherit', membership.inherit_option, 'Set', membership.set_option
		) ORDER BY role.rolname, member.rolname)
		FROM pg_catalog.pg_auth_members AS membership
		JOIN pg_catalog.pg_roles AS role ON role.oid = membership.roleid
		JOIN pg_catalog.pg_roles AS member ON member.oid = membership.member
		WHERE role.rolname IN (SELECT rolname FROM selected_roles)
			OR member.rolname IN (SELECT rolname FROM selected_roles)
	), '[]'::jsonb)::text,
	(SELECT pg_catalog.pg_get_userbyid(datdba) FROM pg_catalog.pg_database WHERE datname = pg_catalog.current_database()),
	(SELECT pg_catalog.pg_get_userbyid(nspowner) FROM pg_catalog.pg_namespace WHERE nspname = 'public'),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'goose_db_version' AND relkind IN ('r', 'p')),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'goose_db_version_id_seq' AND relkind = 'S'),
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable
		) ORDER BY 1)
		FROM pg_catalog.pg_database AS target
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(target.datacl, pg_catalog.acldefault('d', target.datdba))) AS acl
		WHERE target.datname = pg_catalog.current_database() AND acl.grantee <> target.datdba
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable
		) ORDER BY 1)
		FROM pg_catalog.pg_namespace AS namespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(namespace.nspacl, pg_catalog.acldefault('n', namespace.nspowner))) AS acl
		WHERE namespace.nspname = 'public' AND acl.grantee <> namespace.nspowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable
		) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'stock_snapshot' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable
		) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'goose_db_version' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'store' AND relation.relkind IN ('r', 'p') AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner')
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'outlet' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'listing' AND relation.relkind IN ('r', 'p') AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_owner')
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object('Grantee', pg_catalog.pg_get_userbyid(acl.grantee), 'Privilege', acl.privilege_type, 'Grantable', acl.is_grantable) ORDER BY 1)
		FROM public_relations AS relation
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(relation.relacl, pg_catalog.acldefault('r', relation.relowner))) AS acl
		WHERE relation.relname = 'auth_actor_capability' AND relation.relkind IN ('r', 'p') AND acl.grantee <> relation.relowner
	), '[]'::jsonb)::text,
	(SELECT pg_catalog.pg_get_userbyid(relowner) FROM public_relations WHERE relname = 'auth_actor_capability' AND relkind IN ('r', 'p')),
	(SELECT relrowsecurity FROM public_relations WHERE relname = 'auth_actor_capability' AND relkind IN ('r', 'p')),
	(SELECT relforcerowsecurity FROM public_relations WHERE relname = 'auth_actor_capability' AND relkind IN ('r', 'p')),
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Name', policy.polname,
			'Command', policy.polcmd,
			'Permissive', policy.polpermissive,
			'PublicOnly', policy.polroles = ARRAY[0::oid],
			'Using', COALESCE(pg_catalog.pg_get_expr(policy.polqual, policy.polrelid), ''),
			'WithCheck', COALESCE(pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid), '')
		) ORDER BY policy.polname)
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'public.auth_actor_capability'::pg_catalog.regclass
	), '[]'::jsonb)::text,
	(SELECT relrowsecurity FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	(SELECT relforcerowsecurity FROM public_relations WHERE relname = 'stock_snapshot' AND relkind IN ('r', 'p')),
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Namespace', namespace, 'Identity', identity, 'Owner', owner, 'OwnerBypassRLS', owner_bypass_rls,
			'V2033Cutover', v2033_cutover, 'V2033PostCutoverOwner', v2033_post_cutover_owner,
			'SecurityDefiner', security_definer, 'Kind', kind, 'Definition', definition,
			'Configuration', configuration, 'ConfigurationSettings', configuration_settings,
			'ACL', acl, 'NonOwnerACL', non_owner_acl
		) ORDER BY identity) FROM user_functions
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Identity', identity, 'Owner', owner, 'OwnerBypassRLS', owner_bypass_rls
		) ORDER BY identity) FROM user_security_definers
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Namespace', relation.namespace, 'Identity', relation.identity, 'Owner', relation.owner
		) ORDER BY relation.identity)
		FROM user_relations AS relation
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Name', namespace.name,
			'Owner', namespace.owner,
			'NonOwnerACL', namespace.non_owner_acl,
			'ApplicationUsage', namespace.application_usage,
			'ApplicationCreate', namespace.application_create,
			'RuntimeUsage', namespace.runtime_usage,
			'RuntimeCreate', namespace.runtime_create,
			'MigratorUsage', namespace.migrator_usage,
			'MigratorCreate', namespace.migrator_create,
			'MigrationOwnerUsage', namespace.migration_owner_usage,
			'MigrationOwnerCreate', namespace.migration_owner_create,
			'SchemaOwnerBypassRLS', namespace.owner_bypass_rls
		) ORDER BY namespace.name)
		FROM user_namespaces AS namespace
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Owner', owner.rolname,
			'Namespace', CASE WHEN defaults.defaclnamespace = 0 THEN '<global>' ELSE namespace.nspname END,
			'ObjectType', CASE defaults.defaclobjtype
				WHEN 'r' THEN 'tables'
				WHEN 'S' THEN 'sequences'
				WHEN 'f' THEN 'functions'
				WHEN 'T' THEN 'types'
				WHEN 'n' THEN 'schemas'
				ELSE defaults.defaclobjtype::text
			END,
			'Entries', COALESCE((
				SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
					'Grantor', pg_catalog.pg_get_userbyid(acl.grantor),
					'Grantee', CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
					'Privilege', acl.privilege_type,
					'Grantable', acl.is_grantable
				) ORDER BY
					pg_catalog.pg_get_userbyid(acl.grantor),
					CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
					acl.privilege_type, acl.is_grantable)
				FROM pg_catalog.aclexplode(defaults.defaclacl) AS acl
			), '[]'::jsonb)
		) ORDER BY owner.rolname,
			CASE WHEN defaults.defaclnamespace = 0 THEN '<global>' ELSE namespace.nspname END,
			defaults.defaclobjtype)
		FROM pg_catalog.pg_default_acl AS defaults
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = defaults.defaclrole
		LEFT JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = defaults.defaclnamespace
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Owner', defaults.owner,
			'Namespace', defaults.namespace,
			'ObjectType', defaults.object_type,
			'Entries', defaults.entries
		) ORDER BY defaults.namespace, defaults.object_type)
		FROM effective_owner_defaults AS defaults
	), '[]'::jsonb)::text,
	COALESCE((
		SELECT pg_catalog.jsonb_agg(pg_catalog.jsonb_build_object(
			'Name', policy.polname, 'Command', policy.polcmd,
			'Permissive', policy.polpermissive, 'PublicOnly', policy.polroles = ARRAY[0::oid],
			'Using', pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
			'WithCheck', pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		) ORDER BY policy.polname)
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'public.stock_snapshot'::pg_catalog.regclass
	), '[]'::jsonb)::text,
	(SELECT pg_catalog.count(*)
	 FROM pg_catalog.pg_shdepend AS dependency
	 WHERE dependency.refclassid = 'pg_catalog.pg_authid'::pg_catalog.regclass
	   AND dependency.refobjid = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = 'zapna_core_migrator')
	   AND dependency.deptype = 'o'),
	(SELECT pg_catalog.count(*) FROM migrator_relation_authority) +
		(SELECT pg_catalog.count(*) FROM migrator_default_authority)
`

func loadMigrationSnapshot(ctx context.Context, database catalogQuerier) (migrationSnapshot, error) {
	var snapshot migrationSnapshot
	var applicationJSON, rolesJSON, settingsJSON, membershipsJSON string
	var databaseACLJSON, schemaACLJSON, stockACLJSON, gooseACLJSON string
	var storeACLJSON, outletACLJSON, listingACLJSON, v2033DependencyACLJSON, functionsJSON, securityDefinersJSON string
	var v2033DependencyPoliciesJSON string
	var relationOwnersJSON, schemasJSON, defaultACLJSON, effectiveOwnerDefaultsJSON, stockPoliciesJSON string
	var databaseOwner, schemaOwner, gooseOwner, gooseSequenceOwner, stockOwner string
	err := database.QueryRowContext(ctx, migrationSnapshotQuery).Scan(
		&snapshot.BackendPID, &snapshot.SessionUser, &snapshot.CurrentUser, &snapshot.SearchPath, &snapshot.RowSecurity, &snapshot.TransactionIsolation,
		&applicationJSON, &rolesJSON, &settingsJSON, &membershipsJSON,
		&databaseOwner, &schemaOwner, &gooseOwner, &gooseSequenceOwner, &stockOwner,
		&databaseACLJSON, &schemaACLJSON, &stockACLJSON, &gooseACLJSON, &storeACLJSON, &outletACLJSON, &listingACLJSON, &v2033DependencyACLJSON,
		&snapshot.V2033DependencySecurity.Owner, &snapshot.V2033DependencySecurity.RLSEnabled, &snapshot.V2033DependencySecurity.RLSForced, &v2033DependencyPoliciesJSON,
		&snapshot.StockRLSEnabled, &snapshot.StockRLSForced, &functionsJSON, &securityDefinersJSON,
		&relationOwnersJSON, &schemasJSON, &defaultACLJSON, &effectiveOwnerDefaultsJSON,
		&stockPoliciesJSON, &snapshot.MigratorOwnedObjectCount, &snapshot.MigratorPermanentACLCount,
	)
	if err != nil {
		return snapshot, fmt.Errorf("inspect migration catalog: %w", err)
	}
	var applicationRoles []string
	if err := decodeCatalogJSON(applicationJSON, &applicationRoles); err != nil || len(applicationRoles) != 1 {
		return snapshot, errors.New("application runtime login contract failed")
	}
	snapshot.ApplicationRole = applicationRoles[0]
	var roles []roleState
	if err := decodeCatalogJSON(rolesJSON, &roles); err != nil {
		return snapshot, err
	}
	snapshot.Roles = make(map[string]roleState, len(roles))
	for _, role := range roles {
		snapshot.Roles[role.Name] = role
	}
	if err := decodeCatalogJSON(settingsJSON, &snapshot.DatabaseSettings); err != nil {
		return snapshot, err
	}
	if err := decodeCatalogJSON(membershipsJSON, &snapshot.Memberships); err != nil {
		return snapshot, err
	}
	snapshot.Owners = map[string]string{
		"database": databaseOwner, "schema:public": schemaOwner, "table:goose_db_version": gooseOwner,
		"sequence:goose_db_version_id_seq": gooseSequenceOwner, "table:stock_snapshot": stockOwner,
	}
	for raw, destination := range map[string]*[]aclState{
		databaseACLJSON: &snapshot.DatabaseACL, schemaACLJSON: &snapshot.SchemaACL,
		stockACLJSON: &snapshot.StockACL, gooseACLJSON: &snapshot.GooseACL,
	} {
		if err := decodeCatalogJSON(raw, destination); err != nil {
			return snapshot, err
		}
	}
	snapshot.ReferenceACL = make(map[string][]aclState, 3)
	for relation, raw := range map[string]string{"store": storeACLJSON, "outlet": outletACLJSON, "listing": listingACLJSON} {
		var acl []aclState
		if err := decodeCatalogJSON(raw, &acl); err != nil {
			return snapshot, err
		}
		snapshot.ReferenceACL[relation] = acl
	}
	if err := decodeCatalogJSON(v2033DependencyACLJSON, &snapshot.V2033DependencyACL); err != nil {
		return snapshot, err
	}
	var v2033DependencyPolicies []policyState
	if err := decodeCatalogJSON(v2033DependencyPoliciesJSON, &v2033DependencyPolicies); err != nil {
		return snapshot, err
	}
	snapshot.V2033DependencySecurity.PolicyCount = len(v2033DependencyPolicies)
	snapshot.V2033DependencySecurity.PolicySHA256 = hashV2033DependencyPolicies(v2033DependencyPolicies)
	snapshot.V2026RegistryAuthority, err = loadV2026RegistryAuthority(ctx, database)
	if err != nil {
		return snapshot, err
	}
	var functions []functionInventoryState
	if err := decodeCatalogJSON(functionsJSON, &functions); err != nil {
		return snapshot, err
	}
	for _, function := range functions {
		if function.Owner == ownerRole {
			snapshot.Functions = append(snapshot.Functions, function)
		}
	}
	var securityDefiners []functionState
	if err := decodeCatalogJSON(securityDefinersJSON, &securityDefiners); err != nil {
		return snapshot, err
	}
	snapshot.SecurityDefiners = securityDefiners
	snapshot.FunctionInventorySHA256 = hashFunctionInventory(functions, snapshot.ApplicationRole)
	if err := decodeCatalogJSON(relationOwnersJSON, &snapshot.RelationOwners); err != nil {
		return snapshot, err
	}
	for _, relation := range snapshot.RelationOwners {
		for _, catalogRelation := range catalogMigrationCutoverRelations {
			if relation.Namespace == "public" && relation.Identity == "public."+catalogRelation {
				snapshot.Owners["table:"+catalogRelation] = relation.Owner
			}
		}
	}
	if err := decodeCatalogJSON(schemasJSON, &snapshot.Schemas); err != nil {
		return snapshot, err
	}
	if err := decodeCatalogJSON(defaultACLJSON, &snapshot.DefaultACL); err != nil {
		return snapshot, err
	}
	if err := decodeCatalogJSON(effectiveOwnerDefaultsJSON, &snapshot.EffectiveOwnerDefaults); err != nil {
		return snapshot, err
	}
	var stockPolicies []policyState
	if err := decodeCatalogJSON(stockPoliciesJSON, &stockPolicies); err != nil {
		return snapshot, err
	}
	if len(stockPolicies) != 1 {
		return snapshot, errors.New("stock snapshot policy count drifted")
	}
	snapshot.StockPolicy = stockPolicies[0]
	return snapshot, nil
}

func loadStockPolicy(ctx context.Context, database catalogQuerier) (policyState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT policy.polname, policy.polcmd, policy.polpermissive,
			policy.polroles = ARRAY[0::oid],
			pg_catalog.pg_get_expr(policy.polqual, policy.polrelid),
			pg_catalog.pg_get_expr(policy.polwithcheck, policy.polrelid)
		FROM pg_catalog.pg_policy AS policy
		WHERE policy.polrelid = 'public.stock_snapshot'::pg_catalog.regclass
		ORDER BY policy.polname
	`)
	if err != nil {
		return policyState{}, fmt.Errorf("inspect stock snapshot policy: %w", err)
	}
	defer rows.Close()
	var policies []policyState
	for rows.Next() {
		var policy policyState
		if err := rows.Scan(&policy.Name, &policy.Command, &policy.Permissive, &policy.PublicOnly, &policy.Using, &policy.WithCheck); err != nil {
			return policyState{}, err
		}
		policies = append(policies, policy)
	}
	if err := rows.Err(); err != nil {
		return policyState{}, err
	}
	if len(policies) != 1 {
		return policyState{}, errors.New("stock snapshot policy count drifted")
	}
	return policies[0], nil
}

func validateStockPolicy(policy policyState) error {
	want := policyState{
		Name: "stock_snapshot_tenant_isolation", Command: "*", Permissive: true, PublicOnly: true,
		Using: expectedStockPolicyExpression, WithCheck: expectedStockPolicyExpression,
	}
	if policy != want {
		return errors.New("stock snapshot policy contract failed")
	}
	return nil
}

func decodeCatalogJSON(raw string, destination any) error {
	if err := json.Unmarshal([]byte(raw), destination); err != nil {
		return fmt.Errorf("decode migration catalog: %w", err)
	}
	return nil
}

func hasAcceptedSecurityDefinerSearchPath(function functionInventoryState) bool {
	return slices.Equal(function.ConfigurationSettings, []string{"search_path=pg_catalog, public"}) ||
		slices.Equal(function.ConfigurationSettings, []string{"search_path=pg_catalog, pg_temp"})
}

func validateV2033PostCutoverOwnerFunction(function functionInventoryState) error {
	if !function.V2033PostCutoverOwner ||
		function.Namespace != "public" ||
		function.Owner != ownerRole ||
		function.OwnerBypassRLS ||
		!function.SecurityDefiner ||
		function.Kind != "f" ||
		!slices.Equal(function.ConfigurationSettings, []string{"search_path=pg_catalog, pg_temp"}) ||
		function.ACL == "" {
		return fmt.Errorf("V2-033 post-cutover owner function contract failed for %s", function.Identity)
	}
	wantACL := []functionACLState{{Grantee: runtimeRole, Privilege: "EXECUTE"}}
	if function.Identity == "public.enforce_stock_import_parse_run_import_kind_lineage()" {
		wantACL = nil
	}
	if len(function.NonOwnerACL) != len(wantACL) ||
		len(wantACL) == 1 && function.NonOwnerACL[0] != wantACL[0] {
		return fmt.Errorf("V2-033 post-cutover owner function ACL failed for %s", function.Identity)
	}
	return nil
}

func validateV2033FunctionInventorySHA256(observed string, postCutoverFunctionCount int) error {
	want := acceptedFunctionInventorySHA256
	if postCutoverFunctionCount == len(v2033PostCutoverOwnerFunctionSignatures) {
		want = acceptedV2033PostCutoverFunctionInventorySHA256
	} else if postCutoverFunctionCount != 0 {
		return fmt.Errorf(
			"function inventory contract failed: partial V2-033 post-cutover inventory count %d",
			postCutoverFunctionCount,
		)
	}
	if observed != want {
		return fmt.Errorf("function inventory contract failed: got %s want %s", observed, want)
	}
	return nil
}

func isV2033PostCutoverOwnerFunctionName(identity string) bool {
	identityName, _, found := strings.Cut(identity, "(")
	if !found {
		return false
	}
	for _, signature := range v2033PostCutoverOwnerFunctionSignatures {
		name, _, _ := strings.Cut(signature, "(")
		if identityName == "public."+name {
			return true
		}
	}
	return false
}

func isV2033ClosedVersionedFunctionFamily(identity string) bool {
	identityName, _, found := strings.Cut(identity, "(")
	if !found {
		return false
	}
	for _, family := range v2033ClosedVersionedFunctionFamilies {
		version, matched := strings.CutPrefix(identityName, "public."+family+"_v")
		if matched && version != "" && strings.Trim(version, "0123456789") == "" {
			return true
		}
	}
	return false
}

func isV2033CutoverFunctionName(identity string) bool {
	identityName, _, found := strings.Cut(identity, "(")
	if !found {
		return false
	}
	for _, signature := range v2033CutoverFunctionSignatures {
		name, _, _ := strings.Cut(signature, "(")
		if identityName == "public."+name {
			return true
		}
	}
	return false
}

func normalizeV2033FunctionOwner(v2033Cutover bool, owner, acl, applicationRole string) (string, string) {
	if owner == applicationRole || (owner == ownerRole && v2033Cutover) {
		owner = "$application"
		acl = strings.ReplaceAll(acl, applicationRole, "$application")
		acl = strings.ReplaceAll(acl, ownerRole, "$application")
	}
	return owner, acl
}

func hashFunctionInventory(functions []functionInventoryState, applicationRole string) string {
	hash := sha256.New()
	for _, function := range functions {
		if function.Owner == ownerRole && !function.V2033Cutover && !isV2033CutoverFunctionName(function.Identity) {
			continue
		}
		owner, acl := normalizeV2033FunctionOwner(
			function.V2033Cutover,
			function.Owner,
			function.ACL,
			applicationRole,
		)
		_, _ = fmt.Fprintf(hash, "%s\x1f%s\x1f%t\x1f%s\x1f%s\x1f%s\x1f%s\x1e", function.Identity, owner, function.SecurityDefiner, function.Kind, function.Definition, function.Configuration, acl)
	}
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func loadDatabaseACL(ctx context.Context, database catalogQuerier) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_database AS target
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(target.datacl, pg_catalog.acldefault('d', target.datdba))) AS acl
		WHERE target.datname = pg_catalog.current_database() AND acl.grantee <> target.datdba
		ORDER BY 1, 2, 3
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect database ACL: %w", err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadSchemaACL(ctx context.Context, database catalogQuerier) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_namespace AS namespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(namespace.nspacl, pg_catalog.acldefault('n', namespace.nspowner))) AS acl
		WHERE namespace.nspname = 'public' AND acl.grantee <> namespace.nspowner
		ORDER BY 1, 2, 3
	`)
	if err != nil {
		return nil, fmt.Errorf("inspect public schema ACL: %w", err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadRelationACL(ctx context.Context, database catalogQuerier, relation string) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault('r', class.relowner))) AS acl
		WHERE namespace.nspname = 'public' AND class.relname = $1 AND class.relkind IN ('r', 'p') AND acl.grantee <> class.relowner
		ORDER BY 1, 2, 3
	`, relation)
	if err != nil {
		return nil, fmt.Errorf("inspect %s ACL: %w", relation, err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func loadColumnACL(ctx context.Context, database catalogQuerier, relation string) ([]columnACLState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT attribute.attname,
			CASE WHEN acl.grantee = 0 THEN 'PUBLIC' ELSE pg_catalog.pg_get_userbyid(acl.grantee) END,
			acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_attribute AS attribute
		JOIN pg_catalog.pg_class AS class ON class.oid = attribute.attrelid
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(attribute.attacl) AS acl
		WHERE namespace.nspname = 'public'
			AND class.relname = $1
			AND class.relkind IN ('r', 'p')
			AND attribute.attnum > 0
			AND NOT attribute.attisdropped
			AND acl.grantee <> class.relowner
		ORDER BY 1, 2, 3, 4
	`, relation)
	if err != nil {
		return nil, fmt.Errorf("inspect %s column ACL: %w", relation, err)
	}
	defer rows.Close()
	var result []columnACLState
	for rows.Next() {
		var value columnACLState
		if err := rows.Scan(&value.Column, &value.Grantee, &value.Privilege, &value.Grantable); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func loadGranteeRelationACL(ctx context.Context, database catalogQuerier, relation, grantee string) ([]aclState, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT pg_catalog.pg_get_userbyid(acl.grantee), acl.privilege_type, acl.is_grantable
		FROM pg_catalog.pg_class AS class
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = class.relnamespace
		CROSS JOIN LATERAL pg_catalog.aclexplode(COALESCE(class.relacl, pg_catalog.acldefault('r', class.relowner))) AS acl
		WHERE namespace.nspname = 'public' AND class.relname = $1 AND class.relkind IN ('r', 'p')
			AND acl.grantee = (SELECT oid FROM pg_catalog.pg_roles WHERE rolname = $2)
		ORDER BY 1, 2, 3
	`, relation, grantee)
	if err != nil {
		return nil, fmt.Errorf("inspect %s grantee ACL: %w", relation, err)
	}
	defer rows.Close()
	return scanACL(rows)
}

func scanACL(rows *sql.Rows) ([]aclState, error) {
	var values []aclState
	for rows.Next() {
		var value aclState
		if err := rows.Scan(&value.Grantee, &value.Privilege, &value.Grantable); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func loadFunctionInventory(ctx context.Context, database catalogQuerier, applicationRole string) ([]functionState, string, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT namespace.nspname,
			pg_catalog.format('%I.%I(%s)', namespace.nspname, procedure.proname, pg_catalog.pg_get_function_identity_arguments(procedure.oid)),
			owner.rolname, owner.rolbypassrls,
			procedure.oid IN (
				SELECT pg_catalog.to_regprocedure('public.' || signature)
				FROM pg_catalog.unnest($1::text[]) AS signature
			),
			procedure.prosecdef, procedure.prokind,
			pg_catalog.pg_get_functiondef(procedure.oid), COALESCE(procedure.proconfig::text, ''), COALESCE(procedure.proacl::text, '')
		FROM pg_catalog.pg_proc AS procedure
		JOIN pg_catalog.pg_namespace AS namespace ON namespace.oid = procedure.pronamespace
		JOIN pg_catalog.pg_roles AS owner ON owner.oid = procedure.proowner
		WHERE procedure.prokind IN ('f', 'p')
			AND namespace.nspname <> 'pg_catalog'
			AND namespace.nspname <> 'information_schema'
			AND namespace.nspname !~ '^pg_toast'
			AND namespace.nspname !~ '^pg_temp_'
		ORDER BY 2
	`, v2033CutoverFunctionSignatures)
	if err != nil {
		return nil, "", fmt.Errorf("inspect function inventory: %w", err)
	}
	defer rows.Close()
	hash := sha256.New()
	var securityDefiners []functionState
	for rows.Next() {
		var namespace, identity, owner, kind, definition, configuration, acl string
		var ownerBypass, v2033Cutover, securityDefiner bool
		if err := rows.Scan(&namespace, &identity, &owner, &ownerBypass, &v2033Cutover, &securityDefiner, &kind, &definition, &configuration, &acl); err != nil {
			return nil, "", err
		}
		if securityDefiner {
			securityDefiners = append(securityDefiners, functionState{Identity: identity, Owner: owner, OwnerBypassRLS: ownerBypass})
		}
		if owner == ownerRole && !v2033Cutover && !isV2033CutoverFunctionName(identity) {
			continue
		}
		normalizedOwner, normalizedACL := normalizeV2033FunctionOwner(
			v2033Cutover,
			owner,
			acl,
			applicationRole,
		)
		acl = normalizedACL
		_, _ = fmt.Fprintf(hash, "%s\x1f%s\x1f%t\x1f%s\x1f%s\x1f%s\x1f%s\x1e", identity, normalizedOwner, securityDefiner, kind, definition, configuration, acl)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}
	return securityDefiners, fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func sameMemberships(got, want []membershipState) bool {
	key := func(value membershipState) string {
		return fmt.Sprintf("%s\x00%s\x00%t\x00%t\x00%t", value.Role, value.Member, value.Admin, value.Inherit, value.Set)
	}
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func validateRole(got roleState, want roleState) error {
	got.Settings = slices.Clone(got.Settings)
	slices.Sort(got.Settings)
	if got.Name != want.Name || got.CanLogin != want.CanLogin || got.Superuser != want.Superuser || got.BypassRLS != want.BypassRLS ||
		got.CreateDB != want.CreateDB || got.CreateRole != want.CreateRole || got.Replication != want.Replication || got.Inherit != want.Inherit || len(got.Settings) != 0 {
		return errors.New("attributes or settings drifted")
	}
	return nil
}

func sameACL(got, want []aclState) bool {
	key := func(value aclState) string {
		return fmt.Sprintf("%s\x00%s\x00%t", value.Grantee, value.Privilege, value.Grantable)
	}
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func sameColumnACL(got, want []columnACLState) bool {
	key := func(value columnACLState) string {
		return fmt.Sprintf("%s\x00%s\x00%s\x00%t", value.Column, value.Grantee, value.Privilege, value.Grantable)
	}
	gotKeys := make([]string, len(got))
	wantKeys := make([]string, len(want))
	for index := range got {
		gotKeys[index] = key(got[index])
	}
	for index := range want {
		wantKeys[index] = key(want[index])
	}
	slices.Sort(gotKeys)
	slices.Sort(wantKeys)
	return slices.Equal(gotKeys, wantKeys)
}

func validateDatabaseURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" || parsed.User == nil || parsed.Host == "" || strings.Trim(parsed.Path, "/") == "" {
		return ErrConfiguration
	}
	allowed := map[string]bool{
		"application_name": true, "channel_binding": true, "connect_timeout": true,
		"sslcert": true, "sslcrl": true, "sslcrldir": true, "sslkey": true, "sslmode": true, "sslrootcert": true,
		"target_session_attrs": true,
	}
	for key, values := range parsed.Query() {
		if !allowed[key] || len(values) != 1 {
			return ErrConfiguration
		}
	}
	return nil
}

type evidenceRecord struct {
	SchemaVersion              string  `json:"schema_version"`
	CandidateSHA               string  `json:"candidate_sha"`
	ReleaseID                  string  `json:"release_id"`
	CommandKind                string  `json:"command_kind"`
	StartedAt                  string  `json:"started_at"`
	EndedAt                    string  `json:"ended_at"`
	DurationMS                 int64   `json:"duration_ms"`
	PriorGooseVersion          *int64  `json:"prior_goose_version"`
	FinalGooseVersion          *int64  `json:"final_goose_version"`
	EndpointSHA256             string  `json:"endpoint_sha256"`
	RoleContract               string  `json:"role_contract"`
	ConnectionBoundaryContract string  `json:"connection_boundary_contract"`
	OwnerACLContract           string  `json:"owner_acl_contract"`
	SecurityDefinerContract    string  `json:"security_definer_contract"`
	ExitCode                   int     `json:"exit_code"`
	ErrorClass                 *string `json:"error_class"`
}

func writeEvidence(path string, evidence evidenceRecord) error {
	createAttempt := evidence.CommandKind == "authority_cutover"
	attemptDirectory, err := prepareEvidenceTarget(path, evidence.ReleaseID, evidence.CommandKind, createAttempt)
	if err != nil {
		return err
	}
	if err := validateEvidenceRecord(evidence); err != nil {
		return ErrConfiguration
	}
	releaseLock, err := acquireEvidenceAttemptLock(attemptDirectory)
	if err != nil {
		return err
	}
	defer releaseLock()
	if evidence.CommandKind == "migration_up" {
		if err := validateAuthorityEvidence(filepath.Join(attemptDirectory, "authority.json"), evidence); err != nil {
			return err
		}
	}
	if existingData, err := os.ReadFile(path); err == nil { // #nosec G304 -- prepareEvidenceTarget validated the canonical private evidence path and fixed artifact name.
		var existing evidenceRecord
		var exact map[string]json.RawMessage
		if json.Unmarshal(existingData, &existing) != nil || json.Unmarshal(existingData, &exact) != nil || !isExactEvidenceSchema(exact) ||
			validateEvidenceRecord(existing) != nil || !sameEvidenceIdentity(existing, evidence) {
			return errors.New("refuse to replace unrelated evidence")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	directory := attemptDirectory
	temporary, err := os.CreateTemp(directory, ".migration-evidence-*.tmp")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		_ = temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	return syncEvidenceDirectory(directory)
}

func prepareEvidenceTarget(path, releaseID, commandKind string, createAttempt bool) (string, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || !releaseIDPattern.MatchString(releaseID) {
		return "", ErrConfiguration
	}
	wantArtifact := map[string]string{"authority_cutover": "authority.json", "migration_up": "migration.json"}[commandKind]
	if wantArtifact == "" || filepath.Base(path) != wantArtifact {
		return "", ErrConfiguration
	}
	attemptDirectory := filepath.Dir(path)
	if filepath.Base(attemptDirectory) != releaseID || filepath.Base(filepath.Dir(attemptDirectory)) != "implementation" {
		return "", ErrConfiguration
	}
	implementationDirectory := filepath.Dir(attemptDirectory)
	implementationInfo, err := os.Lstat(implementationDirectory)
	if err != nil || implementationInfo.Mode()&os.ModeSymlink != 0 || !implementationInfo.IsDir() {
		return "", ErrConfiguration
	}
	attemptInfo, err := os.Lstat(attemptDirectory)
	if errors.Is(err, os.ErrNotExist) && createAttempt {
		if err := os.Mkdir(attemptDirectory, 0o700); err != nil {
			return "", err
		}
		attemptInfo, err = os.Lstat(attemptDirectory)
	}
	if err != nil || attemptInfo.Mode()&os.ModeSymlink != 0 || !attemptInfo.IsDir() || !validateEvidenceAttemptPermissions(attemptInfo.Mode()) {
		return "", ErrConfiguration
	}
	return attemptDirectory, nil
}

func validateAuthorityEvidence(path string, migration evidenceRecord) error {
	return validateAuthorityArtifact(path, migration.CandidateSHA, migration.ReleaseID)
}

func validateMigrationEvidencePrerequisite(path, candidateSHA, releaseID string) error {
	attemptDirectory, err := prepareEvidenceTarget(path, releaseID, "migration_up", false)
	if err != nil {
		return err
	}
	return validateAuthorityArtifact(filepath.Join(attemptDirectory, "authority.json"), candidateSHA, releaseID)
}

func validateAuthorityArtifact(path, candidateSHA, releaseID string) error {
	data, err := os.ReadFile(path) // #nosec G304 -- callers derive the fixed authority artifact name from a validated private attempt directory.
	if err != nil {
		return err
	}
	var authority evidenceRecord
	var exact map[string]json.RawMessage
	if json.Unmarshal(data, &authority) != nil || json.Unmarshal(data, &exact) != nil || !isExactEvidenceSchema(exact) || validateEvidenceRecord(authority) != nil {
		return ErrConfiguration
	}
	identity := evidenceRecord{
		SchemaVersion: "v2-004.migration-authority.v1", CandidateSHA: candidateSHA, ReleaseID: releaseID,
		CommandKind: "authority_cutover", EndpointSHA256: authority.EndpointSHA256,
	}
	if authority.ExitCode != 0 || authority.ErrorClass != nil || len(authority.EndpointSHA256) != 64 || !sameEvidenceIdentity(authority, identity) {
		return ErrConfiguration
	}
	return nil
}

func validateEvidenceRecord(evidence evidenceRecord) error {
	wantCommand, knownSchema := map[string]string{
		"v2-004.migration-authority.v1": "authority_cutover",
		"v2-004.migration-run.v1":       "migration_up",
	}[evidence.SchemaVersion]
	if !knownSchema || wantCommand != evidence.CommandKind || !hex40Pattern.MatchString(evidence.CandidateSHA) ||
		!hex64Pattern.MatchString(evidence.EndpointSHA256) || !releaseIDPattern.MatchString(evidence.ReleaseID) {
		return ErrConfiguration
	}
	started, err := time.Parse(time.RFC3339Nano, evidence.StartedAt)
	if err != nil || !strings.HasSuffix(evidence.StartedAt, "Z") {
		return ErrConfiguration
	}
	ended, err := time.Parse(time.RFC3339Nano, evidence.EndedAt)
	if err != nil || !strings.HasSuffix(evidence.EndedAt, "Z") || ended.Before(started) || evidence.DurationMS < 0 {
		return ErrConfiguration
	}
	if evidence.DurationMS != ended.Sub(started).Milliseconds() {
		return ErrConfiguration
	}
	_, startedOffset := started.Zone()
	_, endedOffset := ended.Zone()
	if startedOffset != 0 || endedOffset != 0 {
		return ErrConfiguration
	}
	if evidence.PriorGooseVersion != nil && *evidence.PriorGooseVersion < 0 || evidence.FinalGooseVersion != nil && *evidence.FinalGooseVersion < 0 {
		return ErrConfiguration
	}
	if evidence.PriorGooseVersion != nil && evidence.FinalGooseVersion != nil && *evidence.FinalGooseVersion < *evidence.PriorGooseVersion {
		return ErrConfiguration
	}
	for _, contract := range []string{evidence.RoleContract, evidence.ConnectionBoundaryContract, evidence.OwnerACLContract, evidence.SecurityDefinerContract} {
		if contract != "passed" && contract != "failed" {
			return ErrConfiguration
		}
	}
	if evidence.SchemaVersion == "v2-004.migration-authority.v1" && evidence.ConnectionBoundaryContract != "failed" {
		return ErrConfiguration
	}
	if evidence.ExitCode != 0 && evidence.ExitCode != 1 {
		return ErrConfiguration
	}
	if evidence.ExitCode == 0 {
		if evidence.ErrorClass != nil || evidence.PriorGooseVersion == nil || evidence.FinalGooseVersion == nil || evidence.RoleContract != "passed" || evidence.OwnerACLContract != "passed" || evidence.SecurityDefinerContract != "passed" ||
			(evidence.SchemaVersion != "v2-004.migration-authority.v1" && evidence.ConnectionBoundaryContract != "passed") {
			return ErrConfiguration
		}
	} else if evidence.ErrorClass == nil || !allowedEvidenceErrorClass(*evidence.ErrorClass) {
		return ErrConfiguration
	}
	return nil
}

func allowedEvidenceErrorClass(value string) bool {
	switch value {
	case "preflight_failed", "connection_boundary_failed", "database_failed", "postflight_failed", "committed_evidence_pending", "migration_committed_evidence_pending":
		return true
	default:
		return false
	}
}

func sameEvidenceIdentity(left, right evidenceRecord) bool {
	return left.SchemaVersion == right.SchemaVersion && left.CandidateSHA == right.CandidateSHA &&
		left.ReleaseID == right.ReleaseID && left.CommandKind == right.CommandKind &&
		left.EndpointSHA256 == right.EndpointSHA256
}

func isExactEvidenceSchema(fields map[string]json.RawMessage) bool {
	want := []string{
		"schema_version", "candidate_sha", "release_id", "command_kind", "started_at", "ended_at", "duration_ms",
		"prior_goose_version", "final_goose_version", "endpoint_sha256", "role_contract", "connection_boundary_contract",
		"owner_acl_contract", "security_definer_contract", "exit_code", "error_class",
	}
	if len(fields) != len(want) {
		return false
	}
	for _, field := range want {
		if _, ok := fields[field]; !ok {
			return false
		}
	}
	return true
}
