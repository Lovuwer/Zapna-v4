package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authstepup"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/catalogimport"
	"github.com/zapna/core/internal/commercialconfig"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/httpserver"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/jobs"
	"github.com/zapna/core/internal/mapping"
)

// operatorImportRuntime owns one product object graph for the operator-import
// routes.  The graph is assembled here, while HTTP registration remains in
// httpserver. Product services keep ownership of their transactions,
// idempotency records, and audit writes.
type operatorImportRuntime struct {
	pool                   *pgxpool.Pool
	mapping                *mapping.MappingRuntime
	catalogImport          catalogimport.Service
	commercialReader       commercialconfig.Reader
	commercialSnapshot     commercialconfig.CurrentSnapshotReader
	commercialActivation   *commercialconfig.ActivationService
	publishedConfirmation  catalog.PublishedConfirmationReader
	catalogGuards          catalog.CatalogGuardSnapshot
	operatorGuard          *authstepup.ProtectedRouteGuard
	mappingProviderRuntime *jobs.MappingProviderRuntime
	mappingWorkerMu        sync.Mutex
	mappingWorkerStarted   bool
	mappingWorkerStopped   bool
}

func buildOperatorImportRuntime(
	config runtimeConfig,
	sharedPool *pgxpool.Pool,
	sessionService authstepup.SessionAPI,
) (*operatorImportRuntime, error) {
	if !config.OperatorImportRuntimeEnabled {
		return nil, nil
	}
	if sessionService == nil {
		return nil, errors.New("operator import runtime requires the V2-026 session service")
	}
	guard := productionProtectedRouteGuard(sessionService)
	if guard == nil {
		return nil, errors.New("operator import runtime requires the V2-026 protected route guard")
	}

	pool := sharedPool
	if pool == nil {
		if strings.TrimSpace(config.RegistryDatabaseURL) == "" {
			return nil, errors.New("operator import runtime requires ZAPNA_DATABASE_URL")
		}
		parsed, err := pgxpool.ParseConfig(config.RegistryDatabaseURL)
		if err != nil {
			return nil, fmt.Errorf("operator import runtime database configuration unavailable: %w", err)
		}
		pool, err = pgxpool.NewWithConfig(context.Background(), parsed)
		if err != nil {
			return nil, fmt.Errorf("operator import runtime database unavailable: %w", err)
		}
	}

	mappingRuntime, mappingProviderRuntime, err := buildOperatorImportMappingRuntimeWithProviderRuntime(context.Background(), config, pool)
	if err != nil {
		if sharedPool == nil {
			pool.Close()
		}
		return nil, err
	}

	capabilitySource := productionStepUpCapabilitySource{DB: pool}
	importStore := catalogimport.NewPostgresStoreWithApprovalPolicy(
		pool,
		operatorImportCatalogApprovalPolicy(config),
	)
	importService := catalogimport.NewService(importStore, operatorImportCatalogGuards(config), capabilitySource)

	auditWriter := audit.NewPostgresWriter(pool)
	commercialReader := commercialconfig.NewPostgresReader(pool)
	commercialSnapshot := commercialconfig.NewPostgresCurrentSnapshotReader(pool)
	commercialActivation := commercialconfig.NewActivationService(pool, idempotency.NewPostgresStore(pool), auditWriter)

	catalogGuards := catalogGuardSnapshotFromConfig(config)
	confirmationReader := &operatorImportPublishedConfirmationReader{database: pool, guards: catalogGuards}
	return &operatorImportRuntime{
		pool:                   pool,
		mapping:                mappingRuntime,
		catalogImport:          importService,
		commercialReader:       commercialReader,
		commercialSnapshot:     commercialSnapshot,
		commercialActivation:   commercialActivation,
		publishedConfirmation:  confirmationReader,
		catalogGuards:          catalogGuards,
		operatorGuard:          guard,
		mappingProviderRuntime: mappingProviderRuntime,
	}, nil
}

func operatorImportCatalogApprovalPolicy(config runtimeConfig) catalogimport.ApprovalPolicy {
	return catalogimport.ApprovalPolicy{
		AllowCreatorApproval: config.CatalogApprovalMode == catalogApprovalModeOwner,
	}
}

func operatorImportCatalogGuards(config runtimeConfig) catalogimport.StaticGuards {
	return catalogimport.StaticGuards{
		CreateEnabled:   config.OperatorImportCatalogCreateEnabled,
		ValidateEnabled: config.OperatorImportCatalogValidateEnabled,
		ApproveEnabled:  config.OperatorImportCatalogApproveEnabled,
		ApplyEnabled:    config.OperatorImportCatalogApplyEnabled,
		EmergencyPaused: config.OperatorImportCatalogEmergencyPaused,
	}
}

