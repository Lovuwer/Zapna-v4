package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/actorref"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/buildinfo"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/catalogimport"
	"github.com/zapna/core/internal/commercialconfig"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/fulfilmentwindows"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/jobs"
	"github.com/zapna/core/internal/mapping"
	"github.com/zapna/core/internal/orderroot"
	"github.com/zapna/core/internal/owneronboarding"
	"github.com/zapna/core/internal/ratelimit"
	"github.com/zapna/core/internal/serviceability"
	"github.com/zapna/core/internal/sourcetruth"
	"github.com/zapna/core/internal/tenantscope"
	"github.com/zapna/core/internal/transporttls"
	"github.com/zapna/core/internal/uploads"
)

type envLookup func(string) (string, bool)

const (
	operatorStepUpModeTOTP          = "totp"
	operatorStepUpModeRecentSession = "recent_session"
	catalogApprovalModeTwoPerson    = "two_person"
	catalogApprovalModeOwner        = "owner"
	pilotRecentSessionMaxAge        = 15 * time.Minute
)

type runtimeConfig struct {
	EmitOpenAPI                            string
	Addr                                   string
	PublicAddr                             string
	InternalAddr                           string
	InternalTLSCertFile                    string
	InternalTLSKeyFile                     string
	InternalTLSClientCAFile                string
	InternalTLSRequiredServerDNS           string
	InternalTLSRequiredClientSAN           string
	Environment                            string
	Listener                               string
	Readiness                              api.ReadinessChecker
	GoogleMapsAPIKey                       string
	GoogleMapsTimeout                      time.Duration
	MobileKillSwitch                       mobileKillSwitchConfig
	ReadHeaderTimeout                      time.Duration
	ReadTimeout                            time.Duration
	WriteTimeout                           time.Duration
	IdleTimeout                            time.Duration
	ShutdownTimeout                        time.Duration
	RegistryDatabaseURL                    string
	ParserRawDatabaseURL                   string
	ParseSampleTokenHash                   string
	ParseSampleActorID                     string
	ParseSampleTenantID                    string
	ParseSampleStoreID                     string
	ParseSampleOutletID                    string
	ParseHandoffTokenHash                  string
	ParseHandoffActorID                    string
	ParseHandoffTenantID                   string
	ParseHandoffStoreID                    string
	ParseHandoffOutletID                   string
	AdminBearerTokenSHA256                 string
	AdminCapabilities                      []string
	AdminContextHMACSecret                 string
	SourceTruthGuardrailTokenHash          string
	SourceTruthGuardrailStoreID            string
	SourceTruthGuardrailOutletID           string
	SourceTruthDiagnosticsTokenHash        string
	SourceTruthDiagnosticsActorID          string
	SourceTruthDiagnosticsStoreID          string
	SourceTruthDiagnosticsOutletID         string
	SourceTruthDiagnosticsCaseID           string
	SourceTruthGuardrailChecksEnabled      bool
	SourceTruthImportEmergencyPause        bool
	SourceTruthDiagnosticsEnabled          bool
	CatalogPublishedReadsEnabled           bool
	CatalogReadTokenHash                   string
	CatalogReadActorID                     string
	CatalogReadTenantID                    string
	CatalogReadActorType                   string
	CatalogReadCursorSecret                string
	CatalogPublishApplyEnabled             bool
	CatalogPublishTokenHash                string
	CatalogPublishActorID                  string
	CatalogPublishTenantID                 string
	CatalogPublishStoreID                  string
	CatalogPublishOutletID                 string
	CatalogOperatorVisibilityEnabled       bool
	CatalogOrderingEnabled                 bool
	CatalogEmergencyPauseNewOrders         bool
	OperatorImportRuntimeEnabled           bool
	OperatorImportMappingCursorSecret      string
	OperatorImportMappingProvider          string
	OperatorImportMappingModel             string
	OperatorImportMappingAllowedModels     []string
	OperatorImportMappingAPIKey            string
	OperatorImportMappingTimeout           time.Duration
	OperatorImportMappingInternalTokenHash string
	OperatorImportMappingInternalActorID   string
	OperatorImportMappingInternalTenantID  string
	OperatorImportMappingInternalStoreID   string
	OperatorImportMappingInternalOutletID  string
	OperatorImportCatalogCreateEnabled     bool
	OperatorImportCatalogValidateEnabled   bool
	OperatorImportCatalogApproveEnabled    bool
	OperatorImportCatalogApplyEnabled      bool
	OperatorImportCatalogEmergencyPaused   bool
	CatalogSnapshotTokenHash               string
	CatalogSnapshotActorID                 string
	CatalogSnapshotTenantID                string
	CatalogSnapshotStoreID                 string
	CatalogSnapshotOutletID                string
	IdempotencyStore                       idempotency.Store
	AuditWriter                            audit.Writer
	CompatibilityTelemetryBackend          string
	CompatibilityTelemetry                 apiversioning.CompatibilityTelemetrySink
	EASRolloutMetrics                      jobs.EASRolloutMetricsReader
	StepUpJWKSProvider                     authstepup.StepUpJWKSProvider
	StepUpTokenIssuer                      string
	StepUpSigningKey                       authstepup.StepUpSigningKey
	StepUpSigningKeyConfigured             bool
	OperatorStepUpMode                     string
	CatalogApprovalMode                    string
	AuthReferenceHMACSecret                string
	OwnerSignupEnabled                     bool
	AuthOTPDemoEnabled                     bool
	AuthOTPDemoCode                        string
	AuthOTPDemoPhoneE164s                  []string
	MSG91OTPBaseURL                        string
	MSG91OTPAuthKey                        string
	MSG91OTPWidgetID                       string
	OwnerSignupKratosSchemaID              string
	OwnerSignupKratosPhoneTrait            string
	KratosPublicURL                        string
	KratosAdminURL                         string
	KratosAdminBearerToken                 string
	KratosTLSCAFile                        string
	UploadS3Region                         string
	UploadS3Bucket                         string
	UploadS3KMSKeyID                       string
	UploadS3RawPrefix                      string
	UploadS3VariantPrefix                  string
	UploadS3Endpoint                       string
	UploadS3AddressingStyle                uploads.S3AddressingStyle
	UploadS3TLSCAFile                      string
	UploadS3ProviderConfigRequested        bool
	UploadPublicBaseURL                    string
	UploadStorageRefKeyringFile            string
	UploadSyntheticRuntime                 bool
	UploadStorageRefPrimaryID              string
	UploadStorageRefPrimaryKeyBase64       string
	UploadStorageRefDecryptKeysJSON        string
	UploadFinalizerActorID                 string
	UploadClamdNetwork                     string
	UploadClamdAddress                     string
	UploadClamdDialTimeout                 time.Duration
	UploadClamdScanTimeout                 time.Duration
	UploadClamdMaximumStreamBytes          int64
	UploadClamdMaxScanSizeBytes            int64
	UploadClamdMaxFileSizeBytes            int64
	UploadClamdMaxRecursion                int
	UploadClamdMaxFiles                    int
	UploadClamdAlertExceedsMax             bool
	UploadWorkerPollInterval               time.Duration
	UploadWorkerBatchSize                  int
	UploadWorkerConcurrency                int
	UploadReadyForParseTokenHash           string
	UploadReadyForParseActorID             string
	UploadReadyForParseTenantID            string
	UploadReadyForParseStoreID             string
	UploadReadyForParseOutletID            string
	UploadReadyImageTokenHash              string
	UploadReadyImageActorID                string
	UploadReadyImageTenantID               string
	UploadReadyImageStoreID                string
	UploadReadyImageOutletID               string
	UploadVariantOriginTokenHash           string
	UploadVariantOriginActorID             string
	UploadVariantOriginTenantID            string
	UploadVariantOriginStoreID             string
	UploadVariantOriginOutletID            string
	UploadVariantOriginSpoolDirectory      string
}

type mobileKillSwitchConfig struct {
	BlockAll  bool
	Apps      map[string]struct{}
	Platforms map[string]struct{}
	Channels  map[string]struct{}
	Routes    map[string]struct{}
}

type readinessDependencyConfig struct {
	Name string
	Env  string
}

type configuredReadinessChecker struct {
	environment string
	lookup      envLookup
}

type runtimeDependencyReadinessChecker struct {
	base     api.ReadinessChecker
	failures map[string]string
}

var requiredReadinessDependencies = []readinessDependencyConfig{
	{Name: api.DependencyPostgres, Env: "ZAPNA_CORE_READINESS_POSTGRES"},
	{Name: api.DependencyRedis, Env: "ZAPNA_CORE_READINESS_REDIS_RATE_LIMITER"},
	{Name: api.DependencyMigration, Env: "ZAPNA_CORE_READINESS_MIGRATION_VERSION"},
	{Name: api.DependencyAuditSink, Env: "ZAPNA_CORE_READINESS_AUDIT_SINK"},
	{Name: api.DependencyWorker, Env: "ZAPNA_CORE_READINESS_WORKER"},
	{Name: api.DependencyAuthOTPProofProvider, Env: "ZAPNA_CORE_READINESS_AUTH_OTP_PROOF_PROVIDER"},
	{Name: api.DependencyAuthOTPAccountResolver, Env: "ZAPNA_CORE_READINESS_AUTH_OTP_ACCOUNT_RESOLVER"},
	{Name: api.DependencyAuthOTPDecisionStore, Env: "ZAPNA_CORE_READINESS_AUTH_OTP_DECISION_STORE"},
	{Name: api.DependencyAuthSessionService, Env: "ZAPNA_CORE_READINESS_AUTH_SESSION_SERVICE"},
	{Name: api.DependencyAuthKratosPublic, Env: "ZAPNA_CORE_READINESS_AUTH_KRATOS_PUBLIC"},
	{Name: api.DependencyAuthKratosAdmin, Env: "ZAPNA_CORE_READINESS_AUTH_KRATOS_ADMIN"},
	{Name: api.DependencyAuthReferenceHasher, Env: "ZAPNA_CORE_READINESS_AUTH_REFERENCE_HASHER"},
	{Name: api.DependencyAuthStepUpTokenIssuer, Env: "ZAPNA_CORE_READINESS_AUTH_STEP_UP_TOKEN_ISSUER"},
	{Name: api.DependencyAuthStepUpJWKS, Env: "ZAPNA_CORE_READINESS_AUTH_STEP_UP_JWKS"},
	{Name: api.DependencyAuthStepUpSigningKey, Env: "ZAPNA_CORE_READINESS_AUTH_STEP_UP_SIGNING_KEY"},
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.LookupEnv); err != nil {
		log.Fatalf("core: %v", err)
	}
}

func run(ctx context.Context, args []string, lookup envLookup) error {
	config, err := loadRuntimeConfig(args, lookup)
	if err != nil {
		return err
	}
	info := buildinfo.Default()
	if config.EmitOpenAPI != "" {
		if err := api.WriteOpenAPIFile(config.EmitOpenAPI, info); err != nil {
			return fmt.Errorf("emit OpenAPI: %w", err)
		}
		return nil
	}
	cleanupCompatibilityTelemetry, err := configureCompatibilityTelemetry(ctx, &config)
	if err != nil {
		return err
	}
	defer cleanupCompatibilityTelemetry()
	if err := ensureCompatibilityTelemetryAvailable(config); err != nil {
		return err
	}

	log.Printf("starting %s %s on public=%s internal=%s (%s)", info.Service, info.Version, config.PublicAddr, config.InternalAddr, config.Environment)
	if err := reconcileRouteRegistry(ctx, config, info); err != nil {
		return err
	}
	internalTLS, err := transporttls.NewServerTLSConfig(transporttls.ServerConfig{
		CertificateFile: config.InternalTLSCertFile, PrivateKeyFile: config.InternalTLSKeyFile,
		ClientCAFile: config.InternalTLSClientCAFile, RequiredServerDNSName: config.InternalTLSRequiredServerDNS,
		RequiredClientDNSName: config.InternalTLSRequiredClientSAN,
	})
	if err != nil {
		return errors.New("private listener TLS configuration unavailable")
	}
	sessionService := newProductionSessionService(config)
	if config.OwnerSignupEnabled && sessionService == nil {
		return errors.New("V2-026 OTP login session runtime unavailable")
	}
	uploadRuntime, err := buildProductionUploadRuntime(config, sessionService)
	if err != nil {
		return err
	}
	operatorRuntime, err := buildOperatorImportRuntime(config, uploadRuntime.pool, sessionService)
	if err != nil {
		uploadRuntime.Close()
		return err
	}
	if operatorRuntime != nil && operatorRuntime.pool != uploadRuntime.pool {
		uploadRuntime.operatorPool = operatorRuntime.pool
	}
	if config.OwnerSignupEnabled &&
		uploadRuntime.pool == nil &&
		(operatorRuntime == nil || operatorRuntime.pool == nil) {
		ownerPool, poolErr := pgxpool.New(ctx, config.RegistryDatabaseURL)
		if poolErr != nil {
			uploadRuntime.Close()
			return errors.New("owner signup database runtime unavailable")
		}
		uploadRuntime.operatorPool = ownerPool
	}
	if uploadRuntime.pool != nil {
		if err := uploadRuntime.ConfigureParseRun(ctx, info.Version); err != nil {
			uploadRuntime.Close()
			return err
		}
	}
	stopParseRunWorker, err := uploadRuntime.StartParseRunWorker(ctx)
	if err != nil {
		uploadRuntime.Close()
		return err
	}
	closeUploadRuntime := closeParseRunBeforeSharedDependencies(stopParseRunWorker, uploadRuntime.Close)
	publicConfig := listenerRuntimeConfig(config, api.ListenerPublic, config.PublicAddr)
	internalConfig := listenerRuntimeConfig(config, api.ListenerInternal, config.InternalAddr)
	sharedHTTPOptions := productionHTTPOptionsWithRuntime(config, info, uploadRuntime, sessionService, operatorRuntime, nil)
	publicHTTPOptions := sharedHTTPOptions
	publicHTTPOptions.Listener = api.ListenerPublic
	internalHTTPOptions := sharedHTTPOptions
	internalHTTPOptions.Listener = api.ListenerInternal
	publicServer := newConfiguredHTTPServer(publicConfig, httpserver.NewWithOptions(info, publicHTTPOptions))
	internalServer := newConfiguredHTTPServer(internalConfig, httpserver.NewWithOptions(info, internalHTTPOptions))
	stopMappingWorker := func() error { return nil }
	closeAllRuntime := func() {
		if stopMappingWorker != nil {
			if err := stopMappingWorker(); err != nil {
				log.Printf("operator import mapping worker shutdown incomplete: %v", err)
				return
			}
		}
		closeUploadRuntime()
	}
	return serveCoordinated(
		ctx, publicServer, internalServer, internalTLS, config.ShutdownTimeout, net.Listen,
		func(workerCtx context.Context) (func(), error) {
			var err error
			stopMappingWorker, err = operatorRuntime.StartMappingProviderWorker(workerCtx)
			if err != nil {
				return nil, err
			}
			stopJobs := startV2050BackgroundJobs(workerCtx, config, info)
			stopUploadWorker := uploadRuntime.StartWorker(workerCtx)
			return func() {
				stopUploadWorker()
				stopJobs()
				if stopMappingWorker != nil {
					if err := stopMappingWorker(); err != nil {
						log.Printf("operator import mapping worker shutdown incomplete: %v", err)
					}
				}
			}, nil
		},
		closeAllRuntime,
	)
}

func listenerRuntimeConfig(config runtimeConfig, listener string, address string) runtimeConfig {
	config.Listener = listener
	config.Addr = address
	return config
}

