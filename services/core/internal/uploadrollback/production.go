package uploadrollback

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/safefile"
	"github.com/zapna/core/internal/uploads"
)

const (
	drillTenantID        = "a0290000-0000-4029-8029-000000000001"
	drillStoreID         = "a0290000-0000-4029-8029-000000000002"
	drillOutletID        = "a0290000-0000-4029-8029-000000000003"
	drillActorID         = "a0290000-0000-4029-8029-000000000004"
	stockSentinelID      = "a0290000-0000-4029-8029-000000000005"
	imageSentinelID      = "a0290000-0000-4029-8029-000000000006"
	finalizeSentinelID   = "a0290000-0000-4029-8029-000000000007"
	blockedCreateID      = "a0290000-0000-4029-8029-000000000008"
	quarantineSentinelID = "a0290000-0000-4029-8029-000000000009"
	workerSentinelID     = "a0290000-0000-4029-8029-000000000010"
	auditSentinelID      = "a0290000-0000-4029-8029-000000000011"
	freshSentinelID      = "a0290000-0000-4029-8029-000000000012"
	freshFinalizeID      = "a0290000-0000-4029-8029-000000000013"
	freshBlockedCreateID = "a0290000-0000-4029-8029-000000000014"
	freshWorkerID        = "a0290000-0000-4029-8029-000000000015"
	categorySentinelID   = "a0290000-0000-4029-8029-000000000030"
	productSentinelID    = "a0290000-0000-4029-8029-000000000031"
	listingSentinelID    = "a0290000-0000-4029-8029-000000000032"
	stockSnapshotID      = "a0290000-0000-4029-8029-000000000033"
	publishLedgerID      = "a0290000-0000-4029-8029-000000000034"
	importRunID          = "a0290000-0000-4029-8029-000000000035"
	approvalActorID      = "a0290000-0000-4029-8029-000000000036"
	drillRequestID       = "a0290000-0000-4029-8029-000000001001"
	drillFinalizeRequest = "a0290000-0000-4029-8029-000000001002"
	drillReadRequest     = "a0290000-0000-4029-8029-000000001003"
	drillVariantRequest  = "a0290000-0000-4029-8029-000000001004"
	drillWorkerRequest   = "a0290000-0000-4029-8029-000000001005"
	drillFreshCreate     = "a0290000-0000-4029-8029-000000001006"
	drillFreshFinalize   = "a0290000-0000-4029-8029-000000001007"
	drillFreshRead       = "a0290000-0000-4029-8029-000000001008"
	drillFreshWorker     = "a0290000-0000-4029-8029-000000001009"
	drillWorkerOwner     = "v2-029-rollback-drill-worker"
)

var (
	ErrProductionConfiguration = errors.New("rollback drill production configuration is invalid")
	ErrProductionKeyring       = errors.New("rollback drill keyring initialization failed")
	ErrProductionDatabase      = errors.New("rollback drill database initialization failed")
	ErrProductionStorage       = errors.New("rollback drill storage initialization failed")
	ErrProductionVariant       = errors.New("rollback drill variant initialization failed")
	drillScope                 = uploads.Scope{TenantID: drillTenantID, StoreID: drillStoreID, OutletID: drillOutletID}
)

type ProductionConfig struct {
	DatabaseURL      string
	KeyringFile      string
	SyntheticRuntime bool
	FinalizerActorID string
	SpoolDirectory   string
	Storage          uploads.S3StorageConfig
	ReadyTimeout     time.Duration
}

func LoadProductionConfig(lookup func(string) string) (ProductionConfig, error) {
	if lookup == nil {
		return ProductionConfig{}, ErrProductionConfiguration
	}
	syntheticRuntime := strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME"))
	if syntheticRuntime != "" && syntheticRuntime != "true" {
		return ProductionConfig{}, ErrProductionConfiguration
	}
	config := ProductionConfig{
		DatabaseURL:      strings.TrimSpace(lookup("ZAPNA_DATABASE_URL")),
		KeyringFile:      strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE")),
		SyntheticRuntime: syntheticRuntime == "true",
		FinalizerActorID: strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID")),
		SpoolDirectory:   strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SPOOL_DIRECTORY")),
		ReadyTimeout:     2 * time.Minute,
		Storage: uploads.S3StorageConfig{
			Region:          strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_REGION")),
			Bucket:          strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_BUCKET")),
			KMSKeyID:        strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID")),
			RawPrefix:       strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_RAW_PREFIX")),
			VariantPrefix:   strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_VARIANT_PREFIX")),
			TransferTTL:     10 * time.Minute,
			Environment:     strings.TrimSpace(lookup("ZAPNA_CORE_ENVIRONMENT")),
			Endpoint:        strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_ENDPOINT")),
			AddressingStyle: uploads.S3AddressingStyle(strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE"))),
			TLSCAFile:       strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE")),
			PublicBaseURL:   strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_PUBLIC_BASE_URL")),
		},
	}
	if config.SpoolDirectory == "" {
		config.SpoolDirectory = "/tmp/v2-029-rollback-drill"
	}
	if err := validateProductionConfig(config); err != nil {
		return ProductionConfig{}, err
	}
	return config, nil
}

func validateProductionConfig(config ProductionConfig) error {
	if config.DatabaseURL == "" || config.KeyringFile == "" || config.SpoolDirectory == "" ||
		uuid.Validate(config.FinalizerActorID) != nil || config.ReadyTimeout <= 0 ||
		uploads.ValidateS3StorageConfig(config.Storage) != nil ||
		(config.SyntheticRuntime && config.Storage.Environment != "local") {
		return ErrProductionConfiguration
	}
	return nil
}

type ProductionExecutor struct {
	pool                 *pgxpool.Pool
	store                *uploads.PostgresUploadStore
	storage              uploads.UploadStorage
	config               ProductionConfig
	readiness            *uploads.UploadReadinessService
	finalizer            *uploads.UploadFinalizer
	variant              *uploads.VariantOriginService
	worker               *uploads.UploadWorkerProcessor
	transferClient       *http.Client
	lastBefore           preservationSnapshot
	workerBlockedVersion int64
	freshBlockedVersion  int64
	freshBlockErr        error
}

// rollbackGuardProbeScanner must never be reached by this drill. The production
// worker processor must stop at the disabled public-variant guard; an
// unexpected scanner call fails the transaction closed.
type rollbackGuardProbeScanner struct{}

func (rollbackGuardProbeScanner) Scan(context.Context, io.Reader) (uploads.ScanResult, error) {
	return uploads.ScanResult{}, ErrProductionConfiguration
}

func NewProductionExecutor(ctx context.Context, config ProductionConfig) (*ProductionExecutor, error) {
	if err := validateProductionConfig(config); err != nil {
		return nil, err
	}
	var keyring *uploads.StorageReferenceKeyring
	var err error
	if config.SyntheticRuntime {
		keyring, err = uploads.LoadSyntheticStorageReferenceKeyringFile(config.KeyringFile)
	} else {
		keyring, err = uploads.LoadStorageReferenceKeyringFile(config.KeyringFile)
	}
	if err != nil {
		return nil, ErrProductionKeyring
	}
	pool, err := pgxpool.New(ctx, config.DatabaseURL)
	if err != nil {
		return nil, ErrProductionDatabase
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, ErrProductionDatabase
	}
	storage, err := uploads.NewS3Storage(ctx, config.Storage, keyring)
	if err != nil {
		pool.Close()
		return nil, ErrProductionStorage
	}
	store := uploads.NewPostgresUploadStore(pool)
	variant, err := uploads.NewVariantOriginService(uploads.VariantOriginServiceConfig{
		Store: store, Storage: storage, Scope: drillScope, ActorID: uploads.VariantOriginActorID,
		SpoolDirectory: config.SpoolDirectory,
	})
	if err != nil {
		pool.Close()
		return nil, ErrProductionVariant
	}
	worker, err := uploads.NewUploadWorkerProcessor(uploads.UploadWorkerProcessorConfig{
		Storage: storage, Scanner: rollbackGuardProbeScanner{}, AuditWriter: audit.NewPostgresWriter(pool),
	})
	if err != nil {
		pool.Close()
		return nil, ErrProductionConfiguration
	}
	transferClient, err := newTransferClient(config.Storage.TLSCAFile)
	if err != nil {
		pool.Close()
		return nil, ErrProductionStorage
	}
	return &ProductionExecutor{
		pool: pool, store: store, storage: storage, config: config,
		readiness: uploads.NewUploadReadinessService(store, time.Now),
		finalizer: uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
			Store: store, Storage: storage, ExecutorActorID: config.FinalizerActorID,
		}),
		variant: variant, worker: worker,
		transferClient: transferClient,
	}, nil
}

