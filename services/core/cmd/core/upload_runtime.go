package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/jobs"
	"github.com/zapna/core/internal/safecast"
	"github.com/zapna/core/internal/uploads"
)

type productionUploadRuntime struct {
	creator                       *uploads.UploadService
	finalizer                     *uploads.UploadFinalizer
	access                        *uploads.UploadAccessService
	securityResolver              httpserver.RouteSecurityResolver
	readiness                     *uploads.UploadReadinessService
	readyForParseSecurityResolver httpserver.RouteSecurityResolver
	readyImageSecurityResolver    httpserver.RouteSecurityResolver
	variantOrigin                 *uploads.VariantOriginService
	variantOriginSecurityResolver httpserver.RouteSecurityResolver
	observability                 *uploads.UploadObservability
	pool                          *pgxpool.Pool
	worker                        *jobs.UploadProcessScheduler
	parseRunStarter               *importparser.ParseRunStarter
	parseRunReader                *importparser.ParseRunReadService
	parseRunSource                *uploads.ReadyStockSheetSourceService
	parseRunRuntime               *jobs.ImportParseRuntime
	rawReadPool                   *pgxpool.Pool
	parseRunCursorSecret          []byte
	operatorPool                  *pgxpool.Pool
}

type uploadDecryptKeyJSON struct {
	ID        string `json:"id"`
	KeyBase64 string `json:"key_base64"`
}

const (
	uploadS3RawPrefixDefault           = "raw"
	uploadS3VariantPrefixDefault       = "variants"
	uploadS3RegionEnvironment          = "ZAPNA_CORE_UPLOAD_S3_REGION"
	uploadS3BucketEnvironment          = "ZAPNA_CORE_UPLOAD_S3_BUCKET"
	uploadS3KMSKeyIDEnvironment        = "ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID"
	uploadS3RawPrefixEnvironment       = "ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX"
	uploadS3VariantPrefixEnvironment   = "ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX"
	uploadS3EndpointEnvironment        = "ZAPNA_CORE_UPLOAD_S3_ENDPOINT"
	uploadS3AddressingStyleEnvironment = "ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE"
	uploadS3TLSCAFileEnvironment       = "ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE"
	uploadPublicBaseURLEnvironment     = "ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL"
	uploadSyntheticRuntimeEnvironment  = "ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"
)