func loadRuntimeConfig(args []string, lookup envLookup) (runtimeConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	var err error
	lookup, err = resolveRuntimeFileSecrets(lookup)
	if err != nil {
		return runtimeConfig{}, err
	}
	uploadSyntheticRuntime, err := uploadSyntheticRuntimeFromEnv(lookup)
	if err != nil {
		return runtimeConfig{}, err
	}
	config := runtimeConfig{
		Addr:                                   stringFromEnv(lookup, "ZAPNA_CORE_ADDR", ":8080"),
		PublicAddr:                             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_PUBLIC_LISTEN_ADDR", ":8080")),
		InternalAddr:                           strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_LISTEN_ADDR", ":8443")),
		InternalTLSCertFile:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_TLS_CERT_FILE", "")),
		InternalTLSKeyFile:                     strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_TLS_KEY_FILE", "")),
		InternalTLSClientCAFile:                strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_TLS_CLIENT_CA_FILE", "")),
		InternalTLSRequiredServerDNS:           strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_TLS_REQUIRED_SERVER_DNS_NAME", "")),
		InternalTLSRequiredClientSAN:           strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_INTERNAL_TLS_REQUIRED_CLIENT_SAN", "")),
		Environment:                            stringFromEnv(lookup, "ZAPNA_CORE_ENVIRONMENT", api.EnvironmentLocal),
		Listener:                               stringFromEnv(lookup, "ZAPNA_CORE_LISTENER", api.ListenerPublic),
		GoogleMapsAPIKey:                       strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_GOOGLE_MAPS_API_KEY", "")), // #nosec G101 -- secret value comes from runtime environment.
		GoogleMapsTimeout:                      durationFromEnv(lookup, "ZAPNA_CORE_GOOGLE_MAPS_TIMEOUT", 5*time.Second),
		ReadHeaderTimeout:                      durationFromEnv(lookup, "ZAPNA_CORE_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:                            durationFromEnv(lookup, "ZAPNA_CORE_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:                           durationFromEnv(lookup, "ZAPNA_CORE_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:                            durationFromEnv(lookup, "ZAPNA_CORE_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:                        durationFromEnv(lookup, "ZAPNA_CORE_SHUTDOWN_TIMEOUT", 10*time.Second),
		RegistryDatabaseURL:                    stringFromEnv(lookup, "ZAPNA_CORE_ROUTE_REGISTRY_DATABASE_URL", stringFromEnv(lookup, "ZAPNA_DATABASE_URL", "")),
		ParserRawDatabaseURL:                   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL", "")),                            // #nosec G101 -- environment variable name, not secret material.
		ParseSampleTokenHash:                   strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		ParseSampleActorID:                     strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_ACTOR_ID", "")),
		ParseSampleTenantID:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_TENANT_ID", "")),
		ParseSampleStoreID:                     strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_STORE_ID", "")),
		ParseSampleOutletID:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_MAPPING_SAMPLE_OUTLET_ID", "")),
		ParseHandoffTokenHash:                  strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		ParseHandoffActorID:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_ACTOR_ID", "")),
		ParseHandoffTenantID:                   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_TENANT_ID", "")),
		ParseHandoffStoreID:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_STORE_ID", "")),
		ParseHandoffOutletID:                   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_IMPORT_PARSER_PUBLISH_HANDOFF_OUTLET_ID", "")),
		AdminBearerTokenSHA256:                 strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_ADMIN_BEARER_TOKEN_SHA256", ""))),
		AdminCapabilities:                      setValuesFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_ADMIN_CAPABILITIES", "")),
		AdminContextHMACSecret:                 stringFromEnv(lookup, "ZAPNA_CORE_ADMIN_CONTEXT_HMAC_SECRET", ""),
		SourceTruthGuardrailTokenHash:          strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_SERVICE_TOKEN_SHA256", ""))),
		SourceTruthGuardrailStoreID:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_STORE_ID", "")),
		SourceTruthGuardrailOutletID:           strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_OUTLET_ID", "")),
		SourceTruthDiagnosticsTokenHash:        strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_TOKEN_SHA256", ""))),
		SourceTruthDiagnosticsActorID:          strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_ACTOR_ID", "")),
		SourceTruthDiagnosticsStoreID:          strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_STORE_ID", "")),
		SourceTruthDiagnosticsOutletID:         strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_OUTLET_ID", "")),
		SourceTruthDiagnosticsCaseID:           strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_CASE_ID", "")),
		SourceTruthGuardrailChecksEnabled:      readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_GUARDRAIL_CHECKS_ENABLED", "true")),
		SourceTruthImportEmergencyPause:        readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_IMPORT_EMERGENCY_PAUSE", "")),
		SourceTruthDiagnosticsEnabled:          readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_ENABLED", "")),
		CatalogPublishedReadsEnabled:           readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISHED_READS_ENABLED", "")),
		CatalogReadTokenHash:                   strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_READ_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		CatalogReadActorID:                     strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_READ_ACTOR_ID", "")),
		CatalogReadTenantID:                    strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_READ_TENANT_ID", "")),
		CatalogReadActorType:                   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_READ_ACTOR_TYPE", "service")),
		CatalogReadCursorSecret:                stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET", ""), // #nosec G101 -- environment variable name, not secret material.
		CatalogPublishApplyEnabled:             readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_APPLY_ENABLED", "")),
		CatalogPublishTokenHash:                strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		CatalogPublishActorID:                  strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_ACTOR_ID", "")),
		CatalogPublishTenantID:                 strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_TENANT_ID", "")),
		CatalogPublishStoreID:                  strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_STORE_ID", "")),
		CatalogPublishOutletID:                 strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_PUBLISH_OUTLET_ID", "")),
		CatalogOperatorVisibilityEnabled:       readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_OPERATOR_VISIBILITY_ENABLED", "")),
		CatalogOrderingEnabled:                 readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_ORDERING_ENABLED", "")),
		UploadS3Region:                         uploadS3StringFromEnv(lookup, uploadS3RegionEnvironment, ""),
		UploadS3Bucket:                         uploadS3StringFromEnv(lookup, uploadS3BucketEnvironment, ""),
		UploadS3KMSKeyID:                       uploadS3StringFromEnv(lookup, uploadS3KMSKeyIDEnvironment, ""),
		UploadS3RawPrefix:                      uploadS3StringFromEnv(lookup, uploadS3RawPrefixEnvironment, uploadS3RawPrefixDefault),
		UploadS3VariantPrefix:                  uploadS3StringFromEnv(lookup, uploadS3VariantPrefixEnvironment, uploadS3VariantPrefixDefault),
		UploadS3Endpoint:                       uploadS3StringFromEnv(lookup, uploadS3EndpointEnvironment, ""),
		UploadS3AddressingStyle:                uploads.S3AddressingStyle(uploadS3StringFromEnv(lookup, uploadS3AddressingStyleEnvironment, "")),
		UploadS3TLSCAFile:                      uploadS3StringFromEnv(lookup, uploadS3TLSCAFileEnvironment, ""),
		UploadPublicBaseURL:                    uploadS3StringFromEnv(lookup, uploadPublicBaseURLEnvironment, ""),
		UploadStorageRefKeyringFile:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE", "")),
		UploadSyntheticRuntime:                 uploadSyntheticRuntime,
		UploadStorageRefPrimaryID:              strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_ID", "")),
		UploadStorageRefPrimaryKeyBase64:       strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_STORAGE_REF_PRIMARY_KEY_BASE64", "")), // #nosec G101 -- secret value comes from runtime environment.
		UploadStorageRefDecryptKeysJSON:        strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_STORAGE_REF_DECRYPT_KEYS_JSON", "")),  // #nosec G101 -- secret value comes from runtime environment.
		UploadFinalizerActorID:                 strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID", "")),
		UploadClamdNetwork:                     strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_NETWORK", "tcp"))),
		UploadClamdAddress:                     strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_ADDRESS", "")),
		UploadClamdDialTimeout:                 durationFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_DIAL_TIMEOUT", 3*time.Second),
		UploadClamdScanTimeout:                 durationFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_SCAN_TIMEOUT", 60*time.Second),
		UploadClamdMaximumStreamBytes:          int64FromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_MAXIMUM_STREAM_BYTES", uploads.RequiredClamdMaxFileSizeBytes),
		UploadClamdMaxScanSizeBytes:            int64FromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_MAX_SCAN_SIZE_BYTES", uploads.RequiredClamdMaxScanSizeBytes),
		UploadClamdMaxFileSizeBytes:            int64FromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_MAX_FILE_SIZE_BYTES", uploads.RequiredClamdMaxFileSizeBytes),
		UploadClamdMaxRecursion:                intFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_MAX_RECURSION", uploads.RequiredClamdMaxRecursion),
		UploadClamdMaxFiles:                    intFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_MAX_FILES", uploads.RequiredClamdMaxFiles),
		UploadClamdAlertExceedsMax:             readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_CLAMD_ALERT_EXCEEDS_MAX", "true")),
		UploadWorkerPollInterval:               durationFromEnv(lookup, "ZAPNA_CORE_UPLOAD_WORKER_POLL_INTERVAL", 2*time.Second),
		UploadWorkerBatchSize:                  intFromEnv(lookup, "ZAPNA_CORE_UPLOAD_WORKER_BATCH_SIZE", 16),
		UploadWorkerConcurrency:                intFromEnv(lookup, "ZAPNA_CORE_UPLOAD_WORKER_CONCURRENCY", 2),
		UploadReadyForParseTokenHash:           strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		UploadReadyForParseActorID:             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_ACTOR_ID", "")),
		UploadReadyForParseTenantID:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_TENANT_ID", "")),
		UploadReadyForParseStoreID:             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_STORE_ID", "")),
		UploadReadyForParseOutletID:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_OUTLET_ID", "")),
		UploadReadyImageTokenHash:              strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_IMAGE_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		UploadReadyImageActorID:                strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_IMAGE_ACTOR_ID", "")),
		UploadReadyImageTenantID:               strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_IMAGE_TENANT_ID", "")),
		UploadReadyImageStoreID:                strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_IMAGE_STORE_ID", "")),
		UploadReadyImageOutletID:               strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_READY_IMAGE_OUTLET_ID", "")),
		UploadVariantOriginTokenHash:           strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		UploadVariantOriginActorID:             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_ACTOR_ID", "")),
		UploadVariantOriginTenantID:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_TENANT_ID", "")),
		UploadVariantOriginStoreID:             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_STORE_ID", "")),
		UploadVariantOriginOutletID:            strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_OUTLET_ID", "")),
		UploadVariantOriginSpoolDirectory:      strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SPOOL_DIRECTORY", "")),
		CatalogEmergencyPauseNewOrders:         readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_EMERGENCY_PAUSE_NEW_ORDERS", "")),
		OperatorImportRuntimeEnabled:           readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_RUNTIME_ENABLED", "")),
		OperatorImportMappingCursorSecret:      stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_CURSOR_SECRET", ""), // #nosec G101 -- environment variable name, not secret material.
		OperatorImportMappingProvider:          strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_PROVIDER", "none")),
		OperatorImportMappingModel:             strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_MODEL", "")),
		OperatorImportMappingAllowedModels:     setValuesFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_ALLOWED_MODELS", "")),
		OperatorImportMappingAPIKey:            stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY", ""), // #nosec G101 -- environment variable name, not secret material.
		OperatorImportMappingTimeout:           durationFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_TIMEOUT", 0),
		OperatorImportMappingInternalTokenHash: strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		OperatorImportMappingInternalActorID:   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_ACTOR_ID", "")),
		OperatorImportMappingInternalTenantID:  strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_TENANT_ID", "")),
		OperatorImportMappingInternalStoreID:   strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_STORE_ID", "")),
		OperatorImportMappingInternalOutletID:  strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_OUTLET_ID", "")),
		OperatorImportCatalogCreateEnabled:     readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_IMPORT_CREATE_ENABLED", "")),
		OperatorImportCatalogValidateEnabled:   readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_IMPORT_VALIDATE_ENABLED", "")),
		OperatorImportCatalogApproveEnabled:    readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_IMPORT_APPROVE_ENABLED", "")),
		OperatorImportCatalogApplyEnabled:      readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_IMPORT_APPLY_ENABLED", "")),
		OperatorImportCatalogEmergencyPaused:   readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_IMPORT_EMERGENCY_PAUSE", "")),
		CatalogSnapshotTokenHash:               strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_SERVICE_TOKEN_SHA256", ""))), // #nosec G101 -- environment variable name, not token material.
		CatalogSnapshotActorID:                 strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_ACTOR_ID", "")),
		CatalogSnapshotTenantID:                strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_TENANT_ID", "")),
		CatalogSnapshotStoreID:                 strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_STORE_ID", "")),
		CatalogSnapshotOutletID:                strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_CHECKOUT_SNAPSHOT_OUTLET_ID", "")),
		CompatibilityTelemetryBackend:          strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_COMPATIBILITY_TELEMETRY_BACKEND", "transient"))),
		StepUpTokenIssuer:                      stringFromEnv(lookup, "ZAPNA_CORE_STEP_UP_TOKEN_ISSUER", ""),
		OperatorStepUpMode:                     strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_OPERATOR_STEP_UP_MODE", operatorStepUpModeTOTP))),
		CatalogApprovalMode:                    strings.ToLower(strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_CATALOG_APPROVAL_MODE", catalogApprovalModeTwoPerson))),
		AuthReferenceHMACSecret:                stringFromEnv(lookup, "ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET", ""),
		OwnerSignupEnabled:                     readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_OWNER_SIGNUP_ENABLED", "")),
		AuthOTPDemoEnabled:                     readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED", "")),
		AuthOTPDemoCode:                        stringFromEnv(lookup, "ZAPNA_CORE_AUTH_OTP_DEMO_CODE", ""), // #nosec G101 -- secret value comes from runtime environment.
		AuthOTPDemoPhoneE164s:                  setValuesFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S", "")),
		MSG91OTPBaseURL:                        stringFromEnv(lookup, "ZAPNA_CORE_MSG91_OTP_BASE_URL", ""),
		MSG91OTPAuthKey:                        stringFromEnv(lookup, "ZAPNA_CORE_MSG91_OTP_AUTH_KEY", ""), // #nosec G101 -- secret value comes from runtime environment.
		MSG91OTPWidgetID:                       stringFromEnv(lookup, "ZAPNA_CORE_MSG91_OTP_WIDGET_ID", ""),
		OwnerSignupKratosSchemaID:              stringFromEnv(lookup, "ZAPNA_CORE_OWNER_SIGNUP_KRATOS_SCHEMA_ID", ""),
		OwnerSignupKratosPhoneTrait:            stringFromEnv(lookup, "ZAPNA_CORE_OWNER_SIGNUP_KRATOS_PHONE_TRAIT", "phone"),
		KratosPublicURL:                        stringFromEnv(lookup, "ZAPNA_CORE_KRATOS_PUBLIC_URL", ""),
		KratosAdminURL:                         stringFromEnv(lookup, "ZAPNA_CORE_KRATOS_ADMIN_URL", ""),
		KratosAdminBearerToken:                 stringFromEnv(lookup, "ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN", ""),
		KratosTLSCAFile:                        strings.TrimSpace(stringFromEnv(lookup, "ZAPNA_CORE_KRATOS_TLS_CA_FILE", "")),
	}
	config.UploadS3ProviderConfigRequested = uploadS3ProviderEnvironmentRequested(lookup)
	if uploadS3ForbiddenEnvironmentRequested(lookup) {
		return runtimeConfig{}, errors.New("V2-029 upload provider configuration contains a forbidden override")
	}

	fs := flag.NewFlagSet("core", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&config.EmitOpenAPI, "emit-openapi", stringFromEnv(lookup, "ZAPNA_CORE_EMIT_OPENAPI", ""), "write deterministic OpenAPI JSON to this path")
	fs.StringVar(&config.Addr, "addr", config.Addr, "HTTP listen address")
	fs.StringVar(&config.PublicAddr, "public-addr", config.PublicAddr, "public HTTP listen address")
	fs.StringVar(&config.InternalAddr, "internal-addr", config.InternalAddr, "private HTTPS listen address")
	fs.StringVar(&config.Environment, "environment", config.Environment, "deployment environment: local, ci, staging, or production")
	fs.StringVar(&config.Listener, "listener", config.Listener, "listener class: public or internal")
	fs.DurationVar(&config.ReadHeaderTimeout, "read-header-timeout", config.ReadHeaderTimeout, "HTTP read header timeout")
	fs.DurationVar(&config.ReadTimeout, "read-timeout", config.ReadTimeout, "HTTP read timeout")
	fs.DurationVar(&config.WriteTimeout, "write-timeout", config.WriteTimeout, "HTTP write timeout")
	fs.DurationVar(&config.IdleTimeout, "idle-timeout", config.IdleTimeout, "HTTP idle timeout")
	fs.DurationVar(&config.ShutdownTimeout, "shutdown-timeout", config.ShutdownTimeout, "graceful shutdown timeout")
	fs.StringVar(&config.RegistryDatabaseURL, "route-registry-database-url", config.RegistryDatabaseURL, "Postgres URL for V2-050 route registry reconciliation")
	fs.StringVar(&config.CompatibilityTelemetryBackend, "compatibility-telemetry-backend", config.CompatibilityTelemetryBackend, "V2-050 compatibility telemetry backend: transient or persistent_stream")
	if err := fs.Parse(args); err != nil {
		return runtimeConfig{}, err
	}

	config.Environment = strings.ToLower(strings.TrimSpace(config.Environment))
	config.Listener = strings.ToLower(strings.TrimSpace(config.Listener))
	config.CompatibilityTelemetryBackend = strings.ToLower(strings.TrimSpace(config.CompatibilityTelemetryBackend))
	if err := validateRuntimeConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeOwnerSignupConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeOperatorImportConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	stepUpJWKSProvider, err := stepUpJWKSProviderFromEnv(lookup)
	if err != nil {
		return runtimeConfig{}, err
	}
	config.StepUpJWKSProvider = stepUpJWKSProvider
	stepUpSigningKey, signingKeyConfigured, err := stepUpSigningKeyFromEnv(lookup)
	if err != nil {
		return runtimeConfig{}, err
	}
	config.StepUpSigningKey = stepUpSigningKey
	config.StepUpSigningKeyConfigured = signingKeyConfigured
	if err := validateRuntimeStepUpTokenConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeOTPLoginConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeCatalogReadConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeImportParserReadConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeCatalogPublishConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeCatalogSnapshotConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeCatalogVisibilityConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	if err := validateRuntimeUploadConfig(config); err != nil {
		return runtimeConfig{}, err
	}
	config.Readiness = readinessCheckerFromEnv(config.Environment, lookup)
	config.MobileKillSwitch = mobileKillSwitchFromEnv(lookup)
	return config, nil
}

func reconcileRouteRegistry(ctx context.Context, config runtimeConfig, info buildinfo.Info) error {
	routes := runtimeRoutesForReconcile(info)
	openAPIRouteKeys, err := api.OpenAPIRouteKeys(info)
	if err != nil {
		return fmt.Errorf("collect emitted OpenAPI route keys: %w", err)
	}
	reconcileOptions := apiversioning.ReconcileOptions{Environment: config.Environment, OpenAPIRouteKeys: openAPIRouteKeys}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		report, err := apiversioning.ReconcileStartupRouteRegistry(ctx, nil, routes, reconcileOptions)
		if report.WarningMode {
			log.Printf("V2-050 route registry reconcile warning mode: environment=%s mismatches=%d", report.Environment, len(report.Mismatches))
		}
		if err != nil {
			return fmt.Errorf("V2-050 route registry reconcile: %w", err)
		}
		return nil
	}
	pool, err := pgxpool.New(ctx, config.RegistryDatabaseURL)
	if err != nil {
		return fmt.Errorf("connect V2-050 route registry: %w", err)
	}
	defer pool.Close()
	report, err := apiversioning.ReconcileStartupRouteRegistry(ctx, apiversioning.NewRegistryStore(pool), routes, reconcileOptions)
	if report.WarningMode {
		log.Printf("V2-050 route registry reconcile warning mode: environment=%s mismatches=%d", report.Environment, len(report.Mismatches))
	}
	if err != nil {
		logRouteRegistryMismatches(report)
		return fmt.Errorf("V2-050 route registry reconcile: %w", err)
	}
	return nil
}

func logRouteRegistryMismatches(report apiversioning.ReconcileReport) {
	for _, mismatch := range report.Mismatches {
		log.Printf("V2-050 route registry reconcile mismatch: environment=%s type=%s method=%s route=%s", mismatch.Environment, mismatch.MismatchType, mismatch.Method, mismatch.RoutePattern)
	}
}

func runtimeRoutesForReconcile(info buildinfo.Info) []apiversioning.RuntimeRoute {
	records := api.RuntimeRouteRecords(info)
	routes := make([]apiversioning.RuntimeRoute, 0, len(records))
	for _, record := range records {
		routes = append(routes, apiversioning.RuntimeRoute{
			Method:               record.Method,
			Path:                 record.Path,
			NamespacePathPrefix:  record.NamespacePathPrefix,
			APIMajor:             record.APIMajor,
			SchemaVersion:        record.SchemaVersion,
			Status:               apiversioning.RouteLifecycleStatus(record.LifecycleStatus),
			AuthClass:            record.AuthClass,
			IdempotencyRequired:  record.IdempotencyScope != "",
			ForceUpgradeAllowed:  record.ForceUpgradeAllowed,
			KillSwitchAllowed:    record.KillSwitchAllowed,
			MobileImpactRequired: record.MobileImpactRequired,
			ReplacementRoute:     record.ReplacementRoute,
			MigrationDocURL:      record.MigrationDocURL,
			Internal:             record.Internal,
			Hidden:               record.Hidden,
		})
	}
	return routes
}

func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return newConfiguredHTTPServer(runtimeConfig{
		Addr:              addr,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}, handler)
}

func newConfiguredHTTPServer(config runtimeConfig, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              config.Addr,
		Handler:           handler,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		IdleTimeout:       config.IdleTimeout,
	}
}

func newProductionHandler(config runtimeConfig, info buildinfo.Info) http.Handler {
	return httpserver.NewWithOptions(info, productionHTTPOptions(config, info))
}

func newProductionHandlerWithUploadRuntime(config runtimeConfig, info buildinfo.Info, uploadRuntime productionUploadRuntime) http.Handler {
	return httpserver.NewWithOptions(info, productionHTTPOptionsWithUploadRuntime(config, info, &uploadRuntime))
}

func productionHTTPOptions(config runtimeConfig, info buildinfo.Info) httpserver.Options {
	return productionHTTPOptionsWithUploadRuntime(config, info, nil)
}

func productionHTTPOptionsWithUploadRuntime(config runtimeConfig, info buildinfo.Info, providedUploadRuntime *productionUploadRuntime) httpserver.Options {
	sessionService := newProductionSessionService(config)
	uploadRuntime := productionUploadRuntime{}
	if providedUploadRuntime == nil {
		uploadRuntime = newProductionUploadRuntime(config, sessionService)
	} else {
		uploadRuntime = *providedUploadRuntime
	}
	operatorRuntime, operatorRuntimeErr := buildOperatorImportRuntime(config, uploadRuntime.pool, sessionService)
	if operatorRuntime != nil && providedUploadRuntime != nil && operatorRuntime.pool != uploadRuntime.pool {
		// The runtime owns a pool only when uploads did not already provide the
		// shared core pool. Attach it to the lifecycle owner so shutdown closes
		// every dependency exactly once.
		providedUploadRuntime.operatorPool = operatorRuntime.pool
		uploadRuntime.operatorPool = operatorRuntime.pool
	}
	return productionHTTPOptionsWithRuntime(config, info, uploadRuntime, sessionService, operatorRuntime, operatorRuntimeErr)
}

func productionHTTPOptionsWithRuntime(
	config runtimeConfig,
	info buildinfo.Info,
	uploadRuntime productionUploadRuntime,
	sessionService authstepup.SessionAPI,
	operatorRuntime *operatorImportRuntime,
	operatorRuntimeErr error,
) httpserver.Options {
	var deviceBindingEnrollmentService authstepup.DeviceBindingEnrollmentAPI
	if candidate, ok := sessionService.(authstepup.DeviceBindingEnrollmentAPI); ok {
		deviceBindingEnrollmentService = candidate
	}
	sourceTruthGuardrailEventStore := newProductionSourceTruthGuardrailEventStore(config)
	catalogPublishDataSource := newProductionCatalogPublishDataSource(config)
	catalogSnapshotDataSource := newProductionCatalogSnapshotDataSource(config)
	catalogVisibilityDataSource := newProductionCatalogVisibilityDataSource(config)
	catalogPrimaryImageDataSource := newProductionCatalogPrimaryImageDataSource(config)
	var operatorImportScopeReader commercialconfig.CurrentSnapshotReader
	if operatorRuntime != nil {
		operatorImportScopeReader = operatorRuntime.commercialSnapshot
	}
	operatorImportRouteResolver := productionOperatorImportRouteSecurityResolver(sessionService, operatorImportScopeReader)
	operatorDependencyError := ""
	if operatorRuntimeErr != nil {
		operatorDependencyError = operatorRuntimeErr.Error()
	}
	var mappingHandlers *mapping.RuntimeHTTPHandlers
	var catalogImportHandlers *catalogimport.HTTPHandlers
	var commercialConfigurationHandlers *commercialconfig.HTTPHandlers
	var publishedConfirmationHandler http.Handler
	if operatorRuntime != nil {
		mappingHandlers = operatorRuntime.mappingHandlers()
		catalogImportHandlers = operatorRuntime.catalogImportHandlers()
		commercialConfigurationHandlers = operatorRuntime.commercialConfigurationHandlers()
		publishedConfirmationHandler = operatorRuntime.publishedConfirmationHandler()
	}
	ownerPool := uploadRuntime.pool
	if ownerPool == nil && operatorRuntime != nil {
		ownerPool = operatorRuntime.pool
	}
	if ownerPool == nil {
		ownerPool = uploadRuntime.operatorPool
	}
	otpService := newProductionOTPService(
		config,
		ownerPool,
		deviceBindingEnrollmentService,
	)
	readiness := config.Readiness
	if otpService == nil {
		readiness = runtimeDependencyReadinessChecker{
			base: readiness,
			failures: map[string]string{
				api.DependencyAuthOTPProofProvider:   "runtime service unavailable",
				api.DependencyAuthOTPAccountResolver: "runtime service unavailable",
				api.DependencyAuthOTPDecisionStore:   "runtime service unavailable",
			},
		}
	}
	stepUpChallengeService := newProductionStepUpChallengeService(config)
	totpService := newProductionTOTPService(config, stepUpChallengeService)
	stepUpRouteSecurityResolver := productionStepUpRouteSecurityResolver(sessionService, stepUpChallengeService)
	return httpserver.Options{
		Environment:                config.Environment,
		Listener:                   config.Listener,
		Readiness:                  readiness,
		MobileKillSwitch:           mobileKillSwitchEvaluator(config.MobileKillSwitch),
		CompatibilityStateResolver: newProductionCompatibilityStateResolver(config),
		CompatibilityTelemetry:     config.CompatibilityTelemetry,
		AdminService:               newProductionAdminService(config),
		AdminContextResolver:       productionAdminContextResolver(config),
		SourceTruthGuardrailRouteSecurityResolver:     productionSourceTruthGuardrailRouteSecurityResolver(config),
		SourceTruthDiagnosticsRouteSecurityResolver:   productionSourceTruthDiagnosticsRouteSecurityResolver(config),
		SourceTruthGuardrailEventStore:                sourceTruthGuardrailEventStore,
		SourceTruthFlags:                              sourceTruthFlagsFromConfig(config),
		CatalogReadDataSource:                         newProductionCatalogReadDataSource(config),
		CatalogReadRouteSecurityResolver:              productionCatalogReadRouteSecurityResolver(config, sessionService),
		CatalogPublishDataSource:                      catalogPublishDataSource,
		CatalogPublishRouteSecurityResolver:           productionCatalogPublishRouteSecurityResolver(config),
		CatalogPublishApprovalVerifier:                productionCatalogPublishApprovalVerifier(catalogPublishDataSource),
		CatalogSnapshotDataSource:                     catalogSnapshotDataSource,
		CatalogSnapshotRouteSecurityResolver:          productionCatalogSnapshotRouteSecurityResolver(config),
		CatalogVisibilityDataSource:                   catalogVisibilityDataSource,
		CatalogPrimaryImageDataSource:                 catalogPrimaryImageDataSource,
		CatalogVisibilityRouteSecurityResolver:        productionCatalogVisibilityRouteSecurityResolver(config, sessionService),
		CatalogGuardSnapshot:                          catalogGuardSnapshotFromConfig(config),
		OrderAdmissionService:                         newProductionOrderAdmissionService(ownerPool),
		OrderAdmissionRouteSecurityResolver:           productionCustomerOrderRouteSecurityResolver(sessionService),
		CustomerCartService:                           newProductionCustomerCartService(ownerPool),
		CustomerCartRouteSecurityResolver:             productionCustomerCartRouteSecurityResolver(sessionService),
		CustomerCheckoutService:                       newProductionCustomerCheckoutService(ownerPool),
		CustomerCheckoutRouteSecurityResolver:         productionCustomerCheckoutRouteSecurityResolver(sessionService),
		FulfilmentWindowService:                       newProductionFulfilmentWindowService(ownerPool),
		OperatorFulfilmentWindowRouteSecurityResolver: operatorImportRouteResolver,
		FulfilmentService:                             newProductionFulfilmentService(ownerPool),
		FulfilmentRouteSecurityResolver:               productionFulfilmentRouteSecurityResolver(sessionService),
		OrderReadService:                              newProductionOrderReadService(ownerPool),
		OrderReadRouteSecurityResolver:                productionFulfilmentRouteSecurityResolver(sessionService),
		CustomerAddressService:                        newProductionCustomerAddressService(ownerPool),
		CustomerAddressRouteSecurityResolver:          productionCustomerAddressRouteSecurityResolver(sessionService),
		CustomerLocationProvider:                      newProductionGoogleLocationProvider(config),
		OperatorStoreSettingsService:                  newProductionStoreSettingsService(ownerPool),
		OperatorStoreSettingsSecurityResolver:         productionOwnerStoreShellRouteSecurityResolver(sessionService),
		OperatorServiceabilityPolicyService:           newProductionCustomerAddressService(ownerPool),
		OperatorServiceabilityPolicySecurityResolver:  productionOwnerStoreShellRouteSecurityResolver(sessionService),
		UploadCreator:                                 uploadRuntime.creator,
		UploadFinalizer:                               uploadRuntime.finalizer,
		UploadAccess:                                  uploadRuntime.access,
		UploadObservability:                           uploadRuntime.observability,
		UploadRouteSecurityResolver:                   uploadRuntime.securityResolver,
		UploadReadiness:                               uploadRuntime.readiness,
		UploadReadyForParseRouteSecurityResolver:      uploadRuntime.readyForParseSecurityResolver,
		UploadReadyImageRouteSecurityResolver:         uploadRuntime.readyImageSecurityResolver,
		UploadVariantOrigin:                           uploadRuntime.variantOrigin,
		UploadVariantOriginRouteSecurityResolver:      uploadRuntime.variantOriginSecurityResolver,
		ParseRunRouteSecurityResolver:                 productionParseRunRouteSecurityResolver(sessionService),
		ParseRunSampleRouteSecurityResolver:           productionParseRunSampleRouteSecurityResolver(config),
		ParseRunHandoffRouteSecurityResolver:          productionParseRunHandoffRouteSecurityResolver(config),
		MappingHandlers:                               mappingHandlers,
		MappingRouteSecurityResolver:                  operatorImportRouteResolver,
		MappingInternalRouteSecurityResolver:          productionOperatorImportMappingInternalRouteSecurityResolver(config),
		CatalogImportHandlers:                         catalogImportHandlers,
		CatalogImportRouteSecurityResolver:            operatorImportRouteResolver,
		CommercialConfigurationHandlers:               commercialConfigurationHandlers,
		CommercialConfigurationRouteSecurityResolver:  operatorImportRouteResolver,
		PublishedConfirmationHandler:                  publishedConfirmationHandler,
		PublishedConfirmationRouteSecurityResolver:    operatorImportRouteResolver,
		OperatorImportRuntimeEnabled:                  config.OperatorImportRuntimeEnabled,
		OperatorImportRuntimeDependencyError:          operatorDependencyError,
		ParseRunStarter:                               uploadRuntime.parseRunStarter,
		ParseRunReader:                                uploadRuntime.parseRunReader,
		InternalContractBearerTokenSHA256:             config.AdminBearerTokenSHA256,
		PaginationCursorSecret:                        config.AdminContextHMACSecret,
		CatalogReadPaginationCursorSecret:             config.CatalogReadCursorSecret,
		StepUpJWKSProvider:                            config.StepUpJWKSProvider,
		OwnerSignupService:                            newProductionOwnerSignupService(config, ownerPool),
		OwnerStoreShellReader:                         owneronboarding.NewPostgresStore(ownerPool),
		OwnerStoreShellRouteSecurityResolver:          productionOwnerStoreShellRouteSecurityResolver(sessionService),
		OTPService:                                    otpService,
		SessionService:                                sessionService,
		DeviceBindingEnrollmentService:                deviceBindingEnrollmentService,
		StepUpChallengeService:                        stepUpChallengeService,
		TOTPService:                                   totpService,
		StepUpRouteSecurityResolver:                   stepUpRouteSecurityResolver,
		SupportRecoveryService:                        newProductionSupportRecoveryService(config),
		IdempotencyStore:                              newProductionIdempotencyStore(config),
		IdempotencyAuditWriter:                        newProductionAuditWriter(config),
	}
}

func newProductionOrderAdmissionService(pool *pgxpool.Pool) orderroot.AdmissionAPI {
	if pool == nil {
		return nil
	}
	return orderroot.NewAdmissionService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		orderroot.NewPostgresAdmissionRepository(),
	)
}

func productionCustomerOrderRouteSecurityResolver(sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	return productionCustomerCommerceRouteSecurityResolver(sessionService, "customer_order_admission")
}

func newProductionCustomerCartService(pool *pgxpool.Pool) orderroot.CartAPI {
	if pool == nil {
		return nil
	}
	return orderroot.NewCartService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		orderroot.NewPostgresCartRepository(),
	)
}

func productionCustomerCartRouteSecurityResolver(sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	return productionCustomerCommerceRouteSecurityResolver(sessionService, "customer_cart")
}

func newProductionCustomerCheckoutService(pool *pgxpool.Pool) orderroot.CheckoutAPI {
	if pool == nil {
		return nil
	}
	return orderroot.NewCheckoutService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		orderroot.NewPostgresCheckoutRepository(),
	)
}

func productionCustomerCheckoutRouteSecurityResolver(sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	return productionCustomerCommerceRouteSecurityResolver(sessionService, "customer_checkout")
}