func newTransferClient(caFile string) (*http.Client, error) {
	file, err := safefile.OpenWithinParent(caFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	caPEM, err := io.ReadAll(io.LimitReader(file, 64*1024+1))
	if err != nil || len(caPEM) > 64*1024 {
		return nil, ErrProductionStorage
	}
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	if !roots.AppendCertsFromPEM(caPEM) {
		return nil, ErrProductionStorage
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    roots,
	}
	return &http.Client{Transport: transport, Timeout: 30 * time.Second}, nil
}

func (executor *ProductionExecutor) Close() {
	if executor != nil && executor.pool != nil {
		executor.pool.Close()
	}
}

type guardRecord struct {
	Key       string
	Enabled   bool
	ActorID   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (executor *ProductionExecutor) SnapshotGuards(ctx context.Context) (GuardState, error) {
	var state []guardRecord
	err := executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		rows, err := queries.ListV2029UploadGuardSnapshot(ctx, coredb.ListV2029UploadGuardSnapshotParams{
			TenantID: drillTenantID, StoreID: drillStoreID, OutletID: drillOutletID,
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			state = append(state, guardRecord{
				Key: row.GuardKey, Enabled: row.Enabled, ActorID: row.UpdatedByActorID,
				CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
			})
		}
		return nil
	})
	return state, err
}

func (executor *ProductionExecutor) PrepareSentinels(ctx context.Context) error {
	executor.workerBlockedVersion = 0
	executor.freshBlockedVersion = 0
	executor.freshBlockErr = nil
	if err := executor.bootstrapScope(ctx); err != nil {
		return err
	}
	recoveryBaseline := map[uploads.GuardKey]bool{
		uploads.GuardStockSheetEnabled:        true,
		uploads.GuardFreshProduceSheetEnabled: true,
		uploads.GuardProductImageEnabled:      true,
		uploads.GuardScanEnforce:              true,
		uploads.GuardPublicVariantsEnabled:    true,
		uploads.GuardEmergencyPause:           false,
	}
	if err := executor.upsertGuards(ctx, recoveryBaseline); err != nil {
		return err
	}
	guards, err := executor.SnapshotGuards(ctx)
	if err != nil {
		return err
	}
	if !recoveryGuardBaselineExact(guards, recoveryBaseline) {
		return fmt.Errorf("rollback recovery guard baseline is not exact")
	}
	if err := executor.prepareWorkerStorageSentinels(ctx); err != nil {
		return err
	}
	return executor.seedDurableSentinels(ctx)
}

func recoveryGuardBaselineExact(state GuardState, expected map[uploads.GuardKey]bool) bool {
	records, ok := state.([]guardRecord)
	if !ok || len(records) != len(expected) {
		return false
	}
	seen := make(map[string]struct{}, len(records))
	for _, record := range records {
		enabled, exists := expected[uploads.GuardKey(record.Key)]
		if !exists || enabled != record.Enabled {
			return false
		}
		if _, duplicate := seen[record.Key]; duplicate {
			return false
		}
		seen[record.Key] = struct{}{}
	}
	return len(seen) == len(expected)
}

func (executor *ProductionExecutor) prepareWorkerStorageSentinels(ctx context.Context) error {
	if executor.finalizer == nil || executor.transferClient == nil {
		return ErrProductionConfiguration
	}
	if err := executor.withTenant(ctx, drillWorkerRequest, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			DELETE FROM product_image_variant
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND parent_upload_id=$4::uuid
		`, drillTenantID, drillStoreID, drillOutletID, workerSentinelID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			DELETE FROM upload_object
			WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
			  AND upload_id IN ($4::uuid, $5::uuid)
		`, drillTenantID, drillStoreID, drillOutletID, workerSentinelID, freshWorkerID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			DELETE FROM idempotency_record
			WHERE tenant_id=$1::uuid
			  AND (
			    (scope='upload.create.product_image.v1' AND key='v2-029-rollback-worker-v1')
			    OR
			    (scope='upload.create.fresh_produce_sheet.v1' AND key='v2-029-rollback-fresh-worker-v1')
			  )
		`, drillTenantID)
		return err
	}); err != nil {
		return err
	}

	if err := executor.prepareWorkerUpload(
		ctx,
		uploads.KindProductImage,
		workerSentinelID,
		drillWorkerRequest,
		"v2-029-rollback-worker-v1",
		"v2-029-rollback-worker-create-v1",
		"worker-recovery-sentinel.png",
		uploads.MIMEImagePNG,
		deterministicPNG(),
	); err != nil {
		return err
	}
	return executor.prepareWorkerUpload(
		ctx,
		uploads.KindFreshProduceSheet,
		freshWorkerID,
		drillFreshWorker,
		"v2-029-rollback-fresh-worker-v1",
		"v2-029-rollback-fresh-worker-create-v1",
		"fresh-worker-recovery-sentinel.csv",
		uploads.MIMETextCSV,
		freshRollbackCSV(),
	)
}

func (executor *ProductionExecutor) prepareWorkerUpload(
	ctx context.Context,
	kind uploads.UploadKind,
	uploadID string,
	requestID string,
	idempotencyKey string,
	requestHashSeed string,
	filename string,
	contentType string,
	body []byte,
) error {
	digest := sha256.Sum256(body)
	requestHash := sha256.Sum256([]byte(requestHashSeed))
	creator := uploads.NewUploadService(uploads.UploadServiceConfig{
		Transactions: executor.store, Storage: executor.storage,
		NewUploadID: func() string { return uploadID },
	})
	created, err := creator.Create(ctx, uploads.CreateUploadCommand{
		Creation: uploads.CreationInput{
			Scope: drillScope, Kind: kind, OriginalFilename: filename,
			ContentType: contentType, SizeBytes: int64(len(body)),
			SHA256: hex.EncodeToString(digest[:]),
		},
		ActorType: "tenant_member", ActorID: drillActorID, RequestID: requestID,
		IdempotencyKey: idempotencyKey,
		RequestHash:    "sha256:" + hex.EncodeToString(requestHash[:]),
	})
	if err != nil || created.UploadID != uploadID {
		return fmt.Errorf("rollback worker upload creation failed")
	}
	if err := transferSignedUpload(ctx, executor.transferClient, created.Transfer, filename, body); err != nil {
		return err
	}
	finalized, err := executor.finalizer.Finalize(ctx, uploads.FinalizeUploadCommand{
		Request: uploads.UploadRequestContext{
			Scope: drillScope, ActorType: "tenant_member", ActorID: drillActorID, RequestID: requestID,
		},
		UploadID: uploadID,
	})
	if err != nil || finalized.Metadata.State != uploads.StateScanQueued {
		return fmt.Errorf("rollback worker upload finalization failed")
	}
	return nil
}

func transferSignedUpload(
	ctx context.Context,
	client *http.Client,
	target uploads.UploadTransferTarget,
	filename string,
	body []byte,
) error {
	if client == nil || strings.TrimSpace(target.URL) == "" || len(target.Fields) == 0 ||
		strings.TrimSpace(filename) == "" || len(body) == 0 {
		return ErrProductionStorage
	}
	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	keys := make([]string, 0, len(target.Fields))
	for key := range target.Fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := writer.WriteField(key, target.Fields[key]); err != nil {
			return ErrProductionStorage
		}
	}
	file, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return ErrProductionStorage
	}
	if _, err := file.Write(body); err != nil {
		return ErrProductionStorage
	}
	if err := writer.Close(); err != nil {
		return ErrProductionStorage
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, &requestBody)
	if err != nil {
		return ErrProductionStorage
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := client.Do(request)
	if err != nil {
		return ErrProductionStorage
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ErrProductionStorage
	}
	return nil
}

func (executor *ProductionExecutor) SnapshotPreservation(ctx context.Context) (PreservationState, error) {
	snapshot, err := executor.capturePreservation(ctx)
	if err != nil {
		return preservationSnapshot{}, err
	}
	if !snapshot.catalogInventory.exact() || snapshot.catalog.Count != 5 {
		return preservationSnapshot{}, fmt.Errorf("rollback drill catalog inventory is not exact")
	}
	executor.lastBefore = snapshot
	return snapshot, nil
}

func (executor *ProductionExecutor) SetRollbackGuards(ctx context.Context) error {
	if err := executor.upsertGuards(ctx, map[uploads.GuardKey]bool{
		uploads.GuardStockSheetEnabled:        false,
		uploads.GuardFreshProduceSheetEnabled: false,
		uploads.GuardProductImageEnabled:      false,
		uploads.GuardScanEnforce:              true,
		uploads.GuardPublicVariantsEnabled:    false,
		uploads.GuardEmergencyPause:           true,
	}); err != nil {
		return err
	}
	if err := executor.blockDueWorkerUnderRollback(ctx); err != nil {
		return err
	}
	executor.freshBlockErr = executor.blockDueFreshWorkerUnderRollback(ctx)
	return nil
}

func (executor *ProductionExecutor) CreateBlocked(ctx context.Context) (bool, error) {
	body := deterministicPNG()
	digest := sha256.Sum256(body)
	requestHash := sha256.Sum256([]byte("v2-029-rollback-blocked-create-v1"))
	creator := uploads.NewUploadService(uploads.UploadServiceConfig{
		Transactions: executor.store, Storage: executor.storage, NewUploadID: func() string { return blockedCreateID },
	})
	_, err := creator.Create(ctx, uploads.CreateUploadCommand{
		Creation: uploads.CreationInput{
			Scope: drillScope, Kind: uploads.KindProductImage, OriginalFilename: "blocked.png",
			ContentType: uploads.MIMEImagePNG, SizeBytes: int64(len(body)), SHA256: hex.EncodeToString(digest[:]),
		},
		ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillRequestID,
		IdempotencyKey: "v2-029-rollback-blocked-v1", RequestHash: "sha256:" + hex.EncodeToString(requestHash[:]),
	})
	return errors.Is(err, uploads.ErrUploadGuardDisabled), nil
}

func (executor *ProductionExecutor) FinalizeBlocked(ctx context.Context) (bool, error) {
	_, err := executor.finalizer.Finalize(ctx, uploads.FinalizeUploadCommand{
		Request: uploads.UploadRequestContext{
			Scope: drillScope, ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillFinalizeRequest,
		},
		UploadID: finalizeSentinelID,
	})
	return errors.Is(err, uploads.ErrUploadGuardDisabled), nil
}

func (executor *ProductionExecutor) FreshCreateBlocked(ctx context.Context) (bool, error) {
	body := freshRollbackCSV()
	digest := sha256.Sum256(body)
	requestHash := sha256.Sum256([]byte("v2-029-rollback-fresh-blocked-create-v1"))
	creator := uploads.NewUploadService(uploads.UploadServiceConfig{
		Transactions: executor.store, Storage: executor.storage,
		NewUploadID: func() string { return freshBlockedCreateID },
	})
	_, err := creator.Create(ctx, uploads.CreateUploadCommand{
		Creation: uploads.CreationInput{
			Scope: drillScope, Kind: uploads.KindFreshProduceSheet,
			OriginalFilename: "fresh-blocked.csv", ContentType: uploads.MIMETextCSV,
			SizeBytes: int64(len(body)), SHA256: hex.EncodeToString(digest[:]),
		},
		ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillFreshCreate,
		IdempotencyKey: "v2-029-rollback-fresh-blocked-v1",
		RequestHash:    "sha256:" + hex.EncodeToString(requestHash[:]),
	})
	return errors.Is(err, uploads.ErrUploadGuardDisabled), nil
}

func (executor *ProductionExecutor) FreshFinalizeBlocked(ctx context.Context) (bool, error) {
	_, err := executor.finalizer.Finalize(ctx, uploads.FinalizeUploadCommand{
		Request: uploads.UploadRequestContext{
			Scope: drillScope, ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillFreshFinalize,
		},
		UploadID: freshFinalizeID,
	})
	return errors.Is(err, uploads.ErrUploadGuardDisabled), nil
}

func (executor *ProductionExecutor) ReadinessPreservedAndPublicVariantDenied(ctx context.Context) (bool, error) {
	request := uploads.UploadRequestContext{
		Scope: drillScope, ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillReadRequest,
	}
	readiness, err := executor.readiness.ReadyForParse(ctx, request, stockSentinelID)
	if err != nil || readiness.UploadID != stockSentinelID || readiness.State != uploads.StateReady {
		return false, nil
	}
	if _, err := executor.readiness.ReadyImage(ctx, request, imageSentinelID); !errors.Is(err, uploads.ProblemFeatureDisabled) {
		return false, nil
	}
	opaqueRef, err := executor.variantOpaqueReference(ctx)
	if err != nil {
		return false, err
	}
	err = executor.variant.Authorize(ctx, uploads.VariantOriginRequest{
		OpaqueRef: opaqueRef, RequestID: drillVariantRequest,
	})
	return errors.Is(err, uploads.ErrVariantOriginDenied), nil
}

func (executor *ProductionExecutor) FreshReadinessPreserved(ctx context.Context) (bool, error) {
	readiness, err := executor.readiness.ReadyForParse(ctx, uploads.UploadRequestContext{
		Scope: drillScope, ActorType: "tenant_member", ActorID: drillActorID, RequestID: drillFreshRead,
	}, freshSentinelID)
	return err == nil &&
		readiness.UploadID == freshSentinelID &&
		readiness.Kind == uploads.KindFreshProduceSheet &&
		readiness.State == uploads.StateReady, nil
}

func (executor *ProductionExecutor) ComparePreservation(ctx context.Context, beforeState PreservationState) (PreservationResult, error) {
	before, ok := beforeState.(preservationSnapshot)
	if !ok {
		return PreservationResult{}, ErrProductionConfiguration
	}
	after, err := executor.capturePreservation(ctx)
	if err != nil {
		return PreservationResult{}, err
	}
	result := comparePreservationSnapshots(before, after)
	result.WorkerBlockedUnderRollback, err = executor.workerBlockedUnderRollback(ctx)
	if err != nil {
		return PreservationResult{}, err
	}
	result.FreshWorkerBlockedUnderRollback, err = executor.freshWorkerBlockedUnderRollback(ctx)
	if err != nil {
		return PreservationResult{}, err
	}
	return result, nil
}

func (executor *ProductionExecutor) RestoreGuards(ctx context.Context, state GuardState) error {
	records, ok := state.([]guardRecord)
	if !ok {
		return ErrProductionConfiguration
	}
	return executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		return restoreGuardRecords(ctx, tx, records)
	})
}

func restoreGuardRecords(ctx context.Context, tx coredb.Tx, records []guardRecord) error {
	if err := coredb.NewV2029Queries(tx).LockV2029UploadGuardScope(ctx, coredb.LockV2029UploadGuardScopeParams{
		TenantID: drillTenantID,
		StoreID:  drillStoreID,
		OutletID: drillOutletID,
	}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM upload_guard_policy
		WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
	`, drillTenantID, drillStoreID, drillOutletID); err != nil {
		return err
	}
	for _, record := range records {
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_guard_policy (
				tenant_id, store_id, outlet_id, guard_key, enabled, updated_by_actor_id, created_at, updated_at
			) VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6::uuid, $7, $8)
		`, drillTenantID, drillStoreID, drillOutletID, record.Key, record.Enabled, record.ActorID, record.CreatedAt, record.UpdatedAt); err != nil {
			return err
		}
	}
	return nil
}

func (executor *ProductionExecutor) GuardsRestored(ctx context.Context, expected GuardState) (bool, error) {
	actual, err := executor.SnapshotGuards(ctx)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(actual, expected), nil
}

func (executor *ProductionExecutor) RecoverWorkerAfterGuardRestore(ctx context.Context) (bool, error) {
	if executor.worker == nil || executor.workerBlockedVersion < 1 {
		return false, ErrProductionConfiguration
	}
	imageRecovered := false
	freshRecovered := false
	err := executor.withTenant(ctx, drillWorkerRequest, uploads.UploadWorkerActorID, func(ctx context.Context, tx coredb.Tx) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		tag, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET next_attempt_at = $1, updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid AND kind = 'product_image'
			  AND state = 'processing' AND scan_state = 'clean'
			  AND processing_state = 'blocked_by_policy'
			  AND work_version = $7 AND lease_owner IS NULL AND lease_expires_at IS NULL
			  AND failure_code = 'public_variants_disabled'
		`, now.Add(-time.Second), now, drillTenantID, drillStoreID, drillOutletID,
			workerSentinelID, executor.workerBlockedVersion)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("rollback worker blocked fence was not recoverable")
		}
		claimed, err := executor.worker.ClaimUploadWork(ctx, tx, uploads.WorkCandidate{
			Scope: drillScope, UploadID: workerSentinelID, Kind: uploads.KindProductImage,
			State: uploads.StateProcessing, ScanState: uploads.ScanClean,
			ProcessingState: uploads.ProcessingBlockedByPolicy, WorkVersion: executor.workerBlockedVersion,
		}, drillWorkerOwner, drillWorkerRequest)
		if err != nil {
			return err
		}
		stale := claimed
		stale.WorkVersion--
		if err := executor.worker.ProcessClaimedUploadWork(
			ctx, tx, stale, drillWorkerOwner, drillWorkerRequest,
		); !errors.Is(err, uploads.ErrUploadStateConflict) {
			return fmt.Errorf("stale rollback worker processor fence was accepted")
		}
		var staleRejected bool
		if err := tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'blocked_by_policy'
			  AND work_version = $1
			  AND attempt_count = 2
			  AND lease_owner = $2
			  AND lease_expires_at > $3
			  AND next_attempt_at IS NULL
			  AND failure_code = 'public_variants_disabled'
			  AND (SELECT count(*) = 0
			       FROM product_image_variant
			       WHERE tenant_id = $4::uuid AND store_id = $5::uuid AND outlet_id = $6::uuid
			         AND parent_upload_id = $7::uuid)
			FROM upload_object
			WHERE tenant_id = $4::uuid AND store_id = $5::uuid AND outlet_id = $6::uuid
			  AND upload_id = $7::uuid
		`, claimed.WorkVersion, drillWorkerOwner, now,
			drillTenantID, drillStoreID, drillOutletID, workerSentinelID).Scan(&staleRejected); err != nil {
			return err
		}
		if !staleRejected {
			return fmt.Errorf("stale rollback worker processor changed claimed state")
		}
		if err := executor.worker.ProcessClaimedUploadWork(
			ctx, tx, claimed, drillWorkerOwner, drillWorkerRequest,
		); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT state = 'ready'
			  AND scan_state = 'clean'
			  AND processing_state = 'complete'
			  AND work_version = $1
			  AND attempt_count = 2
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at IS NULL
			  AND failure_code IS NULL
			  AND ready_at IS NOT NULL
			  AND (SELECT count(*) = 3
			       FROM product_image_variant
			       WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			         AND parent_upload_id = $5::uuid)
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid
		`, claimed.WorkVersion+2, drillTenantID, drillStoreID, drillOutletID, workerSentinelID).Scan(&imageRecovered); err != nil {
			return err
		}
		if !imageRecovered {
			return fmt.Errorf("rollback worker did not reach exact ready state")
		}

		if executor.freshBlockedVersion > 0 {
			tag, err = tx.Exec(ctx, `
			UPDATE upload_object
			SET next_attempt_at = $1, updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid AND kind = 'fresh_produce_sheet'
			  AND state = 'processing' AND scan_state = 'clean'
			  AND processing_state = 'queued'
			  AND work_version = $7 AND lease_owner IS NULL AND lease_expires_at IS NULL
			  AND failure_code = 'emergency_pause'
		`, now.Add(-time.Second), now, drillTenantID, drillStoreID, drillOutletID,
				freshWorkerID, executor.freshBlockedVersion)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return fmt.Errorf("fresh rollback worker fence was not recoverable")
			}
			freshClaimed, err := executor.worker.ClaimUploadWork(ctx, tx, uploads.WorkCandidate{
				Scope: drillScope, UploadID: freshWorkerID, Kind: uploads.KindFreshProduceSheet,
				State: uploads.StateProcessing, ScanState: uploads.ScanClean,
				ProcessingState: uploads.ProcessingQueued, WorkVersion: executor.freshBlockedVersion,
			}, drillWorkerOwner, drillFreshWorker)
			if err != nil {
				return err
			}
			if err := executor.worker.ProcessClaimedUploadWork(
				ctx, tx, freshClaimed, drillWorkerOwner, drillFreshWorker,
			); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `
			SELECT state = 'ready'
			  AND scan_state = 'clean'
			  AND processing_state = 'complete'
			  AND work_version = $1
			  AND attempt_count = 2
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at IS NULL
			  AND failure_code IS NULL
			  AND ready_at IS NOT NULL
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid AND kind = 'fresh_produce_sheet'
		`, freshClaimed.WorkVersion+1, drillTenantID, drillStoreID, drillOutletID,
				freshWorkerID).Scan(&freshRecovered); err != nil {
				return err
			}
			if !freshRecovered {
				return fmt.Errorf("fresh rollback worker did not reach exact ready state")
			}
		}
		return nil
	})
	return imageRecovered && freshRecovered, err
}

