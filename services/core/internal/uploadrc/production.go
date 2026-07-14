package uploadrc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/transporttls"
	"github.com/zapna/core/internal/uploads"
)

var ErrCandidateConfiguration = errors.New("cache candidate configuration is invalid")

type CandidateRuntimeConfig struct {
	DatabaseURL      string
	KeyringFile      string
	FinalizerActorID string
	Storage          uploads.S3StorageConfig
	SyntheticRuntime bool
}

func LoadCandidateRuntimeConfig(lookup func(string) string) (CandidateRuntimeConfig, error) {
	if lookup == nil || lookup("ZAPNA_UPLOAD_RC_SYNTHETIC") != "true" {
		return CandidateRuntimeConfig{}, ErrCandidateConfiguration
	}
	config := CandidateRuntimeConfig{
		DatabaseURL:      strings.TrimSpace(lookup("ZAPNA_DATABASE_URL")),
		KeyringFile:      strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE")),
		FinalizerActorID: strings.TrimSpace(lookup("ZAPNA_CORE_UPLOAD_FINALIZER_ACTOR_ID")),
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
		SyntheticRuntime: true,
	}
	if config.DatabaseURL == "" || config.KeyringFile == "" || config.FinalizerActorID == "" ||
		uuid.Validate(config.FinalizerActorID) != nil || uploads.ValidateS3StorageConfig(config.Storage) != nil ||
		(config.Storage.Environment != "local" && config.Storage.Environment != "ci") {
		return CandidateRuntimeConfig{}, ErrCandidateConfiguration
	}
	return config, nil
}

func SeedProductionCacheCandidate(ctx context.Context, requestID string, config CandidateRuntimeConfig) (CandidateEvidence, error) {
	if strings.TrimSpace(config.DatabaseURL) == "" || strings.TrimSpace(config.KeyringFile) == "" ||
		uuid.Validate(config.FinalizerActorID) != nil || uploads.ValidateS3StorageConfig(config.Storage) != nil ||
		(config.Storage.Environment != "local" && config.Storage.Environment != "ci") {
		return CandidateEvidence{}, ErrCandidateConfiguration
	}
	keyring, err := loadCandidateStorageReferenceKeyring(config)
	if err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateConfiguration, err)
	}
	pool, err := pgxpool.New(ctx, config.DatabaseURL)
	if err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateConfiguration, err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateConfiguration, err)
	}
	storage, err := uploads.NewS3Storage(ctx, config.Storage, keyring)
	if err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateConfiguration, err)
	}
	client, err := transporttls.NewClient(config.Storage.TLSCAFile)
	if err != nil {
		return CandidateEvidence{}, candidateFailure(CandidateFailureConfiguration, ErrCandidateConfiguration, err)
	}
	client.Timeout = 30 * time.Second
	store := uploads.NewPostgresUploadStore(pool)
	creator := uploads.NewUploadService(uploads.UploadServiceConfig{Transactions: store, Storage: storage})
	finalizer := uploads.NewUploadFinalizer(uploads.UploadFinalizerConfig{
		Store: store, Storage: storage, ExecutorActorID: config.FinalizerActorID,
	})
	return SeedCacheCandidate(ctx, requestID, CandidateDependencies{
		Bootstrap: func(ctx context.Context, scope uploads.Scope, actorID string) error {
			return bootstrapSyntheticCacheScope(ctx, pool, scope, actorID)
		},
		Create: creator.Create,
		Transfer: func(ctx context.Context, target uploads.UploadTransferTarget, body []byte) error {
			return transferSignedUpload(ctx, client, target, body)
		},
		Finalize: finalizer.Finalize,
	})
}

func loadCandidateStorageReferenceKeyring(config CandidateRuntimeConfig) (*uploads.StorageReferenceKeyring, error) {
	if !config.SyntheticRuntime || strings.TrimSpace(config.KeyringFile) == "" {
		return nil, ErrCandidateConfiguration
	}
	return uploads.LoadSyntheticStorageReferenceKeyringFile(config.KeyringFile)
}

func bootstrapSyntheticCacheScope(ctx context.Context, pool *pgxpool.Pool, scope uploads.Scope, actorID string) error {
	if pool == nil || !scope.CanonicalUUIDs() || uuid.Validate(actorID) != nil {
		return ErrCandidateConfiguration
	}
	identityHash := sha256.Sum256([]byte("v2-029-rc-cache-candidate:" + actorID))
	if _, err := pool.Exec(ctx, `
		INSERT INTO auth_actor_identity (actor_id, kratos_identity_id_hash, actor_type, status, created_at, updated_at)
		VALUES ($1::uuid, $2::bytea, 'tenant_member', 'active', now(), now())
		ON CONFLICT (actor_id) DO NOTHING
	`, actorID, identityHash[:]); err != nil {
		return err
	}
	requestID := uuid.NewString()
	return coredb.WithTenant(ctx, pool, coredb.TenantContext{
		TenantID: scope.TenantID, RequestID: requestID, ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO store (tenant_id, store_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'V2-029 synthetic cache store', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id) DO NOTHING
		`, scope.TenantID, scope.StoreID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO outlet (tenant_id, store_id, outlet_id, name, status, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'V2-029 synthetic cache outlet', 'active', now(), now())
			ON CONFLICT (tenant_id, store_id, outlet_id) DO NOTHING
		`, scope.TenantID, scope.StoreID, scope.OutletID); err != nil {
			return err
		}
		queries := coredb.NewV2029Queries(tx)
		for _, guard := range []struct {
			key     uploads.GuardKey
			enabled bool
		}{
			{key: uploads.GuardStockSheetEnabled, enabled: false},
			{key: uploads.GuardProductImageEnabled, enabled: true},
			{key: uploads.GuardScanEnforce, enabled: true},
			{key: uploads.GuardPublicVariantsEnabled, enabled: true},
			{key: uploads.GuardEmergencyPause, enabled: false},
		} {
			if _, err := queries.UpsertV2029UploadGuardPolicy(ctx, coredb.UpsertV2029UploadGuardPolicyParams{
				TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
				GuardKey: string(guard.key), Enabled: guard.enabled, UpdatedByActorID: actorID, UpdatedAt: time.Now().UTC(),
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func transferSignedUpload(ctx context.Context, client *http.Client, target uploads.UploadTransferTarget, body []byte) error {
	if client == nil || strings.TrimSpace(target.URL) == "" || len(target.Fields) == 0 || len(body) == 0 {
		return ErrCandidateWorkflow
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
			return ErrCandidateWorkflow
		}
	}
	file, err := writer.CreateFormFile("file", "cache-candidate.png")
	if err != nil {
		return ErrCandidateWorkflow
	}
	if _, err := file.Write(body); err != nil {
		return ErrCandidateWorkflow
	}
	if err := writer.Close(); err != nil {
		return ErrCandidateWorkflow
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.URL, &requestBody)
	if err != nil {
		return ErrCandidateWorkflow
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := client.Do(request)
	if err != nil {
		return ErrCandidateWorkflow
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ErrCandidateWorkflow
	}
	return nil
}