func newProductionFulfilmentWindowService(pool *pgxpool.Pool) *fulfilmentwindows.Service {
	if pool == nil {
		return nil
	}
	return fulfilmentwindows.NewService(
		nil,
		pool,
		nil,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		nil,
	)
}

func newProductionFulfilmentService(pool *pgxpool.Pool) orderroot.FulfilmentAPI {
	if pool == nil {
		return nil
	}
	return orderroot.NewFulfilmentService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		orderroot.NewPostgresFulfilmentRepository(),
	)
}

func newProductionOrderReadService(pool *pgxpool.Pool) orderroot.OrderReadAPI {
	if pool == nil {
		return nil
	}
	return orderroot.NewOrderReadService(
		pool,
		orderroot.NewPostgresOrderReadRepository(),
	)
}

func productionFulfilmentRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		surface := ""
		clientSurface := ""
		switch {
		case strings.HasPrefix(record.Path, "/v1/customer/"):
			return productionCustomerCommerceRouteSecurityResolver(
				sessionService, "customer_order_read",
			)(r, record)
		case strings.HasPrefix(record.Path, "/v1/operator/"):
			surface, clientSurface = "operator", authstepup.OperatorWebClientSurface
		case strings.HasPrefix(record.Path, "/v1/picker/"):
			surface, clientSurface = "picker", "picker_app"
		case strings.HasPrefix(record.Path, "/v1/rider/"):
			surface, clientSurface = "rider", "rider_app"
		default:
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		response, err := authenticator.RouteAuthContext(
			r.Context(),
			authstepup.RouteAuthContextRequest{
				Method: r.Method, Path: record.Path, RawQuery: r.URL.RawQuery,
				RequestID:          catalogReadRequestID(r),
				CorrelationID:      r.Header.Get("X-Correlation-ID"),
				ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
				RawSessionEvidence: catalogReadSessionEvidence(r),
				DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
				ClientSurface:      clientSurface,
				Operation:          "order_fulfilment_" + surface,
			},
		)
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(
				authstepup.SessionProblemFromError(err).Code,
			)
		}
		authContext := response.Context
		tenantID := strings.TrimSpace(authContext.TenantID)
		actorID := strings.TrimSpace(authContext.ActorID)
		if authContext.ActorType != authstepup.ActorTypeTenantMember ||
			tenantID == "" || actorID == "" {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID: actorID, Type: surface, TenantID: tenantID,
			Capabilities:        append([]string(nil), authContext.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID,
			},
			Object: authz.Object{
				ID: "pilot-order-fulfilment", Type: "commerce_order",
				TenantID: tenantID, Exists: true,
			},
			AuthContext: authContext,
		}, nil
	}
}

func newProductionCustomerAddressService(pool *pgxpool.Pool) *serviceability.Service {
	if pool == nil {
		return nil
	}
	return serviceability.NewService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		serviceability.NewPostgresRepository(),
	)
}

func newProductionStoreSettingsService(pool *pgxpool.Pool) *serviceability.StoreSettingsService {
	if pool == nil {
		return nil
	}
	return serviceability.NewStoreSettingsService(
		pool,
		idempotency.NewPostgresStore(pool),
		audit.NewPostgresWriter(pool),
		serviceability.NewPostgresStoreSettingsRepository(),
	)
}

func newProductionGoogleLocationProvider(config runtimeConfig) serviceability.LocationProvider {
	if strings.TrimSpace(config.GoogleMapsAPIKey) == "" {
		return nil
	}
	provider, err := serviceability.NewGoogleLocationProvider(
		serviceability.GoogleLocationProviderConfig{
			APIKey: config.GoogleMapsAPIKey, Timeout: config.GoogleMapsTimeout,
		},
	)
	if err != nil {
		return nil
	}
	return provider
}

func productionCustomerAddressRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
) httpserver.RouteSecurityResolver {
	return productionCustomerCommerceRouteSecurityResolver(sessionService, "customer_address")
}

func productionCustomerCommerceRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
	operation string,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          catalogReadRequestID(r),
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      authstepup.CustomerAppClientSurface,
			Operation:          operation,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		authContext := response.Context
		tenantID := strings.TrimSpace(authContext.TenantID)
		actorID := strings.TrimSpace(authContext.ActorID)
		if authContext.ActorType != authstepup.ActorTypeCustomer || tenantID == "" || actorID == "" {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID:                  actorID,
			Type:                string(authContext.ActorType),
			TenantID:            tenantID,
			Capabilities:        append([]string(nil), authContext.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        tenantID,
			},
			Object: authz.Object{
				ID:       "customer-order-admission",
				Type:     "commerce_order",
				TenantID: tenantID,
				Exists:   true,
			},
			AuthContext: authContext,
		}, nil
	}
}

func newProductionOwnerSignupService(
	config runtimeConfig,
	pool *pgxpool.Pool,
) owneronboarding.SignupAPI {
	if !config.OwnerSignupEnabled || pool == nil {
		return nil
	}
	provider, err := newRuntimeOTPTransport(config)
	if err != nil {
		log.Printf("V2-013 owner signup OTP provider unavailable")
		return nil
	}
	decisionStore := authstepup.NewPostgresOTPDecisionStore(
		pool,
		audit.NewPostgresWriter(pool),
	)
	otp, err := owneronboarding.NewInitialOwnerOTP(
		decisionStore,
		provider,
		[]byte(config.AuthReferenceHMACSecret),
	)
	if err != nil {
		log.Printf("V2-013 owner signup OTP service unavailable")
		return nil
	}
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-013 owner signup identity provider unavailable")
		return nil
	}
	identityProvisioner, err := owneronboarding.NewKratosIdentityProvisioner(
		owneronboarding.KratosIdentityConfig{
			AdminURL:   config.KratosAdminURL,
			AdminToken: config.KratosAdminBearerToken,
			SchemaID:   config.OwnerSignupKratosSchemaID,
			PhoneTrait: config.OwnerSignupKratosPhoneTrait,
			Client:     kratosHTTPClient,
		},
	)
	if err != nil {
		log.Printf("V2-013 owner signup identity provider unavailable")
		return nil
	}
	service, err := owneronboarding.NewSignupCompletionService(
		owneronboarding.NewPostgresStore(pool),
		[]byte(config.AuthReferenceHMACSecret),
		otp,
		otp,
		identityProvisioner,
	)
	if err != nil {
		log.Printf("V2-013 owner signup service unavailable")
		return nil
	}
	return service
}

func newProductionOTPService(
	config runtimeConfig,
	pool *pgxpool.Pool,
	deviceEnrollment authstepup.DeviceBindingEnrollmentAPI,
) authstepup.OTPAPI {
	if pool == nil || deviceEnrollment == nil ||
		strings.TrimSpace(config.AuthReferenceHMACSecret) == "" {
		return nil
	}
	otpTransport, err := newRuntimeOTPTransport(config)
	if err != nil {
		log.Printf("V2-026 OTP provider unavailable")
		return nil
	}
	_, demoDailyProfile := otpTransport.(*authstepup.DemoOTPTransport)
	if demoDailyProfile {
		log.Printf("V2-026 OTP demo daily rate-limit profile enabled")
	}
	hasher, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret))
	if err != nil {
		log.Printf("V2-026 OTP reference authority unavailable")
		return nil
	}
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-026 OTP identity provider unavailable")
		return nil
	}
	sessionIssuer, err := authstepup.NewKratosWidgetSessionIssuer(authstepup.KratosWidgetSessionConfig{
		PublicURL:  config.KratosPublicURL,
		AdminURL:   config.KratosAdminURL,
		AdminToken: config.KratosAdminBearerToken,
		SchemaID:   config.OwnerSignupKratosSchemaID,
		PhoneTrait: config.OwnerSignupKratosPhoneTrait,
		HTTPClient: kratosHTTPClient,
	})
	if err != nil {
		log.Printf("V2-026 OTP session issuer unavailable")
		return nil
	}
	postgresAudit := audit.NewPostgresWriter(pool)
	runtimeStore := authstepup.PostgresOTPLoginRuntimeStore{
		DB:               pool,
		CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
	}
	rateStore := authstepup.NewPostgresRateLimitCounterStore(pool)
	phoneHasher := authstepup.NewPhoneHasher([]byte(config.AuthReferenceHMACSecret))
	provider := &authstepup.MSG91WidgetLoginProvider{
		MSG91:            otpTransport,
		PhoneHasher:      phoneHasher,
		ReferenceHasher:  hasher,
		AccountResolver:  runtimeStore,
		SessionIssuer:    sessionIssuer,
		DeviceEnrollment: deviceEnrollment,
		EvidenceResolver: authstepup.KratosHTTPSessionResolver{
			PublicURL:        config.KratosPublicURL,
			Client:           kratosHTTPClient,
			CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
		},
		CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
	}
	return &authstepup.OTPService{
		PhoneNormalizer: authstepup.NewIndiaPhoneNormalizer(),
		PhoneHasher:     phoneHasher,
		ReferenceHasher: hasher,
		RateLimiter: authstepup.OTPRateLimitEvaluator{
			Evaluator: authstepup.RateLimitEvaluator{
				Redis:             rateStore,
				Fallback:          rateStore,
				PrimaryIsFallback: true,
				Peppers:           newProductionAuthPepperProvider(config.AuthReferenceHMACSecret),
			},
			DemoDailyProfile: demoDailyProfile,
		},
		RiskStore:           runtimeStore,
		AccountResolver:     runtimeStore,
		ProofProvider:       provider,
		DecisionStore:       authstepup.NewPostgresOTPDecisionStore(pool, postgresAudit),
		SecurityEventWriter: postgresAudit,
		SMSDispatchGate:     runtimeOTPDispatchGate(config),
	}
}

func newRuntimeOTPTransport(config runtimeConfig) (authstepup.WidgetOTPTransport, error) {
	if config.AuthOTPDemoEnabled {
		if strings.EqualFold(strings.TrimSpace(config.Environment), "production") {
			return nil, errors.New("development-only OTP transport is forbidden in production")
		}
		return authstepup.NewDemoOTPTransport(authstepup.DemoOTPConfig{
			Code:          strings.TrimSpace(config.AuthOTPDemoCode),
			AllowedPhones: config.AuthOTPDemoPhoneE164s,
		})
	}
	return authstepup.NewMSG91OTPClient(authstepup.MSG91OTPConfig{
		BaseURL:  config.MSG91OTPBaseURL,
		AuthKey:  config.MSG91OTPAuthKey,
		WidgetID: config.MSG91OTPWidgetID,
	})
}

func runtimeOTPDispatchGate(config runtimeConfig) authstepup.IndiaSMSDispatchGate {
	widgetID := strings.TrimSpace(config.MSG91OTPWidgetID)
	if config.AuthOTPDemoEnabled {
		widgetID = "development-fixed-code"
	}
	return authstepup.IndiaSMSDispatchGate{
		Allowed:  true,
		WidgetID: widgetID,
	}
}

func buildProductionParseRunStarter(beginner coredb.Beginner, readiness importparser.UploadReadinessReader, enqueuer importparser.ParseRunEnqueuer, parserVersion string) (*importparser.ParseRunStarter, error) {
	if beginner == nil || readiness == nil || enqueuer == nil || strings.TrimSpace(parserVersion) == "" {
		return nil, importparser.ErrParseRunConfiguration
	}
	return importparser.NewParseRunStarter(importparser.ParseRunStarterConfig{
		Readiness:     readiness,
		Store:         importparser.NewPostgresParseRunStartStore(beginner, enqueuer),
		ParserVersion: parserVersion,
	}), nil
}

func catalogGuardSnapshotFromConfig(config runtimeConfig) catalog.CatalogGuardSnapshot {
	return catalog.CatalogGuardSnapshot{
		SnapshotAvailable:          true,
		PublishedReadsEnabled:      config.CatalogPublishedReadsEnabled,
		PublishApplyEnabled:        config.CatalogPublishApplyEnabled,
		OperatorVisibilityEnabled:  config.CatalogOperatorVisibilityEnabled,
		OrderingEnabled:            config.CatalogOrderingEnabled,
		EmergencyPauseNewOrders:    config.CatalogEmergencyPauseNewOrders,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
}

func newProductionCatalogReadDataSource(config runtimeConfig) catalog.PublishedReadDataSource {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-024 catalog read data source unavailable: %v", err)
		return nil
	}
	return catalog.NewPublishedReadPostgresDataSource(pool, productionCatalogPublishedReadRuntime())
}

func newProductionCatalogPublishDataSource(config runtimeConfig) catalog.PublishApplyDataSource {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-024 catalog publish data source unavailable: %v", err)
		return nil
	}
	return catalog.NewPublishApplyPostgresDataSource(pool)
}

func newProductionCatalogSnapshotDataSource(config runtimeConfig) catalog.SnapshotDataSource {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-024 catalog snapshot data source unavailable: %v", err)
		return nil
	}
	return catalog.NewSnapshotPostgresDataSource(pool, productionCatalogSnapshotRuntime())
}

func newProductionCatalogVisibilityDataSource(config runtimeConfig) catalog.VisibilityDataSource {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-024 catalog visibility data source unavailable: %v", err)
		return nil
	}
	return catalog.NewVisibilityPostgresDataSource(pool, productionCatalogVisibilityRuntime())
}

func newProductionCatalogPrimaryImageDataSource(config runtimeConfig) catalog.PrimaryImageDataSource {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-066 catalog primary image data source unavailable: %v", err)
		return nil
	}
	return catalog.NewPrimaryImagePostgresDataSource(pool, catalog.PrimaryImagePostgresRuntime{
		ImageReadinessResolver: productionCatalogImageReadinessResolver(),
	})
}

func productionCatalogImageReadinessResolver() catalog.TransactionalImageReadinessResolver {
	return catalog.V2029TransactionalImageReadinessResolver{}
}

func productionCatalogPublishedReadRuntime() catalog.PublishedReadPostgresRuntime {
	return catalog.PublishedReadPostgresRuntime{
		ImageReadinessResolver: productionCatalogImageReadinessResolver(),
	}
}

func productionCatalogSnapshotRuntime() catalog.SnapshotPostgresRuntime {
	return catalog.SnapshotPostgresRuntime{
		ImageReadinessResolver: productionCatalogImageReadinessResolver(),
	}
}

func productionCatalogVisibilityRuntime() catalog.VisibilityPostgresRuntime {
	return catalog.VisibilityPostgresRuntime{
		ImageReadinessResolver: productionCatalogImageReadinessResolver(),
	}
}

func productionCatalogPublishApprovalVerifier(store catalog.PublishApplyDataSource) catalog.PublishApprovalVerifier {
	approvalStore, ok := store.(catalog.PublishApprovalEvidenceStore)
	if !ok || approvalStore == nil {
		return nil
	}
	return catalog.NewStoredPublishApprovalVerifier(approvalStore)
}

type routeAuthContextService interface {
	RouteAuthContext(context.Context, authstepup.RouteAuthContextRequest) (authstepup.RouteAuthContextResponse, error)
}

func productionProtectedRouteGuard(sessionService authstepup.SessionAPI) *authstepup.ProtectedRouteGuard {
	service, ok := sessionService.(*authstepup.SessionService)
	if !ok || service == nil {
		return nil
	}
	return service.ProtectedRouteGuard
}

func productionOperatorImportRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
	scopeReader commercialconfig.CurrentSnapshotReader,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          requestID,
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      authstepup.OperatorWebClientSurface,
			Operation:          record.OperationID,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		context := response.Context
		tenantID := strings.TrimSpace(context.TenantID)
		actorType := string(context.ActorType)
		actorID := strings.TrimSpace(context.ActorID)
		actor := authz.Actor{
			ID: actorID, Type: actorType, TenantID: tenantID,
			Capabilities:        append([]string(nil), context.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		if context.ActorType != authstepup.ActorTypeTenantMember || actorID == "" || authz.RequireCapability(actor, record.Capability) != nil {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		scope := tenantscope.Scope{
			TenantID: tenantID,
			StoreID:  strings.TrimSpace(r.Header.Get(catalog.StoreIDHeader)),
			OutletID: strings.TrimSpace(r.Header.Get(catalog.OutletIDHeader)),
		}
		if !scope.CanonicalUUIDs() {
			return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
		}
		if scopeReader == nil {
			return httpserver.RouteSecurityContext{}, errors.New("system.dependency_unready")
		}
		snapshot, err := scopeReader.ReadCurrentSnapshot(r.Context(), commercialconfig.ReadCurrentQuery{
			Scope: scope, RequestID: requestID, ActorID: actorID,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New("system.dependency_unready")
		}
		if !snapshot.OutletExists {
			return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
		}
		object := authz.Object{
			ID: operatorImportRouteObjectID(r), Type: record.ObjectPredicate,
			TenantID: scope.TenantID, StoreID: scope.StoreID,
			OutletID: scope.OutletID, Exists: true,
		}
		return httpserver.RouteSecurityContext{
			Actor:       actor,
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
			Object:      object, AuthContext: context, ActorTenantIDs: []string{tenantID},
		}, nil
	}
}

func productionOwnerStoreShellRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          requestID,
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      authstepup.OperatorWebClientSurface,
			Operation:          record.OperationID,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		context := response.Context
		tenantID := strings.TrimSpace(context.TenantID)
		actorID := strings.TrimSpace(context.ActorID)
		actor := authz.Actor{
			ID:                  actorID,
			Type:                string(context.ActorType),
			TenantID:            tenantID,
			Capabilities:        append([]string(nil), context.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		if context.ActorType != authstepup.ActorTypeTenantMember ||
			tenantID == "" ||
			actorID == "" ||
			authz.RequireCapability(actor, record.Capability) != nil {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        tenantID,
			},
			Object: authz.Object{
				ID:           tenantID,
				Type:         record.ObjectPredicate,
				TenantID:     tenantID,
				OwnerActorID: actorID,
				Exists:       true,
			},
			AuthContext:    context,
			ActorTenantIDs: []string{tenantID},
		}, nil
	}
}

func productionOperatorImportMappingInternalRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	scope := tenantscope.Scope{
		TenantID: strings.TrimSpace(config.OperatorImportMappingInternalTenantID),
		StoreID:  strings.TrimSpace(config.OperatorImportMappingInternalStoreID),
		OutletID: strings.TrimSpace(config.OperatorImportMappingInternalOutletID),
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		switch record.Capability {
		case authz.CapabilityMappingRunRead, authz.CapabilityMappingProfileRead:
		default:
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		resolver := scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
			TokenSHA256:              config.OperatorImportMappingInternalTokenHash,
			ActorID:                  config.OperatorImportMappingInternalActorID,
			Scope:                    scope,
			Capability:               record.Capability,
			ObjectType:               record.ObjectPredicate,
			ObjectIDPathParameter:    operatorImportInternalObjectIDParameter(record),
			ExposeScopeOnObject:      true,
			RequireExactScopeHeaders: true,
		})
		if resolver == nil {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		return resolver(r, record)
	}
}

func operatorImportInternalObjectIDParameter(record api.RouteRecord) string {
	switch record.OperationID {
	case "internalGetMappingRun":
		return "mapping_run_id"
	case "internalGetMappingProfile":
		return "mapping_profile_id"
	default:
		return ""
	}
}

func operatorImportRouteObjectID(r *http.Request) string {
	for _, name := range []string{"mapping_run_id", "mapping_profile_id", "suggestion_id", "import_run_id", "decision_id"} {
		if value := strings.TrimSpace(chi.URLParam(r, name)); value != "" {
			return value
		}
	}
	return "operator-import-route"
}

func productionCatalogReadRouteSecurityResolver(config runtimeConfig, sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	sessionResolver := productionCatalogReadSessionRouteSecurityResolver(sessionService)
	serviceTokenResolver := productionCatalogReadServiceTokenRouteSecurityResolver(config)
	switch {
	case sessionResolver == nil:
		return serviceTokenResolver
	case serviceTokenResolver == nil:
		return sessionResolver
	default:
		return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
			if context, err := serviceTokenResolver(r, record); err == nil {
				return context, nil
			}
			return sessionResolver(r, record)
		}
	}
}

func productionCatalogReadSessionRouteSecurityResolver(sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          catalogReadRequestID(r),
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      catalogReadClientSurface(r),
			Operation:          "catalog_read",
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		context := response.Context
		tenantID := strings.TrimSpace(context.TenantID)
		actor := authz.Actor{
			ID:                  strings.TrimSpace(context.ActorID),
			Type:                string(context.ActorType),
			TenantID:            tenantID,
			Capabilities:        append([]string(nil), context.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		object := authz.Object{
			ID:       "catalog-read",
			Type:     "catalog",
			TenantID: tenantID,
			Exists:   true,
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        tenantID,
			},
			Object: object,
		}, nil
	}
}

func productionCatalogReadServiceTokenRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	expectedHash := strings.ToLower(strings.TrimSpace(config.CatalogReadTokenHash))
	actorID := strings.TrimSpace(config.CatalogReadActorID)
	tenantID := strings.TrimSpace(config.CatalogReadTenantID)
	actorType := catalogReadActorType(config.CatalogReadActorType)
	if expectedHash == "" || actorID == "" || tenantID == "" || actorType == "" {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok || sha256Hex(token) != expectedHash {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID:                  actorID,
			Type:                actorType,
			TenantID:            tenantID,
			Capabilities:        []string{record.Capability},
			MembershipTenantIDs: []string{tenantID},
		}
		object := authz.Object{
			ID:       "catalog-read",
			Type:     "catalog",
			TenantID: tenantID,
			Exists:   true,
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        tenantID,
			},
			Object: object,
		}, nil
	}
}

func catalogReadRequestID(r *http.Request) string {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return requestID
}

func catalogReadSessionEvidence(r *http.Request) string {
	if value := strings.TrimSpace(r.Header.Get("Authorization")); value != "" {
		return value
	}
	if cookie, err := r.Cookie("zapna_kratos_session"); err == nil {
		if value := strings.TrimSpace(cookie.Value); value != "" {
			return "Bearer " + value
		}
	}
	if value := strings.TrimSpace(r.Header.Get("X-Kratos-Session")); value != "" {
		return value
	}
	return ""
}

func catalogReadClientSurface(r *http.Request) string {
	if r.Header.Get(apiversioning.MobileAppHeader) != "" ||
		r.Header.Get(apiversioning.MobilePlatformHeader) != "" ||
		r.Header.Get(apiversioning.MobileAPIClientVersionHeader) != "" {
		return "mobile"
	}
	return "api"
}

func catalogReadActorType(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "customer", "tenant_member", "platform_member", "service", "worker":
		return strings.ToLower(strings.TrimSpace(value))
	default:
		return ""
	}
}

func productionCatalogPublishRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	return scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
		TokenSHA256: config.CatalogPublishTokenHash, ActorID: config.CatalogPublishActorID,
		Scope:      tenantscope.Scope{TenantID: config.CatalogPublishTenantID, StoreID: config.CatalogPublishStoreID, OutletID: config.CatalogPublishOutletID},
		Capability: "catalog.publish.apply", ObjectType: "catalog_publish_scope", StaticObjectID: strings.TrimSpace(config.CatalogPublishOutletID),
		StoreAsProviderReference: true,
	})
}

func productionCatalogSnapshotRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	return scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
		TokenSHA256: config.CatalogSnapshotTokenHash, ActorID: config.CatalogSnapshotActorID,
		Scope:      tenantscope.Scope{TenantID: config.CatalogSnapshotTenantID, StoreID: config.CatalogSnapshotStoreID, OutletID: config.CatalogSnapshotOutletID},
		Capability: "catalog.checkout.snapshot", ObjectType: "catalog_snapshot_scope", StaticObjectID: strings.TrimSpace(config.CatalogSnapshotOutletID),
		StoreAsProviderReference: true,
	})
}

func productionCatalogVisibilityRouteSecurityResolver(config runtimeConfig, sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil || !catalogVisibilityScopeConfigured(config) {
		return nil
	}
	scopeTenantID := strings.TrimSpace(config.CatalogPublishTenantID)
	scopeStoreID := strings.TrimSpace(config.CatalogPublishStoreID)
	scopeOutletID := strings.TrimSpace(config.CatalogPublishOutletID)
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          catalogReadRequestID(r),
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      authstepup.OperatorWebClientSurface,
			Operation:          record.OperationID,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		authContext := response.Context
		tenantID := strings.TrimSpace(authContext.TenantID)
		actorID := strings.TrimSpace(authContext.ActorID)
		if authContext.ActorType != authstepup.ActorTypeTenantMember || actorID == "" || tenantID != scopeTenantID {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID:                  actorID,
			Type:                string(authContext.ActorType),
			TenantID:            tenantID,
			Capabilities:        append([]string(nil), authContext.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        scopeTenantID,
			},
			Object: authz.Object{
				ID:                 scopeOutletID,
				Type:               "catalog_visibility_scope",
				TenantID:           scopeTenantID,
				ProviderAccountRef: scopeStoreID,
				Exists:             true,
			},
		}, nil
	}
}