func (executor *ProductionExecutor) bootstrapScope(ctx context.Context) error {
	for _, actor := range []struct {
		id        string
		actorType string
	}{
		{id: drillActorID, actorType: "tenant_member"},
		{id: executor.config.FinalizerActorID, actorType: "service"},
	} {
		identityHash := sha256.Sum256([]byte("v2-029-rollback-drill:" + actor.id))
		if _, err := executor.pool.Exec(ctx, `
			INSERT INTO auth_actor_identity (
				actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at
			) VALUES ($1::uuid, $2::bytea, $3, 'active', now(), now())
			ON CONFLICT (actor_id) DO NOTHING
		`, actor.id, identityHash[:], actor.actorType); err != nil {
			return err
		}
	}
	return executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'V2-029 rollback drill', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id) DO NOTHING
		`, drillTenantID, drillStoreID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-029 rollback drill', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id, outlet_id) DO NOTHING
		`, drillTenantID, drillStoreID, drillOutletID)
		return err
	})
}

func (executor *ProductionExecutor) upsertGuards(ctx context.Context, values map[uploads.GuardKey]bool) error {
	order := []uploads.GuardKey{
		uploads.GuardStockSheetEnabled, uploads.GuardFreshProduceSheetEnabled,
		uploads.GuardProductImageEnabled, uploads.GuardScanEnforce,
		uploads.GuardPublicVariantsEnabled, uploads.GuardEmergencyPause,
	}
	return executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.NewV2029Queries(tx)
		now := time.Now().UTC()
		for _, key := range order {
			enabled, exists := values[key]
			if !exists {
				return ErrProductionConfiguration
			}
			if _, err := queries.UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
				TenantID: drillTenantID, StoreID: drillStoreID, OutletID: drillOutletID,
				GuardKey: string(key), Enabled: enabled, UpdatedByActorID: drillActorID, UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (executor *ProductionExecutor) blockDueWorkerUnderRollback(ctx context.Context) error {
	if executor.worker == nil {
		return ErrProductionConfiguration
	}
	var blockedVersion int64
	err := executor.withTenant(ctx, drillWorkerRequest, uploads.UploadWorkerActorID, func(ctx context.Context, tx coredb.Tx) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		tag, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET state = 'processing', scan_state = 'clean', processing_state = 'queued',
			    work_version = 1, attempt_count = 0, lease_owner = NULL,
			    lease_expires_at = NULL, next_attempt_at = $1, failure_code = NULL,
			    ready_at = NULL, updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid AND kind = 'product_image'
		`, now.Add(-time.Second), now, drillTenantID, drillStoreID, drillOutletID, workerSentinelID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("rollback worker sentinel was not seeded")
		}
		var due bool
		if err := tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'queued'
			  AND work_version = 1
			  AND attempt_count = 0
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at <= $1
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid
		`, now, drillTenantID, drillStoreID, drillOutletID, workerSentinelID).Scan(&due); err != nil {
			return err
		}
		if !due {
			return fmt.Errorf("rollback worker sentinel is not due and eligible")
		}
		claimed, err := executor.worker.ClaimUploadWork(ctx, tx, uploads.WorkCandidate{
			Scope: drillScope, UploadID: workerSentinelID, Kind: uploads.KindProductImage,
			State: uploads.StateProcessing, ScanState: uploads.ScanClean,
			ProcessingState: uploads.ProcessingQueued, WorkVersion: 1,
		}, drillWorkerOwner, drillWorkerRequest)
		if err != nil {
			return err
		}
		if err := executor.worker.ProcessClaimedUploadWork(
			ctx, tx, claimed, drillWorkerOwner, drillWorkerRequest,
		); err != nil {
			return err
		}
		var blocked bool
		if err := tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'blocked_by_policy'
			  AND attempt_count = 1
			  AND work_version = 3
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at > $1
			  AND failure_code = 'public_variants_disabled',
			  work_version
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid
		`, now, drillTenantID, drillStoreID, drillOutletID, workerSentinelID).Scan(&blocked, &blockedVersion); err != nil {
			return err
		}
		if !blocked {
			return fmt.Errorf("rollback guards did not block processing-to-ready")
		}
		return nil
	})
	if err != nil {
		return err
	}
	executor.workerBlockedVersion = blockedVersion
	return nil
}

func (executor *ProductionExecutor) workerBlockedUnderRollback(ctx context.Context) (bool, error) {
	if executor.workerBlockedVersion < 1 {
		return false, nil
	}
	var blocked bool
	err := executor.withTenant(ctx, drillWorkerRequest, uploads.UploadWorkerActorID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'blocked_by_policy'
			  AND work_version = $1
			  AND attempt_count = 1
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at IS NOT NULL
			  AND failure_code = 'public_variants_disabled'
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid
		`, executor.workerBlockedVersion, drillTenantID, drillStoreID, drillOutletID, workerSentinelID).Scan(&blocked)
	})
	return blocked, err
}