func buildOperatorImportMappingRuntime(
	config runtimeConfig,
	pool *pgxpool.Pool,
	dependencies ...mapping.MappingRuntimeDependencies,
) (*mapping.MappingRuntime, error) {
	runtime, _, err := buildOperatorImportMappingRuntimeWithProviderRuntime(context.Background(), config, pool, dependencies...)
	return runtime, err
}

func buildOperatorImportMappingRuntimeWithProviderRuntime(
	ctx context.Context,
	config runtimeConfig,
	pool *pgxpool.Pool,
	dependencies ...mapping.MappingRuntimeDependencies,
) (*mapping.MappingRuntime, *jobs.MappingProviderRuntime, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	providerKey := mapping.ProviderKey(strings.ToLower(strings.TrimSpace(config.OperatorImportMappingProvider)))
	if providerKey == "" {
		providerKey = mapping.ProviderNone
	}
	secret := []byte(strings.TrimSpace(config.OperatorImportMappingCursorSecret))
	providerConfig := mapping.MappingProviderConfig{
		Key:           providerKey,
		ModelID:       strings.TrimSpace(config.OperatorImportMappingModel),
		AllowedModels: append([]string(nil), config.OperatorImportMappingAllowedModels...),
		APIKey:        strings.TrimSpace(config.OperatorImportMappingAPIKey),
		Timeout:       config.OperatorImportMappingTimeout,
	}
	var runtimeDependencies mapping.MappingRuntimeDependencies
	if len(dependencies) != 0 {
		runtimeDependencies = dependencies[0]
	}
	runtimeDependencies.Database = pool
	if providerKey != mapping.ProviderNone {
		if runtimeDependencies.Recorder == nil {
			runtimeDependencies.Recorder = newOperatorImportMappingEventRecorder()
		}
		if runtimeDependencies.Enqueuer == nil {
			enqueuer, err := jobs.NewRiverMappingProviderEnqueuerWithPool(pool)
			if err != nil {
				return nil, nil, errors.New("operator import mapping provider enqueuer unavailable")
			}
			runtimeDependencies.Enqueuer = enqueuer
		}
	} else if runtimeDependencies.Recorder == nil {
		// Keep the dependency available for tests and future provider enablement,
		// but no provider worker is created while the backend guard is disabled.
		runtimeDependencies.Recorder = newOperatorImportMappingEventRecorder()
	}
	runtime, err := mapping.NewMappingRuntime(
		mapping.MappingRuntimeConfig{
			CursorSecret: secret,
			Provider:     providerConfig,
		},
		withOperatorImportMappingRuntimeDefaults(runtimeDependencies),
	)
	if err != nil {
		return nil, nil, err
	}
	if runtime.JobHandler == nil {
		return runtime, nil, nil
	}
	providerRuntime, err := jobs.NewMappingProviderRuntime(ctx, pool, runtime.JobHandler)
	if err != nil {
		return nil, nil, err
	}
	return runtime, providerRuntime, nil
}

func withOperatorImportMappingRuntimeDefaults(dependencies mapping.MappingRuntimeDependencies) mapping.MappingRuntimeDependencies {
	if dependencies.NewID == nil {
		dependencies.NewID = uuid.NewString
	}
	if dependencies.Now == nil {
		dependencies.Now = func() time.Time { return time.Now().UTC() }
	}
	return dependencies
}