func productionParseRunRouteSecurityResolver(sessionService authstepup.SessionAPI) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		operation := "import_parse_run_create"
		if r.Method == http.MethodGet {
			operation = "import_parse_run_read"
		}
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method: r.Method, Path: record.Path, RawQuery: r.URL.RawQuery,
			RequestID: catalogReadRequestID(r), CorrelationID: r.Header.Get("X-Correlation-ID"),
			ClientOperationID: r.Header.Get("X-Client-Operation-ID"), RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      catalogReadClientSurface(r), Operation: operation,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		authContext := response.Context
		tenantID := strings.TrimSpace(authContext.TenantID)
		actorID := strings.TrimSpace(authContext.ActorID)
		storeID := strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID"))
		outletID := strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID"))
		if authContext.ActorType != authstepup.ActorTypeTenantMember || tenantID == "" || actorID == "" || storeID == "" || outletID == "" {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID: actorID, Type: string(authContext.ActorType), TenantID: tenantID,
			Capabilities: append([]string(nil), authContext.Capabilities.Capabilities...), MembershipTenantIDs: []string{tenantID},
		}
		objectID := record.OperationID
		objectType := "import_parse_run_scope"
		if r.Method == http.MethodGet {
			objectID = strings.TrimSpace(chi.URLParam(r, "parse_run_id"))
			objectType = "import_parse_run"
			if objectID == "" {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
		}
		return httpserver.RouteSecurityContext{
			Actor:       actor,
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: tenantID, ObjectTenantID: tenantID},
			Object: authz.Object{
				ID: objectID, Type: objectType, TenantID: tenantID,
				StoreID: storeID, OutletID: outletID, Exists: true,
			},
		}, nil
	}
}

func productionParseRunSampleRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	return productionParseRunDownstreamRouteSecurityResolver(
		config.ParseSampleTokenHash, config.ParseSampleActorID,
		tenantscope.Scope{TenantID: config.ParseSampleTenantID, StoreID: config.ParseSampleStoreID, OutletID: config.ParseSampleOutletID},
		authz.CapabilityImportParserMappingSampleRead,
	)
}

func productionParseRunHandoffRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	return productionParseRunDownstreamRouteSecurityResolver(
		config.ParseHandoffTokenHash, config.ParseHandoffActorID,
		tenantscope.Scope{TenantID: config.ParseHandoffTenantID, StoreID: config.ParseHandoffStoreID, OutletID: config.ParseHandoffOutletID},
		authz.CapabilityImportParserPublishHandoffRead,
	)
}

func productionParseRunDownstreamRouteSecurityResolver(tokenHash, actorID string, scope tenantscope.Scope, capability string) httpserver.RouteSecurityResolver {
	return scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
		TokenSHA256: tokenHash, ActorID: actorID, Scope: scope, Capability: capability,
		ObjectType: "import_parse_run", ObjectIDPathParameter: "parse_run_id", ExposeScopeOnObject: true, RequireExactScopeHeaders: true,
	})
}

func requestJSONFields(r *http.Request, names ...string) map[string]string {
	result := map[string]string{}
	if r == nil || r.Body == nil {
		return result
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, idempotency.DefaultMaxRequestBodyBytes+1))
	_ = r.Body.Close()
	r.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		return result
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return result
	}
	for _, name := range names {
		if value, ok := payload[name].(string); ok {
			result[name] = strings.TrimSpace(value)
		}
	}
	return result
}

func sourceTruthFlagsFromConfig(config runtimeConfig) sourcetruth.SourceTruthFlags {
	return sourcetruth.SourceTruthFlags{
		SnapshotAvailable:      true,
		GuardrailChecksEnabled: config.SourceTruthGuardrailChecksEnabled,
		ImportEmergencyPause:   config.SourceTruthImportEmergencyPause,
		DiagnosticsEnabled:     config.SourceTruthDiagnosticsEnabled,
	}
}

func newProductionSourceTruthGuardrailEventStore(config runtimeConfig) sourcetruth.GuardrailEventStore {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-032 source truth guardrail event store unavailable: %v", err)
		return nil
	}
	return sourcetruth.NewPostgresGuardrailEventStore(pool)
}

func productionSourceTruthGuardrailRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	expectedHash := strings.ToLower(strings.TrimSpace(config.SourceTruthGuardrailTokenHash))
	storeID := strings.TrimSpace(config.SourceTruthGuardrailStoreID)
	outletID := strings.TrimSpace(config.SourceTruthGuardrailOutletID)
	if expectedHash == "" || storeID == "" || outletID == "" {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok || sha256Hex(token) != expectedHash {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID:                  "source-truth-guardrail-service",
			Type:                "service",
			TenantID:            storeID,
			Capabilities:        []string{record.Capability},
			MembershipTenantIDs: []string{storeID},
		}
		object := authz.Object{
			ID:       outletID,
			Type:     "source_truth_guardrail_scope",
			TenantID: storeID,
			Exists:   true,
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: storeID,
				ObjectTenantID:        storeID,
				WorkerSourceTenantID:  storeID,
			},
			Object: object,
		}, nil
	}
}

func productionSourceTruthDiagnosticsRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	expectedHash := strings.ToLower(strings.TrimSpace(config.SourceTruthDiagnosticsTokenHash))
	actorID := strings.TrimSpace(config.SourceTruthDiagnosticsActorID)
	storeID := strings.TrimSpace(config.SourceTruthDiagnosticsStoreID)
	outletID := strings.TrimSpace(config.SourceTruthDiagnosticsOutletID)
	expectedCaseID := strings.TrimSpace(config.SourceTruthDiagnosticsCaseID)
	if expectedHash == "" || actorID == "" || storeID == "" || outletID == "" || expectedCaseID == "" {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok || sha256Hex(token) != expectedHash {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		if pathStoreID := strings.TrimSpace(chi.URLParam(r, "store_id")); pathStoreID != "" && pathStoreID != storeID {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		if pathOutletID := strings.TrimSpace(chi.URLParam(r, "outlet_id")); pathOutletID != "" && pathOutletID != outletID {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		caseID := firstNonEmpty(
			r.URL.Query().Get("case_id"),
			r.Header.Get(sourcetruth.DiagnosticsSupportCaseIDHeader),
		)
		if caseID == "" {
			return httpserver.RouteSecurityContext{}, errors.New("auth.case_required")
		}
		if caseID != expectedCaseID {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		actor := authz.Actor{
			ID:                   actorID,
			Type:                 "support",
			TenantID:             storeID,
			Capabilities:         []string{record.Capability},
			MembershipTenantIDs:  []string{storeID},
			SupportCaseTenantIDs: []string{storeID},
			SupportCaseObjectIDs: []string{expectedCaseID},
		}
		object := authz.Object{
			ID:       expectedCaseID,
			Type:     "support_case",
			TenantID: storeID,
			Exists:   true,
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: storeID,
				ObjectTenantID:        storeID,
				PlatformCaseTenantID:  storeID,
			},
			Object: object,
		}, nil
	}
}

func newProductionSupportRecoveryService(config runtimeConfig) authstepup.SupportRecoveryAPI {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" ||
		strings.TrimSpace(config.AuthReferenceHMACSecret) == "" ||
		strings.TrimSpace(config.KratosPublicURL) == "" ||
		strings.TrimSpace(config.StepUpTokenIssuer) == "" ||
		len(productionStepUpVerificationKeys(config.StepUpJWKSProvider)) == 0 {
		return nil
	}
	hasher, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret))
	if err != nil {
		log.Printf("V2-026 support recovery service unavailable: %v", err)
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-026 support recovery database unavailable: %v", err)
		return nil
	}
	store := authstepup.NewPostgresAdapterContextStore(pool)
	postgresAudit := audit.NewPostgresWriter(pool)
	idempotencyStore := idempotency.NewPostgresStore(pool)
	peppers := newProductionAuthPepperProvider(config.AuthReferenceHMACSecret)
	rateStore := authstepup.NewPostgresRateLimitCounterStore(pool)
	tokenVerifier, err := authstepup.NewStepUpTokenVerifier(authstepup.StepUpTokenVerifierConfig{
		Issuer: config.StepUpTokenIssuer,
		Keys:   productionStepUpVerificationKeys(config.StepUpJWKSProvider),
		Now:    func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		log.Printf("V2-026 support recovery proof verifier unavailable: %v", err)
		return nil
	}
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-026 support recovery HTTPS client unavailable")
		pool.Close()
		return nil
	}
	proofVerifier := authstepup.NewPostgresStepUpProofVerifier(pool, tokenVerifier, postgresAudit)
	proofVerifier.ReferenceHasher = hasher
	twoPerson := authstepup.NewPostgresTwoPersonApprovalStore(pool, postgresAudit)
	return &authstepup.SupportRecoveryService{
		AdapterContext: &authstepup.AdapterContextService{
			Store:               store,
			IdempotencyStore:    idempotencyStore,
			SecurityEventWriter: postgresAudit,
			ReferenceHasher:     hasher,
			Now:                 func() time.Time { return time.Now().UTC() },
		},
		EvidenceResolver: authstepup.KratosHTTPSessionResolver{
			PublicURL:        config.KratosPublicURL,
			Client:           kratosHTTPClient,
			CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
		},
		IdempotencyStore: idempotencyStore,
		Authorizer:       productionStepUpCapabilitySource{DB: pool},
		RateLimiter: authstepup.RateLimitSupportRecoveryEvaluator{Evaluator: authstepup.RateLimitEvaluator{
			Fallback: rateStore,
			Peppers:  peppers,
			Now:      func() time.Time { return time.Now().UTC() },
		}},
		PepperProvider:      peppers,
		StepUpProofVerifier: proofVerifier,
		Store:               authstepup.NewPostgresSupportRecoveryStore(pool, postgresAudit, twoPerson),
		Now:                 func() time.Time { return time.Now().UTC() },
	}
}

func newProductionSessionService(config runtimeConfig) authstepup.SessionAPI {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" ||
		strings.TrimSpace(config.AuthReferenceHMACSecret) == "" ||
		strings.TrimSpace(config.KratosPublicURL) == "" ||
		strings.TrimSpace(config.KratosAdminURL) == "" ||
		strings.TrimSpace(config.KratosAdminBearerToken) == "" ||
		strings.TrimSpace(config.StepUpTokenIssuer) == "" ||
		len(productionStepUpVerificationKeys(config.StepUpJWKSProvider)) == 0 {
		return nil
	}
	hasher, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret))
	if err != nil {
		log.Printf("V2-026 auth session service unavailable: %v", err)
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-026 auth session database unavailable: %v", err)
		return nil
	}
	tokenVerifier, err := authstepup.NewStepUpTokenVerifier(authstepup.StepUpTokenVerifierConfig{
		Issuer: config.StepUpTokenIssuer,
		Keys:   productionStepUpVerificationKeys(config.StepUpJWKSProvider),
		Now:    func() time.Time { return time.Now().UTC() },
	})
	if err != nil {
		log.Printf("V2-026 auth session proof verifier unavailable: %v", err)
		return nil
	}
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-026 auth session HTTPS client unavailable")
		pool.Close()
		return nil
	}
	store := authstepup.NewPostgresAdapterContextStore(pool)
	localSessions := authstepup.NewPostgresLocalSessionStore(pool)
	productionTargets := productionStepUpTargetSource{DB: pool}
	productionCapabilities := productionStepUpCapabilitySource{DB: pool}
	commercialTargetFacts := commercialconfig.NewPostgresStepUpTargetFactsSource(pool)
	commercialResource, err := authstepup.NewCommercialConfigurationResourceTargetSource(commercialTargetFacts)
	if err != nil {
		log.Printf("V2-039 commercial configuration target source unavailable: %v", err)
		pool.Close()
		return nil
	}
	mappingResource := mapping.NewMappingProfileTargetSource(
		mapping.NewPostgresMappingStore(pool, nil),
	)
	catalogImportResource := productionCatalogImportResourceTargetSource{DB: pool}
	resourceTargets, err := newProductionResourceTargetSourceMux(
		productionTargets,
		commercialResource,
		mappingResource,
		catalogImportResource,
	)
	if err != nil {
		log.Printf("V2-026 protected resource target sources unavailable: %v", err)
		pool.Close()
		return nil
	}
	targetLoader := authstepup.NewTargetLoader(authstepup.TargetSources{
		Actors:       productionTargets,
		Tenants:      productionTargets,
		Resources:    resourceTargets,
		Cases:        productionTargets,
		Capabilities: productionCapabilities,
	})
	postgresAudit := audit.NewPostgresWriter(pool)
	idempotencyStore := idempotency.NewPostgresStore(pool)
	stepUpProofVerifier := authstepup.NewPostgresStepUpProofVerifier(pool, tokenVerifier, postgresAudit)
	stepUpProofVerifier.ReferenceHasher = hasher
	protectedRouteGuard := &authstepup.ProtectedRouteGuard{
		Registry:            store.Store,
		TargetLoader:        &targetLoader,
		PepperProvider:      newProductionAuthPepperProvider(config.AuthReferenceHMACSecret),
		TokenConsumer:       stepUpProofVerifier,
		SecurityEventWriter: postgresAudit,
		Metrics:             productionStepUpTokenConsumeMetrics{},
		Now:                 func() time.Time { return time.Now().UTC() },
	}
	protectedRouteGuard.PilotPolicy = productionProtectedRoutePilotPolicy(config)
	adapterContext := &authstepup.AdapterContextService{
		Store:               store,
		IdempotencyStore:    idempotencyStore,
		SecurityEventWriter: postgresAudit,
		ReferenceHasher:     hasher,
		Now:                 func() time.Time { return time.Now().UTC() },
	}
	deviceEnrollment := &authstepup.DeviceBindingEnrollmentService{
		EvidenceResolver: authstepup.KratosHTTPSessionResolver{
			PublicURL:        config.KratosPublicURL,
			Client:           kratosHTTPClient,
			CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
		},
		Store:               store,
		ReferenceHasher:     hasher,
		SecurityEventWriter: postgresAudit,
		IdempotencyStore:    idempotencyStore,
		CustomerTenantID:    strings.TrimSpace(config.CatalogReadTenantID),
		Now:                 func() time.Time { return time.Now().UTC() },
	}
	return &authstepup.SessionService{
		AdapterContext:   adapterContext,
		DeviceEnrollment: deviceEnrollment,
		EvidenceResolver: authstepup.KratosHTTPSessionResolver{
			PublicURL:        config.KratosPublicURL,
			Client:           kratosHTTPClient,
			CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
		},
		IdempotencyStore:    idempotencyStore,
		AuditWriter:         postgresAudit,
		ProtectedRouteGuard: protectedRouteGuard,
		StepUpProofVerifier: stepUpProofVerifier,
		KratosRevoker: authstepup.KratosHTTPSessionRevoker{
			AdminURL:        config.KratosAdminURL,
			AdminBearer:     config.KratosAdminBearerToken,
			ReferenceHasher: hasher,
			Client:          kratosHTTPClient,
		},
		LocalSessionStore: localSessions,
		TargetLoader:      &targetLoader,
		Now:               func() time.Time { return time.Now().UTC() },
	}
}

func productionProtectedRoutePilotPolicy(config runtimeConfig) *authstepup.ProtectedRoutePilotPolicy {
	var policy *authstepup.ProtectedRoutePilotPolicy
	if config.OperatorStepUpMode == operatorStepUpModeRecentSession {
		policy = &authstepup.ProtectedRoutePilotPolicy{
			RecentSessionMaxAge: pilotRecentSessionMaxAge,
			RecentSessionActions: map[string]struct{}{
				authstepup.StepUpActionCatalogImportApply:              {},
				authstepup.StepUpActionCatalogImportApprove:            {},
				authstepup.StepUpActionCommercialConfigurationActivate: {},
				authstepup.StepUpActionMappingProfileActivate:          {},
			},
		}
	}
	if config.CatalogApprovalMode == catalogApprovalModeOwner {
		if policy == nil {
			policy = &authstepup.ProtectedRoutePilotPolicy{}
		}
		policy.OwnerApprovalActions = map[string]struct{}{
			authstepup.StepUpActionCatalogImportApprove: {},
		}
	}
	return policy
}

func newProductionStepUpChallengeService(config runtimeConfig) authstepup.StepUpChallengeAPI {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" ||
		strings.TrimSpace(config.AuthReferenceHMACSecret) == "" ||
		strings.TrimSpace(config.KratosPublicURL) == "" {
		return nil
	}
	hasher, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret))
	if err != nil {
		log.Printf("V2-026 auth step-up challenge service unavailable: %v", err)
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-026 auth step-up challenge database unavailable: %v", err)
		return nil
	}
	store := authstepup.NewPostgresAdapterContextStore(pool)
	productionTargets := productionStepUpTargetSource{DB: pool}
	productionCapabilities := productionStepUpCapabilitySource{DB: pool}
	commercialResource, err := authstepup.NewCommercialConfigurationResourceTargetSource(
		commercialconfig.NewPostgresStepUpTargetFactsSource(pool),
	)
	if err != nil {
		log.Printf("V2-026 protected resource target sources unavailable: %v", err)
		pool.Close()
		return nil
	}
	mappingResource := mapping.NewMappingProfileTargetSource(
		mapping.NewPostgresMappingStore(pool, nil),
	)
	catalogImportResource := productionCatalogImportResourceTargetSource{DB: pool}
	resourceTargets, err := newProductionResourceTargetSourceMux(
		productionTargets,
		commercialResource,
		mappingResource,
		catalogImportResource,
	)
	if err != nil {
		log.Printf("V2-026 protected resource target sources unavailable: %v", err)
		pool.Close()
		return nil
	}
	targetLoader := authstepup.NewTargetLoader(authstepup.TargetSources{
		Actors:       productionTargets,
		Tenants:      productionTargets,
		Resources:    resourceTargets,
		Cases:        productionTargets,
		Capabilities: productionCapabilities,
	})
	postgresAudit := audit.NewPostgresWriter(pool)
	idempotencyStore := idempotency.NewPostgresStore(pool)
	peppers := newProductionAuthPepperProvider(config.AuthReferenceHMACSecret)
	rateStore := authstepup.NewPostgresRateLimitCounterStore(pool)
	var tokenSigner authstepup.StepUpTokenIssuer
	if config.StepUpSigningKeyConfigured && strings.TrimSpace(config.StepUpTokenIssuer) != "" {
		signer, err := authstepup.NewStepUpTokenSigner(authstepup.StepUpTokenSignerConfig{
			Issuer: config.StepUpTokenIssuer,
			Key:    config.StepUpSigningKey,
			Now:    func() time.Time { return time.Now().UTC() },
		})
		if err != nil {
			log.Printf("V2-026 auth step-up token signer unavailable: %v", err)
		} else {
			tokenSigner = signer
		}
	}
	challengeStore := authstepup.NewPostgresStepUpChallengeStore(pool, postgresAudit)
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-026 auth step-up HTTPS client unavailable")
		pool.Close()
		return nil
	}
	var phoneRiskSource productionStepUpPhoneRiskSource = productionStepUpPhoneRiskStore{DB: pool}
	if config.AuthOTPDemoEnabled {
		phoneRiskSource = developmentDemoStepUpPhoneRiskSource{Base: phoneRiskSource}
	}
	return &authstepup.StepUpChallengeService{
		AdapterContext: &authstepup.AdapterContextService{
			Store:               store,
			IdempotencyStore:    idempotencyStore,
			SecurityEventWriter: postgresAudit,
			ReferenceHasher:     hasher,
			Now:                 func() time.Time { return time.Now().UTC() },
		},
		EvidenceResolver: authstepup.KratosHTTPSessionResolver{
			PublicURL:        config.KratosPublicURL,
			Client:           kratosHTTPClient,
			CustomerTenantID: strings.TrimSpace(config.CatalogReadTenantID),
		},
		IdempotencyStore: idempotencyStore,
		Registry:         store.Store,
		TargetLoader:     &targetLoader,
		PepperProvider:   peppers,
		ReferenceHasher:  hasher,
		RateLimiter: authstepup.RateLimitStepUpChallengeEvaluator{Evaluator: authstepup.RateLimitEvaluator{
			Fallback: rateStore,
			Peppers:  peppers,
			Now:      func() time.Time { return time.Now().UTC() },
		}},
		RiskChecker: productionStepUpChallengeRiskChecker{PhoneRiskSource: phoneRiskSource, Readiness: config.Readiness},
		ProofGate:   productionStepUpChallengeProofGate{Readiness: config.Readiness},
		ProofEvidenceVerifier: authstepup.CompositeStepUpProofEvidenceVerifier{Verifiers: []authstepup.StepUpProofEvidenceVerifier{
			authstepup.OTPVerifiedHandoffProofEvidenceVerifier{
				ReferenceHasher: hasher,
				Store:           challengeStore,
				Now:             func() time.Time { return time.Now().UTC() },
			},
			authstepup.CurrentSessionProofEvidenceVerifier{},
		}},
		Store:               challengeStore,
		TokenStore:          challengeStore,
		TokenSigner:         tokenSigner,
		SecurityEventWriter: postgresAudit,
		Metrics:             productionStepUpChallengeMetrics{},
		Now:                 func() time.Time { return time.Now().UTC() },
	}
}

func newProductionTOTPService(
	config runtimeConfig,
	challengeAPI authstepup.StepUpChallengeAPI,
) authstepup.TOTPAPI {
	challenges, ok := challengeAPI.(*authstepup.StepUpChallengeService)
	if !ok || challenges == nil || strings.TrimSpace(config.KratosPublicURL) == "" {
		return nil
	}
	client, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		log.Printf("V2-026 TOTP HTTPS client unavailable")
		return nil
	}
	return &authstepup.TOTPService{
		Challenges: challenges,
		Provider: authstepup.KratosTOTPProvider{
			PublicURL: config.KratosPublicURL,
			Client:    client,
			Now:       func() time.Time { return time.Now().UTC() },
		},
	}
}

func productionStepUpRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
	challengeAPI authstepup.StepUpChallengeAPI,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	challenges, challengeOK := challengeAPI.(*authstepup.StepUpChallengeService)
	if !ok || authenticator == nil || !challengeOK || challenges == nil || challenges.Registry == nil {
		return nil
	}
	store := challenges.TokenStore
	if store == nil {
		store, _ = challenges.Store.(authstepup.StepUpTokenIssueStore)
	}
	if store == nil {
		return nil
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		switch record.OperationID {
		case "createAuthStepUpChallenge",
			"startAuthTOTPEnrollment",
			"confirmAuthTOTPEnrollment",
			"createAuthTOTPEvidence",
			"verifyAuthStepUpChallenge":
		default:
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		response, err := authenticator.RouteAuthContext(r.Context(), authstepup.RouteAuthContextRequest{
			Method:             r.Method,
			Path:               record.Path,
			RawQuery:           r.URL.RawQuery,
			RequestID:          requestID,
			CorrelationID:      r.Header.Get("X-Correlation-ID"),
			ClientOperationID:  r.Header.Get("X-Client-Operation-ID"),
			RawSessionEvidence: catalogReadSessionEvidence(r),
			DeviceBindingProof: strings.TrimSpace(r.Header.Get("X-Device-Binding-Proof")),
			ClientSurface:      catalogReadClientSurface(r),
			Operation:          record.OperationID,
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		context := response.Context
		tenantID := strings.TrimSpace(context.TenantID)
		actorID := strings.TrimSpace(context.ActorID)
		actor := authz.Actor{
			ID: actorID, Type: string(context.ActorType), TenantID: tenantID,
			Capabilities:        append([]string(nil), context.Capabilities.Capabilities...),
			MembershipTenantIDs: []string{tenantID},
		}
		if tenantID == "" || actorID == "" {
			return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
		}
		switch record.OperationID {
		case "createAuthStepUpChallenge", "verifyAuthStepUpChallenge":
			if context.ActorType != authstepup.ActorTypeCustomer &&
				context.ActorType != authstepup.ActorTypeTenantMember {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
		default:
			if context.ActorType != authstepup.ActorTypeTenantMember {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
		}
		object := authz.Object{
			ID: record.OperationID, Type: record.ObjectPredicate, TenantID: tenantID,
			OwnerActorID: actorID, Exists: true,
		}
		switch record.OperationID {
		case "startAuthTOTPEnrollment", "confirmAuthTOTPEnrollment":
			if authz.RequireCapability(actor, record.Capability) != nil {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
		case "createAuthStepUpChallenge":
			actionKey := requestJSONFields(r, "action_key")["action_key"]
			action, decision, err := challenges.Registry.LookupStepUpAction(r.Context(), actionKey)
			if err != nil ||
				!decision.Allowed ||
				action.ActionKey != actionKey ||
				!actor.HasCapability(action.Capability) {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
			actor.Capabilities = append(actor.Capabilities, record.Capability)
		case "createAuthTOTPEvidence", "verifyAuthStepUpChallenge":
			challengeID := strings.TrimSpace(chi.URLParam(r, "challenge_id"))
			challenge, err := store.LoadStepUpChallengeForVerify(r.Context(), authstepup.StepUpChallengeVerifyLookup{
				TenantID: tenantID, ChallengeID: challengeID, RequestID: requestID, ActorID: actorID,
			})
			if err != nil ||
				challenge.ID != challengeID ||
				challenge.TenantID != tenantID ||
				challenge.ActorID != actorID {
				return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
			}
			action, decision, err := challenges.Registry.LookupStepUpAction(r.Context(), challenge.ActionKey)
			if err != nil ||
				!decision.Allowed ||
				action.ActionKey != challenge.ActionKey ||
				action.Capability != challenge.Capability ||
				!actor.HasCapability(action.Capability) {
				return httpserver.RouteSecurityContext{}, authz.ErrCapabilityMissing
			}
			object.ID = challenge.ID
			object.OwnerActorID = challenge.ActorID
			actor.Capabilities = append(actor.Capabilities, record.Capability)
		}
		return httpserver.RouteSecurityContext{
			Actor: actor,
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: tenantID,
				ObjectTenantID:        tenantID,
			},
			Object:         object,
			AuthContext:    context,
			ActorTenantIDs: []string{tenantID},
		}, nil
	}
}

func newProductionResourceTargetSourceMux(
	fallback authstepup.ResourceTargetSource,
	commercial authstepup.ResourceTargetSource,
	mappingProfiles authstepup.ResourceTargetSource,
	catalogImports authstepup.ResourceTargetSource,
) (authstepup.ResourceTargetSource, error) {
	return authstepup.NewResourceTargetSourceMux(
		fallback,
		map[string]authstepup.ResourceTargetSource{
			authstepup.CommercialConfigurationTargetType: commercial,
			mapping.MappingProfileTargetType:             mappingProfiles,
			"catalog_import_run":                         catalogImports,
		},
	)
}

func newProductionIdempotencyStore(config runtimeConfig) idempotency.Store {
	if config.IdempotencyStore != nil {
		return config.IdempotencyStore
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		return nil
	}
	return idempotency.NewPostgresStore(pool)
}

func newProductionAuditWriter(config runtimeConfig) audit.Writer {
	if config.AuditWriter != nil {
		return config.AuditWriter
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		return nil
	}
	return audit.NewPostgresWriter(pool)
}

func newProductionAuthPepperProvider(secret string) authstepup.DerivedPepperProvider {
	provider, _ := authstepup.NewDerivedPepperProvider(secret)
	return provider
}

type productionStepUpChallengeRiskChecker struct {
	PhoneRiskSource productionStepUpPhoneRiskSource
	Readiness       api.ReadinessChecker
}

type productionStepUpPhoneRiskSource interface {
	LookupActorPhoneRisk(context.Context, authstepup.StepUpChallengeRiskInput) (authstepup.PhoneRisk, bool, error)
}

type developmentDemoStepUpPhoneRiskSource struct {
	Base productionStepUpPhoneRiskSource
}

func (s developmentDemoStepUpPhoneRiskSource) LookupActorPhoneRisk(
	ctx context.Context,
	input authstepup.StepUpChallengeRiskInput,
) (authstepup.PhoneRisk, bool, error) {
	if s.Base == nil {
		return authstepup.PhoneRisk{}, false, errors.New("demo step-up phone risk source unavailable")
	}
	risk, found, err := s.Base.LookupActorPhoneRisk(ctx, input)
	if err != nil || !found {
		return risk, found, err
	}
	if len(risk.PhoneHMAC) == sha256.Size &&
		risk.State == authstepup.PhoneRiskStateProviderUnknown &&
		risk.Source == "" &&
		len(risk.Reasons) == 0 &&
		risk.EffectiveUntil.IsZero() {
		risk.State = authstepup.PhoneRiskStateClear
		risk.Reasons = []string{"none"}
		risk.Source = authstepup.PhoneRiskSourceManual
	}
	return risk, true, nil
}

type productionStepUpPhoneRiskStore struct {
	DB coredb.Beginner
}

func (c productionStepUpChallengeRiskChecker) EvaluateStepUpChallengeRisk(ctx context.Context, input authstepup.StepUpChallengeRiskInput) (authstepup.StepUpChallengeRiskDecision, error) {
	if strings.TrimSpace(input.ActorID) == "" || strings.TrimSpace(input.SessionID) == "" || strings.TrimSpace(input.DeviceBindingID) == "" {
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeDeviceRiskLocked,
			ReasonCode:     "device_binding_required",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	}
	if c.PhoneRiskSource == nil || !readinessDependencyReady(ctx, c.Readiness, api.DependencyAuthOTPDecisionStore) {
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeProviderUnavailableFailClosed,
			ReasonCode:     "provider_unknown",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	}
	risk, phoneKnown, err := c.PhoneRiskSource.LookupActorPhoneRisk(ctx, input)
	if err != nil {
		return authstepup.StepUpChallengeRiskDecision{}, err
	}
	if !phoneKnown {
		if input.ActorType == authstepup.ActorTypeCustomer {
			return authstepup.StepUpChallengeRiskDecision{
				Allowed:        false,
				Code:           authstepup.CodeProviderUnavailableFailClosed,
				ReasonCode:     "provider_unknown",
				RiskDecisionID: productionRiskDecisionID(input),
				RiskLevel:      "high",
			}, nil
		}
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        true,
			ReasonCode:     "none",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "low",
		}, nil
	}
	decision := risk.EvaluateForPurpose(authstepup.ProofPurposeStepUp, time.Now().UTC())
	switch risk.State {
	case authstepup.PhoneRiskStateClear:
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        true,
			ReasonCode:     "none",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "low",
		}, nil
	case authstepup.PhoneRiskStateRecentPort, authstepup.PhoneRiskStateManualMonitoring:
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeSIMSwapRisk,
			ReasonCode:     "sim_swap_risk",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	case authstepup.PhoneRiskStateRecycledSuspected, authstepup.PhoneRiskStateSupportReview:
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeRecycledNumberRisk,
			ReasonCode:     "recycled_number_risk",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	case authstepup.PhoneRiskStateProviderUnknown:
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeProviderUnavailableFailClosed,
			ReasonCode:     "provider_unknown",
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	default:
		reason := firstNonEmpty(decision.ReasonCode, "device_binding_failed")
		return authstepup.StepUpChallengeRiskDecision{
			Allowed:        false,
			Code:           authstepup.CodeDeviceRiskLocked,
			ReasonCode:     reason,
			RiskDecisionID: productionRiskDecisionID(input),
			RiskLevel:      "high",
		}, nil
	}
}

func (s productionStepUpPhoneRiskStore) LookupActorPhoneRisk(ctx context.Context, input authstepup.StepUpChallengeRiskInput) (authstepup.PhoneRisk, bool, error) {
	if s.DB == nil {
		return authstepup.PhoneRisk{}, false, errors.New("step-up phone risk source unavailable")
	}
	var risk authstepup.PhoneRisk
	var found bool
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "step-up-challenge-risk-read",
		RequestID: firstNonEmpty(input.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:   firstNonEmpty(input.ActorID, "service:auth-step-up-risk"),
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		phoneHMAC, err := queries.GetLatestActorProofPhoneHMAC(ctx, coredb.GetLatestActorProofPhoneHMACParams{
			ActorID: input.ActorID,
			NowAt:   time.Now().UTC(),
		})
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		row, err := queries.GetPhoneRiskByHMAC(ctx, phoneHMAC)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			risk = authstepup.PhoneRisk{PhoneHMAC: append([]byte(nil), phoneHMAC...), State: authstepup.PhoneRiskStateProviderUnknown, LastCheckedAt: time.Now().UTC()}
			found = true
			return nil
		}
		if err != nil {
			return err
		}
		risk = authstepup.PhoneRisk{
			PhoneHMAC:      append([]byte(nil), row.PhoneHMAC...),
			State:          authstepup.PhoneRiskState(row.RiskState),
			Reasons:        append([]string(nil), row.RiskReasons...),
			Source:         authstepup.PhoneRiskSource(row.Source),
			LastCheckedAt:  row.LastCheckedAt,
			EffectiveUntil: row.EffectiveUntil.Time,
		}
		found = true
		return nil
	})
	return risk, found, err
}

type productionStepUpChallengeProofGate struct {
	Readiness api.ReadinessChecker
}

func (g productionStepUpChallengeProofGate) EvaluateStepUpChallengeProof(ctx context.Context, input authstepup.StepUpChallengeProofInput) (authstepup.StepUpChallengeProofDecision, error) {
	if !readinessDependencyReady(ctx, g.Readiness, api.DependencyAuthOTPProofProvider) {
		return authstepup.StepUpChallengeProofDecision{Available: false, Code: authstepup.CodeProviderUnavailableFailClosed}, nil
	}
	methods := make([]string, 0, len(input.Methods))
	for _, method := range input.Methods {
		if method = strings.TrimSpace(method); method != "" {
			methods = append(methods, method)
		}
	}
	if len(methods) == 0 {
		return authstepup.StepUpChallengeProofDecision{Available: false, Code: authstepup.CodeStepUpFreshProofUnavailable}, nil
	}
	return authstepup.StepUpChallengeProofDecision{Available: true, Methods: methods}, nil
}

func readinessDependencyReady(ctx context.Context, checker api.ReadinessChecker, name string) bool {
	if checker == nil {
		return false
	}
	for _, status := range checker.Check(ctx) {
		if status.Name == name {
			return status.Ready
		}
	}
	return false
}

type productionStepUpChallengeMetrics struct{}

func (productionStepUpChallengeMetrics) ObserveStepUpChallengeCreate(duration time.Duration) {
	apiversioning.RecordStepUpChallengeCreateLatency(duration)
}

type productionStepUpTokenConsumeMetrics struct{}

func (productionStepUpTokenConsumeMetrics) ObserveStepUpTokenConsume(duration time.Duration) {
	apiversioning.RecordStepUpTokenConsumeLatency(duration)
}

type productionStepUpCapabilitySource struct {
	DB *pgxpool.Pool
}

func (s productionStepUpCapabilitySource) CurrentCapabilitySnapshot(ctx context.Context, actor authstepup.ActorBinding, tenantID string) (authstepup.CapabilitySnapshot, error) {
	if s.DB == nil {
		return authstepup.CapabilitySnapshot{}, errors.New("step-up capability source unavailable")
	}
	var snapshot authstepup.CapabilitySnapshot
	err := s.withScopedCapabilityContext(ctx, actor, tenantID, "step-up-capability-snapshot", func(ctx context.Context, tx coredb.Tx) error {
		var err error
		snapshot, err = authstepup.NewStore(tx).CurrentCapabilitySnapshot(ctx, actor, tenantID)
		return err
	})
	return snapshot, err
}

func (s productionStepUpCapabilitySource) LookupTenantCapability(ctx context.Context, actor authstepup.ActorBinding, tenantID string, capability string) (authstepup.AuthorizationDecision, error) {
	if s.DB == nil {
		return authstepup.AuthorizationDecision{}, errors.New("step-up capability source unavailable")
	}
	var decision authstepup.AuthorizationDecision
	err := s.withScopedCapabilityContext(ctx, actor, tenantID, "step-up-tenant-capability", func(ctx context.Context, tx coredb.Tx) error {
		var err error
		decision, err = authstepup.NewStore(tx).LookupTenantCapability(ctx, actor, tenantID, capability)
		return err
	})
	return decision, err
}

func (s productionStepUpCapabilitySource) LookupCaseCapability(ctx context.Context, actor authstepup.ActorBinding, caseID string, capability string) (authstepup.AuthorizationDecision, error) {
	if s.DB == nil {
		return authstepup.AuthorizationDecision{}, errors.New("step-up capability source unavailable")
	}
	var decision authstepup.AuthorizationDecision
	err := s.withPlatformCapabilityContext(ctx, actor, "step-up-case-capability", func(ctx context.Context, tx coredb.Tx) error {
		var err error
		decision, err = authstepup.NewStore(tx).LookupCaseCapability(ctx, actor, caseID, capability)
		return err
	})
	return decision, err
}

func (s productionStepUpCapabilitySource) RequireExactCapability(ctx context.Context, snapshot authstepup.CapabilitySnapshot, capability string) (authstepup.AuthorizationDecision, error) {
	return snapshot.RequireExactCapability(capability), nil
}

func (s productionStepUpCapabilitySource) withScopedCapabilityContext(ctx context.Context, actor authstepup.ActorBinding, tenantID string, action string, run func(context.Context, coredb.Tx) error) error {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return s.withPlatformCapabilityContext(ctx, actor, action, run)
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	return coredb.WithTenant(ctx, s.DB, coredb.TenantContext{
		TenantID:           tenantID,
		CandidateTenantIDs: lookup.CandidateTenantIDs,
		RequestID:          firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:            firstNonEmpty(lookup.ActorID, actor.ActorID, "service:auth-step-up-capability-source"),
	}, run)
}

func (s productionStepUpCapabilitySource) withPlatformCapabilityContext(ctx context.Context, actor authstepup.ActorBinding, action string, run func(context.Context, coredb.Tx) error) error {
	lookup := authstepup.TargetLookupFromContext(ctx)
	return coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    action,
		RequestID: firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:   firstNonEmpty(lookup.ActorID, actor.ActorID, "service:auth-step-up-capability-source"),
	}, run)
}

func productionRiskDecisionID(input authstepup.StepUpChallengeRiskInput) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		"v2-026-step-up-risk",
		input.ActionKey,
		input.ActorID,
		string(input.ActorType),
		input.TenantID,
		input.SessionID,
		input.DeviceBindingID,
		input.TargetType,
		input.TargetID,
		input.TargetHash,
		input.CaseID,
		input.RequestID,
	}, "\x00")))
	bytes := sum[:16]
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

type productionStepUpTargetDB interface {
	coredb.Beginner
	QueryRow(context.Context, string, ...any) pgx.Row
}

type productionStepUpTargetSource struct {
	DB productionStepUpTargetDB
}

type productionCatalogImportResourceTargetSource struct {
	DB productionStepUpTargetDB
}

func (s productionCatalogImportResourceTargetSource) LoadStepUpResourceTarget(
	ctx context.Context,
	targetType string,
	targetID string,
) (authstepup.ResourceTarget, error) {
	targetType = strings.TrimSpace(targetType)
	targetID = strings.TrimSpace(targetID)
	if targetType != "catalog_import_run" {
		return authstepup.ResourceTarget{}, nil
	}
	if s.DB == nil {
		return authstepup.ResourceTarget{}, errors.New("catalog import target source unavailable")
	}
	parsedID, err := uuid.Parse(targetID)
	if err != nil || parsedID == uuid.Nil || parsedID.String() != targetID {
		return authstepup.ResourceTarget{}, nil
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	for _, tenantID := range resourceAuthorityTenantCandidates(lookup) {
		var storeID, outletID, state string
		var version int64
		err := coredb.WithTenant(ctx, s.DB, coredb.TenantContext{
			TenantID:           tenantID,
			CandidateTenantIDs: []string{tenantID},
			RequestID:          firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
			ActorID:            firstNonEmpty(lookup.ActorID, "service:auth-step-up-target-source"),
		}, func(ctx context.Context, tx coredb.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT store_id::text, outlet_id::text, state, version
				FROM catalog_import_run
				WHERE tenant_id = $1::uuid
				  AND import_run_id = $2::uuid
			`, tenantID, targetID).Scan(&storeID, &outletID, &state, &version)
		})
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return authstepup.ResourceTarget{}, err
		}
		if version <= 0 || !api.IsUUID(storeID) || !api.IsUUID(outletID) {
			return authstepup.ResourceTarget{}, errors.New("catalog import target facts invalid")
		}
		authoritativeVersion := uint64(version)
		softDeleted := state == string(catalogimport.ImportRunCancelled) ||
			state == string(catalogimport.ImportRunSuperseded)
		return authstepup.ResourceTarget{
			TargetType:           targetType,
			TargetID:             targetID,
			TenantID:             tenantID,
			Scope:                tenantscope.Scope{TenantID: tenantID, StoreID: storeID, OutletID: outletID},
			AuthoritativeVersion: &authoritativeVersion,
			Exists:               !softDeleted,
			SoftDeleted:          softDeleted,
		}, nil
	}
	return authstepup.ResourceTarget{TargetType: targetType, TargetID: targetID, Exists: false}, nil
}

func (s productionStepUpTargetSource) LoadStepUpActorTarget(ctx context.Context, actorID string) (authstepup.ActorTarget, error) {
	if s.DB == nil || strings.TrimSpace(actorID) == "" {
		return authstepup.ActorTarget{}, errors.New("actor target source unavailable")
	}
	var status string
	err := s.DB.QueryRow(ctx, `
		SELECT status
		FROM auth_actor_identity
		WHERE actor_id = $1::uuid
	`, actorID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return authstepup.ActorTarget{ActorID: actorID, Exists: false}, nil
	}
	if err != nil {
		return authstepup.ActorTarget{}, err
	}
	return authstepup.ActorTarget{ActorID: actorID, Exists: status == authstepup.ActorStatusActive}, nil
}

func (s productionStepUpTargetSource) LoadStepUpTenantTarget(ctx context.Context, tenantID string) (authstepup.TenantTarget, error) {
	if s.DB == nil || strings.TrimSpace(tenantID) == "" {
		return authstepup.TenantTarget{}, errors.New("tenant target source unavailable")
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	var exists bool
	err := coredb.WithTenant(ctx, s.DB, coredb.TenantContext{
		TenantID:           tenantID,
		CandidateTenantIDs: lookup.CandidateTenantIDs,
		RequestID:          firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:            firstNonEmpty(lookup.ActorID, "service:auth-step-up-target-source"),
	}, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT EXISTS (
			  SELECT 1
			  FROM auth_actor_capability
			  WHERE tenant_id = $1::uuid
			    AND case_id IS NULL
			    AND status = 'active'
			    AND (expires_at IS NULL OR expires_at > now())
			)
		`, tenantID).Scan(&exists)
	})
	if err != nil {
		return authstepup.TenantTarget{}, err
	}
	return authstepup.TenantTarget{TenantID: tenantID, Exists: exists}, nil
}

func (s productionStepUpTargetSource) LoadStepUpResourceTarget(ctx context.Context, targetType string, targetID string) (authstepup.ResourceTarget, error) {
	if s.DB == nil || strings.TrimSpace(targetType) == "" || strings.TrimSpace(targetID) == "" {
		return authstepup.ResourceTarget{}, errors.New("resource target source unavailable")
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	targetType = strings.TrimSpace(targetType)
	targetID = strings.TrimSpace(targetID)
	row, found, err := s.lookupResourceAuthorityByTenant(ctx, lookup, targetType, targetID)
	if err != nil {
		return authstepup.ResourceTarget{}, err
	}
	if !found {
		row, found, err = s.lookupActorOwnedResourceAuthority(ctx, lookup, targetType, targetID)
		if err != nil {
			return authstepup.ResourceTarget{}, err
		}
	}
	if !found {
		return authstepup.ResourceTarget{TargetType: strings.TrimSpace(targetType), TargetID: strings.TrimSpace(targetID), Exists: false}, nil
	}
	return authstepup.ResourceTarget{
		TargetType:   row.TargetType,
		TargetID:     row.TargetID,
		TenantID:     nullableUUIDString(row.TenantID),
		OwnerActorID: nullableUUIDString(row.OwnerActorID),
		Exists:       row.Status == "active",
		SoftDeleted:  row.Status != "active" || row.SoftDeletedAt.Valid,
	}, nil
}

func (s productionStepUpTargetSource) lookupResourceAuthorityByTenant(ctx context.Context, lookup authstepup.TargetLookupContext, targetType string, targetID string) (coredb.AuthStepUpResourceAuthority, bool, error) {
	for _, tenantID := range resourceAuthorityTenantCandidates(lookup) {
		var row coredb.AuthStepUpResourceAuthority
		err := coredb.WithTenant(ctx, s.DB, coredb.TenantContext{
			TenantID:           tenantID,
			CandidateTenantIDs: []string{tenantID},
			RequestID:          firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
			ActorID:            firstNonEmpty(lookup.ActorID, "service:auth-step-up-target-source"),
		}, func(ctx context.Context, tx coredb.Tx) error {
			var err error
			row, err = coredb.New(tx).GetAuthStepUpResourceAuthority(ctx, coredb.GetAuthStepUpResourceAuthorityParams{
				TargetType: targetType,
				TargetID:   targetID,
			})
			return err
		})
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return coredb.AuthStepUpResourceAuthority{}, false, err
		}
		return row, true, nil
	}
	return coredb.AuthStepUpResourceAuthority{}, false, nil
}

func (s productionStepUpTargetSource) lookupActorOwnedResourceAuthority(ctx context.Context, lookup authstepup.TargetLookupContext, targetType string, targetID string) (coredb.AuthStepUpResourceAuthority, bool, error) {
	if strings.TrimSpace(lookup.ActorID) == "" {
		return coredb.AuthStepUpResourceAuthority{}, false, nil
	}
	var row coredb.AuthStepUpResourceAuthority
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "step-up-owner-resource-authority-read",
		RequestID: firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:   lookup.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		var err error
		row, err = coredb.New(tx).GetAuthStepUpResourceAuthority(ctx, coredb.GetAuthStepUpResourceAuthorityParams{
			TargetType: targetType,
			TargetID:   targetID,
		})
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
		return coredb.AuthStepUpResourceAuthority{}, false, nil
	}
	if err != nil {
		return coredb.AuthStepUpResourceAuthority{}, false, err
	}
	return row, true, nil
}

func resourceAuthorityTenantCandidates(lookup authstepup.TargetLookupContext) []string {
	seen := map[string]bool{}
	var candidates []string
	for _, tenantID := range append([]string{lookup.TenantID}, lookup.CandidateTenantIDs...) {
		tenantID = strings.TrimSpace(tenantID)
		if tenantID == "" || seen[tenantID] {
			continue
		}
		seen[tenantID] = true
		candidates = append(candidates, tenantID)
	}
	return candidates
}