func buildProductionUploadRuntime(config runtimeConfig, sessionService authstepup.SessionAPI) (productionUploadRuntime, error) {
	if uploadProviderConfigRequested(config) && validateUploadProviderConfig(config) != nil {
		return productionUploadRuntime{}, errors.New("V2-029 upload provider configuration unavailable")
	}
	if !uploadRuntimeConfigured(config) || strings.TrimSpace(config.RegistryDatabaseURL) == "" {
		return productionUploadRuntime{}, nil
	}
	pool, err := pgxpool.New(context.Background(), config.RegistryDatabaseURL)
	if err != nil {
		return productionUploadRuntime{}, errors.New("V2-029 upload database configuration unavailable")
	}
	if err := jobs.RequireImportParseRiverSchema(context.Background(), pool); err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-033 parser worker database configuration unavailable")
	}
	keyring, err := uploadStorageReferenceKeyring(config)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload storage reference configuration unavailable")
	}
	storage, err := uploads.NewS3Storage(context.Background(), uploadS3StorageConfig(config), keyring)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload provider configuration unavailable")
	}
	uploadObservability, err := uploads.NewUploadObservability(config.Environment)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload observability configuration unavailable")
	}
	storage, err = uploads.NewObservedUploadStorage(storage, uploadObservability)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload storage observability unavailable")
	}
	store := uploads.NewPostgresUploadStore(pool)
	scanner, err := uploads.NewClamdScanner(uploads.ClamdScannerConfig{
		Network: config.UploadClamdNetwork, Address: config.UploadClamdAddress,
		DialTimeout: config.UploadClamdDialTimeout, ScanTimeout: config.UploadClamdScanTimeout,
		MaximumStreamBytes: config.UploadClamdMaximumStreamBytes, Telemetry: uploadObservability,
	})
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload scanner configuration unavailable")
	}
	auditWriter := audit.NewPostgresWriter(pool)
	processor, err := uploads.NewUploadWorkerProcessor(uploads.UploadWorkerProcessorConfig{
		Storage: storage, Scanner: scanner,
		AuditWriter:    auditWriter,
		Telemetry:      uploadObservability,
		GuardTelemetry: uploadObservability,
	})
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload processor configuration unavailable")
	}
	workerBatchSize, err := safecast.FromInt[int32](config.UploadWorkerBatchSize)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload worker configuration unavailable")
	}
	worker, err := jobs.NewUploadProcessScheduler(jobs.UploadProcessSchedulerConfig{
		Store: store, Processor: jobs.TenantUploadProcessUnit{Processor: processor},
		Runner: jobs.DBTenantRunner{Beginner: pool},
		WorkerOptions: jobs.WorkerRunOptions{
			IdempotencyStore: idempotency.NewPostgresStore(pool),
			AuditWriter:      auditWriter,
			IdempotencyTTL:   5 * time.Second,
		},
		PollInterval: config.UploadWorkerPollInterval,
		BatchSize:    workerBatchSize,
		Concurrency:  config.UploadWorkerConcurrency,
		Telemetry:    uploadObservability,
		OnIterationError: func(error) {
			log.Printf("V2-029 upload worker iteration failed")
		},
	})
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, errors.New("V2-029 upload worker configuration unavailable")
	}
	access := uploads.NewUploadAccessService(store, time.Now)
	supportResolver := uploads.NewExactUploadSupportResolver(pool)
	runtime := productionUploadRuntime{
		creator: uploads.NewUploadService(uploads.UploadServiceConfig{
			Transactions:   store,
			Storage:        storage,
			GuardTelemetry: uploadObservability,
		}),
		finalizer: uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
			Store:           store,
			Storage:         storage,
			ExecutorActorID: config.UploadFinalizerActorID,
			GuardTelemetry:  uploadObservability,
		}),
		access:               access,
		observability:        uploadObservability,
		readiness:            uploads.NewUploadReadinessService(store, time.Now, uploadObservability),
		parseRunSource:       uploads.NewReadyStockSheetSourceService(store, storage, time.Now),
		pool:                 pool,
		worker:               worker,
		parseRunCursorSecret: []byte(config.CatalogReadCursorSecret),
	}
	runtime.securityResolver = productionUploadRouteSecurityResolver(
		sessionService,
		access,
		supportResolver,
		uploads.Scope{
			TenantID: config.UploadReadyForParseTenantID,
			StoreID:  config.UploadReadyForParseStoreID,
			OutletID: config.UploadReadyForParseOutletID,
		},
	)
	runtime.readyForParseSecurityResolver = productionUploadReadinessRouteSecurityResolver(config, false)
	runtime.readyImageSecurityResolver = productionUploadReadinessRouteSecurityResolver(config, true)
	if uploadVariantOriginConfigurationRequested(config) {
		if !uploadVariantOriginConfigured(config) {
			pool.Close()
			return productionUploadRuntime{}, errors.New("V2-029 upload variant-origin configuration unavailable")
		}
		spoolInfo, statErr := os.Lstat(config.UploadVariantOriginSpoolDirectory)
		if statErr != nil || !spoolInfo.IsDir() || spoolInfo.Mode()&os.ModeSymlink != 0 {
			pool.Close()
			return productionUploadRuntime{}, errors.New("V2-029 upload variant-origin spool unavailable")
		}
		runtime.variantOrigin, err = uploads.NewVariantOriginService(uploads.VariantOriginServiceConfig{
			Store: store, Storage: storage,
			Scope: uploads.Scope{
				TenantID: config.UploadVariantOriginTenantID,
				StoreID:  config.UploadVariantOriginStoreID,
				OutletID: config.UploadVariantOriginOutletID,
			},
			ActorID: config.UploadVariantOriginActorID, SpoolDirectory: config.UploadVariantOriginSpoolDirectory,
			GuardTelemetry: uploadObservability,
		})
		if err != nil {
			pool.Close()
			return productionUploadRuntime{}, errors.New("V2-029 upload variant-origin service unavailable")
		}
		runtime.variantOriginSecurityResolver = productionUploadVariantOriginRouteSecurityResolver(config)
		if runtime.variantOriginSecurityResolver == nil {
			pool.Close()
			return productionUploadRuntime{}, errors.New("V2-029 upload variant-origin identity unavailable")
		}
	}
	runtime.rawReadPool, err = openImportParserRawPool(context.Background(), config.ParserRawDatabaseURL)
	if err != nil {
		pool.Close()
		return productionUploadRuntime{}, err
	}
	return runtime, nil
}

func (runtime *productionUploadRuntime) ConfigureParseRun(ctx context.Context, parserVersion string) error {
	if runtime == nil || runtime.pool == nil || runtime.readiness == nil || runtime.parseRunSource == nil {
		return importparser.ErrParseRunWorkerConfiguration
	}
	worker := importparser.NewParseRunWorker(importparser.ParseRunWorkerConfig{
		Store: importparser.NewPostgresParseRunWorkerStore(runtime.pool), Readiness: runtime.readiness,
		Source: runtime.parseRunSource, Limits: importparser.DefaultParserLimits(),
	})
	workerRuntime, err := jobs.NewImportParseRuntime(ctx, runtime.pool, worker)
	if err != nil {
		return err
	}
	starter, err := buildProductionParseRunStarter(runtime.pool, runtime.readiness, workerRuntime.Enqueuer(), parserVersion)
	if err != nil {
		return err
	}
	runtime.parseRunRuntime = workerRuntime
	runtime.parseRunStarter = starter
	runtime.parseRunReader = importparser.NewParseRunReadService(importparser.ParseRunReadServiceConfig{
		Store:       importparser.NewPostgresParseRunReadStore(runtime.pool, runtime.rawReadPool),
		AuditWriter: audit.NewPostgresWriter(runtime.pool), CursorSecret: runtime.parseRunCursorSecret,
	})
	return nil
}