// StartMappingProviderWorker starts the River provider worker at most once.
// The caller owns the returned stop function and must invoke it before the
// runtime's database pool is closed.
func (runtime *operatorImportRuntime) StartMappingProviderWorker(ctx context.Context) (func() error, error) {
	if runtime == nil || runtime.mappingProviderRuntime == nil {
		return func() error { return nil }, nil
	}
	runtime.mappingWorkerMu.Lock()
	defer runtime.mappingWorkerMu.Unlock()
	if runtime.mappingWorkerStarted {
		if runtime.mappingWorkerStopped {
			return nil, errors.New("mapping provider worker already stopped")
		}
		return func() error { return nil }, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := runtime.mappingProviderRuntime.Start(ctx); err != nil {
		return nil, err
	}
	runtime.mappingWorkerStarted = true
	return runtime.StopMappingProviderWorker, nil
}

// StopMappingProviderWorker is idempotent and intentionally does not close
// the shared pool. River must stop before the pool owner closes it.
func (runtime *operatorImportRuntime) StopMappingProviderWorker() error {
	if runtime == nil || runtime.mappingProviderRuntime == nil {
		return nil
	}
	runtime.mappingWorkerMu.Lock()
	if !runtime.mappingWorkerStarted || runtime.mappingWorkerStopped {
		runtime.mappingWorkerMu.Unlock()
		return nil
	}
	runtime.mappingWorkerMu.Unlock()
	stopCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	err := runtime.mappingProviderRuntime.Stop(stopCtx)
	cancel()
	if err != nil {
		cancelCtx, cancelRunning := context.WithTimeout(context.Background(), 30*time.Second)
		cancelErr := runtime.mappingProviderRuntime.StopAndCancel(cancelCtx)
		cancelRunning()
		if cancelErr != nil {
			return errors.Join(err, cancelErr)
		}
	}
	runtime.mappingWorkerMu.Lock()
	runtime.mappingWorkerStopped = true
	runtime.mappingWorkerMu.Unlock()
	return nil
}

func (runtime *operatorImportRuntime) mappingHandlers() *mapping.RuntimeHTTPHandlers {
	if runtime == nil || runtime.mapping == nil {
		return nil
	}
	return mapping.NewRuntimeHTTPHandlers(mapping.HTTPHandlerConfig{
		Runs:           runtime.mapping.Runs,
		Reads:          runtime.mapping.Reads,
		Reviews:        runtime.mapping.Reviews,
		Profiles:       runtime.mapping.Profiles,
		ProfileGuard:   runtime.operatorGuard,
		ResolveRequest: httpserver.MappingRequestContextFromRouteSecurity,
	})
}

func (runtime *operatorImportRuntime) catalogImportHandlers() *catalogimport.HTTPHandlers {
	if runtime == nil || runtime.catalogImport == nil {
		return nil
	}
	return catalogimport.NewHTTPHandlers(catalogimport.HTTPHandlerConfig{
		Service:        runtime.catalogImport,
		Guard:          runtime.operatorGuard,
		ResolveRequest: httpserver.CatalogImportRequestContextFromRouteSecurity,
	})
}

func (runtime *operatorImportRuntime) commercialConfigurationHandlers() *commercialconfig.HTTPHandlers {
	if runtime == nil {
		return nil
	}
	return commercialconfig.NewHTTPHandlers(commercialconfig.HTTPHandlerConfig{
		Reader:         runtime.commercialReader,
		SnapshotReader: runtime.commercialSnapshot,
		Activation:     runtime.commercialActivation,
		Guard:          runtime.operatorGuard,
		ResolveRequest: httpserver.CommercialConfigurationRequestContextFromRouteSecurity,
	})
}

func (runtime *operatorImportRuntime) publishedConfirmationHandler() http.Handler {
	if runtime == nil || runtime.publishedConfirmation == nil {
		return nil
	}
	return catalog.NewPublishedConfirmationHTTPHandler(catalog.PublishedConfirmationHTTPConfig{
		Reader:        runtime.publishedConfirmation,
		ScopeResolver: httpserver.PublishedConfirmationScopeFromRouteSecurity,
		GuardSnapshot: runtime.catalogGuards,
	})
}

// operatorImportPublishedConfirmationReader is the one outer transaction
// adapter between V2-024's read session and V2-025's ApplyOutcomeReadSession.
// It never opens an inner transaction and never calls another HTTP endpoint.
type operatorImportPublishedConfirmationReader struct {
	database coredb.Beginner
	guards   catalog.CatalogGuardSnapshot
}

func (reader *operatorImportPublishedConfirmationReader) Read(
	ctx context.Context,
	scope catalog.PublishedReadScope,
	query catalog.ApplyOutcomeReadQuery,
) (catalog.CatalogPublishedImportConfirmationEnvelope, error) {
	if reader == nil || reader.database == nil {
		return catalog.CatalogPublishedImportConfirmationEnvelope{}, catalog.ErrPublishedConfirmationDependency
	}
	if err := ctx.Err(); err != nil {
		return catalog.CatalogPublishedImportConfirmationEnvelope{}, err
	}
	var result catalog.CatalogPublishedImportConfirmationEnvelope
	err := coredb.WithTenant(ctx, reader.database, coredb.TenantContext{
		TenantID: scope.TenantID, CandidateTenantIDs: append([]string(nil), scope.CandidateTenantIDs...),
		RequestID: scope.RequestID, ActorID: scope.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		binder := func(ctx context.Context, tx coredb.Tx, scoped catalog.PublishedReadScope) (catalog.PublishedConfirmationApplyOutcomeReadSession, error) {
			session, err := catalogimport.BindApplyOutcomeRead(ctx, tx, catalogimport.Scope{
				TenantID: scoped.TenantID, StoreID: scoped.StoreID, OutletID: scoped.OutletID,
				RequestID: scoped.RequestID, ActorID: scoped.ActorID,
			})
			if errors.Is(err, catalogimport.ErrImportRunNotFound) {
				return nil, catalog.ErrPublishedConfirmationNotFound
			}
			if err != nil {
				return nil, err
			}
			return operatorImportApplyOutcomeSession{session: session}, nil
		}
		var err error
		result, err = catalog.ReadPublishedImportConfirmation(ctx, tx, scope, query, binder, reader.guards)
		return err
	})
	if err != nil {
		return catalog.CatalogPublishedImportConfirmationEnvelope{}, err
	}
	return result, nil
}

type operatorImportApplyOutcomeSession struct {
	session *catalogimport.ApplyOutcomeReadSession
}

func (adapter operatorImportApplyOutcomeSession) Read(
	ctx context.Context,
	query catalog.ApplyOutcomeReadQuery,
) (catalog.ApplyOutcomeRead, error) {
	if adapter.session == nil {
		return catalog.ApplyOutcomeRead{}, catalog.ErrPublishedConfirmationDependency
	}
	outcome, err := adapter.session.Read(ctx, catalogimport.ApplyOutcomeReadQuery{ImportRunID: query.ImportRunID})
	if errors.Is(err, catalogimport.ErrImportRunNotFound) {
		return catalog.ApplyOutcomeRead{}, catalog.ErrPublishedConfirmationNotFound
	}
	if err != nil {
		return catalog.ApplyOutcomeRead{}, err
	}
	return operatorImportCatalogOutcome(outcome), nil
}

func operatorImportCatalogOutcome(outcome catalogimport.ApplyOutcomeRead) catalog.ApplyOutcomeRead {
	result := catalog.ApplyOutcomeRead{
		ImportRunID: outcome.ImportRunID, ImportRunState: string(outcome.ImportRunState),
		ImportRunVersion: outcome.ImportRunVersion, ApplyLedgerID: outcome.ApplyLedgerID,
		ApplyLedgerVersion: outcome.ApplyLedgerVersion, IdentityBindingSetHash: outcome.IdentityBindingSetHash,
		CatalogPublishRowsHash: outcome.CatalogPublishRowsHash, CatalogPublishInputHash: outcome.CatalogPublishInputHash,
		ApplyBeforeHash: outcome.ApplyBeforeHash, ApplyAfterHash: outcome.ApplyAfterHash,
		CatalogPublishLedgerID: outcome.CatalogPublishLedgerID, ReceiptBeforeHash: outcome.ReceiptBeforeHash,
		ReceiptAfterHash: outcome.ReceiptAfterHash,
	}
	if outcome.ApplyState != nil {
		value := string(*outcome.ApplyState)
		result.ApplyState = &value
	}
	if outcome.ReceiptClassification != nil {
		value := string(*outcome.ReceiptClassification)
		result.ReceiptClassification = &value
	}
	if outcome.Counts != nil {
		result.Counts = &catalog.ApplyOutcomeCounts{
			ApprovedRows: outcome.Counts.ApprovedRows, CreatedProducts: outcome.Counts.CreatedProducts,
			UpdatedListings: outcome.Counts.UpdatedListings, UpdatedStock: outcome.Counts.UpdatedStock,
			StockRebaseExceptions: outcome.Counts.StockRebaseExceptions,
		}
	}
	if outcome.ReceiptCounts != nil {
		result.ReceiptCounts = &catalog.ReceiptAgreementCounts{
			ApprovedRows: outcome.ReceiptCounts.ApprovedRows, ProductCreated: outcome.ReceiptCounts.ProductCreated,
			ListingUpdated: outcome.ReceiptCounts.ListingUpdated, ListingFanoutUpdated: outcome.ReceiptCounts.ListingFanoutUpdated,
			StockCreated: outcome.ReceiptCounts.StockCreated, StockUpdated: outcome.ReceiptCounts.StockUpdated,
			PublishedListings: outcome.ReceiptCounts.PublishedListings, PublishedStock: outcome.ReceiptCounts.PublishedStock,
		}
	}
	return result
}

var _ catalog.PublishedConfirmationReader = (*operatorImportPublishedConfirmationReader)(nil)
var _ catalog.PublishedConfirmationApplyOutcomeReadSession = operatorImportApplyOutcomeSession{}