func (s productionStepUpTargetSource) LoadStepUpPlatformCaseTarget(ctx context.Context, caseID string) (authstepup.PlatformCaseTarget, error) {
	if s.DB == nil || strings.TrimSpace(caseID) == "" {
		return authstepup.PlatformCaseTarget{}, errors.New("platform case target source unavailable")
	}
	lookup := authstepup.TargetLookupFromContext(ctx)
	assigned := []string{}
	authorizedTargets := []authstepup.CaseAuthorizedTarget{{
		TargetType: "platform_case",
		TargetID:   caseID,
	}}
	seenTargets := map[string]bool{"platform_case|" + caseID: true}
	var expiresAt time.Time
	err := coredb.WithPlatformGlobal(ctx, s.DB, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "step-up-platform-case-read",
		RequestID: firstNonEmpty(lookup.RequestID, "00000000-0000-4000-8000-000000000000"),
		ActorID:   firstNonEmpty(lookup.ActorID, "service:auth-step-up-target-source"),
	}, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT capability.actor_id::text,
			       capability.expires_at,
			       COALESCE(support_case.target_actor_id::text, ''),
			       '',
			       support_case.expires_at
			FROM auth_actor_capability capability
			JOIN auth_support_recovery_case support_case
			  ON support_case.case_id = capability.case_id
			WHERE capability.case_id = $1::uuid
			  AND capability.source = 'support_case'
			  AND capability.status = 'active'
			  AND (capability.expires_at IS NULL OR capability.expires_at > now())
			  AND support_case.status NOT IN ('denied', 'rolled_back', 'expired')
			  AND (support_case.expires_at IS NULL OR support_case.expires_at > now())
		`, caseID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var actorID string
			var rowExpiresAt sql.NullTime
			var targetActorID string
			var targetTenantID string
			var caseExpiresAt sql.NullTime
			if err := rows.Scan(&actorID, &rowExpiresAt, &targetActorID, &targetTenantID, &caseExpiresAt); err != nil {
				return err
			}
			assigned = append(assigned, actorID)
			if rowExpiresAt.Valid && (expiresAt.IsZero() || rowExpiresAt.Time.Before(expiresAt)) {
				expiresAt = rowExpiresAt.Time.UTC()
			}
			if caseExpiresAt.Valid && (expiresAt.IsZero() || caseExpiresAt.Time.Before(expiresAt)) {
				expiresAt = caseExpiresAt.Time.UTC()
			}
			if targetActorID != "" {
				key := "actor|" + targetActorID + "|" + targetTenantID
				if !seenTargets[key] {
					seenTargets[key] = true
					authorizedTargets = append(authorizedTargets, authstepup.CaseAuthorizedTarget{
						TargetType: "actor",
						TargetID:   targetActorID,
						TenantID:   targetTenantID,
					})
				}
			}
		}
		return rows.Err()
	})
	if err != nil {
		return authstepup.PlatformCaseTarget{}, err
	}
	if len(assigned) == 0 {
		return authstepup.PlatformCaseTarget{CaseID: caseID, Exists: false}, nil
	}
	return authstepup.PlatformCaseTarget{
		CaseID:            caseID,
		AssignedActorIDs:  append([]string(nil), assigned...),
		AuthorizedTargets: authorizedTargets,
		Exists:            true,
		ExpiresAt:         expiresAt,
	}, nil
}

func nullableUUIDString(value coredb.NullableUUID) string {
	if !value.Valid {
		return ""
	}
	return strings.TrimSpace(value.String)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

type v2050ScheduledJob struct {
	Name     string
	Interval time.Duration
	Run      func(context.Context, time.Time) error
}

type v2050BackgroundJobs struct {
	Jobs                  []v2050ScheduledJob
	AggregateJob          jobs.MobileCompatibilityAggregateJob
	EASRolloutMonitorJob  jobs.EASRolloutMonitorScheduleJob
	SunsetGateEvaluateJob jobs.SunsetGateEvaluateJob
}

type v2050RuntimeJobStore struct {
	Environment         string
	RegistryDatabaseURL string
	Telemetry           apiversioning.CompatibilityTelemetrySink
	EASRolloutMetrics   jobs.EASRolloutMetricsReader
	RuntimeRoutes       []apiversioning.RuntimeRoute
	Now                 func() time.Time
}

func v2050BackgroundJobPlan(config runtimeConfig, info buildinfo.Info) v2050BackgroundJobs {
	telemetry := config.CompatibilityTelemetry
	if telemetry == nil && compatibilityTelemetryAllowsInProcess(config) {
		telemetry = apiversioning.NewTransientCompatibilityTelemetrySink(nil)
	}
	store := &v2050RuntimeJobStore{
		Environment:         config.Environment,
		RegistryDatabaseURL: config.RegistryDatabaseURL,
		Telemetry:           telemetry,
		EASRolloutMetrics:   config.EASRolloutMetrics,
		RuntimeRoutes:       runtimeRoutesForReconcile(info),
		Now:                 func() time.Time { return time.Now().UTC() },
	}
	aggregate := jobs.MobileCompatibilityAggregateJob{Store: store, Environment: config.Environment, ActiveSurfaces: jobs.DefaultActiveMobileSurfaces(), Now: store.Now}
	idempotencyCleanup := jobs.IdempotencyCleanupJob{Store: store, Now: store.Now}
	webhookDeadLetterAlert := jobs.WebhookDeadLetterAlertJob{Store: store, Now: store.Now}
	auditWriteHealth := jobs.AuditWriteHealthJob{Store: store, Now: store.Now}
	rateLimitPolicySync := jobs.RateLimitPolicySyncJob{Store: store, Runtime: runtimeRateLimitPolicyVersionSource{}}
	easMonitor := jobs.EASRolloutMonitorScheduleJob{Store: store, Thresholds: jobs.DefaultEASRolloutThresholds(), Now: store.Now, Window: 5 * time.Minute}
	reconcile := jobs.RouteRegistryReconcileJob{Store: store}
	deprecation := jobs.DeprecationHeaderAuditJob{Store: store}
	sunsetGate := jobs.SunsetGateEvaluateJob{Store: store, Now: store.Now}
	deadline := jobs.MobilePolicyDeadlineEnforcerJob{Store: store, Now: store.Now}
	return v2050BackgroundJobs{
		AggregateJob:          aggregate,
		EASRolloutMonitorJob:  easMonitor,
		SunsetGateEvaluateJob: sunsetGate,
		Jobs: []v2050ScheduledJob{
			{
				Name:     "api.idempotency_cleanup",
				Interval: time.Hour,
				Run: func(ctx context.Context, _ time.Time) error {
					return runScheduledIdempotencyCleanup(ctx, idempotencyCleanup)
				},
			},
			{
				Name:     "api.webhook_dead_letter_alert",
				Interval: 15 * time.Minute,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := webhookDeadLetterAlert.Run(ctx)
					return err
				},
			},
			{
				Name:     "api.audit_write_health",
				Interval: 5 * time.Minute,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := auditWriteHealth.Run(ctx, jobs.AuditWriteHealthOptions{})
					return err
				},
			},
			{
				Name:     "api.rate_limit_policy_sync",
				Interval: 5 * time.Minute,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := rateLimitPolicySync.Run(ctx)
					return err
				},
			},
			{
				Name:     "api.mobile_compatibility_aggregate",
				Interval: 15 * time.Minute,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := aggregate.Run(ctx, "all-mobile-surfaces")
					return err
				},
			},
			{
				Name:     "api.eas_rollout_monitor",
				Interval: 5 * time.Minute,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := easMonitor.Run(ctx)
					return err
				},
			},
			{
				Name:     "api.route_registry_reconcile",
				Interval: time.Hour,
				Run: func(ctx context.Context, now time.Time) error {
					_, err := reconcile.Run(ctx, config.Environment, now)
					return err
				},
			},
			{
				Name:     "api.deprecation_header_audit",
				Interval: time.Hour,
				Run: func(ctx context.Context, now time.Time) error {
					_, err := deprecation.Run(ctx, now)
					return err
				},
			},
			{
				Name:     "api.sunset_gate_evaluate",
				Interval: time.Hour,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := sunsetGate.Run(ctx)
					return err
				},
			},
			{
				Name:     "api.mobile_policy_deadline_enforcer",
				Interval: time.Hour,
				Run: func(ctx context.Context, _ time.Time) error {
					_, err := deadline.Run(ctx)
					return err
				},
			},
		},
	}
}

func runScheduledIdempotencyCleanup(ctx context.Context, job jobs.IdempotencyCleanupJob) error {
	dryRun, err := job.Run(ctx, jobs.IdempotencyCleanupOptions{DryRun: true})
	if err != nil || dryRun.Matched == 0 {
		return err
	}
	_, err = job.Run(ctx, jobs.IdempotencyCleanupOptions{
		ConfirmedDryRunCount:      dryRun.Matched,
		ConfirmedDryRunBeforeTime: dryRun.ExpiresBefore,
	})
	return err
}

func startV2050BackgroundJobs(ctx context.Context, config runtimeConfig, info buildinfo.Info) func() {
	plan := v2050BackgroundJobPlan(config, info)
	if len(plan.Jobs) == 0 {
		return func() {}
	}
	jobCtx, cancel := context.WithCancel(ctx)
	for _, scheduled := range plan.Jobs {
		job := scheduled
		go func() {
			ticker := time.NewTicker(job.Interval)
			defer ticker.Stop()
			for {
				select {
				case <-jobCtx.Done():
					return
				case now := <-ticker.C:
					if err := job.Run(jobCtx, now.UTC()); err != nil {
						log.Printf("V2-050 scheduled job %s failed: %v", job.Name, err)
					}
				}
			}
		}()
	}
	return cancel
}

type runtimeRateLimitPolicyVersionSource struct{}

func (runtimeRateLimitPolicyVersionSource) RuntimeRateLimitPolicyVersions(context.Context) (map[string]int, error) {
	config, err := ratelimit.LoadDefaultConfig()
	if err != nil {
		return nil, err
	}
	versions := make(map[string]int, len(config.Policies))
	for _, policy := range config.Policies {
		versions[policy.PolicyKey] = policy.PolicyVersion
	}
	return versions, nil
}

func (s *v2050RuntimeJobStore) CountExpired(ctx context.Context, filter jobs.IdempotencyCleanupFilter) (int64, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return 0, v2004RuntimeJobStoreUnavailable(environmentFromRuntimeJobStore(s))
	}
	var count int64
	err := s.withPlatformRuntimeJobTx(ctx, "api.idempotency_cleanup.count", func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT count(*)
			FROM idempotency_record
			WHERE expires_at < $1
			  AND (
			    NOT $2::boolean
			    OR retention_hold_until IS NULL
			    OR retention_hold_until <= $3
			  )
			  AND (
			    NOT $4::boolean
			    OR reconciliation_hold_until IS NULL
			    OR reconciliation_hold_until <= $3
			  )
		`, filter.ExpiresBefore, filter.ExcludeRetentionHolds, idempotencyCleanupNow(filter), filter.ExcludeReconciliationHolds).Scan(&count)
	})
	return count, err
}

func (s *v2050RuntimeJobStore) DeleteExpired(ctx context.Context, filter jobs.IdempotencyCleanupFilter) (int64, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return 0, v2004RuntimeJobStoreUnavailable(environmentFromRuntimeJobStore(s))
	}
	var deleted int64
	err := s.withPlatformRuntimeJobTx(ctx, "api.idempotency_cleanup.delete", func(ctx context.Context, tx coredb.Tx) error {
		tag, err := tx.Exec(ctx, `
			DELETE FROM idempotency_record
			WHERE expires_at < $1
			  AND (
			    NOT $2::boolean
			    OR retention_hold_until IS NULL
			    OR retention_hold_until <= $3
			  )
			  AND (
			    NOT $4::boolean
			    OR reconciliation_hold_until IS NULL
			    OR reconciliation_hold_until <= $3
			  )
		`, filter.ExpiresBefore, filter.ExcludeRetentionHolds, idempotencyCleanupNow(filter), filter.ExcludeReconciliationHolds)
		if err != nil {
			return err
		}
		deleted = tag.RowsAffected()
		return nil
	})
	return deleted, err
}

func idempotencyCleanupNow(filter jobs.IdempotencyCleanupFilter) time.Time {
	if !filter.Now.IsZero() {
		return filter.Now
	}
	return filter.ExpiresBefore
}

func (s *v2050RuntimeJobStore) SelectWebhookDeadLetterAlertReceipts(ctx context.Context, filter jobs.WebhookDeadLetterAlertFilter) ([]jobs.WebhookDeadLetterAlertReceipt, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return []jobs.WebhookDeadLetterAlertReceipt{}, v2004RuntimeJobStoreUnavailable(environmentFromRuntimeJobStore(s))
	}
	var receipts []jobs.WebhookDeadLetterAlertReceipt
	err := s.withPlatformRuntimeJobTx(ctx, "api.webhook_dead_letter_alert.select", func(ctx context.Context, tx coredb.Tx) error {
		rows, err := jobs.NewWebhookDeadLetterAlertQueryStore(coredb.New(tx)).SelectWebhookDeadLetterAlertReceipts(ctx, filter)
		if err != nil {
			return err
		}
		receipts = rows
		return nil
	})
	return receipts, err
}

func (s *v2050RuntimeJobStore) RecordAuditWriteHealth(ctx context.Context, proof jobs.AuditWriteHealth) error {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return v2004RuntimeJobStoreUnavailable(environmentFromRuntimeJobStore(s))
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return jobs.NewPostgresAuditWriteHealthStore(pool).RecordAuditWriteHealth(ctx, proof)
}

func (s *v2050RuntimeJobStore) CommittedRateLimitPolicyVersions(ctx context.Context) (map[string]int, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return map[string]int{}, v2004RuntimeJobStoreUnavailable(environmentFromRuntimeJobStore(s))
	}
	var versions map[string]int
	err := s.withPlatformRuntimeJobTx(ctx, "api.rate_limit_policy_sync.select", func(ctx context.Context, tx coredb.Tx) error {
		rows, err := jobs.NewRateLimitPolicyQueryStore(coredb.New(tx)).CommittedRateLimitPolicyVersions(ctx)
		if err != nil {
			return err
		}
		versions = rows
		return nil
	})
	return versions, err
}

func (s *v2050RuntimeJobStore) withPlatformRuntimeJobTx(ctx context.Context, action string, fn func(context.Context, coredb.Tx) error) error {
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	requestID, _ := api.ResolveRequestID("")
	return coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    action,
		RequestID: requestID,
		ActorID:   "service:storefront-api-base-jobs",
	}, fn)
}

func v2004RuntimeJobStoreUnavailable(environment string) error {
	if compatibilityTelemetryRequiresPersistentBackend(environment) {
		return errors.New("V2-004 runtime job database is required for staging and production")
	}
	return nil
}

func (s *v2050RuntimeJobStore) ReadRawCompatibilityObservations(ctx context.Context, window jobs.CompatibilityAggregateWindow) ([]apiversioning.RawCompatibilityObservation, error) {
	if s == nil || s.Telemetry == nil {
		if err := missingPersistentCompatibilityTelemetryError(environmentFromRuntimeJobStore(s)); err != nil {
			return nil, err
		}
		return []apiversioning.RawCompatibilityObservation{}, nil
	}
	return s.Telemetry.ReadRawCompatibilityObservations(ctx, window.Start, window.End)
}

func (s *v2050RuntimeJobStore) PersistCompatibilityAggregate(ctx context.Context, persistence jobs.CompatibilityAggregatePersistence) error {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if s == nil || strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return nil
		}
		return errors.New("route registry database is required for compatibility aggregate persistence")
	}
	if !v2050CompleteUTCWindow(persistence.WindowStart, persistence.WindowEnd, 15*time.Minute, s.now()) {
		return fmt.Errorf("compatibility aggregate window must be a completed aligned UTC window: %s..%s", persistence.WindowStart, persistence.WindowEnd)
	}
	if len(persistence.Buckets) == 0 {
		return nil
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api.mobile_compatibility_aggregate.persist",
		RequestID: "00000000-0000-4000-8000-000000050710",
		ActorID:   "system:api-versioning-jobs",
	}, func(ctx context.Context, tx coredb.Tx) error {
		for _, bucket := range persistence.Buckets {
			rounded := any(nil)
			if bucket.PrivacyThresholdMet {
				rounded = bucket.DistinctInstallCountRounded
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO api_compatibility_observation (
				  bucket_start, bucket_duration_minutes, app, platform, native_version, runtime_version,
				  api_client_version, route_pattern, method, decision, cohort_type, request_count,
				  unsupported_request_count, distinct_install_hll, distinct_install_hll_cardinality,
				  distinct_install_count_rounded, privacy_threshold_met, source_window_start, source_window_end
				)
				SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
				WHERE NOT EXISTS (
				  SELECT 1
				  FROM api_compatibility_observation
				  WHERE bucket_start = $1
				    AND app IS NOT DISTINCT FROM $3::text
				    AND platform IS NOT DISTINCT FROM $4::text
				    AND native_version IS NOT DISTINCT FROM $5::text
				    AND runtime_version IS NOT DISTINCT FROM $6::text
				    AND api_client_version IS NOT DISTINCT FROM $7::text
				    AND route_pattern = $8
				    AND method = $9
				    AND decision = $10
				    AND cohort_type = $11
				    AND source_window_start = $18
				    AND source_window_end = $19
				)
			`, bucket.BucketStart, bucket.BucketDurationMinutes,
				nullStringOrNil(bucket.App), nullStringOrNil(bucket.Platform), nullStringOrNil(bucket.NativeVersionBucket),
				nullStringOrNil(bucket.RuntimeVersionBucket), nullStringOrNil(bucket.APIClientVersionBucket),
				bucket.RoutePattern, bucket.Method, bucket.Decision, bucket.CohortType, bucket.RequestCount,
				bucket.UnsupportedRequestCount, bucket.DistinctInstallHLL, bucket.DistinctInstallHLLCardinality,
				rounded, bucket.PrivacyThresholdMet,
				bucket.SourceWindowStart, bucket.SourceWindowEnd); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *v2050RuntimeJobStore) CountActiveMobileTelemetrySince(ctx context.Context, since time.Time) (map[string]int, error) {
	if s == nil || s.Telemetry == nil {
		if err := missingPersistentCompatibilityTelemetryError(environmentFromRuntimeJobStore(s)); err != nil {
			return nil, err
		}
		return map[string]int{}, nil
	}
	return s.Telemetry.CountActiveMobileTelemetrySince(ctx, since)
}

func (s *v2050RuntimeJobStore) DeleteRawCompatibilityObservationsBefore(ctx context.Context, before time.Time) error {
	if s == nil || s.Telemetry == nil {
		if err := missingPersistentCompatibilityTelemetryError(environmentFromRuntimeJobStore(s)); err != nil {
			return err
		}
		return nil
	}
	return s.Telemetry.DeleteRawCompatibilityObservationsBefore(ctx, before)
}

func (s *v2050RuntimeJobStore) RecordCompatibilityAggregateAudit(ctx context.Context, event string, result jobs.CompatibilityAggregateRunResult) error {
	return s.writeJobAudit(ctx, event, result.IdempotencyKey, map[string]any{
		"window_start":       result.WindowStart.UTC().Format(time.RFC3339),
		"window_end":         result.WindowEnd.UTC().Format(time.RFC3339),
		"persisted_buckets":  result.PersistedBuckets,
		"no_telemetry_alert": result.NoTelemetryAlert,
	})
}

func (s *v2050RuntimeJobStore) ListActiveEASRollouts(ctx context.Context) ([]jobs.ActiveEASRolloutMonitorTarget, error) {
	store, closeStore, err := s.easRolloutMonitorStore(ctx)
	if err != nil {
		return nil, err
	}
	if store == nil {
		return []jobs.ActiveEASRolloutMonitorTarget{}, nil
	}
	defer closeStore()
	return store.ListActiveEASRollouts(ctx)
}

func (s *v2050RuntimeJobStore) ReadEASRolloutMetrics(ctx context.Context, input jobs.EASRolloutMonitorInput) (jobs.EASRolloutMetrics, error) {
	if s != nil && s.EASRolloutMetrics != nil {
		return s.EASRolloutMetrics.ReadEASRolloutMetrics(ctx, input)
	}
	return jobs.EASRolloutMetrics{
		CrashFreeSessionsPercent:      0,
		APIErrorRatePercent:           100,
		VersionPolicyErrorRatePercent: 100,
		UpdateFailureRatePercent:      100,
		SupportSpikeCount:             1_000_000,
	}, nil
}

func (s *v2050RuntimeJobStore) ReadEASRolloutConsecutiveBreachDuration(ctx context.Context, input jobs.EASRolloutMonitorInput, blockReasons []string) (time.Duration, error) {
	store, closeStore, err := s.easRolloutMonitorStore(ctx)
	if err != nil {
		return 0, err
	}
	if store == nil {
		return 0, nil
	}
	defer closeStore()
	return store.ReadEASRolloutConsecutiveBreachDuration(ctx, input, blockReasons)
}

func (s *v2050RuntimeJobStore) AppendEASRolloutMonitorEvidence(ctx context.Context, evidence jobs.EASRolloutMonitorEvidence) error {
	store, closeStore, err := s.easRolloutMonitorStore(ctx)
	if err != nil {
		return err
	}
	if store == nil {
		return nil
	}
	defer closeStore()
	return store.AppendEASRolloutMonitorEvidence(ctx, evidence)
}

func (s *v2050RuntimeJobStore) easRolloutMonitorStore(ctx context.Context) (*jobs.EASRolloutMonitorPostgresStore, func(), error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if s == nil || strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return nil, func() {}, nil
		}
		return nil, func() {}, errors.New("route registry database is required for EAS rollout monitoring")
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return nil, func() {}, err
	}
	return jobs.NewEASRolloutMonitorPostgresStore(pool, s), pool.Close, nil
}

func (s *v2050RuntimeJobStore) ListSunsetGateCandidates(ctx context.Context) ([]jobs.SunsetGateCandidate, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if s == nil || strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return []jobs.SunsetGateCandidate{}, nil
		}
		return nil, errors.New("route registry database is required for sunset gate evaluation")
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `
		SELECT route_version_id::text, route_pattern, method, mobile_impact_matrix, sunset_gate_evidence
		FROM api_route_version
		WHERE status = 'deprecated'
		  AND mobile_impact_matrix <> '{}'::jsonb
		ORDER BY route_pattern, method
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := []jobs.SunsetGateCandidate{}
	for rows.Next() {
		var candidate jobs.SunsetGateCandidate
		var rawImpact []byte
		var rawEvidence []byte
		if err := rows.Scan(&candidate.RouteVersionID, &candidate.RoutePattern, &candidate.Method, &rawImpact, &rawEvidence); err != nil {
			return nil, err
		}
		candidate.AffectedSurfaces = parseSunsetGateSurfaces(rawImpact)
		candidate.ReleaseApproved, candidate.PlatformApproved = sunsetGateCandidateApprovalStateFromEvidence(rawEvidence)
		candidates = append(candidates, candidate)
	}
	return candidates, rows.Err()
}

func (s *v2050RuntimeJobStore) ReadSunsetGateObservationWindows(ctx context.Context, candidate jobs.SunsetGateCandidate, windowStart time.Time, windowEnd time.Time) ([]apiversioning.CompatibilityObservationWindow, error) {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if s == nil || strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return []apiversioning.CompatibilityObservationWindow{}, nil
		}
		return nil, errors.New("route registry database is required for sunset gate observation reads")
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `
		SELECT route_pattern, method, COALESCE(app, ''), COALESCE(platform, ''),
		       COALESCE(native_version, ''), COALESCE(api_client_version, ''), cohort_type,
		       source_window_start, source_window_end, request_count, unsupported_request_count,
		       COALESCE(distinct_install_hll, ''::bytea), distinct_install_hll_cardinality,
		       COALESCE(distinct_install_count_rounded, 0), privacy_threshold_met
		FROM api_compatibility_observation
		WHERE source_window_start >= $1
		  AND source_window_end <= $2
		  AND (
		    route_pattern = $3
		    OR (cohort_type = 'active_install' AND route_pattern = '/v1/_meta/version-policy')
		  )
		  AND (method = $4 OR (cohort_type = 'active_install' AND method = 'GET'))
		ORDER BY source_window_start, source_window_end, app, platform, cohort_type
	`, windowStart.UTC(), windowEnd.UTC(), candidate.RoutePattern, strings.ToUpper(candidate.Method))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []apiversioning.CompatibilityObservationWindow{}
	for rows.Next() {
		var window apiversioning.CompatibilityObservationWindow
		if err := rows.Scan(
			&window.RoutePattern,
			&window.Method,
			&window.App,
			&window.Platform,
			&window.NativeVersionBucket,
			&window.APIClientVersionBucket,
			&window.CohortType,
			&window.SourceWindowStart,
			&window.SourceWindowEnd,
			&window.RequestCount,
			&window.UnsupportedRequestCount,
			&window.DistinctInstallHLL,
			&window.DistinctInstallHLLCardinality,
			&window.DistinctInstallCountRounded,
			&window.PrivacyThresholdMet,
		); err != nil {
			return nil, err
		}
		result = append(result, window)
	}
	return result, rows.Err()
}

func (s *v2050RuntimeJobStore) PersistSunsetGateEvidence(ctx context.Context, persistence jobs.SunsetGateEvidencePersistence) error {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if s == nil || strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return nil
		}
		return errors.New("route registry database is required for sunset gate evidence persistence")
	}
	body, err := json.Marshal(persistence.Payload)
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return coredb.WithPlatformGlobal(ctx, pool, coredb.PlatformContext{
		TenantID:  coredb.PlatformTenantID,
		Action:    "api.sunset_gate_evidence.persist",
		RequestID: "00000000-0000-4000-8000-000000050712",
		ActorID:   "system:api-versioning-jobs",
	}, func(ctx context.Context, tx coredb.Tx) error {
		_, err := tx.Exec(ctx, sunsetGateEvidencePersistenceSQL(), persistence.RouteVersionID, string(body))
		return err
	})
}

func (s *v2050RuntimeJobStore) RecordSunsetGateEvaluateAudit(ctx context.Context, event string, result jobs.SunsetGateEvaluateRunResult) error {
	return s.writeJobAudit(ctx, event, result.IdempotencyKey, map[string]any{
		"window_start":       result.WindowStart.UTC().Format(time.RFC3339),
		"window_end":         result.WindowEnd.UTC().Format(time.RFC3339),
		"evaluated_routes":   result.EvaluatedRoutes,
		"persisted_evidence": result.PersistedEvidence,
		"all_passed":         result.AllPassed,
	})
}

func (s *v2050RuntimeJobStore) CompareRouteRegistry(ctx context.Context, plan jobs.RouteRegistryReconcilePlan) ([]string, error) {
	var registry *apiversioning.RegistryStore
	if strings.TrimSpace(s.RegistryDatabaseURL) != "" {
		pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
		if err != nil {
			return nil, err
		}
		defer pool.Close()
		registry = apiversioning.NewRegistryStore(pool)
	}
	report, err := apiversioning.ReconcileStartupRouteRegistry(ctx, registry, s.RuntimeRoutes, apiversioning.ReconcileOptions{Environment: plan.Environment})
	mismatches := make([]string, 0, len(report.Mismatches))
	for _, mismatch := range report.Mismatches {
		mismatches = append(mismatches, mismatch.MismatchType+" "+strings.TrimSpace(mismatch.Method+" "+mismatch.RoutePattern))
	}
	return mismatches, err
}

func (s *v2050RuntimeJobStore) RecordRouteRegistryReconcileAudit(ctx context.Context, event string, result jobs.RouteRegistryReconcileResult) error {
	return s.writeJobAudit(ctx, event, result.IdempotencyKey, map[string]any{
		"environment":    result.Plan.Environment,
		"mismatch_count": len(result.Mismatches),
		"alert":          result.Alert,
	})
}

func (s *v2050RuntimeJobStore) AuditDeprecatedRouteHeaders(ctx context.Context, filter jobs.DeprecationHeaderAuditFilter) ([]jobs.DeprecationHeaderAuditMiss, error) {
	if strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return []jobs.DeprecationHeaderAuditMiss{}, nil
		}
		return nil, errors.New("route registry database is required for deprecation header audit")
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `
		SELECT route_pattern, method
		FROM api_route_version
		WHERE status = $1
		  AND updated_at <= $2
		  AND (replacement_route IS NULL OR migration_doc_url IS NULL)
		ORDER BY route_pattern, method
	`, filter.RouteStatus, filter.SampleBefore)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	misses := []jobs.DeprecationHeaderAuditMiss{}
	for rows.Next() {
		var miss jobs.DeprecationHeaderAuditMiss
		if err := rows.Scan(&miss.RoutePattern, &miss.Method); err != nil {
			return nil, err
		}
		misses = append(misses, miss)
	}
	return misses, rows.Err()
}

func (s *v2050RuntimeJobStore) RecordDeprecationHeaderAudit(ctx context.Context, event string, result jobs.DeprecationHeaderAuditResult) error {
	return s.writeJobAudit(ctx, event, result.IdempotencyKey, map[string]any{
		"sample_before":        result.Filter.SampleBefore.UTC().Format(time.RFC3339),
		"missing_header_count": result.MissingHeaderCount,
	})
}