func (executor *ProductionExecutor) blockDueFreshWorkerUnderRollback(ctx context.Context) error {
	if executor.worker == nil {
		return ErrProductionConfiguration
	}
	var blockedVersion int64
	err := executor.withTenant(ctx, drillFreshWorker, uploads.UploadWorkerActorID, func(ctx context.Context, tx coredb.Tx) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		tag, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET state = 'processing', scan_state = 'clean', processing_state = 'queued',
			    work_version = 1, attempt_count = 0, lease_owner = NULL,
			    lease_expires_at = NULL, next_attempt_at = $1, failure_code = NULL,
			    ready_at = NULL, updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid AND kind = 'fresh_produce_sheet'
		`, now.Add(-time.Second), now, drillTenantID, drillStoreID, drillOutletID, freshWorkerID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("fresh rollback worker sentinel was not seeded")
		}
		claimed, err := executor.worker.ClaimUploadWork(ctx, tx, uploads.WorkCandidate{
			Scope: drillScope, UploadID: freshWorkerID, Kind: uploads.KindFreshProduceSheet,
			State: uploads.StateProcessing, ScanState: uploads.ScanClean,
			ProcessingState: uploads.ProcessingQueued, WorkVersion: 1,
		}, drillWorkerOwner, drillFreshWorker)
		if err != nil {
			return err
		}
		if err := executor.worker.ProcessClaimedUploadWork(
			ctx, tx, claimed, drillWorkerOwner, drillFreshWorker,
		); err != nil {
			return err
		}
		var blocked bool
		if err := tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'queued'
			  AND attempt_count = 1
			  AND work_version = 3
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at > $1
			  AND failure_code = 'emergency_pause'
			  AND ready_at IS NULL,
			  work_version
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid AND kind = 'fresh_produce_sheet'
		`, now, drillTenantID, drillStoreID, drillOutletID, freshWorkerID).Scan(&blocked, &blockedVersion); err != nil {
			return err
		}
		if !blocked {
			return fmt.Errorf("rollback pause did not fence fresh processing-to-ready")
		}
		return nil
	})
	if err != nil {
		return err
	}
	executor.freshBlockedVersion = blockedVersion
	return nil
}