func productionUploadVariantOriginRouteSecurityResolver(config runtimeConfig) httpserver.RouteSecurityResolver {
	return scopedServiceTokenRouteSecurityResolver(scopedServiceTokenRouteConfig{
		TokenSHA256: config.UploadVariantOriginTokenHash,
		ActorID:     config.UploadVariantOriginActorID,
		Scope: uploads.Scope{
			TenantID: config.UploadVariantOriginTenantID,
			StoreID:  config.UploadVariantOriginStoreID,
			OutletID: config.UploadVariantOriginOutletID,
		},
		Capability: authz.CapabilityUploadVariantOriginRead, ObjectType: "product_image_variant",
		ObjectIDPathParameter: "variant_ref", ExposeScopeOnObject: true,
	})
}

func productionUploadReadinessRouteSecurityResolver(config runtimeConfig, image bool) httpserver.RouteSecurityResolver {
	resolver := scopedServiceTokenRouteConfig{
		TokenSHA256: config.UploadReadyForParseTokenHash,
		ActorID:     config.UploadReadyForParseActorID,
		Scope:       uploads.Scope{TenantID: config.UploadReadyForParseTenantID, StoreID: config.UploadReadyForParseStoreID, OutletID: config.UploadReadyForParseOutletID},
		Capability:  "upload.ready_for_parse.read", ObjectType: "upload_readiness", ObjectIDPathParameter: "upload_id",
		ExposeScopeOnObject: true, RequireExactScopeHeaders: true,
	}
	if image {
		resolver.TokenSHA256 = config.UploadReadyImageTokenHash
		resolver.ActorID = config.UploadReadyImageActorID
		resolver.Scope = uploads.Scope{TenantID: config.UploadReadyImageTenantID, StoreID: config.UploadReadyImageStoreID, OutletID: config.UploadReadyImageOutletID}
		resolver.Capability = "upload.ready_image.read"
	}
	return scopedServiceTokenRouteSecurityResolver(resolver)
}

func newProductionUploadRuntime(config runtimeConfig, sessionService authstepup.SessionAPI) productionUploadRuntime {
	runtime, err := buildProductionUploadRuntime(config, sessionService)
	if err != nil {
		log.Printf("V2-029 upload runtime unavailable")
		return productionUploadRuntime{}
	}
	return runtime
}

func (runtime productionUploadRuntime) StartWorker(ctx context.Context) func() {
	if runtime.worker == nil {
		return func() {}
	}
	workerCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := runtime.worker.Run(workerCtx); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("V2-029 upload worker stopped unexpectedly")
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

func (runtime productionUploadRuntime) StartParseRunWorker(ctx context.Context) (func(), error) {
	if runtime.parseRunRuntime == nil {
		return func() {}, nil
	}
	if err := runtime.parseRunRuntime.Start(ctx); err != nil {
		return nil, err
	}
	return func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := runtime.parseRunRuntime.Stop(stopCtx); err != nil {
			log.Printf("V2-033 parser worker shutdown failed")
		}
	}, nil
}

func closeParseRunBeforeSharedDependencies(stopParseRun, closeShared func()) func() {
	return func() {
		if stopParseRun != nil {
			stopParseRun()
		}
		if closeShared != nil {
			closeShared()
		}
	}
}

func (runtime productionUploadRuntime) Close() {
	closeImportParseReadPools(
		func() {
			if runtime.rawReadPool != nil {
				runtime.rawReadPool.Close()
			}
		},
		func() {
			if runtime.pool != nil {
				runtime.pool.Close()
			}
			if runtime.operatorPool != nil && runtime.operatorPool != runtime.pool {
				runtime.operatorPool.Close()
			}
		},
	)
}

func closeImportParseReadPools(closeRaw, closeCore func()) {
	if closeRaw != nil {
		closeRaw()
	}
	if closeCore != nil {
		closeCore()
	}
}

func openImportParserRawPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, nil
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.New("V2-033 raw executor database configuration unavailable")
	}
	var canLogin, superuser, bypassRLS, createRole, replication bool
	var rawMember, runtimeMember, maintenanceMember bool
	if err := pool.QueryRow(ctx, `SELECT
		role.rolcanlogin, role.rolsuper, role.rolbypassrls, role.rolcreaterole, role.rolreplication,
		pg_has_role(session_user, 'zapna_import_parser_raw_executor', 'MEMBER'),
		pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER'),
		pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')
		FROM pg_catalog.pg_roles AS role WHERE role.rolname = current_user`).Scan(
		&canLogin, &superuser, &bypassRLS, &createRole, &replication,
		&rawMember, &runtimeMember, &maintenanceMember,
	); err != nil || !canLogin || superuser || bypassRLS || createRole || replication || !rawMember || runtimeMember || maintenanceMember {
		pool.Close()
		return nil, errors.New("V2-033 raw executor database authority unavailable")
	}
	return pool, nil
}

func validateRuntimeImportParserReadConfig(config runtimeConfig) error {
	if uploadRuntimeConfigured(config) && len(config.CatalogReadCursorSecret) < 32 {
		return errors.New("ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET must be at least 32 bytes when the V2-033 parse reader is configured")
	}
	environment := strings.ToLower(strings.TrimSpace(config.Environment))
	if uploadRuntimeConfigured(config) && (environment == api.EnvironmentStaging || environment == api.EnvironmentProduction) && !parseRunDownstreamServicesConfigured(config) {
		return errors.New("V2-033 internal sample and handoff require distinct scoped service identities in staging and production")
	}
	if strings.TrimSpace(config.ParserRawDatabaseURL) == "" {
		return nil
	}
	if _, err := pgxpool.ParseConfig(config.ParserRawDatabaseURL); err != nil {
		return errors.New("ZAPNA_CORE_IMPORT_PARSER_RAW_EXECUTOR_DATABASE_URL must be a valid Postgres URL")
	}
	if strings.TrimSpace(config.RegistryDatabaseURL) != "" && config.ParserRawDatabaseURL == config.RegistryDatabaseURL {
		return errors.New("V2-033 raw executor database identity must be distinct from the core runtime")
	}
	return nil
}