func (s *v2050RuntimeJobStore) ListMobilePolicyDeadlines(ctx context.Context) ([]jobs.MobilePolicyDeadline, error) {
	if strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		if strings.EqualFold(s.Environment, api.EnvironmentLocal) {
			return []jobs.MobilePolicyDeadline{}, nil
		}
		return nil, errors.New("route registry database is required for mobile policy deadline enforcement")
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	rows, err := pool.Query(ctx, `
		SELECT policy_id::text, app, platform, grace_started_at + (grace_period_days * interval '1 day') AS grace_deadline_at
		FROM mobile_compatibility_policy
		WHERE status = 'active'
		  AND decision_mode <> 'enforce'
		  AND grace_started_at IS NOT NULL
		ORDER BY app, platform, policy_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	deadlines := []jobs.MobilePolicyDeadline{}
	for rows.Next() {
		var deadline jobs.MobilePolicyDeadline
		if err := rows.Scan(&deadline.PolicyID, &deadline.App, &deadline.Platform, &deadline.GraceDeadlineAt); err != nil {
			return nil, err
		}
		deadlines = append(deadlines, deadline)
	}
	return deadlines, rows.Err()
}

func (s *v2050RuntimeJobStore) EmitMobilePolicyDeadlineSignal(ctx context.Context, signal jobs.MobilePolicyDeadlineSignal) error {
	return s.writeJobAudit(ctx, "api.mobile_policy_deadline_signal", "mobile_policy_deadline_enforcer/"+signal.PolicyID, map[string]any{
		"policy_id": signal.PolicyID,
		"app":       signal.App,
		"platform":  signal.Platform,
		"signal":    signal.Signal,
	})
}

func (s *v2050RuntimeJobStore) RecordMobilePolicyDeadlineAudit(ctx context.Context, event string, result jobs.MobilePolicyDeadlineRunResult) error {
	return s.writeJobAudit(ctx, event, result.IdempotencyKey, map[string]any{
		"emitted_signals": result.EmittedSignals,
	})
}

func (s *v2050RuntimeJobStore) writeJobAudit(ctx context.Context, event string, idempotencyKey string, safeDiff map[string]any) error {
	if s == nil || strings.TrimSpace(s.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(ctx, s.RegistryDatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	entry := audit.Entry{
		TenantID:          coredb.PlatformTenantID,
		RequestID:         "00000000-0000-4000-8000-000000050711",
		ActorType:         "system",
		ActorID:           "system:api-versioning-jobs",
		Capability:        "api.versioning.jobs",
		Action:            event,
		TargetType:        "api_versioning_job",
		TargetID:          event,
		Decision:          "allow",
		Reason:            "scheduled",
		IdempotencyScope:  event,
		IdempotencyKey:    idempotencyKey,
		SafeDiff:          safeDiff,
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         s.now(),
		HighRiskAbortable: true,
	}
	return audit.RequiredWrite(ctx, audit.NewPostgresWriter(pool), entry)
}

func (s *v2050RuntimeJobStore) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func v2050CompleteUTCWindow(start, end time.Time, duration time.Duration, now time.Time) bool {
	start = start.UTC()
	end = end.UTC()
	if start.IsZero() || end.IsZero() || duration <= 0 || !end.After(start) {
		return false
	}
	if end.Sub(start) != duration {
		return false
	}
	windowSeconds := int64(duration / time.Second)
	if windowSeconds <= 0 || int64((24*time.Hour)/time.Second)%windowSeconds != 0 {
		return false
	}
	if start.Unix()%windowSeconds != 0 || end.Unix()%windowSeconds != 0 {
		return false
	}
	now = now.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	completeEnd := time.Unix((now.Unix()/windowSeconds)*windowSeconds, 0).UTC()
	return !end.After(completeEnd)
}

func sunsetGateEvidencePersistenceSQL() string {
	payload := sunsetGateEvidenceMergedPayloadSQL()
	return fmt.Sprintf(`
			UPDATE api_route_version
			SET sunset_gate_evidence = %s,
			    expected_version = CASE WHEN sunset_gate_evidence IS DISTINCT FROM %s THEN expected_version + 1 ELSE expected_version END,
			    updated_at = CASE WHEN sunset_gate_evidence IS DISTINCT FROM %s THEN now() ELSE updated_at END
			WHERE route_version_id = $1
			  AND status = 'deprecated'
		`, payload, payload, payload)
}

func sunsetGateEvidenceMergedPayloadSQL() string {
	return `jsonb_strip_nulls($2::jsonb || jsonb_build_object(
				'release_owner_approved', COALESCE(sunset_gate_evidence->'release_owner_approved', $2::jsonb->'release_owner_approved'),
				'api_platform_owner_approved', COALESCE(sunset_gate_evidence->'api_platform_owner_approved', $2::jsonb->'api_platform_owner_approved'),
				'release_owner_approval_id', COALESCE(sunset_gate_evidence->'release_owner_approval_id', $2::jsonb->'release_owner_approval_id'),
				'release_owner_approval_actor_id', COALESCE(sunset_gate_evidence->'release_owner_approval_actor_id', $2::jsonb->'release_owner_approval_actor_id'),
				'api_platform_owner_approval_id', COALESCE(sunset_gate_evidence->'api_platform_owner_approval_id', $2::jsonb->'api_platform_owner_approval_id'),
				'api_platform_owner_approval_actor_id', COALESCE(sunset_gate_evidence->'api_platform_owner_approval_actor_id', $2::jsonb->'api_platform_owner_approval_actor_id')
			))`
}

func sunsetGateCandidateApprovalStateFromEvidence(raw []byte) (bool, bool) {
	if len(raw) == 0 {
		return false, false
	}
	var payload struct {
		ReleaseOwnerApproved            bool   `json:"release_owner_approved"`
		APIPlatformOwnerApproved        bool   `json:"api_platform_owner_approved"`
		ReleaseOwnerApprovalID          string `json:"release_owner_approval_id"`
		ReleaseOwnerApprovalActorID     string `json:"release_owner_approval_actor_id"`
		APIPlatformOwnerApprovalID      string `json:"api_platform_owner_approval_id"`
		APIPlatformOwnerApprovalActorID string `json:"api_platform_owner_approval_actor_id"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return false, false
	}
	releaseApproved := payload.ReleaseOwnerApproved ||
		strings.TrimSpace(payload.ReleaseOwnerApprovalID) != "" ||
		strings.TrimSpace(payload.ReleaseOwnerApprovalActorID) != ""
	platformApproved := payload.APIPlatformOwnerApproved ||
		strings.TrimSpace(payload.APIPlatformOwnerApprovalID) != "" ||
		strings.TrimSpace(payload.APIPlatformOwnerApprovalActorID) != ""
	return releaseApproved, platformApproved
}