func (executor *ProductionExecutor) freshWorkerBlockedUnderRollback(ctx context.Context) (bool, error) {
	if executor.freshBlockErr != nil {
		return false, nil
	}
	if executor.freshBlockedVersion < 1 {
		return false, nil
	}
	var blocked bool
	err := executor.withTenant(ctx, drillFreshWorker, uploads.UploadWorkerActorID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT state = 'processing'
			  AND scan_state = 'clean'
			  AND processing_state = 'queued'
			  AND work_version = $1
			  AND attempt_count = 1
			  AND lease_owner IS NULL
			  AND lease_expires_at IS NULL
			  AND next_attempt_at IS NOT NULL
			  AND failure_code = 'emergency_pause'
			  AND ready_at IS NULL
			FROM upload_object
			WHERE tenant_id = $2::uuid AND store_id = $3::uuid AND outlet_id = $4::uuid
			  AND upload_id = $5::uuid AND kind = 'fresh_produce_sheet'
		`, executor.freshBlockedVersion, drillTenantID, drillStoreID, drillOutletID, freshWorkerID).Scan(&blocked)
	})
	return blocked, err
}

func (executor *ProductionExecutor) seedDurableSentinels(ctx context.Context) error {
	stockBody := []byte("sku,quantity\nrollback-drill,1\n")
	freshBody := freshRollbackCSV()
	imageBody := deterministicPNG()
	stockDigest := sha256.Sum256(stockBody)
	freshDigest := sha256.Sum256(freshBody)
	imageDigest := sha256.Sum256(imageBody)
	return executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		now := time.Now().UTC().Truncate(time.Microsecond)
		readyRows := []struct {
			uploadID    string
			kind        string
			filename    string
			contentType string
			body        []byte
			digest      [32]byte
		}{
			{stockSentinelID, "stock_sheet", "rollback-drill.csv", uploads.MIMETextCSV, stockBody, stockDigest},
			{freshSentinelID, "fresh_produce_sheet", "fresh-rollback-drill.csv", uploads.MIMETextCSV, freshBody, freshDigest},
			{imageSentinelID, "product_image", "rollback-drill.png", uploads.MIMEImagePNG, imageBody, imageDigest},
		}
		for _, row := range readyRows {
			if _, err := tx.Exec(ctx, `
				INSERT INTO upload_object (
					tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename,
					declared_content_type, detected_content_type, final_size_bytes, content_sha256,
					storage_reference_envelope, scan_state, processing_state, uploaded_by_actor_id,
					finalized_at, ready_at, created_at, updated_at
				) VALUES (
					$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 'ready', $6,
					$7, $7, $8, $9::bytea, $10::bytea, 'clean', 'complete', $11::uuid,
					$12, $12, $12, $12
				) ON CONFLICT (tenant_id, store_id, outlet_id, upload_id) DO NOTHING
			`, drillTenantID, drillStoreID, drillOutletID, row.uploadID, row.kind, row.filename,
				row.contentType, len(row.body), row.digest[:], []byte("v2-029-durable-parent-authority"), drillActorID, now); err != nil {
				return err
			}
		}
		for _, row := range []struct {
			uploadID    string
			kind        string
			filename    string
			contentType string
			authority   []byte
		}{
			{finalizeSentinelID, "product_image", "rollback-finalize.png", uploads.MIMEImagePNG, []byte("v2-029-durable-finalize-authority")},
			{freshFinalizeID, "fresh_produce_sheet", "fresh-rollback-finalize.csv", uploads.MIMETextCSV, []byte("v2-029-durable-fresh-finalize-authority")},
		} {
			if _, err := tx.Exec(ctx, `
				INSERT INTO upload_object (
					tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename,
					declared_content_type, storage_reference_envelope, scan_state, processing_state,
					uploaded_by_actor_id, created_at, updated_at
				) VALUES (
					$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 'requested',
					$6, $7, $8::bytea, 'not_required', 'not_started',
					$9::uuid, $10, $10
				) ON CONFLICT (tenant_id, store_id, outlet_id, upload_id) DO NOTHING
			`, drillTenantID, drillStoreID, drillOutletID, row.uploadID, row.kind,
				row.filename, row.contentType, row.authority, drillActorID, now); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_object (
				tenant_id, store_id, outlet_id, upload_id, kind, state, original_filename,
				declared_content_type, detected_content_type, final_size_bytes, content_sha256,
				storage_reference_envelope, scan_state, processing_state, failure_code,
				uploaded_by_actor_id, finalized_at, created_at, updated_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, 'product_image', 'quarantined',
				'quarantine-sentinel.png', 'image/png', 'image/png', $5, $6::bytea,
				$7::bytea, 'infected', 'failed', 'malware_detected', $8::uuid, $9, $9, $9
			) ON CONFLICT (tenant_id, store_id, outlet_id, upload_id) DO NOTHING
		`, drillTenantID, drillStoreID, drillOutletID, quarantineSentinelID, len(imageBody), imageDigest[:],
			[]byte("v2-029-durable-quarantine-authority"), drillActorID, now); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			UPDATE upload_object
			SET state = 'processing',
			    detected_content_type = 'image/png',
			    scan_state = 'clean',
			    processing_state = 'queued',
			    work_version = 1,
			    attempt_count = 0,
			    lease_owner = NULL,
			    lease_expires_at = NULL,
			    next_attempt_at = $1,
			    ready_at = NULL,
			    failure_code = NULL,
			    updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid
			  AND kind = 'product_image'
			  AND finalized_at IS NOT NULL
			  AND storage_reference_envelope IS NOT NULL
			  AND final_size_bytes = $7
			  AND content_sha256 = $8::bytea
		`, now.Add(time.Hour), now, drillTenantID, drillStoreID, drillOutletID,
			workerSentinelID, len(imageBody), imageDigest[:])
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("finalized rollback worker sentinel was not retained")
		}
		tag, err = tx.Exec(ctx, `
			UPDATE upload_object
			SET state = 'processing',
			    detected_content_type = 'text/csv',
			    scan_state = 'clean',
			    processing_state = 'queued',
			    work_version = 1,
			    attempt_count = 0,
			    lease_owner = NULL,
			    lease_expires_at = NULL,
			    next_attempt_at = $1,
			    ready_at = NULL,
			    failure_code = NULL,
			    updated_at = $2
			WHERE tenant_id = $3::uuid AND store_id = $4::uuid AND outlet_id = $5::uuid
			  AND upload_id = $6::uuid
			  AND kind = 'fresh_produce_sheet'
			  AND finalized_at IS NOT NULL
			  AND storage_reference_envelope IS NOT NULL
			  AND final_size_bytes = $7
			  AND content_sha256 = $8::bytea
		`, now.Add(time.Hour), now, drillTenantID, drillStoreID, drillOutletID,
			freshWorkerID, len(freshBody), freshDigest[:])
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("finalized fresh rollback worker sentinel was not retained")
		}
		for index, name := range []string{"thumbnail", "listing", "detail"} {
			variantID := fmt.Sprintf("a0290000-0000-4029-8029-%012d", 20+index)
			opaqueDigest := sha256.Sum256([]byte("v2-029-rollback-variant:" + imageSentinelID + ":" + name))
			opaque := hex.EncodeToString(opaqueDigest[:])
			if _, err := tx.Exec(ctx, `
				INSERT INTO product_image_variant (
					tenant_id, store_id, outlet_id, variant_id, parent_upload_id, parent_kind,
					variant_name, content_sha256, width_pixels, height_pixels, public_reference,
					storage_reference_envelope, opaque_reference, created_at
				) VALUES (
					$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'product_image',
					$6, $7::bytea, 4, 2, $8, $9::bytea, $10, $11
				) ON CONFLICT (tenant_id, store_id, outlet_id, variant_id) DO UPDATE SET
					parent_upload_id = EXCLUDED.parent_upload_id,
					parent_kind = EXCLUDED.parent_kind,
					variant_name = EXCLUDED.variant_name,
					content_sha256 = EXCLUDED.content_sha256,
					width_pixels = EXCLUDED.width_pixels,
					height_pixels = EXCLUDED.height_pixels,
					public_reference = EXCLUDED.public_reference,
					storage_reference_envelope = EXCLUDED.storage_reference_envelope,
					opaque_reference = EXCLUDED.opaque_reference,
					created_at = EXCLUDED.created_at
			`, drillTenantID, drillStoreID, drillOutletID, variantID, imageSentinelID, name, imageDigest[:],
				"https://images.example.test/variants/staging/"+opaque, bytes.Repeat([]byte{0x91}, 96), opaque, now); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO category (
				tenant_id, store_id, outlet_id, category_id, parent_category_id,
				display_name, sort_order, status, created_at, updated_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, NULL,
				'Rollback drill category', 0, 'active', $5, $5
			) ON CONFLICT (tenant_id, store_id, outlet_id, category_id) DO UPDATE SET
				parent_category_id = NULL,
				display_name = EXCLUDED.display_name,
				sort_order = EXCLUDED.sort_order,
				status = EXCLUDED.status,
				created_at = EXCLUDED.created_at,
				updated_at = EXCLUDED.updated_at
		`, drillTenantID, drillStoreID, drillOutletID, categorySentinelID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product (
				tenant_id, store_id, outlet_id, product_id, display_name, brand,
				pack_size, unit_of_measure, barcode, local_sku, image_upload_id,
				status, created_at, updated_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, 'Rollback drill product',
				'Zapna drill', '1 unit', 'each', NULL, 'ROLLBACK-DRILL-001',
				$5::uuid, 'published', $6, $6
			) ON CONFLICT (tenant_id, store_id, outlet_id, product_id) DO UPDATE SET
				display_name = EXCLUDED.display_name,
				brand = EXCLUDED.brand,
				pack_size = EXCLUDED.pack_size,
				unit_of_measure = EXCLUDED.unit_of_measure,
				barcode = NULL,
				local_sku = EXCLUDED.local_sku,
				image_upload_id = EXCLUDED.image_upload_id,
				status = EXCLUDED.status,
				created_at = EXCLUDED.created_at,
				updated_at = EXCLUDED.updated_at
		`, drillTenantID, drillStoreID, drillOutletID, productSentinelID, imageSentinelID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO listing (
				tenant_id, store_id, outlet_id, listing_id, product_id, category_id,
				mrp_paise, selling_price_paise, is_orderable, status,
				source_import_run_id, version, created_at, updated_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6::uuid,
				20000, 15000, true, 'published', $7::uuid, 1, $8, $8
			) ON CONFLICT (tenant_id, store_id, outlet_id, listing_id) DO UPDATE SET
				product_id = EXCLUDED.product_id,
				category_id = EXCLUDED.category_id,
				mrp_paise = EXCLUDED.mrp_paise,
				selling_price_paise = EXCLUDED.selling_price_paise,
				is_orderable = EXCLUDED.is_orderable,
				status = EXCLUDED.status,
				source_import_run_id = EXCLUDED.source_import_run_id,
				version = EXCLUDED.version,
				created_at = EXCLUDED.created_at,
				updated_at = EXCLUDED.updated_at
		`, drillTenantID, drillStoreID, drillOutletID, listingSentinelID, productSentinelID,
			categorySentinelID, importRunID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO stock_snapshot (
				tenant_id, store_id, outlet_id, stock_snapshot_id, listing_id,
				quantity_available, stock_state, source_import_run_id, freshness_at,
				version, created_at, updated_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
				'7.000', 'in_stock', $6::uuid, $7, 1, $7, $7
			) ON CONFLICT (tenant_id, store_id, outlet_id, stock_snapshot_id) DO UPDATE SET
				listing_id = EXCLUDED.listing_id,
				quantity_available = EXCLUDED.quantity_available,
				stock_state = EXCLUDED.stock_state,
				source_import_run_id = EXCLUDED.source_import_run_id,
				freshness_at = EXCLUDED.freshness_at,
				version = EXCLUDED.version,
				created_at = EXCLUDED.created_at,
				updated_at = EXCLUDED.updated_at
		`, drillTenantID, drillStoreID, drillOutletID, stockSnapshotID, listingSentinelID,
			importRunID, now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO catalog_publish_ledger (
				tenant_id, store_id, outlet_id, publish_ledger_id, source_import_run_id,
				actor_id, approved_by_actor_id, approved_at, classification,
				before_hash, after_hash, category_row_count, product_row_count,
				listing_row_count, stock_row_count, category_created_count,
				category_updated_count, product_created_count, product_updated_count,
				listing_created_count, listing_updated_count, stock_created_count,
				stock_updated_count, idempotency_key_hash, created_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid,
				$6, $7, $8, 'applied', $9, $10, 1, 1, 1, 1,
				1, 0, 1, 0, 1, 0, 1, 0, $11, $8
			) ON CONFLICT (tenant_id, store_id, outlet_id, publish_ledger_id) DO UPDATE SET
				source_import_run_id = EXCLUDED.source_import_run_id,
				actor_id = EXCLUDED.actor_id,
				approved_by_actor_id = EXCLUDED.approved_by_actor_id,
				approved_at = EXCLUDED.approved_at,
				classification = EXCLUDED.classification,
				before_hash = EXCLUDED.before_hash,
				after_hash = EXCLUDED.after_hash,
				category_row_count = EXCLUDED.category_row_count,
				product_row_count = EXCLUDED.product_row_count,
				listing_row_count = EXCLUDED.listing_row_count,
				stock_row_count = EXCLUDED.stock_row_count,
				category_created_count = EXCLUDED.category_created_count,
				category_updated_count = EXCLUDED.category_updated_count,
				product_created_count = EXCLUDED.product_created_count,
				product_updated_count = EXCLUDED.product_updated_count,
				listing_created_count = EXCLUDED.listing_created_count,
				listing_updated_count = EXCLUDED.listing_updated_count,
				stock_created_count = EXCLUDED.stock_created_count,
				stock_updated_count = EXCLUDED.stock_updated_count,
				idempotency_key_hash = EXCLUDED.idempotency_key_hash,
				created_at = EXCLUDED.created_at
		`, drillTenantID, drillStoreID, drillOutletID, publishLedgerID, importRunID,
			drillActorID, approvalActorID, now,
			"sha256:"+strings.Repeat("1", 64),
			"sha256:"+strings.Repeat("2", 64),
			"sha256:"+strings.Repeat("3", 64)); err != nil {
			return err
		}
		idempotencyHash := sha256.Sum256([]byte("v2-029-rollback-idempotency-sentinel"))
		if _, err := tx.Exec(ctx, `
			INSERT INTO idempotency_record (
				tenant_id, scope, key, request_hash, state, resource_type, resource_id,
				actor_type, actor_id, request_id, expires_at, created_at, updated_at
			) VALUES (
				$1::uuid, 'upload.rollback.drill.sentinel.v1', 'v2-029-rollback-idempotency-v1',
				$2, 'completed', 'upload_object', $3, 'service', $4, $5::uuid,
				$6, $7, $7
			) ON CONFLICT (tenant_id, scope, key) DO NOTHING
		`, drillTenantID, "sha256:"+hex.EncodeToString(idempotencyHash[:]), quarantineSentinelID,
			drillActorID, drillRequestID, now.Add(24*time.Hour), now); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO api_audit_log (
				id, tenant_id, request_id, actor_type, actor_id, capability, action,
				target_type, target_id, decision, reason, retention_class, created_at
			) VALUES (
				$1::uuid, $2::uuid, $3::uuid, 'service', $4, 'upload.rollback.drill',
				'upload.rollback.drill.sentinel', 'upload_object', $5, 'system',
				'durable_sentinel', 'operational_audit', $6
			) ON CONFLICT (id) DO NOTHING
		`, auditSentinelID, drillTenantID, drillRequestID, drillActorID, quarantineSentinelID, now); err != nil {
			return err
		}
		var valid bool
		if err := tx.QueryRow(ctx, `
			SELECT
				(SELECT count(*) = 2 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id IN ($4::uuid,$5::uuid) AND state='ready')
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$16::uuid AND kind='fresh_produce_sheet' AND state='ready')
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$6::uuid AND state='requested')
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$17::uuid AND kind='fresh_produce_sheet' AND state='requested')
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$7::uuid AND state='quarantined')
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$8::uuid AND state='processing' AND scan_state='clean' AND processing_state='queued' AND work_version=1 AND attempt_count=0 AND lease_owner IS NULL AND lease_expires_at IS NULL AND next_attempt_at > now())
				AND (SELECT count(*) = 1 FROM upload_object WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND upload_id=$18::uuid AND kind='fresh_produce_sheet' AND state='processing' AND scan_state='clean' AND processing_state='queued' AND work_version=1 AND attempt_count=0 AND lease_owner IS NULL AND lease_expires_at IS NULL AND next_attempt_at > now())
				AND (SELECT count(*) = 3 FROM product_image_variant WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND parent_upload_id=$5::uuid)
				AND (SELECT count(*) = 0 FROM product_image_variant WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND parent_upload_id=$8::uuid)
				AND (SELECT count(*) = 1 FROM idempotency_record WHERE tenant_id=$1::uuid AND scope='upload.rollback.drill.sentinel.v1')
				AND (SELECT count(*) = 1 FROM api_audit_log WHERE tenant_id=$1::uuid AND id=$9::uuid)
				AND (SELECT count(*) = 1 FROM category WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND category_id=$10::uuid AND status='active')
				AND (SELECT count(*) = 1 FROM product WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND product_id=$11::uuid AND image_upload_id=$5::uuid AND status='published')
				AND (SELECT count(*) = 1 FROM listing WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND listing_id=$12::uuid AND product_id=$11::uuid AND category_id=$10::uuid AND source_import_run_id=$13::uuid AND status='published' AND is_orderable)
				AND (SELECT count(*) = 1 FROM stock_snapshot WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND stock_snapshot_id=$14::uuid AND listing_id=$12::uuid AND source_import_run_id=$13::uuid AND quantity_available='7.000' AND stock_state='in_stock')
				AND (SELECT count(*) = 1 FROM catalog_publish_ledger WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND publish_ledger_id=$15::uuid AND source_import_run_id=$13::uuid AND classification='applied' AND category_row_count=1 AND product_row_count=1 AND listing_row_count=1 AND stock_row_count=1)
		`, drillTenantID, drillStoreID, drillOutletID, stockSentinelID, imageSentinelID,
			finalizeSentinelID, quarantineSentinelID, workerSentinelID, auditSentinelID,
			categorySentinelID, productSentinelID, listingSentinelID, importRunID,
			stockSnapshotID, publishLedgerID, freshSentinelID, freshFinalizeID,
			freshWorkerID).Scan(&valid); err != nil {
			return err
		}
		if !valid {
			return fmt.Errorf("durable rollback sentinels are invalid")
		}
		return nil
	})
}

func (executor *ProductionExecutor) variantOpaqueReference(ctx context.Context) (string, error) {
	var opaque string
	err := executor.withTenant(ctx, drillVariantRequest, uploads.VariantOriginActorID, func(ctx context.Context, tx coredb.Tx) error {
		return tx.QueryRow(ctx, `
			SELECT opaque_reference
			FROM product_image_variant
			WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
			  AND parent_upload_id = $4::uuid AND variant_name = 'listing'
			  AND opaque_reference IS NOT NULL
		`, drillTenantID, drillStoreID, drillOutletID, imageSentinelID).Scan(&opaque)
	})
	return opaque, err
}

func (executor *ProductionExecutor) withTenant(
	ctx context.Context,
	requestID string,
	actorID string,
	fn func(context.Context, coredb.Tx) error,
) error {
	return coredb.WithTenant(ctx, executor.pool, coredb.TenantContext{
		TenantID: drillTenantID, RequestID: requestID, ActorID: actorID,
	}, fn)
}

type rowSnapshot struct {
	Count  int
	Hashes []string
}

type preservationSnapshot struct {
	quarantine       rowSnapshot
	audit            rowSnapshot
	idempotency      rowSnapshot
	catalog          rowSnapshot
	catalogInventory catalogInventory
}

type catalogInventory struct {
	Categories int64
	Products   int64
	Listings   int64
	Stocks     int64
	Ledgers    int64
}

func (inventory catalogInventory) exact() bool {
	return inventory.Categories == 1 &&
		inventory.Products == 1 &&
		inventory.Listings == 1 &&
		inventory.Stocks == 1 &&
		inventory.Ledgers == 1
}

func (executor *ProductionExecutor) capturePreservation(ctx context.Context) (preservationSnapshot, error) {
	var snapshot preservationSnapshot
	err := executor.withTenant(ctx, drillRequestID, drillActorID, func(ctx context.Context, tx coredb.Tx) error {
		queries := []struct {
			target *rowSnapshot
			sql    string
			scope  bool
		}{
			{&snapshot.quarantine, `SELECT to_jsonb(t)::text FROM upload_object t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid AND state='quarantined' ORDER BY upload_id`, true},
			{&snapshot.audit, `SELECT to_jsonb(t)::text FROM api_audit_log t WHERE tenant_id=$1::uuid ORDER BY created_at, id`, false},
			{&snapshot.idempotency, `SELECT to_jsonb(t)::text FROM idempotency_record t WHERE tenant_id=$1::uuid ORDER BY scope, key`, false},
			{&snapshot.catalog, `
				SELECT payload FROM (
					SELECT 'category:' || to_jsonb(t)::text AS payload, 1 AS group_order, category_id::text AS row_order FROM category t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
					UNION ALL
					SELECT 'product:' || to_jsonb(t)::text, 2, product_id::text FROM product t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
					UNION ALL
					SELECT 'listing:' || to_jsonb(t)::text, 3, listing_id::text FROM listing t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
					UNION ALL
					SELECT 'stock_snapshot:' || to_jsonb(t)::text, 4, stock_snapshot_id::text FROM stock_snapshot t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
					UNION ALL
					SELECT 'catalog_publish_ledger:' || to_jsonb(t)::text, 5, publish_ledger_id::text FROM catalog_publish_ledger t WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid
				) rows ORDER BY group_order, row_order
			`, true},
		}
		for _, query := range queries {
			value, err := snapshotRows(ctx, tx, query.sql, query.scope)
			if err != nil {
				return err
			}
			*query.target = value
		}
		return tx.QueryRow(ctx, `
			SELECT
				(SELECT count(*) FROM category WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid),
				(SELECT count(*) FROM product WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid),
				(SELECT count(*) FROM listing WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid),
				(SELECT count(*) FROM stock_snapshot WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid),
				(SELECT count(*) FROM catalog_publish_ledger WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid)
		`, drillTenantID, drillStoreID, drillOutletID).Scan(
			&snapshot.catalogInventory.Categories,
			&snapshot.catalogInventory.Products,
			&snapshot.catalogInventory.Listings,
			&snapshot.catalogInventory.Stocks,
			&snapshot.catalogInventory.Ledgers,
		)
	})
	return snapshot, err
}

func comparePreservationSnapshots(before preservationSnapshot, after preservationSnapshot) PreservationResult {
	return PreservationResult{
		QuarantinePreserved:       snapshotsEqual(before.quarantine, after.quarantine),
		AuditIdempotencyPreserved: snapshotContains(after.audit, before.audit) && snapshotsEqual(before.idempotency, after.idempotency),
		PublishedCatalogUnchanged: before.catalogInventory.exact() &&
			after.catalogInventory.exact() &&
			before.catalog.Count == 5 &&
			after.catalog.Count == 5 &&
			snapshotsEqual(before.catalog, after.catalog),
	}
}

func snapshotRows(ctx context.Context, tx coredb.Tx, query string, scope bool) (rowSnapshot, error) {
	args := []any{drillTenantID}
	if scope {
		args = append(args, drillStoreID, drillOutletID)
	}
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return rowSnapshot{}, err
	}
	defer rows.Close()
	result := rowSnapshot{Hashes: []string{}}
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return rowSnapshot{}, err
		}
		digest := sha256.Sum256([]byte(value))
		result.Hashes = append(result.Hashes, hex.EncodeToString(digest[:]))
	}
	if err := rows.Err(); err != nil {
		return rowSnapshot{}, err
	}
	result.Count = len(result.Hashes)
	return result, nil
}

func snapshotsEqual(left rowSnapshot, right rowSnapshot) bool {
	return left.Count == right.Count && reflect.DeepEqual(left.Hashes, right.Hashes)
}

func snapshotContains(container rowSnapshot, subset rowSnapshot) bool {
	if container.Count < subset.Count {
		return false
	}
	counts := make(map[string]int, len(container.Hashes))
	for _, value := range container.Hashes {
		counts[value]++
	}
	for _, value := range subset.Hashes {
		if counts[value] == 0 {
			return false
		}
		counts[value]--
	}
	return true
}

func deterministicPNG() []byte {
	source := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	palette := [...]color.NRGBA{
		{R: 0x15, G: 0x5a, B: 0xa8, A: 0xff},
		{R: 0xf0, G: 0x9a, B: 0x24, A: 0xff},
		{R: 0x22, G: 0xa0, B: 0x6b, A: 0xff},
		{R: 0xd9, G: 0x43, B: 0x43, A: 0xff},
	}
	for y := 0; y < source.Bounds().Dy(); y++ {
		for x := 0; x < source.Bounds().Dx(); x++ {
			source.SetNRGBA(x, y, palette[(x+y)%len(palette)])
		}
	}
	var body bytes.Buffer
	if err := png.Encode(&body, source); err != nil {
		return nil
	}
	return body.Bytes()
}

func freshRollbackCSV() []byte {
	return []byte("sku,quantity\nfresh-rollback-drill,1\n")
}