func uploadRuntimeConfigured(config runtimeConfig) bool {
	if validateUploadProviderConfig(config) != nil {
		return false
	}
	for _, value := range []string{
		config.RegistryDatabaseURL,
		config.UploadFinalizerActorID,
		config.UploadClamdAddress,
	} {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	_, err := uuid.Parse(config.UploadFinalizerActorID)
	return err == nil && uploadStorageReferenceKeyringConfigured(config) &&
		(config.UploadClamdNetwork == "tcp" || config.UploadClamdNetwork == "unix") &&
		config.UploadClamdDialTimeout == 3*time.Second && config.UploadClamdScanTimeout == 60*time.Second &&
		uploads.ValidateClamdProductionLimits(uploads.ClamdProductionLimits{
			MaxScanSizeBytes: config.UploadClamdMaxScanSizeBytes,
			MaxFileSizeBytes: config.UploadClamdMaxFileSizeBytes,
			MaxRecursion:     config.UploadClamdMaxRecursion, MaxFiles: config.UploadClamdMaxFiles,
			AlertExceedsMax: config.UploadClamdAlertExceedsMax,
		}) == nil && config.UploadClamdMaximumStreamBytes >= uploads.MaxStockSheetBytes &&
		config.UploadClamdMaximumStreamBytes <= config.UploadClamdMaxFileSizeBytes
}

func validateRuntimeUploadConfig(config runtimeConfig) error {
	requested := uploadProviderConfigRequested(config) || config.UploadSyntheticRuntime
	for _, value := range []string{
		config.UploadStorageRefKeyringFile,
		config.UploadStorageRefPrimaryID, config.UploadStorageRefPrimaryKeyBase64,
		config.UploadFinalizerActorID, config.UploadClamdAddress,
		config.UploadReadyForParseTokenHash, config.UploadReadyForParseActorID,
		config.UploadReadyForParseTenantID, config.UploadReadyForParseStoreID, config.UploadReadyForParseOutletID,
		config.UploadReadyImageTokenHash, config.UploadReadyImageActorID,
		config.UploadReadyImageTenantID, config.UploadReadyImageStoreID, config.UploadReadyImageOutletID,
	} {
		requested = requested || strings.TrimSpace(value) != ""
	}
	if !requested {
		return nil
	}
	if config.UploadSyntheticRuntime && !uploadSyntheticRuntimeEnvironmentAllowed(config.Environment) {
		return errors.New("V2-029 synthetic upload runtime environment is invalid")
	}
	if validateUploadProviderConfig(config) != nil {
		return errors.New("V2-029 upload provider configuration is invalid")
	}
	if !uploadRuntimeConfigured(config) {
		return errors.New("V2-029 upload runtime configuration is invalid")
	}
	if _, err := uploadStorageReferenceKeyring(config); err != nil {
		return errors.New("V2-029 upload storage reference configuration is invalid")
	}
	if _, err := uploads.NewClamdScanner(uploads.ClamdScannerConfig{
		Network: config.UploadClamdNetwork, Address: config.UploadClamdAddress,
		DialTimeout: config.UploadClamdDialTimeout, ScanTimeout: config.UploadClamdScanTimeout,
		MaximumStreamBytes: config.UploadClamdMaximumStreamBytes,
	}); err != nil {
		return errors.New("V2-029 upload scanner configuration is invalid")
	}
	if config.UploadWorkerPollInterval <= 0 || config.UploadWorkerPollInterval > time.Minute ||
		config.UploadWorkerBatchSize < 1 || config.UploadWorkerBatchSize > 100 ||
		config.UploadWorkerConcurrency < 1 || config.UploadWorkerConcurrency > 16 {
		return errors.New("V2-029 upload worker configuration is invalid")
	}
	if (config.Environment == api.EnvironmentStaging || config.Environment == api.EnvironmentProduction) &&
		config.Listener == api.ListenerInternal && !uploadReadinessConsumerAuthConfigured(config) {
		return errors.New("V2-029 internal upload readiness service-token configuration is invalid")
	}
	if uploadVariantOriginConfigurationRequested(config) && !uploadVariantOriginConfigured(config) {
		return errors.New("V2-029 upload variant-origin configuration is invalid")
	}
	return nil
}

func uploadVariantOriginConfigurationRequested(config runtimeConfig) bool {
	for _, value := range []string{
		config.UploadVariantOriginTokenHash, config.UploadVariantOriginActorID,
		config.UploadVariantOriginTenantID, config.UploadVariantOriginStoreID, config.UploadVariantOriginOutletID,
	} {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func uploadVariantOriginConfigured(config runtimeConfig) bool {
	scope := uploads.Scope{
		TenantID: config.UploadVariantOriginTenantID,
		StoreID:  config.UploadVariantOriginStoreID,
		OutletID: config.UploadVariantOriginOutletID,
	}
	spool := strings.TrimSpace(config.UploadVariantOriginSpoolDirectory)
	return validServiceTokenSHA256(config.UploadVariantOriginTokenHash) &&
		config.UploadVariantOriginActorID == uploads.VariantOriginActorID && scope.CanonicalUUIDs() &&
		spool != "" && filepath.IsAbs(spool) && filepath.Clean(spool) == spool &&
		nonEmptyValuesAreDistinct(privilegedServiceTokenHashes(config)...) &&
		nonEmptyValuesAreDistinct(privilegedServiceActorIDs(config)...)
}

func uploadS3StorageConfig(config runtimeConfig) uploads.S3StorageConfig {
	return uploads.S3StorageConfig{
		Region:          config.UploadS3Region,
		Bucket:          config.UploadS3Bucket,
		KMSKeyID:        config.UploadS3KMSKeyID,
		RawPrefix:       config.UploadS3RawPrefix,
		VariantPrefix:   config.UploadS3VariantPrefix,
		TransferTTL:     10 * time.Minute,
		Environment:     config.Environment,
		Endpoint:        config.UploadS3Endpoint,
		AddressingStyle: config.UploadS3AddressingStyle,
		TLSCAFile:       config.UploadS3TLSCAFile,
		PublicBaseURL:   config.UploadPublicBaseURL,
	}
}

func validateUploadProviderConfig(config runtimeConfig) error {
	return uploads.ValidateS3StorageConfig(uploadS3StorageConfig(config))
}

func uploadProviderConfigRequested(config runtimeConfig) bool {
	if config.UploadS3ProviderConfigRequested {
		return true
	}
	for _, value := range []string{
		config.UploadS3Region,
		config.UploadS3Bucket,
		config.UploadS3KMSKeyID,
		config.UploadS3Endpoint,
		string(config.UploadS3AddressingStyle),
		config.UploadS3TLSCAFile,
		config.UploadPublicBaseURL,
	} {
		if value != "" {
			return true
		}
	}
	return config.UploadS3RawPrefix != uploadS3RawPrefixDefault ||
		config.UploadS3VariantPrefix != uploadS3VariantPrefixDefault
}

func uploadS3ProviderEnvironmentRequested(lookup envLookup) bool {
	for _, name := range []string{
		uploadS3RegionEnvironment,
		uploadS3BucketEnvironment,
		uploadS3KMSKeyIDEnvironment,
		uploadS3EndpointEnvironment,
		uploadS3AddressingStyleEnvironment,
		uploadS3TLSCAFileEnvironment,
		uploadPublicBaseURLEnvironment,
	} {
		if _, present := lookup(name); present {
			return true
		}
	}
	for name, defaultValue := range map[string]string{
		uploadS3RawPrefixEnvironment:     uploadS3RawPrefixDefault,
		uploadS3VariantPrefixEnvironment: uploadS3VariantPrefixDefault,
	} {
		if value, present := lookup(name); present && strings.TrimSpace(value) != defaultValue {
			return true
		}
	}
	return false
}

func uploadS3StringFromEnv(lookup envLookup, name string, fallback string) string {
	if value, present := lookup(name); present {
		return value
	}
	return fallback
}

func uploadS3ForbiddenEnvironmentRequested(lookup envLookup) bool {
	for _, name := range []string{
		"ZAPNA_CORE_UPLOAD_S3_USE_PATH_STYLE",
		"ZAPNA_CORE_UPLOAD_S3_ALLOW_INSECURE_TEST_ENDPOINT",
		"ZAPNA_CORE_UPLOAD_S3_INSECURE_SKIP_VERIFY",
		"ZAPNA_CORE_UPLOAD_S3_ACCESS_KEY_ID",
		"ZAPNA_CORE_UPLOAD_S3_SECRET_ACCESS_KEY",
		"ZAPNA_CORE_UPLOAD_S3_SESSION_TOKEN",
	} {
		if _, present := lookup(name); present {
			return true
		}
	}
	return false
}

func uploadReadinessConsumerAuthConfigured(config runtimeConfig) bool {
	return uploadReadinessServiceTokenConfigured(config, false) && uploadReadinessServiceTokenConfigured(config, true) &&
		nonEmptyValuesAreDistinct(privilegedServiceTokenHashes(config)...) &&
		nonEmptyValuesAreDistinct(privilegedServiceActorIDs(config)...) &&
		config.UploadReadyForParseTenantID == config.UploadReadyImageTenantID &&
		config.UploadReadyForParseStoreID == config.UploadReadyImageStoreID &&
		config.UploadReadyForParseOutletID == config.UploadReadyImageOutletID
}

func privilegedServiceTokenHashes(config runtimeConfig) []string {
	return []string{
		config.AdminBearerTokenSHA256,
		config.UploadReadyForParseTokenHash, config.UploadReadyImageTokenHash, config.UploadVariantOriginTokenHash,
		config.SourceTruthGuardrailTokenHash, config.SourceTruthDiagnosticsTokenHash,
		config.CatalogReadTokenHash, config.CatalogPublishTokenHash, config.CatalogSnapshotTokenHash,
	}
}

func privilegedServiceActorIDs(config runtimeConfig) []string {
	return []string{
		config.UploadReadyForParseActorID, config.UploadReadyImageActorID, config.UploadVariantOriginActorID,
		config.SourceTruthDiagnosticsActorID, config.CatalogReadActorID, config.CatalogPublishActorID,
		config.CatalogSnapshotActorID, config.UploadFinalizerActorID,
	}
}

func nonEmptyValuesAreDistinct(values ...string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, duplicate := seen[value]; duplicate {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

func uploadReadinessServiceTokenConfigured(config runtimeConfig, image bool) bool {
	tokenHash, actorID := config.UploadReadyForParseTokenHash, config.UploadReadyForParseActorID
	scope := uploads.Scope{TenantID: config.UploadReadyForParseTenantID, StoreID: config.UploadReadyForParseStoreID, OutletID: config.UploadReadyForParseOutletID}
	if image {
		tokenHash, actorID = config.UploadReadyImageTokenHash, config.UploadReadyImageActorID
		scope = uploads.Scope{TenantID: config.UploadReadyImageTenantID, StoreID: config.UploadReadyImageStoreID, OutletID: config.UploadReadyImageOutletID}
	}
	return validServiceTokenSHA256(tokenHash) && safeRuntimeCatalogPublishActorRef(actorID) && scope.CanonicalUUIDs()
}

func uploadStorageReferenceKeyring(config runtimeConfig) (*uploads.StorageReferenceKeyring, error) {
	if config.UploadSyntheticRuntime && !uploadSyntheticRuntimeEnvironmentAllowed(config.Environment) {
		return nil, errors.New("synthetic upload storage reference authority is invalid")
	}
	if strings.TrimSpace(config.UploadStorageRefKeyringFile) != "" {
		if strings.TrimSpace(config.UploadStorageRefPrimaryID) != "" || strings.TrimSpace(config.UploadStorageRefPrimaryKeyBase64) != "" ||
			strings.TrimSpace(config.UploadStorageRefDecryptKeysJSON) != "" {
			return nil, errors.New("parallel upload storage reference keyring authorities are invalid")
		}
		if config.UploadSyntheticRuntime {
			return uploads.LoadSyntheticStorageReferenceKeyringFile(config.UploadStorageRefKeyringFile)
		}
		return uploads.LoadStorageReferenceKeyringFile(config.UploadStorageRefKeyringFile)
	}
	if config.UploadSyntheticRuntime {
		return nil, errors.New("synthetic upload storage reference authority requires a mounted keyring")
	}
	primaryMaterial, err := decodeUploadStorageKey(config.UploadStorageRefPrimaryKeyBase64)
	if err != nil {
		return nil, err
	}
	decryptJSON := []uploadDecryptKeyJSON{}
	if value := strings.TrimSpace(config.UploadStorageRefDecryptKeysJSON); value != "" {
		decoder := json.NewDecoder(strings.NewReader(value))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&decryptJSON); err != nil {
			return nil, err
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			return nil, errors.New("upload decrypt key configuration has trailing data")
		}
	}
	decryptOnly := make([]uploads.StorageReferenceKeyConfig, len(decryptJSON))
	for index, item := range decryptJSON {
		material, err := decodeUploadStorageKey(item.KeyBase64)
		if err != nil {
			return nil, err
		}
		decryptOnly[index] = uploads.StorageReferenceKeyConfig{ID: strings.TrimSpace(item.ID), Material: material}
	}
	return uploads.NewStorageReferenceKeyring(
		uploads.StorageReferenceKeyConfig{ID: config.UploadStorageRefPrimaryID, Material: primaryMaterial},
		decryptOnly...,
	)
}

func uploadSyntheticRuntimeFromEnv(lookup envLookup) (bool, error) {
	value, present := lookup(uploadSyntheticRuntimeEnvironment)
	if !present {
		return false, nil
	}
	if value != "true" {
		return false, errors.New("V2-029 synthetic upload runtime flag is invalid")
	}
	return true, nil
}

func uploadSyntheticRuntimeEnvironmentAllowed(environment string) bool {
	return environment == api.EnvironmentLocal || environment == api.EnvironmentCI
}

func uploadStorageReferenceKeyringConfigured(config runtimeConfig) bool {
	fileConfigured := strings.TrimSpace(config.UploadStorageRefKeyringFile) != ""
	environmentConfigured := strings.TrimSpace(config.UploadStorageRefPrimaryID) != "" ||
		strings.TrimSpace(config.UploadStorageRefPrimaryKeyBase64) != "" || strings.TrimSpace(config.UploadStorageRefDecryptKeysJSON) != ""
	return fileConfigured != environmentConfigured
}

func decodeUploadStorageKey(value string) ([]byte, error) {
	material, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(material) != 32 || base64.StdEncoding.EncodeToString(material) != strings.TrimSpace(value) {
		return nil, errors.New("upload storage key is invalid")
	}
	return material, nil
}

func productionUploadRouteSecurityResolver(
	sessionService authstepup.SessionAPI,
	access uploadMetadataReader,
	supportResolver authz.ExactUploadSupportAuthorityResolver,
	assignedCreateScope uploads.Scope,
) httpserver.RouteSecurityResolver {
	authenticator, ok := sessionService.(routeAuthContextService)
	if !ok || authenticator == nil || access == nil || supportResolver == nil {
		return nil
	}
	if !assignedCreateScope.CanonicalUUIDs() {
		assignedCreateScope = uploads.Scope{}
	}
	return func(r *http.Request, record api.RouteRecord) (httpserver.RouteSecurityContext, error) {
		requestID := catalogReadRequestID(r)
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
			Operation:          "upload_route",
		})
		if err != nil {
			return httpserver.RouteSecurityContext{}, errors.New(authstepup.SessionProblemFromError(err).Code)
		}
		authContext := response.Context
		actor := authz.Actor{
			ID:           strings.TrimSpace(authContext.ActorID),
			Type:         string(authContext.ActorType),
			TenantID:     strings.TrimSpace(authContext.TenantID),
			Capabilities: append([]string(nil), authContext.Capabilities.Capabilities...),
		}
		if actor.Type == "tenant_member" {
			actor.MembershipTenantIDs = []string{actor.TenantID}
		}
		uploadID := strings.TrimSpace(chiURLParam(r, "upload_id"))
		caseID := strings.TrimSpace(r.Header.Get("X-Zapna-Support-Case-ID"))
		if actor.Type == "platform_member" && record.OperationID == "getUploadMetadata" {
			return resolveSupportUploadSecurity(r, record, requestID, uploadID, caseID, actor, access, supportResolver)
		}
		return resolveTenantUploadSecurity(r, record, requestID, uploadID, caseID, actor, access, assignedCreateScope)
	}
}

type uploadMetadataReader interface {
	AuthorizationProjection(context.Context, uploads.UploadRequestContext, string) (uploads.UploadAuthorizationProjection, error)
}

func resolveTenantUploadSecurity(
	r *http.Request,
	record api.RouteRecord,
	requestID string,
	uploadID string,
	caseID string,
	actor authz.Actor,
	access uploadMetadataReader,
	assignedCreateScope uploads.Scope,
) (httpserver.RouteSecurityContext, error) {
	requestScope := uploads.Scope{
		TenantID: actor.TenantID,
		StoreID:  strings.TrimSpace(r.Header.Get("X-Zapna-Store-ID")),
		OutletID: strings.TrimSpace(r.Header.Get("X-Zapna-Outlet-ID")),
	}
	object := authz.Object{
		ID: uploadID, Type: "upload", TenantID: requestScope.TenantID, StoreID: requestScope.StoreID, OutletID: requestScope.OutletID,
		SupportCaseID: caseID,
	}
	if actor.Type != "tenant_member" || !requestScope.Complete() || caseID != "" {
		return uploadSecurityContext(actor, object), nil
	}
	if record.OperationID == "createStockSheetUpload" ||
		record.OperationID == "createFreshProduceSheetUpload" ||
		record.OperationID == "createProductImageUpload" {
		object.TenantID = assignedCreateScope.TenantID
		object.StoreID = assignedCreateScope.StoreID
		object.OutletID = assignedCreateScope.OutletID
		object.ID = record.OperationID
		object.Exists = requestScope.Matches(assignedCreateScope)
		return uploadSecurityContext(actor, object), nil
	}
	projection, err := access.AuthorizationProjection(r.Context(), uploads.UploadRequestContext{
		Scope: requestScope, ActorType: actor.Type, ActorID: actor.ID, RequestID: requestID,
	}, uploadID)
	if err == nil {
		object.Exists = true
		object.OwnerActorID = projection.UploadedByActorID
		object.SoftDeleted = projection.State == uploads.StateDeleted
	}
	return uploadSecurityContext(actor, object), nil
}

func resolveSupportUploadSecurity(
	r *http.Request,
	_ api.RouteRecord,
	requestID string,
	uploadID string,
	caseID string,
	actor authz.Actor,
	access uploadMetadataReader,
	supportResolver authz.ExactUploadSupportAuthorityResolver,
) (httpserver.RouteSecurityContext, error) {
	object := authz.Object{ID: uploadID, Type: "upload", SupportCaseID: caseID}
	if !canonicalUploadAuthorityUUID(actor.ID) || !canonicalUploadAuthorityUUID(caseID) || !canonicalUploadAuthorityUUID(uploadID) {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	ctx := uploads.WithSupportResolutionRequestID(r.Context(), requestID)
	cachedResolver := &cachedUploadSupportResolver{delegate: supportResolver}
	grant, err := authz.ResolveExactUploadSupportGrant(ctx, cachedResolver, actor.ID, caseID, uploadID)
	if err != nil {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	scope := cachedResolver.scope
	projection, err := access.AuthorizationProjection(r.Context(), uploads.UploadRequestContext{
		Scope: scope, ActorType: actor.Type, ActorID: actor.ID, RequestID: requestID,
	}, uploadID)
	if err != nil {
		return httpserver.RouteSecurityContext{}, errors.New("object.not_found")
	}
	object.TenantID = scope.TenantID
	object.StoreID = scope.StoreID
	object.OutletID = scope.OutletID
	object.OwnerActorID = projection.UploadedByActorID
	object.Exists = true
	object.ExactUploadSupportGrant = grant
	return uploadSecurityContext(actor, object), nil
}

func canonicalUploadAuthorityUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed.String() == value
}

type cachedUploadSupportResolver struct {
	delegate authz.ExactUploadSupportAuthorityResolver
	scope    uploads.Scope
	err      error
	resolved bool
}

func (resolver *cachedUploadSupportResolver) ResolveExactUploadSupportAuthority(ctx context.Context, actorID string, caseID string, uploadID string) (uploads.Scope, error) {
	if resolver.resolved {
		return resolver.scope, resolver.err
	}
	resolver.resolved = true
	resolver.scope, resolver.err = resolver.delegate.ResolveExactUploadSupportAuthority(ctx, actorID, caseID, uploadID)
	return resolver.scope, resolver.err
}

func uploadSecurityContext(actor authz.Actor, object authz.Object) httpserver.RouteSecurityContext {
	return httpserver.RouteSecurityContext{
		Actor: actor,
		TenantInput: authz.TenantResolutionInput{
			AuthenticatedTenantID: actor.TenantID,
			ObjectTenantID:        object.TenantID,
			PlatformCaseTenantID:  object.TenantID,
		},
		Object: object,
	}
}

func chiURLParam(r *http.Request, name string) string {
	if r == nil {
		return ""
	}
	return chi.URLParam(r, name)
}