func parseSunsetGateSurfaces(raw []byte) []apiversioning.SunsetGateSurface {
	var envelope struct {
		Surfaces         []sunsetSurfaceRecord `json:"surfaces"`
		AffectedSurfaces []sunsetSurfaceRecord `json:"affected_surfaces"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &envelope) == nil {
		surfaces := sunsetSurfacesFromRecords(envelope.Surfaces)
		surfaces = append(surfaces, sunsetSurfacesFromRecords(envelope.AffectedSurfaces)...)
		if len(surfaces) > 0 {
			return surfaces
		}
	}
	var nested map[string]map[string]map[string]string
	if len(raw) > 0 && json.Unmarshal(raw, &nested) == nil {
		surfaces := []apiversioning.SunsetGateSurface{}
		for app, platforms := range nested {
			for platform, config := range platforms {
				native, nativeErr := apiversioning.ParseSemVer(config["min_compatible_native_version"])
				client, clientErr := apiversioning.ParseSemVer(config["min_compatible_api_client_version"])
				if nativeErr != nil || clientErr != nil {
					continue
				}
				surfaces = append(surfaces, apiversioning.SunsetGateSurface{
					App:                           app,
					Platform:                      platform,
					MinCompatibleNativeVersion:    native,
					MinCompatibleAPIClientVersion: client,
				})
			}
		}
		return surfaces
	}
	return []apiversioning.SunsetGateSurface{}
}

type sunsetSurfaceRecord struct {
	App                           string `json:"app"`
	Platform                      string `json:"platform"`
	MinCompatibleNativeVersion    string `json:"min_compatible_native_version"`
	MinCompatibleAPIClientVersion string `json:"min_compatible_api_client_version"`
}

func sunsetSurfacesFromRecords(records []sunsetSurfaceRecord) []apiversioning.SunsetGateSurface {
	surfaces := []apiversioning.SunsetGateSurface{}
	for _, record := range records {
		native, nativeErr := apiversioning.ParseSemVer(record.MinCompatibleNativeVersion)
		client, clientErr := apiversioning.ParseSemVer(record.MinCompatibleAPIClientVersion)
		if nativeErr != nil || clientErr != nil {
			continue
		}
		surfaces = append(surfaces, apiversioning.SunsetGateSurface{
			App:                           record.App,
			Platform:                      record.Platform,
			MinCompatibleNativeVersion:    native,
			MinCompatibleAPIClientVersion: client,
		})
	}
	return surfaces
}

func nullStringOrNil(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func newProductionAdminService(config runtimeConfig) *apiversioning.AdminService {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-050 admin store unavailable: %v", err)
		return nil
	}
	service := apiversioning.NewAdminService(apiversioning.NewPostgresAdminStore(pool), nil)
	return &service
}

func newProductionCompatibilityStateResolver(config runtimeConfig) apiversioning.CompatibilityStateResolver {
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		log.Printf("V2-050 compatibility state store unavailable: %v", err)
		return nil
	}
	return apiversioning.NewRegistryStore(pool)
}

func productionAdminContextResolver(config runtimeConfig) httpserver.AdminContextResolver {
	expectedHash := strings.ToLower(strings.TrimSpace(config.AdminBearerTokenSHA256))
	if expectedHash == "" || strings.TrimSpace(config.AdminContextHMACSecret) == "" || len(config.AdminCapabilities) == 0 {
		return nil
	}
	return func(r *http.Request, requestID string) (apiversioning.AdminRequestContext, error) {
		token, ok := bearerToken(r.Header.Get("Authorization"))
		if !ok || sha256Hex(token) != expectedHash {
			return apiversioning.AdminRequestContext{}, httpserver.AdminProblemError("auth.identity_session_invalid")
		}
		claims, err := signedAdminContextFromRequest(r, config.AdminContextHMACSecret)
		if err != nil {
			return apiversioning.AdminRequestContext{}, httpserver.AdminProblemError("auth.identity_session_invalid")
		}
		if err := claims.validate(config.AdminCapabilities, time.Now().UTC()); err != nil {
			return apiversioning.AdminRequestContext{}, err
		}
		return apiversioning.AdminRequestContext{
			ActorID:                    claims.ActorID,
			ActorType:                  valueOrDefault(claims.ActorType, apiversioning.ActorTypeHuman),
			RequestID:                  requestID,
			IdempotencyKey:             strings.TrimSpace(r.Header.Get("Idempotency-Key")),
			Capabilities:               append([]string(nil), claims.Capabilities...),
			FreshStepUp:                claims.freshStepUp(time.Now().UTC()),
			ReleaseApproval:            claims.ReleaseApprovalID != "" && claims.ReleaseApprovalActorID != "",
			ReleaseApprovalActorID:     claims.ReleaseApprovalActorID,
			APIPlatformOwnerApproval:   claims.APIPlatformOwnerApprovalID != "" && claims.APIPlatformOwnerActorID != "",
			APIPlatformOwnerActorID:    claims.APIPlatformOwnerActorID,
			SecuritySREApproval:        claims.SecuritySREApprovalID != "" && claims.SecuritySREApprovalActorID != "",
			SecuritySREApprovalActorID: claims.SecuritySREApprovalActorID,
			ApproverActorIDs:           claims.approverActorIDs(),
		}, nil
	}
}

const (
	adminContextHeader          = "X-Zapna-Admin-Context"
	adminContextSignatureHeader = "X-Zapna-Admin-Context-Signature"
)

type signedAdminContextClaims struct {
	ActorID                    string   `json:"actor_id"`
	ActorType                  string   `json:"actor_type"`
	Capabilities               []string `json:"capabilities"`
	ExpiresAt                  string   `json:"expires_at"`
	StepUpEvidenceID           string   `json:"step_up_evidence_id"`
	StepUpExpiresAt            string   `json:"step_up_expires_at"`
	ReleaseApprovalID          string   `json:"release_approval_id"`
	ReleaseApprovalActorID     string   `json:"release_approval_actor_id"`
	APIPlatformOwnerApprovalID string   `json:"api_platform_owner_approval_id"`
	APIPlatformOwnerActorID    string   `json:"api_platform_owner_actor_id"`
	SecuritySREApprovalID      string   `json:"security_sre_approval_id"`
	SecuritySREApprovalActorID string   `json:"security_sre_approval_actor_id"`
	AdditionalApproverActorIDs []string `json:"approver_actor_ids"`
}

func signedAdminContextFromRequest(r *http.Request, secret string) (signedAdminContextClaims, error) {
	encoded := strings.TrimSpace(r.Header.Get(adminContextHeader))
	signature := strings.TrimPrefix(strings.TrimSpace(r.Header.Get(adminContextSignatureHeader)), "sha256=")
	if encoded == "" || signature == "" {
		return signedAdminContextClaims{}, errors.New("missing signed admin context")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(encoded))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(signature), []byte(expected)) {
		return signedAdminContextClaims{}, errors.New("invalid signed admin context")
	}
	body, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return signedAdminContextClaims{}, err
	}
	var claims signedAdminContextClaims
	if err := json.Unmarshal(body, &claims); err != nil {
		return signedAdminContextClaims{}, err
	}
	return claims, nil
}

func (c signedAdminContextClaims) validate(allowedCapabilities []string, now time.Time) error {
	if c.ActorID == "" || len(c.Capabilities) == 0 {
		return httpserver.AdminProblemError("auth.identity_session_invalid")
	}
	expiresAt, err := time.Parse(time.RFC3339, c.ExpiresAt)
	if err != nil || !expiresAt.After(now) {
		return httpserver.AdminProblemError("auth.identity_session_invalid")
	}
	allowed := map[string]struct{}{}
	for _, capability := range allowedCapabilities {
		allowed[capability] = struct{}{}
	}
	for _, capability := range c.Capabilities {
		if _, ok := allowed[capability]; !ok {
			return httpserver.AdminProblemError("auth.capability_denied")
		}
	}
	return nil
}

func (c signedAdminContextClaims) freshStepUp(now time.Time) bool {
	if c.StepUpEvidenceID == "" {
		return false
	}
	expiresAt, err := time.Parse(time.RFC3339, c.StepUpExpiresAt)
	return err == nil && expiresAt.After(now)
}

func (c signedAdminContextClaims) approverActorIDs() []string {
	values := append([]string{}, c.AdditionalApproverActorIDs...)
	values = append(values, c.ReleaseApprovalActorID, c.APIPlatformOwnerActorID, c.SecuritySREApprovalActorID)
	return uniqueNonEmpty(values)
}

func uniqueNonEmpty(values []string) []string {
	result := []string{}
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func valueOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func bearerToken(header string) (string, bool) {
	prefix := "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return token, token != ""
}

func serve(ctx context.Context, server *http.Server, shutdownTimeout time.Duration) error {
	listener, err := net.Listen("tcp", server.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", server.Addr, err)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.Serve(listener)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown: %w", err)
		}
		err := <-errCh
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func readinessCheckerFromEnv(environment string, lookup envLookup) api.ReadinessChecker {
	return configuredReadinessChecker{environment: environment, lookup: lookup}
}

func (c configuredReadinessChecker) Check(context.Context) []api.DependencyStatus {
	failClosed := c.environment == api.EnvironmentStaging || c.environment == api.EnvironmentProduction
	statuses := make([]api.DependencyStatus, 0, len(requiredReadinessDependencies))
	for _, dependency := range requiredReadinessDependencies {
		value, ok := c.lookup(dependency.Env)
		ready := !failClosed
		detail := ""
		if ok {
			ready = readinessValue(value)
			if !ready {
				detail = "reported unready"
			}
		} else if failClosed {
			detail = "not configured"
		}
		if detailValue, ok := c.lookup(dependency.Env + "_DETAIL"); ok {
			detail = strings.TrimSpace(detailValue)
		}
		statuses = append(statuses, api.DependencyStatus{Name: dependency.Name, Ready: ready, Detail: detail})
	}
	return statuses
}

func (c runtimeDependencyReadinessChecker) Check(ctx context.Context) []api.DependencyStatus {
	if c.base == nil {
		return nil
	}
	statuses := c.base.Check(ctx)
	for index := range statuses {
		detail, failed := c.failures[statuses[index].Name]
		if !failed {
			continue
		}
		statuses[index].Ready = false
		statuses[index].Detail = detail
	}
	return statuses
}

const (
	stepUpJWKSPublicKeysEnv = "ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON"
	stepUpSigningKeyEnv     = "ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON"
)

type stepUpJWKSPublicKeyConfig struct {
	KeyID       string `json:"kid"`
	X           string `json:"x"`
	PublishAt   string `json:"publish_at"`
	NotBefore   string `json:"not_before"`
	RetiredAt   string `json:"retired_at"`
	RetainUntil string `json:"retain_until"`
}

type stepUpSigningKeyConfig struct {
	KeyID       string `json:"kid"`
	D           string `json:"d"`
	X           string `json:"x"`
	PublishAt   string `json:"publish_at"`
	NotBefore   string `json:"not_before"`
	RetiredAt   string `json:"retired_at"`
	RetainUntil string `json:"retain_until"`
}

func productionStepUpVerificationKeys(provider authstepup.StepUpJWKSProvider) []authstepup.StepUpVerificationKey {
	switch typed := provider.(type) {
	case authstepup.StaticStepUpJWKSProvider:
		return append([]authstepup.StepUpVerificationKey(nil), typed.Keys...)
	case *authstepup.StaticStepUpJWKSProvider:
		if typed == nil {
			return nil
		}
		return append([]authstepup.StepUpVerificationKey(nil), typed.Keys...)
	default:
		return nil
	}
}

func stepUpJWKSProviderFromEnv(lookup envLookup) (authstepup.StepUpJWKSProvider, error) {
	raw := strings.TrimSpace(stringFromEnv(lookup, stepUpJWKSPublicKeysEnv, ""))
	if raw == "" {
		return nil, nil
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	var records []stepUpJWKSPublicKeyConfig
	if err := decoder.Decode(&records); err != nil {
		return nil, fmt.Errorf("%s: %w", stepUpJWKSPublicKeysEnv, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%s: must contain one JSON array", stepUpJWKSPublicKeysEnv)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s: at least one public key is required when configured", stepUpJWKSPublicKeysEnv)
	}
	keys := make([]authstepup.StepUpVerificationKey, 0, len(records))
	for i, record := range records {
		key, err := record.verificationKey()
		if err != nil {
			return nil, fmt.Errorf("%s[%d]: %w", stepUpJWKSPublicKeysEnv, i, err)
		}
		keys = append(keys, key)
	}
	if _, err := authstepup.BuildStepUpJWKS(keys, time.Now().UTC()); err != nil {
		return nil, fmt.Errorf("%s: %w", stepUpJWKSPublicKeysEnv, err)
	}
	return authstepup.StaticStepUpJWKSProvider{Keys: keys}, nil
}

func stepUpSigningKeyFromEnv(lookup envLookup) (authstepup.StepUpSigningKey, bool, error) {
	raw := strings.TrimSpace(stringFromEnv(lookup, stepUpSigningKeyEnv, ""))
	if raw == "" {
		return authstepup.StepUpSigningKey{}, false, nil
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	var record stepUpSigningKeyConfig
	if err := decoder.Decode(&record); err != nil {
		return authstepup.StepUpSigningKey{}, false, fmt.Errorf("%s: %w", stepUpSigningKeyEnv, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return authstepup.StepUpSigningKey{}, false, fmt.Errorf("%s: must contain one JSON object", stepUpSigningKeyEnv)
	}
	key, err := record.signingKey()
	if err != nil {
		return authstepup.StepUpSigningKey{}, false, fmt.Errorf("%s: %w", stepUpSigningKeyEnv, err)
	}
	return key, true, nil
}

func (c stepUpJWKSPublicKeyConfig) verificationKey() (authstepup.StepUpVerificationKey, error) {
	publicKey, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(c.X))
	if err != nil || len(publicKey) != ed25519.PublicKeySize {
		return authstepup.StepUpVerificationKey{}, errors.New("x must be a base64url Ed25519 public key")
	}
	publishAt, err := parseRequiredRFC3339("publish_at", c.PublishAt)
	if err != nil {
		return authstepup.StepUpVerificationKey{}, err
	}
	notBefore, err := parseOptionalRFC3339("not_before", c.NotBefore)
	if err != nil {
		return authstepup.StepUpVerificationKey{}, err
	}
	retiredAt, err := parseOptionalRFC3339("retired_at", c.RetiredAt)
	if err != nil {
		return authstepup.StepUpVerificationKey{}, err
	}
	retainUntil, err := parseOptionalRFC3339("retain_until", c.RetainUntil)
	if err != nil {
		return authstepup.StepUpVerificationKey{}, err
	}
	return authstepup.StepUpVerificationKey{
		KeyID:       strings.TrimSpace(c.KeyID),
		Algorithm:   authstepup.StepUpTokenAlgorithm,
		Audience:    authstepup.StepUpTokenAudience,
		Use:         authstepup.StepUpKeyUseSignature,
		PublicKey:   append(ed25519.PublicKey(nil), publicKey...),
		PublishAt:   publishAt,
		NotBefore:   notBefore,
		RetiredAt:   retiredAt,
		RetainUntil: retainUntil,
	}, nil
}

func (c stepUpSigningKeyConfig) signingKey() (authstepup.StepUpSigningKey, error) {
	seed, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(c.D))
	if err != nil || len(seed) != ed25519.SeedSize {
		return authstepup.StepUpSigningKey{}, errors.New("d must be a base64url Ed25519 private seed")
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	publicKey := privateKey.Public().(ed25519.PublicKey)
	if strings.TrimSpace(c.X) != "" {
		configuredPublicKey, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(c.X))
		if err != nil || len(configuredPublicKey) != ed25519.PublicKeySize {
			return authstepup.StepUpSigningKey{}, errors.New("x must be a base64url Ed25519 public key")
		}
		if !bytes.Equal(configuredPublicKey, publicKey) {
			return authstepup.StepUpSigningKey{}, errors.New("x does not match d")
		}
	}
	publishAt, err := parseRequiredRFC3339("publish_at", c.PublishAt)
	if err != nil {
		return authstepup.StepUpSigningKey{}, err
	}
	notBefore, err := parseOptionalRFC3339("not_before", c.NotBefore)
	if err != nil {
		return authstepup.StepUpSigningKey{}, err
	}
	retiredAt, err := parseOptionalRFC3339("retired_at", c.RetiredAt)
	if err != nil {
		return authstepup.StepUpSigningKey{}, err
	}
	retainUntil, err := parseOptionalRFC3339("retain_until", c.RetainUntil)
	if err != nil {
		return authstepup.StepUpSigningKey{}, err
	}
	return authstepup.StepUpSigningKey{
		KeyID:       strings.TrimSpace(c.KeyID),
		Algorithm:   authstepup.StepUpTokenAlgorithm,
		Audience:    authstepup.StepUpTokenAudience,
		Use:         authstepup.StepUpKeyUseSignature,
		PrivateKey:  privateKey,
		PublicKey:   publicKey,
		PublishAt:   publishAt,
		NotBefore:   notBefore,
		RetiredAt:   retiredAt,
		RetainUntil: retainUntil,
	}, nil
}

func parseRequiredRFC3339(field string, value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Time{}, fmt.Errorf("%s is required", field)
	}
	return parseOptionalRFC3339(field, value)
}

func parseOptionalRFC3339(field string, value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%s must be RFC3339", field)
	}
	return parsed.UTC(), nil
}

func readinessValue(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "ready", "ok", "healthy":
		return true
	default:
		return false
	}
}

func mobileKillSwitchFromEnv(lookup envLookup) mobileKillSwitchConfig {
	return mobileKillSwitchConfig{
		BlockAll:  readinessValue(stringFromEnv(lookup, "ZAPNA_CORE_MOBILE_KILL_SWITCH_BLOCK_ALL", "")),
		Apps:      setFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_MOBILE_KILL_SWITCH_APPS", "")),
		Platforms: setFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_MOBILE_KILL_SWITCH_PLATFORMS", "")),
		Channels:  setFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_MOBILE_KILL_SWITCH_CHANNELS", "")),
		Routes:    setFromCSV(stringFromEnv(lookup, "ZAPNA_CORE_MOBILE_KILL_SWITCH_ROUTES", "")),
	}
}

func mobileKillSwitchEvaluator(config mobileKillSwitchConfig) httpserver.MobileKillSwitchEvaluator {
	return func(_ *http.Request, mobile apiversioning.MobileHeaders, route apiversioning.RouteContext) bool {
		if config.BlockAll {
			return true
		}
		return containsSet(config.Apps, mobile.App) ||
			containsSet(config.Platforms, mobile.Platform) ||
			containsSet(config.Channels, mobile.UpdateChannel) ||
			containsSet(config.Routes, route.Pattern)
	}
}

func setFromCSV(value string) map[string]struct{} {
	result := map[string]struct{}{}
	for _, item := range strings.Split(value, ",") {
		item = strings.ToLower(strings.TrimSpace(item))
		if item != "" {
			result[item] = struct{}{}
		}
	}
	return result
}

func setValuesFromCSV(value string) []string {
	result := []string{}
	seen := map[string]struct{}{}
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

func containsSet(values map[string]struct{}, value string) bool {
	if len(values) == 0 {
		return false
	}
	_, ok := values[strings.ToLower(strings.TrimSpace(value))]
	return ok
}

func configureCompatibilityTelemetry(ctx context.Context, config *runtimeConfig) (func(), error) {
	if config == nil || config.CompatibilityTelemetry != nil {
		return func() {}, nil
	}
	if compatibilityTelemetryAllowsInProcess(*config) {
		config.CompatibilityTelemetry = apiversioning.NewTransientCompatibilityTelemetrySink(nil)
		return func() {}, nil
	}
	if !strings.EqualFold(strings.TrimSpace(config.CompatibilityTelemetryBackend), "persistent_stream") {
		return func() {}, nil
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return func() {}, missingPersistentCompatibilityTelemetryError(config.Environment)
	}
	pool, err := pgxpool.New(ctx, config.RegistryDatabaseURL)
	if err != nil {
		return func() {}, fmt.Errorf("connect persistent compatibility telemetry: %w", err)
	}
	cleanup := func() { pool.Close() }
	if err := verifyPersistentCompatibilityTelemetry(ctx, pool); err != nil {
		cleanup()
		return func() {}, err
	}
	config.CompatibilityTelemetry = apiversioning.NewPostgresCompatibilityTelemetrySink(pool, nil)
	return cleanup, nil
}

func verifyPersistentCompatibilityTelemetry(ctx context.Context, pool *pgxpool.Pool) error {
	if pool == nil {
		return errors.New("persistent compatibility telemetry database is unavailable")
	}
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("persistent compatibility telemetry database ping: %w", err)
	}
	var ready bool
	if err := pool.QueryRow(ctx, `
		SELECT to_regclass('public.api_raw_compatibility_observation') IS NOT NULL
	`).Scan(&ready); err != nil {
		return fmt.Errorf("verify persistent compatibility telemetry table: %w", err)
	}
	if !ready {
		return errors.New("persistent compatibility telemetry table api_raw_compatibility_observation is unavailable")
	}
	rows, err := pool.Query(ctx, `SELECT install_id_hash FROM api_raw_compatibility_observation LIMIT 0`)
	if err != nil {
		return fmt.Errorf("verify persistent compatibility telemetry schema: %w", err)
	}
	rows.Close()
	return nil
}

func compatibilityTelemetryUsesTransient(backend string) bool {
	return strings.TrimSpace(backend) == "" || strings.EqualFold(strings.TrimSpace(backend), "transient")
}

func compatibilityTelemetryAllowsInProcess(config runtimeConfig) bool {
	if !compatibilityTelemetryUsesTransient(config.CompatibilityTelemetryBackend) {
		return false
	}
	return config.Environment != api.EnvironmentStaging && config.Environment != api.EnvironmentProduction
}

func compatibilityTelemetryBackendProductionSafe(backend string) bool {
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case "persistent_stream":
		return true
	default:
		return false
	}
}

func ensureCompatibilityTelemetryAvailable(config runtimeConfig) error {
	if !compatibilityTelemetryRequiresPersistentBackend(config.Environment) {
		return nil
	}
	if config.CompatibilityTelemetry != nil {
		return nil
	}
	return missingPersistentCompatibilityTelemetryError(config.Environment)
}

func missingPersistentCompatibilityTelemetryError(environment string) error {
	if !compatibilityTelemetryRequiresPersistentBackend(environment) {
		return nil
	}
	return errors.New("persistent compatibility telemetry backend is unavailable for staging and production")
}

func compatibilityTelemetryRequiresPersistentBackend(environment string) bool {
	environment = strings.ToLower(strings.TrimSpace(environment))
	return environment == api.EnvironmentStaging || environment == api.EnvironmentProduction
}

func environmentFromRuntimeJobStore(store *v2050RuntimeJobStore) string {
	if store == nil {
		return ""
	}
	return store.Environment
}

func validateRuntimeConfig(config runtimeConfig) error {
	switch config.Environment {
	case api.EnvironmentLocal, api.EnvironmentCI, api.EnvironmentStaging, api.EnvironmentProduction:
	default:
		return fmt.Errorf("invalid environment %q", config.Environment)
	}
	switch config.Listener {
	case api.ListenerPublic, api.ListenerInternal:
	default:
		return fmt.Errorf("invalid listener %q", config.Listener)
	}
	if config.Addr == "" {
		return errors.New("addr is required")
	}
	if config.PublicAddr == "" || config.InternalAddr == "" || config.PublicAddr == config.InternalAddr {
		return errors.New("distinct public and internal listener addresses are required")
	}
	switch strings.ToLower(strings.TrimSpace(config.CompatibilityTelemetryBackend)) {
	case "", "transient", "persistent_stream":
	default:
		return fmt.Errorf("invalid compatibility telemetry backend %q", config.CompatibilityTelemetryBackend)
	}
	switch config.OperatorStepUpMode {
	case "", operatorStepUpModeTOTP, operatorStepUpModeRecentSession:
	default:
		return errors.New("ZAPNA_CORE_OPERATOR_STEP_UP_MODE must be totp or recent_session")
	}
	switch config.CatalogApprovalMode {
	case "", catalogApprovalModeTwoPerson, catalogApprovalModeOwner:
	default:
		return errors.New("ZAPNA_CORE_CATALOG_APPROVAL_MODE must be two_person or owner")
	}
	if (config.Environment == api.EnvironmentStaging || config.Environment == api.EnvironmentProduction) &&
		!compatibilityTelemetryBackendProductionSafe(config.CompatibilityTelemetryBackend) {
		return errors.New("persistent compatibility telemetry backend is required for staging and production")
	}
	if (config.Environment == api.EnvironmentStaging || config.Environment == api.EnvironmentProduction) &&
		strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return errors.New("durable idempotency store database URL is required for staging and production")
	}
	for name, value := range map[string]time.Duration{
		"read-header-timeout": config.ReadHeaderTimeout,
		"read-timeout":        config.ReadTimeout,
		"write-timeout":       config.WriteTimeout,
		"idle-timeout":        config.IdleTimeout,
		"shutdown-timeout":    config.ShutdownTimeout,
	} {
		if value <= 0 {
			return fmt.Errorf("%s must be positive", name)
		}
	}
	return nil
}

func validateRuntimeOwnerSignupConfig(config runtimeConfig) error {
	if !config.OwnerSignupEnabled {
		if strings.TrimSpace(config.MSG91OTPAuthKey) != "" ||
			strings.TrimSpace(config.MSG91OTPWidgetID) != "" ||
			strings.TrimSpace(config.MSG91OTPBaseURL) != "" ||
			config.AuthOTPDemoEnabled ||
			strings.TrimSpace(config.AuthOTPDemoCode) != "" ||
			len(config.AuthOTPDemoPhoneE164s) != 0 ||
			strings.TrimSpace(config.OwnerSignupKratosSchemaID) != "" {
			return errors.New("MSG91 owner-signup configuration requires ZAPNA_CORE_OWNER_SIGNUP_ENABLED")
		}
		return nil
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return errors.New("ZAPNA_DATABASE_URL is required when owner signup is enabled")
	}
	if _, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret)); err != nil {
		return errors.New("ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET must contain at least 32 bytes when owner signup is enabled")
	}
	if !config.AuthOTPDemoEnabled &&
		(strings.TrimSpace(config.AuthOTPDemoCode) != "" || len(config.AuthOTPDemoPhoneE164s) != 0) {
		return errors.New("demo OTP configuration requires ZAPNA_CORE_AUTH_OTP_DEMO_ENABLED")
	}
	if _, err := newRuntimeOTPTransport(config); err != nil {
		if config.AuthOTPDemoEnabled {
			return errors.New("development-only demo OTP configuration is invalid")
		}
		return errors.New("MSG91 owner-signup OTP configuration is invalid")
	}
	kratosHTTPClient, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		return errors.New("Kratos owner-signup HTTPS configuration is invalid")
	}
	if _, err := owneronboarding.NewKratosIdentityProvisioner(
		owneronboarding.KratosIdentityConfig{
			AdminURL:   config.KratosAdminURL,
			AdminToken: config.KratosAdminBearerToken,
			SchemaID:   config.OwnerSignupKratosSchemaID,
			PhoneTrait: config.OwnerSignupKratosPhoneTrait,
			Client:     kratosHTTPClient,
		},
	); err != nil {
		return errors.New("Kratos owner-signup identity configuration is invalid")
	}
	return nil
}

func validateRuntimeOTPLoginConfig(config runtimeConfig) error {
	if !config.OwnerSignupEnabled {
		return nil
	}
	tenantID := strings.TrimSpace(config.CatalogReadTenantID)
	if tenantID != "" && (!api.IsUUID(tenantID) || tenantID == coredb.PlatformTenantID) {
		return errors.New("ZAPNA_CORE_CATALOG_READ_TENANT_ID must identify the pilot tenant when OTP login is enabled")
	}
	if !catalogReadSessionAuthConfigured(config) {
		return errors.New("V2-026 session authority configuration is required when OTP login is enabled")
	}
	client, err := newKratosRuntimeHTTPClient(config)
	if err != nil {
		return errors.New("Kratos OTP login HTTPS configuration is invalid")
	}
	if _, err := authstepup.NewKratosWidgetSessionIssuer(authstepup.KratosWidgetSessionConfig{
		PublicURL:  config.KratosPublicURL,
		AdminURL:   config.KratosAdminURL,
		AdminToken: config.KratosAdminBearerToken,
		SchemaID:   config.OwnerSignupKratosSchemaID,
		PhoneTrait: config.OwnerSignupKratosPhoneTrait,
		HTTPClient: client,
	}); err != nil {
		return errors.New("Kratos OTP login session configuration is invalid")
	}
	return nil
}

func newKratosRuntimeHTTPClient(config runtimeConfig) (*http.Client, error) {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, errors.New("default HTTP transport unavailable")
	}
	cloned := transport.Clone()
	cloned.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12}
	if caFile := strings.TrimSpace(config.KratosTLSCAFile); caFile != "" {
		certificate, err := readBoundedRegularFile(caFile, 1024*1024)
		if err != nil {
			return nil, errors.New("Kratos TLS CA file unavailable")
		}
		roots, err := x509.SystemCertPool()
		if err != nil || roots == nil {
			roots = x509.NewCertPool()
		}
		if !roots.AppendCertsFromPEM(certificate) {
			return nil, errors.New("Kratos TLS CA file invalid")
		}
		cloned.TLSClientConfig.RootCAs = roots
	}
	return &http.Client{
		Timeout:   5 * time.Second,
		Transport: cloned,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

func validateRuntimeOperatorImportConfig(config runtimeConfig) error {
	if !config.OperatorImportRuntimeEnabled {
		return nil
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return errors.New("ZAPNA_DATABASE_URL is required when operator import runtime is enabled")
	}
	if len(strings.TrimSpace(config.OperatorImportMappingCursorSecret)) < 32 {
		return errors.New("ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_CURSOR_SECRET must contain at least 32 bytes when operator import runtime is enabled")
	}
	if !operatorImportMappingInternalServiceConfigured(config) {
		return errors.New("operator import internal mapping service identity is required when operator import runtime is enabled")
	}
	providerKey := mapping.ProviderKey(strings.ToLower(strings.TrimSpace(config.OperatorImportMappingProvider)))
	if providerKey == "" {
		providerKey = mapping.ProviderNone
	}
	if providerKey == mapping.ProviderFake {
		return errors.New("fake mapping provider is not allowed in a production runtime")
	}
	providerConfig := mapping.MappingProviderConfig{
		Key:           providerKey,
		ModelID:       strings.TrimSpace(config.OperatorImportMappingModel),
		AllowedModels: append([]string(nil), config.OperatorImportMappingAllowedModels...),
		APIKey:        strings.TrimSpace(config.OperatorImportMappingAPIKey),
		Timeout:       config.OperatorImportMappingTimeout,
	}
	if err := mapping.ValidateMappingRuntimeConfig(mapping.MappingRuntimeConfig{
		CursorSecret: []byte(strings.TrimSpace(config.OperatorImportMappingCursorSecret)),
		Provider:     providerConfig,
	}); err != nil {
		// Keep provider configuration errors closed. In particular, never include
		// the backend API key or any other secret material in an error string.
		return errors.New("operator import mapping provider configuration unavailable")
	}
	return nil
}

func operatorImportMappingInternalServiceConfigured(config runtimeConfig) bool {
	return validServiceTokenSHA256(config.OperatorImportMappingInternalTokenHash) &&
		api.IsUUID(strings.TrimSpace(config.OperatorImportMappingInternalActorID)) &&
		api.IsUUID(strings.TrimSpace(config.OperatorImportMappingInternalTenantID)) &&
		api.IsUUID(strings.TrimSpace(config.OperatorImportMappingInternalStoreID)) &&
		api.IsUUID(strings.TrimSpace(config.OperatorImportMappingInternalOutletID))
}

func validateRuntimeCatalogReadConfig(config runtimeConfig) error {
	environment := strings.ToLower(strings.TrimSpace(config.Environment))
	if environment != api.EnvironmentStaging && environment != api.EnvironmentProduction {
		return nil
	}
	if !config.CatalogPublishedReadsEnabled {
		return nil
	}
	if strings.TrimSpace(config.CatalogReadCursorSecret) == "" {
		return errors.New("ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET is required when catalog published reads are enabled")
	}
	if _, err := pgxpool.ParseConfig(config.RegistryDatabaseURL); err != nil {
		return fmt.Errorf("ZAPNA_DATABASE_URL must be a valid catalog database URL when catalog published reads are enabled: %w", err)
	}
	if !catalogReadSessionAuthConfigured(config) && !catalogReadServiceTokenAuthConfigured(config) {
		return errors.New("catalog published reads require session auth or catalog service token auth in staging and production")
	}
	return nil
}

func validateRuntimeCatalogPublishConfig(config runtimeConfig) error {
	environment := strings.ToLower(strings.TrimSpace(config.Environment))
	if environment != api.EnvironmentStaging && environment != api.EnvironmentProduction {
		return nil
	}
	if !config.CatalogPublishApplyEnabled {
		return nil
	}
	if _, err := pgxpool.ParseConfig(config.RegistryDatabaseURL); err != nil {
		return fmt.Errorf("ZAPNA_DATABASE_URL must be a valid catalog database URL when catalog publish apply is enabled: %w", err)
	}
	if !catalogPublishServiceTokenAuthConfigured(config) {
		return errors.New("catalog publish apply requires catalog publish service token auth in staging and production")
	}
	return nil
}

func validateRuntimeCatalogSnapshotConfig(config runtimeConfig) error {
	environment := strings.ToLower(strings.TrimSpace(config.Environment))
	if environment != api.EnvironmentStaging && environment != api.EnvironmentProduction {
		return nil
	}
	if !config.CatalogOrderingEnabled {
		return nil
	}
	if strings.ToLower(strings.TrimSpace(config.Listener)) != api.ListenerInternal {
		return nil
	}
	if _, err := pgxpool.ParseConfig(config.RegistryDatabaseURL); err != nil {
		return fmt.Errorf("ZAPNA_DATABASE_URL must be a valid catalog database URL when catalog ordering is enabled: %w", err)
	}
	if !catalogSnapshotServiceTokenAuthConfigured(config) {
		return errors.New("catalog ordering requires catalog checkout snapshot service token auth in staging and production")
	}
	return nil
}

func validateRuntimeCatalogVisibilityConfig(config runtimeConfig) error {
	environment := strings.ToLower(strings.TrimSpace(config.Environment))
	if environment != api.EnvironmentStaging && environment != api.EnvironmentProduction {
		return nil
	}
	if !config.CatalogOperatorVisibilityEnabled {
		return nil
	}
	if _, err := pgxpool.ParseConfig(config.RegistryDatabaseURL); err != nil {
		return fmt.Errorf("ZAPNA_DATABASE_URL must be a valid catalog database URL when catalog operator visibility is enabled: %w", err)
	}
	if !catalogReadSessionAuthConfigured(config) {
		return errors.New("catalog operator visibility requires session auth in staging and production")
	}
	if !catalogVisibilityScopeConfigured(config) {
		return errors.New("catalog operator visibility requires configured catalog publish tenant/store/outlet scope in staging and production")
	}
	return nil
}

func catalogReadSessionAuthConfigured(config runtimeConfig) bool {
	if _, err := authstepup.NewReferenceHasher([]byte(config.AuthReferenceHMACSecret)); err != nil {
		return false
	}
	return strings.TrimSpace(config.RegistryDatabaseURL) != "" &&
		strings.TrimSpace(config.AuthReferenceHMACSecret) != "" &&
		strings.TrimSpace(config.KratosPublicURL) != "" &&
		strings.TrimSpace(config.KratosAdminURL) != "" &&
		strings.TrimSpace(config.KratosAdminBearerToken) != "" &&
		strings.TrimSpace(config.StepUpTokenIssuer) != "" &&
		len(productionStepUpVerificationKeys(config.StepUpJWKSProvider)) > 0
}

func catalogReadServiceTokenAuthConfigured(config runtimeConfig) bool {
	return strings.TrimSpace(config.CatalogReadTokenHash) != "" &&
		strings.TrimSpace(config.CatalogReadActorID) != "" &&
		strings.TrimSpace(config.CatalogReadTenantID) != "" &&
		catalogReadActorType(config.CatalogReadActorType) != ""
}

func catalogPublishServiceTokenAuthConfigured(config runtimeConfig) bool {
	return strings.TrimSpace(config.CatalogPublishTokenHash) != "" &&
		safeRuntimeCatalogPublishActorRef(config.CatalogPublishActorID) &&
		api.IsUUID(strings.TrimSpace(config.CatalogPublishTenantID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogPublishStoreID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogPublishOutletID))
}

func catalogVisibilityScopeConfigured(config runtimeConfig) bool {
	return api.IsUUID(strings.TrimSpace(config.CatalogPublishTenantID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogPublishStoreID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogPublishOutletID))
}

func catalogSnapshotServiceTokenAuthConfigured(config runtimeConfig) bool {
	return strings.TrimSpace(config.CatalogSnapshotTokenHash) != "" &&
		safeRuntimeCatalogPublishActorRef(config.CatalogSnapshotActorID) &&
		api.IsUUID(strings.TrimSpace(config.CatalogSnapshotTenantID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogSnapshotStoreID)) &&
		api.IsUUID(strings.TrimSpace(config.CatalogSnapshotOutletID))
}

func parseRunDownstreamServicesConfigured(config runtimeConfig) bool {
	mapping := parseRunDownstreamServiceConfigured(
		config.ParseSampleTokenHash, config.ParseSampleActorID,
		config.ParseSampleTenantID, config.ParseSampleStoreID, config.ParseSampleOutletID,
	)
	handoff := parseRunDownstreamServiceConfigured(
		config.ParseHandoffTokenHash, config.ParseHandoffActorID,
		config.ParseHandoffTenantID, config.ParseHandoffStoreID, config.ParseHandoffOutletID,
	)
	tokenHashes := append(privilegedServiceTokenHashes(config), config.ParseSampleTokenHash, config.ParseHandoffTokenHash)
	actorIDs := append(privilegedServiceActorIDs(config), config.ParseSampleActorID, config.ParseHandoffActorID)
	return mapping && handoff && nonEmptyValuesAreDistinct(tokenHashes...) && nonEmptyValuesAreDistinct(actorIDs...)
}

func parseRunDownstreamServiceConfigured(tokenHash, actorID, tenantID, storeID, outletID string) bool {
	return validServiceTokenSHA256(tokenHash) && api.IsUUID(strings.TrimSpace(actorID)) && api.IsUUID(strings.TrimSpace(tenantID)) &&
		api.IsUUID(strings.TrimSpace(storeID)) && api.IsUUID(strings.TrimSpace(outletID))
}

func safeRuntimeCatalogPublishActorRef(value string) bool {
	return actorref.Valid(value)
}

func validateRuntimeStepUpTokenConfig(config runtimeConfig) error {
	if config.Environment != api.EnvironmentProduction {
		return nil
	}
	if strings.TrimSpace(config.StepUpTokenIssuer) == "" {
		return errors.New("ZAPNA_CORE_STEP_UP_TOKEN_ISSUER is required for production")
	}
	if len(productionStepUpVerificationKeys(config.StepUpJWKSProvider)) == 0 {
		return errors.New("ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON is required for production")
	}
	if !config.StepUpSigningKeyConfigured {
		return errors.New("ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON is required for production")
	}
	published, err := authstepup.BuildStepUpJWKS(productionStepUpVerificationKeys(config.StepUpJWKSProvider), time.Now().UTC())
	if err != nil {
		return fmt.Errorf("ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON: %w", err)
	}
	signingKey := config.StepUpSigningKey.VerificationKey()
	signingPublicKey := base64.RawURLEncoding.EncodeToString(signingKey.PublicKey)
	for _, key := range published.Keys {
		if key.KeyID == signingKey.KeyID && key.X == signingPublicKey {
			return nil
		}
	}
	return errors.New("ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON must match a published ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON key")
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

const maximumRuntimeFileSecretBytes = 64 * 1024

var runtimeFileSecretKeys = map[string]struct{}{
	"ZAPNA_CORE_GOOGLE_MAPS_API_KEY":                   {},
	"ZAPNA_CORE_ADMIN_CONTEXT_HMAC_SECRET":             {},
	"ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET":            {},
	"ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_CURSOR_SECRET": {},
	"ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY":       {},
	"ZAPNA_CORE_STEP_UP_JWKS_PUBLIC_KEYS_JSON":         {},
	"ZAPNA_CORE_STEP_UP_SIGNING_KEY_JSON":              {},
	"ZAPNA_CORE_AUTH_REFERENCE_HMAC_SECRET":            {},
	"ZAPNA_CORE_MSG91_OTP_AUTH_KEY":                    {},
	"ZAPNA_CORE_AUTH_OTP_DEMO_CODE":                    {},
	"ZAPNA_CORE_AUTH_OTP_DEMO_PHONE_E164S":             {},
	"ZAPNA_CORE_KRATOS_ADMIN_BEARER_TOKEN":             {},
}

func resolveRuntimeFileSecrets(lookup envLookup) (envLookup, error) {
	resolved := make(map[string]string, len(runtimeFileSecretKeys))
	for key := range runtimeFileSecretKeys {
		direct, directConfigured := lookup(key)
		filePath, fileConfigured := lookup(key + "_FILE")
		directConfigured = directConfigured && strings.TrimSpace(direct) != ""
		filePath = strings.TrimSpace(filePath)
		fileConfigured = fileConfigured && filePath != ""
		if directConfigured && fileConfigured {
			return nil, fmt.Errorf("%s and %s_FILE are mutually exclusive", key, key)
		}
		if !fileConfigured {
			continue
		}
		value, err := readBoundedRegularFile(filePath, maximumRuntimeFileSecretBytes)
		if err != nil {
			return nil, fmt.Errorf("%s_FILE is unavailable or invalid", key)
		}
		value = bytes.TrimSuffix(value, []byte("\n"))
		value = bytes.TrimSuffix(value, []byte("\r"))
		if len(bytes.TrimSpace(value)) == 0 || bytes.IndexByte(value, 0) >= 0 {
			return nil, fmt.Errorf("%s_FILE is empty or invalid", key)
		}
		resolved[key] = string(value)
	}
	return func(key string) (string, bool) {
		if value, ok := resolved[key]; ok {
			return value, true
		}
		return lookup(key)
	}, nil
}

func readBoundedRegularFile(path string, maximumBytes int64) ([]byte, error) {
	if !filepath.IsAbs(path) || maximumBytes <= 0 {
		return nil, errors.New("absolute bounded file path required")
	}
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 ||
		before.Size() < 1 || before.Size() > maximumBytes {
		return nil, errors.New("regular bounded file required")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	value, err := io.ReadAll(io.LimitReader(file, maximumBytes+1))
	if err != nil || int64(len(value)) > maximumBytes {
		return nil, errors.New("bounded file read failed")
	}
	after, err := file.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		return nil, errors.New("file identity changed")
	}
	return value, nil
}

func stringFromEnv(lookup envLookup, key string, fallback string) string {
	if value, ok := lookup(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func durationFromEnv(lookup envLookup, key string, fallback time.Duration) time.Duration {
	value, ok := lookup(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return duration
}

func int64FromEnv(lookup envLookup, key string, fallback int64) int64 {
	value, ok := lookup(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return -1
	}
	return parsed
}

func intFromEnv(lookup envLookup, key string, fallback int) int {
	parsed := int64FromEnv(lookup, key, int64(fallback))
	converted := int(parsed)
	if int64(converted) != parsed {
		return -1
	}
	return converted
}
